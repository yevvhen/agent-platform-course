# D2 · Iterative Refinement

> Translation of [README.md](README.md) (Ukrainian, the source).

**Who decides the next step:** code · **Category:** D · quality bought with extra calls

D1 in a loop. The generator writes, a **deterministic** checker in Go gives a score and
returns the gaps as feedback, and the loop repeats. The loop stops
at a quality threshold or at the iteration limit. The **best** variant is kept, not
the last.

```
Start → refine (DynamicNode)                              → report
          for i := 1; i <= maxIterations; i++ {
              draft := RunNode(writer, brief + "Fix: …")
              score(draft)  → best? → threshold? break
          }
```

## Run

```bash
go run .                     # no key: 50 → 75 → 50 (regression) → best #2
go run . -live               # writer on the Platform model through the gateway; the same checker
go run . console             # dialog in the console
go run . web api webui       # Web UI on http://localhost:8080/ui/
```

Expected trace of the offline demo:

```
🤖 writer: A jacket for hikers. Waterproof.
🤖 writer: Waterproof, breathable trail jacket for hikers.
🤖 writer: Waterproof jacket for only €129 — the one jacket every hiker, climber and …
⚙️  report ⇒ attempt 1: score 50; attempt 2: score 75; attempt 3: score 50;
             stop: cap of 3 iterations; kept best, not last → best #2 (75): …
```

## Go primitives (ADK Go v2.5.0)

| Primitive | Role in the demo |
|---|---|
| `workflow.NewDynamicNode[IN, OUT](name, fn, cfg)` | the loop is an ordinary Go `for` in the body of the node |
| `workflow.RunNode[string](ctx, child, input)` | one pass of the writer; each call gets its own run id |
| `workflow.NewAgentNode(llmagent, cfg)` | the writer as a child node of the dynamic node |
| `workflow.Chain(Start, refine, report)` | a static frame around the loop |

The alternative without a graph is `loopagent.New` with `Config.MaxIterations`. Here a
dynamic node was chosen, because "keep the best" and a deterministic checker are
ordinary Go code.

## When to take it

The result improves with passes, and there is something to measure it with: a compiler, a test
suite, a schema validator, like `score` here. With a deterministic checker this is one
of the most reliable quality patterns.

## When not to take it

Time-sensitive paths; deployments with a limited budget; and anything where the quality
signal is subjective. If the signal is the model's opinion, you buy not quality but
variance. Then one pass is enough — [D1](../d1_review_critique/).

## What to look at in the code

- `maxIterations` — a hard limit. The graph validator catches only a cycle **without**
  a route (`ErrUnconditionalCycle`); it will not see a cycle in Go code without a counter.
- `score` — a deterministic exit test. The model only writes; code scores.
- `refine` keeps `best`, not the last attempt. Pass 3 is deliberately worse than
  pass 2 — this is the cheapest insurance in the module, one line of code.
- `refine` does not depend on ADK, so `TestRefine` checks early stop and
  regression with an ordinary function instead of a model.

As of 09/2026 · `google.golang.org/adk/v2 v2.5.0`
