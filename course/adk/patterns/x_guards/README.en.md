# X · Guards (anti-patterns that graph building catches)

> Translation of [README.md](README.md) (Ukrainian, the source).

**Who decides the next step:** the graph validator · **Category:** anti-patterns (module 09 of the catalog)

The demo deliberately builds broken graphs and prints the error that
`workflow.New` returns. All these checks fire **before** the first model call —
that is, before anything costs money. The last lines are failures that no validator
catches: this is your discipline.

```
broken graph → workflow.New(name, edges) → build error  (🛡️ fired / ⚠️ not)
correct graph (build): Start → fan-out(research_a, research_b) → JoinNode → merge
```

## Run

```bash
go run .                     # the table of guards, no key
go run . console             # the correct graph: fan-out → JoinNode → merge
go run . web api webui       # Web UI on http://localhost:8080/ui/
```

Expected trace of the offline demo:

```
🛡️  loop with no exit condition               → unconditional cycle detected: "poll"
🛡️  merging branches without a JoinNode       → non-JoinNode fan-in is not yet supported: node "merge" …
🛡️  two Default branches on one router        → node has more than one default route: "router"
🛡️  node nobody can reach                     → nodes not reachable from start node: "orphan, orphan_next"
🛡️  two different nodes with one name         → duplicate node name: step
🛡️  Task-mode agent as a static graph node    → Agent "helper" has mode='task' and cannot be used as a workflow graph node
🛡️  chat-mode agent fed by a predecessor node → Agent "helper" has mode='chat' and cannot follow node "prepare": …
not caught by any validator — your discipline:
   · loop WITH a route but without an iteration cap → …
```

## Go primitives (ADK Go v2.5.0)

| Guard | Anti-pattern | What it looks like in Go |
|---|---|---|
| `workflow.ErrUnconditionalCycle` | a loop without an exit condition | no edge of the loop carries a `Route` |
| `workflow.ErrUnsupportedFanIn` | merging branches without a `JoinNode` | >1 unconditional incoming edge on a non-`*JoinNode` |
| `workflow.ErrMultipleDefaultRoutes` | two `Default` on one node | `AddRoute(r, x, workflow.Default)` twice |
| `workflow.ErrNodesNotReachable` | a node that cannot be reached from `Start` | an "orphaned" chain of edges |
| `workflow.ErrDuplicateNodeName` | two different nodes with one name | `Chain(Start, step("step"), step("step"))` |
| `validateNoTaskModeGraphNodes` (no sentinel) | a Task agent as a static graph node | `llmagent.Config.Mode = ModeTask` in `NewAgentNode` |
| `validateChatModeWiring` (no sentinel) | a chat agent after another node | `ModeChat` does not see the predecessor's input |

The two mode checks have no exported sentinel, so the test compares the text
of the error (`mode='task'`, `mode='chat'`), and the rest through `errors.Is`.

## When to take it

Read this table **before** you write a graph: knowing the guards in advance is
cheaper than meeting them in the logs.

## When not to take it

This is not a pattern for production but a map. It does not replace the iteration limit, the
concurrency limit, the quality of the critic and the order of side effects — for them there is no mechanical
guard.

## What to look at in the code

- `cases()` — each case consists of a few lines; compare with the
  correct version in `build`.
- `uncaught` — the list of what the validator does **not** catch: a loop with a route but
  without a counter; a fan-out without a limit; a vague critic; a side effect before the HITL
  pause.
- `build` — `workflowagent.New` in v2.5.0 calls `workflow.New` **without options**,
  so `workflow.WithMaxConcurrency(n)` does not reach a graph built through
  it. Inside `workflowagent` limit concurrency through
  `workflow.NewParallelWorker(name, node, maxConcurrency, cfg)`.

As of 09/2026 · `google.golang.org/adk/v2 v2.5.0`
