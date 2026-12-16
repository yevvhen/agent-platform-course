# E2 · Tool Confirmation Gate

> Translation of [README.md](README.md) (Ukrainian, the source).

**Who decides the next step:** human · **Category:** E · human and trigger

The agent plans and reads freely. Only one irreversible action needs the human's approval —
a specific tool call, not the whole plan. This is the difference from
[E1](../e1_human_in_the_loop/).

```
storage_agent → list_buckets (freely)
              → delete_bucket ─ prod-* ─→ adk_request_confirmation → human: yes/no → delete / blocked
                              └ other ──→ delete without asking
```

## Run

```bash
go run .                                    # the human confirms the deletion of prod-logs, no key
go run . -input "Delete bucket tmp-cache"    # non-prod: no confirmation needed
go run . -live                              # the agent on the Platform model through the gateway
go run . console                            # you are the human who confirms
go run . web api webui                      # Web UI on http://localhost:8080/ui/
```

Expected trace of the offline demo:

```
🔧 storage_agent → list_buckets({})
🔧 storage_agent → delete_bucket({"bucket":"prod-logs"})
📦 storage_agent ← delete_bucket = {"error":"error tool \"delete_bucket\" requires confirmation, please approve or reject"}
🙋 storage_agent asks a human: {"originalFunctionCall":{…"name":"delete_bucket"},"toolConfirmation":{…}}
👤 human answers adk_request_confirmation: true
📦 storage_agent ← delete_bucket = {"deleted":"prod-logs"}
🤖 storage_agent: Bucket prod-logs deleted.
```

## Go primitives (ADK Go v2.5.0)

| Primitive | Role in the demo |
|---|---|
| `functiontool.Config.RequireConfirmationProvider` | `func(deleteArgs) bool` — ask only for `prod-*` |
| `functiontool.Config.RequireConfirmation` | the static variant "always ask" (not used here) |
| `toolconfirmation.FunctionCallName` (`adk_request_confirmation`) | the request event to the human; the run parks |
| `FunctionResponse{Name: "adk_request_confirmation", Response: {"confirmed": bool}}` | the human's answer, which resumes the run |
| `agent.Context.RequestConfirmation(hint, payload)` / `ToolConfirmation()` | the manual variant inside a tool (see `examples/toolconfirmation` in ADK) |

**What Go does not have.** `SecurityPlugin` and `PolicyOutcome.CONFIRM`, which the source
presents as primitives, are absent in Go v2.5.0. The closest analog of a centralized
rule is `llmagent.Config.BeforeToolCallbacks` (or `plugin.Config.BeforeToolCallback`):
one place for the decision "ask or not", but it is a callback, not a policy engine.

## When to take it

The agent plans and reads freely, and only an irreversible action needs a human: book a
ticket, delete a bucket, process a refund. The granularity is exactly the action.

## When not to take it

When the risk is in the plan and not in a single action. This is the granularity of E1.

## What to look at in the code

- `needsConfirmation` — the policy: a gate only on `prod-*`. Gate everything and people
  start rubber-stamping, and that is worse than no gate.
- `deleteBucket` performs the side effect only after confirmation: ADK calls
  the handler a second time when `confirmed: true` arrives.
- `TestConfirmationGate` checks all branches: confirmed, rejected,
  "parked without a human", non-prod without a question, an unknown bucket.

As of 09/2026 · `google.golang.org/adk/v2 v2.5.0`
