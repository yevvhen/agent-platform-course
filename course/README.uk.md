# Чернетки курсу за днями

чернетка, оновлена 2026-11-27 відповідно до ADR у `docs/adr/`, які мають пріоритет над цією текою та `PLAN.md`. Стек: kagent `v1.0.1`, форк `kagent-dev/substrate v1.0.1`, agentgateway `v1.8.1`, kind `v0.33.0` з node `v1.37.0` (запасний варіант: kind `v0.31.0` з node `v1.35.0`). Датовану пропозицію щодо pin ще треба написати. Зміни слайдів і діаграм ще не зроблено: див. `DayN/SLIDE-TODO-2026-11-27.md`.
**English:** [README.md](README.md).

Почніть із [PLAN.uk.md](PLAN.uk.md): підсумок дослідження, огляд навичок, огляд матеріалів, таблиця днів, контракт файлів і відкриті питання. Факти, на яких стоять лаби: GA-STACK-FACTS-2026-11-15.

| День | Лекція | Слайди | Лаби |
|---|---|---|---|
| 1 — Основи платформи й перший агент у sandbox | [Lecture.uk.md](Day1/Lecture.uk.md) · [EN](Day1/Lecture.md) | [slides.html](Day1/slides.html) | [labs/](Day1/labs/README.uk.md) |
| 2 — Внутрішня будова Substrate, власний harness на ADK Go, workflows | [Lecture.uk.md](Day2/Lecture.uk.md) · [EN](Day2/Lecture.md) | [slides.html](Day2/slides.html) | [labs/](Day2/labs/README.uk.md) |
| 3 — Керований трафік, безпека, розширення | [Lecture.uk.md](Day3/Lecture.uk.md) · [EN](Day3/Lecture.md) | [slides.html](Day3/slides.html) | [labs/](Day3/labs/README.uk.md) |
| 4 — Спостережуваність, evals, експлуатація, capstone | [Lecture.uk.md](Day4/Lecture.uk.md) · [EN](Day4/Lecture.md) | [slides.html](Day4/slides.html) | [labs/](Day4/labs/README.uk.md) |

## ADK reference

[adk/](adk/README.uk.md): довідкові сторінки ADK Go у вигляді слайдів курсу (карта SDK, графи workflow, 1.x проти 2.x, 35 архітектур, каталог патернів) і 18 запускних прикладів патернів на Go. Довідка до блоків ADK у Днях 2-4.

## Слайди

Відкрийте `DayN/slides.html` у браузері. Клавіші: `→` або пробіл відкриває наступний крок, а потім гортає далі, `←` — назад, `N` — нотатки спікера (українською), `R` — повторити анімовану діаграму, `F` — повний екран, `P` — друк у PDF (один слайд на сторінку, усе вже побудоване). `#12` в URL відкриває слайд 12. Стиль, токени, рух і правила діаграм: [`design-system/`](design-system/README.uk.md) (стиль kagent.dev); галерея: [`design-system/index.html`](design-system/index.html). Діаграми збирає `diagrams/build.sh`.
