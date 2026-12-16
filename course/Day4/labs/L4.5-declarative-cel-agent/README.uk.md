# L4.5 — Декларативний агент із CEL: запустити harness курсу, зламати документ, preview `workflowFrom`

> Переклад з [README.md](README.md) (джерело — англійська). Необов'язкове домашнє, близько 2 год. Harness, який вона використовує, — власний harness курсу в [`course/harness/workflow-agent/`](../../../harness/workflow-agent/README.uk.md). Приклад документа — `course/harness/workflow-agent/examples/llm-router.yaml` (з `dimetron/kagent@5e0ffea3`, Apache-2.0; атрибуція лежить у тій теці, тож у цій лабі копії немає). Лекція: [День 4, блок 5](../../Lecture.uk.md).

**Мета.** Запустити workflow, записаний як YAML-документ `adk.declarative/v0.2` (CEL для маршрутизації, вузли `llm` для викликів моделі), на stock kagent `v1.0.1` як образ `byo`, навмисно зламати документ і побачити, що додав би шлях через controller (`workflowFrom`, preview).

**Передумови.** L2.3 (Harness `byo`, образ із прив'язкою до digest) і L2.4 (граф workflow на Go). Platform Дня 1 працює; маршрут до моделі через agentgateway (День 3). Docker з buildx, Go, `git`, `kubectl`, CLI `kagent` `v1.0.1` і **registry, з якого Substrate atelet може завантажувати** (у Platform його немає; див. Part B).

## Що правда сьогодні (прочитайте перед стартом)

| Факт | Позначка |
|---|---|
| Формату немає в жодному релізі kagent, зокрема `v1.0.1`. Upstream PR #3673 застарів (stale), #3676 (ядро бібліотеки) закрито 2026-12-06 | `documented` (`research/notes/ADK-MATERIALS-REVIEW-2026-12-07.md`, прочитано 2026-12-07) |
| У ADK Go немає ні публічного декларативного loader, ні пакета evaluation | `documented` |
| Harness курсу вендорить пакет `declarative` з гілки й runtime, похідний від неї, і не потребує змін CRD чи controller на stock `v1.0.1`. Його README повідомляє, що `go build`, `go vet` і `go test` офлайн на ноутбуці пройшли 2026-12-07 | `observed` автором, локально; **автор цієї лаби не перезапускав** |
| Збірка і push образу, застосовані Harness `byo` і Agent, Agent `Ready=True`, Session, три ходи чату (мітка класифікатора, потім відповідь гілки) через agentgateway, spans gateway і runtime агента в Langfuse, suspend і resume, відмова валідатора на старті pod. Образ `byo` на ADK Go v2.9.0 працював із controller v1.0.1 | `observed 2026-12-07, kind platform, macOS arm64` (README harness, розділ 9; один прогін) |
| `hitl` через UI kagent, кластер з нуля, Linux чи amd64, канал ConfigMap | не запускалось |
| У Platform немає registry образів. Atelet завантажує образ сам, говорить звичайним http лише з `localhost` і адресами RFC 1918, а `localhost` там це pod atelet, тож `localhost:5001` як ім'я образу не працює | `observed 2026-12-07` (README harness, розділ 6) |
| `AgentTemplate.spec.workflowFrom` немає в CRD `v1.0.1`; він є лише в гілці | `observed` (diff гілки) |
| На stock `v1.0.1` хибний документ падає **на старті pod** (читайте лог pod), а не під час reconcile з `Compatible=False` | `documented` (README harness, розділ 1) |

## Part A — офлайн: прочитати, протестувати, зламати документ (45 хв)

1. Прочитайте `course/harness/workflow-agent/README.md`, розділи 1–4 і 9. Прочитайте `examples/llm-router.yaml` (заголовок називає джерело). Намалюйте граф: START, `classify`, `route`, три вузли гілок; позначте правило `routes` за кожною гілкою й ребро, яке бере `DEFAULT`.
2. Запустіть офлайн-тести, як сказано в його розділі 9 (`ln -s "$KAGENT_SRC" _kagent`, потім `go build ./... && go vet ./... && go test ./...`; потрібен checkout kagent `v1.0.1`, без мережі й без ключа; модель — скриптований stub). Очікується: усе проходить. Запишіть вашу версію Go і результат.
3. Зламайте документ. У теці є чотири відхилені документи в `examples/anti/` (`unconditional_cycle`, `converging_routes`, `fan_out_without_gather`, `schema_mismatch`); прочитайте кожен і скажіть, яке правило він порушує. Потім напишіть два власні на копії `llm-router.yaml`: (a) завершіть гілку вузлом `tool`; (b) зробіть два вузли, що працюють паралельно, з однаковим `output_key`. Очікувані повідомлення — у `validate.go` гілки: "terminal tool node emits structured output that A2A clients do not display; end the branch with a function node" і "... both write the state key ...; give each its own output_key". Як подати ваш документ тестам чи бінарнику — у README harness (`WORKFLOW_DOCUMENT`); наведені повідомлення валідатора взято з коду гілки. У кластері повідомлення лежить у логу worker pod (Part B, крок 4); офлайн-тести, які реєструють порожні функції Go, показують повідомлення про топологію.

## Part B — запустити як образ `byo` на stock `v1.0.1` (близько 1 год)

**Спершу registry.** Platform його не надає, а ім'я має працювати **всередині pod atelet**, який завантажує образ сам (README harness, розділ 6). Прогін використав lab registry: `registry:2`, зафіксований за digest, у власному namespace `lab-registry`, NodePort Service `80 -> 5000` (`nodePort: 30500`) плюс фіктивний `443 -> 5000`, а для push — `kubectl port-forward svc/registry 30500:80 -n lab-registry`. У назві образу використовуйте **ClusterIP** цього Service: імена `localhost:5001` і `*.svc.cluster.local` не спрацювали (точні помилки в README harness). Попросіть registry в інструктора або створіть такий самий; це не компонент Platform.

Збірка: `REGISTRY=localhost:30500 PULL_REGISTRY=<ClusterIP> ./build-push.sh` (він запікає `examples/llm-router.yaml` і друкує `IMAGE_REF=<ClusterIP>/workflow-agent@sha256:...`), `export IMAGE_REF`, `./apply.sh` (прогін застосував копію маніфесту з префіксом `wf-`; сам `apply.sh` не запускали), дочекайтеся Ready. Ready настав за 15 с, щойно ім'я образу стало правильним.

1. Перевірте рядок у стартовому логу actor `workflow document source=... sha256=...` у логу worker pod (`kubectl logs -n kagent <worker pod>`): цей digest ідентифікує ваш документ.
2. Викличте з повідомленнями з `../L4.6-langfuse-optimisation-loop/dataset.jsonl`: `kagent agent invoke --session <ID> --task "..." -n kagent` (через port-forward до `svc/kagent-controller`, порт 8083, як у install-тесті Дня 1). Спостерігалось на трьох: кожна відповідь має мітку класифікатора (`question`, `exclamation`, `statement`), а потім відповідь цієї гілки. Перевірте: на запитання відповідь не довша за три речення; на вигук — одне коротке речення без запитань; нетипова відповідь класифікатора йде на `DEFAULT` (лише офлайн-тести).
3. Відкрийте Langfuse (`http://langfuse.localhost:8080`). Спостерігалось після трьох ходів: spans gateway `POST /v1/chat/completions%` зросли на 6, і з'явилися spans runtime агента (`invoke_workflow llm_router`, `invoke_node route`, `invoke_agent classify` та `react_exclamation`, `generate_content gpt-oss:120b`). Запишіть побачене в таблицю.
4. Зламайте навмисно: задайте `WORKFLOW_DOCUMENT=/etc/workflow/examples/anti/converging_routes.yaml` у `Harness.spec.env` другого Harness і Agent. Agent лишається не `Ready`, а лог worker pod показує `invalid AgentSystem document: ... function "classify" is not registered` (observed). Це **не** `non-JoinNode fan-in`: anti-документи використовують вузли `function`, а образ не реєструє жодного. Для повідомлення про топологію напишіть документ на `cel`/`llm` зі зведеними маршрутами.
5. Suspend: приблизно через 35 с після останньої відповіді `kubectl ate get actors -a kagent` показує `ACTOR_STATE_SUSPENDED`; ще одне повідомлення в тій самій сесії відновлює його (observed).
6. Інші способи доставки документа (env, ConfigMap через instruction Agent) — у README harness, розділ 3; канал ConfigMap не запускали.

## Part C — preview: шлях через controller (інструктор, окремий кластер)

`AgentTemplate.spec.workflowFrom` є лише в гілці: ключ ConfigMap, валідується під час reconcile (`Compatible=False`, причина `UnsupportedConfiguration` для хибного документа), доставляється з SHA-256 у provenance ревізії. Зберіть controller, CRD і образ `workflow-agent` із коміту `5e0ffea3` на **окремому кластері kind**; змішування controller із гілки та `v1.0.1` порушує «збирати проти того самого kagent, що й controller». Застосуйте `go/adk/examples/workflow/llm-router/manifests.yaml` із гілки. **Не запускайте `deploy.sh` із гілки**: він жорстко прив'язаний до k3s автора через `ssh k3s` і реєстру `localhost:5001`. Не запускалося.

## Прибирання

Видаліть Agent і Harness (`kubectl delete` того, що створив `apply.sh`) і, якщо ви його створювали, namespace `lab-registry`; зупиніть port-forward; приберіть symlink `_kagent`. Зміни в Platform repo відкотіть через Git. Не редагуйте файли в `course/harness/`.
