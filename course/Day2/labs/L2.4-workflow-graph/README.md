# L2.4 ADK Go workflow graph: routing + parallel + HITL, run locally

> — Local deploy (macOS arm64, kind), kagent v1.0.1, fork v1.0.1, agentgateway v1.8.1. Ukrainian: [README.uk.md](README.uk.md). Index: [../README.md](../README.md).
> Not run: the refinement loop (B2) and the tool node (B3); they are design and have no code.
> Part A needs no cluster, no model and no network at run time. Go module download needs the network once. ADK Go `v2.9.1`, Go `1.27.5` for this lab's code; kagent v1.0.1's managed harness links ADK Go `v2.6.0`.

> **Preview.** Accepted inside the fixed Day 2 but marked preview: the ADK workflow API, the validator rules and the local `adk.declarative/v0.2` design may still change. It is course-authored and independent of the Platform (no install, no cluster).

## Goal

Build and run a small workflow graph in ADK Go with: routing (`StringRoute`), parallel fan-out and a join, and a human-in-the-loop step. Then break the graph in four ways and read what the validator says.

## Why this is local

The managed kagent harness does **not** run a graph. It runs an LlmAgent tree from `ADKConfig`. To host a graph on kagent you ship it as a `byo` image (L2.3 wiring) or wait for a graph-capable harness. The declarative `adk.declarative/v0.2` format shown in `demos/harness-adk-go-workflow/` is a local design, **not** an upstream ADK feature; this lab uses the Go API, which is in `google.golang.org/adk/v2/workflow` since v2.0.0.

## The graph

```mermaid
flowchart LR
  S([START]) --> C[classify]
  C -- REFUND --> P[prepare]
  C -- BUG --> B[handle_bug]
  C -- OTHER --> O[handle_other]
  P --> PO[check_policy]
  P --> HI[check_history]
  PO --> J{{gather: join}}
  HI --> J
  J --> A[approve: HITL]
  A --> F[finish_refund]
```

## Steps

### 1. Run

```bash
cd course/Day2/labs/L2.4-workflow-graph
go mod tidy          # go.mod pins google.golang.org/adk/v2 v2.9.1
go vet ./... && go test ./...
go run . console
```

**Expected:** `go test` prints `ok  example.invalid/day2-workflow` (10 tests pass). At the prompt type `refund for invoice 42`, then answer the question with `yes`. The console prints `User ->` prompts and does not echo piped input:

```text
User -> 
Agent -> 
Agent -> Approve refund? (policy: refunds under 100 EUR need no manager (request: refund for invoice 42) | history: customer has 0 refunds in 90 days (request: refund for invoice 42)) Answer yes or no.
User -> 
Agent -> refund issued
```

With `no` the last line is `refund declined`. With `the app crashed` the output is `bug queue: the app crashed`; with `hello` it is `general queue: hello`. The Join output arrives in `approve` as `map[string]any` keyed by predecessor name (`check_policy`, `check_history`).

### 2. Read the code

| Piece | Code | Rule |
|---|---|---|
| routing | `workflow.NewEmittingFunctionNode` emits `Event.Routes = []string{...}`; edge `Route: workflow.StringRoute("REFUND")` | each exclusive branch ends in its **own** terminal node |
| parallel | two unconditional edges `prepare -> check_policy`, `prepare -> check_history` | both always run |
| join | `workflow.NewJoinNode("gather")` | barrier over **all** incoming edges; never route conditionally into it |
| HITL | emit `workflow.NewRequestInputEvent(...)` with a fresh `InterruptID`, return `workflow.ErrNodeInterrupted` | the reply becomes the successor's input; the run needs persisted session events to resume |
| host | `workflowagent.New` + `full.NewLauncher()` | the launcher gives `console` and a web UI |

### 3. Break it: four validator rules

`main_test.go` builds four invalid graphs. Read it, then try each by hand in `main.go`:

| Mistake | What ADK does | Test |
|---|---|---|
| two unconditional edges into a non-join node (`a -> c`, `b -> c`) | rejected, `ErrUnsupportedFanIn` ("use a JoinNode to converge branches") | `TestFanInWithoutJoinIsRejected` |
| `a -> b -> a` with no route | rejected, `ErrUnconditionalCycle`; a loop needs a **conditional** back-edge | `TestUnconditionalLoopIsRejected` |
| an agent node with `Mode: ModeTask` | rejected; task agents are used as sub-agents of a chat coordinator or via `RunNode` from a function node | `TestTaskModeNodeIsRejected` |
| a node not reachable from START | rejected | `TestUnreachableNodeIsRejected` |

Two rules ADK does **not** enforce (from the join node doc, plus course guidance):

1. **Convergent routes.** Mutually exclusive routed branches may converge on a non-join node and pass ADK validation (the fan-in check counts only unconditional edges). The harness design in `demos/harness-adk-go-workflow/` forbids it to be safe; keep branches separate.
2. **Fan-out without gather.** A fan-out whose branches never meet in a join leaves several terminal outputs. Whether a top-level graph then fails or reports only one was not run; sub-workflows forward exactly one terminal output (`ErrMultipleOutputs`). Gather what you fan out.

Conditional routing into a join is the nastiest: the join waits for a predecessor that never fires, and the run can report success with the downstream skipped (from the design note; not run).

### 4. Extend (homework)

Add a `LoopBack` conditional edge from `approve` to `prepare` when the reply is `retry`. You need a route on a node that decides; keep it conditional or the validator rejects the cycle.

## Checkpoint (Part A)

- `go test ./...` passes; the console run printed `refund issued` after `yes`.
- You can name the four validator errors and the two rules you must enforce yourself.
- You can say why this graph does not run on the managed kagent harness yet.

## Part B: an LLM node, a loop and a tool node

> The LLM node (B1) has code and ran on the Platform. The refinement loop (B2) and the tool node (B3) are design, no code, and were not run. Background: [Lecture](../../Lecture.md) sections 8.1 and 8.2. `CLASSIFIER` unset gives the offline graph of Part A.

**Goal.** Replace the keyword `classify` with an LLM node, then read how the two patterns Part A lacks (router with an LLM label, iterative refinement loop) would extend it.

**Needs a model and the Platform's gateway.** The only Day 2 step that does. `CLASSIFIER=llm` builds `openaimodel` at `OPENAI_BASE_URL` (default: the in-cluster gateway, `http://agentgateway-proxy.agentgateway-system.svc.cluster.local/v1`, which does not resolve from your laptop) with `MODEL_NAME`. From your laptop use a port-forward. Since 2026-12-11 the gateway refuses a call without a virtual key, so the client sends the gateway's `default` virtual key as `OPENAI_API_KEY`.

### B1. Router: an LLM node replaces `classify` (code)

Run from `course/Day2/labs/L2.4-workflow-graph`:

```bash
kubectl port-forward -n agentgateway-system svc/agentgateway-proxy 18080:80 &
export MODEL_NAME="$(kubectl get modelconfig default-model-config -n kagent -o jsonpath='{.spec.model}')"
export OPENAI_API_KEY="$(kubectl get secret agentgateway-virtual-keys -n kagent -o jsonpath='{.data.default}' | base64 -d)"
CLASSIFIER=llm OPENAI_BASE_URL=http://localhost:18080/v1 go run . console
```

`OPENAI_API_KEY` here is a virtual key of the gateway, not a provider key. It opens the gateway only; the gateway holds the provider key. Do not write it to a file. When you are done, run `unset OPENAI_API_KEY` and stop the port-forward (`kill %1`).

With `CLASSIFIER=llm`, `classify` is a `single_turn` LLM agent node (`llmagent.ModeSingleTurn`, `workflow.NewAgentNode`), registered in `workflowagent.Config.SubAgents`. A function node `route_key` (`normalizeKey`) maps the model's word onto `REFUND`, `BUG` or `OTHER` and sets `Event.Routes`. **An off-script reply falls to `OTHER`.** The three `StringRoute` edges and the rest of the graph are Part A's.

**Expected** for four inputs, each typed at the prompt (the second input of a refund is the answer to the approval question):

| Input | Console output |
|---|---|
| `refund for invoice 42`, then `yes` | `refund issued` |
| `refund for invoice 43`, then `no` | `refund declined` |
| a bug report, such as `the app crashed` | `BUG` |
| any other text, such as `what are your opening hours?` | `OTHER` |

The model is the only non-deterministic part; an ambiguous input may be labelled differently between runs (on 2026-12-07, `my invoice page crashed` was labelled `BUG`).

**A difference from Part A:** with `CLASSIFIER=llm` the console prints the label (`BUG`, `OTHER`) for those two branches, not the queue text (`bug queue: ...`, `general queue: ...`) that the offline graph prints. Read the route from the label. **Offline:** the tests `TestLLMGraphIsValid`, `TestLLMClassifierDrivesTheRoute`, `TestLLMClassifierRefundBranch`, `TestLLMClassifierOffScriptFallsToOther` and `TestNormalizeKey` pass with a fake `model.LLM`.

### B2. Iterative refinement loop on the bug branch (design, no code)

Replace `handle_bug` by a loop: `draft_reply` (LLM node) then `review` (LLM node or function). If `review` says `REVISE`, a **conditional** back-edge returns to `draft_reply`; on `DONE`, or when a counter reaches 3, a second route leaves to `bug_done`, a terminal of its own.

```go
// review emits Routes = []string{"REVISE"} or {"DONE"}; a counter in State bounds the loop
edges = append(edges,
    workflow.Edge{From: review, To: draft, Route: workflow.StringRoute("REVISE")},
    workflow.Edge{From: review, To: bugDone, Route: workflow.StringRoute("DONE")})
```

The bound is yours: count iterations in State (`ctx.State()`), route `DONE` at 3, set `NodeConfig.Timeout` on the LLM nodes. ADK has no sentinel error for an exhausted loop. Since ADK v2.7 a run is also capped at 500 model calls (`RunConfig.MaxLLMCalls`, `ADK_MAX_LLM_CALLS`); do not rely on it as your bound. **Design, not run:** the validator accepts the graph because the back-edge is conditional; an unconditional one is rejected with `ErrUnconditionalCycle` (Part A, step 3).

### B3. Optional: a tool node (design, no code)

```go
lookup, _ := functiontool.New(functiontool.Config{Name: "lookup_invoice", Description: "Look up an invoice"}, lookupInvoice)
lookupNode, _ := workflow.NewNamedToolNode("lookup_invoice", lookup, workflow.NodeConfig{})
```

**Design, not run:** the node runs with no model call; its output is the tool result and becomes the input of `prepare`.

### Part B checkpoint

- `go test ./...` passes; with `CLASSIFIER=llm` the four inputs above give `refund issued`, `refund declined`, `BUG` and `OTHER`, and an off-script reply goes to `OTHER`.
- You can say why the label is normalised in code before it becomes a route.
- You can say which of the four patterns decide with the code, the model or the human.

## Troubleshooting

| Symptom | Cause |
|---|---|
| `go: ... requires go >= 1.27.5` | old toolchain |
| console shows a web URL or exits | use `go run . console`; other launcher modes exist |
| prompt text appears twice | the console prints the request and the pending state; this is normal |
| `ErrDuplicateNodeName` | node names must be unique; an agent node's name is the agent's name |
| `AGENT_ERROR: openai: call failed: OpenAI API error: 401 Unauthorized` (part B) | the gateway got no virtual key: `OPENAI_API_KEY` is not set to the gateway's `default` key |
| after HITL the run starts over | the console launcher keeps session state in memory; a restart loses the paused run |

## What was run

Run on 2026-12-11 ([record]).

| Part | What was run | Result |
|---|---|---|
| A | `go test`, then the console with `refund for invoice 42` and `yes`, and with `the app crashed` | 10 tests pass; `refund issued`; `bug queue: the app crashed` |
| B1 | `CLASSIFIER=llm` through a port-forward to the Platform gateway, without a virtual key | `AGENT_ERROR: ... 401 Unauthorized` |
| B1 | the same with the `default` virtual key as `OPENAI_API_KEY` | `refund issued`, `refund declined`, `BUG`, `OTHER` for the four inputs |

Not run: B2 (the refinement loop) and B3 (the tool node); convergent routes and fan-out without a gather at the top level; the console in a Codespace or on Linux.
