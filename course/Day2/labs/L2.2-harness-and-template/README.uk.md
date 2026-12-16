# L2.2 A custom Harness and a shared AgentTemplate; sessions pinned to revisions

> Переклад з `README.md` (англійська, джерело). Технічні терміни, код, команди, шляхи та імена CRD/полів лишаються англійською.
> — Local deploy (macOS arm64, kind), kagent v1.0.1, fork v1.0.1, agentgateway v1.8.1. Не запускалось: memory Harness на PostgreSQL Platform (pgvector). English: [README.md](README.md). Індекс: [../README.uk.md](../README.uk.md).

## Goal

1. Створити **Harness** (належить платформі: runtime kagent з compaction, власний WorkerPool).
2. Створити один **AgentTemplate** (належить автору: поведінка) і використати його у **двох Agents**.
3. Відредагувати template і довести, що наявні **Sessions лишаються pinned** до revision, на якій створені, а нові Sessions отримують нову.

## Prerequisites

Стартовий стан Дня 2; `jq`; kagent CLI. ModelConfig `default-model-config` з Platform має відповідати: він викликає agentgateway через chat completions API, а його модель — типова модель провайдера, чий ключ ви дали `bootstrap.sh` (`kubectl get modelconfig default-model-config -n kagent -o jsonpath='{.spec.model}'` її друкує). Сама лаба жодної моделі не називає. Controller kagent не має адреси поза кластером, тож лаба викликає CLI через обгортку Platform, `course/platform/bootstrap/kagent-cli.sh`.

Працюйте з теки лаби:

```bash
cd course/Day2/labs/L2.2-harness-and-template
export KAGENT=../../../platform/bootstrap/kagent-cli.sh
```

## Files

| File | What it is |
|---|---|
| `create-workerpool.sh` | копіює `kagent-default` у другий pool `day2-pool` |
| `harness-day2.yaml` | `Harness` `day2-kagent`: `kagent.compaction`, власний `workerPoolRef` |
| `agenttemplate.yaml` | `AgentTemplate` `support-persona` (prompt завершує відповіді `[v1]`) |
| `agents.yaml` | Agents `support-a` і `support-b`, обидва `template.ref: support-persona` |
| `pin-revisions.sh` | редагує template, чекає нової revision на обох Agents, порівнює `preparedRevision` Sessions; завершується помилкою на timeout або хибному результаті, наприкінці повертає marker, його можна запускати повторно |

## Steps

### 1. A second WorkerPool

```bash
./create-workerpool.sh
```

**Expected:** `kubectl get workerpools.ate.dev -n kagent` показує `kagent-default` і `day2-pool`. `day2-pool` має `READY 1` і `RESOLVED True` та власний worker pod (`kubectl get pods -n kagent`). Це зайняло 15 с. Другий pool планується без додаткового налаштування. WorkerPool — ємність платформи, а не властивість Agent; Harness вказує на нього за іменем.

### 2. The Harness

```bash
kubectl apply -f harness-day2.yaml
kubectl get harness day2-kagent -n kagent -o yaml | sed -n '/^spec:/,$p'
```

У v1.0.1 Harness **не має status**: готовність видно на кожному Agent, що його використовує. Compaction потребує принаймні однієї стратегії; `compactionInterval: 3` підсумовує кожні три завершені виклики користувача. CRD відхиляє `tokenThreshold` без `eventRetentionSize` і `overlapSize` без `compactionInterval`.

Memory (`kagent.memory.modelConfigRef`, embedding ModelConfig) у файлі закоментовано. PostgreSQL Platform не має pgvector, і memory не запускалась.

### 3. Template and two Agents

```bash
kubectl apply -f agenttemplate.yaml -f agents.yaml
kubectl wait --for=condition=Ready agent/support-a agent/support-b -n kagent --timeout=420s
```

Кожен Agent отримує **власні** revision, ActorTemplate і golden snapshot, хоча template спільний (багаторазові ресурси не прив'язані одне до одного; Agent їх поєднує). Порівняйте:

```bash
for a in support-a support-b; do
  kubectl get agent $a -n kagent -o jsonpath="$a {.status.latestSuccessfulRevision}{\"\n\"}"
done
```

**Expected:** обидва Agents Ready через 7 с після apply, з двома різними ID revision (по 64 hex).

### 4. Edit the template; watch the pins

```bash
./pin-revisions.sh
```

Скрипт створює Session S1 на `support-a`, перемикає marker у prompt template (`[v1]` на `[v2]`, а при другому запуску назад), чекає, доки **обидва** Agents отримають нову revision (після `TIMEOUT`, 300 с, зупиняється з помилкою), створює S2, друкує `preparedRevision` для обох Sessions і рядок `RESULT:`. Наприкінці він повертає перший marker, тож template лишається таким, яким ви його застосували.

**Expected:** S1 зберігає свою revision, S2 отримує нову, останній рядок — `RESULT: pinned`:

Це вивід прогону 2026-12-11. Ваші id і revisions будуть інші; форма і рядок `RESULT:` ті самі.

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

Запустіть удруге: працює так само. Повернення `[v2]` дає той самий id revision, що й перший `[v2]`, бо revision — це hash вмісту.

Далі запитайте обидві Sessions:

```bash
../../../platform/bootstrap/kagent-cli.sh agent invoke --session <ID> --task "say hi" -n kagent
```

У прогоні S1 відповіла `Hi! How can I help you today? [v1]`, а S2 — `Hi! How can I help you today? [v2]`. Модель може ігнорувати marker; це результат моделі, а не платформи.

### 5. Break it on purpose

Змініть template на хибне посилання, наприклад `modelConfig: {name: does-not-exist}`:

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

Список показує лише умови, що збоять. `desiredRevision` порожня, `latestSuccessfulRevision` не змінилась. Невдала компіляція зберігає попередню успішну revision для **нових** Sessions: нова Session усе одно стартує на останній робочій revision. Поверніть template:

```bash
kubectl patch agenttemplate support-persona -n kagent --type merge -p '{"spec":{"modelConfig":{"name":"default-model-config"}}}'
kubectl wait --for=condition=Ready agent/support-a agent/support-b -n kagent --timeout=420s
```

Обидва Agents знову Ready.

## Checkpoint

- Ви можете показати два Agents з одним `template.ref` і одним `harnessRef`.
- S1 `preparedRevision` != S2 `preparedRevision`, а значення S1 не змінилось після редагування.
- Ви можете пояснити, чому невдале редагування не ламає наявні Sessions.

## Troubleshooting

| Symptom | Likely cause |
|---|---|
| `harness ... workerPoolRef not found` / Agent `WorkerPoolNotFound` | `day2-pool` відсутній або в іншому namespace; `workerPoolRef` namespace-local |
| Agents не стають Ready на `day2-pool` | у другого pool немає готових workers (2026-12-11 вони були); поверніть `harness-day2.yaml` на `kagent-default` і застосуйте знову |
| Compaction відхилено при apply | потрібна принаймні одна стратегія; див. повідомлення CEL |
| `kagent agent session get -o json` не має `.session.preparedRevision` | надрукуйте весь JSON; поле в proto — `prepared_revision` |
| `error: no new revision on both Agents after 300s` | controller ще компілює або компіляція не вдалася: читайте таблицю, яку друкує скрипт (порожній `DESIRED` означає невдалу компіляцію), і conditions Agent; на повільній машині збільште `TIMEOUT` |
| `error: no Session id` | CLI не дістається controller: задайте `KAGENT` як обгортку Platform (див. Prerequisites) |

## What was run

| Step | Result on 2026-12-11 |
|---|---|
| 1 `create-workerpool.sh` | `day2-pool` `READY 1`, `RESOLVED True`, власний worker pod, 15 с |
| 2-3 Harness, template, two Agents | обидва Agents Ready через 7 с після apply; дві різні revisions |
| 4 `pin-revisions.sh` | `RESULT: pinned`; S1 відповіла `... [v1]`, S2 `... [v2]`; запущено двічі; marker повернуто |
| 5 bad `modelConfig` | умови, як вище; нова Session усе одно отримала останню робочу revision; після відновлення обидва Agents Ready |

Не запускалось: memory Harness (`kagent.memory`) на PostgreSQL Platform, який не має pgvector.
