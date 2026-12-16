# B2 · Parallel Fan-Out / Gather

> Translation of [README.md](README.md) (Ukrainian, the source).

**Who decides the next step:** code · **Category:** B · deterministic orchestration

Independent subtasks run at the same time, and their outputs are merged in one
place — `JoinNode`. Then the model reconciles the branches, which may contradict one another.

```
                ┌→ pricing ─────┐
Start → topic ──┼→ reviews ─────┼→ gather (JoinNode) → merge (fn) → verdict (LlmAgent)
                └→ competitors ─┘
```

## Run

```bash
go run .                                   # scenario demo, no key
go run . -input "Should we buy the Volt V2?"
go run . -live                             # verdict on the Platform model through the gateway
go run . console                           # dialog in the console
go run . web api webui                     # Web UI on http://localhost:8080/ui/
```

Expected trace of the offline demo:

```
⚙️  topic ⇒ Acme X1 e-bike
⚙️  pricing ⇒ Acme X1 e-bike: 1 890 EUR, 12% above segment median
⚙️  reviews ⇒ Acme X1 e-bike: 4.6/5 from 1 200 owners; battery praised
⚙️  competitors ⇒ Acme X1 e-bike: a cheaper alternative exists (Volt V2, 1 490 EUR)
⚙️  gather ⇒ {"competitors":"…","pricing":"…","reviews":"…"}
🤖 verdict: VERDICT: buy — strong reviews outweigh the price; …
```

## Go primitives (ADK Go v2.5.0)

| Primitive | Role in the demo |
|---|---|
| `EdgeBuilder.AddFanOut(from, to…)` | one edge into each branch |
| `EdgeBuilder.AddFanIn(to, from…)` | all branches → `gather` |
| `workflow.NewJoinNode(name)` | a barrier: waits for all; the output is a `map[string]any` keyed by branch names |
| `workflow.New(name, edges, workflow.WithMaxConcurrency(n))` | a limit on simultaneous branches (`maxConcurrency = 2`) |
| `agent.New(agent.Config{Run: w.Run})` | a wrapper of the graph into an agent — see below |

**Why not `workflowagent.New`.** In v2.5.0 `workflowagent.Config` has no field for
the concurrency limit: `WithMaxConcurrency` is an option of `workflow.New`. So the graph
is built through `workflow.New(…, WithMaxConcurrency(2))`, and `Workflow.Run` already
has the signature of `agent.Config.Run`. The price: such a wrapper does not resume HITL pauses
(`workflowagent` does this in `detectResume`), so for a graph with a human in the loop
this path does not fit. For a single node there is also `workflow.NewParallelWorker(name,
wrapped, maxConcurrency, cfg)`.

## When to take it

Three API calls that do not depend on one another should not cost three
sequential round trips. The "voting" variant — the same question to several
agents — buys a confidence that one call does not give.

## When not to take it

Dependent subtasks (that is [B1](../b1_sequential_pipeline/)) and deployments limited
by cost. The hardest part here is not to parallelize but to merge: the branches contradict one another,
and someone must decide who is right (here — `verdict`).

## What to look at in the code

- Two safeguards, and only one is mechanical. A merge without `JoinNode` will not build:
  the test `TestFanInNeedsJoinNode` gets `workflow.ErrUnsupportedFanIn`. The concurrency
  limit is your discipline: without `WithMaxConcurrency` all branches start
  together.
- `gauge` counts the peak of simultaneous branches; `TestFanOut` checks that with a limit of 2 the peak
  equals 2, with a limit of 1 it is 1, with no limit it is 3.
- `merge` sorts the keys of the map from `JoinNode`: the order in which branches finish
  is non-deterministic, and the text for the model must be stable.

As of 09/2026 · `google.golang.org/adk/v2 v2.5.0`
