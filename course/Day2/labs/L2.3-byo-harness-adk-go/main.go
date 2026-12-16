// Day 2 / L2.3 - a custom ADK Go agent packaged as a kagent `byo` Harness.
//
// Adapted from an earlier alpha14 version. Changes for kagent v1.0.1:
//   - config.MaterializeFromEnv was replaced by config.MaterializeFromBootstrap(ctx, dir): the
//     runtime fetches its immutable bootstrap bundle from the control plane (from
//     go/adk/pkg/config/config_materialize.go and go/core/test/byoa2a/main.go at v1.0.1).
//   - The session store follows ADKAgentConfig.session_db_url (sqlite on the actor's DurableDir)
//     like go/adk/cmd/main.go does; without it the code falls back to in-memory state.
//
// Notes:
//   - This image mixes adka2a.NewExecutor with kagent's TaskStore. It ran on the Platform on 2026-12-11
//     (chat, suspend, durable session). HITL continuations were not run. kagent's own Go runtime uses
//     a2a.NewKAgentExecutor instead.
//   - Model calls need an EgressPolicy for the gateway and a ModelConfig on the Agent (see harness-and-agent.yaml).
//   - Build against the SAME kagent version as the controller: mixed versions are not supported
//     (docs/architecture/configuration-and-compilation.md: "Bootstrap requires matching controller
//     and runtime images").
package main

import (
	"cmp"
	"context"
	"fmt"
	"os"

	a2atype "github.com/a2aproject/a2a-go/v2/a2a"

	"google.golang.org/adk/v2/model/openaimodel"
	"google.golang.org/adk/v2/runner"
	"google.golang.org/adk/v2/server/adka2a/v2"
	adksession "google.golang.org/adk/v2/session"

	"github.com/kagent-dev/kagent/go/adk/pkg/app"
	"github.com/kagent-dev/kagent/go/adk/pkg/config"
	"github.com/kagent-dev/kagent/go/adk/pkg/session"
	configv1 "github.com/kagent-dev/kagent/go/api/gen/kagent/config/v1"
	"github.com/kagent-dev/kagent/go/pkg/logging"
)

// modelSettings picks the OpenAI-compatible endpoint. The agent never holds a key: kagent's egress
// adds the gateway's virtual key outside the sandbox. Env values come from Harness.spec.env (literals).
func modelSettings(cfg *configv1.ADKConfig) (name, baseURL string) {
	name = cmp.Or(os.Getenv("MODEL_NAME"), "gpt-oss:120b")
	baseURL = os.Getenv("OPENAI_BASE_URL")
	if m := cfg.GetAgent().GetModel(); m != nil {
		name = cmp.Or(m.GetModel(), name)
		if o := m.GetOpenai(); o != nil {
			baseURL = cmp.Or(o.GetBaseUrl(), baseURL)
		}
	}
	return name, baseURL
}

func run() error {
	ctx := context.Background()

	// 1. BYO contract, part 1: fetch and verify the bootstrap bundle, write /config/*.
	if err := config.MaterializeFromBootstrap(ctx, "/config"); err != nil {
		return fmt.Errorf("bootstrap: %w", err)
	}
	cfg, err := config.LoadAgentConfig("/config/config.json")
	if err != nil {
		return err
	}
	rt := config.ProcessConfig(cfg)

	logger, err := logging.New(os.Stderr, cmp.Or(rt.GetLogLevel(), "info"))
	if err != nil {
		return err
	}

	// 2. Your loop: here a plain llmagent. This is the part a BYO author owns.
	modelName, baseURL := modelSettings(cfg)
	m, err := openaimodel.NewModel(ctx, modelName, &openaimodel.ClientConfig{
		BaseURL: baseURL,
		API:     openaimodel.APIChatCompletions,
	})
	if err != nil {
		return fmt.Errorf("model: %w", err)
	}
	name := cmp.Or(rt.GetName(), cfg.GetAgent().GetName(), "adk-go-byo")
	// newLoop (agent.go) builds the llmagent: Part B adds a function tool, a before_tool callback and a state write.
	root, err := newLoop(m, name,
		cmp.Or(cfg.GetAgent().GetDescription(), "Custom ADK Go agent running as a kagent byo harness."),
		cmp.Or(cfg.GetAgent().GetInstruction(), "You are a concise assistant."))
	if err != nil {
		return fmt.Errorf("agent: %w", err)
	}

	// 3. Sessions: durable (sqlite on /data, a DurableDir) when the compiler set session_db_url.
	var sessions adksession.Service = adksession.InMemoryService()
	if svc, err := session.NewService(cfg.GetAgent().GetSessionDbUrl()); err != nil {
		return fmt.Errorf("session store: %w", err)
	} else if svc != nil {
		sessions = svc
		logger.Info("durable session store", "url", cfg.GetAgent().GetSessionDbUrl())
	} else {
		logger.Warn("no session_db_url: in-memory sessions, state is lost when the Actor is replaced")
	}

	executor := adka2a.NewExecutor(adka2a.ExecutorConfig{
		RunnerConfig: runner.Config{AppName: name, Agent: root, SessionService: sessions},
	})

	// 4. BYO contract, part 2: A2A server + private TaskStore + /readyz come from app.New.
	application, err := app.New(app.AppConfig{
		ControlPlaneURL:  rt.GetControlPlaneUrl(),
		MaxContentLength: ptrOrNil(rt.GetMaxContentLength()),
		AgentCard: a2atype.AgentCard{
			Name:         name,
			Version:      "v0",
			Capabilities: a2atype.AgentCapabilities{Streaming: true},
		},
		Port:    fmt.Sprint(cmp.Or(rt.GetPort(), 80)),
		AppName: name,
		Logger:  logger,
	}, executor)
	if err != nil {
		return fmt.Errorf("a2a app: %w", err)
	}
	return application.Run()
}

func ptrOrNil(v int64) *int64 {
	if v == 0 {
		return nil
	}
	return &v
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
