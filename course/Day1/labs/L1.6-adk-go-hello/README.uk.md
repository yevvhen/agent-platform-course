# L1.6 — Той самий агент на ADK Go (необов'язково)

> Переклад з `README.md` (англійською). Версії, команди та код ідентичні.

English: [README.md](README.md). Потрібно: [L1.1](../L1.1-kind-cluster/README.uk.md), Go `1.27.5` або новіший. Жоден наступний Day не залежить від цієї лаби.

## Мета

Написати hello-агента як код на ADK Go (`google.golang.org/adk/v2 v2.9.1`) і запустити його на своїй машині проти gateway Platform: модель, prompt, один tool і жодного ключа провайдера в процесі.

## Навіщо

YAML `Agent` покриває типовий випадок. Коли потрібен код (власні tools, workflow graphs, власний runtime), ви пишете його на ADK Go, а на Day 2 запускаєте цей код на Platform як `byo` Harness. Власний runtime kagent побудований на тому самому ADK.

## Кроки

1. Прочитайте [main.go](main.go): `openaimodel.ClientConfig.BaseURL` спрямовує клієнт OpenAI на gateway, а `functiontool.New` перетворює функцію Go на tool.
2. Зробіть gateway доступним зі своєї машини і візьміть virtual key ([L1.3](../L1.3-agentgateway/README.uk.md)):
   ```bash
   kubectl --context kind-platform port-forward -n agentgateway-system svc/agentgateway-proxy 8081:80 &
   export OPENAI_BASE_URL=http://127.0.0.1:8081/v1
   export OPENAI_API_KEY="$(kubectl --context kind-platform get secret agentgateway-virtual-keys -n kagent -o jsonpath='{.data.default}' | base64 -d)"
   export OPENAI_MODEL="$(kubectl --context kind-platform get modelconfig default-model-config -n kagent -o jsonpath='{.spec.model}')"
   ```
   `OPENAI_API_KEY` — це лише назва, яку читає клієнт OpenAI. Значення — virtual key від gateway, а не ключ провайдера.
3. Запустіть і запитайте про кластер:
   ```bash
   go run . console
   ```
   Введіть `Tell me about the cluster named kagent`. Вихід — Ctrl-D.
4. Зупиніть port-forward: `kill %1`.
5. Порівняйте з L1.4: що дав вам об'єкт `Agent`, чого немає в цієї програми? (Session з історією, snapshot, sandbox, trace, пов'язаний із Session.)

## Очікуваний вивід

```
User -> Tell me about the cluster named kagent
Agent -> The cluster **kagent** has 1 control-plane node, is a kind cluster, and uses gVisor workers.
```

Факти у відповіді походять із tool `describe_cluster`, а не з моделі.

## Checkpoint

Консоль відповідає текстом із `describe_cluster`, і ви не експортували жодного ключа провайдера.

## Усунення проблем

| Симптом | Що робити |
|---|---|
| `set OPENAI_BASE_URL ...` або `set OPENAI_MODEL ...` | Експортуйте змінні кроку 2 в тому самому терміналі |
| HTTP 401 | `OPENAI_API_KEY` порожній або це не virtual key цього кластера; повторіть крок 2 |
| `connection refused` | Port-forward із кроку 2 не працює |
| `go: go.mod requires go >= 1.27.5` | Встановіть Go `1.27.5` або новіший ([L1.0](../L1.0-tools/README.uk.md)) |
