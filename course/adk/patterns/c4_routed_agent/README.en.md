# C4 · Routed Agent

> Translation of [README.md](README.md) (Ukrainian, the source).

**Who decides the next step:** code · **Category:** C · a routed agent

Your routing function chooses exactly one agent per call (model tiers:
cheap / strong), and if the chosen agent failed without giving any output, it
switches to a fallback.

> **`RoutedAgent` and `AgentRouter` do not exist in ADK Go v2.5.0.** The catalog source
> marks them as TypeScript v1.0.0, experimental. Here is a Go construction: a dynamic
> node holds the routing rule and the failover in ordinary Go and runs the agents
> through `workflow.RunNode`.

```
router (DynamicNode) ─ rule ─→ cheap_agent  ─✗ error → strong_agent
                            └→ strong_agent ─✗ error → cheap_agent
```

## Run

```bash
go run .                                        # the cheap tier fails → failover
go run . -input "What is my data limit?"        # the cheap tier, no failover
go run . -input "Please compare plans A and B"  # the strong tier by the rule
go run . -live                                  # the same configuration on the Platform model through the gateway
go run . console                                # dialog in the console
go run . web api webui                          # Web UI on http://localhost:8080/ui/
```

Expected trace of the offline demo:

```
🤖 strong_agent: [strong_agent] answer to: What is my data limit? (simulate outage)
⚙️  router ⇒ {"answer":"[strong_agent] …","agent":"strong_agent","failover":true}
```

The failed attempt of `cheap_agent` is not in the trace: the model failed before the first event, so
the user saw nothing partial — this is why failover is safe here.

## Go primitives (ADK Go v2.5.0)

| Primitive | Role in the demo |
|---|---|
| `workflow.NewDynamicNode[IN,OUT]` | the router: the tier rule + failover in Go code |
| `workflow.RunNode[OUT](ctx, child, input)` | runs the chosen agent; the child's error comes back as an `error` |
| `workflow.ErrNodeFailed` | the sentinel with which `RunNode` wraps a child's failure |
| `workflow.NodeConfig.RetryConfig` | a neighboring tool: a retry of the **same** node, not a switch |

## When to take it

An infrastructure concern, not a workflow: switch to another provider
on an error, split traffic for an A/B test, send simple requests to a cheap
model and complex ones to an expensive one.

## When not to take it

For routing **tasks** — that is [B4](../b4_conditional_route/) or
[C1](../c1_coordinator/).

## What to look at in the code

- `tier` — the routing rule: code, not a model call. This is what separates C4
  from C1.
- `route` — failover. It is correct only because the model error happens before
  any output. If the agent has already given part of the answer, switching would give
  the user two different halves — such a failure must be passed on, not
  retried.
- `RunNode` does not keep the value of the child's error: it crosses the scheduler as
  text, so `errors.Is(err, workflow.ErrNodeFailed)` is true, and
  `errors.Is(err, errOutage)` is not. You have to tell failure types apart by the
  message or at the level of `model.LLM`.
- In `-live` both tiers get the same Platform model through the gateway, so failover will not
  fire — to see real tiers you need two different models.

As of 09/2026 · `google.golang.org/adk/v2 v2.5.0`
