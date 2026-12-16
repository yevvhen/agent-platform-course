# 3 · ADK 2.x pattern catalog — runnable examples in Go

> Translation of [README.md](README.md) (Ukrainian, the source).

Sixteen agent system patterns from the
[ADK 2.x catalog](../adk-2x-pattern-catalog.uk.html) plus two
appendices. Each pattern is a separate folder with its own `main.go`, test and `README.md`.
All examples run **without a key and without a network**, and each one can
be switched to a real model with the `-live` flag.

## Quick start

```bash
cd course/adk/patterns/b4_conditional_route
go run .                      # scenario demo, offline
go run . -input "..."         # your own input
go run . -live                # the Platform model through the gateway (MODEL_NAME, OPENAI_BASE_URL, OPENAI_API_KEY)
go run . console              # interactive (the offline "brain" answers any input)
go run . web api webui        # ADK Web UI on http://localhost:8080/ui/
```

From the catalog folder (it has its own `Taskfile.yml`):

```bash
task list                                  # list of folders
task run P=b4_conditional_route            # one pattern
task run P=e1_human_in_the_loop ARGS=console
task all                                   # all demos in a row
task test                                  # tests, race detector, offline
task cover                                 # 85% gate on every package
task verify                                # fmt + vet + test + cover
```

The folder is a separate Go module (`go.mod` next to it), built on ADK Go `v2.9.1` and Go `1.27.5`, like the rest of the course code.

### The `-live` mode: the Platform model through the gateway

`-live` builds a client for the agentgateway of your Platform. From a laptop the gateway is reachable through a port-forward,
and it lets in only a virtual key:

```bash
kubectl port-forward -n agentgateway-system svc/agentgateway-proxy 18080:80 &
export OPENAI_BASE_URL=http://localhost:18080/v1
export MODEL_NAME="$(kubectl get modelconfig default-model-config -n kagent -o jsonpath='{.spec.model}')"
export OPENAI_API_KEY="$(kubectl get secret agentgateway-virtual-keys -n kagent -o jsonpath='{.data.default}' | base64 -d)"
go run ./b4_conditional_route -live
```

This is the gateway's virtual key, not the provider key: it opens only the gateway. Do not write it to a file;
when you finish, run `unset OPENAI_API_KEY` and stop the port-forward. Without a key the gateway answers
`401 Unauthorized`.

## Catalog

Sorted along the axis "who decides the next step": the lower a pattern is in the table of
category C, the more model calls go to deciding rather than to work.
There is one rule for moving: take a pattern further right only when the one on the left has been **measured**
and failed.

| # | Pattern | Who decides | Folder | Key Go primitives |
|---|---|---|---|---|
| A1 | Single Agent | model | [a1_single_agent](a1_single_agent/) | `llmagent.New`, `functiontool.New` |
| A2 | ReAct | model | [a2_react](a2_react/) | `NewDynamicNode` + `RunNode`, step cap |
| B1 | Sequential Pipeline | code | [b1_sequential_pipeline](b1_sequential_pipeline/) | `workflow.Chain`, `NewAgentNode` |
| B2 | Parallel Fan-Out / Gather | code | [b2_fan_out_gather](b2_fan_out_gather/) | `AddFanOut`, `AddFanIn`, `NewJoinNode` |
| B3 | Loop | code | [b3_loop](b3_loop/) | a route on the back edge, `ErrUnconditionalCycle` |
| B4 | Conditional Route | code | [b4_conditional_route](b4_conditional_route/) | `AddRoutes`, `ev.Routes`, `Default` |
| B5 | Custom Logic | code | [b5_custom_logic](b5_custom_logic/) | `NewDynamicNode`, `RunNode`, `WithRunID` |
| C1 | Coordinator / Dispatcher | model | [c1_coordinator](c1_coordinator/) | `SubAgents` + `ModeSingleTurn` |
| C2 | Hierarchical Decomposition | model | [c2_hierarchical_decomposition](c2_hierarchical_decomposition/) | `agenttool.New` in two levels |
| C3 | Swarm | model | [c3_swarm](c3_swarm/) | no primitive: `NewDynamicNode` + a "board" |
| C4 | Routed Agent | code | [c4_routed_agent](c4_routed_agent/) | missing in Go: own router + failover |
| D1 | Review and Critique | code | [d1_review_critique](d1_review_critique/) | generator → critic → `BoolRoute` |
| D2 | Iterative Refinement | code | [d2_iterative_refinement](d2_iterative_refinement/) | loop, deterministic checker, best ≠ last |
| E1 | Human-in-the-Loop | human | [e1_human_in_the_loop](e1_human_in_the_loop/) | `ResumeOrRequestInput`, `RerunOnResume` |
| E2 | Tool Confirmation Gate | human | [e2_tool_confirmation_gate](e2_tool_confirmation_gate/) | `RequireConfirmationProvider` |
| E3 | Ambient Agent | code | [e3_ambient_agent](e3_ambient_agent/) | event queue, a session per event |
| X | Function Graph (no LLM) | code | [x_function_graph](x_function_graph/) | only `NewFunctionNode`: chain, fan-out, route, loop |
| X | Guards (anti-patterns) | validator | [x_guards](x_guards/) | graph build errors that Go catches itself |

## How it is organized

```
course/adk/patterns/
├── internal/kit/          shared harness (not a pattern)
│   ├── brain.go           offline model: Brain decides the answer from the state of the request
│   ├── run.go             kit.Run — an in-memory run, event trace, answers to HITL pauses
│   └── main.go            kit.Main — the -live / -input flags and passing the rest to the ADK launcher
└── <pattern>/
    ├── main.go            var spec = kit.Spec{…}; func build(kit.Models) (agent.Agent, error)
    ├── main_test.go       table tests, offline
    └── README.md          diagram, run, primitives, when to take / not to take
```

**Why the offline model is rules, not a recorded script.** The demos are also run
in `console`, where the input is anything. `kit.Brain` looks at the request (the user's
text, which tools have already returned a result) and decides the answer.
So the same agent answers arbitrary input deterministically and without a key.
In the `-live` mode `Brain` is not used: the agent is driven by its `Instruction`.

**Trace legend:** `👤` input, `🤖` model text, `🔧` tool call,
`📦` tool result, `⚙️` graph node output, `🔀` route,
`🙋` pause for a human, `⏸` run parked.

## Verification

```bash
task test      # go test -race ./... — offline, no key
task cover     # test coverage for every package
```

The same commands without `task`, from this folder:

```bash
go test -race ./...
go test -cover ./...
```

## Related

- [adk-2x-pattern-catalog.uk.html](../adk-2x-pattern-catalog.uk.html) — theory: the axis, the decision tree, anti-patterns
- [adk-go-workflows.html](../adk-go-workflows.html) — graph API
- [L2.4](../../Day2/labs/L2.4-workflow-graph/README.md) — Day 2 lab: a workflow graph with routing, parallel branches and a human step

As of 09/2026 · `google.golang.org/adk/v2 v2.5.0` · Go 1.27.1
