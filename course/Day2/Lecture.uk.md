# День 2 — Внутрішня будова Substrate, власний harness на ADK Go, workflows

> Переклад з `Lecture.md` (англійська, джерело). Технічні терміни, код, команди, шляхи та імена CRD/полів лишаються англійською.

**Курс:** Enterprise Agent Platform on Kubernetes and Agent Substrate (FWDays Academy). **Ментор:** Дмитро Рашко, Platform Architect.
**English:** [Lecture.md](Lecture.md). **Слайди:** [slides.html](slides.html). **Лаби:** [labs/README.uk.md](labs/README.uk.md).

> Не запускали: повний Worker (`ResourceExhausted`, request parking, 503), fork з Tag на рівні Substrate, Codespace, Linux. Час — Europe/Prague.

## What the runs showed

- **Agent має п'ять conditions:** `Accepted`, `EgressPoliciesApplied`, `ResolvedRefs`, `Compatible`, `Ready`. `kubectl ate` працює без token (попереджає, що ви дієте як спільна ідентичність `ate-client`). Actor Session — це `session-<id>`, і його створено призупиненим: `ACTOR_STATE_SUSPENDED` до першого повідомлення і знову через 8 с після відповіді.
- **У Platform немає registry для images.** Лаби `byo` використовують images, опубліковані в `ghcr.io`, за digest.
- **Gateway потребує virtual key.** Від 2026-12-11 він відхиляє виклик без нього (HTTP 401). Agent отримує ключ, назвавши ModelConfig: egress kagent додає його поза sandbox. Langfuse і OTel Collector встановлені; після чату виклики моделі видно там як spans gateway.

ADR-0020 (accepted 2026-12-07) ставить ADK у кожен День: у Дні 2 новий блок 5, ADK agent internals (25 хв), і блок 8, ADK Workflows (25 хв: LLM node, tool node, чотири шаблони); заняття триває 150 хвилин (див. Timing). Нічого не видалено: що не вмістилось наживо, лежить під заголовком **Reading, not shown live** у своєму розділі. Версії, один раз: керований harness kagent v1.0.1 лінкує ADK Go `v2.6.0`; власний ADK-код курсу (L2.3, L2.4) використовує `v2.9.1`. Кожне ім'я ADK Go у розділах 5 і 8 прочитано в коді `v2.9.0`.

## Stack

ADR-0008 (accepted 2026-11-27) фіксує GA-стек. Його доповнено 2026-12-07 (fork `v1.0.1`, agentgateway `v1.8.1`); `AGENTS.md` і lock-файл містять ті самі pins. Джерела: `docs/adr/0008-ga-stack-pin.md`, `research/notes/GA-STACK-FACTS-2026-11-15.md`.

| Component | Version | Note |
|---|---|---|
| kagent | `v1.0.1` | CRD `api.kagent.dev/v1alpha3` (GA-реліз, але alpha-версія API) |
| Substrate fork `kagent-dev/substrate` | `v1.0.1` | pin; Go-модуль kagent v1.0.1 у своєму `go.mod` досі вимагає `substrate v1.0.0`; 7 станів Actor |
| agentgateway | `v1.8.1` | День 1 і День 3; тут лише як hop до моделі |
| kind | `v0.33.0`, node `kindest/node:v1.37.0` | поправка ADR-0008. Node 1.37 пройшов з нуля без feature gates; пара fallback — kind `v0.31.0` + node `v1.35.0` (пара, перевірена в книзі) |
| S3 store | bucket `ate-snapshots`, RustFS | ADR-0010. Одне сховище для snapshots Substrate і Langfuse (його файли подій і медіа). |
| ADK Go | власний ADK-код курсу (L2.3, L2.4, L1.6 Дня 1) використовує `v2.9.1`; керований harness kagent v1.0.1 лінкує `v2.6.0` | pin у lock-файлі — `v2.6.0`. `byo`-образ, зібраний з `v2.9.x`, піднімає `a2a-go` до `v2.8.0` і працював з controller v1.0.1 (L2.3, 2026-12-11). Go `>= 1.26.10` |
| Go toolchain | `1.27.5` | заявлено у файлах `go.mod` курсу (випуск безпеки Go від 2026-12-08); `go/go.mod` kagent v1.0.1 заявляє `1.27.3` |
| pi-go | `v0.4.8` | pin у lock-файлі (`harnesses.piGo`); опційний Harness Platform і предмет L2.5. L2.5 запускали 2026-12-11 на `v0.4.6`: він відповідав у чаті; його MCP tools не перевіряли |
| Workflows module (M-W) | **preview** | прийнятий у межах фіксованого Дня 2; PROPOSAL-2026-11-04 — передісторія; API ADK workflow і `adk.declarative/v0.2` ще можуть змінитись |

## Outcomes

Після Дня 2 слухач вміє:

1. Простежити kagent `Agent` до його **Actor** на вашій Platform і сказати, що Substrate робить для Actor: WorkerPool, ActorTemplate, golden Tag, ємність, 503 і request parking, MEMORY fidelity vs VOLUMES fidelity, forks з Tag.
2. Показати ті самі об'єкти Substrate під kagent `Agent`: Agent → template + `harnessRef` → revision → ActorTemplate → golden snapshot; Session у kagent працює як один Actor.
3. Описати модель Substrate: WorkerPools, стани Actor, Suspend vs Pause, snapshot fidelity, `DurableDir`, щільність через oversubscription, snapshots у спільному S3 store.
4. Обрати між класами ізоляції gVisor і microVM та сказати, що кожен означає для snapshots (теорія).
5. Пояснити checkpoints, forks і чому Sessions лишаються прив'язаними до revision.
6. **Сказати, що відбувається всередині одного turn агента ADK Go (v2.9.0):** цикл Runner і Events, scopes Session і State, виклик моделі через gateway, tools, callbacks як місце для guards, звідки беруться spans telemetry і що Platform дає `byo` агенту, а що лишається вам.
7. Назвати чотири типи harness і сформулювати контракт `byo`; зібрати й розгорнути власного ADK Go агента як `byo` (digest-pinned).
8. Побудувати граф workflow на ADK Go з routing, parallel fan-out, join, LLM node, tool node і кроком HITL; назвати чотири шаблони за тим, хто вирішує наступний крок; назвати правила валідатора (preview).
9. Пояснити, чому керований kagent harness ще не запускає граф і чим Shared subagents відрізняються від відкладених Dedicated.

## Timing (2,5 год наживо, субота 11:00–13:30; лаби — домашнє завдання)

Кожне заняття триває 2,5 години (рішення власника курсу від 2026-12-07; опублікована програма — `marketing/04_program_for_platform.md`). Її блоки відповідають рядкам нижче: повтор 5; теорія і демо 45 (рядки 2, 3, 4); перерва 10 об 11:50; ADK agent internals 25; harness і `byo` 25 (рядки 6, 7); workflows 25; subagents 5; підсумок 10.

| # | Block | Min | Content |
|---|---|---|---|
| 1 | Повтор, Q&A про встановлення і стартовий стан Дня 2 | 5 | у кого були проблеми зі встановленням Platform після Дня 1; Platform, що вже працює, таблиця стеку, що запускали і що ні |
| 2 | Конвеєр компіляції | 13 | Agent → revision → golden snapshot; Demo 1 |
| 3 | Об'єкти Substrate: Actors на вашій Platform, потім «сирий» Substrate vs kagent Agent | 24 | WorkerPool, ActorTemplate, golden Tag; ємність, router, 503; стани Actor, Suspend, MEMORY vs VOLUMES fidelity |
| 4 | Класи ізоляції; sessions, checkpoints, forks | 8 | gVisor vs microVM (теорія); pinned revisions, forks з VOLUMES fidelity |
| — | Перерва | 10 |  |
| 5 | **НОВЕ: ADK agent internals** | 25 | цикл Runner і Events; Session, State, session service; виклик моделі; tools; callbacks; telemetry; Platform vs ваше |
| 6 | Типи harness і контракт `byo` | 12 | таблиця контракту, збіг версій |
| 7 | Власний ADK Go агент як `byo` | 13 | розбір коду L2.3 |
| 8 | ADK Workflows на Go (preview); Demo 2 | 25 | вузли, routes, HITL, валідатор; LLM node і tool node; чотири шаблони; куди це йде далі |
| 9 | Shared vs Dedicated subagents; чому немає графа на managed harness | 5 |  |
| 10 | Підсумок, checkpoint, домашнє завдання, Q&A | 10 |  |
|  | **Total** | **150** |  |

Час ADK наживо: блоки 5, 7 і 8 — це 63 зі 150 хвилин, з блоком 6 про типи harness — 75. Блоки Substrate (2, 3, 4) — 45.

## 1. Recap and starting state

Усе вже працює. День 1 встановив усю Platform через ArgoCD із Platform repo слухача: kind, cert-manager, kagent, Agent Substrate з gVisor, agentgateway, Keycloak, PostgreSQL (CNPG), спільний S3 store, OTel Collector і Langfuse (agentevals і CI runner у Platform ще немає). **День 2 не встановлює нічого нового.** Він заглиблюється в Layer Substrate і harness, який уже стоїть. Шляху skip-ahead немає: збій Дня 1 виправляють за checkpoints Дня 1, а не другою інсталяцією в День 2 (старий skip-ahead через `kagent install` прибрано).

**Заберіть останні зміни і застосуйте (перше, що робимо на занятті).** День 2 не додає жодного компонента, але після Дня 1 у Platform були дрібні оновлення і виправлення. У клоні репозиторію курсу: `git pull`, потім `task up` (bootstrap запускається знову, пушить дерево в Gitea, і ArgoCD застосовує зміни). Що приносить оновлення (`course/platform/README.md`):

- agentgateway стоїть перед кожною моделлю і кожним MCP-сервером і пускає лише з virtual key; ключі провайдерів лишаються в gateway.
- MCP-сервери за gateway: `langfuse`, `gitea`, `argocd`; `github`, коли задано `GITHUB_TOKEN`.
- Агенти: `agent-builder` (створює агентів за описом), демо-workflows `llm-router` і `writer-critics` та власні агенти як файли в `components/agents/custom/`.
- Опційно: Harness Claude (`ANTHROPIC_API_KEY`), Harness pi-go (`HARNESS_PI_GO=true`), кілька провайдерів моделей (по одному ключу на кожен).

Докази: усе це працювало на кластері ментора, з нуля 2026-12-11 і далі як зміни на тому самому кластері. **Оновлення кластера Дня 1 командою `task up` як окремий запуск не записано**. Відомо для оновленого кластера: virtual keys з'являються після синхронізації `sso-secrets`, а вхід у Langfuse через Keycloak не з'являється, бо realm імпортується один раз.

Модель платформи на сьогодні одним рядком: **kagent вирішує, чим є агент (компіляція); Substrate вирішує, де і як він працює (Actors на Workers)**; PostgreSQL зберігає історію Session і tasks; спільний S3 store (bucket `ate-snapshots`) зберігає snapshots.

Записано на Kubernetes 1.37, без feature gates: kagent `v1.0.1` з fork `v1.0.0` з нуля (2026-12-04, 2026-12-06) і з fork `v1.0.1` на оновленому кластері, не з нуля (2026-12-07). Fallback 1.35.0 не знадобився. <!-- pin:evidence -->

## 2. The compilation pipeline: Agent to golden snapshot (13 хв)

Три публічні ресурси, усі `api.kagent.dev/v1alpha3`:

| Resource | Owner | Says |
|---|---|---|
| `Harness` | platform team | який варіант runtime (`kagent`, `codex`, `claude`, `byo`), image/command workload, літерали env, `substrate.workerPoolRef`, `substrate.snapshotPolicy.location` |
| `AgentTemplate` | автор агента | модель, prompt, tools, skills, plugins, Shared subagents; без runtime-статусу |
| `Agent` | поєднує обидва | `template` (`inline` або `ref`) + `harnessRef`; володіє статусом |

Harness **ніколи не вбудовується** в Agent, тож власники платформи контролюють runtime-політику окремо від авторів. Межа ресурсів — не авторизація: RBAC визначає, хто створює Harness, а admission policy — allow-list значень `harnessRef`.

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

*Діаграма: конвеєр prepared revision, `observed` у kagent v1.0.1 `docs/architecture/configuration-and-compilation.md`.*

Що пояснити:

- **Revision** незмінна і хешується: workload, config, Agent Card, capacity, snapshot, provenance, inferred egress. Command і args входять до ідентичності. Клас sandbox входить до digest, тож MicroVM-revision не сплутати з gVisor.
- **ActorTemplate** живе в Substrate (ate-api, gRPC, PostgreSQL), це **не** CRD. `kubectl get actortemplate` нічого не поверне; `kubectl ate get actor-templates` поверне.
- **Golden snapshot**: golden Actor стартує, завантажує config, стає ready і знімається. Нові Actors стартують із цього snapshot (швидкий resume, без cold boot на кожну Session).

#### Reading, not shown live

- **Bootstrap bundle** (скомпільований config + Agent Card, максимум 256 KiB) зберігається для кожної revision. Runtime забирає його під час ініціалізації golden з окремою JWT audience `kagent-bootstrap` і зберігає в `/data/kagent/bootstrap/bundle.pb` до сигналу ready. Нові Sessions успадковують його через snapshot.
- **Збій лишає останню робочу revision:** невдала компіляція не чіпає `latestSuccessfulRevision`; нові Sessions використовують її; наявні Sessions зберігають свою. `desiredRevision` порожня, коли компіляція провалилась.
- Куди дивитись, коли Agent застряг: `Agent.status.conditions` (`Accepted`, `ResolvedRefs`, `Compatible`, `Ready`), `warnings`, `workloadImage`; далі pods у ate-system.

### Demo 1 — read the chain (cluster, 5 min)

| | |
|---|---|
| Command | `cd labs/L2.1-trace-revision && AGENT=assistant NS=kagent ./trace-agent.sh` |
| Expected (observed 2026-12-11) | `Accepted=True (Accepted)`, `EgressPoliciesApplied=True (Applied)`, `ResolvedRefs=True (Resolved)`, `Compatible=True (Compatible)`, `Ready=True (Ready)`; `desiredRevision` дорівнює `latestSuccessfulRevision` (64 hex); `workloadImage=ghcr.io/kagent-dev/kagent/golang-adk@sha256:...`; Harness `kagent-default` (`kagent: {}`, без `workload`) → WorkerPool `kagent-default` → клас `gvisor`, config `gvisor-default`; Agent став Ready через 20 с після apply |
| Timebox | 5 хв разом із запитаннями |
| Fallback | немає кластера: показати Mermaid вище і вивід `kubectl explain agent.status` зі скриншота; або спершу запустити L2.4 (Demo 2) |

## 3. Substrate runtime model (24 хв)

**Наживо:** 3.1, 3.2, потім стани Actor, Suspend на межі task і snapshot fidelity з 3.3. **Reading, not shown live:** перелік S3 у 3.1, а також складові, WorkerPools і density у 3.3.

### 3.1 Actors на вашій Platform

Почніть із того, що видно на вашій Platform:

- Session у kagent працює як **один Actor** з іменем `session-<id>`.
- Його створюють `SUSPENDED`, без Worker. Перше повідомлення робить resume на Worker; після відповіді Actor знову suspended (`ACTOR_STATE_SUSPENDED` до першого повідомлення і через 8 с після відповіді).
- Його ActorTemplate — `<agent>-<префікс revision>`, і в нього є Golden Tag.
- Жоден із них не CRD: `kubectl get actor` падає з «the server doesn't have a resource type». `kubectl ate get actors -a kagent` працює без token і попереджає, що ви дієте як спільна identity `ate-client`. Worker має `WORKER_STATE_ACTIVE`.

**Substrate робить для Actor три роботи.**

| Робота | Об'єкти | Що відбувається | Evidence |
|---|---|---|---|
| Start | WorkerPool, ActorTemplate, Golden Tag | новий Actor стартує `SUSPENDED` і відновлюється з golden snapshot, а не холодним стартом | `observed` на Platform |
| Capacity | ліміти Worker, router | Worker повний: resume падає з `ResourceExhausted`; router тримає запит у parking, потім відповідає 503; suspend іншого Actor звільняє місце | `documented` в upstream, **у цьому курсі не запускали**. Числа на кшталт 960 Mi, 512 MiB і budget 5 с — приклади |
| Fidelity | MEMORY або VOLUMES fidelity, `suspend --mode async\ | sync`, Tag, fork | що зберігає snapshot; Tag називає один snapshot; fork створює з нього новий Actor | `documented` в upstream; fork з Tag на рівні Substrate не запускали |

#### Reading, not shown live (3.1)

**Snapshots на нашій Platform.** Snapshots ідуть у спільний S3 store, bucket `ate-snapshots`. Команду для переліку об'єктів snapshot тут не записано.

### 3.2 Ті самі об'єкти під kagent Agent

Порівняйте «сирий» Substrate з kagent `Agent` (L2.1, скрипти в `labs/L2.1-trace-revision/`). `Agent` у kagent компілюється в revision, ActorTemplate (в ate-api, не CRD) і golden snapshot; **Session у kagent працює як один Actor**. Три відмінності, які варто сказати вголос:

- Ті самі об'єкти, інший власник: на «сирому» Substrate ActorTemplate пишете ви; kagent компілює його з `Agent` + `Harness`.
- Fidelity: «сирий» Substrate типово використовує MEMORY fidelity; templates і Sessions у kagent — VOLUMES fidelity. Запущені процеси не переживають Suspend; `/data` переживає.
- Fork: на «сирому» Substrate fork Actor робиться з Substrate Tag; fork Session у kagent працює лише з checkpoints VOLUMES fidelity (розділ 4.2). Чи два рівні узгоджуються на вашому кластері.

### 3.3 Actor states, Suspend and fidelity

**Actor lifecycle (fork v1.0.0, сім станів):** proto перелічує `RESUMING`, `RUNNING`, `SUSPENDING`, `SUSPENDED`, `CRASHED`, `DELETING`, `REVERTING`. **Suspend vs Pause** (терміни глосарія курсу): **Suspend** зберігає Actor у snapshot і звільняє його Worker; **Pause** — операція, що робить локальний snapshot на тому самому Worker і **не є станом Actor**. Поведінка, що відповідає «локальному snapshot», — `suspend --mode async` (локальний checkpoint зараз, durable-копія в очікуванні). **Конфлікт, не розв'язаний:** моє попереднє читання fork v1.0.0 не знайшло стану чи RPC Pause (стани вище — весь enum; список RPC не перевірявся повторно), а Pause згадано лише в записах upstream з alpha-періоду (локальні Pause snapshots, записані через `locality`), але не в записі валідації v1.0.0. Тож чи існує окрема команда Pause у v1.0.0; вчіть значення з глосарія, показуйте лише `suspend --mode async` і `--mode sync`, команду `pause` не демонструйте. <!-- pin:evidence -->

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

*Діаграма: стани й операції Actor у fork v1.0.0. Стани `observed`; ребра для `CRASHED` і `REVERTING` `documented` у `docs/concepts/architecture.md` (revert з RUNNING, CRASHED або SUSPENDED з node-local snapshot) і в нотатці часів alpha (`FLOW-ACTOR-LIFECYCLE`), тож деталі ребер у v1.0.0 — `inferred`.* <!-- pin:evidence -->

Факти про операції:

- Нова Session створює свій Actor **suspended**; перше повідомлення його resume.
- `SuspendActor` за замовчуванням лишає snapshot на вузлі worker і вивантажує його у фоні; `--mode=sync` чекає на сховище. `RevertActor` відкидає живий або crashed стан і повертає до останнього durable snapshot.
- **Suspend у kagent відбувається на межі task.** Runtime підтверджує фінальне оновлення task, далі Session lifecycle worker робить suspend Actor і записує snapshot. Це не таймер простою. Session лишається логічно `READY`, поки Actor suspended, а Substrate ingress робить resume на наступне авторизоване повідомлення. Публічних керувань suspend/resume для Session немає (окремі Sandboxes мають явні). Ходи `INPUT_REQUIRED` і `AUTH_REQUIRED` також suspend.
- `config.sessions.idleTtl` (типово `604800s`, сім днів) — це інше: він **видаляє** Sessions без активності tasks. `0s` вимикає.

**Snapshot fidelity**:

| Fidelity | Holds | Notes |
|---|---|---|
| VOLUMES fidelity (`VOLUMES`) | вміст `DurableDir` volumes | найдешевший; resume робить cold-boot контейнерів; пам'ять процесу втрачається |
| ROOTFS fidelity (`ROOTFS`) | VOLUMES + записи в rootfs контейнера з моменту boot |  |
| MEMORY fidelity (`MEMORY`) | ROOTFS + дерево процесів і RAM | типово в Substrate; прив'язаний до template і версії sandbox runtime |

Пишіть і кажіть «MEMORY fidelity» та «VOLUMES fidelity». Просте «memory» зарезервоване за трьома видами пам'яті агента (Session history, Agent memory, Knowledge store, див. `GLOSSARY.md`). Приклади показують дві fidelity (MEMORY і VOLUMES); `ROOTFS` — лише з fork docs.

**Що використовує kagent:** templates і Sessions у kagent використовують snapshots VOLUMES fidelity для suspension. Наслідок: **працюючі процеси не переживають suspend; durable directory переживає.** `/data` — це `DurableDir` (sqlite сесій у `/data/sessions.db`, bootstrap bundle). Проєктуйте агентів так, щоб стан жив у `/data` або в PostgreSQL, а не в пам'яті процесу. (Нотатки часів alpha14 казали "DATA snapshots"; документи v1.0.1 кажуть VOLUMES fidelity.) Об'єкти snapshot потрапляють у спільний S3 store, bucket `ate-snapshots`.

#### Reading, not shown live (3.3)

**Ідея:** агенти здебільшого простоюють. Substrate відображає багато Actors на менше заздалегідь запущених workers: простоюючі Actors suspend, на подію — resume. Цифри — заяви проєкту: "10x+ вища щільність за звичайні контейнери", resume менш ніж за 500 мс, понад 500 активацій за секунду. Сприймайте їх як заяви вендора; ми не міряли.

**Складові** (назви з fork docs; деталі в `research/internals-daily/00-COMPONENT-MAP.md`):

| Part | Role |
|---|---|
| `ate-api-server` | gRPC control plane, стан у PostgreSQL (Actors, ActorTemplates, Tags, Workers) |
| `ate-controller` | узгоджує записи Worker з pods |
| `atelet` | агент вузла; керує checkpoint/restore sandbox runtime |
| `WorkerPool` (`ate.dev/v1`, CRD) | N заздалегідь запущених worker pods одного класу sandbox |
| `SandboxConfig` (CRD, cluster) | версіоновані бінарі/assets sandbox (`gvisor-default`, `microvm`) |
| `atenet` router і egress | ingress до Actors; egress policy та ін'єкція credentials |

**WorkerPools.** Pool вибирає клас sandbox (`gvisor` або `microvm`) і резолвить `SandboxConfig`. Harness у kagent вказує на pool за іменем (`substrate.workerPoolRef`). Pool — ємність платформи, а не властивість Agent; окремий pool потрібен, коли наявні revisions мають лишитись на попередньому runtime.

**Density і oversubscription.** Ємність = workers × ліміти worker, а не Actors. `kubectl ate get workers` показує `ACTORS allocated/capacity`, CPU millicores і memory на worker. Компілятор резолвить `runtimeDefaults.cpu` і `.memory` (типово 1 CPU, 1 GiB, обидва обов'язкові для Substrate) у кожну revision. Oversubscription працює, бо більшість Actors suspended; ламається вона на сплеску одночасно активних Actors, а `request parking` тримає запити, поки Actor відновлюється. Цифри розмірів для вашого навантаження.

## 4. Isolation classes, then sessions, checkpoints and forks (8 хв)

### 4.1 Isolation classes: gVisor vs microVM (theory)

|  | gVisor (`ateworker-gvisor`) | microVM (`ateworker-microvm`) |
|---|---|---|
| Isolation | user-space kernel (`runsc`, Sentry) перехоплює syscalls | Kata guest на Cloud Hypervisor: власне guest kernel |
| Suspend/resume | нативний `runsc` checkpoint/restore | memory-only VM snapshot, restore через `userfaultfd` demand paging |
| `DurableDir` | всередині файлової системи Sentry, зберігається як bundles `fs/` і `rootfs/` | host-каталог через virtio-fs, архівується як tar |
| Min memory | worker не нав'язує | 128 MiB, накладні VMM і `virtiofsd` додатково |
| Host needs | assets gVisor через `SandboxConfig` | KVM (nested на VM-хостах), runtime assets, device plugin |
| kind default | так (`KIND_SANDBOX_CLASS=gvisor`) | `setup-microvm.sh`, потрібен KVM |

Джерело: fork `docs/reference/sandbox-classes.md`, `docs/concepts/architecture.md`; kagent `configuration-and-compilation.md`. Вибір `microvm` у pool не встановлює його передумов. Це компроміс сумісності syscalls і вартості старту проти сили ізоляції; бенчмарків у курсі немає. У kind на ноутбуці чи в Codespace немає KVM, тож microVM поки лишається теорією.

### 4.2 Sessions, checkpoints and forks

Fork з Substrate Tag (3.1) — шар під цим; checkpoint у kagent — це Tag плюс метадані Session.

- **Session** — стан у PostgreSQL: прив'язує **одну prepared revision** і називає один Actor. Це не ресурс Kubernetes. `Session.id` дорівнює публічному A2A context ID.
- Змініть Agent або AgentTemplate — готується **нова** revision; наявні Sessions тримають свою; нові Sessions беруть останню успішну. Це показує L2.2.
- **Checkpoint:** іменована незмінна межа після того, як task досяг термінального стану, підкріплена Substrate `Tag` (скопійований snapshot у незалежному сховищі, спільний S3 store). Створення повертає `FailedPrecondition`, доки snapshot не durable. Tasks `INPUT_REQUIRED`/`AUTH_REQUIRED` не checkpoint-уються.
- **Fork:** нова Session з checkpoint з новими session, context і task ID; історія копіюється до cutoff. Fork-ати можна лише checkpoints VOLUMES fidelity; MEMORY fidelity і ROOTFS fidelity повертають `FAILED_PRECONDITION`. Forks роблять cold-boot.
- Вихідні Sessions можна видалити, а checkpoints лишаться; checkpoint, на який посилається fork, видалити не можна.
- CLI: `kagent agent session create|get|list|delete`, `kagent agent invoke --session ID --task ...`. Інструменти checkpoint доступні через RemoteMCPServer `kagent-api`.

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

*Діаграма: від Agent до fork, `observed` у `persistence-checkpoints-and-forks.md`.*

#### Reading, not shown live (4)

**Додаткове читання, лише цитування.** `Agentic-AI-The-Hard-Way` Michael Levan (https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way, папка `isolated-agent-substrate/`) має лаби на теми, яких немає в прикладах Substrate: `microvm.md` (gVisor vs micro-VM), `multiplexing.md` і `worker-packing.md` (більше Actors, ніж Pods), `cost-comparison.md` (Deployment на агента vs Actor на агента). У репозиторії **немає ліцензії**, тож курс лише посилається і нічого не копіює. Автор каже, що лаби звірено з кодом і **не запускано наскрізно**; ми їх теж не запускали. `multiplexing.md` кладе API key літералом в env templates: цей шаблон не копіюйте. Нотатки: `research/notes/LEVAN-HARD-WAY-DEEP-DIVE-2026-11-27.md`.

**Авторство.** Приклад життєвого циклу Actor (create, resume, suspend, fork) і приклади чисел ємності йдуть за прикладами з книги Christian Posta *Agent Substrate*, https://github.com/solo-io/substrate-book-src (Apache-2.0, коміт `e655c83`). Курс лише посилається на неї і нічого не копіює.

Примітка: README демо alpha14 казав, що upstream-документи суперечать одне одному щодо forks. У v1.0.1 `persistence-checkpoints-and-forks.md` описує forks явно; чи forks **працюють** на вашому кластері.

## 5. ADK agent internals: one turn of an ADK Go agent (25 хв)

**Версія й докази.** Власний ADK Go код курсу (лаби L2.3 і L2.4) використовує ADK Go `v2.9.1`; керований harness `kagent` у kagent v1.0.1 лінкує `v2.6.0`. Кожен пакет, тип і поле нижче прочитано в тегу `v2.9.0` репозиторію `google/adk-go` 2026-12-07; шляхи відносні до цього дерева, а номерів рядків немає, бо вони зсунулись між `v2.6.0` і `v2.9.0`. Що змінили `v2.7+` у цьому розділі: Go `>= 1.26.10`; spans типово йдуть за семантичними конвенціями OpenTelemetry GenAI v2 (`ADK_TELEMETRY_SCHEMA_VERSION_OPT_IN=otel_semconv_1_36` повертає стару схему); один запуск обмежений 500 викликами моделі (`RunConfig.MaxLLMCalls`, env `ADK_MAX_LLM_CALLS`). Імена API тут прочитано в коді. Лаби L2.3 і L2.4, які використовують ті самі виклики (runner, function tool, before-tool guard, session service, LLM node), пройшли на Platform 2026-12-11; блоки коду в цьому розділі — окремі ескізи. Блоки коду — ескізи, їх не компілювали. Пояснення адаптовано з власного курсу ментора (Sources) і переписано англійською; кожне ім'я перевірено на `v2.9.0`.

**Чому саме тут.** Блок 7 у контракті `byo` називає цикл «вашим». Цей блок каже, що саме робить цей цикл за один turn, щоб код L2.3, граф L2.4 і guards Дня 3 читались в одній картині.

### 5.1 The Runner loop and Events (5 хв)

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

*Діаграма: один turn, `observed` у `runner/runner.go`, `runner/run_node.go` та `internal/llminternal/base_flow.go` (v2.9.0).*

| Name | Where (v2.9.0) | What it does |
|---|---|---|
| `runner.New(runner.Config{...})` | `runner/runner.go` | `Config` має `AppName`, `Agent`, `SessionService`; опційно `ArtifactService`, `MemoryService`, `PluginConfig`, `AutoCreateSession`, `Compaction` |
| `(*Runner).Run(ctx, userID, sessionID, msg, cfg, opts...)` | `runner/runner.go` | повертає `iter.Seq2[*session.Event, error]`. Відсутня Session — це помилка, якщо не задано `AutoCreateSession` (`getOrCreateSession`) |
| LLM flow: `Flow.Run`, `runOneStep` | `internal/llminternal/base_flow.go` | один крок = зібрати запит, викликати модель, віддати model event, виконати function calls, віддати function-response event. `Run` повторює кроки, доки останній event не є фінальною відповіддю |
| `Event.IsFinalResponse()` | `session/session.go` | true, коли в event немає function calls, немає function responses і він не partial (або задано `SkipSummarization` чи ID long-running tool) |
| `session.Event` | `session/session.go` | вбудовує `model.LLMResponse`; додає `ID`, `Timestamp`, `InvocationID`, `Author`, `Branch`, `Actions` (`StateDelta`, `ArtifactDelta`, `TransferToAgent`, `SkipSummarization`, ...), `Routes`, `Output`, `RequestedInput`, `NodeInfo` |

```go
r, _ := runner.New(runner.Config{AppName: "app", Agent: root, SessionService: svc})
for ev, err := range r.Run(ctx, userID, sessionID, msg, agent.RunConfig{}) { // msg is a *genai.Content
    if err != nil { break }
    fmt.Println(ev.Author, ev.IsFinalResponse())
}
```

Що пояснити:

- **Event — одиниця всього:** повідомлення користувача, відповідь моделі (текст або function calls), результат tool, зміна state, route графа, запит на людський ввід. Якщо щось сталося в turn, це event у Session.
- **Turn закінчується першою фінальною відповіддю.** Відповідь моделі з function calls не фінальна: flow виконує tools і питає модель знову.
- **Partial events — для екрана.** Зі streaming partial events пересилаються викликачеві, але `AppendEvent` in-memory сервісу повертається, не зберігаючи їх (`session/inmemory.go`). Database-сервіс не перевіряли.
- **A2A executor — викликач `Run`.** `adka2a` відображає A2A context ID на ADK session ID і використовує `A2A_USER_<contextID>` як user ID, якщо виклик не несе імені автентифікованого користувача. Оскільки `Session.id` у kagent дорівнює A2A context ID, **одна Session kagent — це одна ADK Session** у `byo`-агента `inferred`; чи передає kagent ім'я користувача в executor.
- У v2.9.0 корінь `llmagent` проходить через node runtime (`runner/run_node.go`), і кореневий `llmagent` має бути в режимі chat.

### 5.2 Session, State and the session service (5 хв)

`session.Session` має `ID()`, `AppName()`, `UserID()`, `State()`, `Events()` і `LastUpdateTime()`: журнал events плюс State однієї розмови (`session/session.go`). Ключі State мають **scope за префіксом**:

| Key | Scope | Stored? |
|---|---|---|
| `name` (без префікса) | ця Session | так |
| `user:name` (`KeyPrefixUser`) | усі Sessions одного користувача в одному app | так |
| `app:name` (`KeyPrefixApp`) | усі користувачі app | так |
| `temp:name` (`KeyPrefixTemp`) | лише цей invocation | ні: прибирається до збереження event (`trimTempDeltaState`, `session/inmemory.go`) |

Префікси однорівневі й не комбінуються (`session/session.go`).

**Зміна state — це `state_delta` в event.** `Event.Actions.StateDelta` несе зміну. У tool або callback `ctx.State().Set(k, v)` пише в `StateDelta` поточного event і в живий state сесії (`agent/common_context.go`); `llmagent.Config.OutputKey` зберігає відповідь агента під ключем. Session service застосовує delta, коли додає event (`AppendEvent`). Тобто state event-sourced: програйте events — отримаєте state назад.

```go
_ = ctx.State().Set("user:preferred_lang", "uk") // user scope: kept
_ = ctx.State().Set("temp:draft", "...")         // this invocation only
v, err := ctx.State().Get("user:preferred_lang") // session.ErrStateKeyNotExist if absent
```

**Session service вирішує, що виживає.** Інтерфейс (`session/service.go`): `Create`, `Get`, `List`, `Delete`, `AppendEvent`:

| Service | Storage | What survives |
|---|---|---|
| `session.InMemoryService()` | пам'ять процесу | нічого після рестарту; а kagent робить suspend з VOLUMES fidelity, яка губить пам'ять процесу (розділ 3.3) |
| `database.NewSessionService(dialector)` (`session/database/service.go`) | SQL через GORM: таблиці sessions, events, app state, user state | стільки, скільки його база |
| kagent `session.NewService(url)` (`go/adk/pkg/session/local.go:71`) | той самий GORM-сервіс на файлі sqlite; Go runtime відкидає частину драйвера в `sqlite+aiosqlite:////data/sessions.db` | `/data` — це `DurableDir`, тож переживає Suspend; компілятор задає цей URL і для `byo` (розділ 7) |

Дві різні «sessions». **ADK Session** — events плюс State у файлі sqlite Actor. **Session kagent** — стан у PostgreSQL: прив'язує одну prepared revision, називає один Actor і дорівнює A2A context ID (розділ 4.2). Session history — один із трьох видів пам'яті агента в `GLOSSARY.md`.

### 5.3 The model call (3 хв)

- `model.LLM` — це два методи: `Name()` і `GenerateContent(ctx, *LLMRequest, stream bool) iter.Seq2[*LLMResponse, error]` (`model/llm.go`). `LLMRequest` має `Model`, `Contents`, `Config`, `Tools`. Провайдер за цим інтерфейсом, тож його заміна нічого вище не змінює.
- `openaimodel.NewModel(ctx, modelName, &openaimodel.ClientConfig{BaseURL: ..., API: openaimodel.APIChatCompletions})` (`model/openaimodel/openaimodel.go`). Порожні `APIKey` і `BaseURL` беруться з `OPENAI_API_KEY` і `OPENAI_BASE_URL`. Нульове значення `API` — це Responses API; `APIChatCompletions` — для сумісних endpoints.
- **У курсі:** `BaseURL` — це agentgateway (літерал у `Harness.spec.env`), а процес не тримає `APIKey`: процес не тримає ключа провайдера. Його тримає gateway, а virtual key gateway додає egress kagent для Agent, що називає ModelConfig (observed 2026-12-11: без нього HTTP 401). Жоден із ключів не потрапляє в Actor, snapshot чи S3.
- Flow будує `LLMRequest` з instruction, events Session і оголошень tools. Callbacks before/after model (5.5) обгортають саме цей виклик.

### 5.4 Tools, and how a tool call becomes events (5 хв)

`tool.Tool` — це `Name()`, `Description()`, `IsLongRunning()`; `tool.Toolset` повертає tools для контексту (`tool/tool.go`). Три види, які ви використовуєте сьогодні:

| Kind | Constructor (v2.9.0) | Notes |
|---|---|---|
| function tool | `functiontool.New[TArgs, TResults](functiontool.Config{Name, Description}, func(agent.Context, TArgs) (TResults, error))` (`tool/functiontool/function.go`) | тип аргументів — struct або map; JSON-схему виводить сам, якщо не задано `InputSchema` |
| MCP toolset | `mcptoolset.New(mcptoolset.Config{Endpoint: url})` повертає `tool.Toolset` (`tool/mcptoolset/set.go`); передайте в `llmagent.Config.Toolsets` | Streamable HTTP, коли задано `Endpoint`; `Transport` для інших; `RequireConfirmation`; allow-list через `tool.FilterToolset` (`Config.ToolFilter` deprecated) |
| agent as tool | `agenttool.New(subAgent, &agenttool.Config{SkipSummarization: false})` (`tool/agenttool/agent_tool.go`) | під-агент працює у **власному runner і свіжій in-memory session** (розділ 9) |

**Як один виклик tool стає events** (`internal/llminternal/base_flow.go`):

1. Model event містить частини `FunctionCall`; його віддають і зберігають першим.
2. `handleFunctionCalls` виконує кожен виклик. Виклики йдуть паралельно за замовчуванням; якщо в кроці більше одного виклику, їх обгортає зведений span `execute_tool (merged)`.
3. Для кожного виклику `callTool` виконує по черзі: plugin before-tool callbacks, `BeforeToolCallbacks` агента, `tool.Run`, on-tool-error callbacks, якщо була помилка, потім after-tool callbacks. Помилка, яку жоден callback не обробив, стає результатом `{"error": "..."}`, тож модель бачить збій як дані. Від `v2.7` (видно у `v2.9.0`) panic у callback чи tool так само перехоплюється, а callbacks отримують копію аргументів (`cloneArgs`), тож зміна `args` на місці все ще змінює виклик і більше нічого (код `v2.6.0` відрізнявся лише структурою).
4. Результати зливаються в **один function-response event**; зміни state через контекст tool їдуть в його `Actions.StateDelta`.
5. Flow викликає модель знову. Тепер вона бачить виклик і відповідь в історії.
6. Tool, якому потрібна людина (`ctx.RequestConfirmation(hint, payload)` або `RequireConfirmation` на MCP toolset), змушує flow віддати event із запитом підтвердження; клієнт відповідає, і запуск триває.

### 5.5 Callbacks are where guards go (4 хв)

Усі вони — поля `llmagent.Config` (`agent/llmagent/llmagent.go`); кожен callback отримує `agent.Context`:

| Callback | Signature (after `ctx`) | Return |
|---|---|---|
| `BeforeModelCallbacks` | `(*model.LLMRequest) (*model.LLMResponse, error)` | non-nil відповідь або помилка: виклик моделі пропускається, береться вона (cache, block) |
| `AfterModelCallbacks` | `(*model.LLMResponse, error) (*model.LLMResponse, error)` | non-nil: замінює відповідь (redact, лічильник токенів) |
| `BeforeToolCallbacks` | `(tool.Tool, args map[string]any) (map[string]any, error)` | non-nil результат або помилка: tool пропускається, береться результат. Змініть `args` на місці й поверніть `(nil, nil)`, щоб змінити виклик |
| `AfterToolCallbacks` | `(tool.Tool, args, result map[string]any, error) (map[string]any, error)` | non-nil: замінює результат |

Також `OnModelErrorCallbacks`, `OnToolErrorCallbacks`, `BeforeAgentCallbacks`, `AfterAgentCallbacks`. Callbacks виконуються в заданому порядку, доки один не поверне non-nil. **Plugin** (`runner.Config.PluginConfig`) ставить ті самі hooks на весь runner і спрацьовує першим (`base_flow.go`).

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

**Межа callback-guard**: це код усередині вашого образу. Він ловить помилку моделі й дає одне місце для логів і лічильників. Це не авторизація: процес усе одно тримає доступ до tool. Межа, що тримає, — це ідентичність і політика на gateway, тобто День 3.

### 5.6 Where telemetry spans come from (2 хв)

- ADK сам створює spans через глобальний OpenTelemetry tracer (`internal/telemetry/telemetry.go`, ім'я tracer `gcp.vertex.agent`): `invoke_agent <agent>`, `generate_content <model>`, `execute_tool <tool>`, а для графів `invoke_workflow <name>` і `invoke_node <node>` (`internal/telemetry/node_tracing.go`). `AgentNode` не додає обгортку `invoke_node`, бо агент і так створює `invoke_agent` (`workflow/agent_node.go`).
- **Нічого не залишає процес, поки не встановлено tracer provider з exporter.** ADK має helper `telemetry.New(ctx, opts...)` (`telemetry/telemetry.go`). Власний Go runtime kagent викликає свій `go/adk/pkg/telemetry.Init` до першого invocation (`go/adk/cmd/main.go:111`) і передає `Telemetry` та `Flush` у `app.New`; це додає до spans атрибути запиту, як-от ID розмови й task.
- Від `v2.7` схема spans типово йде за семантичними конвенціями GenAI v2; `ADK_TELEMETRY_SCHEMA_VERSION_OPT_IN=otel_semconv_1_36` повертає стару. Чи відрізняються наведені імена spans.
- Вміст повідомлень вимкнено за замовчуванням: kagent ставить змінну capture в ADK у `disabled`, якщо runtime config не просить span capture (`go/adk/pkg/telemetry/tracing.go:20-25`).
- `main.go` з L2.3 у поточному вигляді не викликає жодного з них: його spans створюються й губляться.
- Куди spans потрапляють: OTel Collector у Platform надсилає їх у Langfuse (`http://langfuse.localhost:8080`), обидва встановлено в День 1. У запуску L2.3 2026-12-07 Langfuse показав spans gateway для кожного виклику моделі (`POST /v1/chat/completions`) і жодного span `invoke_agent`, `generate_content` чи `execute_tool` від `byo` image. Читання й оцінювання traces — День 4.

### 5.7 What the Platform gives, and what you own (1 хв)

Для `byo` ADK агента:

| The Platform gives | You own |
|---|---|
| Worker, sandbox gVisor, suspend і resume на межі task, snapshots (Substrate) | цикл: агент, його instruction, tools і sub-agents |
| private A2A front, `/readyz` і TaskStore з `app.New` | клієнт моделі та його `BaseURL` |
| bootstrap bundle і `/config/config.json` | вибір і відкриття session service (URL дано) |
| `session_db_url`, що вказує на sqlite у `/data` | що йде в State і з яким scope |
| egress policy та ін'єкція credentials, тож ключа в процесі немає | callbacks і guards |
| Session kagent, закріплення revision, checkpoints | ініціалізація й експорт telemetry |
| telemetry identity (`kagent.runtime=byo`) | граф, якщо ви його запускаєте; збірка образу та його digest; збіг версії з controller |

Керований harness `kagent` робить ту саму збірку за вас із `ADKConfig` (`go/adk/cmd/main.go`, `go/adk/pkg/runner/adapter.go`: `CreateRunnerConfig`). `byo` — це та сама збірка у ваших руках.

## 6. Harness types and the `byo` contract (12 хв)

| Type | Runtime | Config the compiler emits | Notes |
|---|---|---|---|
| `kagent` | Go (або Python) ADK | `ADKConfig`, memory, compaction, Shared subagents, HITL extension | типовий; `kagent.memory` потребує embedding ModelConfig |
| `codex` | Codex App Server | нативний config, модель OpenAI/Bedrock, MCP, skills | потребує Responses API; approvals вимкнені політикою |
| `claude` | Claude runtime | модель Anthropic/Bedrock/Vertex, MCP, skills |  |
| `byo` | **ваш image** | опційний `ADKConfig` | контракт нижче |

Типові об'єкти від chart kagent: Harnesses `kagent-default`, `codex-default`, `claude-default`, один WorkerPool, `default-model-config`.

**Контракт `byo`**:

1. `workload.image`, закріплений sha256 digest, і непорожній `workload.command`: правила CEL відхиляють усе інше. Усі images платформи digest-pinned.
2. Bootstrap: забрати незмінний bundle через `config.MaterializeFromBootstrap(ctx, "/config")`; прочитати `/config/config.json` (ProtoJSON `ADKConfig`, `runtime` + `agent`). Корінь BYO може не мати моделі; image має реалізувати поля, які використовує.
3. Віддавати private A2A (порт з `runtime.port`, 80) і `/readyz` (8081) лише після того, як A2A слухає: Substrate може зробити snapshot одразу після ready. Go-image отримує все це з `app.New(AppConfig, executor)`.
4. Зберігати tasks через private TaskStore за `runtime.control_plane_url`. Upstream A2A-сервера з in-memory store недостатньо.
5. Поважати egress trust bundle; не перевизначати зарезервовані env runtime. Endpoints мають бути повними DNS-іменами.
6. **Збирайте проти того самого kagent, що й controller.** "Bootstrap requires matching controller and runtime images."

Що ваше: цикл (loop). Що дає платформа: placement, sandboxing, snapshots, TaskStore, маршрутизація Session, telemetry identity (`kagent.runtime=byo`), egress та ін'єкція credentials. Розділ 5.7 перелічує обидві колонки повністю.

#### Reading, not shown live (6)

**Як побудовані harness `claude` і `codex`** (не запускали). Обидва мають той самий фронт, що й кожен harness: приватний A2A server в Actor на порту `80` (readiness на `8081`), tasks через приватний TaskStore, bootstrap bundle і skills на `/data`. За цим фронтом працює рідний runtime, який сам веде цикл і свої tools: Claude runtime (модель Anthropic, Bedrock або Vertex; MCP-сервери по HTTP/SSE) або Codex App Server (модель OpenAI або Bedrock, потрібен Responses API; MCP-сервери по Streamable HTTP; approvals вимкнені політикою). Tools - це MCP-сервери, які runtime викликає сам; виклики моделі й tools виходять через Substrate egress gateway, потім agentgateway (Day 3). Shared subagent працює в тому самому процесі runtime, не через A2A. Саме цей фронт ви пишете самі для `byo`.

## 7. A custom ADK Go agent as `byo`

Розберіть `labs/L2.3-byo-harness-adk-go/main.go`; чотири пронумеровані завдання: (1) bootstrap; (2) ваш loop: `llmagent` + `openaimodel` на gateway; (3) sessions: sqlite у `/data`, якщо задано `session_db_url`, інакше в пам'яті; (4) `app.New` з executor `adka2a`.

Правила: виклики моделі йдуть через agentgateway (агент не тримає ключа; значення env — лише літерали), image digest-pinned, `docker buildx imagetools inspect` дає digest, лаба використовує опублікований image за digest (у Platform немає registry), Agent називає ModelConfig, щоб egress додав virtual key gateway, а збірка компілюється проти checkout kagent `v1.0.1` через директиву `replace` (Go-тегу модуля для `./go` немає). Що показав прогін 2026-12-11 для L2.3: ADK executor з TaskStore kagent, suspend і resume, durable session і gateway egress для BYO image спрацювали. HITL-continuations не запускали.

**Session store, як прочитано в коді.** Компілятор задає `session_db_url` як `sqlite+aiosqlite:////data/sessions.db` і для Harness `byo` (компілятор `byo` викликає той самий `Build`, `go/core/internal/translator/byo/compiler.go:36`). `main.go` лаби відкриває його через `session.NewService` (`go/adk/pkg/session/local.go:71`). Store пережив suspend, а ADK executor і TaskStore kagent узгодились (L2.3, 2026-12-11). `main.go` лаби також не викликає `telemetry.Init` kagent (розділ 5.6), тож spans ADK створюються й губляться.

pi-go (L2.5) — той самий контракт із циклом, який написав хтось інший. На v1.0.1 він став Ready і відповідав, щойно отримав адресу task store, маршрут до моделі (`PI_MODEL`, `PI_BASE_URL`) і EgressPolicy для gateway та controller (pin з 2026-12-15 — `v0.4.8`, не запускали). Чи отримує `byo` runtime MCP tools свого template, не перевіряли.

## 8. ADK Go workflows (proposed module M-W) (25 хв)

Тайминг усередині блоку: вузли, routes, HITL і валідатор 8 хв; 8.1 LLM node і tool node 5; 8.2 чотири шаблони 4; «ще не multi-agent» 2; Demo 2 5; 8.3 куди це йде далі 1.

Пакет `google.golang.org/adk/v2/workflow` запускає **граф** вузлів:

| Node | Constructor | Use |
|---|---|---|
| function | `NewFunctionNode`, `NewEmittingFunctionNode` | звичайний Go-крок; emitting-варіант задає routes або запитує input |
| tool | `NewToolNode`, `NewNamedToolNode` | викликати ADK tool як крок |
| agent | `NewAgentNode` | обгортка агента; `single_turn` посеред графа, `chat` лише одразу після START, **`task` відхиляється** |
| join | `NewJoinNode` | бар'єр над усіма вхідними ребрами; вихід `map[string]any` за іменем попередника |
| parallel worker | `NewParallelWorker` | виконати обгорнутий вузол над slice з обмеженою паралельністю |
| dynamic | `NewDynamicNode` | тіло вирішує в runtime і викликає `workflow.RunNode`; цикли з обмеженою кількістю ітерацій |
| sub-workflow | `NewWorkflowNode` | вкладений граф зі своїм START; передає рівно один термінальний вихід |

Routes: `StringRoute`, `IntRoute`, `BoolRoute`, `MultiRoute`, `Default`. **HITL:** вузол емітить `NewRequestInputEvent` і повертає `ErrNodeInterrupted`; запуск завершується як `input-required`; відповідь відновлює запуск і стає входом наступника. Resume відновлюється з persisted session events, тож in-memory sessions втрачають призупинений запуск при рестарті. Відбитка графа при resume немає: не викочуйте image з іншим графом, поки є призупинені tasks.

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

*Діаграма: граф L2.4. Routing, parallel fan-out, join, HITL.*

**Правила валідатора і правила рев'ю** (тести в L2.4):

| Rule | Enforced by ADK? |
|---|---|
| Два й більше **unconditional** ребер у не-join вузол (fan-in) відхиляються: `ErrUnsupportedFanIn` | так |
| **Unconditional loop** відхиляється: `ErrUnconditionalCycle`; цикли потребують умовного зворотного ребра | так |
| **Task-mode** agent-вузол відхиляється | так |
| Недосяжні вузли, дублі імен, дублі ребер, два default routes | так |
| **Convergent routes:** взаємовиключні routed-гілки, що сходяться в не-join вузол, проходять валідацію ADK (рахуються лише unconditional ребра); дизайн курсу/harness це забороняє, дайте кожній гілці власний термінал | ні: правило рев'ю |
| — | ні: правило рев'ю |
| Умовний routing **у** join: бар'єр чекає на гілку, яка ніколи не спрацює; запуск може виглядати успішним, а наступне пропущене | ні: правило рев'ю |

### 8.1 An LLM node and a tool node (5 хв)

L2.4 частина A має лише вузли-функції Go. Ще два види вузлів роблять граф корисним; обидва з `workflow/` у v2.9.0:

- **LLM node.** Обгорніть `llmagent` через `workflow.NewAgentNode(agent, workflow.NodeConfig{})` (`workflow/agent_node.go`). У графі типовий режим — `single_turn`: один turn моделі, без розмови з користувачем (`llmagent.Config.Mode`, `agent/llmagent/llmagent.go`). Відповідь стає `Output` вузла для наступного; `OutputKey` додатково зберігає її в State. Перелічіть агента в `workflowagent.Config.SubAgents`, як робить upstream `examples/workflow/routing/llm/main.go`. Модель за ним — той самий `openaimodel` на agentgateway (розділ 5.3).
- **Tool node.** `workflow.NewToolNode(tool, cfg)` або `NewNamedToolNode(name, tool, cfg)` (`workflow/tool_node.go`) виконує `tool.Tool`, наприклад function tool з розділу 5.4, як крок. Модель не бере участі; вихід вузла — результат tool. Tool, який не можна запускати напряму, відхиляється при створенні.
- **Бюджети кроків.** `NodeConfig.Timeout` обмежує одну активацію вузла; `NodeConfig.RetryConfig` задає retries (`workflow/config.go`).

Шаблон з upstream-прикладу: **модель позначає, код маршрутизує.** Класифікатор — LLM node — відповідає одним словом; вузол-функція нормалізує його і ставить `Event.Routes`; ребра зі `StringRoute` обирають гілку. Мітці ніколи не довіряють як імені route без цього кроку нормалізації.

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

*Ескіз, не компілювали. LLM node є в L2.4 частині B (`CLASSIFIER=llm`); tool node — дизайн.*

### 8.2 Who decides the next step: four patterns (4 хв)

Граф — це спосіб сказати, хто вирішує, що буде далі. Читайте драбину згори вниз: кожен щабель віддає від вашого коду ще одне рішення.

| Pattern | Who decides the next step | ADK pieces | Where in the labs |
|---|---|---|---|
| **Parallel + join** | код: форма графа | два unconditional ребра, потім `NewJoinNode` | L2.4 частина A |
| **Router** | модель позначає, код маршрутизує | LLM node + emitting function node + ребра `StringRoute` | L2.4 частина B |
| **Iterative refinement loop** | модель оцінює, код обмежує | **умовне** зворотне ребро від рев'юера до автора; лічильник у State і `NodeConfig.Timeout` зупиняють цикл. Unconditional cycle відхиляється (`ErrUnconditionalCycle`) | L2.4 частина B (дизайн) |
| **Human approval** | людина | `NewRequestInputEvent` і `ErrNodeInterrupted` | L2.4 частина A |

Refinement loop — той, де є ризик вартості. Власний `loopagent.Config.MaxIterations` в ADK вважає `0` необмеженим (`agent/workflowagents/loopagent/agent.go`), а sentinel-помилки для вичерпаного циклу в `workflow/errors.go` немає: пишіть власний ліміт і власну помилку.

**Декларативний YAML.** `adk.declarative/v0.2` (`kind: AgentSystem`) — власна специфікація власника; її реалізація — гілка `feat/adk-declarative-workflows` у `dimetron/kagent`, **не** upstream-можливість ADK (`research/notes/ADK-MATERIALS-REVIEW-2026-12-07.uk.md`). У ADK Go немає публічного декларативного loader: власний YAML-loader — `internal` і в стилі chain. День 4 записує граф L2.4 як цей YAML. Сьогодні вчіть Go API.

**Що вважати окремим агентом.** Емпіричне дослідження 2026 року на 443 open-source системах LangGraph з deployment-артефактами показало: 67.3% - це fixed workflow або single-agent застосунки, 40.7% систем із заявами про архітектуру завищують кількість агентів, і лише три системи дають ролі агента власний контейнер (Mastouri et al., arXiv 2612.05071; автори використовують control-based визначення агента, інші визначення дали б інші цифри). Висновок для цього модуля - `inferred`, його немає в статті: граф ADK workflow - це набір кроків, і в L2.4 усі вузли працюють в одному процесі, одній Session і одній межі ізоляції, тож весь граф - це **один** Agent, скільки б `agent`-вузлів у ньому не було. Окремий агент - це власний контекст, ідентичність і межа ізоляції, а на Agent Substrate це власний Actor; Dedicated subagent, який це дав би, у kagent v1.0.1 не реалізований (розділ 9). Для кожного графа, який ви малюєте, питайте: де межа ізоляції?

**Demo 2 — run the graph locally (без кластера, 5 хв):**

| | |
|---|---|
| Command | `cd labs/L2.4-workflow-graph && go test ./... && go run . console` потім введіть `refund for invoice 42`, потім `yes` |
| Expected | тести `ok`; консоль друкує `Approve refund? (policy: ... \ | history: ...) Answer yes or no.` потім `refund issued`. З `no`: `refund declined`. `the app crashed` іде в `bug queue: ...` (`observed locally` 2026-11-15, piped stdin) |
| Timebox | 5 хв |
| Fallback | немає мережі чи Go: показати транскрипт вище з цього файлу та чотири назви тестів у `main_test.go` |

### 8.3 Where this goes next (1 хв)

- **День 3:** workflow, чий tool node викликає MCP-сервер через agentgateway з ідентичністю викликача, guard callback і крок людського схвалення.
- **День 4:** той самий граф як YAML-документ (`adk.declarative/v0.2`) з CEL для routing і guards, запечений у `byo` image, потім цикл, що оцінює traces у Langfuse і пропонує кращий prompt через pull request. Цикл — дизайн до записаного запуску.
- Workflow harness Дня 4 працював на Platform (2026-12-07, 2026-12-10 і 2026-12-11); workflow Дня 3 і цикл оцінювання не запускали. Go API з цього розділу лишається еталоном: YAML компілюється в той самий граф.

## 9. Shared vs Dedicated subagents, and why the managed harness has no graph (5 хв)

У kagent є два різні механізми subagents:

|  | Shared (працює) | Dedicated (відкладено) |
|---|---|---|
| Binding | `AgentTemplate.spec.tools[].subAgent.templateRef` | `agentRef` — закоментовано в коді, відсутнє в served API |
| Runtime | компілюється в **один** runtime під Harness батька; нативний in-process subagent | окремий Agent зі своїм Harness і Session, через A2A |
| Sessions | ділить session store кореневого runner | мав би власні |
| Status | підтримується kagent, Codex і Claude залежно від можливостей | **не реалізовано**; policy-enforced cross-Session delegation також не реалізовано |

**Agent as tool — це третє.** `agenttool.New(agent, cfg)` в ADK запускає обгорнутого агента у **власному runner зі свіжою in-memory session**, засіяною копією State викликача без ключів `_adk`, і повертає останній content event як результат tool. Його events не потрапляють у Session батька і не durable. Це не Shared subagent kagent (ділить session store кореневого runner) і не Dedicated (власний Actor).

**Чому немає графа на managed harness:** harness `kagent` компілює дерево агентів у `ADKConfig` (модель, prompt, tools, Shared subagents) і запускає його циклом під керуванням LLM. У `ADKConfig` немає схеми вузлів/ребер/routes, і v1.0.1 її не компілює. У kagent v1.0.1 взагалі не реалізовано: dedicated agent bindings, policy-enforced cross-Session delegation, checkpoint sharing, multi-replica gateway coordination (`docs/architecture/README.md`).

#### Reading, not shown live (9)

У Go і Python ADK є runtime **remote A2A tool**: надсилає A2A-повідомлення адресованому віддаленому агенту й зберігає child task/context ID, тож батько може продовжити дитину в `input-required`. Це допоміжний засіб runtime, а не делегування платформи.

## 10. Checkpoint (end of the session)

Слухачі відповідають у чаті одним рядком:

1. Який об'єкт тримає `latestSuccessfulRevision` і що тримає Session на старій revision?
2. Чому Actor втрачає пам'ять процесу при suspend, але не `/data`? Назвіть fidelity.
3. Worker повний: чому 503 і що звільняє запит у parking?
4. Назвіть дві частини контракту `byo`, які вимагає CRD, і дві, які ні.
5. Яка помилка валідатора зупиняє fan-in без join?
6. Чому керований harness kagent не може запустити ваш граф?
7. Що завершує цикл усередині одного turn агента ADK і який event несе результат tool?
8. Де стоїть guard на виклик tool і чому це не авторизація?

Лаби до Дня 3: L2.1 (простежити Agent до його Actor) → L2.2 → L2.3 (опублікований image за digest) → L2.4 (workflows, preview; частина A офлайн, частина B — LLM node через gateway) → L2.5 (за бажанням). Усі п'ять запускали на Platform 2026-12-11; refinement loop, tool node і MCP toolset — дизайн.

## Caveats

- **Стан запусків:** лаби Дня 2 запускали один раз, на одній машині (macOS arm64, kind), 2026-12-11. Не запускали: Codespace, Linux, `amd64`.
- **Ємність і fork з Tag:** випадок повного Worker (`ResourceExhausted`, parking, 503) і fork з Tag на рівні Substrate описані в upstream, тут їх не запускали. Числа на кшталт 960 Mi і budget 5 с — приклади.
- **Pause:** термін глосарія проти попереднього читання «Pause у v1.0.0 немає»: не розв'язано.
- **Репозиторії Levan:** без ліцензії; лише цитування.
- **Версія ADK Go:** керований harness kagent v1.0.1 лінкує `v2.6.0`; власний ADK-код курсу використовує `v2.9.1`.
- **Стабільність API:** усі CRD kagent — `v1alpha3` навіть у GA-релізі.
- **Цифри Substrate** (щільність, затримка resume) — заяви проєкту, а не виміри.
- **Ескізи ADK:** ескізи коду ADK у розділах 5 і 8 не компілювали; імена прочитано в коді `v2.9.0`.
- **L2.3 і L2.4 частина B:** function tool, guard, запис state і LLM node — код, і він запускався; MCP toolset, refinement loop і tool node — дизайн.
- **M-W workflows** — preview; `adk.declarative/v0.2` — локальний дизайн, не upstream.
- Місце на диску: збірка images і Go-модулів потребує кількох ГБ.

## Sources

- `docs/adr/0001`, `0008` (з поправками), `0010`, `0017`; `GLOSSARY.md` (розділ Substrate); `research/notes/BOOK-EXAMPLES-DEEP-DIVE-2026-11-27.md`; `research/notes/LEVAN-HARD-WAY-DEEP-DIVE-2026-11-27.md`.
- `solo-io/substrate-book-src` `e655c83` (Apache-2.0): `README.md`, `scripts/lib.sh`, `tests/verify_chapters.py`, `manifests/*`.

- `research/notes/GA-STACK-FACTS-2026-11-15.md`; kagent `v1.0.1` (`558e3d76`): `docs/architecture/{configuration-and-compilation,runtime-and-lifecycle,persistence-checkpoints-and-forks,human-in-the-loop,a2a-subagents,sandboxes}.md`, `go/api/v1alpha3/*`, `go/go.mod`, `go/core/test/byoa2a/main.go`, `go/adk/cmd/main.go`, `helm/kagent/templates/{harnesses,substrate-workerpool}.yaml`.
- Fork `kagent-dev/substrate v1.0.0` (`563df06f`): `docs/concepts/architecture.md`, `docs/reference/{sandbox-classes,kubectl-ate,glossary}.md`, `api/ateapi/v1/ateapi.proto`. <!-- pin:evidence -->
- `google/adk-go` `v2.5.0`: `workflow/validation.go`, `workflow/join_node.go`, `examples/workflow/*`.
- `google/adk-go` `v2.9.0` (прочитано 2026-12-07, розділи 5 і 8): `runner/runner.go`, `runner/run_node.go`, `internal/llminternal/base_flow.go`, `session/{session,service,inmemory}.go`, `session/database/service.go`, `agent/llmagent/llmagent.go`, `agent/common_context.go`, `model/llm.go`, `model/openaimodel/openaimodel.go`, `tool/{tool.go,functiontool/function.go,mcptoolset/set.go,agenttool/agent_tool.go}`, `internal/telemetry/{telemetry,node_tracing}.go`, `telemetry/telemetry.go`, `server/adka2a/v2/metadata.go`, `workflow/{agent_node,tool_node,config}.go`, `agent/workflowagents/loopagent/agent.go`, `examples/workflow/routing/llm/main.go`.
- kagent `v1.0.1` (прочитано 2026-12-07): `go/adk/cmd/main.go`, `go/adk/pkg/{session/local.go,telemetry/tracing.go,app/app.go,runner/adapter.go}`, `go/core/internal/translator/{adkconfig/builder.go,byo/compiler.go}`.
- **Provenance, розділи 5 і 8:** пояснення циклу Runner, state і events, умов зупинки та родин вузлів адаптовано з `prometheus-courses` ментора (приватний репозиторій, українською, ADK v2.8.0; повторне використання попросив власник 2026-12-07). Переписано англійською, кожне ім'я API перевірено на `v2.9.0`.
- `docs/adr/0020-adk-workflows-thread-days-2-to-4.md`; `research/notes/ADK-MATERIALS-REVIEW-2026-12-07.md`.
- Репозиторій: `research/internals-daily/00-COMPONENT-MAP.md` і `components/FLOW-*` (часів alpha, лише для форми), `research/notes/SUBSTRATE-V1-API-2026-10-26.md`, `demos/day2/`, `demos/harness-adk-go-workflow/DESIGN.md`, `modules/custom-harness-pi-go/`, `research/proposals/PROPOSAL-2026-11-04-workflows-and-extensions.md`, `COURSE_INFO_V2.md`.
