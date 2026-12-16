package main

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// provider is one model provider bootstrap.sh knows, in the order it looks for keys.
type provider struct{ Name, KeyVar string }

var providers = []provider{
	{"ollama", "OLLAMA_API_KEY"},
	{"openai", "OPENAI_API_KEY"},
	{"anthropic", "ANTHROPIC_API_KEY"},
	{"gemini", "GEMINI_API_KEY"},
	{"openrouter", "OPENROUTER_API_KEY"},
}

// environment answers "is this variable set?" the way bootstrap.sh does: the shell first, then the
// env file. It never hands a value to the view; the TUI only shows whether a key was found.
type environment struct {
	file   string
	values map[string]string
}

var envLine = regexp.MustCompile(`^\s*(?:export\s+)?([A-Za-z_][A-Za-z0-9_]*)=(.*)$`)

func loadEnvironment(file string) environment {
	e := environment{file: file, values: map[string]string{}}
	f, err := os.Open(file)
	if err != nil {
		return e
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		m := envLine.FindStringSubmatch(sc.Text())
		if m == nil {
			continue
		}
		v := m[2]
		if len(v) >= 2 && (v[0] == '"' && v[len(v)-1] == '"' || v[0] == '\'' && v[len(v)-1] == '\'') {
			v = v[1 : len(v)-1]
		}
		e.values[m[1]] = v // the last line wins, as in bootstrap.sh
	}
	return e
}

func (e environment) get(name string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return e.values[name]
}

func (e environment) has(name string) bool { return e.get(name) != "" }

// platformRoot is course/platform: PLATFORM_ROOT (set by bootstrap-tui.sh), else the parent of the
// current directory when that holds platform-lock.json, else the current directory.
func platformRoot() string {
	if r := os.Getenv("PLATFORM_ROOT"); r != "" {
		return r
	}
	wd, _ := os.Getwd()
	for _, d := range []string{wd, filepath.Dir(wd)} {
		if _, err := os.Stat(filepath.Join(d, "platform-lock.json")); err == nil {
			return d
		}
	}
	return wd
}

// hostPort reads access.hostPort from platform-lock.json (8080 when it cannot be read).
func hostPort(root string) string {
	b, err := os.ReadFile(filepath.Join(root, "platform-lock.json"))
	if err != nil {
		return "8080"
	}
	var lock struct {
		Access struct {
			HostPort json.Number `json:"hostPort"`
		} `json:"access"`
	}
	if json.Unmarshal(b, &lock) != nil || strings.TrimSpace(lock.Access.HostPort.String()) == "" {
		return "8080"
	}
	return lock.Access.HostPort.String()
}
