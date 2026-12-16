# Лабораторні Day 1

> Переклад з `README.md` (англійською). Версії, команди та код ідентичні.

English: [README.md](README.md). Лекція: [../Lecture.uk.md](../Lecture.uk.md). До заняття: [PREREQUISITES](../PREREQUISITES.uk.md).

Day 1 встановлює всю **Platform** через **Production install** з ArgoCD із вашого **Platform repo** і запускає на ній першого Agent. Days 2–4 більше нічого не встановлюють.

Pins: kagent `v1.0.1`, fork Agent Substrate `kagent-dev/substrate v1.0.1`, agentgateway `v1.8.1`, kind `v0.33.0` із вузлом `v1.37.0`, ArgoCD `v3.6.4`. Кожна версія записана в [`course/platform/platform-lock.json`](../../platform/platform-lock.json).

## Лабораторні

| Лаба | Що ви робите | Потрібно | Файли |
|---|---|---|---|
| [L1.0 інструменти](L1.0-tools/README.uk.md) | перевіряєте, що кожен інструмент встановлено у зафіксованій версії | [PREREQUISITES](../PREREQUISITES.uk.md) | `check-tools.sh` |
| [L1.1 Production install](L1.1-kind-cluster/README.uk.md) | одна команда створює кластер і запускає ArgoCD; ви стежите за sync waves, входите один раз, змінюєте Git і бачите sync | L1.0, один ключ провайдера | Platform repo, [`course/platform/`](../../platform/README.uk.md) |
| [L1.2 Simple install](L1.2-kagent-install/README.uk.md) | `kagent install` на окремому кластері: запасний шлях, коли Production install не завершується | L1.0, ключ Anthropic | `install.sh`, `verify.sh` |
| [L1.3 agentgateway](L1.3-agentgateway/README.uk.md) | читаєте об'єкти gateway; викликаєте gateway без ключа і з virtual key | L1.1 | `test.sh` |
| [L1.4 hello agent](L1.4-hello-agent/README.uk.md) | створюєте Agent, спілкуєтеся з ним, знаходите його trace у Langfuse | L1.1 | `hello.yaml`, `chat.sh` |
| [L1.5 suspend і resume](L1.5-suspend-resume/README.uk.md) | бачите, як Actor за вашою Session призупиняється і відновлюється | L1.4 | `observe.sh` |
| [L1.6 ADK Go hello](L1.6-adk-go-hello/README.uk.md) | необов'язково: той самий агент як код на Go, через той самий gateway | L1.1, Go | `main.go`, `go.mod` |

Кожна команда в лабах називає kubectl context `kind-platform`. Скрипти лаб беруть іншу назву кластера з `CLUSTER=<name>`.

## Тест встановлення

Один скрипт перевіряє все, чого очікують L1.1, L1.3 і L1.4, і друкує один рядок на checkpoint (`PASS`, `FAIL`, `SKIP`, `INFO`). За будь-якого `FAIL` код виходу ненульовий.

```bash
cd course/Day1/labs/e2e
CLUSTER=platform REUSE=1 ./test-day1-install.sh     # check the Platform you built in L1.1 (the same as: task test)
./test-day1-install.sh                              # a new cluster "platform-e2e", deleted at the end; needs port 8080 free
```

## Якщо лаба не вдається

| Лаба | Що робити |
|---|---|
| L1.0 | Встановіть інструмент, якого бракує, за [PREREQUISITES](../PREREQUISITES.uk.md) і запустіть перевірку знову |
| L1.1 | Десять хвилин працюйте з таблицею усунення проблем у L1.1. Потім зробіть L1.2: Simple install дає робочий kagent для L1.4 і L1.5. До Day 3 побудуйте Production install знову |
| L1.3 | Вона лише читає і викликає gateway; переходьте до L1.4 |
| L1.4 | Для L1.5 потрібна Session будь-якого Agent. Одного Agent Platform встановлює сама: з `course/platform` команда `task chat AGENT=agent-builder TASK="Hi"` друкує id Session |
| L1.6 | Необов'язкова; Day 2 починається з робочої L1.4 |

## Прибирання

- `kind delete cluster --name platform` (або `task down`) видаляє Platform разом із базами даних, realm і репозиторієм у Gitea.
- `kind delete cluster --name simple` видаляє Simple install.
- Приберіть ключ провайдера з оболонок, які вам більше не потрібні.
