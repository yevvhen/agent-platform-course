package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func key(code rune, text string) tea.KeyPressMsg { return tea.KeyPressMsg{Code: code, Text: text} }

func testEnv(t *testing.T, content string) environment {
	t.Helper()
	for _, p := range providers {
		t.Setenv(p.KeyVar, "")
	}
	for _, v := range []string{"LLM_PROVIDER", "LLM_MODEL", "LLM_EXTRA_PROVIDERS", "LLM_MODEL_GEMINI", "LLM_MODEL_ANTHROPIC", "WORKERS", "HARNESS_PI_GO", "TS_OAUTH_CLIENT_ID", "TS_OAUTH_CLIENT_SECRET"} {
		t.Setenv(v, "")
	}
	f := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(f, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return loadEnvironment(f)
}

func TestEnvFileLastLineWinsAndQuotes(t *testing.T) {
	env := testEnv(t, "OLLAMA_API_KEY=\nGEMINI_API_KEY=one\nexport GEMINI_API_KEY=\"two\"\n# WORKERS=9\nWORKERS=3\n")
	if env.has("OLLAMA_API_KEY") {
		t.Error("an empty value counts as not set")
	}
	if got := env.get("GEMINI_API_KEY"); got != "two" {
		t.Errorf("GEMINI_API_KEY = %q, want two", got)
	}
	if got := env.get("WORKERS"); got != "3" {
		t.Errorf("WORKERS = %q, want 3", got)
	}
	t.Setenv("WORKERS", "5")
	if got := env.get("WORKERS"); got != "5" {
		t.Errorf("the shell must win: WORKERS = %q", got)
	}
}

func TestDefaultProviderIsFirstWithKey(t *testing.T) {
	env := testEnv(t, "GEMINI_API_KEY=k\nOPENROUTER_API_KEY=k\n")
	if got := providers[defaultProvider(env)].Name; got != "gemini" {
		t.Errorf("provider = %s, want gemini", got)
	}
	t.Setenv("LLM_PROVIDER", "openrouter")
	if got := providers[defaultProvider(env)].Name; got != "openrouter" {
		t.Errorf("LLM_PROVIDER must win: %s", got)
	}
}

func TestFormNeverShowsAKey(t *testing.T) {
	const secret = "sk-test-SECRET-123"
	env := testEnv(t, "OLLAMA_API_KEY="+secret+"\n")
	var m tea.Model = newModel(t.TempDir(), env, "", false)
	for i := 0; i < 2; i++ { // cluster, provider, then the key row
		m, _ = m.Update(key(tea.KeyTab, ""))
	}
	for _, r := range "typed-KEY-456" {
		m, _ = m.Update(key(r, string(r)))
	}
	view := m.View().Content
	for _, s := range []string{secret, "typed-KEY-456"} {
		if strings.Contains(view, s) {
			t.Errorf("the view shows a key value (%q)", s)
		}
	}
	if !strings.Contains(view, "OLLAMA_API_KEY found") {
		t.Error("the view should say the key was found")
	}
	if got := m.(model).choices().key; got != "typed-KEY-456" {
		t.Errorf("typed key = %q", got)
	}
}

func TestFormNavigationAndToggles(t *testing.T) {
	var m tea.Model = newModel(t.TempDir(), testEnv(t, ""), "", false)
	m, _ = m.Update(key(tea.KeyTab, "")) // provider
	m, _ = m.Update(key(tea.KeyRight, ""))
	if got := m.(model).choices().provider; got != "openai" {
		t.Errorf("provider after right = %s", got)
	}
	m, _ = m.Update(key(tea.KeyLeft, ""))
	m, _ = m.Update(key(tea.KeyLeft, ""))
	if got := m.(model).choices().provider; got != "openrouter" {
		t.Errorf("provider must wrap around: %s", got)
	}
	for m.(model).current().kind != rowPiGo {
		m, _ = m.Update(key(tea.KeyTab, ""))
	}
	m, _ = m.Update(key(tea.KeySpace, " "))
	if !m.(model).choices().piGo {
		t.Error("space must toggle pi-go")
	}
}

func TestInvalidWorkersBlocksInstall(t *testing.T) {
	mm := newModel(t.TempDir(), testEnv(t, ""), "", false)
	mm.workers.SetValue("0")
	var m tea.Model = mm
	for m.(model).current().kind != rowInstall {
		m, _ = m.Update(key(tea.KeyTab, ""))
	}
	m, cmd := m.Update(key(tea.KeyEnter, ""))
	if m.(model).stage != stageForm || cmd != nil || m.(model).formErr == "" {
		t.Errorf("install must not start: stage=%v err=%q", m.(model).stage, m.(model).formErr)
	}
}

func TestChildEnv(t *testing.T) {
	env := childEnv([]string{"PATH=/bin"}, choices{cluster: "demo", provider: "gemini", keyVar: "GEMINI_API_KEY", key: "k", workers: "2", piGo: true}, "/x/.env")
	joined := "\n" + strings.Join(env, "\n") + "\n"
	for _, want := range []string{"CLUSTER=demo", "ENV_FILE=/x/.env", "LLM_PROVIDER=gemini", "GEMINI_API_KEY=k", "WORKERS=2", "HARNESS_PI_GO=true", "PATH=/bin"} {
		if !strings.Contains(joined, "\n"+want+"\n") {
			t.Errorf("missing %s", want)
		}
	}
	if !strings.Contains(joined, "\nLLM_EXTRA_PROVIDERS=none\n") {
		t.Error("no extra provider must be passed as none, or bootstrap.sh adds every provider with a key")
	}
	if strings.Contains(joined, "LLM_MODEL=") {
		t.Error("an empty model must not be passed: it would override the provider's default")
	}
}

func TestParseStep(t *testing.T) {
	if n, txt, ok := parseStep("==> 2/4 ArgoCD v3.6.4"); !ok || n != 2 || txt != "ArgoCD v3.6.4" {
		t.Errorf("got %d %q %v", n, txt, ok)
	}
	if _, _, ok := parseStep("==>     no PLATFORM_REPO_URL: Gitea"); ok {
		t.Error("a note is not a step")
	}
}

func TestParseAppsAndFinish(t *testing.T) {
	raw := []byte(`{"items":[
	 {"metadata":{"name":"kagent","annotations":{"argocd.argoproj.io/sync-wave":"6"}},"status":{"sync":{"status":"OutOfSync"},"health":{"status":"Missing"}}},
	 {"metadata":{"name":"platform"},"status":{"sync":{"status":"Synced"},"health":{"status":"Healthy"}}},
	 {"metadata":{"name":"namespaces","annotations":{"argocd.argoproj.io/sync-wave":"-1"}},"status":{}}]}`)
	apps, err := parseApps(raw)
	if err != nil {
		t.Fatal(err)
	}
	if apps[0].Name != "namespaces" || apps[2].Name != "kagent" || apps[0].Sync != "Unknown" {
		t.Errorf("order or defaults wrong: %+v", apps)
	}
	if countReady(apps) != 1 {
		t.Errorf("ready = %d", countReady(apps))
	}
	mm := newModel(t.TempDir(), testEnv(t, ""), "demo", true)
	var m tea.Model = mm
	m, _ = m.Update(appsMsg{apps: apps})
	if m.(model).finished {
		t.Error("not finished while an Application is not ready")
	}
	for i := range apps {
		apps[i].Sync, apps[i].Health = "Synced", "Healthy"
	}
	m, _ = m.Update(appsMsg{apps: apps})
	if !m.(model).finished || !strings.Contains(m.View().Content, "http://kagent.localhost:8080") {
		t.Error("finished view must show the addresses")
	}
}

func TestExtraProviders(t *testing.T) {
	env := testEnv(t, "OLLAMA_API_KEY=a\nANTHROPIC_API_KEY=b\nGEMINI_API_KEY=c\nLLM_MODEL_GEMINI=gemini-x\n")
	var m tea.Model = newModel(t.TempDir(), env, "", false)
	c := m.(model).choices()
	if c.provider != "ollama" || len(c.extras) != 2 || c.extras[0].name != "anthropic" || c.extras[1] != (extraChoice{"gemini", "gemini-x"}) {
		t.Fatalf("default ollama with two extras expected: %+v", c)
	}
	// Make gemini the default: it leaves the extras, ollama joins them.
	m, _ = m.Update(key(tea.KeyTab, ""))
	for m.(model).choices().provider != "gemini" {
		m, _ = m.Update(key(tea.KeyRight, ""))
	}
	c = m.(model).choices()
	if len(c.extras) != 2 || c.extras[0].name != "ollama" || c.extras[1].name != "anthropic" {
		t.Fatalf("extras after the change: %+v", c.extras)
	}
	// Turn ollama off with space and give anthropic a model.
	for m.(model).current() != (row{kind: rowExtra, provider: 0}) {
		m, _ = m.Update(key(tea.KeyTab, ""))
	}
	m, _ = m.Update(key(tea.KeySpace, " "))
	m, _ = m.Update(key(tea.KeyTab, ""))
	for _, r := range "claude-x" {
		m, _ = m.Update(key(r, string(r)))
	}
	c = m.(model).choices()
	if len(c.extras) != 1 || c.extras[0] != (extraChoice{"anthropic", "claude-x"}) {
		t.Fatalf("extras after toggle and typing: %+v", c.extras)
	}
	joined := "\n" + strings.Join(childEnv(nil, c, "/x/.env"), "\n") + "\n"
	for _, want := range []string{"LLM_PROVIDER=gemini", "LLM_EXTRA_PROVIDERS=anthropic", "LLM_MODEL_ANTHROPIC=claude-x"} {
		if !strings.Contains(joined, "\n"+want+"\n") {
			t.Errorf("missing %s in %s", want, joined)
		}
	}
	if view := m.View().Content; !strings.Contains(view, "anthropic-model-config") {
		t.Error("the form should name the ModelConfig of an extra provider")
	}
}
