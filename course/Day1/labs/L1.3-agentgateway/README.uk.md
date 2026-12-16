# L1.3 — agentgateway: одні двері для кожної моделі та MCP-сервера

> Переклад з `README.md` (англійською). Версії, команди та код ідентичні.

English: [README.md](README.md). Потрібно: [L1.1](../L1.1-kind-cluster/README.uk.md).

## Мета

Побачити, де живе ключ провайдера, що замість нього тримає агент, і що gateway відмовляє у виклику без ключа, який він сам видав.

## Що встановила Platform

Один Gateway, `agentgateway-proxy` у `agentgateway-system`, стоїть між агентами і всім, що вони викликають. Він має два listeners:

| Listener | Адреса всередині кластера | Обслуговує |
|---|---|---|
| `llm` | `http://agentgateway-proxy.agentgateway-system.svc.cluster.local/v1` | моделі: `/v1/chat/completions`, `/v1/responses`, `/v1/messages`, `/v1/models` |
| `mcp` | `http://agentgateway-proxy.agentgateway-system.svc.cluster.local:8080/mcp/<name>` | MCP-сервери: `kagent-tools`, `kagent-api`, `langfuse` |

Два види ключів:

| Ключ | Де | Хто його тримає |
|---|---|---|
| ключ провайдера | Secret `llm-secret` у `agentgateway-system` | лише gateway. Він додає ключ до виклику, який пересилає |
| **virtual key** | Secret `agentgateway-virtual-keys` у `kagent` (бік gateway: `virtual-keys` в `agentgateway-system`) | kagent. Він відкриває gateway і більше нічого |

Обидва Secrets із virtual keys створює всередині кластера Job `sso-secrets`. Нічого з цього немає в Git.

## Кроки

1. Прочитайте об'єкти:
   ```bash
   kubectl --context kind-platform get gateway,agentgatewaymodel,agentgatewaybackend,agentgatewaypolicy -n agentgateway-system
   ```
   - `AgentgatewayModel` `default` відповідає `*`: кожна назва моделі, яку не забрала інша модель, іде до провайдера, обраного під час bootstrap.
   - `AgentgatewayBackend` `mcp-*`: по одному на MCP-сервер.
   - `AgentgatewayPolicy` `virtual-keys`: жодного виклику без ключа. `tracing`: один span на виклик до OTel Collector.
2. Прочитайте, як kagent користується gateway:
   ```bash
   kubectl --context kind-platform get modelconfig default-model-config -n kagent -o yaml | sed -n '/^spec:/,/^status:/p'
   kubectl --context kind-platform get remotemcpservers -n kagent
   ```
   ModelConfig має gateway як `baseUrl` і називає virtual key (`apiKeySecret: agentgateway-virtual-keys`). Ключа провайдера в ньому немає.
3. Викличте gateway самі:
   ```bash
   ./test.sh
   ```
   Скрипт відкриває port-forward до обох listeners, викликає їх без ключа, а потім викликає listener моделей з virtual key `default`.
4. Відкрийте `http://agentgateway.localhost:8080/ui/` і знайдіть listeners та моделі, які ви щойно викликали.

## Очікуваний вивід

```
1. models, no key:        HTTP 401   (expect 401)
2. MCP, no key:           HTTP 401   (expect 401)
3. models, virtual key:   <N> model names
4. chat, virtual key, model <your model>:
Hello, how are you today?
```

`<N>` і модель залежать від вашого провайдера.

## Checkpoint

Вивід `./test.sh`: два рядки `401` без ключа і відповідь моделі з virtual key. Ключем провайдера ви не користувалися жодного разу.

## Усунення проблем

| Симптом | Що робити |
|---|---|
| Рядок 4 друкує помилку JSON, а не речення | Gateway вас пропустив і передав те, що відповів провайдер. Прочитайте повідомлення: неправильний або відсутній ключ провайдера чи модель, якої провайдер не обслуговує. Запустіть `bootstrap.sh` знову з правильним ключем або без `LLM_MODEL` |
| Рядки друкують `000` або `curl: (7) Failed to connect` | Port-forward не стартував. Порти `18480` і `18481` мають бути вільні на вашій машині, а `kubectl --context kind-platform get gateway agentgateway-proxy -n agentgateway-system` має показувати `PROGRAMMED True` |
