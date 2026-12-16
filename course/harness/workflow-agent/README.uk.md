# workflow-agent: декларативний workflow як `byo` harness на стандартному kagent

> Переклад з `README.md` (англійська, джерело). Технічні терміни, код, команди, шляхи та імена CRD/полів лишаються англійською.
> — kagent v1.0.1, ADK Go v2.9.0, agentgateway v1.8.1. English: [README.md](README.md).
> Що запускалось (розділ 9): збірка image, push, `byo` Harness і Agent (`Ready=True`), Session, три ходи чату через gateway, spans у Langfuse, suspend і resume та валідатор при старті. Усе це на локальному registry лабораторії (розділ 6), а не на registry, який надає Platform. **Не запускалось:** human-in-the-loop через kagent UI, кластер з нуля, Linux, `amd64`, канал ConfigMap (c), сам `apply.sh` (маніфест відрендерено через `sed` з префіксом `wf-`) та інші приклади.

## 1. Що це

Універсальний image, який запускає один документ `adk.declarative/v0.2` **AgentSystem** (YAML: агенти, вузли графа, CEL-маршрути, callbacks) як kagent `Harness` з `byo: {}`. В image немає Go-коду, специфічного для workflow. Ви даєте документ, kagent дає модель, A2A-сервер і сховище сесій, так само як у [L2.3](../../Day2/labs/L2.3-byo-harness-adk-go/README.md).

Це версія курсу для гілки `feat/adk-declarative-workflows` (`dimetron/kagent`, коміт `5e0ffea3`, Apache-2.0): рушій це `go/adk/pkg/declarative` цієї гілки (vendored); runtime це `go/adk/examples/declarative/main.go` цієї гілки, змінений так, що йому **не потрібні ні зміни CRD, ні пропатчений controller**. Компілюється проти `kagent/go` за тегом v1.0.1.

|  | Гілка | Цей harness на стандартному kagent v1.0.1 |
|---|---|---|
| Як документ потрапляє в контейнер | ConfigMap, `AgentTemplate.spec.workflowFrom`, controller валідує і доставляє як `agent.workflow` | шлях у env, inline env, ConfigMap через `systemPromptFrom` або вбудований в image (розділ 3) |
| Валідація | при reconcile: некоректний документ ставить `Compatible=False` | **при старті pod**: процес завершується з повідомленням валідатора; читайте лог pod |
| Prompt sources `instruction_from` | `config_map` вбудовує controller; `secret` і `env` обробляються | **лише `env: NAME`** (літерал з `Harness.spec.env`). `config_map` і `secret` відхиляються при завантаженні з `must be resolved by the kagent controller` |
| Документ у provenance ревізії | так, з його SHA-256 | ні. Документ ідентифікує digest вбудованого image; для інших каналів задайте `WORKFLOW_DOCUMENT_SHA256` |
| Мітки автора вузла в chat UI | так (`AuthorMetadataKey`, PR #3675) | ні: у kagent v1.0.1 такої metadata немає; відповіді йдуть окремими artifacts |
| Інструмент `bash` | зареєстрований | лише з `WORKFLOW_ENABLE_BASH=true` |
| Потрібно | controller, CRD та image форку | стандартні controller і CRD v1.0.1 |

## 2. Формат документа в одній таблиці

Авторитетний опис: [`docs/architecture/workflow-agents.md`](https://github.com/dimetron/kagent/blob/5e0ffea3a901ba0325a8c47525772e5237b6d24f/docs/architecture/workflow-agents.md) на закріпленому коміті. Валідатор це vendored `internal/declarative/validate.go`; невідомі ключі є помилками.

| Частина | Що ви пишете | Примітки |
|---|---|---|
| Envelope | `apiVersion: adk.declarative/v0.2`, `kind: AgentSystem`, `agents:` | перший агент є root |
| Класи агентів | `Workflow`, `LlmAgent`, `SequentialAgent`, `ParallelAgent`, `LoopAgent` | `LlmAgent` вимагає `model` та `instruction` |
| Вузли Workflow | `function`, `cel`, `tool`, `llm`, `agent`, `join`, `workflow`, `parallel_worker`, `dynamic`, `hitl` | `function`, `dynamic` потребують Go, зареєстрованого в image: цей harness **не реєструє жодного**, тож документи тут використовують `cel`, `llm`, `agent`, `join`, `tool` (harness tools, MCP) |
| Edges | `edges: [{from, to, route?}]`, `START`, `DEFAULT` | взаємовиключні routes не мають сходитись на вузлі, що не є join |
| CEL | вузли `cel`: `vars`, `routes` (перший збіг виграє), `output`, `state_delta`; `retry.when`; callbacks `before_model`/`after_model`/`before_tool`/`after_tool` як `when` + `reject`/`accept` | типи перевіряються і вартість обмежується при завантаженні |
| `model:` | будь-яка мітка, наприклад `reviewer` | перетворюється на модель Agent (розділ 4); `stub` це офлайн-модель |
| Tools | harness tools `read_file`, `write_file`, `list_files` (і `bash`, якщо ввімкнено); `mcp_servers` з Streamable HTTP URL | — |

## 3. Як документ потрапляє всередину (докази)

Що може нести `byo` Harness у kagent v1.0.1:

| Факт | Де |
|---|---|
| `Harness.spec` має рівно `kagent`/`codex`/`claude`/`byo`, `workload` (image, command, args), `env`, `substrate`. **Немає volumes, немає монтування ConfigMap, немає `envFrom`.** | `go/api/v1alpha3/harness_types.go:132-163` |
| `env` це список літералів `name`/`value`, не більше 100; env з Secret "відкладено" | `harness_types.go:154-157`, `runtime_types.go:8-20` |
| Actor має не більше **32** змінних середовища, кожне значення не більше **32 768** символів (перевіряє kagent; сам controller додає близько 9) | `go/core/internal/substrate/actor_template.go:34,100-101,257-258`; `docs/architecture/telemetry.md:160` |
| Єдині volumes actor: `data`, `egress-trust`, `actor-identity` | `actor_template.go:122-126` |
| `AgentTemplate.systemPromptFrom` (ключ ConfigMap у тому ж namespace) резолвиться при reconcile і потрапляє **дослівно** в `ADKAgentConfig.instruction`, якщо `promptTemplate` не задано | `go/core/internal/translator/template.go:29-43`, `compiler.go:292-296`, `adkconfig/builder.go:115` |
| Цей config їде в bootstrap bundle (config разом з agent card: 256 KiB), а не в env | `docs/architecture/configuration-and-compilation.md` "Configuration delivery" |

Отже змонтований файл (дизайн гілки) на стандартному v1.0.1 неможливий. Harness читає документ з першого з наявних джерел (`cmd/workflow-agent/document.go`, з тестами):

| # | Канал | Як | Розмір | Для чого |
|---|---|---|---|---|
| a | шлях до файлу в image: env `WORKFLOW_DOCUMENT=/etc/workflow/examples/<file>.yaml` | image містить усі файли з `examples/` | image | вибір серед вбудованих прикладів без перезбірки |
| b | env `WORKFLOW_DOCUMENT_YAML` | документ inline в `Harness.spec.env` | — | крихітний документ |
| c | AgentTemplate `systemPromptFrom` (або `systemPrompt`) | agent instruction містить документ; береться, якщо містить `adk.declarative/` | bundle 256 KiB | **шлях через ConfigMap**: `manifests/agent-from-configmap.yaml`, `DOCUMENT_FILE=... ./apply.sh` |
| d | вбудований в image під час збірки | `--build-arg WORKFLOW_DOCUMENT=<path>`, копіюється в `/etc/workflow/agent-system.yaml` | image | типовий варіант і шлях Day 4: digest ідентифікує документ |

Порядок, перший збіг виграє: `WORKFLOW_DOCUMENT` (файл має існувати), `WORKFLOW_DOCUMENT_YAML`, документ в instruction, вбудований файл. Прозова instruction на кшталт "You are a concise assistant." ігнорується. На кластері не запускалось: твердження, що instruction приходить дослівно, є `observed` лише в коді.

## 4. Моделі та ключі

Кожна мітка `model:` у документі перетворюється на модель `modelConfig` Agent у доставленому config (`default-model-config` у маніфестах, ModelConfig Platform, що йде через gateway): мітка це ім'я, модель обирає Platform. Так робить runtime гілки. Base URL у ModelConfig це agentgateway, тож pod **не має ключа провайдера**, і його немає ні в image, ні в `Harness.spec.env`. Без `modelConfig` в Agent мітки стають іменами моделей OpenAI-сумісної кінцевої точки `OPENAI_BASE_URL` (повне DNS-ім'я, без ключа); якщо змінна не задана, старт завершується помилкою замість виклику api.openai.com. `WORKFLOW_STUB_MODEL=true` відповідає на кожен виклик офлайн-заглушкою.

## 5. Файли

```text
course/harness/workflow-agent/
  go.mod  go.sum            ADK Go v2.9.0, a2a-go v2.8.0; replace kagent/go => ./_kagent/go (v1.0.1 checkout, git-ignored)
  cmd/workflow-agent/       main.go (wiring), document.go (channels), registry.go (models, tools), *_test.go
  internal/declarative/     the vendored engine and its tests (Apache-2.0, see CHANGES.md)
  examples/                 llm-router.yaml, writer-critics.yaml, anti/*.yaml (rejected on purpose)
  manifests/                harness-and-agent.yaml (baked document), agent-from-configmap.yaml (ConfigMap)
  Dockerfile  build-push.sh  apply.sh
  LICENSE  NOTICE  CHANGES.md  README.md  README.uk.md
```

## 6. Збірка і deploy (observed 2026-12-07, kind platform, macOS arm64)

Потрібні Platform з Day 1, Docker з buildx і **registry, з якого Substrate atelet може завантажувати image**. У Platform його немає, а `localhost:5001` (припущення L2.3) як ім'я image на ній **не працює**. Чому і що запускалось:

- Atelet завантажує image сам (go-containerregistry всередині pod atelet, а не containerd вузла). `localhost` там це pod atelet. Перша спроба, `localhost:30500/...`: `Get "https://localhost:30500/v2/": dial tcp [::1]:30500: connect: connection refused; Get "http://localhost:30500/v2/": ... connection refused`.
- Atelet переходить на звичайний http лише для `localhost` і адрес RFC 1918. `registry.lab-registry.svc.cluster.local:5000` дає `http: server gave HTTP response to HTTPS client`; те саме ім'я без порту висить близько 30 с на порту 443 і падає. **ClusterIP** Service (`10.96.43.37`, RFC 1918) працює.
- kagent приймає будь-яке посилання за шаблоном `^[^[:space:]@]+@sha256:[a-f0-9]{64}$`, тож форма з ClusterIP валідна.

Підхід, що запускався (нічого з належного Platform не змінено): registry `registry:2`, зафіксований за digest (`sha256:a3d8aaa6...`, прочитаний через `docker buildx imagetools inspect`), у власному namespace `lab-registry`, один Deployment (emptyDir) і NodePort Service `80 -> 5000`, `nodePort: 30500`, плюс фіктивний порт `443 -> 5000`, щоб https-проба atelet одразу отримувала відмову, а не висіла. Хост робить push через `kubectl port-forward svc/registry 30500:80 -n lab-registry` на `localhost:30500`; atelet завантажує `10.96.43.37/workflow-agent@sha256:...`. Digest однаковий під обома іменами.

```bash
git clone --depth 1 --branch v1.0.1 https://github.com/kagent-dev/kagent "$HOME/src/kagent-v1.0.1"
export KAGENT_SRC="$HOME/src/kagent-v1.0.1"
cd course/harness/workflow-agent
# registry reachable from the host (push) and from the atelet (pull); see the list above
REGISTRY=localhost:30500 PULL_REGISTRY=<registry Service ClusterIP> ./build-push.sh   # prints IMAGE_REF=<ClusterIP>/workflow-agent@sha256:...
export IMAGE_REF=<ClusterIP>/workflow-agent@sha256:<64 hex>
./apply.sh                                       # Harness + Agent "workflow-agent"; waits for Ready
```

Без `PULL_REGISTRY` скрипт друкує ім'я для push (`REGISTRY`), як раніше. Інший вбудований документ без перезбірки: розкоментуйте `WORKFLOW_DOCUMENT` у `manifests/harness-and-agent.yaml`. Документ із ConfigMap (**не запускалось**):

```bash
DOCUMENT_FILE=examples/writer-critics.yaml ./apply.sh      # Agent "workflow-agent-cm"
```

Перевірте, який документ завантажив pod: у стартовому логу є `workflow document source=... sha256=...`; stdout actor лежить у логу worker pod (`kubectl logs -n kagent <worker pod>`, `kubectl ate logs actor` працює лише поки actor запущений).

## 7. Чат (потрібен gateway з Day 1; observed 2026-12-07)

```bash
kubectl port-forward svc/kagent-controller -n kagent 18083:8083 &
kagent --api-url http://localhost:18083 --gateway-url http://localhost:18083 -n kagent agent session create --agent workflow-agent --output-format json
kagent --api-url ... --gateway-url ... -n kagent agent invoke --session <ID> --task "Why is the sky blue?"
```

Спостерігалось для `llm-router` (три повідомлення з датасету L4.6, одна сесія): кожна відповідь має два рядки, мітка класифікатора (`question`, `exclamation`, `statement`), потім відповідь обробника. Виклик моделі йде через agentgateway (`gpt-oss:120b`).

## 8. Зламайте навмисно (observed 2026-12-07)

Доставте один із `examples/anti/*.yaml` (`WORKFLOW_DOCUMENT=/etc/workflow/examples/anti/converging_routes.yaml` у `Harness.spec.env`): Agent ніколи не стає `Ready` (`rebuilding after golden failure`; Harness і Agent API-сервер приймає), а лог worker pod містить помилку старту. **Повідомлення не про топологію.** Усі чотири anti-документи використовують вузли `function`, а цей image не реєструє жодної Go-функції, тому валідатор зупиняється раніше:

```text
load workflow document (file /etc/workflow/examples/anti/converging_routes.yaml): invalid AgentSystem document:
  agents[0].nodes[0].function: function "classify" is not registered
  agents[0].nodes[1].function: function "bug_handler" is not registered
  ...
```

`non-JoinNode fan-in` та інші повідомлення про топологію з'являються лише в офлайн-тестах, які реєструють порожні функції (`cmd/workflow-agent/anti_test.go`). Щоб побачити повідомлення про топологію в кластері, напишіть anti-документ на вузлах `cel` і `llm`. `fan_out_without_gather` відхиляється на першому ході, а не при старті (лише офлайн-тест).

## 9. Офлайн-тести та докази

```bash
cd course/harness/workflow-agent
ln -s "$KAGENT_SRC" _kagent                      # once; go.mod replaces kagent/go with it
go build ./... && go vet ./... && go test ./...
```

Мережа і ключ не потрібні: модель це скриптована заглушка. Тести: vendored тести рушія; кожен приклад завантажується і виконує один хід зі скриптованою моделлю з перевіркою **обраного маршруту** (`llm-router`: чотири відповіді класифікатора, три обробники і off-script `DEFAULT`; `writer-critics`: публікація при схваленні, зупинка на ході 5); чотири anti-pattern документи відхиляються; чотири канали доставки та їхній порядок; закріплення digest; prompt sources, які розв'язав би controller; model resolver; kagent executor, що стрімить artifacts.

| Твердження | Мітка | Деталі |
|---|---|---|
| Збирається, проходить vet і всі тести: пакети kagent v1.0.1 + ADK Go v2.9.0 (типово) | `observed locally` | go1.27.4 darwin/arm64, 2026-12-07; потрібен `a2a-go v2.8.0`. Власний `adk/pkg/agent.CreateLLM` kagent **не** компілюється на ADK v2.9.0 (його типи моделей не мають `Capabilities()`), тому harness створює модель через `openaimodel` з ADK (CHANGES.md, пункт 10): лише OpenAI-сумісний ModelConfig |
| Те саме, ADK Go v2.6.0 (запасний варіант, `-tags adk_v26`) | `observed locally` | проходить; без тегу падає `adk29.go:12:44: undefined: adkmodel.Capabilities` |
| Збирається, проходить vet і всі тести: kagent `main` (`ef26b1d`, 2026-12-04) + ADK Go v2.9.0 | `observed locally` | без тегу; `replace` на checkout main, `substrate v1.1.0-alpha1`, перегенерований `go.sum` |
| Image на v2.9.0 працює з controller v1.0.1 | `observed 2026-12-07, kind platform, macOS arm64` | bootstrap, golden snapshot, три ходи чату, suspend і resume спрацювали (рядки нижче) |
| Рушію треба лише прибрати `ParseConfig` | `observed locally` | CHANGES.md, пункти 2-3 |
| Збірка image (`docker buildx build`, `linux/arm64`) | `observed 2026-12-07, kind platform, macOS arm64` | PASS. builder golang 1.27.3, distroless static; image 23,6 MB (`docker image inspect`), `arm64`; близько 59 с разом із `go mod download`; digest індексу `sha256:3bd8b709...` (manifest list з image arm64 і attestation-маніфестом BuildKit; atelet завантажив його без проблем) |
| Push у registry | `observed 2026-12-07, kind platform, macOS arm64` | PASS, на `localhost:30500` через port-forward до lab registry (розділ 6) |
| Офлайн-старт (`docker run`, `WORKFLOW_STUB_MODEL=true`) | SKIP | entrypoint спершу бере bootstrap bundle kagent: `bootstrap: decode bootstrap descriptor: unexpected end of JSON input`; поза kagent він не запускається |
| `kubectl apply` Harness і Agent (CRD kagent v1.0.1) | `observed 2026-12-07, kind platform, macOS arm64` | PASS, імена з префіксом `wf-` у `sed`-копії маніфесту; `Accepted`, `ResolvedRefs`, `Compatible`, `EgressPoliciesApplied` усі True |
| Agent `Ready=True`, `workloadImage` дорівнює digest | `observed 2026-12-07, kind platform, macOS arm64` | PASS після виправлення registry (розділ 6): `Ready=True` через 15 с після третього посилання на image, повідомлення `ActorTemplate golden snapshot is ready`. FAIL з `localhost:...` і з `*.svc.cluster.local`, помилки в розділі 6. Поле `workloadImage` містить посилання з ClusterIP і digest |
| Session, чат, виклик моделі через agentgateway | `observed 2026-12-07, kind platform, macOS arm64` | PASS. Session створено, Actor стартував; повідомлення `question` / `exclamation` / `statement` з датасету L4.6 отримали мітку, потім відповідь обробника; другий хід після suspend зайняв 1,9 с |
| Spans у Langfuse | `observed 2026-12-07, kind platform, macOS arm64` | PASS. Після 3 ходів spans gateway `POST /v1/chat/completions%` 76 до 82; spans agent runtime (`invoke_agent classify` x3, `invoke_agent react_exclamation`, `invoke_workflow llm_router` x3, `invoke_node route` x3, `generate_content gpt-oss:120b` x6) у `default.events_core` |
| Suspend і resume зі snapshot | `observed 2026-12-07, kind platform, macOS arm64` | PASS. `ACTOR_STATE_SUSPENDED` у `kubectl ate get actors -a kagent` приблизно за 35 с після останньої відповіді; наступне повідомлення в тій самій сесії отримало відповідь, і Actor знову призупинився |
| Валідатор при старті | `observed 2026-12-07, kind platform, macOS arm64` | PASS з виправленим твердженням: pod падає при старті, Agent не стає `Ready`, але з `function "classify" is not registered` (розділ 8), а не з `non-JoinNode fan-in` |
| Egress з actor | `observed 2026-12-07, kind platform, macOS arm64` | actor дійшов до gateway через ModelConfig Agent; змін EgressPolicy не знадобилось |
| HITL через kagent UI | не запускалось | — |
| Кластер з нуля, Linux, `amd64`, канал ConfigMap (c), `apply.sh`, інші приклади | не запускалось |  |
| Instruction доходить до runtime дослівно (канал c) | `observed` лише в коді v1.0.1 | жодного разу не запускалось |

Рядки результату (`go1.27.4 darwin/arm64`, 2026-12-07, `observed locally`). Помилок 0 в усіх запусках; кількість тестів виміряно раніше на v2.6.0: 86 верхнього рівня, 219 з підтестами.

```text
# kagent v1.0.1 packages + ADK Go v2.9.0 (default build)
go build ./...  -> exit 0
go vet ./...    -> exit 0
ok  	example.invalid/course/workflow-agent/cmd/workflow-agent	1.436s
ok  	example.invalid/course/workflow-agent/internal/declarative	1.762s

# kagent v1.0.1 packages + ADK Go v2.6.0 (go build -tags adk_v26; go.mod: adk v2.6.0, a2a-go v2.7.0)
go build -tags adk_v26 ./...  -> exit 0
go vet -tags adk_v26 ./...    -> exit 0
ok  	example.invalid/course/workflow-agent/cmd/workflow-agent	1.420s
ok  	example.invalid/course/workflow-agent/internal/declarative	1.707s

# kagent main ef26b1d + ADK Go v2.9.0 (go.mod replace -> main, substrate v1.1.0-alpha1)
go build ./...  -> exit 0
go vet ./...    -> exit 0
ok  	example.invalid/course/workflow-agent/cmd/workflow-agent	1.248s
ok  	example.invalid/course/workflow-agent/internal/declarative	1.450s

# what fails if the harness keeps kagent's agent.CreateLLM on ADK v2.9.0
_kagent/go/adk/pkg/agent/agent.go:479:10: cannot use ... (value of type *models.OpenAIModel) as "google.golang.org/adk/v2/model".LLM
  value in return statement: *models.OpenAIModel does not implement ... (missing method Capabilities)   (same for Mistral, Ollama, Bedrock, Anthropic, SAP AI Core)
```

Запуски з `-tags adk_v26` і проти `main` використали scratch-копії цієї папки з перегенерованим `go.sum`.

## 9a. Перевірка документа без запуску агента (2026-12-12)

> : unit-тести, обидва режими на ноутбуці та режим MCP на Platform через agentgateway, де агент `agent-builder` зібрав із ним workflow-агента.

Той самий бінарник має ще два режими (`cmd/workflow-agent/validator.go`). Обидва використовують власні registry, parser і graph builder цього harness на офлайн-моделі, тож документ, який пройшов перевірку, цей образ прийме на старті.

| Режим | Команда | Що ви отримуєте |
|---|---|---|
| CLI | `workflow-agent validate FILE` | JSON із `valid` або `stage` (`parse`, `build`) і повідомленням рушія зі шляхом до поля; код виходу 1, якщо документ не валідний |
| CLI, один хід | `workflow-agent validate -input "text" -reply "label" FILE` | ще й виконує один хід офлайн: `ran` перелічує вузли по порядку, `final` — останній текст. `-reply` змушує кожен виклик моделі відповісти цим текстом, що обирає маршрут |
| MCP server | `workflow-agent mcp -addr :8080` | Streamable HTTP на `/mcp`, stateless, з tools `validate_agent_system`, `dry_run_agent_system` і `get_agent_system_reference` (формат на одній сторінці) |

На Platform режим MCP працює як Deployment `workflow-validator` у `kagent`, за agentgateway (RemoteMCPServer `workflow-validator`). Він не викликає модель і нічого не досягає в мережі, тож документ, який називає `mcp_servers`, там падає з помилкою з'єднання.

## 10. Використання на Day 4 (L4.5)

Шлях `course/harness/workflow-agent`. Учасник збирає image з checkout v1.0.1 (`KAGENT_SRC`, `./build-push.sh`), задає `IMAGE_REF`, запускає `./apply.sh` і спілкується з `workflow-agent`. Відкрите питання це registry: у Platform його немає, а ім'я image має працювати зсередини pod atelet (розділ 6). Щоб запустити **власний** документ: `WORKFLOW_DOCUMENT=path/to/doc.yaml ./build-push.sh` (вбудований, digest змінюється разом із документом) або `DOCUMENT_FILE=doc.yaml ./apply.sh` (ConfigMap, **не запускалось**). Спершу офлайн-перевірка: `go test ./...`. Скажіть у лабораторній, що гілка не upstream, шлях через controller (`workflowFrom`) це preview, а ця папка `ЧАСТКОВО ПЕРЕВІРЕНА` на Platform (один запуск, розділ 9).

## 11. Ліцензія

Репозиторій курсу має ліцензію MIT. **Ця папка містить код під Apache-2.0** (vendored рушій і runtime, похідний від нього): див. [LICENSE](LICENSE), [NOTICE](NOTICE) і [CHANGES.md](CHANGES.md). Зберігайте їх разом із кодом, якщо копіюєте його деінде.
