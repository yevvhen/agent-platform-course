# CHANGES

Every modification to the code taken from `dimetron/kagent`, branch `feat/adk-declarative-workflows`,
commit `5e0ffea3` (Apache-2.0, a fork of `kagent-dev/kagent`), required by Apache-2.0 section 4(b).
Dates are 2026-12-07. Source paths are in the source repository; target paths are in this folder.

## Vendored package `go/adk/pkg/declarative` -> `internal/declarative`

| # | Change | Why |
|---|---|---|
| 1 | Moved the package from `github.com/kagent-dev/kagent/go/adk/pkg/declarative` to `internal/declarative` of this module (`example.invalid/course/workflow-agent`). No import line inside the package pointed at itself, so no import path inside it changed. | The package is not in kagent v1.0.1; an `internal` package of this module cannot be imported by anything else. |
| 2 | `load.go`: **removed `Registry.ParseConfig`** and its imports (`crypto/sha256`, `encoding/hex` stay; `configv1` is gone). | `ParseConfig` takes `*configv1.ADKWorkflowConfig`, a protobuf message that exists only on the branch (`adk.proto`), not in kagent v1.0.1. It is the one method that needed it. |
| 3 | `load.go`: **added `Registry.ParseDocument(data []byte, wantSHA256 string)`**. Same digest check as `ParseConfig`, the digest is optional, an empty document is an error, the document is then parsed with `Registry.Parse`. | Replacement for item 2 that needs no proto message; the harness uses it for every delivery channel. |
| 4 | `load_test.go`: `TestParseConfig` replaced by `TestParseDocument` (empty document, no digest, digest mismatch, validation against the registry). The helper `workflowConfig` became `digest`. | Follows items 2 and 3. |
| 5 | Added `adk29.go` and `adk29_test.go` (build tag `!adk_v26`): `Capabilities() model.Capabilities` for `stubModel` and the test models. | ADK Go v2.9.0 added `Capabilities()` to `model.LLM`. The default build targets v2.9.0 (kagent `main` links it; `go.mod` here requires v2.9.0 and `a2a-go v2.8.0`). `-tags adk_v26` leaves the files out and builds against v2.6.0, kagent v1.0.1's own pin, with `go.mod` set to v2.6.0 and `a2a-go v2.7.0`. |
| 6 | Nothing else: `spec.go`, `validate.go`, `build.go`, `nodes.go`, `cel.go`, `cel_node.go`, `hooks.go`, `mcp.go`, `prompts.go`, `registry.go`, `harness.go`, `capped_workflow.go`, `stub.go`, `doc.go`, every other test and `testdata/` are byte-identical to the commit. The package still imports kagent's `go/adk/pkg/tools` and `go/adk/pkg/outputschema`; both exist in v1.0.1. |  |

## Runtime `go/adk/examples/declarative/main.go` -> `cmd/workflow-agent/`

| # | Change | Why |
|---|---|---|
| 7 | Split into `main.go` (wiring), `document.go` (where the document comes from) and `registry.go` (model resolver, tools). Package comment and header rewritten. | The branch reads the document from `agentConfig.GetWorkflow()` (`ADKWorkflowConfig`, branch-only). |
| 8 | `loadDocument(reg, *configv1.ADKWorkflowConfig)` replaced by `resolveDocument(getenv, readFile, instruction)`. Channels, in order: env `WORKFLOW_DOCUMENT` (file path), env `WORKFLOW_DOCUMENT_YAML` (inline), the delivered agent instruction when it contains `adk.declarative/` (AgentTemplate `systemPromptFrom` or `systemPrompt`), the file baked at `/etc/workflow/agent-system.yaml`. Optional env `WORKFLOW_DOCUMENT_SHA256` pins the digest. | Stock kagent has no `workflowFrom`. |
| 9 | `newRegistry(model, workspace)` became `newRegistry(model, settings)`. Harness tools: `bash` is registered only when env `WORKFLOW_ENABLE_BASH=true` (the branch always registers it). | A shell in a workflow is an explicit decision, not a default. |
| 10 | `modelResolver(model, create)` became `modelResolver(model, baseURL, create)`. Without a delivered ModelConfig the branch used `OpenAIConfig{Model: name}` and the OpenAI SDK's own env default; here the base URL is `OPENAI_BASE_URL`, and an unset one is an error instead of a silent call to api.openai.com. | No provider key and no accidental direct call to the provider. **Also**: the model is now built by `createLLM` with ADK's `openaimodel` (OpenAI-compatible ModelConfig only: base URL, `chatCompletions`/`responses`, headers) instead of kagent's `agent.CreateLLM` and `models.NewOpenAIModel`. Those return kagent model types without `Capabilities()`, so kagent v1.0.1 packages do not compile with ADK v2.9.0 once `adk/pkg/agent` is imported. Other providers (Anthropic, Gemini, Bedrock, ...) are an error that says so. |
| 11 | Added env `WORKFLOW_STUB_MODEL=true`: every model name resolves to the offline stub. | A smoke test of the graph on the cluster with no model. |
| 12 | `main_test.go` rewritten (document order, digest pin, controller-only features, model resolver, kagent executor). The branch test that ran its `examples/workflow/*/agent-system.yaml` through `KAgentExecutor` was kept in spirit (`TestExamplesServeThroughTheKagentExecutor`) but no longer asserts the artifact author: `api/a2a.AuthorMetadataKey` does not exist in kagent v1.0.1. Added `examples_test.go`, `anti_test.go`, `testutil_test.go`, `adk29_test.go`. | The scripted model checks the route taken. |
| 13 | Agent card, telemetry, session store, `app.New` wiring: unchanged apart from moving. |  |

## Documents

| # | Change |
|---|---|
| 14 | `examples/llm-router.yaml`, `examples/writer-critics.yaml`, `examples/anti/*.yaml`: an attribution header (3 comment lines) was added; the content is unchanged. Of the 7 anti-pattern documents, 4 are kept (`converging_routes`, `fan_out_without_gather`, `unconditional_cycle`, `schema_mismatch`); the other 3 need Go tools the harness does not register. |

## New files that are not derived

`cmd/workflow-agent/validator.go`, `validator_test.go` and `reference.md` (2026-12-12): the `validate` and `mcp` modes. `main.go` gained the mode switch.

`go.mod`, `go.sum`, `Dockerfile`, `build-push.sh`, `apply.sh`, `manifests/*.yaml`, `.gitignore`, `.dockerignore`,
`README.md`, `README.uk.md`, `NOTICE`, this file. `build-push.sh`, `apply.sh` and the Dockerfile are modelled on
`course/Day2/labs/L2.3-byo-harness-adk-go/` (MIT, same author).
