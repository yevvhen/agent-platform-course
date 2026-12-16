# L4.5 — A declarative CEL agent: run the course harness, break the document, preview `workflowFrom`

> Українською: [README.uk.md](README.uk.md). Optional homework, about 2 h. The harness it uses is the course's own, in [`course/harness/workflow-agent/`](../../../harness/workflow-agent/README.md). The example document is `course/harness/workflow-agent/examples/llm-router.yaml` (from `dimetron/kagent@5e0ffea3`, Apache-2.0; attribution is kept in that folder, so this lab holds no copy). Lecture: [Day 4, block 5](../../Lecture.md).

**Goal.** Run a workflow written as an `adk.declarative/v0.2` YAML document (CEL for routing, `llm` nodes for model calls) on stock kagent `v1.0.1` as a `byo` image, break the document on purpose, and see what the controller path (`workflowFrom`, preview) would add.

**Prerequisites.** L2.3 (a `byo` Harness, digest-pinned image) and L2.4 (a workflow graph in Go). Day 1 Platform running; a model route through agentgateway (Day 3). Docker with buildx, Go, `git`, `kubectl`, the `kagent` CLI `v1.0.1`, and **a registry the Substrate atelet can pull from** (the Platform has none; see Part B).

## What is true today (read before you start)

| Fact | Label |
|---|---|
| The format is not in any kagent release, `v1.0.1` included. Upstream PR #3673 is stale, #3676 (library core) was closed 2026-12-06 | `documented` (`research/notes/ADK-MATERIALS-REVIEW-2026-12-07.md`, read 2026-12-07) |
| ADK Go has no public declarative loader and no evaluation package | `documented` |
| The course harness vendors the branch's `declarative` package and a runtime derived from it, and needs no CRD or controller change on stock `v1.0.1`. Its README reports `go build`, `go vet` and `go test` passing offline on a laptop on 2026-12-07 | `observed` by its author, locally; **not rerun by this lab's author** |
| Image build and push, `byo` Harness and Agent applied, Agent `Ready=True`, a Session, three chat turns (classifier label, then the branch answer) through agentgateway, gateway and agent-runtime spans in Langfuse, suspend and resume, validator refusal at pod start. An ADK Go v2.9.0 `byo` image worked with the v1.0.1 controller | `observed 2026-12-07, kind platform, macOS arm64` (harness README, section 9; one run) |
| `hitl` through the kagent UI, a from-scratch cluster, Linux or amd64, the ConfigMap channel | not run |
| The Platform has no image registry. The atelet pulls the image itself, speaks plain http only to `localhost` and RFC 1918 addresses, and `localhost` there is the atelet pod, so `localhost:5001` does not work as an image name | `observed 2026-12-07` (harness README, section 6) |
| `AgentTemplate.spec.workflowFrom` is not in the `v1.0.1` CRDs; it exists on the branch only | `observed` (branch diff) |
| On stock `v1.0.1` an invalid document fails **at pod start** (read the pod log), not at reconcile with `Compatible=False` | `documented` (harness README, section 1) |

## Part A — offline: read, test, break the document (45 min)

1. Read `course/harness/workflow-agent/README.md` sections 1 to 4 and 9. Read `examples/llm-router.yaml` (its header names the source). Draw the graph: START, `classify`, `route`, three branch nodes; mark the `routes` rule behind each branch and the edge that takes `DEFAULT`.
2. Run the offline tests as its section 9 says (`ln -s "$KAGENT_SRC" _kagent`, then `go build ./... && go vet ./... && go test ./...`; needs a `v1.0.1` checkout of kagent, no network, no key; the model is a scripted stub). Expected: all pass. Write down your Go version and the result.
3. Break the document. The folder ships four refused documents in `examples/anti/` (`unconditional_cycle`, `converging_routes`, `fan_out_without_gather`, `schema_mismatch`); read each and say which rule it breaks. Then write two of your own on a copy of `llm-router.yaml`: (a) end a branch on a `tool` node; (b) make two concurrently running nodes write the same `output_key`. Expected messages are in `validate.go` of the branch: "terminal tool node emits structured output that A2A clients do not display; end the branch with a function node" and "... both write the state key ...; give each its own output_key". How to feed your document to the tests or the binary is in the harness README (`WORKFLOW_DOCUMENT`); the validator messages above come from the branch source. In the cluster the message is in the worker pod log (Part B step 4); the offline tests, which register no-op Go functions, show the topology messages.

## Part B — run it as a `byo` image on stock `v1.0.1` (about 1 h)

**Registry first.** The Platform provides none, and the name must work **inside the atelet pod**, which pulls the image itself (harness README, section 6). The run used a lab registry: `registry:2` pinned by digest in its own namespace `lab-registry`, a NodePort Service `80 -> 5000` (`nodePort: 30500`) plus a dummy `443 -> 5000`, and `kubectl port-forward svc/registry 30500:80 -n lab-registry` for the push. Use the **ClusterIP** of that Service in the image name: `localhost:5001` and `*.svc.cluster.local` names failed (exact errors in the harness README). Ask your instructor for the registry, or create the same one; this is not a Platform component.

Build: `REGISTRY=localhost:30500 PULL_REGISTRY=<ClusterIP> ./build-push.sh` (it bakes `examples/llm-router.yaml` and prints `IMAGE_REF=<ClusterIP>/workflow-agent@sha256:...`), `export IMAGE_REF`, `./apply.sh` (the run applied a `wf-` renamed copy of the manifest; `apply.sh` itself was not run), wait for Ready. Ready took 15 s once the image name was right.

1. Check the actor's start log line `workflow document source=... sha256=...` in the worker pod log (`kubectl logs -n kagent <worker pod>`): that digest identifies your document.
2. Invoke with messages from `../L4.6-langfuse-optimisation-loop/dataset.jsonl`: `kagent agent invoke --session <ID> --task "..." -n kagent` (through a port-forward to `svc/kagent-controller`, port 8083, as the Day 1 install test does). Observed with three of them: each reply has the classifier label (`question`, `exclamation`, `statement`) and then the answer of that branch. Check: a question is answered in at most three sentences; an exclamation gets one short sentence with no question; an off-script classifier reply takes `DEFAULT` (offline tests only).
3. Open Langfuse (`http://langfuse.localhost:8080`). Observed after three turns: gateway spans `POST /v1/chat/completions%` rose by 6, and agent-runtime spans appeared (`invoke_workflow llm_router`, `invoke_node route`, `invoke_agent classify` and `react_exclamation`, `generate_content gpt-oss:120b`). Write what you see in the table.
4. Break it on purpose: set `WORKFLOW_DOCUMENT=/etc/workflow/examples/anti/converging_routes.yaml` in `Harness.spec.env` of a second Harness and Agent. The Agent stays not `Ready` and the worker pod log shows `invalid AgentSystem document: ... function "classify" is not registered` (observed). It is **not** `non-JoinNode fan-in`: the anti documents use `function` nodes and the image registers none. For the topology message, write a `cel`/`llm` document with converging routes.
5. Suspend: about 35 s after the last reply `kubectl ate get actors -a kagent` shows `ACTOR_STATE_SUSPENDED`; one more message in the same session resumes it (observed).
6. Other ways to deliver a document (env, ConfigMap through the Agent's instruction) are in the harness README, section 3; the ConfigMap channel was not run.

## Part C — preview: the controller path (instructor, a separate cluster)

`AgentTemplate.spec.workflowFrom` is on the branch only: a ConfigMap key, validated at reconcile (`Compatible=False`, reason `UnsupportedConfiguration` for a bad document), delivered with a SHA-256 in the revision provenance. Build the controller, CRDs and `workflow-agent` image from commit `5e0ffea3` on a **separate kind cluster**; mixing a branch controller with `v1.0.1` breaks "build against the same kagent as the controller". Apply the branch's `go/adk/examples/workflow/llm-router/manifests.yaml`. **Do not run the branch's `deploy.sh`**: it is hard-wired to the author's k3s over `ssh k3s` and a `localhost:5001` registry. Not run.

## Cleanup

Delete the Agent and Harness (`kubectl delete` of what `apply.sh` made) and, if you created it, the `lab-registry` namespace; stop your port-forwards; remove the `_kagent` symlink. Revert any Platform repo change through Git. Do not edit files under `course/harness/`.
