# Course drafts by Day

draft, updated 2026-11-27 to the ADRs in `docs/adr/`, which override this folder and `PLAN.md`. Stack: kagent `v1.0.1`, fork `kagent-dev/substrate v1.0.1`, agentgateway `v1.8.1`, kind `v0.33.0` with node `v1.37.0` (fallback: kind `v0.31.0` with node `v1.35.0`). The dated pin proposal is still to be written. Slide and diagram changes are pending: see `DayN/SLIDE-TODO-2026-11-27.md`.
**Ukrainian:** [README.uk.md](README.uk.md).

Start with [PLAN.md](PLAN.md): research summary, skills review, materials review, Day table, file contract and open questions. Facts behind the labs: GA-STACK-FACTS-2026-11-15.

| Day | Lecture | Slides | Labs |
|---|---|---|---|
| 1 — Platform foundations and the first sandboxed agent | [Lecture.md](Day1/Lecture.md) · [UK](Day1/Lecture.uk.md) | [slides.html](Day1/slides.html) | [labs/](Day1/labs/README.md) |
| 2 — Substrate internals, own harness on ADK Go, workflows | [Lecture.md](Day2/Lecture.md) · [UK](Day2/Lecture.uk.md) | [slides.html](Day2/slides.html) | [labs/](Day2/labs/README.md) |
| 3 — Governed traffic, security, extensions | [Lecture.md](Day3/Lecture.md) · [UK](Day3/Lecture.uk.md) | [slides.html](Day3/slides.html) | [labs/](Day3/labs/README.md) |
| 4 — Observability, evals, operations, capstone | [Lecture.md](Day4/Lecture.md) · [UK](Day4/Lecture.uk.md) | [slides.html](Day4/slides.html) | [labs/](Day4/labs/README.md) |

## ADK reference

[adk/](adk/README.md): ADK Go reference pages in the look of the slides (the SDK map, workflow graphs, 1.x vs 2.x, 35 architectures, the pattern catalog) and 18 runnable pattern examples in Go. Background for the ADK blocks of Days 2 to 4.

## Slides

Open `DayN/slides.html` in a browser. Keys: `→` or Space reveals the next step and then moves on, `←` goes back, `N` speaker notes (Ukrainian), `R` replays an animated diagram, `F` fullscreen, `P` print to PDF (one slide per page, everything fully built). `#12` in the URL opens slide 12. Look, tokens, motion and diagram rules: [`design-system/`](design-system/README.md) (kagent.dev look); gallery: [`design-system/index.html`](design-system/index.html). Diagrams build with `diagrams/build.sh`.
