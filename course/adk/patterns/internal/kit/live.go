package kit

import (
	"context"
	"errors"
	"os"

	"google.golang.org/adk/v2/model"
	"google.golang.org/adk/v2/model/openaimodel"
)

// defaultGateway is the Platform's model route as seen from inside the cluster. From a laptop, open a
// port-forward to svc/agentgateway-proxy and set OPENAI_BASE_URL to it (see README).
const defaultGateway = "http://agentgateway-proxy.agentgateway-system.svc.cluster.local/v1"

// liveModel returns the model every agent gets with -live: an OpenAI-compatible client for the Platform's
// gateway. MODEL_NAME is the model the Platform serves. OPENAI_API_KEY is a virtual key of the gateway, read
// from the environment by the client; it is not a provider key and it is never written to a file.
func liveModel(ctx context.Context) (model.LLM, string, error) {
	name := os.Getenv("MODEL_NAME")
	if name == "" {
		return nil, "", errors.New("live mode: set MODEL_NAME to the model your Platform serves " +
			"(kubectl get modelconfig default-model-config -n kagent -o jsonpath='{.spec.model}')")
	}
	base := os.Getenv("OPENAI_BASE_URL")
	if base == "" {
		base = defaultGateway
	}
	m, err := openaimodel.NewModel(ctx, name, &openaimodel.ClientConfig{
		BaseURL: base,
		API:     openaimodel.APIChatCompletions,
	})
	if err != nil {
		return nil, "", err
	}
	return m, name + " at " + base, nil
}
