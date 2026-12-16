# workflow-agent: a declarative workflow as a `byo` harness on stock kagent

> — kagent v1.0.1, ADK Go v2.9.0, agentgateway v1.8.1. Ukrainian: [README.uk.md](README.uk.md).
> What ran (section 9): the image build, the push, the `byo` Harness and Agent (`Ready=True`), a Session, three chat turns through the gateway, Langfuse spans, suspend and resume, and the start-time validator. It ran on a lab-local registry (section 6), not on a registry the Platform provides. **Not run:** human-in-the-loop through the kagent UI, a from-scratch cluster, Linux, `amd64`, the ConfigMap channel (c), `apply.sh` itself (the manifest was rendered with `sed` and a `wf-` name prefix), and the other examples.

## 1. What it is

A generic image that runs one `adk.declarative/v0.2` **AgentSystem** document (YAML: agents, graph nodes, CEL routes, callbacks) as a kagent `Harness` with `byo: {}`. The image holds no workflow-specific Go code. You give it a document, kagent gives it the model, the A2A server and the session store, exactly as in [L2.3](../../Day2/labs/L2.3-byo-harness-adk-go/README.md).

It is the course's version of the branch `feat/adk-declarative-workflows` (`dimetron/kagent`, commit `5e0ffea3`, Apache-2.0): the engine is that branch's `go/adk/pkg/declarative`, vendored; the runtime is that branch's `go/adk/examples/declarative/main.go`, changed so that it needs **no CRD change and no patched controller**. It compiles against `kagent/go` at tag v1.0.1.

|  | The branch | This harness on stock kagent v1.0.1 |
|---|---|---|
| Document reaches the container | ConfigMap, `AgentTemplate.spec.workflowFrom`, controller validates and delivers it as `agent.workflow` | env path, inline env, `systemPromptFrom` ConfigMap, or baked into the image (section 3) |
| Validation | at reconcile: an invalid document sets `Compatible=False` | **at pod start**: the process exits with the validator's message; read the pod log |
| Prompt sources `instruction_from` | `config_map` inlined by the controller; `secret` and `env` handled | **only `env: NAME`** (a literal from `Harness.spec.env`). `config_map` and `secret` are refused at load with `must be resolved by the kagent controller` |
| Document recorded in revision provenance | yes, with its SHA-256 | no. The baked image digest identifies the document; for the other channels, set `WORKFLOW_DOCUMENT_SHA256` to pin it |
| Per-node author labels in the chat UI | yes (`AuthorMetadataKey`, PR #3675) | no: kagent v1.0.1 has no such metadata; replies stream as separate artifacts |
| `bash` tool | registered | registered only with `WORKFLOW_ENABLE_BASH=true` |
| Needs | the fork's controller, CRDs and image | stock v1.0.1 controller and CRDs |

## 2. The document format in one table

Authoritative reference: [`docs/architecture/workflow-agents.md`](https://github.com/dimetron/kagent/blob/5e0ffea3a901ba0325a8c47525772e5237b6d24f/docs/architecture/workflow-agents.md) at the pinned commit. The validator is the vendored `internal/declarative/validate.go`; unknown keys are errors.

| Part | What you write | Notes |
|---|---|---|
| Envelope | `apiVersion: adk.declarative/v0.2`, `kind: AgentSystem`, `agents:` | the first agent is the root |
| Agent classes | `Workflow`, `LlmAgent`, `SequentialAgent`, `ParallelAgent`, `LoopAgent` | `LlmAgent` needs `model` and `instruction` |
| Workflow nodes | `function`, `cel`, `tool`, `llm`, `agent`, `join`, `workflow`, `parallel_worker`, `dynamic`, `hitl` | `function`, `dynamic` need Go registered in the image: this harness registers **none**, so documents here use `cel`, `llm`, `agent`, `join`, `tool` (harness tools, MCP) |
| Edges | `edges: [{from, to, route?}]`, `START`, `DEFAULT` | mutually exclusive routes must not converge on a non-join node |
| CEL | `cel` nodes: `vars`, `routes` (first match wins), `output`, `state_delta`; `retry.when`; callbacks `before_model`/`after_model`/`before_tool`/`after_tool` as `when` + `reject`/`accept` | type-checked and cost-limited at load |
| `model:` | any label, for example `reviewer` | resolves to the Agent's model (section 4); `stub` is the offline model |
| Tools | harness tools `read_file`, `write_file`, `list_files` (and `bash` if enabled); `mcp_servers` with a Streamable HTTP URL | — |

## 3. How the document gets in (evidence)

What a `byo` Harness can carry on kagent v1.0.1:

| Fact | Where |
|---|---|
| `Harness.spec` has exactly `kagent`/`codex`/`claude`/`byo`, `workload` (image, command, args), `env`, `substrate`. **No volumes, no ConfigMap mount, no `envFrom`.** | `go/api/v1alpha3/harness_types.go:132-163` |
| `env` is a list of literal `name`/`value`, at most 100; secret-backed env is "deferred" | `harness_types.go:154-157`, `runtime_types.go:8-20` |
| An actor has at most **32** environment variables, each value at most **32,768** characters (kagent checks it; the controller itself adds about 9) | `go/core/internal/substrate/actor_template.go:34,100-101,257-258`; `docs/architecture/telemetry.md:160` |
| The only volumes an actor gets are `data`, `egress-trust`, `actor-identity` | `actor_template.go:122-126` |
| `AgentTemplate.systemPromptFrom` (a same-namespace ConfigMap key) is resolved at reconcile and placed **verbatim** in `ADKAgentConfig.instruction` when `promptTemplate` is unset | `go/core/internal/translator/template.go:29-43`, `compiler.go:292-296`, `adkconfig/builder.go:115` |
| That config travels in the bootstrap bundle (config plus agent card: 256 KiB), not in env | `docs/architecture/configuration-and-compilation.md` "Configuration delivery" |

So a mounted file (the branch's design) is not possible on stock v1.0.1. The harness reads the document from the first of these that exists (`cmd/workflow-agent/document.go`, tested):

| # | Channel | How | Size | Use it for |
|---|---|---|---|---|
| a | file path in the image: env `WORKFLOW_DOCUMENT=/etc/workflow/examples/<file>.yaml` | the image ships every file of `examples/` | image | choosing among the shipped examples without a rebuild |
| b | env `WORKFLOW_DOCUMENT_YAML` | the document inline in `Harness.spec.env` | — | a tiny document |
| c | AgentTemplate `systemPromptFrom` (or `systemPrompt`) | the agent instruction holds the document; used when it contains `adk.declarative/` | 256 KiB bundle | **the ConfigMap path**: `manifests/agent-from-configmap.yaml`, `DOCUMENT_FILE=... ./apply.sh` |
| d | baked into the image at build time | `--build-arg WORKFLOW_DOCUMENT=<path>`, copied to `/etc/workflow/agent-system.yaml` | image | the default, and the Day 4 path: the digest identifies the document |

Order, first hit wins: `WORKFLOW_DOCUMENT` (must exist), `WORKFLOW_DOCUMENT_YAML`, a document in the instruction, the baked file. A prose instruction such as "You are a concise assistant." is ignored. Not run on a cluster: the claim that the instruction arrives verbatim is `observed` in source only.

## 4. Models and keys

Every `model:` label in the document resolves to the model of the Agent's `modelConfig` in the delivered config (`default-model-config` in the manifests, the Platform's gateway-backed ModelConfig): the label is a name, the Platform decides the model. This is how the branch's runtime does it. The ModelConfig's base URL is agentgateway, so the pod holds **no provider key** and none is in the image or in `Harness.spec.env`. Without a `modelConfig` on the Agent, labels become OpenAI-compatible model names at `OPENAI_BASE_URL` (a full DNS name, no key); if that variable is unset the start fails instead of calling api.openai.com. `WORKFLOW_STUB_MODEL=true` answers every call with the offline stub.

## 5. Files

```text
course/harness/workflow-agent/
  go.mod  go.sum            ADK Go v2.9.0, a2a-go v2.8.0; replace kagent/go => ./_kagent/go (v1.0.1 checkout, git-ignored)
  cmd/workflow-agent/       main.go (wiring), document.go (channels), registry.go (models, tools), *_test.go
  internal/declarative/     the vendored engine and its tests (Apache-2.0, see CHANGES.md)
  examples/                 llm-router.yaml, writer-critics.yaml, anti/*.yaml (rejected on purpose)
  manifests/                harness-and-agent.yaml (baked document), agent-from-configmap.yaml (ConfigMap)
  Dockerfile  build-push.sh  apply.sh
  LICENSE  NOTICE  CHANGES.md  README.md  README.uk.md
```

## 6. Build and deploy (observed 2026-12-07, kind platform, macOS arm64)

Needs the Day 1 Platform, Docker with buildx and **a registry the Substrate atelet can pull from**. The Platform has none, and `localhost:5001` (the L2.3 assumption) does **not** work as an image name on it. Why, and what ran:

- The atelet pulls the image itself (go-containerregistry inside the atelet pod, not the node's containerd). `localhost` there is the atelet pod. First attempt, `localhost:30500/...`: `Get "https://localhost:30500/v2/": dial tcp [::1]:30500: connect: connection refused; Get "http://localhost:30500/v2/": ... connection refused`.
- The atelet falls back to plain http only for `localhost` and RFC 1918 addresses. `registry.lab-registry.svc.cluster.local:5000` fails with `http: server gave HTTP response to HTTPS client`; the same name without a port hangs about 30 s on port 443 and fails. The Service **ClusterIP** (`10.96.43.37`, RFC 1918) works.
- kagent accepts any reference matching `^[^[:space:]@]+@sha256:[a-f0-9]{64}$`, so the ClusterIP form is valid.

The approach that ran (nothing Platform-owned changed): a registry `registry:2` pinned by digest (`sha256:a3d8aaa6...`, read with `docker buildx imagetools inspect`) in its own namespace `lab-registry`, one Deployment (emptyDir) and a NodePort Service `80 -> 5000`, `nodePort: 30500`, plus a dummy port `443 -> 5000` so that the atelet's https probe is refused at once instead of hanging. The host pushes through `kubectl port-forward svc/registry 30500:80 -n lab-registry` to `localhost:30500`; the atelet pulls `10.96.43.37/workflow-agent@sha256:...`. The digest is the same under both names.

```bash
git clone --depth 1 --branch v1.0.1 https://github.com/kagent-dev/kagent "$HOME/src/kagent-v1.0.1"
export KAGENT_SRC="$HOME/src/kagent-v1.0.1"
cd course/harness/workflow-agent
# registry reachable from the host (push) and from the atelet (pull); see the list above
REGISTRY=localhost:30500 PULL_REGISTRY=<registry Service ClusterIP> ./build-push.sh   # prints IMAGE_REF=<ClusterIP>/workflow-agent@sha256:...
export IMAGE_REF=<ClusterIP>/workflow-agent@sha256:<64 hex>
./apply.sh                                       # Harness + Agent "workflow-agent"; waits for Ready
```

Without `PULL_REGISTRY` the script prints the push name (`REGISTRY`), as before. Another shipped document without a rebuild: uncomment `WORKFLOW_DOCUMENT` in `manifests/harness-and-agent.yaml`. A document from a ConfigMap (**not run**):

```bash
DOCUMENT_FILE=examples/writer-critics.yaml ./apply.sh      # Agent "workflow-agent-cm"
```

Check the document the pod loaded: the start log has `workflow document source=... sha256=...`; the actor's stdout is in the worker pod's log (`kubectl logs -n kagent <worker pod>`, `kubectl ate logs actor` only works while the actor runs).

## 7. Chat (needs the Day 1 gateway; observed 2026-12-07)

```bash
kubectl port-forward svc/kagent-controller -n kagent 18083:8083 &
kagent --api-url http://localhost:18083 --gateway-url http://localhost:18083 -n kagent agent session create --agent workflow-agent --output-format json
kagent --api-url ... --gateway-url ... -n kagent agent invoke --session <ID> --task "Why is the sky blue?"
```

Observed for `llm-router` (three messages from the L4.6 dataset, one session): each reply is two lines, the classifier label (`question`, `exclamation`, `statement`), then the handler's answer. The model call goes through agentgateway (`gpt-oss:120b`).

## 8. Break it on purpose (observed 2026-12-07)

Deliver one of `examples/anti/*.yaml` (`WORKFLOW_DOCUMENT=/etc/workflow/examples/anti/converging_routes.yaml` in `Harness.spec.env`): the Agent never becomes `Ready` (`rebuilding after golden failure`; the Harness and Agent are accepted by the API server) and the worker pod's log carries the start error. **The message is not the topology one.** All four anti documents use `function` nodes, and this image registers no Go function, so the validator stops first:

```text
load workflow document (file /etc/workflow/examples/anti/converging_routes.yaml): invalid AgentSystem document:
  agents[0].nodes[0].function: function "classify" is not registered
  agents[0].nodes[1].function: function "bug_handler" is not registered
  ...
```

`non-JoinNode fan-in` and the other topology messages appear only in the offline tests, which register no-op functions (`cmd/workflow-agent/anti_test.go`). To see the topology message in the cluster, write an anti document with `cel` and `llm` nodes. `fan_out_without_gather` is refused on the first turn, not at start (offline test only).

## 9. Offline tests and evidence

```bash
cd course/harness/workflow-agent
ln -s "$KAGENT_SRC" _kagent                      # once; go.mod replaces kagent/go with it
go build ./... && go vet ./... && go test ./...
```

No network and no key are needed: the model is a scripted stub. The tests: the vendored engine tests; each example loaded and run one turn with a scripted model, checking the **route taken** (`llm-router`: four classifier replies, three handlers and the off-script `DEFAULT`; `writer-critics`: publish on approval, stop at turn 5); four anti-pattern documents rejected; the four delivery channels and their order; the digest pin; prompt sources the controller would have resolved; the model resolver; the kagent executor streaming artifacts.

| Claim | Label | Detail |
|---|---|---|
| Builds, vets, all tests pass: kagent v1.0.1 packages + ADK Go v2.9.0 (the default) | `observed locally` | go1.27.4 darwin/arm64, 2026-12-07; needs `a2a-go v2.8.0`. kagent's own `adk/pkg/agent.CreateLLM` does **not** compile on ADK v2.9.0 (its model types lack `Capabilities()`), so the harness builds the model with ADK's `openaimodel` instead (CHANGES.md item 10): OpenAI-compatible ModelConfig only |
| Same, ADK Go v2.6.0 (the fallback, `-tags adk_v26`) | `observed locally` | passes; without the tag it fails `adk29.go:12:44: undefined: adkmodel.Capabilities` |
| Builds, vets, all tests pass: kagent `main` (`ef26b1d`, 2026-12-04) + ADK Go v2.9.0 | `observed locally` | no tag; `replace` to the main checkout, `substrate v1.1.0-alpha1`, regenerated `go.sum` |
| A v2.9.0 image runs against the v1.0.1 controller | `observed 2026-12-07, kind platform, macOS arm64` | bootstrap, golden snapshot, three chat turns, suspend and resume all worked (rows below) |
| The engine needs only `ParseConfig` removed | `observed locally` | CHANGES.md items 2-3 |
| Image build (`docker buildx build`, `linux/arm64`) | `observed 2026-12-07, kind platform, macOS arm64` | PASS. golang 1.27.3 builder, distroless static; 23.6 MB image (`docker image inspect`), `arm64`; about 59 s incl. `go mod download`; index digest `sha256:3bd8b709...` (manifest list with the arm64 image and a BuildKit attestation manifest; the atelet pulled it without trouble) |
| Registry push | `observed 2026-12-07, kind platform, macOS arm64` | PASS, to `localhost:30500` through the port-forward to the lab registry (section 6) |
| Offline start (`docker run`, `WORKFLOW_STUB_MODEL=true`) | SKIP | the entrypoint fetches the kagent bootstrap bundle first: `bootstrap: decode bootstrap descriptor: unexpected end of JSON input`; it cannot run outside kagent |
| `kubectl apply` of Harness and Agent (kagent v1.0.1 CRDs) | `observed 2026-12-07, kind platform, macOS arm64` | PASS, names prefixed `wf-` in a `sed` copy of the manifest; `Accepted`, `ResolvedRefs`, `Compatible`, `EgressPoliciesApplied` all True |
| Agent `Ready=True`, `workloadImage` equals the digest | `observed 2026-12-07, kind platform, macOS arm64` | PASS after the registry fix (section 6): `Ready=True` 15 s after the third image reference, message `ActorTemplate golden snapshot is ready`. FAIL with `localhost:...` and with `*.svc.cluster.local`, errors in section 6. The `workloadImage` field holds the ClusterIP reference with the digest |
| Session, chat, model call through agentgateway | `observed 2026-12-07, kind platform, macOS arm64` | PASS. Session created, an Actor started; `question` / `exclamation` / `statement` messages from the L4.6 dataset each got the label then a handler answer; the second turn after suspend took 1.9 s |
| Langfuse spans | `observed 2026-12-07, kind platform, macOS arm64` | PASS. After 3 turns, gateway spans `POST /v1/chat/completions%` 76 to 82; agent-runtime spans (`invoke_agent classify` x3, `invoke_agent react_exclamation`, `invoke_workflow llm_router` x3, `invoke_node route` x3, `generate_content gpt-oss:120b` x6) in `default.events_core` |
| Suspend and resume with a snapshot | `observed 2026-12-07, kind platform, macOS arm64` | PASS. `ACTOR_STATE_SUSPENDED` in `kubectl ate get actors -a kagent` about 35 s after the last reply; the next message in the same session was answered and the Actor suspended again |
| Start-time validator | `observed 2026-12-07, kind platform, macOS arm64` | PASS with a corrected claim: the pod fails at start and the Agent stays not `Ready`, but with `function "classify" is not registered` (section 8), not `non-JoinNode fan-in` |
| Egress from the actor | `observed 2026-12-07, kind platform, macOS arm64` | the actor reached the gateway through the Agent's ModelConfig; no EgressPolicy change was needed |
| HITL through the kagent UI | not run | — |
| From scratch cluster, Linux, `amd64`, ConfigMap channel (c), `apply.sh`, the other examples | not run |  |
| The instruction reaches the runtime verbatim (channel c) | `observed` in v1.0.1 source only | never run |

Result lines (`go1.27.4 darwin/arm64`, 2026-12-07, `observed locally`). 0 failures in every run; the count was measured on an earlier v2.6.0 run: 86 top-level tests, 219 with subtests.

```text
# kagent v1.0.1 packages + ADK Go v2.9.0 (default build)
go build ./...  -> exit 0
go vet ./...    -> exit 0
ok  	example.invalid/course/workflow-agent/cmd/workflow-agent	1.436s
ok  	example.invalid/course/workflow-agent/internal/declarative	1.762s

# kagent v1.0.1 packages + ADK Go v2.6.0 (go build -tags adk_v26; go.mod: adk v2.6.0, a2a-go v2.7.0)
go build -tags adk_v26 ./...  -> exit 0
go vet -tags adk_v26 ./...    -> exit 0
ok  	example.invalid/course/workflow-agent/cmd/workflow-agent	1.420s
ok  	example.invalid/course/workflow-agent/internal/declarative	1.707s

# kagent main ef26b1d + ADK Go v2.9.0 (go.mod replace -> main, substrate v1.1.0-alpha1)
go build ./...  -> exit 0
go vet ./...    -> exit 0
ok  	example.invalid/course/workflow-agent/cmd/workflow-agent	1.248s
ok  	example.invalid/course/workflow-agent/internal/declarative	1.450s

# what fails if the harness keeps kagent's agent.CreateLLM on ADK v2.9.0
_kagent/go/adk/pkg/agent/agent.go:479:10: cannot use ... (value of type *models.OpenAIModel) as "google.golang.org/adk/v2/model".LLM
  value in return statement: *models.OpenAIModel does not implement ... (missing method Capabilities)   (same for Mistral, Ollama, Bedrock, Anthropic, SAP AI Core)
```

The `-tags adk_v26` and `main` runs used scratch copies of this folder with a regenerated `go.sum`.

## 9a. Check a document without starting an agent (2026-12-12)

> : the unit tests, both modes on a laptop, and the MCP mode on the Platform through agentgateway, where the agent `agent-builder` used it to build a workflow agent.

The same binary has two more modes (`cmd/workflow-agent/validator.go`). Both use the harness's own registry, parser and graph builder on an offline model, so a document that passes is one this image accepts at start.

| Mode | Command | What you get |
|---|---|---|
| CLI | `workflow-agent validate FILE` | JSON with `valid`, or the `stage` (`parse`, `build`) and the engine's message with the field path; exit 1 when not valid |
| CLI, one turn | `workflow-agent validate -input "text" -reply "label" FILE` | also runs one turn offline: `ran` lists the nodes in order, `final` is the last text. `-reply` makes every model call answer with that text, which picks a route |
| MCP server | `workflow-agent mcp -addr :8080` | Streamable HTTP at `/mcp`, stateless, with the tools `validate_agent_system`, `dry_run_agent_system` and `get_agent_system_reference` (the format on one page) |

On the Platform the MCP mode runs as the Deployment `workflow-validator` in `kagent`, behind agentgateway (RemoteMCPServer `workflow-validator`). It calls no model and can reach nothing on the network, so a document that names `mcp_servers` fails there with a connection error.

## 10. Using it from Day 4 (L4.5)

Path `course/harness/workflow-agent`. A learner builds the image from a v1.0.1 checkout (`KAGENT_SRC`, `./build-push.sh`), sets `IMAGE_REF`, runs `./apply.sh`, and chats with `workflow-agent`. The registry is the open point: the Platform has none, and the image name must work from inside the atelet pod (section 6). To run **their own** document: `WORKFLOW_DOCUMENT=path/to/doc.yaml ./build-push.sh` (baked, the digest changes with the document) or `DOCUMENT_FILE=doc.yaml ./apply.sh` (ConfigMap, **not run**). Offline check first: `go test ./...`.

## 11. Licence

The course repository is MIT. **This folder carries Apache-2.0 code** (the vendored engine and the runtime derived from it): see [LICENSE](LICENSE), [NOTICE](NOTICE) and [CHANGES.md](CHANGES.md). Keep them with the code if you copy it elsewhere.
