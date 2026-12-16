# L2.3 A `byo` harness in ADK Go: build, digest-pin, deploy

> — Local deploy (macOS arm64, kind), kagent v1.0.1, fork v1.0.1, agentgateway v1.8.1. Not run: the MCP toolset of part B (design). Ukrainian: [README.uk.md](README.uk.md). Index: [../README.md](../README.md).

## Goal

Write the loop yourself (a Go ADK agent), package it as an image, pin it by digest and run it as a kagent `Harness` with `byo: {}`. By the end you can state the `byo` contract and say which parts the platform gives you (`app.New`) and which part is yours (the loop).

## The `byo` contract (kagent v1.0.1 `configuration-and-compilation.md`, `go/core/test/byoa2a/main.go`)

| Item | Detail |
|---|---|
| Image | explicit `workload.image` pinned `@sha256:<64 hex>`; CRD pattern rejects tags |
| Command | explicit `workload.command`, non-empty; also `args` optional |
| Bootstrap | the compiler places an immutable bundle in PostgreSQL; the runtime fetches it using `KAGENT_BOOTSTRAP_JSON` and writes `/config` (`config.MaterializeFromBootstrap(ctx, "/config")`). Replaces `MaterializeFromEnv` from alpha14 |
| Config format | `/config/config.json` is ProtoJSON `ADKConfig` `{runtime, agent}`; a BYO root may omit the model; the image must implement the fields it uses |
| A2A | private A2A on `runtime.port` (80); a Go image gets server, TaskStore wrapper and `/readyz` from `app.New` |
| TaskStore | tasks are created and settled through `runtime.control_plane_url`; an upstream A2A server with only an in-memory store is **insufficient** |
| Version match | "Bootstrap requires matching controller and runtime images": build against the **same** kagent as the controller |
| Egress | endpoints must be full DNS names; a BYO image has no ModelConfig of its own, so you grant the gateway origin with an `EgressPolicy` |
| Env | `Harness.spec.env` takes literals only; no secret-backed env in v1.0.1 |

## Files

| File | Purpose |
|---|---|
| `main.go` | the agent: bootstrap, `llmagent` over an OpenAI-compatible endpoint, `adka2a` executor, `app.New` |
| `agent.go`, `agent_test.go` | Part B: the tool, the guard and the state write, and their offline tests |
| `go.mod`, `go.sum` | `google.golang.org/adk/v2 v2.9.1`, `a2a-go/v2 v2.8.0`, `replace` to a kagent v1.0.1 checkout |
| `Dockerfile` | two stages, both base images pinned by digest |
| `build-push.sh` | optional: build and push to your own registry, print `IMAGE_REF=<PULL_REGISTRY>/...@sha256:...` (step 3, optional path) |
| `harness-and-agent.yaml` | Harness `adk-go-byo`, Agent `adk-go-byo` (names `modelConfig: default-model-config`) and an `EgressPolicy` for the gateway; the image is a placeholder on purpose |
| `apply.sh` | renders the placeholders, applies, waits for Ready; optional `AGENT_NAME`, `MODEL_NAME` (default: read from the Platform's `default-model-config`), `GATEWAY_URL`, `NS`, `WAIT` |

### Version note

kagent v1.0.1's managed harness links ADK Go `v2.6.0` and `a2a-go/v2 v2.7.0` (its `go/go.mod`). This lab's own code uses ADK Go `v2.9.1` with Go `1.27.5`, which lifts `a2a-go/v2` to `v2.8.0` in the lab's `go.mod`. An image built this way ran against the v1.0.1 controller on 2026-12-11. The line `replace go.ate.dev/substrate => github.com/kagent-dev/substrate v1.0.0` mirrors kagent v1.0.1's own `go.mod`; leave it. <!-- pin:evidence -->

## Steps

Work from the lab folder:

```bash
cd course/Day2/labs/L2.3-byo-harness-adk-go
```

### 1. Get the kagent source at the tag you run

```bash
git clone --depth 1 --branch v1.0.1 https://github.com/kagent-dev/kagent "$HOME/src/kagent-v1.0.1"
export KAGENT_SRC="$HOME/src/kagent-v1.0.1"
```

### 2. Read the code, then compile it

Read `main.go` top to bottom first. Four numbered comments mark the four jobs: bootstrap, **your loop**, sessions, `app.New`.

```bash
ln -s "$KAGENT_SRC" ../_kagent          # go.mod: replace github.com/kagent-dev/kagent/go => ../_kagent/go
go build ./... && go vet ./... && go test ./...
```

**Expected:** no error from `go build` and `go vet`, and

```text
ok  	example.invalid/day2-adk-byo
```

### 3. Get the image and its digest

The Platform has no image registry and this lab needs none. Use the image the learner repository's CI publishes, by digest. The package is public and the atelet pulls it with no secret.

```bash
DIGEST="$(docker buildx imagetools inspect ghcr.io/dimetron/agent-platform-course/day2-adk-byo:main --format '{{json .Manifest}}' | sed -n 's/.*"digest": *"\(sha256:[a-f0-9]\{64\}\)".*/\1/p' | head -1)"
export IMAGE_REF="ghcr.io/dimetron/agent-platform-course/day2-adk-byo@$DIGEST"
echo "$IMAGE_REF"
```

**Expected:** `ghcr.io/dimetron/agent-platform-course/day2-adk-byo@sha256:<64 hex>`. The tag `main` is only a handle for reading the digest; the Harness gets the digest.

**Optional: build it yourself.** `build-push.sh` needs a registry you can push to. The Substrate atelet pulls the image itself, from inside its own pod, over https. So `REGISTRY` is the name you push to from your host, and `PULL_REGISTRY` is the name the atelet pulls from. A `localhost:...` name does not work for the atelet, and a cluster-local registry works only by its Service ClusterIP. That variant ran on 2026-12-07 (see the [older run record]).

```bash
REGISTRY=<registry you push to> PULL_REGISTRY=<name the atelet pulls from> ./build-push.sh
```

It prints `IMAGE_REF=<PULL_REGISTRY>/day2-adk-byo@sha256:<64 hex>`; export it. It ran on 2026-12-11 against a throwaway registry inside the cluster (`registry:2` in its own namespace, pushed through a port-forward as `localhost:30500`, pulled by the Service ClusterIP): about 4 min for `linux/arm64`, and the image reached Ready and answered.

### 4. Declare the Harness and Agent

First try the raw file, to see the CRD say no:

```bash
kubectl apply -n kagent -f harness-and-agent.yaml
```

**Expected:** rejected, `spec.workload.image: Invalid value: "REPLACE_IMAGE_REF"`. Now apply it with the image:

```bash
./apply.sh
```

`apply.sh` refuses a reference without `@sha256:`. It reads `MODEL_NAME` from the Platform's `default-model-config`.

**Expected:** the Agent is Ready 24 s after the apply (golden Actor boots, snapshot taken), and the script prints `latestSuccessfulRevision` and `workloadImage` equal to your `IMAGE_REF`.

**Why the Agent names `modelConfig: default-model-config`.** The image builds its own model client from `OPENAI_BASE_URL` and holds no key. The gateway refuses a call without a virtual key (HTTP 401, `no API Key found`). kagent's egress adds that key outside the sandbox, but only for an Agent that names a ModelConfig. The ModelConfig does not choose the model here.

**Why the `EgressPolicy`.** A `byo` Harness has no ModelConfig of its own, so nothing grants its runtime the gateway origin. `harness-and-agent.yaml` holds an `EgressPolicy` (origin `http://agentgateway-proxy.agentgateway-system.svc.cluster.local`) and `Agent.spec.egressPolicyRefs`; `apply.sh` derives the origin from `GATEWAY_URL`. Without it the model call fails with `lookup agentgateway-proxy... no such host` (observed 2026-12-07).

### 5. Chat

The CLI goes through the Platform's wrapper:

```bash
KAGENT=../../../platform/bootstrap/kagent-cli.sh
ID="$($KAGENT agent session create --agent adk-go-byo -n kagent --output-format json | jq -r .session.id)"
$KAGENT agent invoke --session "$ID" --task "Say hello in one sentence." -n kagent
```

**Expected:** the Session is created and the agent answers with one short sentence through the gateway. If the task ends in `TASK_STATE_FAILED`, see Troubleshooting (401).

### 6. Suspend and a durable session

```bash
$KAGENT agent invoke --session "$ID" --task "My name is Ada." -n kagent
kubectl ate get actors -a kagent
$KAGENT agent invoke --session "$ID" --task "What is my name?" -n kagent
```

**Expected:** the Actor is `ACTOR_STATE_SUSPENDED` 12 s after the first answer (the controller suspends it; there is no public Session suspend control), and the second answer is "Your name is Ada." The compiler sets `session_db_url` for BYO Harnesses too, so the sqlite session store on `/data` survives the suspend. The worker pod log (`kubectl logs -n kagent <kagent-default-... pod>`) has the line `durable session store` (observed 2026-12-07); a log with `no session_db_url` would mean in-memory sessions.

## Checkpoint

- `go build`, `go vet` and `go test` pass.
- `IMAGE_REF` ends in `@sha256:` and 64 hex characters.
- Agent `adk-go-byo` `Ready=True` and `status.workloadImage` equals your digest.
- A chat answers through the gateway, and "What is my name?" is answered after a suspend.
- You can answer: what does `app.New` give a BYO author, and why must the controller and image versions match?

## Part B: tool, guard and state

> The code is `agent.go` in this folder, built on ADK Go `v2.9.1`. `go test ./...` runs it against a scripted fake model. On the Platform the tool and the guard were run on 2026-12-11. Background: [Lecture](../../Lecture.md) sections 5.2, 5.4 and 5.5.

**Goal.** Extend the Part A agent with the three things block 5 teaches: a tool, one guard in a `before_tool` callback, and State.

### What the code does (`agent.go`)

| Piece | Name in the code | ADK Go API |
|---|---|---|
| function tool | `describe_namespace`, canned data, no cluster access | `functiontool.New` |
| state write | key `last_namespace`, set inside the tool | `ctx.State().Set` |
| before-tool guard | `blockNamespaces`: rejects `kube-system`, `kagent`, `agentgateway-system` by returning a map with `error` | `llmagent.BeforeToolCallback` in `llmagent.Config.BeforeToolCallbacks` |
| switch | `DEMO_TOOLS=off` gives the plain Part A agent | `newLoop` |

`main.go` builds the agent through `newLoop`, so the image from step 3 already contains the tool and the guard. `go test ./...` (step 2) runs `TestToolRunsAndWritesState`, `TestBeforeToolRejectsBlockedNamespace` and `TestDemoToolsOffGivesPlainAgent`.

### B1. Design, no code: an MCP toolset

Not run. With any Streamable HTTP MCP server reachable by a **full DNS name**, the change would be:

```go
mcp, _ := mcptoolset.New(mcptoolset.Config{Endpoint: os.Getenv("MCP_URL")}) // MCP_URL: a literal in Harness.spec.env
// llmagent.Config{..., Toolsets: []tool.Toolset{mcp}}
```

Env values are literals only: no token in `Harness.spec.env`. Day 3 puts this hop behind agentgateway with the caller's identity.

### B2. The guard

Use a fresh Session. Ask the agent to describe `default`, then `kube-system`:

```bash
$KAGENT agent invoke --session "$ID" --task "Describe the namespace default." -n kagent
$KAGENT agent invoke --session "$ID" --task "Describe the namespace kube-system." -n kagent
```

**Expected:** for `default` the tool runs and the answer is the canned summary (3 pods, all in Ready state). For `kube-system` the tool is skipped, the model receives `{"error": "namespace ... is blocked by policy ..."}` as the tool's answer, and tells you the namespace is blocked by policy. The wording is the model's. The tool's run is read from the answer; there is no tool log line.

**Say it in one sentence:** the guard stopped the model, not a caller. Anything else in the pod can still do what the tool does. Authorization is the gateway's job (Day 3).

### B3. State

`describe_namespace` writes the key `last_namespace`. That key cannot be read from outside the Actor, so the course cannot show it. What you can show is that the Session survives a suspend (step 6): the session store is sqlite on `/data`.

### Part B checkpoint

- `go test ./...` passes; the blocked namespace gets the error map and the allowed one the summary.
- You can say why the guard is not authorization.
- You can say that the `last_namespace` key cannot be read from outside the Actor.

### Traces

The image installs no OpenTelemetry exporter. In Langfuse you see the gateway's spans for the model calls (service `agentgateway-proxy`, `POST /v1/chat/completions`) and no span from this image (observed 2026-12-11). Agent-runtime spans (`invoke_agent`, `generate_content`) come from the managed `kagent` Harness. Adding an exporter to your own image is Day 4 material.

## Troubleshooting

| Symptom | Likely cause |
|---|---|
| `go: ... requires go >= 1.27.5` | upgrade Go; the lab's `go.mod` declares 1.27.5 |
| `replace ../_kagent/go: no such file` | step 2 symlink missing |
| `buildx` cannot find `kagent` context | run `build-push.sh`, not a bare `docker build`; it passes `--build-context kagent=...` |
| Apply rejected: image pattern | a tag or the placeholder was used; use the digest |
| Apply rejected: `BYO harnesses must specify workload.command` | `command` missing |
| `ImagePullBackOff` or Agent not Ready | the atelet cannot pull the image name: `localhost:...` is the atelet pod, a `*.svc.cluster.local` name is tried over https only; use the published image, or a registry Service ClusterIP; architecture mismatch (`PLATFORM=linux/arm64\ | amd64`) |
| Agent not Ready, bootstrap error in logs | image and controller versions differ, or the control-plane origin is not allowed by golden egress |
| `TASK_STATE_FAILED`, Actor log `OpenAI API error: 401 Unauthorized` (gateway log: `no API Key found`) | the Agent's template names no ModelConfig, so no virtual key is added; keep `modelConfig: default-model-config`. The Actor's log is in the worker pod's log: `kubectl logs -n kagent <kagent-default-... pod>` |
| Model call fails, worker log `lookup agentgateway-proxy... no such host` | no egress grant for the gateway origin: apply the `EgressPolicy` and `egressPolicyRefs` of `harness-and-agent.yaml` |
| Model call fails, other | gateway URL |
| `Compatible=False` | image not digest-pinned or not resolvable |

## What was run

| Step | Result on 2026-12-11 |
|---|---|
| 2 compile | `go build`, `go vet`, `go test` pass: `ok example.invalid/day2-adk-byo` (scratch copy, kagent v1.0.1 clone) |
| 3 image build | `docker buildx build`, `linux/arm64`, no push, about 3 min, 105 MB |
| 4 raw manifest | refused: `spec.workload.image: Invalid value: "REPLACE_IMAGE_REF"` |
| 4 `apply.sh` | published image `...day2-adk-byo@sha256:<64 hex>` (tag `main`), pulled with no secret; Ready 24 s after the apply |
| 5 chat | first run without `modelConfig` failed with 401 (Troubleshooting); with it, "Say hello in one sentence." answered |
| B2 tool and guard | `default`: "3 pods, all in Ready state"; `kube-system`: "blocked by policy" |
| 6 suspend | `ACTOR_STATE_SUSPENDED` 12 s after "My name is Ada."; "What is my name?" gave "Your name is Ada." |
| Langfuse | 26 gateway spans across all Day 2 labs; no span from this image |

Not run: the MCP toolset (B1), the state key `last_namespace` (not readable from outside the Actor), spans from this image (it installs no exporter), a Codespace, Linux, `amd64`.
