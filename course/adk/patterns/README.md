# 3 · Каталог патернів ADK 2.x — запускні приклади на Go

> English: [README.en.md](README.en.md).

Шістнадцять патернів агентних систем з
[каталогу ADK 2.x](../adk-2x-pattern-catalog.uk.html) плюс два
додатки. Кожен патерн — окрема тека з власним `main.go`, тестом і `README.md`.
Усі приклади запускаються **без ключа й без мережі**, і кожен можна
перемкнути на реальну модель прапорцем `-live`.

## Швидкий старт

```bash
cd course/adk/patterns/b4_conditional_route
go run .                      # сценарне демо, офлайн
go run . -input "..."         # власний вхід
go run . -live                # модель Platform через gateway (MODEL_NAME, OPENAI_BASE_URL, OPENAI_API_KEY)
go run . console              # інтерактивно (офлайн-«мозок» відповідає на будь-який ввід)
go run . web api webui        # ADK Web UI на http://localhost:8080/ui/
```

З теки каталогу (власний `Taskfile.yml`):

```bash
task list                                  # перелік тек
task run P=b4_conditional_route            # один патерн
task run P=e1_human_in_the_loop ARGS=console
task all                                   # усі демо поспіль
task test                                  # тести, race detector, офлайн
task cover                                 # гейт 85% на кожен пакет
task verify                                # fmt + vet + test + cover
```

Тека є окремим Go-модулем (`go.mod` поруч), зібраним на ADK Go `v2.9.1` і Go `1.27.5`, як і решта коду курсу.

### Режим `-live`: модель Platform через gateway

`-live` будує клієнт для agentgateway вашої Platform. З ноутбука gateway видно через port-forward,
а пускає він лише з virtual key:

```bash
kubectl port-forward -n agentgateway-system svc/agentgateway-proxy 18080:80 &
export OPENAI_BASE_URL=http://localhost:18080/v1
export MODEL_NAME="$(kubectl get modelconfig default-model-config -n kagent -o jsonpath='{.spec.model}')"
export OPENAI_API_KEY="$(kubectl get secret agentgateway-virtual-keys -n kagent -o jsonpath='{.data.default}' | base64 -d)"
go run ./b4_conditional_route -live
```

Це virtual key gateway, а не ключ провайдера: він відкриває лише gateway. Не записуйте його у файл;
після роботи виконайте `unset OPENAI_API_KEY` і зупиніть port-forward. Без ключа gateway відповідає
`401 Unauthorized`.

## Каталог

Відсортовано за віссю «хто вирішує наступний крок»: що нижче в таблиці
категорій C, то більше викликів моделі йде на рішення, а не на роботу.
Правило руху одне: беріть патерн правіше лише тоді, коли лівий **виміряно**
не впорався.

| # | Патерн | Хто вирішує | Тека | Ключові примітиви Go |
|---|---|---|---|---|
| A1 | Single Agent | модель | [a1_single_agent](a1_single_agent/) | `llmagent.New`, `functiontool.New` |
| A2 | ReAct | модель | [a2_react](a2_react/) | `NewDynamicNode` + `RunNode`, кап кроків |
| B1 | Sequential Pipeline | код | [b1_sequential_pipeline](b1_sequential_pipeline/) | `workflow.Chain`, `NewAgentNode` |
| B2 | Parallel Fan-Out / Gather | код | [b2_fan_out_gather](b2_fan_out_gather/) | `AddFanOut`, `AddFanIn`, `NewJoinNode` |
| B3 | Loop | код | [b3_loop](b3_loop/) | маршрут на зворотному ребрі, `ErrUnconditionalCycle` |
| B4 | Conditional Route | код | [b4_conditional_route](b4_conditional_route/) | `AddRoutes`, `ev.Routes`, `Default` |
| B5 | Custom Logic | код | [b5_custom_logic](b5_custom_logic/) | `NewDynamicNode`, `RunNode`, `WithRunID` |
| C1 | Coordinator / Dispatcher | модель | [c1_coordinator](c1_coordinator/) | `SubAgents` + `ModeSingleTurn` |
| C2 | Hierarchical Decomposition | модель | [c2_hierarchical_decomposition](c2_hierarchical_decomposition/) | `agenttool.New` у два рівні |
| C3 | Swarm | модель | [c3_swarm](c3_swarm/) | примітива немає: `NewDynamicNode` + «дошка» |
| C4 | Routed Agent | код | [c4_routed_agent](c4_routed_agent/) | у Go відсутній: власний роутер + failover |
| D1 | Review and Critique | код | [d1_review_critique](d1_review_critique/) | генератор → критик → `BoolRoute` |
| D2 | Iterative Refinement | код | [d2_iterative_refinement](d2_iterative_refinement/) | цикл, детермінований перевіряч, найкращий ≠ останній |
| E1 | Human-in-the-Loop | людина | [e1_human_in_the_loop](e1_human_in_the_loop/) | `ResumeOrRequestInput`, `RerunOnResume` |
| E2 | Tool Confirmation Gate | людина | [e2_tool_confirmation_gate](e2_tool_confirmation_gate/) | `RequireConfirmationProvider` |
| E3 | Ambient Agent | код | [e3_ambient_agent](e3_ambient_agent/) | черга подій, сесія на подію |
| X | Function Graph (без LLM) | код | [x_function_graph](x_function_graph/) | лише `NewFunctionNode`: ланцюг, віяло, маршрут, цикл |
| X | Guards (анти-патерни) | валідатор | [x_guards](x_guards/) | помилки збирання графа, які Go ловить сам |

## Як це влаштовано

```
course/adk/patterns/
├── internal/kit/          спільний харнес (не патерн)
│   ├── brain.go           офлайн-модель: Brain вирішує відповідь за станом запиту
│   ├── run.go             kit.Run — прогін у пам'яті, слід подій, відповіді на HITL-паузи
│   └── main.go            kit.Main — прапорці -live / -input і передача решти в ADK launcher
└── <патерн>/
    ├── main.go            var spec = kit.Spec{…}; func build(kit.Models) (agent.Agent, error)
    ├── main_test.go       табличні тести, офлайн
    └── README.md          схема, запуск, примітиви, коли брати / не брати
```

**Чому офлайн-модель — це правила, а не записаний сценарій.** Демо запускають
і в `console`, де вхід — будь-що. `kit.Brain` дивиться на запит (текст
користувача, які інструменти вже повернули результат) і вирішує відповідь.
Тому той самий агент відповідає на довільний ввід детерміновано й без ключа.
У режимі `-live` `Brain` не використовується: агента веде його `Instruction`.

**Легенда сліду:** `👤` вхід, `🤖` текст моделі, `🔧` виклик інструмента,
`📦` результат інструмента, `⚙️` вихід вузла графа, `🔀` маршрут,
`🙋` пауза на людину, `⏸` запуск припарковано.

## Перевірка

```bash
task test      # go test -race ./... — офлайн, без ключа
task cover     # покриття тестами на кожен пакет
```

Ті самі команди без `task`, з цієї теки:

```bash
go test -race ./...
go test -cover ./...
```

## Суміжне

- [adk-2x-pattern-catalog.uk.html](../adk-2x-pattern-catalog.uk.html) — теорія: вісь, дерево рішень, анти-патерни
- [adk-go-workflows.html](../adk-go-workflows.html) — API графів
- [L2.4](../../Day2/labs/L2.4-workflow-graph/README.uk.md) — лабораторна Дня 2: граф workflow з маршрутизацією, паралельними гілками і кроком людини

Станом на 09/2026 · `google.golang.org/adk/v2 v2.5.0` · Go 1.27.1
