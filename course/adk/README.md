# ADK Go reference pages and runnable patterns

Ukrainian: [README.uk.md](README.uk.md). Back to the course: [../README.md](../README.md).

Background material for the ADK blocks of Days 2 to 4. Nothing here is a lab; read the pages beside the lectures and run the patterns when you want to see one work.

Source: the course owner's repository `dimetron/ai-ae-labs` (`docs/adk` and `demo/3_adk2_patterns`), commit `ac6c50b` of 2026-10-29. Imported on 2026-12-11 with `tools/import-adk-docs.py` and `tools/import-adk-patterns.py`; run them again to update.

## Pages

Open a page in a browser. Keys: `→` or Space next, `←` back, `O` overview, `F` fullscreen. They use the course design tokens (`../assets/tokens.css`), so they look like the slides.

| Page | What it is | Language |
|---|---|---|
| [adk-go-2x-cheatsheet.html](adk-go-2x-cheatsheet.html) | the map of the SDK: 14 modules, one per package (agents, workflow, tools, sessions, events, models, runners, callbacks, memory, artifacts, skills, planners, telemetry, evaluation) | English · [Ukrainian](adk-go-2x-cheatsheet.uk.html) |
| [adk-go-workflows.html](adk-go-workflows.html) | the workflow graph engine end to end: nodes, wiring, data, routes, the human step, migration | English |
| [adk-1-vs-2.html](adk-1-vs-2.html) | what changed from ADK 1.x to 2.x: from a tree of agents to a graph | English |
| [adk-35-architectures.html](adk-35-architectures.html) | 35 agentic architectures mapped onto the ADK Go workflow package | English |
| [adk-2x-pattern-catalog.uk.html](adk-2x-pattern-catalog.uk.html) | the catalog of 16 patterns, ordered by who decides the next step; the theory behind `patterns/` | Ukrainian |

**Read the version line on each page.** The pages are dated snapshots: they were checked against ADK Go `v2.2.0` in August 2026 and say so. The course's own code uses ADK Go `v2.9.1` (Go `1.27.5`). Package and type names are stable across those versions as far as the course's labs use them; anything else on a page is true for the version the page names. A phrase such as "this repo" on a page means the source repository, not this one.

## Patterns

[patterns/](patterns/README.en.md) holds 16 patterns from the catalog and two extras as runnable Go, each in its own folder with a test and a README ([Ukrainian](patterns/README.md), the source).

```bash
cd course/adk/patterns
go run ./b4_conditional_route          # scripted demo, offline: no key, no network
go test ./...                          # all 19 packages
```

- The folder is its own Go module on ADK Go `v2.9.1` and Go `1.27.5`. In the source the examples were written for `v2.5.0`; the import adds one method the newer `model.LLM` interface requires.
- `-live` uses your Platform's model through agentgateway: `MODEL_NAME`, `OPENAI_BASE_URL` and a virtual key in `OPENAI_API_KEY`. The commands are in the patterns README. Without the key the gateway answers `401 Unauthorized`.

## What was run

Run on 2026-12-11, macOS arm64, Go 1.27.5 (one machine, one run):

| Check | Result |
|---|---|
| `go build`, `go vet`, `go test -race ./...` in `patterns/` | 19 packages pass |
| the scripted demo of every example, offline | 18 of 18 exit 0 |
| `-live` through the Platform's gateway (`b4_conditional_route`, `a1_single_agent`) | both answered; without the virtual key: 401 |
| the six pages rendered in Chrome | they load and show the course colours and type |

Not run: `console` and `web api webui` modes of the examples; `-live` for the other 16 examples; the pages' statements against ADK Go `v2.9.1`.

## Not translated yet

`adk-go-workflows.html`, `adk-1-vs-2.html` and `adk-35-architectures.html` exist in English only; `adk-2x-pattern-catalog.uk.html` exists in Ukrainian only.
