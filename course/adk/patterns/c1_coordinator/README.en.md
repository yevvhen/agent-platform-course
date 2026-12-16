# C1 · Coordinator / Dispatcher

> Translation of [README.md](README.md) (Ukrainian, the source).

**Who decides the next step:** model · **Category:** C · the model chooses the next step

A central LLM analyzes every request and at runtime delegates it to a specialized
sub-agent. The sub-agents work in `ModeSingleTurn`: each runs in its own
isolated branch of the session and returns one result — the coordinator's context does not
grow from their internal steps.

```
coordinator ─(billing_agent{request})→ billing_agent ─┐
            └(tech_agent{request})───→ tech_agent ────┴→ the coordinator summarizes
```

## Run

```bash
go run .                                     # scenario demo, no key
go run . -input "The app crashes on login"   # another sub-agent
go run . -input "hello"                      # the coordinator asks again
go run . -live                               # the same configuration on the Platform model through the gateway
go run . console                             # dialog in the console
go run . web api webui                       # Web UI on http://localhost:8080/ui/
```

Expected trace of the offline demo:

```
🔧 coordinator → billing_agent({"request":"I was charged twice for my subscription this month"})
🤖 billing_agent: Refund of the duplicate charge opened as case BIL-7.
📦 coordinator ← billing_agent = {"result":"Refund of the duplicate charge opened as case BIL-7."}
🤖 coordinator: Handled by billing_agent: Refund of the duplicate charge opened as case BIL-7.
```

## Go primitives (ADK Go v2.5.0)

| Primitive | Role in the demo |
|---|---|
| `llmagent.Config.SubAgents []agent.Agent` | the specialists the coordinator sees |
| `llmagent.ModeSingleTurn` | the sub-agent is reachable as a function call with its name and the argument `{"request": …}`; no chat with the user |
| `llmagent.ModeTask` | an alternative: the sub-agent may ask the user again (not used here) |
| `llmagent.ModeChat` | the classic hand-off through `transfer_to_agent` — no branch isolation |

## When to take it

Requests cannot be listed in advance (a support desk with an open input), and
each request needs a different specialist.

## When not to take it

Paths that are critical for latency or cost, and anywhere
[B4](../b4_conditional_route/) will work: a classifier plus a deterministic dispatch costs
one cheap call, the coordinator costs a full model call for every hop.
This is visible here: 2 model calls of the coordinator + 1 call of a specialist per request.

## What to look at in the code

- `coordinatorBrain` — the offline replacement for the decision "whom to delegate to". The call has the name
  of the sub-agent, not `transfer_to_agent`: this is how the runtime presents single-turn sub-agents
  (`internal/workflowinternal/single_turn_tool.go`).
- `specialist` — `Mode: llmagent.ModeSingleTurn`. The result goes back to the
  coordinator as `{"result": …}`.
- A Go limitation: an agent in Task mode cannot be put as a static node of a graph —
  `validateNoTaskModeGraphNodes` will reject such a graph. It is allowed only as
  a sub-agent of the coordinator or through `workflow.RunNode`.
- The offline brain sees the whole session history, so in `console` a second question in the
  same session may get the answer of the previous specialist. In `-live` this
  will not happen — there the model makes the decision.

As of 09/2026 · `google.golang.org/adk/v2 v2.5.0`
