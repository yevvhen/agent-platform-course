# L2.1 Trace a kagent Agent down to its Actor

> — Local deploy (macOS arm64, kind), kagent v1.0.1, fork v1.0.1, agentgateway v1.8.1.
> Ukrainian: [README.uk.md](README.uk.md). Index: [../README.md](../README.md).
> The folder keeps its old name because the scripts of this lab live here.

## Goal

Follow one kagent `Agent` through the same Substrate objects the Platform runs: Agent → `harnessRef` → WorkerPool → SandboxConfig → revision → golden snapshot. A kagent Session runs as one Actor.

Time: about 30 minutes.

## Prerequisites

- Day 2 start state ([../README.md](../README.md)): the Platform is running. You install nothing.
- `kubectl`, `jq`, `kubectl ate` (pinned `v1.0.1`) and the kagent CLI (pinned `v1.0.1`, run through the Platform's wrapper).

Work from the lab folder. Every script below runs from here:

```bash
cd course/Day2/labs/L2.1-trace-revision
```

## The lab

### B0. Create the `assistant` Agent (skip if you have it)

```bash
kubectl apply -f assistant-agent.yaml
kubectl wait --for=condition=Ready agent/assistant -n kagent --timeout=300s
```

Expected: `agent.api.kagent.dev/assistant condition met`. The Agent was Ready 20 s after the apply in the run. The controller compiles a revision, applies an ActorTemplate in ate-api, and the golden runtime boots and is snapshotted.

kagent's templates and Sessions use VOLUMES fidelity, so process memory does not survive a suspend.

### B1. Read the Agent status

```bash
AGENT=assistant NS=kagent ./trace-agent.sh        # all sections, read-only
```

Section 1 prints the facts that matter:

| Field | Meaning |
|---|---|
| `conditions` | `Accepted`, `EgressPoliciesApplied`, `ResolvedRefs`, `Compatible`, `Ready` |
| `desiredRevision` | the revision compiled from the current spec; empty when compilation failed |
| `latestSuccessfulRevision` | the revision new Sessions pin; it stays at the old value during pending or failed edits |
| `workloadImage` | the digest-pinned runtime image of the desired revision |

**Expected** (as seen on 2026-12-11; your hashes differ):

```text
Accepted=True (Accepted)
EgressPoliciesApplied=True (Applied)
ResolvedRefs=True (Resolved)
Compatible=True (Compatible)
Ready=True (Ready)
desiredRevision=<64 hex>
latestSuccessfulRevision=<64 hex, equal to desiredRevision>
workloadImage=ghcr.io/kagent-dev/kagent/golang-adk@sha256:<64 hex>
```

### B2. Find the Harness, pool and sandbox class

The same script follows `spec.harnessRef` to the Harness, then `spec.substrate.workerPoolRef` to the WorkerPool, then prints `status.sandboxClasses[]`. On the Platform it shows:

- Harness `kagent-default`: `kagent: {}`, no `workload` block, pool `kagent-default`, snapshot location `s3://ate-snapshots/kagent/`.
- WorkerPool `kagent-default`: `class=gvisor configRef=gvisor-default`.
- SandboxConfig `gvisor-default`.

Answer:

1. Which runtime variant does the Harness select (`kagent`, `codex`, `claude` or `byo`)?
2. Is there a `workload` block? (For the built-in Harnesses it is omitted; the controller chooses the release image.)
3. Which sandbox class does the pool use, and which `SandboxConfig` does it resolve to?

### B3. Ask the schemas, not the docs

```bash
./explain.sh        # kubectl explain for agent.status, harness.spec, workerpool.spec ...
```

Expected: seven sections, no error. In `harness.spec.substrate`, `workerPoolRef` and `snapshotPolicy` are marked `-required-`. To look at one path, pass `--api-version`:

```bash
kubectl explain harness.spec.substrate --api-version=api.kagent.dev/v1alpha3
```

### B4. Look at what Substrate does

```bash
kubectl get pods -n ate-system
AGENT=assistant ./ate-logs.sh ate-controller
AGENT=assistant ./ate-logs.sh ate-api-server
```

The scripts discover pod names; they do not assume them. Expected: `ate-controller` log lines are JSON `Handle RPC` records, for example `GetActorTemplate` for the template `assistant-<12 hex>` and `GetActor` for the golden Actor. Look for them in the minutes around your Agent's creation.

### B5. See Actors and ActorTemplates (`kubectl ate`)

Actors and ActorTemplates are **not** CRDs: `kubectl get actor` answers `the server doesn't have a resource type "actor"`. Only the control plane knows them.

```bash
kubectl ate --help                       # there is no "kubectl ate version"
kubectl ate get atespaces
kubectl ate get actor-templates -a kagent
kubectl ate get actors -a kagent
kubectl ate get workers
```

`kubectl ate` works on the Platform with no token. It prints a warning that you act as the shared identity `ate-client`. Expected: Atespace `kagent`; ActorTemplate `assistant-<12 hex>` with a Golden Tag (a UUID); one Worker in `WORKER_STATE_ACTIVE` with `ACTORS 1/1000`.

### B6. Create a Session and watch the state

The kagent CLI reaches the controller through the Platform's wrapper, which opens a port-forward for one command:

```bash
KAGENT=../../../platform/bootstrap/kagent-cli.sh
SESSION=$($KAGENT agent session create --agent assistant -n kagent --output-format json | jq -r .session.id)
echo "$SESSION"
$KAGENT agent session list -n kagent
kubectl ate get actors -a kagent          # the Actor session-<id> is ACTOR_STATE_SUSPENDED
```

A new Session creates its Actor suspended. Send one message, then look again:

```bash
$KAGENT agent invoke --session "$SESSION" --task "hi" -n kagent
sleep 8
$KAGENT agent session list -n kagent       # STATE is READY
kubectl ate get actors -a kagent           # session-<id> is ACTOR_STATE_SUSPENDED again
```

Expected: the Session `STATE` is `READY`. Its Actor `session-<id>` is `ACTOR_STATE_SUSPENDED` before the first message and again 8 s after the reply: it resumes for the turn and suspends when the turn settles.

## Expected (summary)

- Agent `Ready=True`, `latestSuccessfulRevision` set, `workloadImage` is a `@sha256:` reference.
- Harness `kagent-default` points at WorkerPool `kagent-default`, class `gvisor`, config `gvisor-default`.
- `ate-system` pods Running; `ate-controller` logs show `Handle RPC` lines.
- The Session's Actor is `ACTOR_STATE_SUSPENDED` before and after the turn.

## Checkpoint

Write down, from your own cluster, one line each:

1. `latestSuccessfulRevision` of your Agent: `________`
2. The `workloadImage` digest: `________`
3. The WorkerPool name and sandbox class: `________`
4. The name of your Session's Actor and its state after the reply: `________`
5. Which object shows the error if the model config were missing? (Answer: the Agent `status.conditions`, reason on `ResolvedRefs`/`Compatible`.)
6. Why does `kubectl get actor` return nothing? (Answer: Actors are not CRDs; only the control plane knows them.)
7. kagent Sessions use VOLUMES fidelity. What does not survive a suspend? (Answer: process memory.)

## Troubleshooting

| Symptom | Likely cause | Check |
|---|---|---|
| `error: the server doesn't have a resource type "workerpools"` | CRD group is `ate.dev`, version `v1` | use `workerpools.ate.dev` |
| Agent never Ready, `desiredRevision` empty | compile failed (missing ModelConfig or Harness) | `kubectl get agent assistant -n kagent -o yaml`: conditions and `warnings` |
| `desiredRevision` set, `latestSuccessfulRevision` empty | golden snapshot not ready yet | `./ate-logs.sh`, `kubectl get pods -n ate-system` |
| `Compatible=False` | selected image missing or not digest-pinned | `workloadImage`, Harness `workload` |
| WorkerPool condition `Resolved=False` | SandboxConfig missing or class mismatch | `kubectl get sandboxconfigs.ate.dev` |
| `kubectl ate version` fails | the subcommand does not exist at `v1.0.1` | `kubectl ate --help` |
| `kubectl ate` prints a warning about `ate-client` | expected: you act as the shared identity | none needed |

## What was run

From the [run record], 2026-12-11, one run on one machine (`kind platform-e2e`):

| Step | Result |
|---|---|
| B0 apply `assistant-agent.yaml` | Agent Ready 20 s after the apply |
| B1 `trace-agent.sh` | all five conditions True; `desiredRevision` equals `latestSuccessfulRevision` |
| B2 Harness, pool, class | `kagent-default`, `gvisor`, `gvisor-default` |
| B3 `explain.sh` | seven sections, no error |
| B4 `ate-logs.sh` | `Handle RPC` JSON records in `ate-controller` |
| B5 `kubectl ate` | works with no token; Atespace, template, Worker as above |
| B6 Session and one turn | `READY`; Actor `ACTOR_STATE_SUSPENDED` before the message and 8 s after the reply |

## Background

The objects this lab reads (WorkerPool, ActorTemplate, Golden Tag, Actor) are explained in the [lecture](../../Lecture.md), sections 2 and 3.

## Not run

- A Codespace, Linux, `amd64`: the run was one Local deploy on macOS arm64.
