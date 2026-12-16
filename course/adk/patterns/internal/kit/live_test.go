package kit

import (
	"context"
	"strings"
	"testing"
)

func TestLiveModelNeedsAModelName(t *testing.T) {
	t.Setenv("MODEL_NAME", "")
	if _, _, err := liveModel(context.Background()); err == nil || !strings.Contains(err.Error(), "MODEL_NAME") {
		t.Fatalf("want an error that names MODEL_NAME, got %v", err)
	}
}

func TestLiveModelUsesTheGatewayByDefault(t *testing.T) {
	t.Setenv("MODEL_NAME", "some-model")
	t.Setenv("OPENAI_BASE_URL", "")
	t.Setenv("OPENAI_API_KEY", "not-a-real-key")
	m, where, err := liveModel(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if m == nil || !strings.Contains(where, "some-model") || !strings.Contains(where, defaultGateway) {
		t.Fatalf("unexpected model description %q", where)
	}
}

func TestLiveModelTakesTheBaseURLFromTheEnvironment(t *testing.T) {
	t.Setenv("MODEL_NAME", "some-model")
	t.Setenv("OPENAI_BASE_URL", "http://localhost:18080/v1")
	t.Setenv("OPENAI_API_KEY", "not-a-real-key")
	if _, where, err := liveModel(context.Background()); err != nil || !strings.Contains(where, "localhost:18080") {
		t.Fatalf("want the base URL from the environment, got %q, %v", where, err)
	}
}
