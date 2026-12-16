# B3 · Loop

> Translation of [README.md](README.md) (Ukrainian, the source).

**Who decides the next step:** code · **Category:** B · deterministic orchestration

Repeat steps until a **known** exit test passes. The edge back is an edge
of the graph with a route; the iteration limit (`maxPolls = 5`) is written by you.

```
Start → submit → poll ─BoolRoute(true)──→ report (LlmAgent)
                  ↑  └─BoolRoute(false)─→ wait ─┐
                  └──────── Default ────────────┘
```

## Run

```bash
go run .                                   # the job finishes on the 3rd poll
go run . -input "render video, needs 9"    # the limit stops a job that does not finish
go run . -live                             # report on the Platform model through the gateway
go run . console                           # dialog in the console
go run . web api webui                     # Web UI on http://localhost:8080/ui/
```

Expected trace of the offline demo:

```
⚙️  submit ⇒ {"id":"job-1","needs":3,"polls":0,"status":"running"}
⚙️  poll ⇒ {"id":"job-1","needs":3,"polls":1,"status":"running"}
🔀 poll route=[false]
⚙️  wait ⇒ {…"polls":1…}
⚙️  poll ⇒ {…"polls":2…}
🔀 poll route=[false]
⚙️  wait ⇒ {…"polls":2…}
⚙️  poll ⇒ {"id":"job-1","needs":3,"polls":3,"status":"done"}
🔀 poll route=[true]
🤖 report: Your job finished. (…)
```

## Go primitives (ADK Go v2.5.0)

| Primitive | Role in the demo |
|---|---|
| `EdgeBuilder.AddRoute(from, to, route)` | the exit (`true`) and a new round (`false`) |
| `workflow.BoolRoute` | the route type; the values in `Event.Routes` are `"true"`/`"false"` |
| `workflow.Default` | the edge back `wait → poll`; counts as conditional |
| `session.Event.Routes` | `poll` returns a `*session.Event` and sets the route itself |
| `workflow.ErrUnconditionalCycle` | a safeguard at graph build time |

The alternative without a graph is `loopagent.New(loopagent.Config{MaxIterations: n})` +
`tool/exitlooptool`.

## When to take it

Poll a job until it finishes; run a "compile →
fix" loop until the build turns green. The number of repeats is unknown, and the exit
test is known.

## When not to take it

When a reliable exit condition cannot be written. If "done" is a judgment and not a
test, you need D2 with a hard limit, not an open loop.

## What to look at in the code

- **ADK catches half of the error.** A cycle in which all edges are unconditional will not
  build: `unconditionalCycle()` returns `workflow.ErrUnconditionalCycle`
  (test `TestUnconditionalCycleRejected`). A cycle with a route but without a counter
  will build — the second half of the safeguard is `maxPolls`.
- **Why the edge back is `Default`, not `Add`.** `poll` already has an unconditional
  edge coming in from `submit`. A second unconditional incoming edge is a merge without `JoinNode`,
  and the graph fails with `ErrUnsupportedFanIn`. `Default` counts as conditional, so such a
  cycle is legal.
- The limit does not replace the exit test: `status` says whether the job really finished
  (`done`) or we simply stopped asking (`gave up: poll cap reached`).

As of 09/2026 · `google.golang.org/adk/v2 v2.5.0`
