# L2.1 Простежити Agent kagent до його Actor

> Переклад з `README.md` (англійська, джерело). Технічні терміни, код, команди, шляхи та імена CRD/полів лишаються англійською.
> — Local deploy (macOS arm64, kind), kagent v1.0.1, fork v1.0.1, agentgateway v1.8.1.
> English: [README.md](README.md). Індекс: [../README.uk.md](../README.uk.md).
> Папка зберігає стару назву, бо тут лежать скрипти цієї лаби.

## Goal

Простежити один `Agent` kagent крізь ті самі об'єкти Substrate, що їх запускає Platform: Agent → `harnessRef` → WorkerPool → SandboxConfig → revision → golden snapshot. Session у kagent працює як один Actor.

Час: близько 30 хвилин.

## Prerequisites

- Стартовий стан Дня 2 ([../README.uk.md](../README.uk.md)): Platform працює. Ви нічого не встановлюєте.
- `kubectl`, `jq`, `kubectl ate` (закріплена `v1.0.1`) і CLI kagent (закріплена `v1.0.1`, через wrapper Platform).

Працюйте з папки лаби. Усі скрипти нижче запускаються звідси:

```bash
cd course/Day2/labs/L2.1-trace-revision
```

## The lab

### B0. Створіть Agent `assistant` (пропустіть, якщо він є)

```bash
kubectl apply -f assistant-agent.yaml
kubectl wait --for=condition=Ready agent/assistant -n kagent --timeout=300s
```

Очікується: `agent.api.kagent.dev/assistant condition met`. У прогоні Agent став Ready через 20 с після apply. Контролер компілює revision, застосовує ActorTemplate в ate-api, а golden runtime стартує і знімається в snapshot.

Templates і Sessions у kagent використовують VOLUMES fidelity, тож пам'ять процесу не переживає suspend.

### B1. Read the Agent status

```bash
AGENT=assistant NS=kagent ./trace-agent.sh        # all sections, read-only
```

Секція 1 друкує факти, що важливі:

| Field | Meaning |
|---|---|
| `conditions` | `Accepted`, `EgressPoliciesApplied`, `ResolvedRefs`, `Compatible`, `Ready` |
| `desiredRevision` | revision, скомпільована з поточного spec; порожня, коли компіляція провалилась |
| `latestSuccessfulRevision` | revision, яку прив'язують нові Sessions; лишається старою під час pending або failed змін |
| `workloadImage` | digest-pinned runtime image для desired revision |

**Expected** (як бачили 2026-12-11; ваші хеші відрізнятимуться):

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

Той самий скрипт іде від `spec.harnessRef` до Harness, потім від `spec.substrate.workerPoolRef` до WorkerPool, і друкує `status.sandboxClasses[]`. На Platform він показує:

- Harness `kagent-default`: `kagent: {}`, без блока `workload`, pool `kagent-default`, snapshot location `s3://ate-snapshots/kagent/`.
- WorkerPool `kagent-default`: `class=gvisor configRef=gvisor-default`.
- SandboxConfig `gvisor-default`.

Дайте відповідь:

1. Який варіант runtime обирає Harness (`kagent`, `codex`, `claude` чи `byo`)?
2. Чи є блок `workload`? (У вбудованих Harnesses його пропущено; release image обирає controller.)
3. Який клас sandbox у pool і до якого `SandboxConfig` він резолвиться?

### B3. Ask the schemas, not the docs

```bash
./explain.sh        # kubectl explain for agent.status, harness.spec, workerpool.spec ...
```

Очікується: сім секцій, без помилок. У `harness.spec.substrate` поля `workerPoolRef` і `snapshotPolicy` позначені `-required-`. Щоб подивитись один шлях, передайте `--api-version`:

```bash
kubectl explain harness.spec.substrate --api-version=api.kagent.dev/v1alpha3
```

### B4. Look at what Substrate does

```bash
kubectl get pods -n ate-system
AGENT=assistant ./ate-logs.sh ate-controller
AGENT=assistant ./ate-logs.sh ate-api-server
```

Скрипти знаходять імена pods, а не припускають їх. Очікується: рядки логу `ate-controller` — це JSON-записи `Handle RPC`, наприклад `GetActorTemplate` для template `assistant-<12 hex>` і `GetActor` для golden Actor. Шукайте їх у хвилини навколо створення вашого Agent.

### B5. See Actors and ActorTemplates (`kubectl ate`)

Actors і ActorTemplates **не** CRD: `kubectl get actor` відповідає `the server doesn't have a resource type "actor"`. Їх знає лише control plane.

```bash
kubectl ate --help                       # there is no "kubectl ate version"
kubectl ate get atespaces
kubectl ate get actor-templates -a kagent
kubectl ate get actors -a kagent
kubectl ate get workers
```

`kubectl ate` на Platform працює без token. Він друкує попередження, що ви дієте як спільна identity `ate-client`. Очікується: Atespace `kagent`; ActorTemplate `assistant-<12 hex>` з Golden Tag (UUID); один Worker у `WORKER_STATE_ACTIVE` з `ACTORS 1/1000`.

### B6. Create a Session and watch the state

CLI kagent сягає controller через wrapper Platform, який відкриває port-forward на одну команду:

```bash
KAGENT=../../../platform/bootstrap/kagent-cli.sh
SESSION=$($KAGENT agent session create --agent assistant -n kagent --output-format json | jq -r .session.id)
echo "$SESSION"
$KAGENT agent session list -n kagent
kubectl ate get actors -a kagent          # the Actor session-<id> is ACTOR_STATE_SUSPENDED
```

Нова Session створює свій Actor suspended. Надішліть одне повідомлення й подивіться знову:

```bash
$KAGENT agent invoke --session "$SESSION" --task "hi" -n kagent
sleep 8
$KAGENT agent session list -n kagent       # STATE is READY
kubectl ate get actors -a kagent           # session-<id> is ACTOR_STATE_SUSPENDED again
```

Очікується: `STATE` Session — `READY`. Її Actor `session-<id>` — `ACTOR_STATE_SUSPENDED` до першого повідомлення і знову через 8 с після відповіді: він resume на хід і suspend, коли хід завершено.

## Expected (summary)

- Agent `Ready=True`, `latestSuccessfulRevision` задано, `workloadImage` — посилання `@sha256:`.
- Harness `kagent-default` вказує на WorkerPool `kagent-default`, клас `gvisor`, config `gvisor-default`.
- Pods у `ate-system` Running; логи `ate-controller` містять рядки `Handle RPC`.
- Actor Session — `ACTOR_STATE_SUSPENDED` до і після ходу.

## Checkpoint

Запишіть зі свого кластера по одному рядку:

1. `latestSuccessfulRevision` вашого Agent: `________`
2. Digest `workloadImage`: `________`
3. Ім'я WorkerPool і клас sandbox: `________`
4. Ім'я Actor вашої Session і його стан після відповіді: `________`
5. Який об'єкт покаже помилку, якщо ModelConfig відсутній? (Відповідь: Agent `status.conditions`, причина в `ResolvedRefs`/`Compatible`.)
6. Чому `kubectl get actor` нічого не повертає? (Відповідь: Actors не CRD; їх знає лише control plane.)
7. Sessions kagent використовують VOLUMES fidelity. Що не переживає suspend? (Відповідь: пам'ять процесу.)

## Troubleshooting

| Symptom | Likely cause | Check |
|---|---|---|
| `error: the server doesn't have a resource type "workerpools"` | група CRD `ate.dev`, версія `v1` | використайте `workerpools.ate.dev` |
| Agent ніколи не Ready, `desiredRevision` порожня | компіляція не вдалась (немає ModelConfig чи Harness) | `kubectl get agent assistant -n kagent -o yaml`: conditions і `warnings` |
| `desiredRevision` є, `latestSuccessfulRevision` порожня | golden snapshot ще не готовий | `./ate-logs.sh`, `kubectl get pods -n ate-system` |
| `Compatible=False` | обраний image відсутній або не digest-pinned | `workloadImage`, `workload` Harness |
| Умова WorkerPool `Resolved=False` | SandboxConfig відсутній або невідповідність класу | `kubectl get sandboxconfigs.ate.dev` |
| `kubectl ate version` не працює | такої підкоманди в `v1.0.1` немає | `kubectl ate --help` |
| `kubectl ate` друкує попередження про `ate-client` | очікувано: ви дієте як спільна identity | нічого не потрібно |

## What was run

Із [запису прогону], 2026-12-11, один прогін на одній машині (`kind platform-e2e`):

| Step | Result |
|---|---|
| B0 apply `assistant-agent.yaml` | Agent Ready через 20 с після apply |
| B1 `trace-agent.sh` | усі п'ять conditions True; `desiredRevision` дорівнює `latestSuccessfulRevision` |
| B2 Harness, pool, class | `kagent-default`, `gvisor`, `gvisor-default` |
| B3 `explain.sh` | сім секцій, без помилок |
| B4 `ate-logs.sh` | JSON-записи `Handle RPC` в `ate-controller` |
| B5 `kubectl ate` | працює без token; Atespace, template, Worker як вище |
| B6 Session і один хід | `READY`; Actor `ACTOR_STATE_SUSPENDED` до повідомлення і через 8 с після відповіді |

## Background

Об'єкти, які читає ця лаба (WorkerPool, ActorTemplate, Golden Tag, Actor), пояснено в [лекції](../../Lecture.uk.md), розділи 2 і 3.

## Not run

- Codespace, Linux, `amd64`: прогін був один, Local deploy на macOS arm64.
