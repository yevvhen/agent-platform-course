# Довідкові сторінки ADK Go і запускні патерни

> Переклад з `README.md` (англійська, джерело). Технічні терміни, код, команди, шляхи лишаються англійською.

English: [README.md](README.md). Назад до курсу: [../README.uk.md](../README.uk.md).

Довідковий матеріал до блоків ADK у Днях 2-4. Тут немає лаб: читайте сторінки поруч із лекціями і запускайте патерни, коли хочете побачити один у роботі.

Джерело: репозиторій власника курсу `dimetron/ai-ae-labs` (`docs/adk` і `demo/3_adk2_patterns`), commit `ac6c50b` від 2026-10-29. Імпортовано 2026-12-11 скриптами `tools/import-adk-docs.py` і `tools/import-adk-patterns.py`; щоб оновити, запустіть їх знову.

## Pages

Відкрийте сторінку в браузері. Клавіші: `→` або пробіл — далі, `←` — назад, `O` — огляд, `F` — на весь екран. Сторінки використовують design tokens курсу (`../assets/tokens.css`), тож виглядають як слайди.

| Сторінка | Що це | Мова |
|---|---|---|
| [adk-go-2x-cheatsheet.uk.html](adk-go-2x-cheatsheet.uk.html) | карта SDK: 14 модулів, по одному на пакет (agents, workflow, tools, sessions, events, models, runners, callbacks, memory, artifacts, skills, planners, telemetry, evaluation) | українська · [English](adk-go-2x-cheatsheet.html) |
| [adk-go-workflows.html](adk-go-workflows.html) | рушій графів workflow від початку до кінця: вузли, з'єднання, дані, маршрути, крок людини, міграція | англійська |
| [adk-1-vs-2.html](adk-1-vs-2.html) | що змінилося від ADK 1.x до 2.x: від дерева агентів до графа | англійська |
| [adk-35-architectures.html](adk-35-architectures.html) | 35 агентних архітектур, відображених на пакет workflow ADK Go | англійська |
| [adk-2x-pattern-catalog.uk.html](adk-2x-pattern-catalog.uk.html) | каталог із 16 патернів, упорядкований за тим, хто вирішує наступний крок; теорія до `patterns/` | українська |

**Читайте рядок з версією на кожній сторінці.** Сторінки — датовані знімки: їх звіряли з ADK Go `v2.2.0` у серпні 2026, і вони про це кажуть. Власний код курсу використовує ADK Go `v2.9.1` (Go `1.27.5`). Імена пакетів і типів стабільні між цими версіями в тому обсязі, в якому їх використовують лаби курсу; усе інше на сторінці правдиве для версії, яку вона називає. Фраза на кшталт «цей репозиторій» на сторінці означає репозиторій-джерело, а не цей.

## Patterns

[patterns/](patterns/README.md) містить 16 патернів з каталогу і два додатки як запускний Go-код, кожен у власній теці з тестом і README ([English](patterns/README.en.md)).

```bash
cd course/adk/patterns
go run ./b4_conditional_route          # scripted demo, offline: no key, no network
go test ./...                          # all 19 packages
```

- Тека є окремим Go-модулем на ADK Go `v2.9.1` і Go `1.27.5`. У джерелі приклади писалися під `v2.5.0`; імпорт додає один метод, якого вимагає новіший інтерфейс `model.LLM`.
- `-live` використовує модель вашої Platform через agentgateway: `MODEL_NAME`, `OPENAI_BASE_URL` і virtual key в `OPENAI_API_KEY`. Команди є в README патернів. Без ключа gateway відповідає `401 Unauthorized`.

## What was run

Запущено 2026-12-11, macOS arm64, Go 1.27.5 (одна машина, один запуск):

| Перевірка | Результат |
|---|---|
| `go build`, `go vet`, `go test -race ./...` у `patterns/` | 19 пакетів проходять |
| scripted demo кожного прикладу, офлайн | 18 із 18 завершуються з кодом 0 |
| `-live` через gateway Platform (`b4_conditional_route`, `a1_single_agent`) | обидва відповіли; без virtual key: 401 |
| шість сторінок, відрендерених у Chrome | завантажуються і показують кольори та шрифти курсу |

Не запускалось: режими `console` і `web api webui` прикладів; `-live` для решти 16 прикладів; твердження сторінок проти ADK Go `v2.9.1`.

## Not translated yet

`adk-go-workflows.html`, `adk-1-vs-2.html` і `adk-35-architectures.html` є лише англійською; `adk-2x-pattern-catalog.uk.html` є лише українською.
