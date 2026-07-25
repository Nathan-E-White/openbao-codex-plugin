# M1 Definition of Done

An M1 issue is complete only when its linked pull request has merged and all applicable items below are true.

## Required

- The change is limited to the issue's stated scope and preserves the observation-only M1 boundary.
- The issue's acceptance criteria have executable evidence: tests, a documented manual check, or the qualification command where explicitly specified.
- Public contracts, schemas, skills, dashboard projections, and documentation change together when the issue changes them.
- No token, secret, secret-shaped canary, filesystem path, or unsanitized external response reaches a public, UI, evidence, log, or error surface.
- The branch is current with `main`, required checks pass, and the pull request links the issue so merge closes it.

## When applicable

- Fixture, integration, fuzz, race, mutation, resilience, or bounded model checks named by the issue have run and their result is recorded in the pull request.
- A changed state transition updates its owning bounded model and companion trace tests.
- Evidence schema or projection changes preserve redaction, atomic-finalization, and retrieval guarantees.
- A release-affecting change updates qualification inputs or records why it does not.

## Completion record

The pull request contains the commands run, results, any documented exception, and the exact issue it closes. A failed or skipped required check means the issue remains open.
