# L2.2 A custom Harness and a shared AgentTemplate; sessions pinned to revisions

> — Local deploy (macOS arm64, kind), kagent v1.0.1, fork v1.0.1, agentgateway v1.8.1. Not run: Harness memory on the Platform's PostgreSQL (pgvector). Ukrainian: [README.uk.md](README.uk.md). Index: [../README.md](../README.md).

## Goal

1. Create a **Harness** (platform-owned: kagent runtime with compaction, its own WorkerPool).
2. Create one **AgentTemplate** (author-owned: behaviour) and use it from **two Agents**.
3. Edit the template and prove that existing **Sessions stay pinned** to the revision they were created on, while new Sessions get the new one.

## Prerequisites

Day 2 start state; `jq`; the kagent CLI. The Platform's ModelConfig `default-model-config` must answer: it calls agentgateway with the chat completions API, and its model is the default model of the provider whose key you gave `bootstrap.sh` (`kubectl get modelconfig default-model-config -n kagent -o jsonpath='{.spec.model}'` prints it). The lab names no model itself. The kagent controller has no address outside the cluster, so the lab calls the CLI through the Platform's wrapper, `course/platform/bootstrap/kagent-cli.sh`.

Work from the lab folder:

```bash
cd course/Day2/labs/L2.2-harness-and-template
export KAGENT=../../../platform/bootstrap/kagent-cli.sh
```

## Files

| File | What it is |
|---|---|
| `create-workerpool.sh` | copies `kagent-default` into a second pool `day2-pool` |
| `harness-day2.yaml` | `Harness` `day2-kagent`: `kagent.compaction`, own `workerPoolRef` |
| `agenttemplate.yaml` | `AgentTemplate` `support-persona` (prompt ends replies with `[v1]`) |
| `agents.yaml` | Agents `support-a` and `support-b`, both `template.ref: support-persona` |
| `pin-revisions.sh` | edit the template, wait for a new revision on both Agents, compare Session `preparedRevision`; fails on a timeout or a wrong result, puts the marker back at the end, can be run again |

## Steps

### 1. A second WorkerPool

```bash
./create-workerpool.sh
```

**Expected:** `kubectl get workerpools.ate.dev -n kagent` lists `kagent-default` and `day2-pool`. `day2-pool` shows `READY 1` and `RESOLVED True`, and has its own worker pod (`kubectl get pods -n kagent`). It took 15 s. The second pool schedules without extra setup. A WorkerPool is platform capacity, not an Agent property; a Harness points at one by name.

### 2. The Harness

```bash
kubectl apply -f harness-day2.yaml
kubectl get harness day2-kagent -n kagent -o yaml | sed -n '/^spec:/,$p'
```

A Harness has **no status** in v1.0.1: readiness shows on each Agent that uses it. Compaction needs at least one strategy; `compactionInterval: 3` summarizes every three completed user invocations. The CRD rejects `tokenThreshold` without `eventRetentionSize` and `overlapSize` without `compactionInterval`.

Memory (`kagent.memory.modelConfigRef`, an embedding ModelConfig) is commented out in the file. The Platform's PostgreSQL has no pgvector, and memory was not run.

### 3. Template and two Agents

```bash
kubectl apply -f agenttemplate.yaml -f agents.yaml
kubectl wait --for=condition=Ready agent/support-a agent/support-b -n kagent --timeout=420s
```

Each Agent gets **its own** revision, ActorTemplate and golden snapshot, even though the template is shared (the reusable resources have no binding to each other; the Agent pairs them). Compare:

```bash
for a in support-a support-b; do
  kubectl get agent $a -n kagent -o jsonpath="$a {.status.latestSuccessfulRevision}{\"\n\"}"
done
```

**Expected:** both Agents are Ready 7 s after the apply, with two different revision IDs (64 hex each).

### 4. Edit the template; watch the pins

```bash
./pin-revisions.sh
```

The script creates Session S1 on `support-a`, switches the template prompt marker (`[v1]` to `[v2]`, or back on a second run), waits until **both** Agents have a new revision (it stops with an error after `TIMEOUT`, 300 s), creates S2, prints `preparedRevision` for both Sessions and a `RESULT:` line. When it ends it puts the first marker back, so the template is as you applied it.

**Expected:** S1 keeps its revision, S2 gets the new one, and the last line says `RESULT: pinned`:

This is the output of the run of 2026-12-11. Your ids and revisions differ; the shape and the `RESULT:` line are the same.

```text
== before the edit (template marker [v1])
support-a latestSuccessfulRevision: e045389f8123d5641fa1b5647561ec47138501959f090b3c339920bd8cc5ef63
support-b latestSuccessfulRevision: 8b4e2f838a2243419d12a43d4acc8aec65de3938bc08ee0fe6c4bf62664826f2
session S1 (01a266f4-ab0c-7a4f-9189-fac05d89c827) preparedRevision: e045389f8123d5641fa1b5647561ec47138501959f090b3c339920bd8cc5ef63
== edit the shared AgentTemplate (prompt marker [v1] -> [v2])
== wait for a new revision on BOTH Agents (a golden snapshot each; up to 300s)
support-a latestSuccessfulRevision: 3b85b2a6b9f94595588978929ea55fe12c3e0b85569442d3d67c78b13a0f6b36
support-b latestSuccessfulRevision: fd70b34ff46983455907b7fe62d6ce0fc43a51aa0662ff188a12fdceece05ea0
== S1 is still pinned; a new session S2 gets the new revision
S1 (01a266f4-ab0c-7a4f-9189-fac05d89c827) preparedRevision: e045389f8123d5641fa1b5647561ec47138501959f090b3c339920bd8cc5ef63
S2 (01a266f4-efb0-7abb-a147-ae915157510d) preparedRevision: 3b85b2a6b9f94595588978929ea55fe12c3e0b85569442d3d67c78b13a0f6b36
RESULT: pinned. S1 kept its revision, S2 got the new one.
template marker put back to [v1]
```

Run it a second time: it works the same way. Putting `[v2]` back gives the same revision id as the first `[v2]`, because a revision is a hash of the content.

Then ask both Sessions:

```bash
../../../platform/bootstrap/kagent-cli.sh agent invoke --session <ID> --task "say hi" -n kagent
```

In the run S1 answered `Hi! How can I help you today? [v1]` and S2 answered `Hi! How can I help you today? [v2]`. A model can ignore the marker; that is a model result, not a platform result.

### 5. Break it on purpose

Patch the template with a bad reference, for example `modelConfig: {name: does-not-exist}`:

```bash
kubectl patch agenttemplate support-persona -n kagent --type merge -p '{"spec":{"modelConfig":{"name":"does-not-exist"}}}'
kubectl get agent support-a -n kagent -o jsonpath='{.status.latestSuccessfulRevision}{" desired="}{.status.desiredRevision}{"\n"}{range .status.conditions[*]}{.type}={.status} {.reason}{"\n"}{end}'
```

**Expected:**

```text
<64 hex, the old revision> desired=
ResolvedRefs=False ReferenceResolutionFailed
Compatible=False Blocked
Ready=False Blocked
```

The list shows only the failing conditions of interest. `desiredRevision` is empty and `latestSuccessfulRevision` is unchanged. A failed compile keeps the previous successful revision for **new** Sessions: a new Session still starts on the last good revision. Restore the template:

```bash
kubectl patch agenttemplate support-persona -n kagent --type merge -p '{"spec":{"modelConfig":{"name":"default-model-config"}}}'
kubectl wait --for=condition=Ready agent/support-a agent/support-b -n kagent --timeout=420s
```

Both Agents are Ready again.

## Checkpoint

- You can show two Agents with one `template.ref` and one `harnessRef`.
- S1 `preparedRevision` != S2 `preparedRevision`, and S1's value did not change after the edit.
- You can explain why a failed edit does not break existing Sessions.

## Troubleshooting

| Symptom | Likely cause |
|---|---|
| `harness ... workerPoolRef not found` / Agent `WorkerPoolNotFound` | `day2-pool` missing or in another namespace; `workerPoolRef` is namespace-local |
| Agents stay not Ready on `day2-pool` | the second pool has no ready workers (it had on 2026-12-11); point `harness-day2.yaml` back to `kagent-default` and re-apply |
| Compaction rejected on apply | at least one strategy is required; see the CEL messages |
| `kagent agent session get -o json` has no `.session.preparedRevision` | print the whole JSON; the field is `prepared_revision` in proto |
| `error: no new revision on both Agents after 300s` | the controller is still compiling, or the compile failed: read the table the script prints (`DESIRED` empty means a failed compile) and the Agent conditions; raise `TIMEOUT` on a slow machine |
| `error: no Session id` | the CLI cannot reach the controller: set `KAGENT` to the Platform's wrapper (see Prerequisites) |

## What was run

| Step | Result on 2026-12-11 |
|---|---|
| 1 `create-workerpool.sh` | `day2-pool` `READY 1`, `RESOLVED True`, own worker pod, 15 s |
| 2-3 Harness, template, two Agents | both Agents Ready 7 s after the apply; two different revisions |
| 4 `pin-revisions.sh` | `RESULT: pinned`; S1 answered `... [v1]`, S2 `... [v2]`; run twice; marker put back |
| 5 bad `modelConfig` | conditions as above; a new Session still got the last good revision; restored, both Agents Ready |

Not run: Harness memory (`kagent.memory`) on the Platform's PostgreSQL, which has no pgvector.
