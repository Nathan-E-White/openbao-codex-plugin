# PRD — Milestone 1: OpenBao Observation Foundation

## Problem Statement

An operator needs a safe way to understand the posture of one OpenBao Target from
Codex without exposing secret material, relying on unexamined ambient configuration,
or accidentally acquiring change authority. Existing ad-hoc approaches require token
archaeology, terminal commands, opaque health checks, and hand-built interpretation.
They make it too easy to mistake partial reachability for operational truth.

The first release must provide evidence-backed, conservative observation for one local
operator on one qualified Apple Silicon macOS/Codex host. It must make uncertainty,
unavailability, and insufficient Observation Authority useful and explicit. It must
not solve OpenBao administration, bootstrap, mutation, team coordination, or generic
remote access.

## Solution

Ship a local Go stdio MCP plugin with three public observation tools:
`openbao_preflight`, `openbao_assess_posture`, and `openbao_get_evidence`. A Named
Context identifies one admitted OpenBao Target through externally authored,
token-free YAML. A deep Posture module owns the full assessment lifecycle and emits a
redacted Posture Snapshot, Evidence Run, Decision State, and one safe next action.

The plugin provides a static `ui://` dashboard and three bundled skills that project
the same MCP contract. It uses no web service, browser-side network path, generic
OpenBao requester, terminal command, or mutation authority. M1 is version-pinned and
empirically qualified; unsupported conditions are reported rather than inferred away.

## User Stories

1. As a local operator, I want to select a Named Context by stable identifier, so that I know which OpenBao Target I am assessing.
2. As a local operator, I want to see a human label, environment, namespace presence, target generation, freshness, and Decision State, so that I can orient myself without exposing endpoint details.
3. As a local operator, I want `openbao_preflight` to validate context readiness without any network contact, so that I can repair local setup safely.
4. As a local operator, I want preflight to report all independent safe-to-disclose problems at once, so that I do not repair one hidden condition per attempt.
5. As a local operator, I want the plugin to reject unsafe context, CA-material, trust-file, and Evidence Root permissions, so that local configuration cannot silently broaden trust.
6. As a local operator, I want context and CA paths to reject symlinks in M1, so that target and evidence lineage remain simple to inspect.
7. As a local operator, I want to declare the environment explicitly, so that production is never inferred from an endpoint name.
8. As a local operator, I want a conservative zero-token `platform` assessment where OpenBao permits it, so that basic posture does not require credentials.
9. As a local operator, I want `Assess access` to be an explicit secondary action, so that credential use is deliberate rather than automatic.
10. As a local operator, I want access readiness to check only whether the named token variable is present locally, so that diagnosis does not use or reveal my token.
11. As a local operator, I want every access assessment to establish a fresh platform prerequisite, so that access facts are bound to current target conditions.
12. As a local operator, I want an unrealizable access check to be refused with a visibility limit, so that the plugin does not probe past a failed prerequisite.
13. As a local operator, I want verified TLS and explicit CA references, so that private PKI and self-signed deployments can be assessed without disabling verification.
14. As a local operator, I want explicit proxy and namespace configuration only, so that ambient environment settings cannot silently change the target.
15. As a local operator, I want the plugin to stay on the admitted endpoint, so that HA, redirects, and topology uncertainty do not become silent failover.
16. As a local operator, I want a change to my context file to require explicit reload and Target Rebind acknowledgement, so that a prior Posture Snapshot is never silently retargeted.
17. As a local operator, I want one active assessment per Target Scope, so that accidental repeats do not create competing evidence.
18. As a local operator, I want deadlines, cancellation, disconnect, and target-continuity changes to yield partial or cancelled truth, so that incomplete work is never displayed as complete.
19. As a local operator, I want a mandatory, explicit Evidence Root with a capacity guard and exclusive local lock, so that evidence has stable lineage and assessments do not exhaust storage or race.
20. As a local operator, I want each Evidence Run to be sanitized and atomically finalized with a manifest digest, so that corruption or an inconsistent local pair is detectable without claiming cryptographic tamper proof.
21. As a local operator, I want opaque Evidence References and safe evidence review, so that I can inspect section outcomes and reasons without raw responses, paths, downloads, or secret disclosure.
22. As a local operator, I want exactly one primary safe next action per Decision State, so that the dashboard helps me decide rather than becoming a cockpit.
23. As a local operator, I want a calm, local dashboard with a quiet orientation mark, Context Doctor landing view, readable uncertainty, and accessible text fallback, so that aesthetics improve operational clarity.
24. As a keyboard or screen-reader user, I want equivalent navigation, reduced-motion behavior, non-colour state encoding, and narration, so that the observation workflow remains usable on the supported host.
25. As an agent using the plugin, I want fixed versioned JSON result schemas and explicit reason codes, so that operational outcomes can be reasoned about without parsing prose or assuming success.
26. As an agent using the plugin, I want unavailable, partial, refused, cancelled, and in-progress states in the normal result contract, so that uncertainty is not confused with an MCP failure.
27. As a release maintainer, I want only typed release-owned OpenBao observation operations, so that no arbitrary path, generic HTTP client, shell command, or hidden administration surface enters M1.
28. As a release maintainer, I want fixture qualification to inject secret-shaped canaries and fault conditions, so that the release proves disclosure and resilience behavior before it touches an operator target.
29. As a release maintainer, I want an immutable, signed versioned package with a separately pinned local public key, so that activation, rollback, and release trust are deliberate local operations.
30. As a future trinity consumer, I want M1 Operational Attestations to remain local guidance only, so that no OpenBao-only partial public coordination contract is published ahead of the coordinated trinity release.

## Implementation Decisions

- M1 is observation-only. It has Observation Authority only and no Change Authority,
  Capability Broker, change compiler, lifecycle adapter, initialization, unseal,
  root-token, recovery-key, or root-of-trust operation.
- The supported surface is the exact Apple Silicon macOS 26.5.2 build 25F84 and exact
  Codex Desktop host version named in the release-qualification manifest. Other
  hosts and versions are unsupported until separately qualified.
- The runtime is one local Go stdio MCP binary with bundled static dashboard assets.
  It has no web service and zero egress except a deliberately admitted OpenBao Target.
- The public contract has exactly three tools. Each returns one structured JSON result
  validated by a bundled versioned JSON Schema. Additive optional fields are allowed
  within a schema major line; semantic, authority, or disclosure changes require a
  new major version.
- Expected operational outcomes use structured results. Only malformed requests and
  broken local invariants use MCP errors.
- `openbao_preflight` is local-only and network-free. `openbao_assess_posture` is the
  sole networked route. `openbao_get_evidence` resolves a local opaque evidence
  reference through the bound Evidence Root.
- The deep Posture module owns admission, profile execution, Target Lease binding,
  cancellation, deadlines, concurrency, redaction, partial-truth classification, and
  Evidence Run finalization. MCP, skills, and dashboard never assemble probes.
- The OpenBao observation adapter exposes only typed release-owned reads for pinned
  `platform` and `access` profiles. It accepts no arbitrary path, method, body,
  header map, command, or generic requester escape hatch.
- M1 uses one externally supplied YAML Named Context registry. Contexts use a unique
  conservative ID plus separate human label; allowed environments are `fixture`,
  `development`, `staging`, and `production`.
- Context Admission validates direct non-symlink paths, local ownership/permissions,
  explicit endpoint/namespace/proxy/TLS choices, and a launch-only token-variable
  reference. It does not discover configuration, peers, namespaces, proxies, or
  credentials.
- Ordinary contexts require verified HTTPS. Plain HTTP is limited to explicitly
  disposable fixture contexts. Private CA material is explicit; skip-verify and mTLS
  are not M1 features.
- An explicit OpenBao Proxy mode has release-owned header behavior; contexts cannot
  inject arbitrary headers or proxy credentials.
- The runtime contacts only the admitted endpoint. It reports HA, standby, redirect,
  topology, and continuity limits but never discovers peers or automatically fails
  over.
- Context changes require explicit reload and Target Rebind acknowledgement. Any
  target-identity continuity change within one Observation Session yields partial
  truth, not a complete Posture Snapshot.
- `platform` may use no token. `access` uses an explicitly named launch environment
  variable, checks a fresh platform prerequisite in the same session, and refuses an
  unrealizable prerequisite. Token values never enter configuration, evidence, logs,
  UI, or results.
- A mandatory `OPENBAO_EVIDENCE_ROOT` is bound once per launch, exclusively locked,
  capacity-checked, and never silently replaced. Cleanup and retention are operator
  managed in M1.
- Each Evidence Run is a sanitized atomically finalized JSON document plus manifest.
  The manifest digest detects corruption or document/manifest mismatch but is not a
  signed tamper-evidence claim. Opaque references are local and non-portable.
- The dashboard and three skills consume only the same public MCP routes. The
  dashboard has no direct network or credential access, no dashboard-only tools, no
  polling, no live updates, and no mutation affordance.
- Visual assets, icons, and fonts are local with system fallbacks and text
  equivalents. M1 uses original neutral artwork; official OpenBao visual assets await
  separate license and brand-use review.
- The release package uses signed manifests, detached checksums, immutable versioned
  directories, an active-release record, and an independently pinned local public-key
  trust file. No startup downloads, automatic updates, or `latest` path exist.
- M1 produces a locally verifiable Operational Attestation internally only. The first
  public trinity schema and vectors ship only in a coordinated release with OpenTofu,
  OpenWonton, and Containers.

## Testing Decisions

- The highest test seam is the public MCP facade against disposable pinned OpenBao
  fixtures. It exercises the complete Context Admission → Posture → typed adapter →
  Evidence Store → Safe Projection path without testing internal implementation
  details.
- Unit tests are appropriate for local pure validation and projection rules; release
  confidence comes from contract fixtures at the public seam.
- The M1 fixture harness is built before production features and is mandatory for
  release qualification, although a developer invokes the container-backed harness
  explicitly. The installed plugin has no container runtime dependency.
- Contract tests validate every public result schema, fixed vocabulary, malformed
  call boundary, and ordinary operational outcome.
- Context tests cover one registry only, identifiers, ownership/permissions,
  direct-path/symlink rejection, explicit environment, CA reference, namespace,
  proxy mode, and token-variable presence without token disclosure.
- Transport tests cover valid TLS, explicit private CA, invalid peer, explicit proxy,
  rejected ambient proxy/namespace, fixture-only HTTP, and no automatic peer or
  failover behavior.
- Profile tests cover zero-token platform, access prerequisite freshness, sealed,
  unavailable, insufficient authority, timeout, and pinned-version compatibility.
- Resilience tests cover target-continuity changes, same-target concurrency,
  cancellation, MCP disconnect, deadline expiry, hard process termination, relaunch,
  Evidence Root lock contention, capacity refusal, and incomplete evidence.
- Disclosure tests place synthetic secret-shaped canaries and hostile error-shaped
  strings in fixture responses. A release fails if a canary appears in public result,
  dashboard projection, Evidence Run, log, or error text.
- Evidence tests cover atomic finalization, opaque-reference scope, manifest/document
  mismatch, no path projection, and no raw record/export route.
- Dashboard tests cover local-only assets, no external request, keyboard navigation,
  screen-reader narration, reduced motion, non-colour state, text fallback, and
  host light/dark behavior.
- Package tests cover invalid checksums, invalid signatures, unsafe trust files,
  incomplete activation, immutable release selection, and rollback activation.

## Out of Scope

- Every mutation or change-authority capability, including policies, mounts, auth
  methods, audit devices, lifecycle actions, a Capability Broker, confirmations,
  external approvals, recovery execution, and a generic command/request engine.
- OpenBao initialization, unseal, root-token/recovery-key handling, and bootstrap.
- Engine and full posture profiles, custom safe path selection, full engine
  administration, and OpenBao version-range compatibility claims.
- mTLS, secret-source adapters beyond the launch-only environment variable,
  encrypted/signed evidence, evidence database, automatic cleanup, database
  retention, portable evidence, and cross-machine attestations.
- Ambient or automatic configuration discovery, proxy/namespace discovery, peer
  discovery, HA failover, polling, caching, live dashboard updates, global search,
  dashboard context editing, raw debug mode, downloads, exports, and telemetry.
- Broader host support, guided installer, updates, native GUI, Podman fixtures,
  official OpenBao visual assets, repository-local contexts, Git provenance, shared
  daemon, CI control plane, and public trinity contract publication.

## Further Notes

- M1 is intentionally a single-local-operator product. It must not be represented as
  a team control plane, portable attestation authority, or production mutation system.
- The Evidence Root runbook must cover ownership, inspection, retention, and manual
  cleanup. The operator owns cleanup until a later explicit design changes that.
- The pinned upstream OpenBao version is selected at implementation kickoff and
  recorded in the release-qualification manifest; no later-version adoption policy is
  implied.
- The public PRD should receive the `ready-for-agent` label. Repository tracker
  configuration still needs its small setup record before triage automation is used.
