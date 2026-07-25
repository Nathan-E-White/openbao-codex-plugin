# Milestone 1 Public MCP Contract

This document defines the planned public contract shape, not Go types or an
implementation. It is deliberately small: three tools, one JSON result object per
call, and bundled versioned JSON Schemas. The exact schema identifiers and pinned
OpenBao projection matrix are release artifacts.

## Contract rules

- Public results are structured JSON validated against bundled JSON Schema.
- A schema major line permits additive optional fields only. Semantic, authority, or
  disclosure changes require a new major version.
- Expected operational outcomes use this result shape. MCP errors are reserved for
  malformed tool arguments or a broken local invariant.
- All public values are sanitized. No token, CA material, raw response, endpoint
  literal, filesystem path, policy body, or error-derived secret enters this contract.
- Evidence references are opaque, non-sequential, Evidence-Root-scoped local
  capabilities. They are not paths or portable IDs.

## Common result envelope

Every tool returns this conceptual envelope. Exact field names can be refined before
implementation only if the meaning remains unchanged.

```json
{
  "schema_version": "1.0",
  "tool": "openbao_preflight",
  "result": "ready | blocked | complete | partial | refused | cancelled | in_progress",
  "decision": {
    "state": "context_ready",
    "primary_next_action": "assess_platform"
  },
  "target_scope": {
    "context_id": "team-dev",
    "label": "Team development",
    "environment": "development",
    "namespace_present": true,
    "target_generation": 4
  },
  "freshness": {
    "observed_at": "2026-07-24T18:25:43Z",
    "status": "current | partial | unavailable | not_applicable"
  },
  "reasons": [
    { "code": "EVIDENCE_ROOT_READY", "scope": "local", "safe_detail": "available" }
  ],
  "evidence_ref": "evr_opaque_local_reference"
}
```

`target_scope` is omitted when no safe context identity can be admitted. `evidence_ref`
is present only after an Evidence Run is finalized; a strictly local preflight may
return no Evidence Run.

## Tools

### `openbao_preflight`

**Input:** `{ "context_id": "team-dev" }`

Performs no network I/O and does not use the token value. It validates the one
configured registry, the selected context, direct-path/permission constraints, TLS
references, explicit transport mode, Evidence Root readiness, and profile readiness.
For an `access`-capable context it may report only whether the named environment
variable is locally present and non-empty; it never prints or probes its value.

It returns all independent safe-to-disclose admission failures together. Typical
result states are `ready` and `blocked`.

### `openbao_assess_posture`

**Input:**

```json
{ "context_id": "team-dev", "profile": "platform" }
```

`profile` is exactly `platform` or `access`; callers cannot choose paths, mounts,
fields, or capability sets. This is the only M1 tool that can contact OpenBao.

- `platform` uses the conservative release-owned observation profile and needs no
  token where OpenBao permits it.
- `access` uses the explicit launch-only token reference and performs a fresh
  `platform` prerequisite in the same Observation Session.
- A sealed, unavailable, or otherwise unrealizable prerequisite returns `refused`
  with a visibility-limit reason; it does not attempt the access probe.
- A deadline, disconnect, cancellation, target-continuity change, or incomplete
  observation returns `partial` or `cancelled`, never `complete`.
- A second concurrent request for the same Target Scope returns `in_progress`.

### `openbao_get_evidence`

**Input:** `{ "evidence_ref": "evr_opaque_local_reference" }`

Resolves a previously finalized reference only within the current bound Evidence Root.
It verifies the document/manifest digest pair and returns a safe ordered projection:
section outcomes, reason codes, timing, freshness, target scope, and disclosure-safe
facts. It cannot return raw records, filenames, filesystem paths, downloads, or
bulk export.

An integrity mismatch returns a structured `blocked` or `partial` outcome with a
local evidence-integrity reason. The digest is not represented as a signed proof.

## Fixed vocabularies

The release owns and documents these values rather than allowing caller-supplied
strings:

| Field | M1 values |
|---|---|
| `profile` | `platform`, `access` |
| environment | `fixture`, `development`, `staging`, `production` |
| operational result | `ready`, `blocked`, `complete`, `partial`, `refused`, `cancelled`, `in_progress` |
| primary next action | `repair_context`, `repair_evidence_root`, `assess_platform`, `assess_access`, `review_evidence`, `wait_for_assessment`, `stop_and_escalate` |

The exact safe reason-code catalog is release-owned and must be fixture-tested. It
may grow additively but cannot expose implementation paths, credentials, raw server
messages, or secret-shaped values.

## Dashboard and skill parity

The dashboard and all three bundled skills invoke these exact tools and consume these
exact result objects. They have no private route, browser-side networking, credential
access, or alternate diagnostic path.
