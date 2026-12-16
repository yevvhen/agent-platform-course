// Derived from go/adk/examples/declarative/main.go of github.com/dimetron/kagent,
// branch feat/adk-declarative-workflows, commit 5e0ffea3 (Apache-2.0, a fork of
// github.com/kagent-dev/kagent). Modified for the course: see CHANGES.md.
//

// Command workflow-agent is a generic kagent `byo` runtime for declarative
// workflow agents. It serves one adk.declarative/v0.2 AgentSystem document and
// needs no CRD change and no patched controller.
//
// Where the document comes from is in document.go. The image carries no
// workflow-specific Go code; the registry holds only what any document can
// name:
//
//   - Models: every model name resolves to the model the Platform gives the
//     harness (the Agent's ModelConfig in the delivered config, which points at
//     agentgateway), or, without one, to an OpenAI-compatible model at
//     OPENAI_BASE_URL. No provider key is read or needed. "stub" is always the
//     offline test model.
//   - Tools: the harness tools read_file, write_file and list_files in the
//     actor workspace; bash only when WORKFLOW_ENABLE_BASH=true. MCP toolsets
//     are declared in the document itself.
package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	a2atype "github.com/a2aproject/a2a-go/v2/a2a"
	adkagent "google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/runner"
	adksession "google.golang.org/adk/v2/session"

	"github.com/kagent-dev/kagent/go/adk/pkg/a2a"
	"github.com/kagent-dev/kagent/go/adk/pkg/app"
	"github.com/kagent-dev/kagent/go/adk/pkg/config"
	"github.com/kagent-dev/kagent/go/adk/pkg/session"
	"github.com/kagent-dev/kagent/go/adk/pkg/telemetry"
	processconfig "github.com/kagent-dev/kagent/go/core/pkg/config"
	"github.com/kagent-dev/kagent/go/pkg/logging"
	"github.com/kagent-dev/kagent/go/pkg/tracing"

	"example.invalid/course/workflow-agent/internal/declarative"
)

const configDir = "/config"

func main() {
	// Two modes that start no agent (validator.go): check a document, or offer the checks as an MCP server.
	if len(os.Args) > 1 {
		var err error
		switch os.Args[1] {
		case "validate":
			err = runValidateCLI(os.Args[2:])
		case "mcp":
			err = runValidatorMCP(os.Args[2:])
		default:
			err = fmt.Errorf("unknown mode %q: use validate or mcp, or no argument to run the agent", os.Args[1])
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	// BYO contract, part 1: fetch and verify the bootstrap bundle, write /config/*.
	if err := config.MaterializeFromBootstrap(context.Background(), configDir); err != nil {
		return fmt.Errorf("bootstrap: %w", err)
	}
	compiled, err := config.LoadAgentConfig(filepath.Join(configDir, "config.json"))
	if err != nil {
		return err
	}
	card, err := loadAgentCard(filepath.Join(configDir, "agent-card.json"))
	if err != nil {
		return err
	}
	runtime := config.ProcessConfig(compiled)
	logger, err := logging.New(os.Stderr, cmp.Or(runtime.LogLevel, "info"))
	if err != nil {
		return err
	}
	slog.SetDefault(logger)
	ctx := logging.IntoContext(context.Background(), logger)

	runtimeTelemetry := processconfig.RuntimeTelemetry(runtime.GetTelemetry()).WithEnvironment(os.Environ())
	runtimeTelemetry.Runtime = tracing.RuntimeADKGo
	runtimeTelemetry.AgentName = runtime.Name
	runtimeTelemetry.AgentNamespace = cmp.Or(runtime.Namespace, "default")
	providers, err := telemetry.Init(ctx, runtimeTelemetry)
	if err != nil {
		logger.Error("failed to initialize telemetry", "error", err)
	}
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := providers.Shutdown(shutdownCtx); err != nil {
			logger.Error("failed to shut down telemetry", "error", err)
		}
	}()

	agentConfig := compiled.GetAgent()
	settings := settingsFromEnv(os.Getenv)
	reg, err := newRegistry(agentConfig.GetModel(), settings)
	if err != nil {
		return fmt.Errorf("create registry: %w", err)
	}
	doc, err := resolveDocument(os.Getenv, os.ReadFile, agentConfig.GetInstruction())
	if err != nil {
		return err
	}
	logger.Info("workflow document", "source", doc.Source, "bytes", len(doc.Data), "sha256", doc.SHA256())
	spec, err := reg.ParseDocument(doc.Data, settings.ExpectSHA256)
	if err != nil {
		return fmt.Errorf("load workflow document (%s): %w", doc.Source, err)
	}
	system, err := declarative.Build(ctx, spec, reg)
	if err != nil {
		return fmt.Errorf("build workflow: %w", err)
	}
	defer system.Close()
	root := system.Root()

	sessions, err := session.NewService(agentConfig.GetSessionDbUrl())
	if err != nil {
		return fmt.Errorf("open session store: %w", err)
	}
	if sessions == nil {
		logger.Warn("no session_db_url: in-memory sessions, state is lost when the Actor is replaced")
		sessions = adksession.InMemoryService()
	}
	appName := appName(runtime.Namespace, runtime.Name, root.Name())
	if runtimeTelemetry.AgentName == "" {
		runtimeTelemetry.AgentName = appName
	}
	executor, err := a2a.NewKAgentExecutor(a2a.KAgentExecutorConfig{
		RunnerConfig:   runner.Config{AppName: appName, Agent: root, SessionService: sessions},
		SessionService: sessions,
		Stream:         agentConfig.GetStream(),
		AppName:        appName,
		Logger:         logger,
		Flush:          providers.ForceFlush,
		AgentName:      runtimeTelemetry.AgentName,
	})
	if err != nil {
		return fmt.Errorf("create A2A executor: %w", err)
	}

	// BYO contract, part 2: A2A server + private TaskStore + /readyz come from app.New.
	kagentApp, err := app.New(app.AppConfig{
		ControlPlaneURL:  runtime.ControlPlaneUrl,
		MaxContentLength: runtime.MaxContentLength,
		AgentCard:        agentCardFor(card, root),
		Host:             runtime.Host,
		Port:             fmt.Sprint(cmp.Or(runtime.GetPort(), 8082)),
		AppName:          appName,
		ShutdownTimeout:  5 * time.Second,
		Logger:           logger,
		Agent:            root,
		Telemetry:        runtimeTelemetry,
		Flush:            providers.ForceFlush,
	}, executor)
	if err != nil {
		return fmt.Errorf("create app: %w", err)
	}
	return kagentApp.Run()
}

// loadAgentCard reads the delivered agent card; a missing file is not an error.
func loadAgentCard(path string) (*a2atype.AgentCard, error) {
	card, err := config.LoadAgentCard(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	return card, err
}

// agentCardFor returns the delivered card, or one describing the workflow root.
// Task events always stream, whether or not model responses do.
func agentCardFor(delivered *a2atype.AgentCard, root adkagent.Agent) a2atype.AgentCard {
	card := a2atype.AgentCard{
		Name:        root.Name(),
		Description: root.Description(),
		Version:     "1.0.0",
		SupportedInterfaces: []*a2atype.AgentInterface{
			a2atype.NewAgentInterface("/", a2atype.TransportProtocolJSONRPC),
		},
		DefaultInputModes:  []string{"text/plain"},
		DefaultOutputModes: []string{"text/plain"},
	}
	if delivered != nil {
		card = *delivered
	}
	card.Capabilities.Streaming = true
	return card
}

// appName is the ADK application name of the agent, namespace__NS__name as in
// the managed runtime, or the workflow root's name outside a cluster.
func appName(namespace, name, rootName string) string {
	if namespace == "" || name == "" {
		return rootName
	}
	return strings.ReplaceAll(namespace, "-", "_") + "__NS__" + strings.ReplaceAll(name, "-", "_")
}
