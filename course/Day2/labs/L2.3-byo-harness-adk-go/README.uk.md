# L2.3 A `byo` harness in ADK Go: build, digest-pin, deploy

> Переклад з `README.md` (англійська, джерело). Технічні терміни, код, команди, шляхи та імена CRD/полів лишаються англійською.
> — Local deploy (macOS arm64, kind), kagent v1.0.1, fork v1.0.1, agentgateway v1.8.1. Не запускалось: MCP toolset з частини B (дизайн). English: [README.md](README.md). Індекс: [../README.uk.md](../README.uk.md).

## Goal

Написати цикл самому (Go ADK агент), запакувати як image, закріпити digest і запустити як kagent `Harness` з `byo: {}`. Наприкінці ви вмієте сформулювати контракт `byo` і сказати, що дає платформа (`app.New`), а що ваше (цикл).

## The `byo` contract (kagent v1.0.1 `configuration-and-compilation.md`, `go/core/test/byoa2a/main.go`)

| Item | Detail |
|---|---|
| Image | явний `workload.image`, закріплений `@sha256:<64 hex>`; патерн CRD відхиляє теги |
| Command | явний непорожній `workload.command`; `args` опційні |
| Bootstrap | компілятор кладе незмінний bundle у PostgreSQL; runtime забирає його через `KAGENT_BOOTSTRAP_JSON` і пише `/config` (`config.MaterializeFromBootstrap(ctx, "/config")`). Замінює `MaterializeFromEnv` з alpha14 |
| Config format | `/config/config.json` — ProtoJSON `ADKConfig` `{runtime, agent}`; корінь BYO може не мати моделі; image має реалізувати поля, які використовує |
| A2A | private A2A на `runtime.port` (80); Go-image отримує сервер, обгортку TaskStore і `/readyz` від `app.New` |
| TaskStore | tasks створюються й завершуються через `runtime.control_plane_url`; upstream A2A-сервера лише з in-memory store **недостатньо** |
| Version match | "Bootstrap requires matching controller and runtime images": збирайте проти **того самого** kagent, що й controller |
| Egress | endpoints — повні DNS-імена; BYO image не має власного ModelConfig, тож origin gateway дозволяють через `EgressPolicy` |
| Env | `Harness.spec.env` лише літерали; secret-backed env у v1.0.1 немає |

## Files

| File | Purpose |
|---|---|
| `main.go` | агент: bootstrap, `llmagent` над OpenAI-сумісним endpoint, executor `adka2a`, `app.New` |
| `agent.go`, `agent_test.go` | частина B: tool, guard і запис state та їхні офлайн-тести |
| `go.mod`, `go.sum` | `google.golang.org/adk/v2 v2.9.1`, `a2a-go/v2 v2.8.0`, `replace` на checkout kagent v1.0.1 |
| `Dockerfile` | два етапи, обидва base images закріплені digest |
| `build-push.sh` | необов'язково: зібрати й запушити у ваш registry, надрукувати `IMAGE_REF=<PULL_REGISTRY>/...@sha256:...` (крок 3, необов'язковий шлях) |
| `harness-and-agent.yaml` | Harness `adk-go-byo`, Agent `adk-go-byo` (називає `modelConfig: default-model-config`) і `EgressPolicy` для gateway; image навмисно placeholder |
| `apply.sh` | підставляє placeholders, застосовує, чекає Ready; необов'язкові `AGENT_NAME`, `MODEL_NAME` (типово: читається з `default-model-config` Platform), `GATEWAY_URL`, `NS`, `WAIT` |

### Version note

Керований harness kagent v1.0.1 лінкує ADK Go `v2.6.0` і `a2a-go/v2 v2.7.0` (його `go/go.mod`). Код цієї лаби використовує ADK Go `v2.9.1` з Go `1.27.5`, що піднімає `a2a-go/v2` до `v2.8.0` у `go.mod` лаби. Образ, зібраний так, працював з controller v1.0.1 2026-12-11. Рядок `replace go.ate.dev/substrate => github.com/kagent-dev/substrate v1.0.0` повторює власний `go.mod` kagent v1.0.1; не чіпайте його. <!-- pin:evidence -->

## Steps

Працюйте з теки лаби:

```bash
cd course/Day2/labs/L2.3-byo-harness-adk-go
```

### 1. Get the kagent source at the tag you run

```bash
git clone --depth 1 --branch v1.0.1 https://github.com/kagent-dev/kagent "$HOME/src/kagent-v1.0.1"
export KAGENT_SRC="$HOME/src/kagent-v1.0.1"
```

### 2. Read the code, then compile it

Спершу прочитайте `main.go` зверху донизу. Чотири пронумеровані коментарі позначають чотири завдання: bootstrap, **ваш loop**, sessions, `app.New`.

```bash
ln -s "$KAGENT_SRC" ../_kagent          # go.mod: replace github.com/kagent-dev/kagent/go => ../_kagent/go
go build ./... && go vet ./... && go test ./...
```

**Expected:** без помилок від `go build` і `go vet`, а далі

```text
ok  	example.invalid/day2-adk-byo
```

### 3. Get the image and its digest

У Platform немає registry для образів, і ця лаба його не потребує. Використайте образ, який публікує CI репозиторію студента, за digest. Пакет публічний, atelet завантажує його без secret.

```bash
DIGEST="$(docker buildx imagetools inspect ghcr.io/dimetron/agent-platform-course/day2-adk-byo:main --format '{{json .Manifest}}' | sed -n 's/.*"digest": *"\(sha256:[a-f0-9]\{64\}\)".*/\1/p' | head -1)"
export IMAGE_REF="ghcr.io/dimetron/agent-platform-course/day2-adk-byo@$DIGEST"
echo "$IMAGE_REF"
```

**Expected:** `ghcr.io/dimetron/agent-platform-course/day2-adk-byo@sha256:<64 hex>`. Тег `main` лише дає змогу прочитати digest; Harness отримує digest.

**Необов'язково: зберіть образ самі.** `build-push.sh` потребує registry, куди ви можете пушити. Substrate atelet завантажує образ сам, усередині власного pod, через https. Тому `REGISTRY` — ім'я, куди ви пушите зі свого хоста, а `PULL_REGISTRY` — ім'я, з якого завантажує atelet. Ім'я `localhost:...` для atelet не працює, а registry всередині кластера працює лише за ClusterIP його Service. Цей варіант запускався 2026-12-07 (див. [старіший запис прогону]).

```bash
REGISTRY=<registry you push to> PULL_REGISTRY=<name the atelet pulls from> ./build-push.sh
```

Скрипт друкує `IMAGE_REF=<PULL_REGISTRY>/day2-adk-byo@sha256:<64 hex>`; експортуйте його. Він пройшов 2026-12-11 з тимчасовим registry всередині кластера (`registry:2` у власному namespace, push через port-forward як `localhost:30500`, pull за ClusterIP Service): близько 4 хв для `linux/arm64`, образ став Ready і відповідав.

### 4. Declare the Harness and Agent

Спершу спробуйте сирий файл, щоб побачити відмову CRD:

```bash
kubectl apply -n kagent -f harness-and-agent.yaml
```

**Expected:** відхилено, `spec.workload.image: Invalid value: "REPLACE_IMAGE_REF"`. Тепер застосуйте з образом:

```bash
./apply.sh
```

`apply.sh` відмовляється від посилання без `@sha256:`. Він читає `MODEL_NAME` з `default-model-config` Platform.

**Expected:** Agent стає Ready через 24 с після apply (golden Actor стартує, snapshot знято), а скрипт друкує `latestSuccessfulRevision` і `workloadImage`, що дорівнює вашому `IMAGE_REF`.

**Чому Agent називає `modelConfig: default-model-config`.** Образ будує власний клієнт моделі з `OPENAI_BASE_URL` і не має ключа. Gateway відмовляє у виклику без virtual key (HTTP 401, `no API Key found`). Egress kagent додає цей ключ поза sandbox, але лише для Agent, що називає ModelConfig. Тут ModelConfig модель не вибирає.

**Чому `EgressPolicy`.** `byo` Harness не має власного ModelConfig, тож ніщо не дає його runtime доступу до origin gateway. `harness-and-agent.yaml` містить `EgressPolicy` (origin `http://agentgateway-proxy.agentgateway-system.svc.cluster.local`) і `Agent.spec.egressPolicyRefs`; `apply.sh` виводить origin із `GATEWAY_URL`. Без неї виклик моделі падає з `lookup agentgateway-proxy... no such host` (observed 2026-12-07).

### 5. Chat

CLI викликається через обгортку Platform:

```bash
KAGENT=../../../platform/bootstrap/kagent-cli.sh
ID="$($KAGENT agent session create --agent adk-go-byo -n kagent --output-format json | jq -r .session.id)"
$KAGENT agent invoke --session "$ID" --task "Say hello in one sentence." -n kagent
```

**Expected:** Session створено, а агент відповідає одним коротким реченням через gateway. Якщо task закінчується `TASK_STATE_FAILED`, див. Troubleshooting (401).

### 6. Suspend and a durable session

```bash
$KAGENT agent invoke --session "$ID" --task "My name is Ada." -n kagent
kubectl ate get actors -a kagent
$KAGENT agent invoke --session "$ID" --task "What is my name?" -n kagent
```

**Expected:** Actor стає `ACTOR_STATE_SUSPENDED` через 12 с після першої відповіді (це робить controller; публічного керування suspend для Session немає), а друга відповідь — "Your name is Ada." Compiler задає `session_db_url` і для BYO Harness, тож sqlite session store у `/data` переживає suspend. У логу worker pod (`kubectl logs -n kagent <kagent-default-... pod>`) є рядок `durable session store` (observed 2026-12-07); `no session_db_url` означало б in-memory sessions.

## Checkpoint

- `go build`, `go vet` і `go test` проходять.
- `IMAGE_REF` закінчується на `@sha256:` і 64 hex-символи.
- Agent `adk-go-byo` `Ready=True`, а `status.workloadImage` дорівнює вашому digest.
- Чат відповідає через gateway, а "What is my name?" отримує відповідь після suspend.
- Ви можете відповісти: що `app.New` дає автору BYO і чому версії controller та image мають збігатись?

## Part B: tool, guard and state

> Код — `agent.go` у цій теці, на ADK Go `v2.9.1`. `go test ./...` запускає його проти scripted fake model. На Platform tool і guard запущено 2026-12-11. Контекст: [Lecture](../../Lecture.uk.md), розділи 5.2, 5.4 і 5.5.

**Мета.** Розширити агента з частини A трьома речами, які вчить блок 5: tool, один guard у callback `before_tool` і State.

### Що робить код (`agent.go`)

| Piece | Name in the code | ADK Go API |
|---|---|---|
| function tool | `describe_namespace`, canned-дані, без доступу до кластера | `functiontool.New` |
| запис state | ключ `last_namespace`, ставиться всередині tool | `ctx.State().Set` |
| before-tool guard | `blockNamespaces`: відхиляє `kube-system`, `kagent`, `agentgateway-system`, повертаючи map з `error` | `llmagent.BeforeToolCallback` у `llmagent.Config.BeforeToolCallbacks` |
| перемикач | `DEMO_TOOLS=off` дає простого агента з частини A | `newLoop` |

`main.go` будує агента через `newLoop`, тож образ із кроку 3 уже містить tool і guard. `go test ./...` (крок 2) запускає `TestToolRunsAndWritesState`, `TestBeforeToolRejectsBlockedNamespace` і `TestDemoToolsOffGivesPlainAgent`.

### B1. Design, no code: an MCP toolset

Не запускалось. З будь-яким Streamable HTTP MCP-сервером, доступним за **повним DNS-іменем**, зміна була б такою:

```go
mcp, _ := mcptoolset.New(mcptoolset.Config{Endpoint: os.Getenv("MCP_URL")}) // MCP_URL: a literal in Harness.spec.env
// llmagent.Config{..., Toolsets: []tool.Toolset{mcp}}
```

Значення env — лише літерали: жодного токена в `Harness.spec.env`. День 3 ставить цей hop за agentgateway з ідентичністю викликача.

### B2. Guard

Використайте свіжу Session. Попросіть агента описати `default`, потім `kube-system`:

```bash
$KAGENT agent invoke --session "$ID" --task "Describe the namespace default." -n kagent
$KAGENT agent invoke --session "$ID" --task "Describe the namespace kube-system." -n kagent
```

**Expected:** для `default` tool виконується, а відповідь — canned-підсумок (3 pods, all in Ready state). Для `kube-system` tool пропускається, модель отримує `{"error": "namespace ... is blocked by policy ..."}` як відповідь tool і каже, що namespace заблоковано політикою. Формулювання — моделі. Те, що tool виконався, читається з відповіді; рядка логу tool немає.

**Скажіть одним реченням:** guard зупинив модель, а не викликача. Будь-що інше в pod усе ще може робити те, що робить tool. Авторизація — справа gateway (День 3).

### B3. State

`describe_namespace` пише ключ `last_namespace`. Цей ключ ззовні Actor прочитати не можна, тож курс його показати не може. Показати можна, що Session переживає suspend (крок 6): session store — sqlite у `/data`.

### Part B checkpoint

- `go test ./...` проходить; заблокований namespace отримує map з помилкою, дозволений — підсумок.
- Ви можете сказати, чому guard не є авторизацією.
- Ви можете сказати, що ключ `last_namespace` ззовні Actor прочитати не можна.

### Traces

Образ не встановлює експортер OpenTelemetry. У Langfuse видно spans gateway для викликів моделі (service `agentgateway-proxy`, `POST /v1/chat/completions`) і жодного span від цього image (observed 2026-12-11). Agent-runtime spans (`invoke_agent`, `generate_content`) видає керований Harness `kagent`. Додати експортер у власний образ — матеріал Дня 4.

## Troubleshooting

| Symptom | Likely cause |
|---|---|
| `go: ... requires go >= 1.27.5` | оновіть Go; `go.mod` лаби заявляє 1.27.5 |
| `replace ../_kagent/go: no such file` | немає symlink з кроку 2 |
| `buildx` не знаходить контекст `kagent` | запускайте `build-push.sh`, а не голий `docker build`; він передає `--build-context kagent=...` |
| Apply відхилено: патерн image | використано тег або placeholder; використайте digest |
| Apply відхилено: `BYO harnesses must specify workload.command` | відсутній `command` |
| `ImagePullBackOff` або Agent не Ready | atelet не може завантажити це ім'я образу: `localhost:...` це pod atelet, ім'я `*.svc.cluster.local` пробується лише через https; використайте опублікований образ або ClusterIP Service registry; невідповідність архітектури (`PLATFORM=linux/arm64\ | amd64`) |
| Agent не Ready, помилка bootstrap у логах | версії image і controller різні, або origin control-plane не дозволений golden egress |
| `TASK_STATE_FAILED`, у логу Actor `OpenAI API error: 401 Unauthorized` (у логу gateway `no API Key found`) | template Agent не називає ModelConfig, тож virtual key не додається; лишайте `modelConfig: default-model-config`. Лог Actor — у логу worker pod: `kubectl logs -n kagent <kagent-default-... pod>` |
| Виклик моделі падає, у логу worker `lookup agentgateway-proxy... no such host` | немає egress-дозволу на origin gateway: застосуйте `EgressPolicy` і `egressPolicyRefs` із `harness-and-agent.yaml` |
| Виклик моделі падає, інакше | URL gateway |
| `Compatible=False` | image не digest-pinned або не резолвиться |

## What was run

| Step | Result on 2026-12-11 |
|---|---|
| 2 compile | `go build`, `go vet`, `go test` проходять: `ok example.invalid/day2-adk-byo` (scratch-копія, клон kagent v1.0.1) |
| 3 image build | `docker buildx build`, `linux/arm64`, без push, близько 3 хв, 105 MB |
| 4 raw manifest | відхилено: `spec.workload.image: Invalid value: "REPLACE_IMAGE_REF"` |
| 4 `apply.sh` | опублікований образ `...day2-adk-byo@sha256:<64 hex>` (тег `main`), завантажено без secret; Ready через 24 с після apply |
| 5 chat | перший прогін без `modelConfig` впав з 401 (Troubleshooting); з ним "Say hello in one sentence." отримав відповідь |
| B2 tool and guard | `default`: "3 pods, all in Ready state"; `kube-system`: "blocked by policy" |
| 6 suspend | `ACTOR_STATE_SUSPENDED` через 12 с після "My name is Ada."; "What is my name?" дало "Your name is Ada." |
| Langfuse | 26 spans gateway за всі лаби Дня 2; жодного span від цього image |

Не запускалось: MCP toolset (B1), ключ state `last_namespace` (ззовні Actor не читається), spans від цього image (він не встановлює експортер), Codespace, Linux, `amd64`.
