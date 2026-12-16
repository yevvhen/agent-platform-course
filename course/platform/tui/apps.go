package main

import (
	"context"
	"encoding/json"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
)

// app is one ArgoCD Application as the watch screen shows it.
type app struct {
	Name   string
	Wave   int
	Sync   string
	Health string
}

func (a app) ready() bool { return a.Sync == "Synced" && a.Health == "Healthy" }

type appsMsg struct {
	apps []app
	err  error
}

type pollMsg struct{}

// parseApps reads `kubectl get applications -o json` and sorts by wave, then by name.
func parseApps(raw []byte) ([]app, error) {
	var list struct {
		Items []struct {
			Metadata struct {
				Name        string            `json:"name"`
				Annotations map[string]string `json:"annotations"`
			} `json:"metadata"`
			Status struct {
				Sync   struct{ Status string } `json:"sync"`
				Health struct{ Status string } `json:"health"`
			} `json:"status"`
		} `json:"items"`
	}
	if err := json.Unmarshal(raw, &list); err != nil {
		return nil, err
	}
	apps := make([]app, 0, len(list.Items))
	for _, it := range list.Items {
		wave, _ := strconv.Atoi(it.Metadata.Annotations["argocd.argoproj.io/sync-wave"])
		a := app{Name: it.Metadata.Name, Wave: wave, Sync: it.Status.Sync.Status, Health: it.Status.Health.Status}
		if a.Sync == "" {
			a.Sync = "Unknown"
		}
		if a.Health == "" {
			a.Health = "Unknown"
		}
		apps = append(apps, a)
	}
	sort.Slice(apps, func(i, j int) bool {
		if apps[i].Wave != apps[j].Wave {
			return apps[i].Wave < apps[j].Wave
		}
		return apps[i].Name < apps[j].Name
	})
	return apps, nil
}

func countReady(apps []app) int {
	n := 0
	for _, a := range apps {
		if a.ready() {
			n++
		}
	}
	return n
}

// fetchApps asks the cluster once. It has its own timeout, so a cluster that does not answer cannot
// hold the next poll back.
func fetchApps(parent context.Context, kubeContext string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(parent, 10*time.Second)
		defer cancel()
		out, err := exec.CommandContext(ctx, "kubectl", "--context", kubeContext,
			"get", "applications.argoproj.io", "-n", "argocd", "-o", "json").Output()
		if err != nil {
			msg := err.Error()
			if ee, ok := err.(*exec.ExitError); ok && len(ee.Stderr) > 0 {
				msg = strings.TrimSpace(strings.SplitN(string(ee.Stderr), "\n", 2)[0])
			}
			return appsMsg{err: errString(msg)}
		}
		apps, err := parseApps(out)
		return appsMsg{apps: apps, err: err}
	}
}

func pollAfter(d time.Duration) tea.Cmd {
	return tea.Tick(d, func(time.Time) tea.Msg { return pollMsg{} })
}

type errString string

func (e errString) Error() string { return string(e) }
