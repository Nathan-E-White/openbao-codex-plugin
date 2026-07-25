# M1 Delivery Workflow

This workflow keeps a small security-sensitive plugin legible to both human and
agent implementers. GitHub Issues are the source of delivery intent; a pull request
is the evidence-backed proposal that closes one Work Item.

## Work Item lifecycle

```text
candidate → ready-for-agent → status:in-progress → pull request → merged / closed
```

`ready-for-agent` means the item is ready to start, not that it is currently being
worked. `status:in-progress` is the only claim signal; do not add a second competing
status mechanism. Remove it if work stops before completion.

## A Ready Work Item contains

- one operator-visible outcome and an explicit non-goal;
- a deep module, public interface, and public seam where applicable;
- executable acceptance evidence, including the selected testing labels;
- native `blocked by` relationships, not prose-only dependencies;
- its M1 milestone and development branch; and
- a bounded scope suitable for one implementation pull request.

The current execution issues already meet this standard. New work must meet it before
receiving `ready-for-agent`.

## Labels

Labels answer separate questions and should not be multiplied without a routing use.

| Family | Question answered |
| --- | --- |
| `area:*` | Which product surface owns this work? |
| `risk:*` | What kind of failure deserves review attention? |
| `test:*` | What additional evidence is mandatory? |
| `status:in-progress` | Is an implementer actively claiming it? |
| `ready-for-agent` | Is it specified well enough to begin? |

## Pull-request preparation

One pull request normally closes one Work Item. It uses the repository template and
links the issue with `Closes #…`. Before review, the author records exact commands
and outcomes, checks every applicable acceptance criterion, and identifies any
contract, schema, skill, dashboard, evidence, or documentation update.

Review asks four questions:

1. Did the change deliver the stated outcome without widening authority or scope?
2. Does the evidence actually exercise the issue's public seam and stated risk?
3. Are redaction, partial-truth, and refusal behavior preserved?
4. Does the change leave a clean handoff: current documentation, reproducible
   evidence, and no hidden follow-up necessary for correctness?

Merge closes the linked Work Item only after required checks pass. A follow-up is a
new Work Item; it is not a vague promise in a review comment.

## Intake after M1 begins

Use the bug form for reproducible, redacted behavior and the feature form for a
proposed operator outcome. A new request is first classified as an M1 candidate,
future-milestone item, or design question. It is not silently added to an active
milestone merely because it sounds sensible.

For the underlying GitHub and testing-tool guarantees—and their limits—see the
[testing and delivery research note](research/m1-testing-and-delivery-workflow.md).
