# Homework 1: Day 1, platform foundations and the first sandboxed agent

Task ([course/Day1/Lecture.md](../../course/Day1/Lecture.md#homework)): finish L1.0 to L1.5 (L1.6 optional). Bring the hello `Agent` manifest committed in the Platform repo, and an answer to "what would you store in the DurableDir and what would you keep in memory?"

Evidence was captured on 2026-12-11 from the local kind cluster `kind-platform` (arm64, Codespace / dev container). The command for each output is at the top of its file.

## Status

| Lab | Status | Evidence |
|---|---|---|
| L1.0 Tools | ✅ Done | [evidence/L1.0-check-tools.txt](evidence/L1.0-check-tools.txt) |
| L1.1 kind cluster + Production install (ArgoCD) | ✅ Done | [evidence/L1.1-cluster.txt](evidence/L1.1-cluster.txt), [evidence/L1.1-argocd-applications.txt](evidence/L1.1-argocd-applications.txt), [evidence/L1.1-pods.txt](evidence/L1.1-pods.txt) |
| L1.2 Simple install | ➖ Not needed | Fallback only. The Production install succeeded, so the "rebuild Production before Day 3" task does not apply. |
| L1.3 agentgateway in front of the model | ✅ Done (installed by the Platform) | [evidence/L1.3-gateway.txt](evidence/L1.3-gateway.txt), [evidence/L1.3-gateway-chat.txt](evidence/L1.3-gateway-chat.txt) |
| L1.4 Hello `Agent` through the gateway | ✅ Done | [hello.yaml in the Platform repo](../../course/platform/components/agents/custom/hello.yaml), [evidence/L1.4-agent.txt](evidence/L1.4-agent.txt), [evidence/L1.4-chat.txt](evidence/L1.4-chat.txt), [evidence/L1.4-gateway-log.txt](evidence/L1.4-gateway-log.txt), [evidence/L1.4-langfuse-trace.txt](evidence/L1.4-langfuse-trace.txt) |
| L1.5 Idle suspend/resume | ✅ Done | [evidence/L1.5-suspend-resume.txt](evidence/L1.5-suspend-resume.txt) |
| L1.6 Same agent in ADK Go (optional) | ⏳ Optional | — |

## Results

### L1.0: Tools
`check-tools.sh` reports every required tool at the pinned version: kind `v0.33.0`, kubectl `v1.37.0`, go `1.27.5`, kubectl-ate `v1.0.1`, kagent `v1.0.1`, task `v3.54.0`, helm `v4.3.3`, docker, git, jq and curl.

### L1.1: Cluster and Production install
- kind cluster `platform`, one node `platform-control-plane`, Kubernetes `v1.37.0` (client and server), containerd `2.3.4`.
- ArgoCD syncs the Platform from the in-cluster Gitea repo `platform/platform.git` (path `apps`, branch `main`).
- **All 26 ArgoCD `Application`s are `Synced` and `Healthy`**, including `kagent`, `substrate*`, `agentgateway*`, `keycloak*`, `langfuse`, `otel-collector`, `postgres` and `cnpg-operator`. There are no red Applications to explain.
- Every pod is `Running`, or `Completed` for one-shot Jobs.

### L1.3: agentgateway
- `AgentgatewayBackend` `llm` in `agentgateway-system`: `ACCEPTED=True`.
- Gateways `agentgateway-proxy` and `platform-ingress`: `PROGRAMMED=True`. The `model` HTTPRoute routes model traffic.
- Provider: **OpenRouter** (backend annotation `platform/provider: openrouter`), model **`openai/gpt-5.4-mini`**. Switched from the first install's Ollama Cloud `gpt-oss:120b` by running the bootstrap again: `LLM_PROVIDER=openrouter LLM_MODEL=openai/gpt-5.4-mini task up`, with `OPENROUTER_API_KEY` in `course/platform/.env` (Git ignores it). The key lives only in the Secret `agentgateway-system/llm-secret`.
- `ModelConfig` `default-model-config` (kagent): provider `OpenAI` (kagent always speaks the OpenAI API to the gateway), model `openai/gpt-5.4-mini`, no Secret.
- Test chat from a pod inside the cluster, through the gateway, with no key in the request: **HTTP 200**, answer `gateway ok`, served by OpenAI via OpenRouter, 18 tokens, $0.000036.

### L1.4: Hello `Agent` through the gateway
- **Manifest in the Platform repo:** [course/platform/components/agents/custom/hello.yaml](../../course/platform/components/agents/custom/hello.yaml). It holds `ModelConfig` `gateway-openai` (base URL = the in-cluster gateway; no provider key, only the gateway virtual key from Secret `agentgateway-virtual-keys`, added 2026-12-16 when the Platform began to require one) and `Agent` `hello` on Harness `kagent-default`. The only change from the lab file is the model: `openai/gpt-5.4-mini` instead of `gpt-4.1-mini`.
- **Delivered by ArgoCD, not `kubectl apply`:** the Application `agents` (now defined by the course in [apps/templates/wave6-kagent-gateway.yaml](../../course/platform/apps/templates/wave6-kagent-gateway.yaml); my original `wave8-agents.yaml` was removed on 2026-12-16 because it duplicated it; sync wave 8, after kagent and the gateway routes) points at `components/agents`. Pushed to Gitea with `bootstrap/push-to-gitea.sh`; `agents` is `Synced` / `Healthy`.
- **Agent `Ready`:** `Accepted`, `ResolvedRefs`, `Compatible`, `EgressPoliciesApplied` and `Ready` are all `True` ("ActorTemplate golden snapshot is ready").
- **CLI chat** (the `chat.sh` steps through `bootstrap/kagent-cli.sh`), session `01a26671-0887-7c78-ae01-1072f31844d0`:
  - "Hi! What are you?" → *"Hi! I'm a Day 1 hello agent—an AI assistant here to help with questions, tasks, and basic guidance."*
  - "Remember the word 'pelican'." → *"… I'll remember "pelican.""*
- **Through the gateway:** the agentgateway access log shows both turns on route `agentgateway-system/model` → `openrouter.ai:443`, `POST /v1/chat/completions`, HTTP 200, model `openai/gpt-5.4-mini` (892/30 and 933/28 tokens). The source is `atenet-egress`, the Substrate egress proxy: the sandboxed actor reaches the gateway only through it.
- **Trace in Langfuse:** the same trace IDs as the gateway log (`f6d86a0c…`, `508a39b5…`). Each trace holds the full chain `SendStreamingMessage` (A2A) → `invoke_agent hello` → `generate_content openai/gpt-5.4-mini` → `HTTP POST` → gateway `POST /v1/chat/completions` → `POST openrouter.ai:443`, with the system prompt, the user message and the answer captured. UI: `http://langfuse.localhost:8080/project/platform/traces/508a39b5afb323459bb5ebdddfcbc29b`.

### L1.5: Idle suspend and resume
Same session as L1.4 (`01a26671-…`, which was told to remember "pelican"). Turns were timed from the send to the first streamed line; the Actor was watched with `kubectl ate get actor` (2 s poll, then 250 ms poll printing only on change).

- **Before the turn the Actor was already suspended:** `ACTOR_STATE_SUSPENDED`, no worker, after ~6 min idle since L1.4.
- **Turn 1** "What word did I ask you to remember?" → *"You asked me to remember **pelican**."* First token 1577 ms.
- **Turn 2**, ~41 s after the Actor suspended again: "Repeat it, and say what time it is for you." → *"pelican. I don't have access to a real-time clock…"* First token 1055 ms.
- **The cycle, at 250 ms resolution (turn 2):**

  | Time | Event |
  |---|---|
  | 18:57:45.529 | message sent |
  | 18:57:45.891 | Actor `RUNNING` (resumed from snapshot generation 4), ~0.36 s after the send |
  | 18:57:46.584 | answer streamed |
  | 18:57:46.850 | Actor `SUSPENDED` again, new snapshot generation 5 `COMPLETED`, ~0.27 s after the answer |

- **Suspend is a task boundary, not a timer:** the Actor suspends a fraction of a second after every turn, so *every* turn is a resume. There is no warm turn to compare against. Instead, the resume cost is the first-token time minus the model call the gateway measured: 1577 − 1164 = **~410 ms** and 1055 − 723 = **~330 ms** (resume + A2A + CLI). The lab's "the second call is slower" did not show here, because both calls resumed and the model time varies more than the resume.
- **No pod changes:** the sandbox runs inside the long-lived gVisor worker pod `kagent/kagent-default-…` (WorkerPool `kagent-default`, SandboxConfig `gvisor-default`). A suspend only moves the Actor off it: the worker's actor count goes 1 → 0, the pod stays.
- **What a snapshot is:** fidelity `SNAPSHOT_FIDELITY_VOLUMES` (files on the sandbox volumes, not process memory), stored in the Platform's S3 store at `s3://ate-snapshots/kagent/atespaces/kagent/actors/<uid>/snapshots/<uuid>`. Every turn writes a new generation.
- **The Session never changed:** `RUNTIME_STATE_READY` / `RUNTIME_OPERATION_NONE` the whole time, as the docs say.
- **Where "pelican" came from:** not the process (it was gone between turns) but the conversation history in PostgreSQL (CNPG). kagent replays it into each model call: input tokens grow 892 → 933 → 974 → 1004 across the four turns.

## Day 1 checkpoints

| # | Checkpoint | Status |
|---|---|---|
| 1 | ArgoCD view: every `Application` `Synced` and `Healthy` | ✅ [evidence/L1.1-argocd-applications.txt](evidence/L1.1-argocd-applications.txt) |
| 2 | Screenshot of the kagent UI after Keycloak SSO login | ✅ [evidence/kagent-ui-sso.png](evidence/kagent-ui-sso.png): signed in as `learner`, `hello` Ready, the L1.4 session listed |
| 3 | Hello agent answering in the CLI + matching trace in Langfuse | ✅ [evidence/L1.4-chat.txt](evidence/L1.4-chat.txt) + [evidence/L1.4-langfuse-trace.txt](evidence/L1.4-langfuse-trace.txt) (gateway proof: [evidence/L1.4-gateway-log.txt](evidence/L1.4-gateway-log.txt)) |
| 4 | Three-line L1.5 note (what you saw after the turn, resume latency, one thing that survives and one that does not) | ✅ below |

**L1.5 note (checkpoint 4):**
1. After each turn the Actor went `RUNNING` → `SUSPENDED` within ~0.3 s, writing a new `VOLUMES` snapshot to S3 (`ate-snapshots`); no pod changed and the Session stayed `READY`.
2. Resume cost ~330–410 ms on top of the model call (first token 1055–1577 ms vs. 723–1164 ms at the gateway); every turn is a resume.
3. Survives: the conversation ("pelican" is in PostgreSQL) and files on the sandbox volumes. Does not survive: anything held only in process memory, such as a Go variable.

## Deliverables

- [x] Hello `Agent` manifest in the Platform repo, synced by ArgoCD: [course/platform/components/agents/custom/hello.yaml](../../course/platform/components/agents/custom/hello.yaml) (pushed to Gitea `platform/platform.git`)
- [x] Answer: what would you store in the DurableDir and what would you keep in memory? (below)

## What would I store in the DurableDir, and what would I keep in memory?

The agent is suspended after every turn, and only the DurableDir (`/data`) is saved. Memory is lost each time.

**DurableDir:** what I need on the next turn.
- Files the agent creates (code, reports, data)
- Progress of a long task (which step is done)
- Caches that are slow to rebuild

**Memory:** what I need only during one turn.
- Temporary results inside the turn
- Connections and clients (recreated on resume)

Chat history needs neither: it is already in PostgreSQL.
