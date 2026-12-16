# C3 · Swarm

> Translation of [README.md](README.md) (Ukrainian, the source).

**Who decides the next step:** model · **Category:** C · the model chooses the next step

Several role agents argue on a shared "board" without a coordinator, until
all agree or until a hard limit on rounds stops the argument.

> **ADK Go v2.5.0 has no primitive for a swarm.** Here it is assembled by hand, as the
> catalog describes: a dynamic node with an ordinary Go loop, a shared board and
> `workflow.RunNode` for the turn of each role.

```
debate (DynamicNode) ⟲ round ≤ maxRounds (4):
    engineer → cost → designer      (each reads the board and writes to it)
    all AGREE? → consensus
```

## Run

```bash
go run .                                   # scenario demo, no key: consensus in round 2
go run . -input "Design a wall mount"      # another topic
go run . -live                             # the same configuration on the Platform model through the gateway
go run . console                           # dialog in the console
go run . web api webui                     # Web UI on http://localhost:8080/ui/
```

Expected trace of the offline demo:

```
🤖 engineer: engineer: PROPOSE 5 m cable, 32 A, liquid-free copper
🤖 cost: cost: PROPOSE 7 m is too expensive; cap at 5 m and 16 A
🤖 designer: designer: PROPOSE needs a holster and a coiled 5 m cable
🤖 engineer: engineer: AGREE 5 m coiled cable, 32 A, holster included
🤖 cost: cost: AGREE 5 m coiled cable, 32 A, holster included
🤖 designer: designer: AGREE 5 m coiled cable, 32 A, holster included
⚙️  debate ⇒ consensus in round 2: 5 m coiled cable, 32 A, holster included
```

## Go primitives (ADK Go v2.5.0)

| Primitive | Role in the demo |
|---|---|
| `workflow.NewDynamicNode[IN,OUT](name, fn, cfg)` | the body of the swarm is an ordinary Go loop of rounds |
| `workflow.RunNode[OUT](ctx, child, input)` | the turn of one role; works only inside a dynamic node (`ErrInvalidRunNodeContext`) |
| `workflow.NewAgentNode(agent, cfg)` | a role as a node; single-turn by default — sees only its own input |
| `maxRounds` (your code) | a hard cap — the framework does not set it |

## When to take it

The value is in the argument itself between roles with really conflicting goals (engineer,
cost, design). A tree ([C2](../c2_hierarchical_decomposition/)) cannot
represent an argument.

## When not to take it

Almost always. First try [D1](../d1_review_critique/) — it gives most of
the gain for a fraction of the price. A swarm is the most expensive and least reproducible
pattern of the catalog: here even offline it is 6 model calls (in the worst case —
`maxRounds × 3 = 12`).

## What to look at in the code

- `turnInput` — the board is the **only** shared context: roles do not read each other's
  sessions, only the text of the board.
- `debate` — the exit condition is deterministic (all wrote `AGREE`), and the cap is a
  safeguard independent of it. `TestSwarm` checks that a stubborn `cost`
  stops exactly at `maxRounds`.
- **Reproducibility.** The offline brains always converge in round 2. On a live model
  convergence is not guaranteed, and a specific run is almost impossible to repeat for
  debugging — tell the customer this before building a swarm.

As of 09/2026 · `google.golang.org/adk/v2 v2.5.0`
