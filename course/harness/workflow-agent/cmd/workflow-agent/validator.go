// The validator: the harness's own parser and graph builder, offered without starting an agent.
//
//	workflow-agent validate FILE [-input TEXT] [-reply TEXT]   check a document (and run one offline turn)
//	workflow-agent mcp [-addr :8080]                           the same checks as an MCP server (Streamable HTTP, /mcp)
//
// Both use newRegistry with the offline stub model, so a document that passes here is one the same
// image accepts at start. Nothing in this file calls a model or the network on its own; a document
// that names mcp_servers makes Build connect to them, which is bounded by the timeout.
package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"iter"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	adkagent "google.golang.org/adk/v2/agent"
	adkmodel "google.golang.org/adk/v2/model"
	"google.golang.org/adk/v2/runner"
	adksession "google.golang.org/adk/v2/session"
	"google.golang.org/genai"

	"example.invalid/course/workflow-agent/internal/declarative"
)

//go:embed reference.md
var agentSystemReference string

const (
	maxDocumentBytes = 256 * 1024 // the size of kagent's config bundle, the channel a document travels in
	checkTimeout     = 30 * time.Second
)

// checkResult is what both tools answer. Stage is where the document failed: "parse" (YAML, unknown
// keys, field rules, names), "build" (the ADK engine's graph rules) or "run" (one offline turn).
type checkResult struct {
	Valid  bool     `json:"valid"`
	Stage  string   `json:"stage,omitempty"`
	Error  string   `json:"error,omitempty"`
	Root   string   `json:"root,omitempty"`
	Agents []string `json:"agents,omitempty"`
	Ran    []string `json:"ran,omitempty"`
	Final  string   `json:"final,omitempty"`
}

// fixedModel answers every model call with the same text.
type fixedModel struct{ reply string }

func (m fixedModel) Name() string { return "fixed" }

func (m fixedModel) Capabilities() adkmodel.Capabilities { return adkmodel.Capabilities{} }

func (m fixedModel) GenerateContent(context.Context, *adkmodel.LLMRequest, bool) iter.Seq2[*adkmodel.LLMResponse, error] {
	return func(yield func(*adkmodel.LLMResponse, error) bool) {
		yield(&adkmodel.LLMResponse{Content: genai.NewContentFromText(m.reply, genai.RoleModel), TurnComplete: true}, nil)
	}
}

// buildOffline parses and builds a document the way the image does at start, on an offline model.
func buildOffline(ctx context.Context, document, modelReply string) (*declarative.System, checkResult) {
	if len(document) > maxDocumentBytes {
		return nil, checkResult{Stage: "parse", Error: fmt.Sprintf("the document is %d bytes; the limit is %d", len(document), maxDocumentBytes)}
	}
	workspace, err := os.MkdirTemp("", "workflow-check-")
	if err != nil {
		return nil, checkResult{Stage: "parse", Error: err.Error()}
	}
	defer os.RemoveAll(workspace)
	reg, err := newRegistry(nil, settings{StubModel: true, Workspace: workspace})
	if err != nil {
		return nil, checkResult{Stage: "parse", Error: err.Error()}
	}
	if modelReply != "" {
		reg.SetModelResolver(func(context.Context, string) (adkmodel.LLM, error) { return fixedModel{reply: modelReply}, nil })
	}
	spec, err := reg.ParseDocument([]byte(document), "")
	if err != nil {
		return nil, checkResult{Stage: "parse", Error: err.Error()}
	}
	res := checkResult{}
	for _, a := range spec.Agents {
		res.Agents = append(res.Agents, a.Name)
	}
	system, err := declarative.Build(ctx, spec, reg)
	if err != nil {
		res.Stage, res.Error = "build", err.Error()
		return nil, res
	}
	res.Valid, res.Root = true, system.Root().Name()
	return system, res
}

// validateDocument is the validate_agent_system tool.
func validateDocument(ctx context.Context, document string) checkResult {
	ctx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()
	system, res := buildOffline(ctx, document, "")
	if system != nil {
		_ = system.Close()
	}
	return res
}

// dryRunDocument is the dry_run_agent_system tool: one user message through the root agent.
func dryRunDocument(ctx context.Context, document, input, modelReply string) checkResult {
	ctx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()
	system, res := buildOffline(ctx, document, modelReply)
	if system == nil {
		return res
	}
	defer system.Close()
	fail := func(err error) checkResult {
		res.Valid, res.Stage, res.Error = false, "run", err.Error()
		return res
	}
	sessions := adksession.InMemoryService()
	created, err := sessions.Create(ctx, &adksession.CreateRequest{AppName: "check", UserID: "user"})
	if err != nil {
		return fail(err)
	}
	r, err := runner.New(runner.Config{AppName: "check", Agent: system.Root(), SessionService: sessions})
	if err != nil {
		return fail(err)
	}
	content := genai.NewContentFromText(input, genai.RoleUser)
	for ev, err := range r.Run(ctx, "user", created.Session.ID(), content, adkagent.RunConfig{}) {
		if err != nil {
			return fail(err)
		}
		who := ev.Author
		if ev.NodeInfo != nil && ev.NodeInfo.Path != "" {
			last := ev.NodeInfo.Path[strings.LastIndex(ev.NodeInfo.Path, "/")+1:]
			if at := strings.Index(last, "@"); at >= 0 {
				last = last[:at]
			}
			who = last
		}
		if n := len(res.Ran); who != "" && (n == 0 || res.Ran[n-1] != who) {
			res.Ran = append(res.Ran, who)
		}
		if ev.Content != nil {
			for _, p := range ev.Content.Parts {
				if p != nil && p.Text != "" {
					res.Final = p.Text
				}
			}
		}
	}
	return res
}

func toolResult(res checkResult) (*mcp.CallToolResult, checkResult, error) {
	text, err := json.MarshalIndent(res, "", "  ")
	if err != nil {
		return nil, res, err
	}
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(text)}}}, res, nil
}

func newValidatorServer() *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{Name: "workflow-validator", Version: "adk.declarative/v0.2"}, nil)
	type validateArgs struct {
		Document string `json:"document" jsonschema:"the whole AgentSystem document as YAML text"`
	}
	mcp.AddTool(server, &mcp.Tool{
		Name:        "validate_agent_system",
		Description: "Check an adk.declarative/v0.2 AgentSystem document (a workflow agent) with the workflow harness's own parser and graph builder, without starting an agent. Returns valid true, or the stage (parse or build) and the engine's message with the field path. Call it before a workflow agent is applied.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, a validateArgs) (*mcp.CallToolResult, checkResult, error) {
		return toolResult(validateDocument(ctx, a.Document))
	})
	type dryRunArgs struct {
		Document   string `json:"document" jsonschema:"the whole AgentSystem document as YAML text"`
		Input      string `json:"input" jsonschema:"the user's message for this one turn"`
		ModelReply string `json:"model_reply,omitempty" jsonschema:"optional: every model call answers with exactly this text, for example the label a classifier should return; empty means each model echoes its input"`
	}
	mcp.AddTool(server, &mcp.Tool{
		Name:        "dry_run_agent_system",
		Description: "Run one turn of an AgentSystem document on an offline model: no provider is called and nothing is stored. Returns the nodes that ran, in order, and the final text, or the stage and error. Run it once per route of a workflow; it is the only check for a wrong CEL expression on a route.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, a dryRunArgs) (*mcp.CallToolResult, checkResult, error) {
		return toolResult(dryRunDocument(ctx, a.Document, a.Input, a.ModelReply))
	})
	type noArgs struct{}
	type referenceOut struct {
		Reference string `json:"reference"`
	}
	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_agent_system_reference",
		Description: "The format of an AgentSystem workflow document as this Platform's workflow harness accepts it: envelope, node types, edges, CEL, models, a complete example and the kagent Agent around it. Read it before writing a document.",
	}, func(context.Context, *mcp.CallToolRequest, noArgs) (*mcp.CallToolResult, referenceOut, error) {
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: agentSystemReference}}}, referenceOut{Reference: agentSystemReference}, nil
	})
	return server
}

// runValidatorMCP serves the tools over Streamable HTTP at /mcp, stateless, with /healthz for a probe.
func runValidatorMCP(args []string) error {
	fs := flag.NewFlagSet("mcp", flag.ContinueOnError)
	addr := fs.String("addr", ":8080", "listen address")
	if err := fs.Parse(args); err != nil {
		return err
	}
	server := newValidatorServer()
	mux := http.NewServeMux()
	mux.Handle("/mcp", mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return server }, &mcp.StreamableHTTPOptions{Stateless: true}))
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok\n")) })
	fmt.Fprintf(os.Stderr, "workflow-validator: MCP on %s/mcp\n", *addr)
	srv := &http.Server{Addr: *addr, Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	return srv.ListenAndServe()
}

// runValidateCLI checks one file: exit 0 and the result as JSON when valid, exit 1 otherwise.
func runValidateCLI(args []string) error {
	fs := flag.NewFlagSet("validate", flag.ContinueOnError)
	input := fs.String("input", "", "also run one offline turn with this user message")
	reply := fs.String("reply", "", "with -input: every model call answers with this text")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return errors.New("usage: workflow-agent validate [-input TEXT] [-reply TEXT] FILE")
	}
	data, err := os.ReadFile(fs.Arg(0))
	if err != nil {
		return err
	}
	var res checkResult
	if *input != "" {
		res = dryRunDocument(context.Background(), string(data), *input, *reply)
	} else {
		res = validateDocument(context.Background(), string(data))
	}
	out, _ := json.MarshalIndent(res, "", "  ")
	fmt.Println(string(out))
	if !res.Valid {
		return fmt.Errorf("%s: not valid (%s)", fs.Arg(0), res.Stage)
	}
	return nil
}
