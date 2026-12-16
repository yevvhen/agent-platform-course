# B1 · Sequential Pipeline

> Translation of [README.md](README.md) (Ukrainian, the source).

**Who decides the next step:** code · **Category:** B · deterministic orchestration

A fixed linear order of steps: the output of each is the input of the next. The order
never changes, so paying a model to "rediscover" it on every
request is wasteful. Function nodes and an agent are mixed in one chain.

```
Start → extract (fn) → clean (fn) → summarize (LlmAgent) → load (fn)
```

## Run

```bash
go run .                                   # scenario demo, no key
go run . -input "Ticket:   "               # empty body — the chain fails at extract
go run . -live                             # summarize on the Platform model through the gateway
go run . console                           # dialog in the console
go run . web api webui                     # Web UI on http://localhost:8080/ui/
```

Expected trace of the offline demo:

```
⚙️  extract ⇒ {"sender":"anna@example.com","body":" my card was charged TWICE …"}
⚙️  clean ⇒ {"sender":"[email]","body":"my card was charged TWICE for order ORD-42. …"}
🤖 summarize: SUMMARY: my card was charged TWICE for order ORD-42.
⚙️  load ⇒ loaded → SUMMARY: my card was charged TWICE for order ORD-42.
```

## Go primitives (ADK Go v2.5.0)

| Primitive | Role in the demo |
|---|---|
| `workflow.Chain(nodes…)` | builds the edges of the chain `Start → … → load` |
| `workflow.NewFunctionNode(name, fn, cfg)` | the typed steps `extract`, `clean`, `load` |
| `workflow.NewAgentNode(llmagent, cfg)` | `summarize` — the only step that needs a model |
| `workflowagent.New(Config{Edges})` | the graph as an agent |

The alternative without a graph is `sequentialagent.New`; data then passes between
stages through `llmagent.Config.OutputKey`.

## When to take it

Extract → clean → check → load. Each stage gets a small
focused prompt, and this raises the accuracy of the stage.

## When not to take it

When the process must adapt (→ [B4](../b4_conditional_route/)), or when the
stages are independent — then [B2](../b2_fan_out_gather/) will do them at the same time.

## What to look at in the code

- `clean` masks the email **before** the model sees the text: a deterministic
  step before the LLM is a cheap and verifiable safeguard.
- The agent node receives the `ticket` struct as JSON text: ADK itself serializes
  the node's input into the user message.
- `extract` returns an error on an empty body — the chain stops at this
  step and does not pass garbage on.

As of 09/2026 · `google.golang.org/adk/v2 v2.5.0`
