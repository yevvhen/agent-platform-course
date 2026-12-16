# A2 · ReAct

> Translation of [README.md](README.md) (Ukrainian, the source).

**Who decides the next step:** model · **Category:** A · one reasoning loop

A loop "thought → action → observation" until an exit condition fires. ADK has no type
named ReAct — it is a shape of the graph. Here it is a dynamic node with an ordinary
Go loop. The hard step limit (`maxSteps = 4`) is written by us: the framework does not provide it.

```
Start → react (DynamicNode)
          loop ≤ maxSteps:
            planner (LlmAgent)     → "SEARCH: q" | "FINAL: answer"
            search  (FunctionNode) → observation
```

## Run

```bash
go run .                                        # scenario demo, no key
go run . -input "How does the graph engine work?"   # an answer from the first search
go run . -live                                  # the same loop on the Platform model through the gateway
go run . console                                # dialog in the console
go run . web api webui                          # Web UI on http://localhost:8080/ui/
```

Expected trace of the offline demo: the first query returns nothing, the planner
re-plans, the second query finds the answer.

```
🤖 planner: SEARCH: When was ADK Go 2.0 announced?
⚙️  search ⇒ (no results)
🤖 planner: SEARCH: When was ADK Go 2.0 announced release date
⚙️  search ⇒ ADK Go 2.0 was announced in 2026 with a graph workflow engine.
🤖 planner: FINAL: ADK Go 2.0 was announced in 2026 with a graph workflow engine.
⚙️  react ⇒ {"answer":"ADK Go 2.0 was announced in 2026 …","steps":3}
```

## Go primitives (ADK Go v2.5.0)

| Primitive | Role in the demo |
|---|---|
| `workflow.NewDynamicNode[IN,OUT](name, fn, cfg)` | the loop body is ordinary Go code; returns `workflow.Node` |
| `workflow.RunNode[OUT](ctx, child, input)` | one step: thought (planner) or action (search); each call is a separate cached activation |
| `workflow.NewAgentNode(llmagent, cfg)` | the planner as a node; single-turn sees only its own input |
| `workflow.NewFunctionNode` | the search tool as a deterministic node |

## When to take it

The environment answers unpredictably: the search found nothing, the path
is blocked. ReAct makes re-planning explicit, and the trace of reasoning is the best
artifact for debugging.

## When not to take it

Static tasks with a known order of steps and paths that are critical for latency. This is
roughly three times more model calls for the same task than
[A1](../a1_single_agent/). Without a hard step limit the loop wanders.

## What to look at in the code

- `maxSteps` and the `Capped` branch — leaving on budget returns an honest "not found", not
  an error and not an invented answer.
- `scratchpad` — the planner's context at every step: the question and all Action/Observation
  pairs. The loop carries the history, not the session.
- A protocol violation (an answer without `SEARCH:`/`FINAL:`) is recorded as an
  observation, and the loop goes on — the `protocol break` test checks this.

As of 09/2026 · `google.golang.org/adk/v2 v2.5.0`
