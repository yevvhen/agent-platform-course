# E3 · Ambient Agent

> Translation of [README.md](README.md) (Ukrainian, the source).

**Who decides the next step:** code (event) · **Category:** E · human and trigger

The agent works as a background process: a run is started by an event, not by a human's turn. This is a
deployment wrapper, not an orchestration pattern: the body can be any pattern
A–D. Here the body is a small triage graph in the style of [B4](../b4_conditional_route/).

```
queue (chan ticket) → worker pool (2) → a new session per event → ticket_body → result
                                                                               ↓
                                             a summary that names the cause of each failure

ticket_body: Start → guard → triage (LlmAgent) → file_ticket
```

## Run

```bash
go run .                     # process a simulated queue of 4 tickets, no key
go run . -live               # triage on the Platform model through the gateway
go run . console             # talk to the body of the agent directly
go run . web api webui       # Web UI on http://localhost:8080/ui/
```

Expected trace of the offline demo:

```
📨 T-1 "Checkout page returns 500 for every customer" → ✅ filed as P1
📨 T-2 "How do I change my invoice address?" → ✅ filed as P3
📨 T-3 "" → ❌ empty ticket body
📨 T-4 "Dashboard is a bit slow in the morning" → ✅ filed as P2
summary: 4 events, 3 ok, 1 failed (T-3: empty ticket body)
```

## Go primitives (ADK Go v2.5.0)

| Primitive | Role in the demo |
|---|---|
| `runner.New` + `session.InMemoryService()` (through `kit.Run`) | a separate session for each event |
| `workflowagent.New` + `workflow.Chain` | the body of the worker: guard → triage → file_ticket |
| `workflow.NewAgentNode(llmagent, cfg)` | triage as a graph node |
| Go `chan` + `sync.WaitGroup.Go` | the queue and the worker pool — outside ADK |

ADK has no E3 primitive and cannot have one: Pub/Sub, Eventarc and Cloud Scheduler are
GCP, not ADK. ADK Go gives only the transport (`server/adkrest`, `server/agentengine`,
`server/adka2a`). The schedule, the queue and delivery retries are outside the module.

## When to take it

There is no human at the moment of the run: tickets in a queue, a file that landed in a bucket, a nightly
report.

## When not to take it

Interactive conversational products. There a human waits for an answer — this is A–D
without the wrapper.

## What to look at in the code

- `guard` rejects a broken event **before** the model call — you do not need to pay for it.
- `report` — a summary that reports a failure must name the cause. An ambient failure is
  silent until you build alerting.
- `process` creates a new session for each event. Memory between events needs a
  memory service, not session state.
- `TestDemoCancelled` — an interrupted queue reports the unprocessed events and does not stay silent.

As of 09/2026 · `google.golang.org/adk/v2 v2.5.0`
