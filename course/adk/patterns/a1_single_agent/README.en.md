# A1 · Single Agent

> Translation of [README.md](README.md) (Ukrainian, the source).

**Who decides the next step:** model · **Category:** A · one reasoning loop

One `llmagent`, one system prompt, a set of tools. The model itself chooses
which tools to call and in what order.

```
Start → support_agent (LlmAgent + Tools) ⟲ get_order / check_delivery → відповідь
```

## Run

```bash
go run .                                   # scenario demo, no key
go run . -input "where is my parcel"       # another input
go run . -live                             # the same configuration on the Platform model through the gateway
go run . console                           # dialog in the console
go run . web api webui                     # Web UI on http://localhost:8080/ui/
```

Expected trace of the offline demo:

```
🔧 support_agent → get_order({"order_id":"ORD-42"})
📦 support_agent ← get_order = {...,"status":"shipped"}
🔧 support_agent → check_delivery({"order_id":"ORD-42"})
🤖 support_agent: Order ORD-42 is shipped with NovaPoshta, ETA 2026-10-01.
```

## Go primitives (ADK Go v2.5.0)

| Primitive | Role in the demo |
|---|---|
| `llmagent.New(llmagent.Config{…})` | the agent itself: `Model`, `Instruction`, `Tools` |
| `functiontool.New(cfg, handler)` | a typed tool; the schema is derived from the Go struct |
| `Config.Tools []tool.Tool` | the Go counterpart of Python's `tools=[…]` |

## When to take it

A multi-step task that one prompt and a few tools can carry. Most
tasks that "need an agent" need exactly one.

## When not to take it

More than ten tools, or a prompt with several sections "if the user
asks about X…". This is a signal to split (→ [B4](../b4_conditional_route/),
[C1](../c1_coordinator/)).

## What to look at in the code

- `brain` — the offline replacement for the model: it decides the step from the state of the request (which
  tools have already returned a result). In the `-live` mode the `Instruction` plays this role,
  and `brain` is not used.
- `orderID` — without an identifier the agent asks again instead of inventing data.

As of 09/2026 · `google.golang.org/adk/v2 v2.5.0`
