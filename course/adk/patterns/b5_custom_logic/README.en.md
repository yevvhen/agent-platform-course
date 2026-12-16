# B5 · Custom Logic

> Translation of [README.md](README.md) (Ukrainian, the source).

**Who decides the next step:** code · **Category:** B · deterministic orchestration

Orchestration in ordinary Go code (loops, conditions, error handling) inside
a dynamic node. At the same time every child run stays durable and
visible: the successful activations of children are cached and skipped on resume.

```
Start → checkout (DynamicNode) ──RunNode──→ price_line ×N (one per line)
                               → notify (LlmAgent)
```

## Run

```bash
go run .                                        # scenario demo, no key
go run . -input "ORD-7: 1x gizmo, 0x widget"    # no valid line — the order fails
go run . -live                                  # notify on the Platform model through the gateway
go run . console                                # dialog in the console
go run . web api webui                          # Web UI on http://localhost:8080/ui/
```

Expected trace of the offline demo:

```
⚙️  price_line ⇒ {"sku":"widget","cents":900}
⚙️  price_line ⇒ {"sku":"gadget","cents":1299}
⚙️  price_line ⇒ {"sku":"widget","cents":450}
⚙️  checkout ⇒ {"order":"ORD-9","total_cents":2649,"lines_ok":3,"skipped":["line 3: unknown sku \"unobtainium\""]}
🤖 notify: Order confirmed. Details: {…}
```

## Go primitives (ADK Go v2.5.0)

| Primitive | Role in the demo |
|---|---|
| `workflow.NewDynamicNode[IN,OUT](name, fn, cfg)` | `checkout`; the body has the type `workflow.DynamicFn[IN,OUT]` |
| `workflow.RunNode[OUT](ctx, child, input, opts…)` | runs `price_line` for each line |
| `workflow.WithRunID(id)` | a stable identity of the child (`price_line@line-2`) — idempotent replay |
| `workflow.ErrNodeFailed` | the wrapper of a child's error that the parent sees |

Go has no type named `DynamicNode`: the constructor returns `workflow.Node`.

## When to take it

A real business process branches in a way that makes a static DAG ugly.
A dynamic node lets you write the loop as ordinary code and not lose durable
execution.

## When not to take it

When a static graph expresses it clearly. Take B5 when the graph already gets in the way, and
not before: you lose the property "look at the graph — see the flow".

## What to look at in the code

- Error handling is ordinary Go: an invalid line is skipped, the order
  goes on; if no line is left, the node returns an error.
- Each skipped line says **why** (`reason`). A nuance of v2.5.0: `RunNode` does not
  keep the error chain of the child — `errors.Is(err, errUnknownSKU)` gives `false`,
  only `workflow.ErrNodeFailed` is kept, and the text of the child's error is glued into
  the message.
- `RerunOnResume` for dynamic nodes is `true` by default: after
  resume the body runs again, so side effects must be in children with
  `WithRunID` (their result is taken from the cache), not in the body itself.
- `RunNode` can be called only from the body of a dynamic node; outside it —
  `workflow.ErrInvalidRunNodeContext`.

As of 09/2026 · `google.golang.org/adk/v2 v2.5.0`
