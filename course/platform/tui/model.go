package main

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"charm.land/bubbles/v2/progress"
	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type stage int

const (
	stageForm stage = iota
	stageRun
	stageWatch
)

// The kinds of rows in the form. The form has one rowExtra per extra provider, so the number of rows
// depends on how many keys were found and on the default provider.
const (
	rowCluster = iota
	rowProvider
	rowKey
	rowModel
	rowExtra
	rowWorkers
	rowPiGo
	rowInstall
)

type row struct {
	kind     int
	provider int // rowExtra: index into providers
}

var (
	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("5"))
	focusStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("6"))
	dimStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	okStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("2"))
	warnStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("3"))
	errStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("1"))
)

var (
	clusterName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)
	wholeNumber = regexp.MustCompile(`^[1-9][0-9]*$`)
)

type model struct {
	root string
	env  environment
	port string

	stage         stage
	width, height int
	start         time.Time
	now           time.Time

	// form
	focus    int
	cluster  textinput.Model
	key      textinput.Model
	model    textinput.Model
	workers  textinput.Model
	provider int
	piGo     bool
	formErr  string
	// One entry per provider, used when it is an extra provider (it has a key and is not the default).
	extraOn    []bool
	extraModel []textinput.Model

	// run
	ctx     context.Context
	cancel  context.CancelFunc
	ch      chan tea.Msg
	lines   []string
	step    int
	stepTxt string
	runErr  error
	spinner spinner.Model

	// watch
	apps     []app
	pollErr  error
	polled   bool
	bar      progress.Model
	finished bool // every Application is Synced and Healthy
	failed   bool // bootstrap.sh failed; main exits non-zero
}

func newModel(root string, env environment, cluster string, watchOnly bool) model {
	ctx, cancel := context.WithCancel(context.Background())
	m := model{
		root: root, env: env, port: hostPort(root),
		ctx: ctx, cancel: cancel, ch: make(chan tea.Msg, 256),
		start: time.Now(), now: time.Now(),
		spinner: spinner.New(spinner.WithSpinner(spinner.MiniDot)),
		bar:     progress.New(progress.WithWidth(40)),
	}
	input := func(value, placeholder string, limit int) textinput.Model {
		t := textinput.New()
		t.Prompt = ""
		t.Placeholder = placeholder
		t.CharLimit = limit
		t.SetWidth(46)
		t.SetValue(value)
		return t
	}
	if cluster == "" {
		cluster = "platform"
	}
	workers := env.get("WORKERS")
	if workers == "" {
		workers = "1"
	}
	m.cluster = input(cluster, "platform", 40)
	m.key = input("", "", 300)
	m.key.EchoMode = textinput.EchoPassword
	m.model = input(env.get("LLM_MODEL"), "the provider's default model", 80)
	m.workers = input(workers, "1", 3)
	m.piGo = env.get("HARNESS_PI_GO") == "true"
	m.provider = defaultProvider(env)
	wanted := env.get("LLM_EXTRA_PROVIDERS")
	for _, p := range providers {
		on := wanted == "" || strings.Contains(","+wanted+",", ","+p.Name+",")
		m.extraOn = append(m.extraOn, on)
		m.extraModel = append(m.extraModel, input(env.get(modelVar(p.Name)), "the provider's default model", 80))
	}
	m.cluster.Focus()
	if watchOnly {
		m.stage = stageWatch
	}
	return m
}

// defaultProvider follows bootstrap.sh: LLM_PROVIDER, else the first provider whose key is found.
func defaultProvider(env environment) int {
	if want := env.get("LLM_PROVIDER"); want != "" {
		for i, p := range providers {
			if p.Name == want {
				return i
			}
		}
	}
	for i, p := range providers {
		if env.has(p.KeyVar) {
			return i
		}
	}
	return 0
}

func (m model) kubeContext() string { return "kind-" + m.cluster.Value() }

func (m model) Init() tea.Cmd {
	if m.stage == stageWatch {
		return tea.Batch(m.spinner.Tick, fetchApps(m.ctx, m.kubeContext()))
	}
	return textinput.Blink
}

// modelVar is the variable bootstrap.sh reads for an extra provider's model, e.g. LLM_MODEL_GEMINI.
func modelVar(provider string) string { return "LLM_MODEL_" + strings.ToUpper(provider) }

// extras lists the providers that can run beside the default one: a key was found and it is not the default.
func (m model) extras() []int {
	var out []int
	for i, p := range providers {
		if i != m.provider && m.env.has(p.KeyVar) {
			out = append(out, i)
		}
	}
	return out
}

func (m model) rows() []row {
	rows := []row{{kind: rowCluster}, {kind: rowProvider}, {kind: rowKey}, {kind: rowModel}}
	for _, i := range m.extras() {
		rows = append(rows, row{kind: rowExtra, provider: i})
	}
	return append(rows, row{kind: rowWorkers}, row{kind: rowPiGo}, row{kind: rowInstall})
}

// current is the focused row.
func (m model) current() row {
	rows := m.rows()
	return rows[min(m.focus, len(rows)-1)]
}

func (m *model) input(r row) *textinput.Model {
	switch r.kind {
	case rowCluster:
		return &m.cluster
	case rowKey:
		return &m.key
	case rowModel:
		return &m.model
	case rowExtra:
		return &m.extraModel[r.provider]
	case rowWorkers:
		return &m.workers
	}
	return nil
}

func (m *model) setFocus(index int) tea.Cmd {
	if in := m.input(m.current()); in != nil {
		in.Blur()
	}
	n := len(m.rows())
	m.focus = (index + n) % n
	if in := m.input(m.current()); in != nil {
		return in.Focus()
	}
	return nil
}

func (m model) choices() choices {
	p := providers[m.provider]
	c := choices{
		cluster: strings.TrimSpace(m.cluster.Value()), provider: p.Name, keyVar: p.KeyVar,
		key: strings.TrimSpace(m.key.Value()), model: strings.TrimSpace(m.model.Value()),
		workers: strings.TrimSpace(m.workers.Value()), piGo: m.piGo,
	}
	for _, i := range m.extras() {
		if m.extraOn[i] {
			c.extras = append(c.extras, extraChoice{providers[i].Name, strings.TrimSpace(m.extraModel[i].Value())})
		}
	}
	return c
}

func (m model) validate() string {
	c := m.choices()
	switch {
	case !clusterName.MatchString(c.cluster):
		return "Cluster: use lower-case letters, digits and '-'"
	case !wholeNumber.MatchString(c.workers):
		return "Workers: use a whole number, 1 or more"
	}
	return ""
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		m.now = time.Now()
		return m, cmd
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			m.cancel()
			return m, tea.Quit
		}
	}
	switch m.stage {
	case stageForm:
		return m.updateForm(msg)
	case stageRun:
		return m.updateRun(msg)
	default:
		return m.updateWatch(msg)
	}
}

func (m model) updateForm(msg tea.Msg) (tea.Model, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case "esc":
			m.cancel()
			return m, tea.Quit
		case "tab", "down":
			return m, m.setFocus(m.focus + 1)
		case "shift+tab", "up":
			return m, m.setFocus(m.focus - 1)
		case "left", "right", "space":
			cur := m.current()
			switch {
			case cur.kind == rowProvider:
				step := 1
				if key.String() == "left" {
					step = -1
				}
				m.provider = (m.provider + step + len(providers)) % len(providers)
				m.key.SetValue("")
				return m, nil
			case cur.kind == rowPiGo:
				m.piGo = !m.piGo
				return m, nil
			case cur.kind == rowExtra && key.String() == "space": // a model name has no spaces
				m.extraOn[cur.provider] = !m.extraOn[cur.provider]
				return m, nil
			}
		case "enter":
			if m.current().kind != rowInstall {
				return m, m.setFocus(m.focus + 1)
			}
			if m.formErr = m.validate(); m.formErr != "" {
				return m, nil
			}
			m.stage, m.start = stageRun, time.Now()
			env := childEnv(osEnviron(), m.choices(), m.env.file)
			m.key.SetValue("") // the key is in the child's environment now; drop it from the model
			return m, tea.Batch(m.spinner.Tick, startBootstrap(m.ctx, m.root, env, m.ch), waitFor(m.ch))
		}
	}
	if in := m.input(m.current()); in != nil {
		var cmd tea.Cmd
		*in, cmd = in.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m model) updateRun(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case lineMsg:
		line := string(msg)
		if n, txt, ok := parseStep(line); ok {
			m.step, m.stepTxt = n, txt
		}
		m.lines = append(m.lines, line)
		if len(m.lines) > 400 {
			m.lines = m.lines[len(m.lines)-400:]
		}
		return m, waitFor(m.ch)
	case doneMsg:
		if msg.err != nil {
			m.runErr, m.failed = msg.err, true
			return m, nil
		}
		m.stage = stageWatch
		return m, fetchApps(m.ctx, m.kubeContext())
	case tea.KeyPressMsg:
		if m.runErr != nil && (msg.String() == "q" || msg.String() == "esc" || msg.String() == "enter") {
			m.cancel()
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m model) updateWatch(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case appsMsg:
		m.polled, m.pollErr = true, msg.err
		if msg.err == nil {
			m.apps = msg.apps
			m.finished = len(m.apps) > 1 && countReady(m.apps) == len(m.apps)
		}
		return m, pollAfter(3 * time.Second)
	case pollMsg:
		return m, fetchApps(m.ctx, m.kubeContext())
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "esc", "enter":
			m.cancel()
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m model) View() tea.View {
	var body string
	switch m.stage {
	case stageForm:
		body = m.viewForm()
	case stageRun:
		body = m.viewRun()
	default:
		body = m.viewWatch()
	}
	v := tea.NewView(body)
	v.AltScreen = true
	v.WindowTitle = "Platform install"
	return v
}

func found(ok bool, yes, no string) string {
	if ok {
		return okStyle.Render(yes)
	}
	return warnStyle.Render(no)
}

func (m model) viewForm() string {
	var b strings.Builder
	p := providers[m.provider]
	cur := m.current()
	label := func(r row, name string) string {
		s := fmt.Sprintf("%-18s", name)
		if cur == r {
			return focusStyle.Render("> " + s)
		}
		return "  " + s
	}
	check := func(on bool) string {
		if on {
			return "[x] "
		}
		return "[ ] "
	}
	b.WriteString(titleStyle.Render("Enterprise Agent Platform: install on kind") + "\n")
	b.WriteString(dimStyle.Render("Keys are read from your shell and from "+m.env.file+". Their values are never shown.") + "\n\n")

	b.WriteString(label(row{kind: rowCluster}, "Cluster") + m.cluster.View() + "\n")
	b.WriteString(label(row{kind: rowProvider}, "Default provider") + fmt.Sprintf("‹ %s ›  ", p.Name) +
		found(m.env.has(p.KeyVar), p.KeyVar+" found", p.KeyVar+" not found") + "\n")
	m.key.Placeholder = "paste a key, or leave empty"
	if m.env.has(p.KeyVar) {
		m.key.Placeholder = "leave empty to use the key that was found"
	}
	b.WriteString(label(row{kind: rowKey}, "Provider key") + m.key.View() + "\n")
	b.WriteString(label(row{kind: rowModel}, "Model") + m.model.View() + dimStyle.Render("  default-model-config") + "\n")
	if extras := m.extras(); len(extras) > 0 {
		b.WriteString("\n  " + dimStyle.Render("More keys were found. Each provider you keep gets its own ModelConfig:") + "\n")
		for _, i := range extras {
			name := providers[i].Name
			b.WriteString(label(row{kind: rowExtra, provider: i}, name) + check(m.extraOn[i]) + m.extraModel[i].View() +
				dimStyle.Render("  "+name+"-model-config") + "\n")
		}
		b.WriteString("\n")
	}
	b.WriteString(label(row{kind: rowWorkers}, "Workers") + m.workers.View() + "\n")
	b.WriteString(label(row{kind: rowPiGo}, "pi-go Harness") + check(m.piGo) + dimStyle.Render(" optional; a fourth Harness, pi-go") + "\n\n")

	b.WriteString("  " + dimStyle.Render("Set by what is found, not by this form:") + "\n")
	b.WriteString(fmt.Sprintf("  %-18s%s\n", "Tailscale", found(m.env.has("TS_OAUTH_CLIENT_ID") && m.env.has("TS_OAUTH_CLIENT_SECRET"),
		"on (TS_OAUTH_CLIENT_ID and TS_OAUTH_CLIENT_SECRET found)", "off (needs TS_OAUTH_CLIENT_ID and TS_OAUTH_CLIENT_SECRET)")))
	b.WriteString(fmt.Sprintf("  %-18s%s\n\n", "Claude Harness", found(m.env.has("ANTHROPIC_API_KEY"),
		"on (ANTHROPIC_API_KEY found)", "off (needs ANTHROPIC_API_KEY)")))

	button := "[ Install ]"
	if cur.kind == rowInstall {
		button = focusStyle.Render("> [ Install ]")
	} else {
		button = "  " + button
	}
	b.WriteString(button + "\n")
	if !m.env.has(p.KeyVar) && strings.TrimSpace(m.key.Value()) == "" {
		b.WriteString("\n  " + warnStyle.Render("No key for "+p.Name+": the Platform installs, but no agent can reach a model.") + "\n")
	}
	if m.formErr != "" {
		b.WriteString("\n  " + errStyle.Render(m.formErr) + "\n")
	}
	b.WriteString("\n" + dimStyle.Render("  tab/↑↓ move · ←→ change the default · space toggle · enter next/install · esc quit"))
	return b.String()
}

func (m model) elapsed() string {
	d := m.now.Sub(m.start).Round(time.Second)
	if d < 0 {
		d = 0
	}
	return fmt.Sprintf("%d:%02d", int(d.Minutes()), int(d.Seconds())%60)
}

func (m model) viewRun() string {
	var b strings.Builder
	b.WriteString(titleStyle.Render("Bootstrap: "+m.cluster.Value()) + dimStyle.Render("   "+m.elapsed()) + "\n\n")
	names := []string{"kind cluster", "ArgoCD", "model provider and key", "root Application"}
	for i, name := range names {
		n := i + 1
		switch {
		case m.runErr != nil && n == m.step:
			b.WriteString(errStyle.Render(fmt.Sprintf("  ✗ %d/4 %s", n, name)) + "\n")
		case n < m.step:
			b.WriteString(okStyle.Render(fmt.Sprintf("  ✓ %d/4 %s", n, name)) + "\n")
		case n == m.step:
			b.WriteString(fmt.Sprintf("  %s %d/4 %s\n", m.spinner.View(), n, focusStyle.Render(m.stepTxt)))
		default:
			b.WriteString(dimStyle.Render(fmt.Sprintf("  · %d/4 %s", n, name)) + "\n")
		}
	}
	b.WriteString("\n")
	tail := m.height - 12
	if tail < 4 {
		tail = 4
	}
	lines := m.lines
	if len(lines) > tail {
		lines = lines[len(lines)-tail:]
	}
	width := m.width - 4
	if width < 20 {
		width = 76
	}
	for _, l := range lines {
		if lipgloss.Width(l) > width {
			l = l[:min(len(l), width-1)] + "…"
		}
		b.WriteString(dimStyle.Render("  "+l) + "\n")
	}
	if m.runErr != nil {
		b.WriteString("\n" + errStyle.Render("  bootstrap.sh failed: "+m.runErr.Error()) + "\n")
		b.WriteString(dimStyle.Render("  The lines above are its last output. Fix the cause and start again. q quits."))
	} else {
		b.WriteString("\n" + dimStyle.Render("  ctrl+c stops the install"))
	}
	return b.String()
}

func statusStyle(a app) lipgloss.Style {
	switch {
	case a.ready():
		return okStyle
	case a.Health == "Degraded" || a.Health == "Missing" && a.Sync == "Unknown":
		return errStyle
	default:
		return warnStyle
	}
}

func (m model) viewWatch() string {
	var b strings.Builder
	ready, total := countReady(m.apps), len(m.apps)
	b.WriteString(titleStyle.Render("ArgoCD Applications: "+m.kubeContext()) + dimStyle.Render("   "+m.elapsed()) + "\n\n")
	switch {
	case !m.polled:
		b.WriteString("  " + m.spinner.View() + " asking the cluster\n")
	case m.pollErr != nil && total == 0:
		b.WriteString("  " + errStyle.Render(m.pollErr.Error()) + "\n")
	}
	if total > 0 {
		pct := float64(ready) / float64(total)
		b.WriteString(fmt.Sprintf("  %s  %d of %d Synced and Healthy\n\n", m.bar.ViewAs(pct), ready, total))
		rows := m.apps
		room := m.height - 14
		if m.finished {
			room = 0
		}
		if room < len(rows) { // not enough room for all: show the ones still on their way
			var pending []app
			for _, a := range rows {
				if !a.ready() {
					pending = append(pending, a)
				}
			}
			rows = pending
			if room > 0 && len(rows) > room {
				rows = rows[:room]
			}
		}
		for _, a := range rows {
			mark := "✓"
			if !a.ready() {
				mark = "…"
			}
			b.WriteString(statusStyle(a).Render(fmt.Sprintf("  %s w%-2d %-22s %-10s %s", mark, a.Wave, a.Name, a.Sync, a.Health)) + "\n")
		}
		if m.pollErr != nil {
			b.WriteString("  " + warnStyle.Render("last poll failed: "+m.pollErr.Error()) + "\n")
		}
	}
	if m.finished {
		b.WriteString("\n" + okStyle.Render("  The Platform is installed.") + "\n\n" + m.summary())
		b.WriteString("\n" + dimStyle.Render("  q quits (this summary stays on screen)"))
	} else {
		b.WriteString("\n" + dimStyle.Render("  A first install takes about 10 minutes. q quits; ArgoCD goes on without this window."))
	}
	return b.String()
}

// summary is what the learner needs after the install. It is also printed after the TUI closes.
func (m model) summary() string {
	ctx := m.kubeContext()
	var b strings.Builder
	fmt.Fprintf(&b, "  Open (user \"learner\", the same login everywhere):\n")
	for _, u := range [][2]string{{"argocd", "ArgoCD (\"Log in via Keycloak\")"}, {"kagent", "kagent UI"}, {"agentgateway", "agentgateway UI"}, {"langfuse", "Langfuse"}, {"keycloak", "Keycloak"}} {
		fmt.Fprintf(&b, "    %-38s %s\n", "http://"+u[0]+".localhost:"+m.port, u[1])
	}
	fmt.Fprintf(&b, "  The learner's password:\n    kubectl --context %s get secret platform-realm-secrets -n keycloak -o jsonpath='{.data.LEARNER_PASSWORD}' | base64 -d\n", ctx)
	for _, a := range m.apps {
		if a.Name == "tailscale" {
			fmt.Fprintf(&b, "  Tailnet addresses:\n    kubectl --context %s get ingress -A\n", ctx)
		}
	}
	return b.String()
}
