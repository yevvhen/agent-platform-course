# L2.5 Bonus: pi-go v0.4.8 як `byo` harness

> Переклад з `README.md` (англійська, джерело). Технічні терміни, код, команди, шляхи та імена CRD/полів лишаються англійською.
> — Local deploy (macOS arm64, kind), kagent v1.0.1, fork v1.0.1, agentgateway v1.8.1. English: [README.md](README.md). Індекс: [../README.uk.md](../README.uk.md).
> Не запускали: чи отримує `byo` runtime MCP tools з template. pi-go `v0.4.8`, pin у `course/platform/platform-lock.json` з 2026-12-15; прогін 2026-12-11 був на `v0.4.6`, а `v0.4.8` не запускали (відрізняється лише image: його варіант `linux/amd64` тепер містить amd64 binaries). Це додаткова вправа, а не лаба з оцінкою.

## Goal

Запустити агента, якого ви не писали (pi-go, Go coding agent на ADK Go), за контрактом `byo` з L2.3 і заповнити gap checklist: чим сторонній агент відрізняється від контракту?

## Що вже є в Platform

pi-go — опція Platform, типово вимкнена. `HARNESS_PI_GO=true` для `bootstrap.sh` (shell або `.env`) додає Harness `pi-go`, AgentTemplate `pi-go` і чотири EgressPolicies у `kagent` (`course/platform/components/harnesses/templates/pi-go.yaml`). Цій лабі ця опція не потрібна, і тих об'єктів вона не чіпає: `harness-pi-go.yaml` — копія під власними іменами (`day2-pi-go`), тож ви можете прочитати й змінити кожне поле.

|  | Опція Platform | Файл цієї лаби |
|---|---|---|
| Імена | Harness і AgentTemplate `pi-go` | Harness, Agent і EgressPolicy `day2-pi-go...` |
| Хто керує | ArgoCD (ручну зміну буде відкочено) | ви, через `kubectl apply` |
| Image | `harnesses.piGo.image` у lock-файлі | той самий digest, записаний у файлі |
| Tools | два MCP-сервери kagent в AgentTemplate | немає |

## Що знадобилося сторонньому `byo` image (бачили на Platform, 2026-12-10 і 2026-12-11)

- **Без збірки image.** Image опубліковано і закріплено за digest у lock-файлі, він тягнеться з `ghcr.io`, тож registry цій лабі не потрібен.
- **Адреса task store.** Без `KAGENT_TASK_STORE_ADDRESS` pi-go тримає tasks у пам'яті, і кожен turn закінчується `task not found`.
- **Маршрут до моделі.** kagent v1.0.1 не дає `byo` runtime жодного ModelConfig; тоді pi-go шукає Ollama на `localhost`, і task падає. `PI_MODEL=openai/<model>` і `PI_BASE_URL` називають gateway Platform. Модель одна для всіх Agents на цьому Harness.
- **Egress.** Actor резолвить лише ті хости, які названо в його EgressPolicies: gateway і controller.
- **Жодного ключа в Harness.** Ключ провайдера тримає gateway. Virtual key gateway додає egress kagent для ModelConfig, який називає Agent.
- **Ще не працює:** Agent на pi-go не використав MCP tools свого AgentTemplate. Чи `byo` runtime взагалі отримує список tools, не перевіряли.

## Steps

Робоча тека: `cd course/Day2/labs/L2.5-pi-go-byo`. Близько 20 хвилин; перший старт тягне image.

1. Прочитайте модель, яку віддає ваша Platform, і застосуйте файл з нею:

   ```bash
   MODEL="$(kubectl get modelconfig default-model-config -n kagent -o jsonpath='{.spec.model}')"
   echo "$MODEL"
   sed "s|REPLACE_MODEL|$MODEL|" harness-pi-go.yaml | kubectl apply -f -
   kubectl wait --for=condition=Ready agent/day2-pi-go -n kagent --timeout=420s
   ```

   **Expected:** `agent.api.kagent.dev/day2-pi-go condition met`; Agent став Ready за 25 с після apply. Якщо ні: `kubectl get agent day2-pi-go -n kagent -o jsonpath='{range .status.conditions[*]}{.type}={.status} {.message}{"\n"}{end}'`.

2. Чат, двічі в одній Session:

   ```bash
   K=../../../platform/bootstrap/kagent-cli.sh
   SID="$($K agent session create --agent day2-pi-go --output-format json | jq -r .session.id)"
   $K agent invoke --session "$SID" --task "Remember the word pelican. Reply with OK." --stream
   $K agent invoke --session "$SID" --task "Which word did I ask you to remember?" --stream
   ```

   **Expected:** перша відповідь — `OK`; друга: `You asked me to remember the word pelican.` Між двома turns Actor призупинено: `kubectl ate get actors -a kagent` показує `session-<SID>` як `ACTOR_STATE_SUSPENDED`.

3. Відкрийте `http://langfuse.localhost:8080` і знайдіть два виклики моделі. **Expected:** spans сервісу `agentgateway-proxy` (`POST /v1/chat/completions`) для викликів моделі і жодного span від самого pi-go. Запишіть, які spans бачите.

4. Аудит секретів: прочитайте Harness (`kubectl get harness day2-pi-go -n kagent -o yaml`). **Expected:** `env` містить лише `KAGENT_TASK_STORE_ADDRESS`, `PI_MODEL` і `PI_BASE_URL`. Ключа немає.

5. Заповніть checklist, потім приберіть за собою:

   ```bash
   kubectl delete -f harness-pi-go.yaml --ignore-not-found
   ```

## Gap checklist (заповніть)

| Contract item | Pass / fail / unknown | Note |
|---|---|---|
| Digest-pinned image + явна command |  |  |
| Bootstrap bundle спожито (`/config`) чи проігноровано |  |  |
| Виклики TaskStore успішні (task знайдено на другому turn) |  |  |
| `/readyz` на 8081 лише після того, як A2A слухає |  |  |
| Розмова переживає suspend |  |  |
| Трафік моделі йде через agentgateway (span у Langfuse) |  |  |
| Власна telemetry агента доходить до Langfuse |  |  |
| Egress: резолвляться лише хости з EgressPolicy |  |  |
| MCP tools з template доходять до runtime |  |  |

## Troubleshooting

| Symptom | Likely cause |
|---|---|
| `ollama not reachable at localhost:11434`, task `TASK_STATE_FAILED` | на Harness немає `PI_MODEL` або `PI_BASE_URL` |
| `no such host` для gateway | Agent не називає EgressPolicy |
| `task not found` (gRPC status 5) | немає `KAGENT_TASK_STORE_ADDRESS` або origin controller відсутній в EgressPolicy |
| HTTP 401 від gateway | у виклику немає virtual key: template Agent не називає ModelConfig |
| `Agent does not have a ready prepared revision` | Agent видалили і створили знову; почніть нову Session |

## What was run

Запущено 2026-12-11 ([запис]), кроки як написано.

| Step | Result |
|---|---|
| 1 apply, wait | Agent Ready за 25 с після apply (image підтягнуто з `ghcr.io`) |
| 2 два turns, одна Session | `OK`; Actor призупинено між turns; друга відповідь назвала `pelican` |
| 3 Langfuse | spans gateway для викликів моделі; жодного span від самого pi-go |
| 4 аудит секретів | `env` містить лише `KAGENT_TASK_STORE_ADDRESS`, `PI_MODEL`, `PI_BASE_URL` |
| 5 cleanup | усі об'єкти лаби видалено |

Не запускали: чи отримує `byo` runtime MCP tools з template; Codespace, Linux, `amd64`.
