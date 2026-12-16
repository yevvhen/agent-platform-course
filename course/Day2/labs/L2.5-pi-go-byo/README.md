# L2.5 Bonus: pi-go v0.4.8 as a `byo` harness

> — Local deploy (macOS arm64, kind), kagent v1.0.1, fork v1.0.1, agentgateway v1.8.1. Ukrainian: [README.uk.md](README.uk.md). Index: [../README.md](../README.md).
> Not run: whether a `byo` runtime receives the MCP tools of a template. pi-go `v0.4.8`, the pin in `course/platform/platform-lock.json` since 2026-12-15; the run of 2026-12-11 used `v0.4.6`, and `v0.4.8` has not been run (it differs only in the image, whose `linux/amd64` variant now holds amd64 binaries). This is a stretch exercise, not a graded lab.

## Goal

Run an agent you did not write (pi-go, a Go coding agent on ADK Go) under the `byo` contract from L2.3, and fill in a gap checklist: where does a third-party agent differ from the contract?

## What the Platform already has

pi-go is an option of the Platform, off by default. `HARNESS_PI_GO=true` for `bootstrap.sh` (shell or `.env`) adds the Harness `pi-go`, the AgentTemplate `pi-go` and four EgressPolicies in `kagent` (`course/platform/components/harnesses/templates/pi-go.yaml`). This lab does not need that option and does not touch those objects: `harness-pi-go.yaml` is a copy under its own names (`day2-pi-go`), so you can read every field and change it.

|  | The Platform's option | This lab's file |
|---|---|---|
| Names | Harness and AgentTemplate `pi-go` | Harness, Agent and EgressPolicy `day2-pi-go...` |
| Managed by | ArgoCD (a manual change is reverted) | you, with `kubectl apply` |
| Image | `harnesses.piGo.image` in the lock file | the same digest, written in the file |
| Tools | two kagent MCP servers on the AgentTemplate | none |

## What a third-party `byo` image needed (seen on the Platform, 2026-12-10 and 2026-12-11)

- **No image build.** The image is published and pinned by digest in the lock file, and it is pulled from `ghcr.io`, so this lab needs no registry.
- **The task store address.** Without `KAGENT_TASK_STORE_ADDRESS` pi-go keeps tasks in memory and every turn ends with `task not found`.
- **The model route.** kagent v1.0.1 gives a `byo` runtime no ModelConfig; pi-go then looks for an Ollama on `localhost` and the task fails. `PI_MODEL=openai/<model>` and `PI_BASE_URL` name the Platform's gateway instead. The model is the same for every Agent on the Harness.
- **Egress.** The Actor resolves only the hosts its EgressPolicies name: the gateway and the controller.
- **No key in the Harness.** The gateway holds the provider key. The gateway's virtual key is added by kagent's egress for the ModelConfig the Agent names.
- **Not working yet:** an Agent on pi-go did not use the MCP tools of its AgentTemplate. Whether a `byo` runtime receives the tool list was not tested.

## Steps

Working directory: `cd course/Day2/labs/L2.5-pi-go-byo`. About 20 minutes; the first start pulls the image.

1. Read the model your Platform serves and apply the file with it:

   ```bash
   MODEL="$(kubectl get modelconfig default-model-config -n kagent -o jsonpath='{.spec.model}')"
   echo "$MODEL"
   sed "s|REPLACE_MODEL|$MODEL|" harness-pi-go.yaml | kubectl apply -f -
   kubectl wait --for=condition=Ready agent/day2-pi-go -n kagent --timeout=420s
   ```

   **Expected:** `agent.api.kagent.dev/day2-pi-go condition met`; the Agent was Ready 25 s after the apply. If not: `kubectl get agent day2-pi-go -n kagent -o jsonpath='{range .status.conditions[*]}{.type}={.status} {.message}{"\n"}{end}'`.

2. Chat, twice in one Session:

   ```bash
   K=../../../platform/bootstrap/kagent-cli.sh
   SID="$($K agent session create --agent day2-pi-go --output-format json | jq -r .session.id)"
   $K agent invoke --session "$SID" --task "Remember the word pelican. Reply with OK." --stream
   $K agent invoke --session "$SID" --task "Which word did I ask you to remember?" --stream
   ```

   **Expected:** the first answer is `OK`; the second says `You asked me to remember the word pelican.` Between the two turns the Actor is suspended: `kubectl ate get actors -a kagent` shows `session-<SID>` as `ACTOR_STATE_SUSPENDED`.

3. Open `http://langfuse.localhost:8080` and find the two model calls. **Expected:** the spans of the service `agentgateway-proxy` (`POST /v1/chat/completions`) for the model calls, and no span from pi-go itself. Note which spans you see.

4. Secrets audit: read the Harness (`kubectl get harness day2-pi-go -n kagent -o yaml`). **Expected:** `env` holds `KAGENT_TASK_STORE_ADDRESS`, `PI_MODEL` and `PI_BASE_URL` only. No key.

5. Fill the checklist, then clean up:

   ```bash
   kubectl delete -f harness-pi-go.yaml --ignore-not-found
   ```

## Gap checklist (fill in)

| Contract item | Pass / fail / unknown | Note |
|---|---|---|
| Digest-pinned image + explicit command |  |  |
| Bootstrap bundle consumed (`/config`) or ignored |  |  |
| TaskStore calls succeed (task found on the second turn) |  |  |
| `/readyz` on 8081 only after A2A listens |  |  |
| The conversation survives suspend |  |  |
| Model traffic goes through agentgateway (a span in Langfuse) |  |  |
| The agent's own telemetry reaches Langfuse |  |  |
| Egress: only the hosts in the EgressPolicy resolve |  |  |
| MCP tools from a template reach the runtime |  |  |

## Troubleshooting

| Symptom | Likely cause |
|---|---|
| `ollama not reachable at localhost:11434`, task `TASK_STATE_FAILED` | `PI_MODEL` or `PI_BASE_URL` missing on the Harness |
| `no such host` for the gateway | the Agent does not list the EgressPolicy |
| `task not found` (gRPC status 5) | `KAGENT_TASK_STORE_ADDRESS` missing, or the controller origin not in the EgressPolicy |
| HTTP 401 from the gateway | no virtual key on the call: the Agent's template names no ModelConfig |
| `Agent does not have a ready prepared revision` | the Agent was deleted and created again; start a new Session |

## What was run

Run on 2026-12-11 ([record]), the steps as written.

| Step | Result |
|---|---|
| 1 apply, wait | Agent Ready 25 s after the apply (image pulled from `ghcr.io`) |
| 2 two turns, one Session | `OK`; the Actor was suspended between the turns; the second answer named `pelican` |
| 3 Langfuse | the gateway's spans for the model calls; no span from pi-go itself |
| 4 secrets audit | `env` holds `KAGENT_TASK_STORE_ADDRESS`, `PI_MODEL`, `PI_BASE_URL` only |
| 5 cleanup | every lab object removed |

Not run: whether a `byo` runtime receives the MCP tools of a template; a Codespace, Linux, `amd64`.
