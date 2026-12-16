# B4 · Conditional Route

> Translation of [README.md](README.md) (Ukrainian, the source).

**Who decides the next step:** code · **Category:** B · deterministic orchestration

One cheap classifier, then code sends the request to exactly one of the typed
branches. The `Default` branch catches everything the classifier did not recognize.

```
Start → classify (LlmAgent) → dispatch ─BUG─────→ bug_desk
                                        ├SUPPORT─→ support_desk
                                        └Default─→ human_triage
```

## Run

```bash
go run .                                        # BUG branch, no key
go run . -input "how do I reset my password"    # SUPPORT branch
go run . -input "invoice please"                # Default branch
go run . -live                                  # a real model classifies
go run . console
```

Expected trace of the offline demo:

```
🤖 classify: BUG
⚙️  triage ⇒ BUG
🔀 triage route=[BUG]
⚙️  triage ⇒ bug_desk: ticket filed for engineering
```

## Go primitives (ADK Go v2.5.0)

| Primitive | Role in the demo |
|---|---|
| `workflow.NewAgentNode(llmagent, cfg)` | the classifier as a graph node |
| `workflow.NewFunctionNode` that returns `*session.Event` | `dispatch` sets `ev.Routes = []string{label}` |
| `EdgeBuilder.AddRoutes(from, map[string]Node)` | an ordinary `switch` on a string route |
| `EdgeBuilder.AddRoute(from, to, workflow.Default)` | the branch for the unclassified case |
| `workflow.ErrMultipleDefaultRoutes` | the graph will not build with two `Default` from one node (see the test) |

## When to take it

The request categories can be listed. A classifier plus a deterministic dispatch
costs one cheap call — the coordinator ([C1](../c1_coordinator/)) pays a
full model call for every hop.

## When not to take it

The categories cannot be listed or they overlap heavily — then C1.

## What to look at in the code

- `label` normalizes the model's answer to a known label. The model may say
  "It is a bug." — the route is still `BUG`. An unknown label sets no route,
  and only `Default` fires.
- The classifier decides nothing about the flow: it only names a label. The flow
  is chosen by code (`dispatch` + edges), so the behavior can be seen from the graph.
- `TestTwoDefaultsRejected` — a safeguard that the graph validation itself catches.

As of 09/2026 · `google.golang.org/adk/v2 v2.5.0`
