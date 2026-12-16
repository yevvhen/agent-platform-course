# C2 · Hierarchical Decomposition

> Translation of [README.md](README.md) (Ukrainian, the source).

**Who decides the next step:** model · **Category:** C · the model chooses the next step

Agents form a multi-level tree: each level splits its goal into
sub-goals, delegates down, and then synthesizes the results upward. `agenttool.New`
turns an agent into a tool, so the parent keeps control of the synthesis.

```
lead ─→ research_manager ─→ market_analyst
     │                   └→ competitor_analyst      ↑ synthesis upward
     └→ writing_manager  ─→ editor
```

## Run

```bash
go run .                                   # scenario demo, no key
go run . -input "Analyse heat pumps"       # another goal
go run . -live                             # the same configuration on the Platform model through the gateway
go run . console                           # dialog in the console
go run . web api webui                     # Web UI on http://localhost:8080/ui/
```

Expected trace of the offline demo:

```
🔧 lead → research_manager({"request":"Write a short competitive analysis of the EV charger market"})
📦 lead ← research_manager = {"result":"market: 2.1M public chargers in EU, +28%/yr; competitors: Ionity, Tesla, Allego"}
🔧 lead → writing_manager({"request":"market: 2.1M public chargers in EU, +28%/yr; competitors: …"})
📦 lead ← writing_manager = {"result":"Report: market: …; competitors: Ionity, Tesla, Allego"}
🤖 lead: Report: market: 2.1M public chargers in EU, +28%/yr; competitors: Ionity, Tesla, Allego
```

The analysts and the editor are not in the trace — and this is the main property of the pattern: each
`agenttool` runs the child agent in a **separate** session, so the root sees only
the summary of the level below, not everything the descendants saw.

## Go primitives (ADK Go v2.5.0)

| Primitive | Role in the demo |
|---|---|
| `agenttool.New(agent, cfg)` | an agent as a tool; the argument is `{"request": string}`, the result is `{"result": text}` |
| `llmagent.Config.Tools` | the children of each level |
| `workflow.NewWorkflowNode(name, edges)` | an alternative: a nested graph as a node (the names of subgraphs must differ from the parent's) |

## When to take it

You need multi-level planning that no fixed pipeline covers:
"write a competitive analysis of the EV charger market".

## When not to take it

Simple, well-defined tasks; systems that are critical for latency or cost. If
you can name the steps, you need [B1](../b1_sequential_pipeline/). Here
one request takes 3 model calls of `lead`, 3 each for the research manager and 2 for the
writing manager, plus one for each leaf — 11 calls.

## What to look at in the code

- `node` — one level of the tree: an `llmagent` with child tools. The same
  constructor builds both the managers and the leaves.
- `delegate` — the manager's offline brain: call each child once, then
  merge the results.
- `leadBrain` — passes the **result** of the research to `writing_manager`, not
  the raw user request: the synthesis goes up, then down again.
- `agenttool` copies the state of the parent session into a new child session (except the keys
  `_adk*`), but the child does not see the parent's events.

As of 09/2026 · `google.golang.org/adk/v2 v2.5.0`
