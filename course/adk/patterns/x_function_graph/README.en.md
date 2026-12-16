# X · Function Graph (no LLM)

> Translation of [README.md](README.md) (Ukrainian, the source).

**Who decides the next step:** code · **Category:** appendix · a graph of function nodes only

The whole workflow is built from `workflow.NewFunctionNode`. The graph has no
`LlmAgent`, no model and no key. The graph engine itself gives the order of steps,
parallel branches, a merge barrier, typed routes and a bounded loop.
This is the leftmost point of the "code ↔ model" axis: first check whether such a graph
solves the task, and only then add agents.

```
Start → parse_order ─┬→ price_check ─┐
                     ├→ stock_check ─┼→ checks (Join) → decide ─approve─→ reserve ⟲ backoff
                     └→ fraud_check ─┘                        │           ├done────→ ship
                                                              │           └give_up─→ backorder
                                                              ├review──→ manual_review
                                                              └Default─→ reject
```

## Run

```bash
go run .                                    # approve → reserve succeeds on the 3rd attempt → ship
go run . -input "order 7: 2x gpu 1800"      # fraud limit → manual_review
go run . -input "order 9: 1x unicorn 10"    # not in stock → reject (Default)
go run . -input "order 5: 2x mouse 10"      # the lock is not released → backorder after the cap
go run . console                            # input format: order <id>: <qty>x <item> <price>
```

`-live` changes nothing here: the graph has no node that needs a model.

Expected trace of the offline demo (shortened):

```
⚙️  parse_order ⇒ {"id":"1001","qty":3,"item":"keyboard","price":120}
⚙️  fraud_check ⇒ {...}            ← three checks run in parallel,
⚙️  price_check ⇒ {...}              the order of lines may differ
⚙️  stock_check ⇒ {...}
⚙️  checks ⇒ {"fraud_check":{...},"price_check":{...},"stock_check":{...}}
🔀 decide route=[approve]
🔀 reserve route=[retry]
🔀 reserve route=[retry]
🔀 reserve route=[done]
⚙️  ship ⇒ shipped: order 1001 (3x keyboard) after 3 reserve attempt(s)
```

## Go primitives (ADK Go v2.5.0)

| Primitive | Role in the demo |
|---|---|
| `workflow.NewFunctionNode(name, fn, cfg)` | each step is an ordinary Go function with a typed input and output |
| `EdgeBuilder.AddFanOut / AddFanIn` | three independent checks in parallel |
| `workflow.NewJoinNode("checks")` | a barrier; the output is `map[name of the predecessor]output` |
| a function that returns `*session.Event` with `ev.Routes` | `decide` and `reserve` choose the branch |
| `workflow.StringRoute(...)`, `workflow.Default` | typed edges and a fallback branch |
| the edge `backoff → reserve` + the route `retry` | a loop; without a route the graph would fail with `ErrUnconditionalCycle` |

## When to take it

The order of steps is known, and the decision about the branch is made by a rule, not a judgment.
Validation, ETL, order processing, routing on a field. Such a graph
is free to run, deterministic and tested without a network.

## When not to take it

A step needs to understand free text, not a rule. Then one node becomes an
agent ([B4](../b4_conditional_route/) — a classifier + the same dispatch,
[B1](../b1_sequential_pipeline/) — an agent inside a chain).

## What to look at in the code

- **A join carries only the outputs of its predecessors.** That is why every `check` contains
  `Order`: a step after the barrier cannot "peek" back at `parse_order`.
- **The loop cap is your code.** The validator guarantees only that the back edge has
  a route. `maxReserveAttempts` stops the loop if the lock was never released
  (`mouse` → `backorder`).
- **An unknown verdict sets no route.** Then only `Default` fires —
  so a refusal stays an explicit branch and not a silent end of the graph.
- **A node error stops the run.** A wrong input fails in `parse_order`
  with a message about the expected format (`TestBadInputFailsTheRun`).

As of 09/2026 · `google.golang.org/adk/v2 v2.5.0`
