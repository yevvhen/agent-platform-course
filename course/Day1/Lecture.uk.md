# Day 1 — Встановлюємо всю Platform, а потім знайомимось із першим агентом у sandbox

> Переклад з `Lecture.md` (англійською). Версії, команди, код і Mermaid-діаграми ідентичні; технічні терміни лишаються англійськими.

**Курс:** Enterprise Agent Platform on Kubernetes and Agent Substrate (FWDays Academy) · **Ментор:** Дмитро Рашко, Platform Architect
Ядро Production install один раз виконано; що саме це охоплює, сказано в блоці оновлення нижче. Keycloak, OTel Collector, Langfuse, agentevals, CI runner і dev container не побудовано, а кроки з ними лишаються цільовим дизайном. English: [Lecture.md](Lecture.md). Слайди: [slides.html](slides.html) (відкриті пункти щодо слайдів: SLIDE-TODO-2026-11-27.md). Лабораторні: [labs/README.uk.md](labs/README.uk.md).

## Оновлення 2026-12-06 — ідентичність, Gitea і одна адреса для кожного UI

Другий прогін з нуля встановив Platform з Gitea, Keycloak і SSO: 44 checkpoints пройдено, жоден не впав, один пропущено (виклик моделі, ключа немає). Інструменти, які треба встановити до заняття: [PREREQUISITES](PREREQUISITES.uk.md).

| — | Тепер |
|---|---|
| Keycloak (оператор) з SSO | встановлюється ArgoCD з upstream kustomization версії `26.8.2`; realm `platform`, користувач `learner`, група `platform-admins`. keycloak-config-cli для пізніших змін не побудовано |
| Вхід через SSO в UI kagent | працює через oauth2-proxy, який постачає чарт kagent. Власний режим контролера досі `insecure` |
| Вхід через SSO в ArgoCD | працює через Dex в ArgoCD з OIDC-конектором до Keycloak; `platform-admins` — адміністратори |
| UI agentgateway | його адмін-UI доступний за oauth2-proxy і Keycloak |
| Як слухач потрапляє в UI | `http://<name>.localhost:8080` через другий `Gateway` agentgateway, `platform-ingress`; без port-forward |
| Звідки ArgoCD читає Platform repo на Day 1 | Gitea всередині кластера, яку наповнює bootstrap; GitHub на Day 1 не потрібен |
| Порядок waves із розділу 3.3 | waves від -1 до 8, 27 Applications: таблиця в лабі L1.1 |
| Go | обов'язковий інструмент: агенти цього курсу написані на Go з ADK |

Досі не побудовано: cert-manager, OTel Collector, Langfuse, agentevals, CI runner, dev container. Досі не перевірено: виклик моделі, Codespace.

**Для заняття:** перша демонстрація після встановлення — вхід (лаба L1.1, частина C): один вхід у Keycloak, чотири застосунки (ArgoCD, UI kagent, UI agentgateway, Langfuse). Це робить шар ідентичності видимим уже на Day 1 і готує Day 3.

## Оновлення 2026-12-04 — перший записаний прогін

Один прогін встановив ядро Platform через ArgoCD на цільовому pin і довів тестовий Agent до Ready: 33 checkpoints пройдено, жоден не впав, один пропущено (виклик моделі: ключ не було задано). Де текст нижче суперечить цьому блоку або [лабі L1.1](labs/L1.1-kind-cluster/README.uk.md), правильні цей блок і лаба.

| — | Тепер |
|---|---|
| Platform repo, lock-файл, команда bootstrap | існують: [`course/platform/`](../platform/README.uk.md), `platform-lock.json`, `bootstrap/bootstrap.sh` |
| Kubernetes 1.37 з kagent `v1.0.1` і форком `v1.0.0`; feature gates | працює зі звичайною конфігурацією kind, без gates (fork `v1.0.1`, pin з 2026-12-07, пройшов на оновленому кластері) <!-- pin:evidence --> |
| Job для pools Substrate під ArgoCD | працює як Sync hook Job у власному Application на wave 1, з in-cluster credentials |
| kagent і Substrate на CloudNativePG | — |
| Назви namespaces Platform | `argocd`, `kagent`, `ate-system`, `podcertificate-controller-system`, `cnpg-system`, `agentgateway-system` |
| Порядок waves із розділу 3.3 | waves від -1 до 8, 27 Applications: таблиця в лабі L1.1 |
| Поле автентифікації `AgentgatewayBackend` | `policies.auth.secretRef` контролер приймає; трафік через нього |

**Досі не побудовано:** Keycloak і SSO, cert-manager, OTel Collector, Langfuse, agentevals, CI runner, dev container. Розділи про них лишаються цільовим дизайном. **Досі не запускали:** Codespace, виклик моделі, trace у Langfuse, suspend і resume, Simple install.

Час на тестовому хості: bootstrap 73 с, усе Synced і Healthy через 217 с, 3,3 GiB пам'яті вузла — для цієї підмножини на швидкому з'єднанні. Бюджет 20–30 хвилин із Langfuse досі не виміряно.

## Що змінилось порівняно з чернеткою 2026-11-15

| Було | Тепер | Рішення |
|---|---|---|
| Day 1 ставить «development-стек» через `kagent install` | Day 1 ставить **всю Platform** через **Production install** на ArgoCD із власного **Platform repo** учня; Day 2–4 нічого не встановлюють | ADR-0001, ADR-0002 |
| `kagent install` — основний шлях | `kagent install` — це **Simple install**: показується коротко і є запасним варіантом, коли sync не вдається | ADR-0002 |
| Лише ноутбук, kind із вузлом `v1.35.0` | Два **Learner environment** (Local deploy, Codespace), лише localhost; ціль kind `v0.33.0` + вузол `v1.37.0` | ADR-0003, ADR-0008 |
| «GA-кандидат, очікує затвердження» | GA-стек прийнято; `AGENTS.md` досі називає alpha14, доки не з'явиться датований `PROPOSAL-2026-11-27-ga-pin.md` | ADR-0008 |
| Keycloak і OTel «пізніше» | Keycloak із SSO, Langfuse, OTel Collector і agentevals працюють із самого початку | ADR-0001, 0004, 0006, 0011 |

## Стек на цей день

| Компонент | Версія | Докази |
|---|---|---|
| kagent | `v1.0.1` | `documented`; тег прочитано в `GA-STACK-FACTS-2026-11-15` |
| Agent Substrate (fork kagent) | `kagent-dev/substrate v1.0.1` | `documented`; `observed` у `go/go.mod` kagent |
| agentgateway | `v1.8.1` | `documented` |
| kind | ціль `v0.33.0`, вузол `kindest/node:v1.37.0` | `documented`; `observed` на 1.37 зі звичайним kind-конфігом: fork `v1.0.0` з нуля (2026-12-04, 2026-12-06); fork `v1.0.1` на оновленому кластері, не з нуля (2026-12-07) <!-- pin:evidence --> |
| запасний kind | `v0.31.0`, вузол `v1.35.0`, плюс feature gates Pod Certificate | `observed` у `setup-kind.sh` і `kind.yaml` книги; застосовується, якщо перший dry run на 1.37 не вдасться |
| Решта (cert-manager, CNPG, Keycloak, S3 store, Langfuse, agentevals, OTel Collector, CI runner, ADK Go) | один **lock-файл** у template repo | `documented`; файлу немає; версії прийдуть із `PROPOSAL-2026-11-27-ga-pin.md` |

Keycloak `26.8.2` — версія з ADR-0004. ADK Go: власний код курсу використовує `v2.9.1` з Go `1.27.5`; kagent v1.0.1 лінкує `v2.6.0` для свого керованого harness. Усі API — `api.kagent.dev/v1alpha3`: GA-реліз, але alpha-версія API, поля ще можуть змінитись.

## Learning outcomes

Після Day 1 ви вмієте:

1. Пояснити, чому агентам потрібні ізоляція, durable-стан і дешеве простоювання, і який шар що забезпечує.
2. Намалювати Platform (K8s → Agent Substrate → kagent → agentgateway, поряд Keycloak, Langfuse і OTel Collector) і сказати, чим володіє кожен шар.
3. Пояснити, як працює **Production install**: Platform repo, app-of-apps root, sync waves і один PreSync Job для CA pools Substrate; і коли замість нього використати **Simple install**.
4. Увійти в UI kagent через Keycloak SSO і знайти той самий запит як trace у Langfuse.
5. Розрізняти `Agent`, `AgentTemplate`, `Harness` і `ModelConfig` та написати мінімальний `Agent`.
6. Запустити hello-агента як Actor Substrate у sandbox gVisor з model-трафіком через agentgateway.
7. Сказати, що переживає **Suspend** і resume, а що ні.
8. (Необов'язково) Написати того самого агента на ADK Go.

## Timing (приблизно 3 години)

ADR-0001 каже, що Day 1 найважчий, а встановлення йде наживо в перші 20–30 хвилин із prebuild Codespace. Час sync із попередньо завантаженими образами ніколи не вимірювався; якщо він довший, його поглинають блоки лекції, що йдуть під час sync.

| Хв | Блок | Тип |
|---|---|---|
| 0:00 – 0:10 | Вітання, результати; **запуск встановлення** (L1.0, L1.1 до «sync started») | лекція + лаба |
| 0:10 – 0:30 | Чому агентам потрібен новий substrate (sync іде у фоні) | лекція |
| 0:30 – 0:50 | Platform, шар за шаром; читаємо вид sync waves в ArgoCD | лекція + demo 1 |
| 0:50 – 1:00 | Перерва (sync має завершитись; checkpoint 1) | перерва |
| 1:00 – 1:20 | Тур по UI і вхід через Keycloak SSO | demo 2 |
| 1:20 – 1:40 | Agent, AgentTemplate, Harness, ModelConfig | лекція |
| 1:40 – 1:55 | Hello agent через gateway; trace у Langfuse | demo 3 |
| 1:55 – 2:05 | Перерва | перерва |
| 2:05 – 2:25 | Suspend і resume | лекція + demo 4 |
| 2:25 – 2:33 | Simple install, коротко; Production проти Simple | лекція |
| 2:33 – 2:43 | Той самий агент на ADK Go (необов'язкова лаба L1.6); AX aside | лекція |
| 2:43 – 2:53 | Вступ до лаб і домашнє завдання | вступ до лаб |
| 2:53 – 3:00 | Q&A | Q&A |

## 1. Why agents need a new substrate

Chat completion — це stateless HTTP-виклик. Агент — це довгий цикл, який викликає інструменти, пише файли, веде розмову і чекає на людей. Запустіть його як звичайний Deployment — і з'являються чотири проблеми:

- **Isolation.** Модель обирає, який код запуститься. Контейнер ділить ядро із сусідами; gVisor дає кожному sandbox власне user-space ядро.
- **State.** Розмова і робочі файли мають пережити перезапуски, drain вузлів і паузи.
- **Idle cost.** Більшість агентів більшість часу чекають. Pod, що чекає, все одно резервує пам'ять.
- **Governance.** Хто агент, до чого він має доступ, яку модель викликав, скільки це коштувало?

Agent Substrate відповідає на перші три (**Actor** у sandbox зі snapshot-ами). kagent додає зверху модель агента (Agent, Harness, Session, A2A). agentgateway відповідає на четверте для model- і tool-трафіку. Keycloak (людська ідентичність), Langfuse і OTel Collector (traces) роблять відповіді видимими.

```mermaid
flowchart TB
    subgraph PLAT["The Platform (all installed on Day 1)"]
        K8S["Kubernetes (kind)<br/>scheduling, CRDs, Pod Certificates"]
        SUB["Agent Substrate (ate-system)<br/>Actors in gVisor, snapshots, Suspend/resume"]
        KAG["kagent (kagent namespace)<br/>Agent, Harness, ModelConfig, Session, A2A, UI"]
        AGW["agentgateway<br/>model and tool traffic, keys, policy"]
        ID["Keycloak (operator)<br/>human identity, SSO"]
        OBS["OTel Collector, Langfuse, agentevals<br/>traces and evals"]
    end
    K8S --> SUB --> KAG
    KAG -->|"HTTP /v1/chat/completions"| AGW
    AGW -->|"HTTPS + provider key"| LLM["Model provider"]
    ID -.-> KAG
    OBS -.-> AGW
    OBS -.-> KAG
```

*AX aside (1 слайд, не вивчається):* AX від Google — окремий task API поверх Substrate, Add-on, зафіксований на release candidate. На Day 1 він не встановлюється.

## 2. The Platform, layer by layer

Day 1 ставить кожен **Layer**. Day 2–4 вивчають Layers, що вже працюють, і нічого не встановлюють.

| Layer / компонент | Namespace | Чим володіє | Точка дотику Day 1 |
|---|---|---|---|
| Kubernetes (kind), `proxy_arp=1` на кожному вузлі | — | scheduling, CRD, Pod Certificates | L1.1 |
| ArgoCD | — | синхронізує Platform із вашого Platform repo | L1.1 |
| cert-manager | — | сертифікати для ClickHouse operator із chart Langfuse. Substrate його не потребує: має власний pod-certificate controller | L1.1 |
| Agent Substrate + gVisor | `ate-system`, `podcertificate-controller-system` | WorkerPool, Actor, snapshots, ingress | L1.1, L1.5 |
| kagent | `kagent` | `Agent`, `Harness`, `ModelConfig`, Sessions, UI | L1.1, L1.4 |
| agentgateway | `agentgateway-system` | єдиний вхід для model-трафіку, тримає ключ провайдера | L1.3 |
| Keycloak (operator) | — | SSO для UI | L1.1 |
| CNPG PostgreSQL | на кожного споживача | один `Cluster` для kagent, Substrate, Keycloak, Langfuse, agentevals | L1.1 |
| S3 store | — | — | L1.1, L1.5 |
| OTel Collector, Langfuse, agentevals | — | traces у Langfuse і agentevals | L1.4 |
| Self-hosted CI runner | — | тут працює eval gate Day 4; на Day 1 лише перевірте, що він зареєструвався | L1.1 |

Ключова ідея: **kagent — control plane для агентів; Substrate — де вони працюють; Git — де визначена Platform.** Зміна Platform — це commit у ваш Platform repo, потім sync.

Примітка про два gateway: Substrate постачає власну вбудовану dataplane на базі agentgateway в `ate-system`. Gateway в `agentgateway-system` — окремий, для *model*-трафіку. Не плутайте їх.

## 3. The Production install (ще не побудовано)

> **Ще не побудовано.** Template repo курсу, dev container, lock-файл і адаптери не існують. Усе в цьому розділі — дизайн, на який зобов'язують ADR-0002 і ADR-0009, з джерелами, що підтримують кожну частину. Жодне джерело не запускало версію bootstrap Substrate через hook Job.

### 3.1 Форма

1. Учень робить свій **Platform repo** із template курсу (template не існує). У ньому app-of-apps root, по одному ArgoCD `Application` на компонент і values-файли. Add-ons вмикаються зміною values-файлу.
2. Стартує **Learner environment**: Codespace із закоміченого dev container (prebuild, образи вже завантажені, docker-in-docker) або Local deploy на машині учня. Обидва доступні лише на localhost (port-forward або Codespaces port forwarding). Tailscale — Add-on; на Day 1 він не використовується.
3. Створюється кластер і ArgoCD ініціалізується root-застосунком. Точна команда ще не існує.
4. ArgoCD синхронізує Platform хвилями. Учень дивиться на sync, а не на скрипт.

### 3.2 Крок кластера (documented у книзі, адаптовано)

- Ціль: kind `v0.33.0`, вузол `kindest/node:v1.37.0`. На 1.37 Pod Certificate API — GA в `certificates.k8s.io/v1` і ввімкнені за замовчуванням. Чи потребує 1.37 feature gates.
- Запасний варіант: kind `v0.31.0`, вузол `v1.35.0`, три feature gates (`ClusterTrustBundle`, `ClusterTrustBundleProjection`, `PodCertificateRequest`) і `certificates.k8s.io/v1beta1`.
- **`proxy_arp=1` на кожному вузлі kind**, виставляється через `docker exec ... sysctl net.ipv4.conf.all.proxy_arp=1` після створення кластера, **а не** в конфігу kind. Pod-to-pod трафік gVisor у fork потребує цього (конфіг kind курсу сьогодні його пропускає). Чи потрібен ще й NDP.

### 3.3 Bootstrap Substrate під ArgoCD

Порядок встановлення книги `observed` у `setup-kind.sh`; переклад у хвилі ArgoCD — `inferred` і ніколи не запускався. Номери хвиль ілюстративні, важливий лише порядок.

| Порядок | Що | Джерело і статус |
|---|---|---|
| 0 | namespaces `ate-system`, `podcertificate-controller-system`, `kagent`; CRD (`kagent-crds`, `substrate-crds`); оператори: cert-manager (для ClickHouse operator Langfuse, не для Substrate), CNPG, Keycloak | `setup-kind.sh:43-47` книги `observed`; список операторів з ADR-0004/0005/0009 |
| 1 | **PreSync Job**, прив'язаний до версії CLI `kubectl-ate`: `make-ca-pool` ×5 (`service-dns`, `pod-identity`, `postgres`, `actor-id`, `egress-mitm`) і `make-jwt-pool` ×1; виводить `actor-id-ca-certs`; створює ConfigMap `ate-api-authentication` з OIDC issuer кластера | Перевірка існування обов'язкова (повторна генерація pool осиротить усі видані сертифікати); ArgoCD не повинен prune-ити Secrets pools |
| 2 | chart `substrate-crds`, потім `substrate-podcert`; чекаємо, поки три ClusterTrustBundle стануть `live` | — |
| 3 | CNPG `Cluster` і setup SQL | — |
| 4 | chart `substrate-atelet`, потім chart `substrate` з `atelet.enabled=false`; облікові дані S3 store; значення WorkerPool, Harness і `snapshotLocation` | книга `observed`: чотири chart-и в порядку crds, podcert, atelet, substrate |
| 5 | chart `kagent` із зовнішньою базою; `actorJwtIssuer` дорівнює issuer Substrate | ADR-0009 `documented`; як chart kagent вказує на зовнішню базу |
| 6 | agentgateway, Keycloak (`KeycloakRealmImport` один раз, далі keycloak-config-cli як sync hook), OTel Collector, Langfuse, agentevals, CI runner | — |

CA pools спливають через рік; ротація — тема операцій Day 4.

### 3.4 Що бачить учень

Учень відкриває UI ArgoCD на localhost і дивиться, як `Application` по черзі стають Healthy. Якщо один лишається червоним, правило інструктора: діагностика за фіксований time box, потім fallback на Simple install (розділ 8), щоб учень не застряг. Fallback замінює лише kagent, Substrate і його базу; ArgoCD і далі синхронізує всі інші Application з того самого Platform repo. Production install учень перебудовує як домашнє завдання до Day 3.

### Demo 1 — читаємо sync

| | |
|---|---|
| Команда | — |
| Очікується (inferred) | кожен `Application` `Synced` і `Healthy`, у порядку хвиль із 3.3 |
| Time box | 5 хв |
| Fallback | показати записаний sync з Codespace інструктора (запису ще немає) |

## 4. Тур по UI і Keycloak SSO

1. Відкрийте UI kagent через localhost port-forward учня. UI перенаправляє на Keycloak; увійдіть як користувач realm, якого створює Platform repo.
2. Знайдіть Agents, Models, Sessions.
3. Вхід — це **людська ідентичність**. **Actor JWT**, який Substrate дає Actor-у, — це **workload identity**: не змішуйте (GLOSSARY).

### Demo 2 — що створила Platform?

| | |
|---|---|
| Команда | `kubectl get ns kagent ate-system && kubectl get harnesses,modelconfigs -n kagent` |
| Очікується (inferred) | обидва namespace `Active`; Harness-и `kagent-default`, `codex-default`, `claude-default` і ModelConfig `default-model-config` **лише якщо** values Platform repo їх вмикають |
| Time box | 5 хв |
| Fallback | скріншот того самого виводу |

## 5. Agent, AgentTemplate, Harness, ModelConfig

Чотири об'єкти, чотири питання.

| Об'єкт | На яке питання відповідає | Нотатки |
|---|---|---|
| `ModelConfig` | яка модель, який endpoint, які credentials | `provider`, `model`, `openAI.baseUrl`, `openAI.apiFormat` |
| `AgentTemplate` | з чого *складається* агент (prompt, tools, skills) | перевикористовуваний; `Agent` може посилатись на нього (`template.ref`) |
| `Harness` | *де і як* він працює | один із `kagent` / `codex` / `claude` / `byo`, плюс налаштування Substrate (WorkerPool, snapshot location) |
| `Agent` | розгортуваний агент | `spec.template` (inline або ref) + `spec.harnessRef` (+ `egressPolicyRefs`) |

Harness **ніколи не вбудовується** в Agent. Той самий prompt може працювати на різних runtime; Harness-и належать platform-командам, Agent-и — app-командам.

Найменший Agent:

```yaml
apiVersion: api.kagent.dev/v1alpha3
kind: Agent
metadata: {name: assistant, namespace: kagent}
spec:
  template:
    inline:
      modelConfig: {name: default-model-config}
      systemPrompt: You are a helpful assistant.
  harnessRef: {name: kagent-default}
```

Коли ви застосовуєте Agent, kagent його компілює. `Ready` означає, що golden snapshot існує, а не що A2A уже працює.

```mermaid
flowchart LR
    A["Agent<br/>template + harnessRef"] -->|"compile"| C["runtime compiler<br/>kagent / Codex / Claude / BYO"]
    C -->|"WorkerPool sandbox class"| R["immutable revision"]
    R -->|"ate-api"| T["ActorTemplate"]
    T -->|"bootstrap bundle"| G["golden snapshot (Golden Tag)"]
    G -->|"latest successful revision"| S["Session (pinned to a revision)"]
```

У Production install учень додає hello Agent як маніфест у Platform repo (commit і sync), а не `kubectl apply` із папки лаби.

## 6. Hello agent через gateway і trace

ModelConfig вказує на in-cluster Service gateway; gateway тримає ключ провайдера; агент не тримає жодного. OTel Collector надсилає spans у Langfuse; вміст prompt і відповіді за замовчуванням захоплюється в Learner environments.

```mermaid
sequenceDiagram
    participant U as You (CLI or UI)
    participant K as kagent controller (A2A gateway)
    participant A as Actor (gVisor, ate-system)
    participant G as agentgateway
    participant M as OpenAI
    participant L as Langfuse (via OTel Collector)
    U->>K: agent invoke --session ID --task "..."
    K->>A: A2A message (Substrate ingress)
    A->>G: POST /v1/chat/completions (no key)
    G->>M: HTTPS + provider key
    M-->>G: completion
    G-->>A: completion
    G-->>L: spans
    A-->>K: task update (persisted to PostgreSQL)
    K-->>U: streamed answer
```

Ризики, які треба сказати вголос:

- Egress Actor-а — allowlist, зібраний із хоста `baseUrl` (IP-адреси не підтримуються); чи проходять його cluster-local імена Service.
- Platform забороняє wildcard `EgressPolicy` і блокує `169.254.169.254/32` з кожного namespace агентів. Не «лагодьте» заблокований виклик через `*`.
- Які spans випромінюють Actor і gateway на цьому pin і чи показує Langfuse використання токенів,.

### Demo 3 — чат із hello-агентом, потім відкриваємо trace

| | |
|---|---|
| Команда | `kubectl --context kind-platform apply -f labs/L1.4-hello-agent/hello.yaml`; потім `labs/L1.4-hello-agent/chat.sh`; потім знайти Session у Langfuse на `http://langfuse.localhost:8080` |
| Очікується (inferred) | `Ready` після короткого очікування; відповідь із двох речень; один trace запиту в Langfuse |
| Time box | 15 хв |
| Fallback | `kubectl apply -f hello.yaml` напряму (не GitOps, але вчить тих самих об'єктів); якщо gateway не працює, вкажіть Agent на `default-model-config` і скажіть, що ви втрачаєте: контроль ключів і єдине місце для policy |

## 7. Suspend і resume

`observed` у документації v1.0.1 (`runtime-and-lifecycle.md`):

- «Idle» — це **межа задачі**, а не таймер. Коли хід завершується, lifecycle worker **suspend**-ить Actor і записує durable snapshot `VOLUMES` (Snapshot fidelity).
- Session лишається логічно `READY`. Substrate ingress відновлює Actor при наступному повідомленні. Публічних команд suspend/resume для Session немає.
- Історія розмови зберігається в PostgreSQL (CNPG `Cluster` у Platform), а не в процесі.
- `sessions.idleTtl` (за замовчуванням 7 днів) видаляє покинуті сесії; це не таймер suspend.
- Snapshots ідуть у S3 store Platform.

```mermaid
stateDiagram-v2
    [*] --> Running: first message (resume from golden snapshot)
    Running --> Suspended: turn ends, snapshot recorded
    Suspended --> Running: next message, Substrate ingress resumes
    Suspended --> [*]: Session deleted or idleTtl expired
```

| Переживає | Не переживає |
|---|---|
| історія розмови (PostgreSQL) | змінні й кеші в процесі |
| файли в DurableDir (snapshot) | відкриті з'єднання, запущені дочірні процеси |
| ID Session і її pinned revision | усе, що не записано на диск чи в store |

Твердження про idle — `documented`, не бачене.

### Бачимо Actors через `kubectl ate`

Кожна Session у kagent працює як один **Actor** в atespace `kagent`. Actors, workers і actor templates - не Kubernetes CRD: вони живуть у PostgreSQL control plane Substrate, тому `kubectl get actor` нічого не повертає. Plugin `kubectl ate` (pin `v1.0.0`, ставиться `course/platform/bootstrap/install-kubectl-ate.sh`) - клієнт, що їх читає. Без `--token-file` він діє як спільний ServiceAccount `ate-client` і друкує Warning; тут це очікувано. Повний довідник: `.claude/skills/kubectl-ate/`.

| Команда (усі лише читають) | Що показує |
|---|---|
| `kubectl ate get actors -A` | усі Actors: `STATE`, template, worker pod, `VERSION` |
| `kubectl ate get workers` | місткість worker: `ACTORS` allocated/capacity |
| `kubectl ate get actor-templates -A` | templates і їхній golden tag |
| `kubectl ate get tags -A` | snapshot tags: scope, state, fidelity |
| `kubectl ate logs actor NAME -a kagent` | logs; лише поки Actor у `ACTOR_STATE_RUNNING` |

`observed` 2026-12-07 на kind `platform`, macOS arm64: після ходу Actors були `ACTOR_STATE_SUSPENDED`, `WORKER POD` - `<none>`, єдиний worker показував `ACTORS 0/1000`. `VERSION` росте на кожному suspend і resume.

### Demo 4 — питаємо після паузи

| | |
|---|---|
| Команда | `kagent agent invoke --session $SID --task "What word did I ask you to remember?" --stream` (після попереднього ходу «remember pelican»); CLI `kagent` тут лише клієнт, він нічого не встановлює |
| Очікується (inferred) | агент відповідає «pelican»; перший токен повільніший, ніж у попередньому ході |
| Time box | 8 хв |
| Fallback | якщо агент забув — скажіть це: це знахідка про persistence; покажіть `kagent agent session get $SID --output-format json` |

## 8. Simple install (коротко; запасний варіант)

`kagent install` — це **Simple install**. Він виконує: CRD → передумови Pod Certificate → вбудований PostgreSQL (`postgres:18-alpine`, «не для production») → `substrate-atelet` → `substrate` → kagent; створює WorkerPool, три default Harness-и і `default-model-config` (`gpt-5-mini`, `openAI.apiFormat: responses`).

Чому це не шлях курсу:

- вбудований PostgreSQL, який потім треба мігрувати, — марна робота і пастка втрати даних;
- це один імперативний CLI, тож лаби були б скриптами, а не «змінити Git, дивитись sync»;
- він ставить лише kagent і Substrate (та вбудований PostgreSQL). Решту Platform він не замінює: Keycloak, CNPG, S3 store, Collector, Langfuse, agentevals і runner лишаються Application в ArgoCD.

Чому він усе ж є на Day 1: коли sync наживо падає, учень усе одно дістає робочий Agent (лаба L1.2). Для щоденного використання він не застосовується ніколи. У лабі він працює на окремому кластері kind, і саме це запускали 2026-12-11; варіант з ADR-0019 (замінити лише kagent, Substrate і його базу, поки ArgoCD тримає решту) не запускали. Production install учень перебудовує як домашнє завдання до Day 3.

> Типова модель chart за замовчуванням — `gpt-4.1-mini`; `kagent install` перевизначає її на `gpt-5-mini`. Знайте, яким шляхом ви йшли.

## 9. Той самий агент на ADK Go (необов'язково, лаба L1.6)

YAML `Agent` покриває типовий випадок. Код потрібен для власних tools, workflow-графів і власного runtime. `labs/L1.6-adk-go-hello/main.go` будує `llmagent` з `openaimodel.ClientConfig{BaseURL, API}`, спрямованим на gateway, одним `functiontool` і ADK launcher. Він використовує `google.golang.org/adk/v2 v2.9.1` з Go `1.27.5` і 2026-12-11 працював проти gateway Platform з virtual key (лаба L1.6). На Day 2 той самий код стає `byo` Harness.

## Checkpoints (що показати до Day 2)

1. Вид ArgoCD: кожен `Application` `Synced` і `Healthy`, або погоджений з інструктором список того, що червоне, і чому.
2. Скріншот UI kagent після входу через Keycloak SSO.
3. Hello-агент, що відповідає в CLI, і відповідний trace у Langfuse.
4. Ваша нотатка з трьох рядків за L1.5: що ви побачили після ходу, затримка resume, одна річ, що переживає, і одна, що ні.

Правила «пропустити вперед» — у [labs/README.uk.md](labs/README.uk.md#якщо-лаба-не-вдається).

## Homework

Завершіть L1.0–L1.5 (L1.6 необов'язкова). Принесіть: hello `Agent`, що працює на вашій Platform, і вашу відповідь на «що б ви зберігали в DurableDir, а що тримали б у пам'яті?»

## Застереження і невирішені конфлікти

- Очікувані виводи — `inferred`.
- Template repo, dev container, lock-файл, адаптери, команда bootstrap, hook Job і всі імена namespace Platform не побудовані. Будь-яка команда, не показана буквально,.
- kagent `v1.0.1` із fork `v1.0.1` на Kubernetes 1.37 запускався лише на оновленому кластері (2026-12-07, install test 51 PASS), ніколи з нуля; запасний варіант — kind `v0.31.0` + вузол `v1.35.0` + gates.
- Чи може chart kagent використовувати зовнішню (CNPG) базу без `kagent install`, чи підтримує CNPG `verify-full` із клієнтськими сертифікатами Pod Certificate і чи працює PreSync Job із in-cluster credentials.
- Розмір машини Codespace і те, чи вміщається вся Platform, не виміряно. Timing Day 1 не виміряно.
- **Правило fallback:** Simple install замінює лише kagent, Substrate і його базу, тож Keycloak, Langfuse і runner усе одно приходять з ArgoCD. Перебудова Production install до Day 3 — домашнє завдання. Підключення kagent до Keycloak з тими самими values на обох шляхах.
- Версія ADK Go: власний код курсу використовує `v2.9.1` (реліз 2026-12-09); kagent v1.0.1 лінкує `v2.6.0`.

## Джерела

Репозиторій:
- `docs/adr/0001` – `0018` (ADR перекривають усе інше); `GLOSSARY.md`
- `research/notes/BOOK-EXAMPLES-DEEP-DIVE-2026-11-27.md`, розділи 4.1–4.4 (порядок встановлення, chart-и, CA pools, `proxy_arp`)
- `research/notes/LEVAN-HARD-WAY-DEEP-DIVE-2026-11-27.md`, розділи 3.8–3.10 (Kubernetes 1.37, що має відтворити ArgoCD + CNPG); репозиторії Levan без ліцензії: лише цитуємо, ніколи не копіюємо
- `research/notes/GA-STACK-FACTS-2026-11-15.md`
- `research/notes/INSTALL-SETUP-kind-2026-10-24.md`, `...-kagent-...`, `...-agentgateway-...`
- [`course/PLAN.md`](../PLAN.md) (ADR перекривають його там, де вони розходяться), `COURSE_INFO_V2.md`
- `research/internals-daily/00-COMPONENT-MAP.md`

Upstream (прочитано за тегами, 2026-11-15 і 2026-11-27):
- [kagent v1.0.1](https://github.com/kagent-dev/kagent/tree/v1.0.1): `docs/architecture/{installation,configuration-and-compilation,runtime-and-lifecycle,a2a-gateway}.md`
- [agentgateway v1.7.0](https://github.com/agentgateway/agentgateway/tree/v1.7.0) <!-- pin:evidence -->
- [kagent-dev/substrate v1.0.0](https://github.com/kagent-dev/substrate/tree/v1.0.0) <!-- pin:evidence -->
- [google/adk-go v2.9.1](https://github.com/google/adk-go/releases/tag/v2.9.1)
- `solo-io/substrate-book-src` на зафіксованому commit: `scripts/setup-kind.sh`, `scripts/runtime-lock.json`
