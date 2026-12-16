# Day 2 — Substrate internals, your own harness on ADK Go, workflows

**Course:** Enterprise Agent Platform on Kubernetes and Agent Substrate (FWDays Academy). **Mentor:** Дмитро Рашко, Platform Architect.
**Ukrainian:** [Lecture.uk.md](Lecture.uk.md). **Deck:** [slides.html](slides.html). **Labs:** [labs/README.md](labs/README.md).

> Not run: a full Worker (`ResourceExhausted`, request parking, 503), a Substrate-level Tag fork, a Codespace, Linux. Times are Europe/Prague.
> Evidence labels: `documented`, `observed` (read in source, or seen in a run), `inferred`.

## What the runs showed

- **An Agent has five conditions:** `Accepted`, `EgressPoliciesApplied`, `ResolvedRefs`, `Compatible`, `Ready`. `kubectl ate` works with no token (it warns that you act as the shared identity `ate-client`). A Session's Actor is `session-<id>`, and it is created suspended: `ACTOR_STATE_SUSPENDED` before the first message and again 8 s after the reply.
- **The Platform has no image registry.** The `byo` labs use images published to `ghcr.io`, by digest.
- **The gateway needs a virtual key.** Since 2026-12-11 it refuses a call without one (HTTP 401). An Agent gets the key by naming a ModelConfig: kagent's egress adds it outside the sandbox. Langfuse and the OTel Collector are installed; after a chat the model calls show there as the gateway's spans.

ADR-0020 (accepted 2026-12-07) put ADK in every Day: Day 2 has a new block 5, ADK agent internals (25 min), and block 8, ADK Workflows (25 min: an LLM node, a tool node, four patterns); the session is 150 minutes (see Timing). Nothing was deleted: what no longer fits live sits under a **Reading, not shown live** heading in its section. Versions, once: kagent v1.0.1's managed harness links ADK Go `v2.6.0`; the course's own ADK code (L2.3, L2.4) uses `v2.9.1`. Every ADK Go name in sections 5 and 8 was read in the `v2.9.0` source.

## Stack

ADR-0008 (accepted 2026-11-27) fixes the GA stack. It was amended on 2026-12-07 (fork `v1.0.1`, agentgateway `v1.8.1`); `AGENTS.md` and the lock file carry the same pins. Sources: `docs/adr/0008-ga-stack-pin.md`, `research/notes/GA-STACK-FACTS-2026-11-15.md`.

| Component | Version | Note |
|---|---|---|
| kagent | `v1.0.1` | CRDs `api.kagent.dev/v1alpha3` (GA release, alpha API version) |
| Substrate fork `kagent-dev/substrate` | `v1.0.1` | the pin; kagent v1.0.1's Go module still requires `substrate v1.0.0` in its `go.mod`; 7 Actor states |
| agentgateway | `v1.8.1` | Day 1 and Day 3; here only as the model hop |
| kind | `v0.33.0`, node `kindest/node:v1.37.0` | ADR-0008 amendment. Node 1.37 ran from scratch with no feature gates; the fallback pair is kind `v0.31.0` + node `v1.35.0` |
| S3 store | bucket `ate-snapshots`, RustFS | ADR-0010. One store for Substrate snapshots and Langfuse (its event and media files). |
| ADK Go | the course's own ADK code (L2.3, L2.4, Day 1 L1.6) uses `v2.9.1`; kagent v1.0.1's managed harness links `v2.6.0` | the lock-file pin is `v2.6.0`. A `byo` image built with `v2.9.x` lifts `a2a-go` to `v2.8.0` and talked to the v1.0.1 controller (L2.3 on 2026-12-11). Go `>= 1.26.10` |
| Go toolchain | `1.27.5` | declared by the course `go.mod` files (Go security release of 2026-12-08); kagent v1.0.1 `go/go.mod` declares `1.27.3` |
| pi-go | `v0.4.8` | the lock-file pin (`harnesses.piGo`); an optional Harness of the Platform and the subject of L2.5. L2.5 ran on 2026-12-11 on `v0.4.6`: it answered chat turns; its MCP tools were not tested |
| Workflows module (M-W) | **preview** | accepted inside the fixed Day 2; PROPOSAL-2026-11-04 is the background; ADK workflow API and `adk.declarative/v0.2` may still change |

## Outcomes

After Day 2 a learner can:

1. Trace a kagent `Agent` down to its **Actor** on your Platform, and say what Substrate does for an Actor: WorkerPool, ActorTemplate, Golden Tag, capacity, 503 and request parking, MEMORY fidelity vs VOLUMES fidelity, Tag forks.
2. Show how the Substrate objects appear under a kagent `Agent`: Agent → template + `harnessRef` → revision → ActorTemplate → golden snapshot; a kagent Session runs as one Actor.
3. Describe Substrate's model: WorkerPools, Actor states, Suspend vs Pause, snapshot fidelity, `DurableDir`, density through oversubscription, snapshots in the shared S3 store.
4. Choose between gVisor and microVM sandbox classes and say what each means for snapshots (theory).
5. Explain checkpoints, forks and why Sessions stay pinned to a revision.
6. **Say what happens inside one turn of an ADK Go agent (v2.9.0):** the Runner loop and Events, Session and State scopes, the model call through the gateway, tools, callbacks as the place for guards, where telemetry spans come from, and what the Platform gives a `byo` agent versus what you own.
7. Name the four harness types and state the `byo` contract; build and deploy a custom ADK Go agent as `byo` (digest-pinned).
8. Build an ADK Go workflow graph with routing, parallel fan-out, a join, an LLM node, a tool node and a HITL step; name four patterns by who decides the next step; name the validator rules (preview).
9. Say why the managed kagent harness does not run a graph yet, and how Shared subagents differ from the deferred Dedicated ones.

## Timing (2.5 h live, Saturday 11:00 to 13:30; labs are homework)

Every session is 2.5 hours (the owner's decision of 2026-12-07; the published programme is `marketing/04_program_for_platform.md`). Its blocks map onto the rows below: recap 5; theory and demo 45 (rows 2, 3, 4); break 10 at 11:50; ADK agent internals 25; harness and `byo` 25 (rows 6, 7); workflows 25; subagents 5; wrap-up 10.

| # | Block | Min | Content |
|---|---|---|---|
| 1 | Recap, Q&A on the install, and where Day 2 starts | 5 | who had trouble installing the Platform after Day 1; the Platform that is already running, stack table, what was run and what was not |
| 2 | Compilation pipeline | 13 | Agent → revision → golden snapshot; Demo 1 |
| 3 | Substrate objects: Actors on your Platform, then raw Substrate vs a kagent Agent | 24 | WorkerPool, ActorTemplate, golden Tag; capacity, router, 503; Actor states, Suspend, MEMORY vs VOLUMES fidelity |
| 4 | Isolation classes; sessions, checkpoints, forks | 8 | gVisor vs microVM (theory); pinned revisions, VOLUMES fidelity forks |
| — | Break | 10 |  |
| 5 | **NEW: ADK agent internals** | 25 | Runner loop and Events; Session, State, session service; the model call; tools; callbacks; telemetry; Platform vs you own |
| 6 | Harness types and the `byo` contract | 12 | contract table, version match |
| 7 | Custom ADK Go agent as `byo` | 13 | code walk of L2.3 |
| 8 | ADK Workflows in Go (preview); Demo 2 | 25 | nodes, routes, HITL, validator; LLM node and tool node; four patterns; where this goes next |
| 9 | Shared vs Dedicated subagents; why no graph on the managed harness | 5 |  |
| 10 | Wrap-up, checkpoint, homework, Q&A | 10 |  |
|  | **Total** | **150** |  |

Live ADK time: blocks 5, 7 and 8 are 63 of the 150 minutes, 75 with block 6 on harness types. The Substrate blocks (2, 3, 4) are 45.

## 1. Recap and starting state

Everything is already running. Day 1 installed the whole Platform through ArgoCD from the learner's Platform repo: kind, cert-manager, kagent, Agent Substrate with gVisor, agentgateway, Keycloak, PostgreSQL (CNPG), the shared S3 store, the OTel Collector and Langfuse (agentevals and the CI runner are not in the Platform yet). **Day 2 installs nothing new.** It goes deeper into the Substrate and harness Layer that is already there. There is no skip-ahead path: a Day 1 failure is fixed on Day 1's checkpoints, not by a second install on Day 2 (the old `kagent install` skip-ahead is gone).

**Pull the latest and apply (first thing in the session).** Day 2 adds no component, but the Platform had minor updates and fixes since Day 1. In the clone of the course repository: `git pull`, then `task up` (the bootstrap runs again, pushes the tree to Gitea, and ArgoCD applies the changes). What the update brings (`course/platform/README.md`):

- agentgateway stands before every model and every MCP server, and admits a caller only with a virtual key; the provider keys stay in the gateway.
- MCP servers behind the gateway: `langfuse`, `gitea`, `argocd`; `github` when `GITHUB_TOKEN` is set.
- Agents: `agent-builder` (creates agents from a description), the demo workflows `llm-router` and `writer-critics`, and your own agents as files in `components/agents/custom/`.
- Optional: the Claude Harness (`ANTHROPIC_API_KEY`), the pi-go Harness (`HARNESS_PI_GO=true`), more than one model provider (one key each).

Evidence: all of it ran on the mentor's cluster, from scratch on 2026-12-11 and then as changes to the same cluster. **The update of a Day 1 cluster with `task up` is not a recorded run**. Known for an updated cluster: the virtual keys appear after `sso-secrets` syncs, and the Langfuse sign-in through Keycloak does not appear, because the realm is imported once.

The model of the platform for today, in one line: **kagent decides what an agent is (compilation); Substrate decides where and how it runs (Actors on Workers)**; PostgreSQL holds Session and task history; the shared S3 store (bucket `ate-snapshots`) holds the snapshots.

Recorded on Kubernetes 1.37, no feature gates: kagent `v1.0.1` with fork `v1.0.0` from scratch (2026-12-04, 2026-12-06) and with fork `v1.0.1` on an upgraded cluster, not from scratch (2026-12-07). The 1.35.0 fallback was not needed. <!-- pin:evidence -->

## 2. The compilation pipeline: Agent to golden snapshot (13 min)

Three public resources, all `api.kagent.dev/v1alpha3`:

| Resource | Owner | Says |
|---|---|---|
| `Harness` | platform team | which runtime variant (`kagent`, `codex`, `claude`, `byo`), workload image/command, env literals, `substrate.workerPoolRef`, `substrate.snapshotPolicy.location` |
| `AgentTemplate` | agent author | model, prompt, tools, skills, plugins, Shared subagents; no runtime status |
| `Agent` | pairs both | `template` (`inline` or `ref`) + `harnessRef`; owns status |

A Harness is **never embedded** in an Agent, so platform owners control runtime policy separately from authors. The resource boundary is not authorization: use RBAC for who may create Harnesses and admission policy to allow-list `harnessRef` values.

```mermaid
flowchart TD
    A[Agent] --> T[template: inline or ref]
    A --> H[harnessRef]
    T --> RESOLVE[resolve template tree and references]
    H --> RESOLVE
    RESOLVE --> INPUTS[build explicit inputs]
    INPUTS --> REGISTRY{runtime type}
    REGISTRY --> K[kagent compiler]
    REGISTRY --> X[Codex compiler]
    REGISTRY --> C[Claude compiler]
    REGISTRY --> B[BYO compiler]
    K --> POOL[resolve WorkerPool sandbox class]
    X --> POOL
    C --> POOL
    B --> POOL
    POOL --> REV[immutable revision and digest]
    REV --> ATE[ate-api ActorTemplate]
    ATE --> BUNDLE[bootstrap bundle in PostgreSQL]
    BUNDLE --> GOLDEN[golden Actor boots, snapshot]
    GOLDEN -->|ready| LATEST[latestSuccessfulRevision]
    RESOLVE -->|error| STATUS[Agent status]
    ATE -->|error| STATUS
```

*Diagram: the prepared revision pipeline, `observed` in kagent v1.0.1 `docs/architecture/configuration-and-compilation.md`.*

Points to teach:

- **Revision** is immutable and hashed: workload, config, Agent Card, capacity, snapshot, provenance, inferred egress. Command and args are part of identity. The sandbox class is part of the digest, so a MicroVM revision cannot be confused with a gVisor one.
- **ActorTemplate** lives in Substrate (ate-api, gRPC, PostgreSQL), **not** a CRD. `kubectl get actortemplate` returns nothing; `kubectl ate get actor-templates` does.
- **Golden snapshot**: the golden Actor boots, loads config, becomes ready, and is snapshotted. New Actors start from that snapshot (fast resume, no cold boot per Session).

#### Reading, not shown live

- **Bootstrap bundle** (compiled config + Agent Card, 256 KiB max) is stored per revision. The runtime fetches it during golden initialization with a separate `kagent-bootstrap` JWT audience and saves it at `/data/kagent/bootstrap/bundle.pb` before reporting ready. New Sessions inherit it through the snapshot.
- **Failure keeps the last good revision:** a failed compile leaves `latestSuccessfulRevision` untouched; fresh Sessions use it; existing Sessions keep theirs. `desiredRevision` is empty when compilation failed.
- Where to look when an Agent is stuck: `Agent.status.conditions` (`Accepted`, `ResolvedRefs`, `Compatible`, `Ready`), `warnings`, `workloadImage`; then ate-system pods.

### Demo 1 — read the chain (cluster, 5 min)

| | |
|---|---|
| Command | `cd labs/L2.1-trace-revision && AGENT=assistant NS=kagent ./trace-agent.sh` |
| Expected (observed 2026-12-11) | `Accepted=True (Accepted)`, `EgressPoliciesApplied=True (Applied)`, `ResolvedRefs=True (Resolved)`, `Compatible=True (Compatible)`, `Ready=True (Ready)`; `desiredRevision` equal to `latestSuccessfulRevision` (64 hex); `workloadImage=ghcr.io/kagent-dev/kagent/golang-adk@sha256:...`; Harness `kagent-default` (`kagent: {}`, no `workload`) → WorkerPool `kagent-default` → class `gvisor`, config `gvisor-default`; the Agent was Ready 20 s after the apply |
| Timebox | 5 min including questions |
| Fallback | no cluster: show the Mermaid above and `kubectl explain agent.status` output from a screenshot; or run L2.4 (Demo 2) first |

## 3. Substrate runtime model (24 min)

**Live:** 3.1, 3.2, then the Actor states, Suspend at a task boundary and snapshot fidelity from 3.3. **Reading, not shown live:** the S3 listing in 3.1, and the moving parts, WorkerPools and density in 3.3.

### 3.1 Actors on your Platform

Start with what you can see on your own Platform:

- A kagent Session runs as **one Actor**, named `session-<id>`.
- It is created `SUSPENDED`, with no Worker. The first message resumes it onto a Worker; after the turn it is suspended again (`ACTOR_STATE_SUSPENDED` before the first message and 8 s after the reply).
- Its ActorTemplate is `<agent>-<revision prefix>` and it has a Golden Tag.
- Neither is a CRD: `kubectl get actor` fails with "the server doesn't have a resource type". `kubectl ate get actors -a kagent` works with no token and warns that you act as the shared identity `ate-client`. The Worker shows `WORKER_STATE_ACTIVE`.

**Substrate does three jobs for an Actor.**

| Job | Objects | What happens | Evidence |
|---|---|---|---|
| Start | WorkerPool, ActorTemplate, Golden Tag | a new Actor starts `SUSPENDED` and resumes from the golden snapshot, not from a cold boot | `observed` on the Platform |
| Capacity | Worker limits, the router | a Worker is full: a resume fails `ResourceExhausted`; the router parks the request, then answers 503; suspending another Actor frees capacity | `documented` upstream, **not run in this course**. Numbers such as 960 Mi, 512 MiB and a 5 s budget are example values |
| Fidelity | MEMORY or VOLUMES fidelity, `suspend --mode async\ | sync`, a Tag, a fork | what a snapshot keeps; a Tag names one snapshot; a fork starts a new Actor from it | `documented` upstream; the Substrate-level Tag fork was not run |

#### Reading, not shown live (3.1)

**Snapshots on our Platform.** Snapshots go to the shared S3 store, bucket `ate-snapshots`. No command to list the snapshot objects is written here.

### 3.2 The same objects under a kagent Agent

Compare raw Substrate with a kagent `Agent` (L2.1, scripts in `labs/L2.1-trace-revision/`). A kagent `Agent` compiles to a revision, an ActorTemplate (in ate-api, not a CRD) and a golden snapshot; a **kagent Session runs as one Actor**. Three differences to say out loud:

- Same objects, other owner: on raw Substrate you write the ActorTemplate; kagent compiles it from `Agent` + `Harness`.
- Fidelity: raw Substrate defaults to MEMORY fidelity; kagent templates and Sessions use VOLUMES fidelity. Running processes do not survive Suspend; `/data` does.
- Fork: on raw Substrate you fork an Actor from a Substrate Tag; kagent's Session fork works only from VOLUMES fidelity checkpoints (section 4.2).

### 3.3 Actor states, Suspend and fidelity

**Actor lifecycle (fork v1.0.0, seven states):** the proto lists `RESUMING`, `RUNNING`, `SUSPENDING`, `SUSPENDED`, `CRASHED`, `DELETING`, `REVERTING`. **Suspend vs Pause** (course glossary terms): **Suspend** saves an Actor to a snapshot and frees its Worker; **Pause** is an operation that takes a local snapshot on the same Worker and is **not an Actor state**. The behaviour that matches "local snapshot" is `suspend --mode async` (local checkpoint now, durable copy pending). **Conflict, unresolved:** my earlier reading of fork v1.0.0 found no Pause state or RPC (the states above are the whole enum; the RPC list was not rechecked), and Pause appears only in alpha-era upstream records (local Pause snapshots recorded through `locality`), not in the v1.0.0 validation record.

```mermaid
stateDiagram-v2
    [*] --> SUSPENDED : CreateActor
    SUSPENDED --> RESUMING : ResumeActor (assign a worker)
    RESUMING --> RUNNING : restored
    RUNNING --> SUSPENDING : SuspendActor
    SUSPENDING --> SUSPENDED : snapshot taken
    RUNNING --> CRASHED : worker lost or runtime error
    RESUMING --> CRASHED
    SUSPENDING --> CRASHED
    CRASHED --> REVERTING : RevertActor
    RUNNING --> REVERTING : RevertActor
    REVERTING --> SUSPENDED : back to last durable snapshot
    SUSPENDED --> DELETING : DeleteActor
    CRASHED --> DELETING : DeleteActor
    DELETING --> [*]
```

*Diagram: Actor states and operations at fork v1.0.0. States `observed`; the edges for `CRASHED` and `REVERTING` are `documented` in `docs/concepts/architecture.md` (revert from RUNNING, CRASHED, or SUSPENDED with a node-local snapshot) and in the alpha-era lifecycle note (`FLOW-ACTOR-LIFECYCLE`), so edge details at v1.0.0 are `inferred`.* <!-- pin:evidence -->

Facts about the operations:

- A new Session creates its Actor **suspended**; the first message resumes it.
- `SuspendActor` by default keeps the snapshot on the worker's node and uploads it in the background; `--mode=sync` waits for storage. `RevertActor` discards live or crashed state and returns to the last durable snapshot.
- **Suspend in kagent happens at a task boundary.** The runtime acknowledges the final task update, then the Session lifecycle worker suspends the Actor and records the snapshot. This is not an idle timer. The Session stays logically `READY` while the Actor is suspended, and Substrate ingress resumes it for the next authorized message. There are no public Session suspend/resume controls (standalone Sandboxes keep explicit ones). `INPUT_REQUIRED` and `AUTH_REQUIRED` turns suspend too.
- `config.sessions.idleTtl` (default `604800s`, seven days) is a different thing: it **deletes** Sessions with no task activity. `0s` disables it.

**Snapshot fidelity**:

| Fidelity | Holds | Notes |
|---|---|---|
| VOLUMES fidelity (`VOLUMES`) | contents of `DurableDir` volumes | cheapest; resume cold-boots containers; process memory is lost |
| ROOTFS fidelity (`ROOTFS`) | VOLUMES + container rootfs writes since boot |  |
| MEMORY fidelity (`MEMORY`) | ROOTFS + process tree and RAM | Substrate default; tied to the template and sandbox runtime version |

Write "MEMORY fidelity" and "VOLUMES fidelity" on slides and in speech. Plain "memory" is reserved for the three kinds of agent memory (Session history, Agent memory, Knowledge store, see `GLOSSARY.md`). The examples use two fidelities (MEMORY and VOLUMES); `ROOTFS` is from the fork docs only.

**What kagent uses:** kagent templates and Sessions use VOLUMES fidelity snapshots for suspension. Consequence: **running processes do not survive suspend; the durable directory does.** `/data` is the `DurableDir` (session sqlite at `/data/sessions.db`, the bootstrap bundle). Design agents so that state lives on `/data` or in PostgreSQL, not in process memory. (Alpha14-era notes said "DATA snapshots"; v1.0.1 docs say VOLUMES fidelity.) Snapshot objects land in the shared S3 store, bucket `ate-snapshots`.

#### Reading, not shown live (3.3)

**Idea:** agents idle most of the time. Substrate maps many Actors onto fewer pre-started workers by suspending idle Actors and resuming them on events. Claimed numbers are the project's: "10x+ higher density than standard containers", resume under 500 ms, over 500 activations per second. Treat them as vendor claims; we did not measure them.

**Moving parts** (names from the fork docs; detail in `research/internals-daily/00-COMPONENT-MAP.md`):

| Part | Role |
|---|---|
| `ate-api-server` | gRPC control plane, state in PostgreSQL (Actors, ActorTemplates, Tags, Workers) |
| `ate-controller` | reconciles Worker records with pods |
| `atelet` | node agent; drives the sandbox runtime (checkpoint/restore) |
| `WorkerPool` (`ate.dev/v1`, CRD) | N pre-started worker pods of one sandbox class |
| `SandboxConfig` (CRD, cluster) | versioned sandbox binaries/assets (`gvisor-default`, `microvm`) |
| `atenet` router and egress | ingress to Actors; egress policy and credential injection |

**WorkerPools.** A pool selects a sandbox class (`gvisor` or `microvm`) and resolves a `SandboxConfig`. Kagent's Harness points at a pool by name (`substrate.workerPoolRef`). A pool is platform capacity, not an Agent property; use a separate pool when existing revisions must keep a previous runtime.

**Density and oversubscription.** Capacity is workers × per-worker limits, not Actors. `kubectl ate get workers` shows `ACTORS allocated/capacity`, CPU millicores and memory per worker. The compiler resolves `runtimeDefaults.cpu` and `.memory` (default 1 CPU, 1 GiB, both required by Substrate) into each revision. Oversubscription works because most Actors are suspended; a burst of simultaneously active Actors is where it breaks, and `request parking` holds requests while an Actor resumes.

## 4. Isolation classes, then sessions, checkpoints and forks (8 min)

### 4.1 Isolation classes: gVisor vs microVM (theory)

|  | gVisor (`ateworker-gvisor`) | microVM (`ateworker-microvm`) |
|---|---|---|
| Isolation | user-space kernel (`runsc`, Sentry) intercepts syscalls | Kata guest on Cloud Hypervisor: own guest kernel |
| Suspend/resume | native `runsc` checkpoint/restore | memory-only VM snapshot, restored with `userfaultfd` demand paging |
| `DurableDir` | inside the Sentry filesystem, saved as `fs/` and `rootfs/` bundles | host directory shared over virtio-fs, archived as tar |
| Min memory | none enforced by worker | 128 MiB, VMM and `virtiofsd` overhead extra |
| Host needs | gVisor assets via `SandboxConfig` | KVM (nested on VM hosts), runtime assets, device plugin |
| kind default | yes (`KIND_SANDBOX_CLASS=gvisor`) | `setup-microvm.sh`, KVM required |

Source: fork `docs/reference/sandbox-classes.md`, `docs/concepts/architecture.md`; kagent `configuration-and-compilation.md`. Selecting `microvm` in a pool does not install its prerequisites. Choice is a trade of syscall-compat and startup cost against isolation strength; we do not benchmark it in this course. Kind on a laptop or in a Codespace has no KVM, so microVM stays theory today.

### 4.2 Sessions, checkpoints and forks

The Substrate Tag fork (3.1) is the layer underneath; a checkpoint is kagent's name for a Tag plus Session metadata.

- A **Session** is PostgreSQL state: it pins **one prepared revision** and names one Actor. It is not a Kubernetes resource. `Session.id` equals the public A2A context ID.
- Edit an Agent or AgentTemplate and a **new** revision is prepared; existing Sessions keep their pinned revision; new Sessions use the latest successful one. This is what L2.2 shows.
- **Checkpoint:** a named immutable boundary after a task reaches a terminal state, backed by a Substrate `Tag` (a copied snapshot in independent storage, the shared S3 store). Creation returns `FailedPrecondition` until the snapshot is durable. `INPUT_REQUIRED`/`AUTH_REQUIRED` tasks are not checkpointable.
- **Fork:** a new Session from a checkpoint with new session, context and task IDs; history is copied up to the cutoff. Only VOLUMES fidelity checkpoints can be forked; MEMORY fidelity and ROOTFS fidelity return `FAILED_PRECONDITION`. Forks cold-boot.
- Source Sessions may be deleted while their checkpoints remain; a checkpoint referenced by a fork cannot be deleted.
- CLI: `kagent agent session create|get|list|delete`, `kagent agent invoke --session ID --task ...`. Checkpoint tools are exposed through the `kagent-api` RemoteMCPServer.

```mermaid
flowchart TD
    AGENT[Agent definition] --> REV[runtime revision]
    REV --> SESSION[Session pins revision]
    SESSION --> CONTEXT[A2A context + history]
    CONTEXT --> EVENT[append-only task events]
    CONTEXT --> CHECKPOINT[checkpoint boundary]
    CHECKPOINT --> TAG[Substrate Tag: copied snapshot]
    CHECKPOINT --> FORK[forked Session: new IDs, history copied to cutoff]
```

*Diagram: from Agent to fork, `observed` in `persistence-checkpoints-and-forks.md`.*

#### Reading, not shown live (4)

**Further reading, cite only.** Michael Levan's `Agentic-AI-The-Hard-Way` (https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way, folder `isolated-agent-substrate/`) has labs on topics the Substrate examples lack: `microvm.md` (gVisor vs micro-VM), `multiplexing.md` and `worker-packing.md` (more Actors than Pods), `cost-comparison.md` (Deployment per agent vs Actor per agent). The repo has **no licence**, so the course links to it and copies nothing. The author says the labs were checked against source and **not run end to end**; we have not run them either. `multiplexing.md` puts an API key as a literal env value in templates: do not copy that pattern. Notes: `research/notes/LEVAN-HARD-WAY-DEEP-DIVE-2026-11-27.md`.

**Credit.** The Actor lifecycle example (create, resume, suspend, fork) and the example capacity numbers follow the examples of Christian Posta's *Agent Substrate* book, https://github.com/solo-io/substrate-book-src (Apache-2.0, commit `e655c83`). The course links to it and copies nothing.

Note: the alpha14 demo README said upstream docs contradicted each other about forks.

## 5. ADK agent internals: one turn of an ADK Go agent (25 min)

**Version and evidence.** The course's own ADK Go code (the L2.3 and L2.4 labs) uses ADK Go `v2.9.1`; the managed `kagent` harness of kagent v1.0.1 links `v2.6.0`. Every package, type and field named below was read in the `v2.9.0` tag of `google/adk-go` on 2026-12-07; paths are relative to that tree, and line numbers are left out because they moved between `v2.6.0` and `v2.9.0`. What `v2.7+` changed that touches this section: Go `>= 1.26.10`; spans follow the OpenTelemetry GenAI semantic conventions v2 by default (`ADK_TELEMETRY_SCHEMA_VERSION_OPT_IN=otel_semconv_1_36` restores the old schema); one run is capped at 500 model calls (`RunConfig.MaxLLMCalls`, env `ADK_MAX_LLM_CALLS`). The API names here were read in source. The L2.3 and L2.4 labs, which use the same calls (runner, function tool, before-tool guard, session service, LLM node), ran on the Platform on 2026-12-11; the code blocks in this section are separate sketches. Code blocks are sketches and were not compiled. The explanations are adapted from the mentor's own course (Sources) and rewritten in English; each name was re-checked against `v2.9.0`.

**Why here.** Block 7 calls the loop "yours" in the `byo` contract. This block says what that loop does in one turn, so the L2.3 code, the L2.4 graph and Day 3's guards all read against one picture.

### 5.1 The Runner loop and Events (5 min)

```mermaid
sequenceDiagram
    participant C as caller (A2A executor)
    participant R as runner.Runner
    participant S as session.Service
    participant F as LLM flow (llmagent)
    participant M as model.LLM
    participant T as tool.Tool
    C->>R: Run(ctx, userID, sessionID, msg, cfg)
    R->>S: Get (or Create), append the user event
    loop until a final response
        F->>M: GenerateContent(LLMRequest)
        M-->>F: LLMResponse
        F-->>R: model event (text or function calls)
        F->>T: Run(ctx, args), once per function call
        T-->>F: result map
        F-->>R: function-response event
        R->>S: AppendEvent for each event
    end
    R-->>C: iter.Seq2 of events, then the final one
```

*Diagram: one turn, `observed` in `runner/runner.go`, `runner/run_node.go` and `internal/llminternal/base_flow.go` (v2.9.0).*

| Name | Where (v2.9.0) | What it does |
|---|---|---|
| `runner.New(runner.Config{...})` | `runner/runner.go` | `Config` has `AppName`, `Agent`, `SessionService`; optional `ArtifactService`, `MemoryService`, `PluginConfig`, `AutoCreateSession`, `Compaction` |
| `(*Runner).Run(ctx, userID, sessionID, msg, cfg, opts...)` | `runner/runner.go` | returns `iter.Seq2[*session.Event, error]`. A missing Session is an error unless `AutoCreateSession` is set (`getOrCreateSession`) |
| the LLM flow: `Flow.Run`, `runOneStep` | `internal/llminternal/base_flow.go` | one step = build the request, call the model, yield the model event, run the function calls, yield the function-response event. `Run` repeats steps until the last event is a final response |
| `Event.IsFinalResponse()` | `session/session.go` | true when the event has no function calls, no function responses and is not partial (or when `SkipSummarization` or a long-running tool ID is set) |
| `session.Event` | `session/session.go` | embeds `model.LLMResponse`; adds `ID`, `Timestamp`, `InvocationID`, `Author`, `Branch`, `Actions` (`StateDelta`, `ArtifactDelta`, `TransferToAgent`, `SkipSummarization`, ...), `Routes`, `Output`, `RequestedInput`, `NodeInfo` |

```go
r, _ := runner.New(runner.Config{AppName: "app", Agent: root, SessionService: svc})
for ev, err := range r.Run(ctx, userID, sessionID, msg, agent.RunConfig{}) { // msg is a *genai.Content
    if err != nil { break }
    fmt.Println(ev.Author, ev.IsFinalResponse())
}
```

Points to teach:

- **An Event is the unit of everything:** the user message, a model reply (text or function calls), a tool result, a state change, a graph route, a request for human input. If it happened in the turn, it is an event in the Session.
- **A turn ends at the first final response.** A model reply with function calls is not final: the flow runs the tools and asks the model again.
- **Partial events are for the screen.** With streaming on, partial events are forwarded to the caller but the in-memory service's `AppendEvent` returns without storing them (`session/inmemory.go`). The database service was not checked.
- **The A2A executor is a caller of `Run`.** `adka2a` maps the A2A context ID to the ADK session ID and uses `A2A_USER_<contextID>` as the user ID unless the call carries an authenticated user name.
- In v2.9.0 an `llmagent` root runs through the node runtime (`runner/run_node.go`), and a root `llmagent` must be in chat mode.

### 5.2 Session, State and the session service (5 min)

`session.Session` has `ID()`, `AppName()`, `UserID()`, `State()`, `Events()` and `LastUpdateTime()`: an event log plus a State for one conversation (`session/session.go`). State keys have a **scope by prefix**:

| Key | Scope | Stored? |
|---|---|---|
| `name` (no prefix) | this Session | yes |
| `user:name` (`KeyPrefixUser`) | all Sessions of one user in one app | yes |
| `app:name` (`KeyPrefixApp`) | all users of the app | yes |
| `temp:name` (`KeyPrefixTemp`) | this invocation only | no: stripped before the event is stored (`trimTempDeltaState`, `session/inmemory.go`) |

Prefixes are single-level and do not compose (`session/session.go`).

**A state change is a `state_delta` on an event.** `Event.Actions.StateDelta` carries the change. In a tool or a callback, `ctx.State().Set(k, v)` writes into the current event's `StateDelta` and into the live session state (`agent/common_context.go`); `llmagent.Config.OutputKey` stores the agent's reply under a key. The session service applies the delta when it appends the event (`AppendEvent`). So state is event-sourced: replay the events and you get the state back.

```go
_ = ctx.State().Set("user:preferred_lang", "uk") // user scope: kept
_ = ctx.State().Set("temp:draft", "...")         // this invocation only
v, err := ctx.State().Get("user:preferred_lang") // session.ErrStateKeyNotExist if absent
```

**The session service decides what survives.** The interface (`session/service.go`) is `Create`, `Get`, `List`, `Delete`, `AppendEvent`:

| Service | Storage | What survives |
|---|---|---|
| `session.InMemoryService()` | process memory | nothing across a restart; and kagent suspends at VOLUMES fidelity, which drops process memory (section 3.3) |
| `database.NewSessionService(dialector)` (`session/database/service.go`) | SQL through GORM: sessions, events, app state, user state tables | as much as its database |
| kagent `session.NewService(url)` (`go/adk/pkg/session/local.go:71`) | the same GORM service on a sqlite file; the Go runtime strips the driver part of `sqlite+aiosqlite:////data/sessions.db` | `/data` is a `DurableDir`, so it survives Suspend; the compiler sets this URL for `byo` too (section 7) |

Two different "sessions". The **ADK Session** is events plus State in the Actor's sqlite file. The **kagent Session** is PostgreSQL state: it pins one prepared revision, names one Actor and equals the A2A context ID (section 4.2). Session history is one of the three kinds of agent memory in `GLOSSARY.md`.

### 5.3 The model call (3 min)

- `model.LLM` is two methods: `Name()` and `GenerateContent(ctx, *LLMRequest, stream bool) iter.Seq2[*LLMResponse, error]` (`model/llm.go`). `LLMRequest` has `Model`, `Contents`, `Config`, `Tools`. The provider is behind that interface, so swapping it changes nothing above it.
- `openaimodel.NewModel(ctx, modelName, &openaimodel.ClientConfig{BaseURL: ..., API: openaimodel.APIChatCompletions})` (`model/openaimodel/openaimodel.go`). Empty `APIKey` and `BaseURL` fall back to `OPENAI_API_KEY` and `OPENAI_BASE_URL`. The zero value of `API` is the Responses API; `APIChatCompletions` is for compatible endpoints.
- **In the course:** `BaseURL` is agentgateway (a literal in `Harness.spec.env`), and the process holds no `APIKey`: the process holds no provider key. The gateway holds it, and the gateway's virtual key is added by kagent's egress for an Agent that names a ModelConfig (observed 2026-12-11: without it, HTTP 401). Neither key enters the Actor, a snapshot or the S3 store.
- The flow builds the `LLMRequest` from the instruction, the Session's events and the tool declarations. The before/after model callbacks (5.5) wrap exactly this call.

### 5.4 Tools, and how a tool call becomes events (5 min)

`tool.Tool` is `Name()`, `Description()`, `IsLongRunning()`; a `tool.Toolset` returns tools for a context (`tool/tool.go`). Three kinds you use today:

| Kind | Constructor (v2.9.0) | Notes |
|---|---|---|
| function tool | `functiontool.New[TArgs, TResults](functiontool.Config{Name, Description}, func(agent.Context, TArgs) (TResults, error))` (`tool/functiontool/function.go`) | the argument type must be a struct or a map; the JSON schema is inferred unless `InputSchema` is set |
| MCP toolset | `mcptoolset.New(mcptoolset.Config{Endpoint: url})` returns a `tool.Toolset` (`tool/mcptoolset/set.go`); pass it in `llmagent.Config.Toolsets` | Streamable HTTP when `Endpoint` is set; `Transport` for others; `RequireConfirmation`; allow-list with `tool.FilterToolset` (`Config.ToolFilter` is deprecated) |
| agent as tool | `agenttool.New(subAgent, &agenttool.Config{SkipSummarization: false})` (`tool/agenttool/agent_tool.go`) | the sub-agent runs in its **own runner and a fresh in-memory session** (section 9) |

**How one tool call becomes events** (`internal/llminternal/base_flow.go`):

1. The model event holds `FunctionCall` parts and is yielded and stored first.
2. `handleFunctionCalls` runs each call. Calls run concurrently by default; with more than one call in a step a merged `execute_tool (merged)` span wraps them.
3. For each call, `callTool` runs, in order: plugin before-tool callbacks, the agent's `BeforeToolCallbacks`, `tool.Run`, the on-tool-error callbacks if it failed, then the after-tool callbacks. An error that no callback handles becomes the result `{"error": "..."}`, so the model sees the failure as data. Since `v2.7` (seen in `v2.9.0`) a panic in a callback or tool is recovered the same way, and the callbacks get a copy of the arguments (`cloneArgs`), so editing `args` in place still changes the call and nothing else (the `v2.6.0` code differed in structure only).
4. The results are merged into **one function-response event**; state changes made through the tool's context ride in its `Actions.StateDelta`.
5. The flow calls the model again. It now sees the call and the response in the history.

### 5.5 Callbacks are where guards go (4 min)

All are fields of `llmagent.Config` (`agent/llmagent/llmagent.go`); every callback receives `agent.Context`:

| Callback | Signature (after `ctx`) | Return |
|---|---|---|
| `BeforeModelCallbacks` | `(*model.LLMRequest) (*model.LLMResponse, error)` | non-nil response or error: the model call is skipped and that is used (cache, block) |
| `AfterModelCallbacks` | `(*model.LLMResponse, error) (*model.LLMResponse, error)` | non-nil: replaces the response (redact, count tokens) |
| `BeforeToolCallbacks` | `(tool.Tool, args map[string]any) (map[string]any, error)` | non-nil result or error: the tool is skipped and the result is used. Change `args` in place and return `(nil, nil)` to alter the call |
| `AfterToolCallbacks` | `(tool.Tool, args, result map[string]any, error) (map[string]any, error)` | non-nil: replaces the result |

Also `OnModelErrorCallbacks`, `OnToolErrorCallbacks`, `BeforeAgentCallbacks`, `AfterAgentCallbacks`. Callbacks run in the order given until one returns non-nil. A **plugin** (`runner.Config.PluginConfig`) installs the same hooks for a whole runner and runs first (`base_flow.go`).

```go
BeforeToolCallbacks: []llmagent.BeforeToolCallback{
    func(ctx agent.Context, t tool.Tool, args map[string]any) (map[string]any, error) {
        if amt, ok := args["amount"].(float64); ok && t.Name() == "refund" && amt > 100 {
            return map[string]any{"error": "over limit: needs approval"}, nil // tool skipped
        }
        return nil, nil // run the tool
    },
},
```

**Limit of a callback guard**: it is code inside your image. It catches a model mistake, and it is one place to log and count. It is not authorization: the process still holds the tool's reach. The boundary that holds is identity and policy at the gateway, which is Day 3.

### 5.6 Where telemetry spans come from (2 min)

- ADK emits its own spans through the global OpenTelemetry tracer (`internal/telemetry/telemetry.go`, tracer name `gcp.vertex.agent`): `invoke_agent <agent>`, `generate_content <model>`, `execute_tool <tool>`, and for graphs `invoke_workflow <name>` and `invoke_node <node>` (`internal/telemetry/node_tracing.go`). An `AgentNode` skips the `invoke_node` wrapper because the agent already emits `invoke_agent` (`workflow/agent_node.go`).
- **Nothing leaves the process unless a tracer provider with an exporter is installed.** ADK ships a helper, `telemetry.New(ctx, opts...)` (`telemetry/telemetry.go`). kagent's own Go runtime calls its `go/adk/pkg/telemetry.Init` before the first invocation (`go/adk/cmd/main.go:111`) and passes `Telemetry` and `Flush` to `app.New`; that adds request attributes such as the conversation and task IDs to the spans.
- From `v2.7` the span schema follows the GenAI semantic conventions v2 by default; `ADK_TELEMETRY_SCHEMA_VERSION_OPT_IN=otel_semconv_1_36` restores the old one.
- Message content is off by default: kagent sets ADK's capture variable to `disabled` unless the runtime config asks for span capture (`go/adk/pkg/telemetry/tracing.go:20-25`).
- The L2.3 `main.go` as written calls neither: its spans are created and dropped.
- Where the spans land: the Platform's OTel Collector sends them to Langfuse (`http://langfuse.localhost:8080`), both installed on Day 1. In the L2.3 run of 2026-12-07 Langfuse showed the gateway's spans for each model call (`POST /v1/chat/completions`) and no `invoke_agent`, `generate_content` or `execute_tool` span from the `byo` image. Reading and scoring traces is Day 4.

### 5.7 What the Platform gives, and what you own (1 min)

For a `byo` ADK agent:

| The Platform gives | You own |
|---|---|
| a Worker, the gVisor sandbox, suspend and resume at a task boundary, snapshots (Substrate) | the loop: the agent, its instruction, tools and sub-agents |
| the private A2A front, `/readyz` and the TaskStore, from `app.New` | the model client and its `BaseURL` |
| the bootstrap bundle and `/config/config.json` | choosing and opening the session service (the URL is given) |
| `session_db_url`, pointing at sqlite on `/data` | what goes in State, and at which scope |
| egress policy and credential injection, so no key in the process | callbacks and guards |
| kagent Session, revision pinning, checkpoints | telemetry init and export |
| telemetry identity (`kagent.runtime=byo`) | the graph, if you run one; the image build and its digest; the version match with the controller |

The managed `kagent` harness does the same assembly for you from `ADKConfig` (`go/adk/cmd/main.go`, `go/adk/pkg/runner/adapter.go`: `CreateRunnerConfig`). `byo` is that assembly in your hands.

## 6. Harness types and the `byo` contract (12 min)

| Type | Runtime | Config the compiler emits | Notes |
|---|---|---|---|
| `kagent` | Go (or Python) ADK | `ADKConfig`, memory, compaction, Shared subagents, HITL extension | default; `kagent.memory` needs an embedding ModelConfig |
| `codex` | Codex App Server | native config, OpenAI/Bedrock model, MCP, skills | needs the Responses API; approvals disabled by policy |
| `claude` | Claude runtime | Anthropic/Bedrock/Vertex model, MCP, skills |  |
| `byo` | **your image** | optional `ADKConfig` | the contract below |

Defaults created by the kagent chart: Harnesses `kagent-default`, `codex-default`, `claude-default`, one WorkerPool, `default-model-config`.

**The `byo` contract**:

1. `workload.image` pinned by sha256 digest and a non-empty `workload.command`: CEL rules reject anything else. All images in the platform are digest-pinned.
2. Bootstrap: fetch the immutable bundle with `config.MaterializeFromBootstrap(ctx, "/config")`; read `/config/config.json` (ProtoJSON `ADKConfig`, `runtime` + `agent`). A BYO root may omit the model; the image must implement the fields it uses.
3. Serve private A2A (port from `runtime.port`, 80) and `/readyz` (8081) only after A2A is listening: Substrate may snapshot right after ready. A Go image gets all of it from `app.New(AppConfig, executor)`.
4. Persist tasks through the private TaskStore at `runtime.control_plane_url`. An upstream A2A server with an in-memory store is not enough.
5. Honour the egress trust bundle; do not override reserved runtime env vars. Endpoints must be full DNS names.
6. **Build against the same kagent as the controller.** "Bootstrap requires matching controller and runtime images."

What you own: the loop. What the platform gives: placement, sandboxing, snapshots, TaskStore, session routing, telemetry identity (`kagent.runtime=byo`), egress and credential injection. Section 5.7 lists both columns in full.

#### Reading, not shown live (6)

**How the `claude` and `codex` harnesses are built** (not run). Both keep the front every harness has: a private A2A server in the Actor on port `80` (readiness on `8081`), tasks through the private TaskStore, the bootstrap bundle and the skills on `/data`. Behind that front runs a native runtime that owns the loop and its tools: the Claude runtime (Anthropic, Bedrock or Vertex model; MCP servers over HTTP/SSE) or the Codex App Server (OpenAI or Bedrock model, Responses API required; MCP servers over Streamable HTTP; approvals disabled by policy). Tools are MCP servers the runtime calls itself; model and tool calls leave through the Substrate egress gateway and then agentgateway (Day 3). A Shared subagent runs in-process in the same runtime, not over A2A. This is the front you write yourself for `byo`.

## 7. A custom ADK Go agent as `byo`

Walk `labs/L2.3-byo-harness-adk-go/main.go`; four numbered jobs: (1) bootstrap; (2) your loop: `llmagent` + `openaimodel` pointed at the gateway; (3) sessions: sqlite on `/data` when `session_db_url` is set, otherwise in memory; (4) `app.New` with an `adka2a` executor.

Rules of the road: model calls go through agentgateway (the agent holds no key; env values are literals only), the image is digest-pinned, `docker buildx imagetools inspect` gives the digest, the lab uses the published image by digest (the Platform has no registry), the Agent names a ModelConfig so that the egress adds the gateway's virtual key, and the build compiles against a checkout of kagent `v1.0.1` through a `replace` directive (no Go module tag exists for `./go`). What the run of 2026-12-11 showed for L2.3: the ADK executor with kagent's TaskStore, suspend and resume, a durable session and gateway egress for a BYO image all worked. HITL continuations were not run.

**Session store, as read in source.** The compiler sets `session_db_url` to `sqlite+aiosqlite:////data/sessions.db` for `byo` Harnesses too (the `byo` compiler calls the same `Build`, `go/core/internal/translator/byo/compiler.go:36`). The lab's `main.go` opens it with `session.NewService` (`go/adk/pkg/session/local.go:71`). The store survived a suspend, and the ADK executor and kagent's TaskStore agreed (L2.3 on 2026-12-11). The lab's `main.go` also does not call kagent's `telemetry.Init` (section 5.6), so ADK spans are created and dropped.

pi-go (L2.5) is the same contract with a loop somebody else wrote. On v1.0.1 it reached Ready and answered once it was given the task store address, the model route (`PI_MODEL`, `PI_BASE_URL`) and an EgressPolicy for the gateway and the controller (the pin is `v0.4.8` since 2026-12-15, not run). Whether a `byo` runtime receives the MCP tools of its template was not tested.

## 8. ADK Go workflows (proposed module M-W) (25 min)

Timing inside the block: nodes, routes, HITL and validator 8 min; 8.1 LLM node and tool node 5; 8.2 four patterns 4; "not yet multi-agent" 2; Demo 2 5; 8.3 where this goes next 1.

The `google.golang.org/adk/v2/workflow` package runs a **graph** of nodes:

| Node | Constructor | Use |
|---|---|---|
| function | `NewFunctionNode`, `NewEmittingFunctionNode` | plain Go step; emitting variant sets routes or requests input |
| tool | `NewToolNode`, `NewNamedToolNode` | call an ADK tool as a step |
| agent | `NewAgentNode` | wrap an agent; `single_turn` mid-graph, `chat` only right after START, **`task` rejected** |
| join | `NewJoinNode` | barrier over all incoming edges; output `map[string]any` by predecessor name |
| parallel worker | `NewParallelWorker` | run a wrapped node over a slice with bounded concurrency |
| dynamic | `NewDynamicNode` | body decides at runtime and calls `workflow.RunNode`; loops with bounded iterations |
| sub-workflow | `NewWorkflowNode` | nested graph with its own START; forwards exactly one terminal output |

Routes: `StringRoute`, `IntRoute`, `BoolRoute`, `MultiRoute`, `Default`. **HITL:** a node emits `NewRequestInputEvent` and returns `ErrNodeInterrupted`; the run ends as `input-required`; the reply resumes the run and becomes the successor's input. Resume is rebuilt from persisted session events, so in-memory sessions lose a paused run on restart. There is no graph fingerprint on resume: do not roll an image with a different graph while tasks are paused.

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

*Diagram: the L2.4 graph. Routing, parallel fan-out, join, HITL.*

**Validator rules and review rules** (tests in L2.4):

| Rule | Enforced by ADK? |
|---|---|
| Two or more **unconditional** edges into a non-join node (fan-in) are rejected: `ErrUnsupportedFanIn` | yes |
| An **unconditional loop** is rejected: `ErrUnconditionalCycle`; loops need a conditional back-edge | yes |
| A **task-mode** agent node is rejected | yes |
| Unreachable nodes, duplicate names, duplicate edges, two default routes | yes |
| **Convergent routes:** exclusive routed branches converging on a non-join node pass ADK validation (only unconditional edges are counted); the course/harness design forbids it, give each branch its own terminal | no: review rule |
| — | no: review rule |
| Conditional routing **into** a join: the barrier waits for a branch that never fires; run can look successful with the downstream skipped | no: review rule |

### 8.1 An LLM node and a tool node (5 min)

L2.4 Part A has only Go function nodes. Two more node kinds make the graph useful, both from `workflow/` in v2.9.0:

- **LLM node.** Wrap an `llmagent` with `workflow.NewAgentNode(agent, workflow.NodeConfig{})` (`workflow/agent_node.go`). In a graph the default mode is `single_turn`: one model turn, no chat with the user (`llmagent.Config.Mode`, `agent/llmagent/llmagent.go`). The reply becomes the node's `Output` for the next node; `OutputKey` also stores it in State. List the agent in `workflowagent.Config.SubAgents`, as upstream's `examples/workflow/routing/llm/main.go` does. The model behind it is the same `openaimodel` pointed at agentgateway (section 5.3).
- **Tool node.** `workflow.NewToolNode(tool, cfg)` or `NewNamedToolNode(name, tool, cfg)` (`workflow/tool_node.go`) runs a `tool.Tool`, such as a function tool from section 5.4, as a step. The model is not involved; the node's output is the tool result. A tool that is not directly runnable is rejected at construction.
- **Step budgets.** `NodeConfig.Timeout` bounds one activation of a node; `NodeConfig.RetryConfig` sets retries (`workflow/config.go`).

The pattern the upstream example shows: **the model labels, the code routes.** A classifier LLM node answers one word; a function node normalises it and sets `Event.Routes`; edges with `StringRoute` pick the branch. The label is never trusted as a route name without that normalising step.

```go
classifier, _ := llmagent.New(llmagent.Config{
    Name: "classify", Model: m, OutputKey: "label",
    Instruction: "Answer with one word: REFUND, BUG or OTHER.",
})
classifyNode, _ := workflow.NewAgentNode(classifier, workflow.NodeConfig{})
route := workflow.NewEmittingFunctionNode("route", routeByLabel, workflow.NodeConfig{})
lookup, _ := functiontool.New(functiontool.Config{Name: "lookup_invoice", Description: "..."}, lookupInvoice)
lookupNode, _ := workflow.NewNamedToolNode("lookup_invoice", lookup, workflow.NodeConfig{})
// edges: Start -> classifyNode -> route; then StringRoute edges as in L2.4; SubAgents: {classifier}
```

*Sketch, not compiled. The LLM node exists in L2.4 Part B (`CLASSIFIER=llm`); the tool node is design.*

### 8.2 Who decides the next step: four patterns (4 min)

A graph is a way to say who decides what happens next. Read the ladder top to bottom: each rung hands one more decision away from your code.

| Pattern | Who decides the next step | ADK pieces | Where in the labs |
|---|---|---|---|
| **Parallel + join** | the code: the shape of the graph | two unconditional edges, then `NewJoinNode` | L2.4 Part A |
| **Router** | the model labels, the code routes | LLM node + emitting function node + `StringRoute` edges | L2.4 Part B |
| **Iterative refinement loop** | the model judges, the code bounds | a **conditional** back-edge from a reviewer to a writer; a counter in State and `NodeConfig.Timeout` stop it. An unconditional cycle is rejected (`ErrUnconditionalCycle`) | L2.4 Part B (design) |
| **Human approval** | the human | `NewRequestInputEvent` and `ErrNodeInterrupted` | L2.4 Part A |

The refinement loop is the one with a cost risk. ADK's own `loopagent.Config.MaxIterations` treats `0` as unlimited (`agent/workflowagents/loopagent/agent.go`), and ADK has no sentinel error for an exhausted loop in `workflow/errors.go`: write your own bound and your own error.

**The declarative YAML.** `adk.declarative/v0.2` (`kind: AgentSystem`) is the owner's own spec; its implementation is the branch `feat/adk-declarative-workflows` of `dimetron/kagent`, **not** an upstream ADK feature (`research/notes/ADK-MATERIALS-REVIEW-2026-12-07.md`). ADK Go has no public declarative loader: its own YAML loader is `internal` and chain-style. Day 4 writes the L2.4 graph as this YAML. Today, teach the Go API.

**What counts as a separate agent.** A 2026 empirical study of 443 open-source LangGraph systems that ship deployment artifacts found that 67.3% are fixed workflows or single-agent applications, that 40.7% of the systems making architectural claims overstate their agent count, and that only three give an agent role its own container (Mastouri et al., arXiv 2612.05071; the authors use a control-based definition of an agent, and other definitions would give other numbers). The lesson for this module is `inferred`, not from the paper: an ADK workflow graph is a set of steps, and in L2.4 all nodes run inside one process, one Session and one isolation boundary, so the whole graph is **one** Agent however many `agent` nodes it holds. Something is a separate agent when it has its own context, identity and isolation boundary, which on Agent Substrate means its own Actor; the Dedicated subagent that would give you that is not implemented in kagent v1.0.1 (section 9). Ask of every graph you draw: where is the isolation boundary?

**Demo 2 — run the graph locally (no cluster, 5 min):**

| | |
|---|---|
| Command | `cd labs/L2.4-workflow-graph && go test ./... && go run . console` then type `refund for invoice 42`, then `yes` |
| Expected | tests `ok`; the console prints `Approve refund? (policy: ... \ | history: ...) Answer yes or no.` then `refund issued`. With `no`: `refund declined`. `the app crashed` goes to `bug queue: ...` (`observed locally` 2026-11-15, piped stdin) |
| Timebox | 5 min |
| Fallback | no network or no Go: show the transcript above from this file and the four test names in `main_test.go` |

### 8.3 Where this goes next (1 min)

- **Day 3:** a workflow whose tool node calls an MCP server through agentgateway with the caller's identity, a guard callback, and a human approval step.
- **Day 4:** the same graph as a YAML document (`adk.declarative/v0.2`) with CEL for routing and guards, baked into a `byo` image, then a loop that scores traces in Langfuse and proposes a better prompt through a pull request. The loop is a design until a recorded run.
- The Day 4 workflow harness ran on the Platform (2026-12-07, 2026-12-10 and 2026-12-11); the Day 3 workflow and the scoring loop have not run. The Go API in this section stays the reference: the YAML compiles to the same graph.

## 9. Shared vs Dedicated subagents, and why the managed harness has no graph (5 min)

Kagent has two distinct subagent mechanisms:

|  | Shared (works) | Dedicated (deferred) |
|---|---|---|
| Binding | `AgentTemplate.spec.tools[].subAgent.templateRef` | `agentRef` — commented out in source, absent from the served API |
| Runtime | compiled into **one** runtime under the parent's Harness; native in-process subagent | separate Agent with its own Harness and Session, over A2A |
| Sessions | shares the root runner's session store | would have its own |
| Status | supported by kagent, Codex and Claude per capability | **not implemented**; policy-enforced cross-Session delegation also not implemented |

**Agent as tool is a third thing.** ADK's `agenttool.New(agent, cfg)` runs the wrapped agent in its **own runner with a fresh in-memory session**, seeded with a copy of the caller's State minus the `_adk` keys, and returns the last content event as the tool result. Its events are not in the parent's Session and are not durable. It is neither kagent's Shared subagent (shares the root runner's session store) nor a Dedicated one (own Actor).

**Why no graph on the managed harness:** the `kagent` harness compiles an agent tree into `ADKConfig` (model, prompt, tools, Shared subagents) and runs it with an LLM-driven loop. `ADKConfig` has no node/edge/route schema, and v1.0.1 does not compile one. Not implemented in kagent v1.0.1 at all: dedicated agent bindings, policy-enforced cross-Session delegation, checkpoint sharing, multi-replica gateway coordination (`docs/architecture/README.md`).

#### Reading, not shown live (9)

A runtime **remote A2A tool** exists in the Go and Python ADK: it sends an A2A message to an addressable remote agent and keeps child task/context IDs, so a parent can continue a child in `input-required`. That is a runtime helper, not platform delegation.

## 10. Checkpoint (end of the session)

Learners answer in chat, one line each:

1. Which object holds `latestSuccessfulRevision`, and what keeps a Session on an old revision?
2. Why does an Actor lose process memory on suspend but not `/data`? Name the fidelity.
3. A Worker is full: why a 503, and what frees the parked request?
4. Name two parts of the `byo` contract that the CRD enforces and two it does not.
5. Which validator error stops a fan-in without a join?
6. Why can't the managed kagent harness run your graph?
7. What ends the loop inside one turn of an ADK agent, and which event carries a tool's result?
8. Where does a guard on a tool call go, and why is it not authorization?

Labs before Day 3: L2.1 (trace an Agent down to its Actor) → L2.2 → L2.3 (published image by digest) → L2.4 (workflows, preview; Part A offline, Part B the LLM node through the gateway) → L2.5 (optional). All five ran on the Platform on 2026-12-11; the refinement loop, the tool node and the MCP toolset are design.

## Caveats

- **Run state:** the Day 2 labs ran once, on one machine (macOS arm64, kind), on 2026-12-11. Not run: a Codespace, Linux, `amd64`.
- **Capacity and Tag forks:** the full-Worker case (`ResourceExhausted`, parking, 503) and a Substrate-level Tag fork are documented upstream and were not run here. Numbers such as 960 Mi and a 5 s budget are example values.
- **Pause:** glossary term vs earlier "no Pause at v1.0.0" reading: unresolved.
- **Levan's repos:** no licence; cited only.
- **ADK Go version:** the managed harness of kagent v1.0.1 links `v2.6.0`; the course's own ADK code uses `v2.9.1`.
- **API stability:** all kagent CRDs are `v1alpha3` even in a GA release.
- **Substrate numbers** (density, resume latency) are the project's claims, not measurements.
- **ADK sketches:** the ADK code sketches in sections 5 and 8 were not compiled; the names were read in `v2.9.0` source.
- **L2.3 and L2.4 Part B:** the function tool, guard, state write and LLM node are code and ran; the MCP toolset, refinement loop and tool node are design.
- **M-W workflows** is a preview; `adk.declarative/v0.2` is a local design, not upstream.
- Disk space: building images and Go modules needs several GB free.

## Sources

- `docs/adr/0001`, `0008` (with amendments), `0010`, `0017`; `GLOSSARY.md` (Substrate section); `research/notes/BOOK-EXAMPLES-DEEP-DIVE-2026-11-27.md`; `research/notes/LEVAN-HARD-WAY-DEEP-DIVE-2026-11-27.md`.
- `solo-io/substrate-book-src` `e655c83` (Apache-2.0): `README.md`, `scripts/lib.sh`, `tests/verify_chapters.py`, `manifests/*`.

- `research/notes/GA-STACK-FACTS-2026-11-15.md`; kagent `v1.0.1` (`558e3d76`): `docs/architecture/{configuration-and-compilation,runtime-and-lifecycle,persistence-checkpoints-and-forks,human-in-the-loop,a2a-subagents,sandboxes}.md`, `go/api/v1alpha3/*`, `go/go.mod`, `go/core/test/byoa2a/main.go`, `go/adk/cmd/main.go`, `helm/kagent/templates/{harnesses,substrate-workerpool}.yaml`.
- Fork `kagent-dev/substrate v1.0.0` (`563df06f`): `docs/concepts/architecture.md`, `docs/reference/{sandbox-classes,kubectl-ate,glossary}.md`, `api/ateapi/v1/ateapi.proto`. <!-- pin:evidence -->
- `google/adk-go` `v2.5.0`: `workflow/validation.go`, `workflow/join_node.go`, `examples/workflow/*`.
- `google/adk-go` `v2.9.0` (read 2026-12-07, sections 5 and 8): `runner/runner.go`, `runner/run_node.go`, `internal/llminternal/base_flow.go`, `session/{session,service,inmemory}.go`, `session/database/service.go`, `agent/llmagent/llmagent.go`, `agent/common_context.go`, `model/llm.go`, `model/openaimodel/openaimodel.go`, `tool/{tool.go,functiontool/function.go,mcptoolset/set.go,agenttool/agent_tool.go}`, `internal/telemetry/{telemetry,node_tracing}.go`, `telemetry/telemetry.go`, `server/adka2a/v2/metadata.go`, `workflow/{agent_node,tool_node,config}.go`, `agent/workflowagents/loopagent/agent.go`, `examples/workflow/routing/llm/main.go`.
- kagent `v1.0.1` (read 2026-12-07): `go/adk/cmd/main.go`, `go/adk/pkg/{session/local.go,telemetry/tracing.go,app/app.go,runner/adapter.go}`, `go/core/internal/translator/{adkconfig/builder.go,byo/compiler.go}`.
- **Provenance, sections 5 and 8:** the explanations of the Runner loop, state and events, the stop conditions and the node families are adapted from the mentor's `prometheus-courses` (private repository, Ukrainian, ADK v2.8.0; reuse requested by the owner 2026-12-07). Rewritten in English and every API name re-checked against `v2.9.0`.
- `docs/adr/0020-adk-workflows-thread-days-2-to-4.md`; `research/notes/ADK-MATERIALS-REVIEW-2026-12-07.md`.
- Repo: `research/internals-daily/00-COMPONENT-MAP.md` and `components/FLOW-*` (alpha-era, used for shape only), `research/notes/SUBSTRATE-V1-API-2026-10-26.md`, `demos/day2/`, `demos/harness-adk-go-workflow/DESIGN.md`, `modules/custom-harness-pi-go/`, `research/proposals/PROPOSAL-2026-11-04-workflows-and-extensions.md`, `COURSE_INFO_V2.md`.
