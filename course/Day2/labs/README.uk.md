# Лаби Дня 2: Substrate internals, власний harness на ADK Go, workflows

> Переклад з `README.md` (англійська, джерело). Технічні терміни, код, команди, шляхи та імена CRD/полів лишаються англійською.
> — Local deploy (macOS arm64, kind), kagent v1.0.1, fork v1.0.1, agentgateway v1.8.1.
> Не запускалось: Codespace, Linux, `amd64`; і три розділи-дизайни без коду (MCP toolset у L2.3, refinement loop і tool node у L2.4).
> English: [README.md](README.md). Лекція: [../Lecture.uk.md](../Lecture.uk.md). Слайди: [../slides.html](../slides.html).

Кожна лаба запускалась один раз на одній машині (`observed 2026-12-11, kind platform-e2e, macOS arm64`). Це запис, а не вимірювання.

## Lab index

| Lab | Title | Потрібен кластер | Час | Tested | Примітки |
|---|---|---|---|---|---|
| [L2.1](L2.1-trace-revision/README.uk.md) | Простежити Agent kagent до його Actor: conditions, revisions, Harness, WorkerPool, `kubectl ate`, Session | так | близько 30 хв | 2026-12-11, PASS | кожен крок пройшов |
| [L2.2](L2.2-harness-and-template/README.uk.md) | Custom `Harness` і shared `AgentTemplate`; sessions pinned to revisions | так | 45 хв | 2026-12-11, PASS | хибний `modelConfig` лишає нові Sessions на останній справній revision |
| [L2.3](L2.3-byo-harness-adk-go/README.uk.md) | `byo` harness на ADK Go: build, digest-pin, deploy | так | 60-90 хв, плюс частина B (tool і guard) | 2026-12-11, PASS | Agent називає `modelConfig: default-model-config`, щоб отримати virtual key. Не запускалось: MCP toolset з частини B (дизайн) |
| [L2.4](L2.4-workflow-graph/README.uk.md) | Граф workflow ADK Go: routing, parallel, крок людини, запуск локально | частина A: ні; частині B потрібен gateway | 30 хв, плюс частина B (LLM node) | 2026-12-11, PASS | частина B надсилає virtual key `default`. Не запускалось: refinement loop і tool node |
| [L2.5](L2.5-pi-go-byo/README.uk.md) | Bonus: pi-go `v0.4.8` як `byo` | так | близько 20 хв | 2026-12-11, PASS (на `v0.4.6`) | копія (`day2-pi-go`) опційного pi-go Harness Platform. Не запускалось: чи runtime `byo` отримує MCP tools з template |

L2.4 частина A і збірка Go в L2.3 працюють без кластера; робіть їх першими, якщо кластер не готовий. Порядок до Дня 3: L2.1, L2.2, L2.3, L2.4. L2.5 за бажанням.

## Day 2 start state (усе вже працює)

День 2 нічого не встановлює. Стартовий стан — те, що лишив День 1, встановлений через ArgoCD з вашого Platform repo. Усі рядки спостерігались 2026-12-11.

| Item | How to check |
|---|---|
| Pods Platform Ready: kagent, Substrate (`ate-system`: `ate-api-server`, `ate-controller`, `atelet`, `atenet-router`, `atenet-egress`), agentgateway, спільний S3 store | `kubectl get pods -n ate-system` і `-n kagent` |
| kagent v1.0.1 з fork v1.0.1 на вузлі `kindest/node:v1.37.0` | `kubectl get nodes -o wide`, `kagent version` |
| Snapshots у спільному S3 store на RustFS, bucket `ate-snapshots` | Harness `kagent-default`: snapshot location `s3://ate-snapshots/kagent/` |
| WorkerPool `kagent-default` і Harnesses `kagent-default`, `codex-default`, `claude-default` | `kubectl get workerpools.ate.dev,harnesses -n kagent` |
| ModelConfig `default-model-config` | `kubectl get modelconfig -n kagent` |
| Модель | `kubectl get modelconfig default-model-config -n kagent -o jsonpath='{.spec.model}'` |
| agentgateway, доступний за повним DNS-іменем (чат L2.3, частина B L2.4) | `kubectl get svc -A \ | grep agentgateway` |
| Langfuse і OTel Collector | `http://langfuse.localhost:8080`, вхід кнопкою **Keycloak** |
| `kubectl ate` (закріплена `v1.0.1`) | `kubectl ate --help`, `kubectl ate get atespaces` |

Skip-ahead install у Дні 2 немає. Якщо checkpoint Дня 1 не пройшов, лагодьте його за checkpoints Дня 1.

### Virtual key

З 2026-12-11 усе, що викликає gateway, потребує virtual key. Жоден файл у цій теці не містить ключа.

- Agent отримує ключ від egress kagent, коли його template називає ModelConfig (`modelConfig: default-model-config`).
- Клієнт на вашому ноутбуці читає його із Secret `kagent/agentgateway-virtual-keys`, ключ `default`, і надсилає як `OPENAI_API_KEY`.
- Виклик без ключа — це 401 на gateway. Його видно в логу Actor (лог pod worker) і в логу gateway, а не як помилку egress.

Після будь-якого чату Дня 2 виклики моделі видно в Langfuse як spans gateway. Керований Agent `kagent` додає власні spans (`invoke_agent`, `generate_content`, `a2a.request`). Два образи `byo` з L2.3 і L2.5 не надсилають власних spans. Читання traces — День 4.

### Background

Об'єкти, які ці лаби читають і змінюють (WorkerPool, ActorTemplate, Golden Tag, Actor, Session, revision), пояснено в [лекції](../Lecture.uk.md), розділи 2-4.

## Install: tools for Day 2

| Tool | Навіщо | Check |
|---|---|---|
| Go `1.27.5` або новіший | файли `go.mod` лаб заявляють `go 1.27.5` | `go version` |
| Docker з `buildx` | L2.3 збирає image локально (необов'язково: лаба використовує опублікований image) | `docker buildx version` |
| `ko` | опційна альтернатива Docker. У лабах не використовується. `byo` image має бути digest-pinned, тож його все одно треба запушити і прочитати digest | `ko version` |
| kubectl / jq / git | інспекція і скрипти (сам kind — День 1) | `kubectl version --client` |
| kagent CLI v1.0.1 | `agent session create`, `agent invoke`. Закріплену версію ставить `course/platform/bootstrap/install-kagent-cli.sh`; `course/platform/bootstrap/kagent-cli.sh` виконує одну команду через port-forward до controller | `kagent version --client` |
| `kubectl ate` | читати Actors і ActorTemplates (вони не CRD). Встановіть закріплену `v1.0.1`: `course/platform/bootstrap/install-kubectl-ate.sh` (перевіряє SHA-256 з `platform-lock.json` і ставить у `~/.local/bin`; `task install` теж його запускає). Якщо ви виконали prerequisites Дня 1, він у вас уже є. На Platform працює без token: діє як спільна identity `ate-client` і друкує попередження | `kubectl ate --help` і `kubectl ate get actors -a kagent` (команди `kubectl ate version` немає) |

### Images and the registry

У Platform немає registry образів, і ці лаби його не потребують.

- L2.3 використовує image, який публікує CI репозиторію слухачів, `ghcr.io/dimetron/agent-platform-course/day2-adk-byo`, за digest.
- L2.5 використовує image pi-go, закріплений у `platform-lock.json`.
- `byo` Harness має посилатись на `image@sha256:<digest>`, бо controller відхиляє тег.
- Збірка і push власного image — за бажанням. Потрібен registry, з якого atelet Substrate може завантажувати по https: atelet завантажує image сам, тож імена `localhost:...` не працюють.

## Cleanup

```bash
kubectl delete -n kagent agent adk-go-byo support-a support-b day2-pi-go assistant --ignore-not-found
kubectl delete -n kagent harness adk-go-byo day2-kagent day2-pi-go --ignore-not-found
kubectl delete -n kagent egresspolicy day2-pi-go-egress --ignore-not-found   # never the Platform's own pi-go objects: ArgoCD owns them
kubectl delete -n kagent agenttemplate support-persona --ignore-not-found
kubectl delete -n kagent workerpools.ate.dev day2-pool --ignore-not-found
rm -f course/Day2/labs/_kagent        # only if build-push.sh created the symlink
# НЕ видаляйте kind-кластер: це спільна Platform для Днів 3 і 4.
```

Видалення Harness, на який ще посилаються Agents, лишає ці Agents не Ready; спершу видаляйте Agents (порядок вище). У прогоні ці команди прибрали всі об'єкти лаб; лишились лише об'єкти Platform.
