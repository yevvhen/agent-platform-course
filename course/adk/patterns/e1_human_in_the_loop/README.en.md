# E1 · Human-in-the-Loop

> Translation of [README.md](README.md) (Ukrainian, the source).

**Who decides the next step:** human · **Category:** E · human and trigger

The workflow stops at a checkpoint, shows the human a structured
context and continues with their answer. The pause is an event in the session, not a goroutine
waiting on stdin. So it survives a restart of the process.

```
Start → prepare_payout → approve (parks ⏸) ─ the human answers ─→ execute_payout
```

## Run

```bash
go run .              # scenario demo: pause → the human writes "approve" → payout
go run . console      # the human is you: answer approve or reject
go run . web api webui
```

Expected trace of the offline demo:

```
⚙️  prepare_payout ⇒ {"merchant":"A-114","amount":"1200 EUR"}
🙋 approve asks a human: Approve payout of 1200 EUR to A-114? (approve/reject)
👤 human answers adk_request_input: approve
⚙️  approve ⇒ {...,"decision":"approved"}
⚙️  execute_payout ⇒ payout of 1200 EUR to A-114 sent
```

## Go primitives (ADK Go v2.5.0)

| Primitive | Role in the demo |
|---|---|
| `workflow.ResumeOrRequestInput(ctx, emit, req)` | the first pass — a request and a pause; after resume — the human's answer |
| `session.RequestInput{InterruptID, Message, Payload}` | what exactly the human sees |
| `NodeConfig.RerunOnResume = &true` | after the answer the node `approve` runs from the start |
| `workflow.NewEmittingFunctionNode` | a node that can emit a request event |
| FunctionResponse `adk_request_input` | this is how the client (console, Web UI, `kit.Run`) returns the answer |

## When to take it

Paying out funds, a letter to a customer, any decision that a named
person must sign.

## When not to take it

Fully autonomous flows and frequent small decisions. Too many gates — and people
start approving without reading. If the risk is in one action and not in the plan, take
[E2](../e2_tool_confirmation_gate/).

## What to look at in the code

- **The side effect is after resume.** `approve` runs twice (before and after the
  pause), so it changes nothing. Money "goes" only in `execute_payout`.
- **Without `RerunOnResume=&true`** the engine passes the human's answer to the successor as
  input and does not restart the node itself. Then the code after `ResumeOrRequestInput`
  will not run.
- **`ResponseSchema` is not enforced.** The engine does not validate the human's answer, so
  `approve` itself reduces it to `approved`/`rejected`.
- `InterruptID` contains `InvocationID`: it is stable within a run and
  unique between runs, so the Web UI will not treat a new request as already answered.
- Parallel HITL is not supported in Go: `workflow.ErrParallelHITLUnsupported`.

As of 09/2026 · `google.golang.org/adk/v2 v2.5.0`
