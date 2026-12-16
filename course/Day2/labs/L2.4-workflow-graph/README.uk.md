# L2.4 ADK Go workflow graph: routing + parallel + HITL, run locally

> Переклад з `README.md` (англійська, джерело). Технічні терміни, код, команди, шляхи та імена CRD/полів лишаються англійською.
> — Local deploy (macOS arm64, kind), kagent v1.0.1, fork v1.0.1, agentgateway v1.8.1. English: [README.md](README.md). Індекс: [../README.uk.md](../README.uk.md).
> Не запускали: refinement loop (B2) і tool node (B3); це дизайн, коду немає.
> Частина A не потребує кластера, моделі й мережі під час запуску. Завантаження Go-модулів один раз потребує мережі. ADK Go `v2.9.1`, Go `1.27.5` для коду цієї лаби; керований harness kagent v1.0.1 лінкує ADK Go `v2.6.0`.

> **Preview.** Прийнята в межах фіксованого Дня 2, але позначена як preview: API ADK workflow, правила валідатора і локальний дизайн `adk.declarative/v0.2` ще можуть змінитись. Авторська лаба курсу, незалежна від Platform (без інсталяції, без кластера).

## Goal

Побудувати й запустити малий граф workflow на ADK Go з: routing (`StringRoute`), parallel fan-out і join та кроком human-in-the-loop. Потім зламати граф чотирма способами й прочитати, що каже валідатор.

## Why this is local

Керований harness kagent **не** запускає граф. Він запускає дерево LlmAgent з `ADKConfig`. Щоб розмістити граф на kagent, поставте його як `byo` image (проводка L2.3) або чекайте на harness із підтримкою графів. Декларативний формат `adk.declarative/v0.2` з `demos/harness-adk-go-workflow/` — локальний дизайн, **не** upstream-можливість ADK; ця лаба використовує Go API, що є в `google.golang.org/adk/v2/workflow` від v2.0.0.

## The graph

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

## Steps

### 1. Run

```bash
cd course/Day2/labs/L2.4-workflow-graph
go mod tidy          # go.mod pins google.golang.org/adk/v2 v2.9.1
go vet ./... && go test ./...
go run . console
```

**Expected:** `go test` друкує `ok  example.invalid/day2-workflow` (10 тестів проходять). На запрошенні введіть `refund for invoice 42`, потім відповідайте на питання `yes`. Console друкує запрошення `User ->` і не показує piped-ввід:

```text
User -> 
Agent -> 
Agent -> Approve refund? (policy: refunds under 100 EUR need no manager (request: refund for invoice 42) | history: customer has 0 refunds in 90 days (request: refund for invoice 42)) Answer yes or no.
User -> 
Agent -> refund issued
```

З `no` останній рядок — `refund declined`. З `the app crashed` вивід — `bug queue: the app crashed`; з `hello` — `general queue: hello`. Вихід Join приходить в `approve` як `map[string]any` за іменем попередника (`check_policy`, `check_history`).

### 2. Read the code

| Piece | Code | Rule |
|---|---|---|
| routing | `workflow.NewEmittingFunctionNode` емітить `Event.Routes = []string{...}`; ребро `Route: workflow.StringRoute("REFUND")` | кожна взаємовиключна гілка закінчується **власним** термінальним вузлом |
| parallel | два unconditional ребра `prepare -> check_policy`, `prepare -> check_history` | обидві завжди виконуються |
| join | `workflow.NewJoinNode("gather")` | бар'єр над **усіма** вхідними ребрами; ніколи не routьте в нього умовно |
| HITL | emit `workflow.NewRequestInputEvent(...)` зі свіжим `InterruptID`, повернути `workflow.ErrNodeInterrupted` | відповідь стає входом наступника; для resume потрібні persisted session events |
| host | `workflowagent.New` + `full.NewLauncher()` | launcher дає `console` і web UI |

### 3. Break it: four validator rules

`main_test.go` будує чотири невалідні графи. Прочитайте його, потім спробуйте кожен вручну в `main.go`:

| Mistake | What ADK does | Test |
|---|---|---|
| два unconditional ребра в не-join вузол (`a -> c`, `b -> c`) | відхиляє, `ErrUnsupportedFanIn` ("use a JoinNode to converge branches") | `TestFanInWithoutJoinIsRejected` |
| `a -> b -> a` без route | відхиляє, `ErrUnconditionalCycle`; цикл потребує **умовного** зворотного ребра | `TestUnconditionalLoopIsRejected` |
| agent-вузол з `Mode: ModeTask` | відхиляє; task-агентів використовують як sub-agents chat-координатора або через `RunNode` з function-вузла | `TestTaskModeNodeIsRejected` |
| вузол, недосяжний зі START | відхиляє | `TestUnreachableNodeIsRejected` |

Два правила, які ADK **не** перевіряє (з doc join-вузла, плюс настанови курсу):

1. **Convergent routes.** Взаємовиключні routed-гілки можуть сходитись у не-join вузол і проходити валідацію ADK (перевірка fan-in рахує лише unconditional ребра). Дизайн harness у `demos/harness-adk-go-workflow/` забороняє це для безпеки; тримайте гілки окремо.
2. **Fan-out without gather.** Fan-out, гілки якого ніколи не зустрічаються в join, лишає кілька термінальних виходів. Чи top-level граф тоді падає, чи звітує лише один — не запускали; sub-workflows передають рівно один термінальний вихід (`ErrMultipleOutputs`). Збирайте те, що розгалужуєте.

Умовний routing у join — найгірший: join чекає на попередника, який ніколи не спрацює, і запуск може звітувати успіх із пропущеним наступним (з design note; не запускали).

### 4. Extend (homework)

Додайте умовне ребро `LoopBack` з `approve` до `prepare`, коли відповідь `retry`. Потрібен route на вузлі, що вирішує; тримайте його умовним, інакше валідатор відхилить цикл.

## Checkpoint (Part A)

- `go test ./...` проходить; запуск console надрукував `refund issued` після `yes`.
- Ви можете назвати чотири помилки валідатора і два правила, які маєте перевіряти самі.
- Ви можете сказати, чому цей граф ще не працює на керованому harness kagent.

## Part B: LLM node, цикл і tool node

> LLM node (B1) має код і запускався на Platform. Refinement loop (B2) і tool node (B3) — дизайн, коду немає, не запускали. Контекст: [Lecture](../../Lecture.uk.md), розділи 8.1 і 8.2. Без `CLASSIFIER` працює офлайн-граф частини A.

**Мета.** Замінити keyword `classify` на LLM node, потім прочитати, як два шаблони, яких немає в частині A (router з LLM-міткою, iterative refinement loop), його розширили б.

**Потрібні модель і gateway Platform.** Єдиний крок Дня 2, що їх потребує. `CLASSIFIER=llm` будує `openaimodel` на `OPENAI_BASE_URL` (типово gateway в кластері, `http://agentgateway-proxy.agentgateway-system.svc.cluster.local/v1`, який з ноутбука не резолвиться) з `MODEL_NAME`. З ноутбука використайте port-forward. Від 2026-12-11 gateway відхиляє виклик без virtual key, тому клієнт надсилає virtual key `default` gateway як `OPENAI_API_KEY`.

### B1. Router: LLM node замінює `classify` (код)

Запускайте з `course/Day2/labs/L2.4-workflow-graph`:

```bash
kubectl port-forward -n agentgateway-system svc/agentgateway-proxy 18080:80 &
export MODEL_NAME="$(kubectl get modelconfig default-model-config -n kagent -o jsonpath='{.spec.model}')"
export OPENAI_API_KEY="$(kubectl get secret agentgateway-virtual-keys -n kagent -o jsonpath='{.data.default}' | base64 -d)"
CLASSIFIER=llm OPENAI_BASE_URL=http://localhost:18080/v1 go run . console
```

`OPENAI_API_KEY` тут — це virtual key gateway, а не ключ провайдера. Він відкриває лише gateway; ключ провайдера тримає gateway. Не записуйте його у файл. Коли закінчите, виконайте `unset OPENAI_API_KEY` і зупиніть port-forward (`kill %1`).

З `CLASSIFIER=llm` `classify` — це `single_turn` LLM agent node (`llmagent.ModeSingleTurn`, `workflow.NewAgentNode`), зареєстрований у `workflowagent.Config.SubAgents`. Вузол-функція `route_key` (`normalizeKey`) відображає слово моделі на `REFUND`, `BUG` або `OTHER` і ставить `Event.Routes`. **Відповідь не за сценарієм іде в `OTHER`.** Три ребра `StringRoute` і решта графа — з частини A.

**Очікується** для чотирьох входів, кожен вводиться на запрошенні (другий ввід для refund — відповідь на питання про схвалення):

| Input | Console output |
|---|---|
| `refund for invoice 42`, потім `yes` | `refund issued` |
| `refund for invoice 43`, потім `no` | `refund declined` |
| опис помилки, наприклад `the app crashed` | `BUG` |
| будь-який інший текст, наприклад `what are your opening hours?` | `OTHER` |

Модель — єдина недетермінована частина; неоднозначний ввід може отримати іншу мітку між запусками (2026-12-07 `my invoice page crashed` отримав `BUG`).

**Відмінність від частини A:** з `CLASSIFIER=llm` console друкує мітку (`BUG`, `OTHER`) для цих двох гілок, а не текст черги (`bug queue: ...`, `general queue: ...`), який друкує офлайн-граф. Маршрут читайте з мітки. **Офлайн:** тести `TestLLMGraphIsValid`, `TestLLMClassifierDrivesTheRoute`, `TestLLMClassifierRefundBranch`, `TestLLMClassifierOffScriptFallsToOther` і `TestNormalizeKey` проходять з fake `model.LLM`.

### B2. Iterative refinement loop на гілці bug (дизайн, без коду)

Замініть `handle_bug` циклом: `draft_reply` (LLM node), потім `review` (LLM node або функція). Якщо `review` каже `REVISE`, **умовне** зворотне ребро повертає до `draft_reply`; на `DONE` або коли лічильник дійшов до 3, другий route веде в `bug_done`, власний термінал.

```go
// review emits Routes = []string{"REVISE"} or {"DONE"}; a counter in State bounds the loop
edges = append(edges,
    workflow.Edge{From: review, To: draft, Route: workflow.StringRoute("REVISE")},
    workflow.Edge{From: review, To: bugDone, Route: workflow.StringRoute("DONE")})
```

Ліміт ваш: рахуйте ітерації в State (`ctx.State()`), віддавайте `DONE` на 3, задайте `NodeConfig.Timeout` на LLM-вузлах. У ADK немає sentinel-помилки для вичерпаного циклу. Від ADK v2.7 запуск ще й обмежений 500 викликами моделі (`RunConfig.MaxLLMCalls`, `ADK_MAX_LLM_CALLS`); не покладайтеся на це як на свій ліміт. **Дизайн, не запускали:** валідатор приймає граф, бо зворотне ребро умовне; безумовне відхиляється з `ErrUnconditionalCycle` (частина A, крок 3).

### B3. Необов'язково: tool node (дизайн, без коду)

```go
lookup, _ := functiontool.New(functiontool.Config{Name: "lookup_invoice", Description: "Look up an invoice"}, lookupInvoice)
lookupNode, _ := workflow.NewNamedToolNode("lookup_invoice", lookup, workflow.NodeConfig{})
```

**Дизайн, не запускали:** вузол виконується без виклику моделі; його вихід — результат tool і стає входом `prepare`.

### Part B checkpoint

- `go test ./...` проходить; з `CLASSIFIER=llm` чотири входи вище дають `refund issued`, `refund declined`, `BUG` і `OTHER`, а відповідь не за сценарієм іде в `OTHER`.
- Ви можете сказати, чому мітку нормалізують у коді, перш ніж вона стає route.
- Ви можете сказати, у котрому з чотирьох шаблонів вирішує код, модель чи людина.

## Troubleshooting

| Symptom | Cause |
|---|---|
| `go: ... requires go >= 1.27.5` | старий toolchain |
| console показує web URL або виходить | використовуйте `go run . console`; є інші режими launcher |
| текст запрошення з'являється двічі | console друкує запит і pending-стан; очікувано |
| `ErrDuplicateNodeName` | імена вузлів мають бути унікальні; ім'я agent-вузла — ім'я агента |
| `AGENT_ERROR: openai: call failed: OpenAI API error: 401 Unauthorized` (частина B) | gateway не отримав virtual key: `OPENAI_API_KEY` не задано virtual key `default` gateway |
| після HITL запуск починається знову | console launcher тримає стан сесії в пам'яті; перезапуск губить призупинений запуск |

## What was run

Запущено 2026-12-11 ([запис]).

| Part | What was run | Result |
|---|---|---|
| A | `go test`, потім console з `refund for invoice 42` і `yes`, і з `the app crashed` | 10 тестів проходять; `refund issued`; `bug queue: the app crashed` |
| B1 | `CLASSIFIER=llm` через port-forward до gateway Platform, без virtual key | `AGENT_ERROR: ... 401 Unauthorized` |
| B1 | те саме з virtual key `default` як `OPENAI_API_KEY` | `refund issued`, `refund declined`, `BUG`, `OTHER` для чотирьох входів |

Не запускали: B2 (refinement loop) і B3 (tool node); convergent routes і fan-out без gather на top-level; console у Codespace чи на Linux.
