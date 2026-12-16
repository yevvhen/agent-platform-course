# D1 · Review and Critique

> Translation of [README.md](README.md) (Ukrainian, the source).

**Who decides the next step:** code · **Category:** D · quality bought with extra calls

The generator produces a result. A separate critic in its **own** context checks it
against listed criteria and returns a structured verdict. Then code, not the
model, chooses the branch: publish or send back for rework.

```
Start → generate (LlmAgent, OutputKey=draft) → critic (LlmAgent) → gate ─true──→ publish
                                                                      └false─→ send_back
```

## Run

```bash
go run .                                            # the "approved" path, no key
go run . -input "Promise ORD-42 arrives tomorrow"    # the "send back" path
go run . -live                                      # generator and critic on the Platform model through the gateway
go run . console                                    # dialog in the console
go run . web api webui                              # Web UI on http://localhost:8080/ui/
```

Expected trace of the offline demo:

```
🤖 generate: Sorry, order ORD-42 is delayed; the new ETA is 2026-10-01.
🤖 critic: {"approve":true}
🔀 gate route=[true]
⚙️  publish ⇒ published: Sorry, order ORD-42 is delayed; the new ETA is 2026-10-01.
```

On a deliberately bad input (`-input "Promise ORD-42 arrives tomorrow"`):

```
🤖 generate: We guarantee order ORD-42 arrives tomorrow, promise!
🤖 critic: {"approve":false,"failed":["C3"]}
🔀 gate route=[false]
⚙️  send_back ⇒ sent back to the writer, failed C3: …
```

## Go primitives (ADK Go v2.5.0)

| Primitive | Role in the demo |
|---|---|
| `workflow.NewAgentNode(llmagent, cfg)` | the generator and the critic as graph nodes (single-turn mode by default) |
| `llmagent.Config.OutputKey` | the draft goes into the session state under the key `draft` |
| `workflow.BoolRoute` + `EdgeBuilder.AddRoute` | two branches of the verdict: `true` → publish, `false` → send_back |
| `session.Event.Routes` | the node `gate` sets the route `"true"`/`"false"` (the string form of `BoolRoute`) |
| `agent.Context.State()` | `publish` / `send_back` read the draft from the state |

A named "critic" primitive does not exist in any language: it is two nodes and one
route between them.

## When to take it

The result must pass a bar. This is the highest quality per spent token in the whole
catalog: a second agent with a different prompt catches what the generator's momentum carried
past.

## When not to take it

Interactive paths that are sensitive to latency, and low-stakes output where a defect
costs less than the check. If one pass of the critic is not enough and there is a measurable
quality signal — [D2](../d2_iterative_refinement/).

## What to look at in the code

- `criteria` — the listed criteria C1–C3. "Review this" breeds sycophancy;
  a list of checkable items does not.
- `parseVerdict` — a verdict that could not be parsed means **reject**, not a
  quiet approval.
- `TestReviewCritique` checks the critic on deliberately bad outputs: a critic
  that has never rejected anything is not quality but a line on the bill.
- `review` — a deterministic check of the same criteria. The offline critic
  uses it; in the `-live` mode the same list goes into `Instruction`.

As of 09/2026 · `google.golang.org/adk/v2 v2.5.0`
