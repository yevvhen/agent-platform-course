# Day 2 labs: Substrate internals, own harness on ADK Go, workflows

> — Local deploy (macOS arm64, kind), kagent v1.0.1, fork v1.0.1, agentgateway v1.8.1.
> Not run: a Codespace, Linux, `amd64`; and the three design sections that have no code (L2.3 MCP toolset, L2.4 refinement loop and tool node).
> Ukrainian: [README.uk.md](README.uk.md). Lecture: [../Lecture.md](../Lecture.md). Deck: [../slides.html](../slides.html).

Each lab ran once, on one machine (`observed 2026-12-11, kind platform-e2e, macOS arm64`). That is a record, not a measurement.

## Lab index

| Lab | Title | Needs a cluster | Time | Tested | Notes |
|---|---|---|---|---|---|
| [L2.1](L2.1-trace-revision/README.md) | Trace a kagent Agent down to its Actor: conditions, revisions, Harness, WorkerPool, `kubectl ate`, a Session | yes | about 30 min | 2026-12-11, PASS | every step ran |
| [L2.2](L2.2-harness-and-template/README.md) | A custom `Harness` and a shared `AgentTemplate`; sessions pinned to revisions | yes | 45 min | 2026-12-11, PASS | a bad `modelConfig` keeps new Sessions on the last good revision |
| [L2.3](L2.3-byo-harness-adk-go/README.md) | A `byo` harness in ADK Go: build, digest-pin, deploy | yes | 60-90 min, plus part B (tool and guard) | 2026-12-11, PASS | the Agent names `modelConfig: default-model-config` to get a virtual key. Not run: the MCP toolset of part B (design) |
| [L2.4](L2.4-workflow-graph/README.md) | ADK Go workflow graph: routing, parallel, human step, run locally | part A: no; part B needs the gateway | 30 min, plus part B (LLM node) | 2026-12-11, PASS | part B sends the `default` virtual key. Not run: the refinement loop and the tool node |
| [L2.5](L2.5-pi-go-byo/README.md) | Bonus: pi-go `v0.4.8` as `byo` | yes | about 20 min | 2026-12-11, PASS (on `v0.4.6`) | a lab copy (`day2-pi-go`) of the Platform's optional pi-go Harness. Not run: whether a `byo` runtime receives the MCP tools of a template |

L2.4 part A and the Go build in L2.3 work without a cluster; do them first if the cluster is not ready. Order before Day 3: L2.1, L2.2, L2.3, L2.4. L2.5 is optional.

## Day 2 start state (everything is already running)

Day 2 installs nothing. The start state is what Day 1 left, installed through ArgoCD from your Platform repo. All rows were observed on 2026-12-11.

| Item | How to check |
|---|---|
| Platform pods Ready: kagent, Substrate (`ate-system`: `ate-api-server`, `ate-controller`, `atelet`, `atenet-router`, `atenet-egress`), agentgateway, the shared S3 store | `kubectl get pods -n ate-system` and `-n kagent` |
| kagent v1.0.1 with fork v1.0.1 on kind node v1.37.0 | `kubectl get nodes -o wide`, `kagent version` |
| Snapshots in the shared S3 store on RustFS, bucket `ate-snapshots` | Harness `kagent-default`: snapshot location `s3://ate-snapshots/kagent/` |
| WorkerPool `kagent-default` and Harnesses `kagent-default`, `codex-default`, `claude-default` | `kubectl get workerpools.ate.dev,harnesses -n kagent` |
| ModelConfig `default-model-config` | `kubectl get modelconfig -n kagent` |
| The model | `kubectl get modelconfig default-model-config -n kagent -o jsonpath='{.spec.model}'` |
| agentgateway, reachable by a full DNS name (L2.3 chat, L2.4 part B) | `kubectl get svc -A \ | grep agentgateway` |
| Langfuse and the OTel Collector | `http://langfuse.localhost:8080`, sign in with the **Keycloak** button |
| `kubectl ate` (pinned `v1.0.1`) | `kubectl ate --help`, `kubectl ate get atespaces` |

There is no skip-ahead install on Day 2. If a Day 1 checkpoint failed, repair it against Day 1's checkpoints.

### The virtual key

Since 2026-12-11 everything that calls the gateway needs a virtual key. No file in this directory holds a key.

- An Agent gets the key from kagent's egress when its template names a ModelConfig (`modelConfig: default-model-config`).
- A client on your laptop reads it from the Secret `kagent/agentgateway-virtual-keys`, key `default`, and sends it as `OPENAI_API_KEY`.
- A call without the key is a 401 at the gateway. It shows in the Actor's log (the worker pod's log) and in the gateway's log, not as an egress error.

After any chat of Day 2 the model calls show in Langfuse as the gateway's spans. A managed `kagent` Agent adds its own spans (`invoke_agent`, `generate_content`, `a2a.request`). The two `byo` images of L2.3 and L2.5 send no span of their own. Reading traces is Day 4.

### Background

The objects these labs read and change (WorkerPool, ActorTemplate, Golden Tag, Actor, Session, revision) are explained in the [lecture](../Lecture.md), sections 2 to 4.

## Install: tools for Day 2

| Tool | Why | Check |
|---|---|---|
| Go `1.27.5` or newer | the lab `go.mod` files declare `go 1.27.5` | `go version` |
| Docker with `buildx` | L2.3 builds the image locally (optional: the lab uses the published image) | `docker buildx version` |
| `ko` | optional alternative to Docker. Not used in the labs. A `byo` image must be digest-pinned, so you must still push it and read the digest | `ko version` |
| kubectl / jq / git | inspection and scripts (kind itself is Day 1) | `kubectl version --client` |
| kagent CLI v1.0.1 | `agent session create`, `agent invoke`. Install the pinned one with `course/platform/bootstrap/install-kagent-cli.sh`; `course/platform/bootstrap/kagent-cli.sh` runs one command through a port-forward to the controller | `kagent version --client` |
| `kubectl ate` | read Actors and ActorTemplates (they are not CRDs). Install the pinned `v1.0.1` with `course/platform/bootstrap/install-kubectl-ate.sh` (it checks the SHA-256 from `platform-lock.json` and installs to `~/.local/bin`; `task install` runs it too). You have it already if you did the Day 1 prerequisites. On the Platform it works without a token: it acts as the shared identity `ate-client` and prints a warning | `kubectl ate --help` and `kubectl ate get actors -a kagent` (there is no `kubectl ate version`) |

### Images and the registry

The Platform has no image registry and needs none for these labs.

- L2.3 uses the image the learner repository's CI publishes, `ghcr.io/dimetron/agent-platform-course/day2-adk-byo`, referenced by digest.
- L2.5 uses the pi-go image pinned in `platform-lock.json`.
- A `byo` Harness must reference `image@sha256:<digest>`, because the controller refuses a tag.
- Building and pushing your own image is optional. It needs a registry the Substrate atelet can pull from over https: the atelet pulls the image itself, so `localhost:...` names do not work.

## Cleanup

```bash
kubectl delete -n kagent agent adk-go-byo support-a support-b day2-pi-go assistant --ignore-not-found
kubectl delete -n kagent harness adk-go-byo day2-kagent day2-pi-go --ignore-not-found
kubectl delete -n kagent egresspolicy day2-pi-go-egress --ignore-not-found   # never the Platform's own pi-go objects: ArgoCD owns them
kubectl delete -n kagent agenttemplate support-persona --ignore-not-found
kubectl delete -n kagent workerpools.ate.dev day2-pool --ignore-not-found
rm -f course/Day2/labs/_kagent        # only if build-push.sh created the symlink
# Do NOT delete the kind cluster: it is the shared Platform that Days 3 and 4 use.
```

Deleting a Harness that Agents still reference leaves those Agents not Ready; delete Agents first (the order above). These commands removed every lab object in the run; only Platform objects remained.
