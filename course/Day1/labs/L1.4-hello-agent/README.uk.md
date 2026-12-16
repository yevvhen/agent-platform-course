# L1.4 — Hello `Agent` через gateway

> Переклад з `README.md` (англійською). Версії, команди та код ідентичні.

English: [README.md](README.md). Потрібно: [L1.1](../L1.1-kind-cluster/README.uk.md).

## Мета

Створити `Agent`, який працює як Actor Substrate у sandbox gVisor, поспілкуватися з ним і знайти розмову як trace у Langfuse.

## З чим ви працюєте

- `Agent` `hello`: `spec.template.inline` — це поведінка (модель, prompt). `spec.harnessRef: kagent-default` — це runtime, яким володіє Platform. Harness є окремим об'єктом, а не частиною Agent.
- `ModelConfig` `default-model-config`: його встановила Platform. Він викликає agentgateway з virtual key ([L1.3](../L1.3-agentgateway/README.uk.md)).
- Конвеєр компіляції: Agent → template + Harness → revision → ActorTemplate → golden snapshot. `Ready` означає, що golden snapshot існує, тож нова Session стартує з нього і не завантажує runtime з нуля.

## Кроки

1. Прочитайте [hello.yaml](hello.yaml) і застосуйте його:
   ```bash
   kubectl --context kind-platform apply -f hello.yaml
   kubectl --context kind-platform get agent hello -n kagent -w      # until READY is True
   ```
2. Спілкуйтеся з термінала:
   ```bash
   ./chat.sh
   ```
   Скрипт створює Session і надсилає два повідомлення. Збережіть `SESSION_ID`, який він друкує: він потрібен у L1.5.
   По одному повідомленню, з `course/platform`: `task chat TASK="Hi"`, далі `task chat SESSION=<id> TASK="..."`.
3. Спілкуйтеся з UI: `http://kagent.localhost:8080`, відкрийте Agent `hello`, почніть чат.
4. Подивіться, що виконує вашу Session:
   ```bash
   kubectl ate get actors -a kagent --context kind-platform
   ```
   Actor `session-<SESSION_ID>` використовує template `kagent/hello-<revision>`.
5. Відкрийте `http://langfuse.localhost:8080`, увійдіть кнопкою **Keycloak** і знайдіть session із вашим `SESSION_ID`. Один хід чату — це один trace зі spans від трьох сервісів: `kagent-controller`, `hello` (runtime агента) і `agentgateway-proxy` (виклик моделі).

## Очікуваний вивід

```
agent.api.kagent.dev/hello created
agent.api.kagent.dev/hello condition met
SESSION_ID=01a266dd-6c65-702d-b1e7-40d63f459ccc
I'm the Day 1 "hello" agent — a minimal setup for testing that things work. How can I help you today?
Noted — I'll remember the word "pelican." What would you like to do next?
Keep SESSION_ID=01a266dd-6c65-702d-b1e7-40d63f459ccc for L1.5
```

Слова відповідей залежать від вашої моделі. Agent став `Ready` менш ніж за пів хвилини, коли образ worker уже був на вузлі; перший Agent на новому кластері потребує більше часу.

## Checkpoint

Agent відповідає в терміналі, а Langfuse показує trace цієї Session зі span від `agentgateway-proxy`: виклик моделі пройшов через gateway.

## Усунення проблем

| Симптом | Що робити |
|---|---|
| Agent ніколи не стає `Ready` | `kubectl --context kind-platform describe agent hello -n kagent` і прочитайте conditions `Accepted`, `ResolvedRefs`, `Compatible`, `Ready`. Чи існують Harness `kagent-default` і `default-model-config`? |
| `error: no kagent CLI` або помилка версії | [L1.0](../L1.0-tools/README.uk.md): CLI має бути `1.0.1` |
| Хід завершується помилкою від провайдера | Неправильний ключ провайдера або модель: запустіть `../L1.3-agentgateway/test.sh` і прочитайте його усунення проблем |
| Другий чат чекає | WorkerPool має одного worker, а один worker виконує одного Actor за раз. `WORKERS=3 task up` додає workers |
| У Langfuse немає trace | Traces надходять пакетами; зачекайте десять секунд і перезавантажте сторінку |

## Прибирання

Залиште Agent для L1.5. Пізніше: `kubectl --context kind-platform delete agent hello -n kagent`.
