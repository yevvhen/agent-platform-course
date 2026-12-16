// Day 1 / L1.6: the hello agent as ADK Go code. Its model calls go through agentgateway.
//
// What this shows:
//   - openaimodel.ClientConfig.BaseURL points the OpenAI client at agentgateway instead of a provider.
//   - The gateway holds the provider key. This process holds only a virtual key of the gateway, which the
//     OpenAI client reads from OPENAI_API_KEY.
//   - functiontool.New turns a plain Go function into a tool.
//
// Run it (README.md, step 2 sets the three variables):
//
//	OPENAI_BASE_URL=http://127.0.0.1:8081/v1 OPENAI_API_KEY=<virtual key> OPENAI_MODEL=<model> go run . console
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/agent/llmagent"
	"google.golang.org/adk/v2/cmd/launcher"
	"google.golang.org/adk/v2/cmd/launcher/full"
	"google.golang.org/adk/v2/model/openaimodel"
	"google.golang.org/adk/v2/tool"
	"google.golang.org/adk/v2/tool/functiontool"
)

type clusterInput struct {
	Name string `json:"name"`
}

type clusterOutput struct {
	Summary string `json:"summary"`
}

// describeCluster is a stand-in for a real lookup.
func describeCluster(_ agent.Context, in clusterInput) (clusterOutput, error) {
	return clusterOutput{Summary: fmt.Sprintf("cluster %q: 1 control-plane node, kind, gVisor workers", in.Name)}, nil
}

func main() {
	ctx := context.Background()

	baseURL := os.Getenv("OPENAI_BASE_URL") // the gateway's model listener, e.g. http://127.0.0.1:8081/v1
	if baseURL == "" {
		log.Fatal("set OPENAI_BASE_URL to the agentgateway /v1 endpoint")
	}
	modelName := os.Getenv("OPENAI_MODEL") // a model your provider serves: the one in default-model-config
	if modelName == "" {
		log.Fatal("set OPENAI_MODEL to the model of default-model-config")
	}

	m, err := openaimodel.NewModel(ctx, modelName, &openaimodel.ClientConfig{
		BaseURL: baseURL,
		API:     openaimodel.APIChatCompletions,
	})
	if err != nil {
		log.Fatalf("model: %v", err)
	}

	clusterTool, err := functiontool.New(functiontool.Config{
		Name:        "describe_cluster",
		Description: "Returns a one-line description of a named cluster.",
	}, describeCluster)
	if err != nil {
		log.Fatalf("tool: %v", err)
	}

	a, err := llmagent.New(llmagent.Config{
		Name:        "day1_hello",
		Model:       m,
		Description: "Day 1 hello agent.",
		Instruction: "Answer briefly. Call describe_cluster when asked about a cluster.",
		Tools:       []tool.Tool{clusterTool},
	})
	if err != nil {
		log.Fatalf("agent: %v", err)
	}

	l := full.NewLauncher()
	cfg := &launcher.Config{AgentLoader: agent.NewSingleLoader(a)}
	if err := l.Execute(ctx, cfg, os.Args[1:]); err != nil {
		log.Fatalf("run failed: %v\n\n%s", err, l.CommandLineSyntax())
	}
}
