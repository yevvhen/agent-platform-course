# Лабораторні Day 3: керований трафік, безпека підприємства, розширення

> Переклад з `README.md` (джерело: англійська). Технічні терміни, команди й імена CRD лишаються англійською.

відповідно до прийнятих ADR (docs/adr/): ADR-0001 (Day 1 встановлює всю Platform; Day 3 нічого не встановлює), ADR-0004 (Keycloak operator, realm через Git), ADR-0008 (GA pin), ADR-0012 (без Istio), ADR-0013 (egress за замовчуванням), ADR-0017 (лаба за розділом 6 книги), ADR-0019 (сфокусований чотириденний обсяг). Pin: kagent `v1.0.1` / fork `kagent-dev/substrate v1.0.1` / agentgateway `v1.8.1` / kind `v0.33.0` з node `v1.37.0`. Pins доповнено 2026-12-07; `AGENTS.md` і lock-файл містять їх. Час: Europe/Prague.

`platform.sh`, `versions.env`, скриптів перевірки й CI не існує, адаптер курсу для L3.6 не збудований; усі команди вводяться вручну. Нічого не запускалося на кластері. Локально 2026-11-15 *було* виконано: `go vet` + `go build` + smoke-тест MCP-сервера через curl (L3.2) та `go build` A2A-клієнта (L3.5); усі YAML і JSON парсяться.

## Оновлення 2026-12-04 — що перший записаний прогін змінює для Дня 3

- **«День 3 нічого не встановлює» поки що неправда.** Platform repo ([`course/platform/`](../../platform/README.uk.md)) встановлює agentgateway, але **не Keycloak**. L3.3 і кожному кроку з SSO нема чого налаштовувати, доки Keycloak не додано до Platform repo.
- **Об'єкти gateway існують і прийняті**: Gateway `agentgateway-proxy` (Programmed), `AgentgatewayBackend` `openai` з `policies.auth.secretRef` (Accepted), HTTPRoute `openai` для `/v1/chat/completions` і `/v1/responses`, усі в `agentgateway-system`. Жодного запиту через них не надсилали: у прогоні не було ключа провайдера.
- **Справжній default-deny для навчання.** Чарт `substrate` ставить на `ate-system` десять NetworkPolicies, першою — `default-deny-ingress`. Прогін на неї наткнувся: база CloudNativePG у цьому namespace була недосяжна, `ate-api-server` завис без рядка в лозі та не пройшов startup probe, доки не додали NetworkPolicy для бази. Це коротка правдива історія для блоку про egress і політики.
- **Умова Agent `EgressPoliciesApplied`** існує і мала текст "All requested egress grants are admitted" на тестовому Agent, чиє єдине джерело — Service gateway. Чи дістається потім Actor до цього Service.
- **Ще немає в Platform repo:** правил ADR-0013 (жодного wildcard `EgressPolicy`, NetworkPolicy для `169.254.169.254/32`) і жодного `RemoteMCPServer`.

## Індекс

| Лаб | Тема | Потрібно | Пропуск |
|---|---|---|---|
| [L3.1](L3.1-llm-routing/README.uk.md) | Маршрутизація між провайдерами й failover в agentgateway (standalone + Kubernetes) | binary agentgateway або k8s-режим, 2 ключі провайдерів | Прочитайте конфіги; Day 4 від цього не залежить |
| [L3.2](L3.2-go-mcp-server/README.uk.md) | Go MCP-сервер, образ за digest, `RemoteMCPServer`, allowlist інструментів | Go, Docker, registry, kagent з Day 1 | Лише локальна частина 1 |
| [L3.3](L3.3-keycloak-authz/README.uk.md) | Keycloak (уже працює): ролі й клієнти через Git, JWT + CEL-авторизація кожного інструмента, SSO для UI — читання | L3.1 (k8s Gateway), L3.2 | Пропустіть частину 3 (SSO) |
| [L3.6](L3.6-credential-brokering/README.uk.md) | **Нова.** Credential brokering на egress gateway: Secret, потім Actor JWT, 401 → 201 → 403, політика йде за Actor. Workload-ідентичність поруч із людською з L3.3. Варіант OpenBao — бонус (запропонована L3.7) | адаптер курсу (**не збудований**), Substrate з Day 1 | Прочитайте таблицю walkthrough; незалежна від L3.1-L3.5 |
| [L3.7](L3.7-adk-workflow-governed/README.uk.md) | **Нова.** ADK Go workflow на керованій Platform: вузол інструмента через gateway, відхилений виклик, що маршрутизується у вузол відмови, guard `BeforeToolCallback`, вузол схвалення людиною перед `purge-cache`. Частина 1 працює офлайн (`go test`, повторно 2026-12-07, `observed 2026-12-07, macOS arm64`: 9 з 9 проходять; живого режиму за задумом немає, тож запуску на Platform не було; [нотатка про прогін]); частина 2 — дизайн | L3.2, L3.3 частина 1, L2.4; частина 2 також патерн `byo` з L2.3 | Лише частина 1; незалежна від L3.1, L3.4-L3.6
| [L3.4](L3.4-egress-sandbox/README.uk.md) | `EgressPolicy`, `SandboxTemplate`, `kagent sandbox`; правила egress Platform і чому; перевірки **known gaps** (egress loopback, resume timeout) | kagent з Day 1 | Незалежна |
| [L3.5](L3.5-a2a-client/README.uk.md) | A2A-клієнт через gateway (curl + Go) | токени з L3.3, Agent з Day 1 | Незалежна; Go-клієнт можна спрямувати прямо на kagent в insecure-режимі |

Порядок залежностей: L3.2 → L3.3 → L3.5, а також L3.2 + L3.3 частина 1 → L3.7. L3.1, L3.4 і L3.6 самостійні (L3.6 краще йде одразу після L3.3). Невдала лаба не блокує Day 4. L3.1-L3.6 зберігають свої ID; L3.7 — наступний вільний ID (варіант OpenBao, раніше запропонований як L3.7, тепер буде L3.8; `L3.6-credential-brokering/README.md` досі каже L3.7, доки його власник не виправить).

**Блок Extensions**: живий слот — лише демо kagent як MCP-сервера (`list_agents`, `invoke_agent`). Решта Extensions (L3.2 як розширення, `SandboxTemplate` у L3.4, `byo`, кейс `mcp-desktop-demo`) переходить у bonus pack. L3.2 і L3.4 зберігають ID і лишаються домашніми: L3.2 — перший крок ланцюжка L3.2 → L3.3 → L3.5, а L3.4 містить правила egress і дві перевірки **known gaps**. Пункт пропозиції «A2A переходить на Day 4» **не** прийнято: A2A лишається в Day 3 (L3.5). Нова таблиця на 180 хвилин із новим розділом 4d (ADK Workflows на керованій Platform, L3.7) — у `Lecture.uk.md`.

**Tenancy**: подається як короткий концептуальний розділ з одним письмовим checkpoint у лекції (4c); лабораторної немає. Один namespace на команду, `allowedNamespaces`, owned-resource RBAC kagent. Аудит RBAC контролера — матеріал для читання.

**Istio**: лише теорія. Жодна лаба не встановлює mesh і не потребує його.

## Передумови

- Стан Day 1: повна Platform працює у вашому Learner environment (Local deploy або Codespace) зі свого Platform repo через ArgoCD: kind `v0.33.0` / node `v1.37.0`, kagent, Agent Substrate, agentgateway, Keycloak з realm `course`, CNPG, S3-сховище, Langfuse. Day 3 **нічого не встановлює**. Якщо компонента бракує, виправте Platform repo і виконайте sync; не ставте вручну.
- Інструменти: `kubectl`, `helm >= 3.12`, `jq`, `openssl`, `curl`; для L3.2 `docker` (buildx), `crane` і Go `1.27.5`+; для standalone-варіантів binary `agentgateway` `v1.8.1` (за потреби зберіть з тега).
- Секрети лише через змінні середовища або Kubernetes Secrets. Паролі та client secrets Keycloak походять із налаштування Keycloak на Platform і живуть тільки в кластері. Усе з позначкою `DEV ONLY` / `LAB ONLY` не використовуйте повторно.

## Нічого встановлювати: перевірте, що лишила Day 1
Day 3 налаштовує Layers, які вже працюють.
```bash
kubectl -n argocd get applications            # кожен застосунок Platform Synced і Healthy
kubectl -n agentgateway-system get pods       # керований gateway курсу (не atenet-router / atenet-egress)
kubectl get keycloak,keycloakrealmimport -A   # ресурси Keycloak Operator (ADR-0004)
```
- **agentgateway** `v1.8.1` встановлює ArgoCD. Не виконуйте `helm upgrade -i agentgateway...` і ніколи не використовуйте чарт `0.0.0-latest-dev` з документації. Це **курсовий** керований gateway; не плутайте його з data plane самого Substrate (`atenet-router`, `atenet-egress`).
- **Keycloak** `26.8.2` через Keycloak Operator; realm створено `KeycloakRealmImport`, подальші зміни йдуть через keycloak-config-cli. L3.3 змінює роль через Git. `L3.3-keycloak-authz/keycloak/install.sh` **замінений** встановленням через operator і не запускається. 26.8.2 — GA-реліз безпеки; кількість CVE дивіться в `research/identity/2026-11-11-keycloak-26.8.2-security-release.uk.md`; не цитуйте "17 high/critical" як офіційний факт.
- **Кожен Client app** (pi-bot, kagent-mobile) має власний PKCE-клієнт у тому самому realm: лише згадка.
- **Egress за замовчуванням**: жодного `*` у `EgressPolicy`, а NetworkPolicy блокує `169.254.169.254/32`. L3.4 вчить, чому.

### Go

Go `1.27.3` (так заявлено в `go/go.mod` kagent `v1.0.1`). MCP Go SDK `github.com/modelcontextprotocol/go-sdk v1.8.0` (версія, яку лінкує kagent; тег перевірено через `git ls-remote`). A2A SDK `github.com/a2aproject/a2a-go/v2 v2.7.0` (так само). ADK Go: kagent `v1.0.1` лінкує `google.golang.org/adk/v2 v2.6.0` (виправлення до facts-нотатки, де було `v2.5.0`); останній тег `v2.7.1`; ADK Go використовує лише L3.7 (`v2.6.0`, офлайн-частина 1 observed locally 2026-12-07).

## Очищення
Видаляйте лише те, що додали лаби. Ніколи не видаляйте компоненти Platform (Keycloak, agentgateway, kagent): вони належать Platform repo, і ArgoCD їх відновить.
```bash
kubectl -n kagent delete -f L3.2-go-mcp-server/k8s/ --ignore-not-found
kubectl -n kagent delete remotemcpserver course-tools-gw --ignore-not-found
kubectl -n kagent delete agenttemplate,agent tools-demo --ignore-not-found; kubectl -n kagent delete agent tools-demo-pypi --ignore-not-found
kubectl -n kagent delete sandboxtemplate py-tools; kubectl -n kagent delete egresspolicy pypi ticket-api --ignore-not-found
```
L3.3: відкотіть зміну ролі у Platform repo й виконайте sync. L3.6: видаліть Actors (видалення Actor видаляє і його egress policy; кроки в її README). Приберіть рядок для хоста Keycloak з `/etc/hosts`, якщо додавали.
