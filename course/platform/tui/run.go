package main

import (
	"bufio"
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

type lineMsg string
type doneMsg struct{ err error }

var stepLine = regexp.MustCompile(`^==> ([1-4])/4 (.*)$`)

// parseStep reports the step number and title of a bootstrap.sh step line ("==> 2/4 ArgoCD v3.6.4").
func parseStep(line string) (int, string, bool) {
	m := stepLine.FindStringSubmatch(line)
	if m == nil {
		return 0, "", false
	}
	n, _ := strconv.Atoi(m[1])
	return n, m[2], true
}

// choices is what the form collected. key is the only secret and only ever goes to the child's
// environment.
type choices struct {
	cluster, provider, keyVar, key, model, workers string
	piGo                                           bool
	extras                                         []extraChoice
}

// extraChoice is a provider that runs beside the default one, with its own ModelConfig.
type extraChoice struct{ name, model string }

// childEnv is the environment bootstrap.sh runs with: the caller's own, plus the choices. A variable
// in the shell wins over the env file inside bootstrap.sh, so these override the file.
func childEnv(base []string, c choices, envFile string) []string {
	env := append([]string{}, base...)
	set := func(k, v string) { env = append(env, k+"="+v) }
	set("CLUSTER", c.cluster)
	set("ENV_FILE", envFile)
	set("LLM_PROVIDER", c.provider)
	if c.model != "" {
		set("LLM_MODEL", c.model)
	}
	if c.key != "" {
		set(c.keyVar, c.key)
	}
	// Always say which extra providers to add, so the form and not the env file decides.
	names := make([]string, 0, len(c.extras))
	for _, e := range c.extras {
		names = append(names, e.name)
		if e.model != "" {
			set(modelVar(e.name), e.model)
		}
	}
	if len(names) == 0 {
		names = []string{"none"}
	}
	set("LLM_EXTRA_PROVIDERS", strings.Join(names, ","))
	set("WORKERS", c.workers)
	set("HARNESS_PI_GO", strconv.FormatBool(c.piGo))
	return env
}

// startBootstrap runs bootstrap/bootstrap.sh and sends each output line, then one doneMsg.
func startBootstrap(ctx context.Context, root string, env []string, ch chan<- tea.Msg) tea.Cmd {
	return func() tea.Msg {
		cmd := exec.CommandContext(ctx, "bash", filepath.Join(root, "bootstrap", "bootstrap.sh"))
		cmd.Dir = root
		cmd.Env = env
		cmd.Stdin = nil
		// One process group, so quitting the TUI also stops kind, kubectl and curl started by the script.
		cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
		cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM) }
		cmd.WaitDelay = 5 * time.Second
		pr, pw, err := os.Pipe()
		if err != nil {
			return doneMsg{err}
		}
		cmd.Stdout, cmd.Stderr = pw, pw
		if err := cmd.Start(); err != nil {
			pw.Close()
			pr.Close()
			return doneMsg{err}
		}
		pw.Close()
		go func() {
			r := bufio.NewReader(pr)
			for {
				line, err := r.ReadString('\n')
				if s := ansi.Strip(trimEOL(line)); s != "" {
					ch <- lineMsg(s)
				}
				if err != nil {
					break
				}
			}
			io.Copy(io.Discard, pr)
			pr.Close()
			ch <- doneMsg{cmd.Wait()}
		}()
		return nil
	}
}

func trimEOL(s string) string {
	for len(s) > 0 && (s[len(s)-1] == '\n' || s[len(s)-1] == '\r') {
		s = s[:len(s)-1]
	}
	return s
}

func waitFor(ch <-chan tea.Msg) tea.Cmd { return func() tea.Msg { return <-ch } }
