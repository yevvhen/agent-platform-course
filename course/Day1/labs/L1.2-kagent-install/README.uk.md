# L1.2 — Simple install (`kagent install`): запасний шлях

> Переклад з `README.md` (англійською). Версії, команди та код ідентичні.

English: [README.md](README.md). Потрібно: [L1.0](../L1.0-tools/README.uk.md) і ключ API Anthropic.

## Мета

Встановити kagent і Agent Substrate однією командою на окремому кластері і сказати, що це дає і чого не дає.

## Коли це потрібно

**Simple install** — запасний шлях для заняття: коли ваш Production install ([L1.1](../L1.1-kind-cluster/README.uk.md)) не завершується, він приблизно за три хвилини дає робочий kagent, тож L1.4 і L1.5 можна виконати. Це не та Platform, яку ви залишаєте собі. До Day 3 побудуйте Production install знову.

|  | Production install (L1.1) | Simple install (ця лаба) |
|---|---|---|
| Хто встановлює | ArgoCD, з вашого Platform repo | kagent CLI, з Helm усередині |
| PostgreSQL | Clusters CloudNativePG | один вбудований pod, `kagent-postgresql`; не для production |
| Виклики моделі | через agentgateway з virtual key | напряму до провайдера; ключ провайдера лежить у Secret у `kagent` |
| Keycloak і SSO, Langfuse, OTel Collector, Gitea | є | немає |
| Пам'ять вузла після встановлення | близько 7 GiB | близько 1.6 GiB |

## Кроки

1. Якщо кластер `platform` зламаний, можете видалити його, щоб звільнити пам'ять. Simple install працює і поруч із ним:
   ```bash
   kind delete cluster --name platform
   ```
2. Дайте ключ своїй оболонці і запустіть скрипт:
   ```bash
   export ANTHROPIC_API_KEY=...
   ./install.sh
   ```
   Поки він працює, прочитайте [install.sh](install.sh). Він робить чотири речі: перевіряє, що kagent CLI має версію `1.0.1`, створює кластер kind `simple` на зафіксованому образі вузла, вмикає `proxy_arp` на вузлі і запускає `kagent install --provider Anthropic`.
3. Перевірте:
   ```bash
   ./verify.sh
   ```
4. Продовжуйте з [L1.4](../L1.4-hello-agent/README.uk.md) і [L1.5](../L1.5-suspend-resume/README.uk.md) на цьому кластері. Той самий `hello.yaml` працює, бо Harness `kagent-default` і `default-model-config` є і тут. Скажіть скриптам назву кластера:
   ```bash
   kubectl --context kind-simple apply -f ../L1.4-hello-agent/hello.yaml
   CLUSTER=simple ../L1.4-hello-agent/chat.sh
   CLUSTER=simple ../L1.5-suspend-resume/observe.sh <SESSION_ID>
   ```
   Langfuse на цьому кластері немає, тож пропустіть крок із trace у L1.4. L1.3 і L1.6 потребують gateway Platform і тут не працюють.

## Очікуваний вивід

```
--- pods ate-system ---
ate-api-server-...            2/2     Running
ate-controller-...            1/1     Running
atelet-...                    2/2     Running
...
--- pods kagent ---
kagent-controller-...         1/1     Running
kagent-default-...            1/1     Running
kagent-postgresql-...         2/2     Running
kagent-tools-...              1/1     Running
kagent-ui-...                 1/1     Running
--- WorkerPool ---
kagent-default   1   1   1   gvisor-default   True
--- Harnesses ---
claude-default
codex-default
kagent-default
--- ModelConfig ---
default-model-config   Anthropic   claude-haiku-4-5
--- ArgoCD, CloudNativePG, Keycloak, agentgateway, Langfuse (expect none) ---
  Error from server (NotFound): namespaces "argocd" not found
  ...
```

`kagent install` нічого не друкує, поки працює; дайте йому три–п'ять хвилин.

## Checkpoint

Вивід `./verify.sh`: кожен pod `Running`, один WorkerPool із готовим worker, три Harness, `default-model-config` і жодного з п'яти namespaces Platform.

## Усунення проблем

| Симптом | Що робити |
|---|---|
| `the kagent CLI 1.0.1 is needed` | [L1.0](../L1.0-tools/README.uk.md): старіший CLI стоїть першим у вашому `PATH` |
| `export ANTHROPIC_API_KEY first` | Ключа немає в цій оболонці |
| `kind create cluster` каже, що кластер уже існує | `kind delete cluster --name simple`, потім запустіть скрипт знову |
| Встановлення чекає довше десяти хвилин | В іншому терміналі: `kubectl --context kind-simple get pods -A`, потім `kubectl describe` для pod, який не `Running`; зазвичай це завантаження образу або замало пам'яті для Docker |

## Прибирання

`kind delete cluster --name simple`.
