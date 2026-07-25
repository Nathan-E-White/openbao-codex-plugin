# OpenBao Plugin Blueprint

This is the implementation blueprint distilled from the CHK architecture
catalogs. It records delivery decisions; the domain glossary remains in
[`CONTEXT.md`](../CONTEXT.md), deferred scope remains in
[`possible-extensions.md`](../possible-extensions.md), and the M1 build-facing
package is in [the module map](m1-module-map.md), [public contract](m1-public-contract.md),
[Named Context shape](m1-named-context.md), and
[qualification matrix](m1-qualification-matrix.md).

Delivery evidence and workflow are defined in the [M1 testing strategy](m1-testing-strategy.md),
[M1 delivery workflow](m1-delivery-workflow.md), and [M1 Definition of Done](definition-of-done.md).

## Milestone 1 — Observation Foundation

Ship a safe, useful observation-only plugin before any local change path exists.

**Supported host:** the operator's Apple Silicon macOS 26.5.2 (build 25F84) first.
No broader macOS compatibility is claimed in Milestone 1. Other macOS releases,
Intel macOS, Linux, and Windows are explicitly unsupported until their launcher,
evidence-root, MCP-host, filesystem, and dashboard qualification fixtures pass
through the Host Capability Matrix.

**Supported MCP host:** the exact Codex Desktop host version recorded in the
Milestone 1 release-qualification manifest. Later Codex versions remain unsupported
until their compatibility fixtures pass; the plugin does not infer compatibility from
protocol presence alone.

**First operator:** one local macOS operator. Named Contexts, evidence, and
Observation Authority remain local to that operator; trinity readiness is local
guidance only, not a shared control plane.

**Distribution:** a manually installed, versioned macOS Codex plugin, eventually
available through the project's GitHub source/release path. The package bundles its
launcher, binary, skills, and dashboard assets; it performs no startup download or
automatic update and makes no beginner-onboarding claim.

**Package integrity:** publish versioned release archives with a signed release
manifest and detached checksums. Local Activation verifies the manifest before
admitting the launcher, binary, skills, and dashboard assets as one release; there is
no `latest` install path. Installed releases live in immutable versioned directories;
one locally validated active-release record selects the active set, so upgrade and
rollback are deliberate activations rather than in-place overwrites.

**Trust bootstrap:** the operator independently verifies a documented project
public-key fingerprint before first install and pins that public key locally. A
release archive never establishes trust in the key that validates that same archive.
The pinned public key lives in a separately installed, inspectable local trust file;
it is neither fetched nor embedded as the trust source in the release archive. Its
ownership, permissions, and direct-path requirements are validated before Activation.

**Runtime shape:** one local Go MCP/runtime binary with bundled static `ui://`
dashboard assets and no web service. The dashboard is a presentation asset, not a
network client or authority holder.

**Code shape:** one deep internal Posture module owns assessment admission, profile
execution, cancellation and deadline handling, redaction, Evidence Run finalization,
and partial-truth outcomes. MCP tools, skills, and the dashboard call this boundary;
they do not assemble their own probe sequences or evidence paths.

**Engine boundary:** the OpenBao adapter exposes only typed, release-owned safe
observation operations needed by the `platform` and `access` profiles. It has no
generic HTTP requester, command runner, arbitrary-path operation, or escape hatch.

**Public contract:** the three MCP tools return one structured JSON result per call,
validated against bundled versioned JSON Schemas with explicit decision-state,
reason, freshness, and opaque-evidence-reference fields. NDJSON and BSON are not
public Milestone 1 contract formats. A schema major line permits additive optional
fields only; any semantic, authority, or disclosure change requires a new major
schema version. Expected operational outcomes—including unavailable targets,
insufficient observation authority, timeouts, partial results, and cancellation—use
this structured contract; MCP errors are reserved for malformed calls or broken local
invariants.

**Outbound reporting:** none in Milestone 1. Apart from a deliberately configured
OpenBao Target, the plugin is zero-egress: no remote telemetry, analytics, crash
reporting, or update checks.

**Milestone 1 skills:** `openbao` as the safe router, `openbao-observe` for
`platform`/`access` posture and evidence interpretation, and `openbao-context` for
Named Context templates, validation, and Context Doctor. No change, lifecycle, or
generic administration skill ships in this milestone. Skills invoke packaged MCP
tools directly; they never invoke a terminal, `bao`, curl, or arbitrary local
commands.

**Build order:** fixture and qualification harnesses first; then Context Doctor and
`platform`; then `access`; then the dashboard. No first production target is the
primary test environment.

**Fixture runtime:** define a narrow container-fixture seam. Milestone 1 uses an
exact pinned upstream OpenBao image through an OrbStack/Docker macOS adapter and
disposable fixture data. The installed plugin has no container-runtime dependency.
Run the container-backed qualification matrix through a named opt-in developer
command, but require it before any package or release is declared qualified.

## Visual and interaction direction

- Treat aesthetics as an operational quality: hierarchy, calmness, and trust should
  make the correct next action easier to see, not merely make the plugin decorative.
- Keep an approved OpenBao mark as a small, persistent orientation cue in the shell,
  comparable to an operating-system or application-rail mark. Decision State, Target
  Scope, uncertainty, and evidence freshness remain visually dominant.
- Include a more expressive branded splash/launch state in Milestone 1. It may use
  restrained motion and a richer OpenBao visual composition, but must never delay
  diagnostics, make a runtime-health claim, conceal a text fallback, or be the only
  way to learn current state. Show it only at initial dashboard launch and after a
  plugin version change, never during routine assessment.
- Draw inspiration from quiet branded navigation and from distinctive developer-tool
  launch art: recognizable, crafted, and secondary to the working console.
- After the splash, open to a local Named Context chooser and Context Doctor landing
  view. Once an operator deliberately selects a context, the console is anchored to
  that Target Scope; Milestone 1 does not imply a fleet overview.
- Every Decision State presents one primary safe next action. Supporting facts,
  limitations, and explanations remain available beneath it without competing as an
  equal set of diagnostic routes.
- Selecting a Named Context remains local-only. An operator must explicitly choose
  `Assess platform` before the dashboard contacts OpenBao or creates an Evidence Run.
- Posture refresh is explicit reassessment only: no polling, cache, or live update.
  The console shows freshness and an operator-triggered reassessment route; live
  dashboard updates remain a deferred extension.
- Operators can open a safe, ordered evidence review through opaque Evidence
  References, showing redacted section outcomes, timing, freshness, and reason codes
  only. Milestone 1 has no raw response, filesystem-path, bulk-export, or download
  access.
- After `platform`, `Assess access` is an explicit secondary action only when
  platform facts, Runtime Mode, and Observation Authority make it realizable. There
  is no arbitrary profile/path selector or implicit escalation from `platform`. A
  `production` context uses this same explicit observation-only action; Milestone 1
  adds no redundant confirmation ceremony. Each access assessment establishes its
  own fresh platform prerequisite in the same Observation Session rather than
  borrowing an earlier snapshot. If that prerequisite is sealed, unavailable, or
  otherwise cannot realize the access check, the runtime refuses the access probe and
  returns that visibility limit rather than attempting it “just in case.”

- Named Context admission, Target Registry, Target Generation, and Context Doctor.
- Verified TLS for every ordinary operator Named Context. Plain HTTP is permitted only
  in clearly marked disposable fixture profiles and cannot be selected for an
  operator target.
- Private-PKI or self-signed OpenBao certificates are supported only through explicit
  Named Context CA-material references that Context Admission and Transport Trust
  validate. TLS verification is never disabled.
- Milestone 1 supports server certificate validation only; it does not support
  client-certificate authentication (mTLS).
- Context Admission refuses a Named Context, or referenced CA material, with unsafe
  local ownership or permissions before any network contact. Context Doctor reports
  the exact local remediation without disclosing trust material.
- Milestone 1 rejects symlinked Named Context files, referenced CA material, and
  Evidence Roots outright. It admits direct local paths only.
- OpenBao Proxy is supported only when its routing policy is explicitly declared in
  the Named Context and admitted with the Target. The runtime never discovers or
  inherits ambient operating-system or environment proxy settings. Proxy header
  behavior is release-owned; a context cannot supply arbitrary transport headers.
- OpenBao namespace, when used, is explicitly declared in the Named Context,
  admitted as part of Target identity, and displayed in Target Scope. The runtime
  never inherits it from an ambient environment variable.
- The runtime contacts only the explicitly admitted endpoint. HA, standby, redirect,
  and topology facts can be observed and reported as partial or unknown; no peer
  discovery or automatic failover can silently select another target.
- The runtime does not watch or silently reload Named Context files. A changed
  context takes effect only after an operator-requested reload and the established
  Target Rebind acknowledgement.
- An explicit, locally administered environment profile in every Named Context. The
  release-defined set is `fixture`, `development`, `staging`, or `production`;
  Configuration Admission validates it and Target Scope displays it. Production is
  never inferred from endpoint, DNS, cluster, or cloud naming.
- Exactly three public observation tools: `openbao_preflight`,
  `openbao_assess_posture`, and `openbao_get_evidence`. Context Doctor and the
  dashboard project the same modules; there are no dashboard-only operational tools
  or separate probing paths. Dashboard controls invoke only these same routes; they
  never form a browser-network or dashboard-specific backend path. `openbao_preflight`
  is strictly local and network-free: it validates the Named Context, trust material,
  Evidence Root, and profile readiness. Only `openbao_assess_posture` can contact
  OpenBao. It reports all independent, safe-to-disclose admission failures together
  rather than stopping at the first.
- Operator-authored external YAML only for Named Context creation, with a bundled
  commented template and Context Doctor validation; no dashboard editor or
  interactive credential capture. Milestone 1 loads exactly one explicitly supplied
  registry file; it has no context-directory scanning, include files, or discovery
  rules. Every Named Context has a unique conservative identifier (lowercase letters,
  digits, and hyphens) for lookup, separate from its human-facing display label.
- Observation Authority only; no Change Authority, Capability Broker, or mutation
  route in the MCP process, dashboard, skills, or launch environment.
- No OpenBao initialization, unseal, root-token creation, recovery-key handling, or
  root-of-trust bootstrap operation exists in Milestone 1.
- No operator-facing raw debug mode exists. Production diagnostics are bounded,
  structured, and redacted through Evidence Runs and public results; fixture-level
  debugging remains outside the operator-facing product contract.
- Release-owned `platform` and `access` Posture Snapshot profiles, Observation
  Sessions, redacted Evidence Runs, Operational Truth Records, and opaque evidence
  resolution. Evidence References are non-sequential opaque local capabilities that
  resolve only within the bound Evidence Root; they never reveal a filename,
  filesystem path, or portable identifier.
- Each Evidence Run is stored as an atomically finalized sanitized JSON document with
  a small manifest under the Evidence Root. The manifest carries a content digest
  that `openbao_get_evidence` verifies before projection, reporting a mismatch or
  unreadable local evidence rather than trusting it. This detects corruption or an
  inconsistent document/manifest pair; it is not a signature against an actor able to
  rewrite both. Milestone 1 uses no local database.
- At most one active assessment per Target Scope. A concurrent request returns a
  clear in-progress state and never cancels or competes with the first Evidence Run.
- Operator cancellation or client disconnect yields a durable `cancelled` or
  `partial` Evidence Run and never a completed Posture Snapshot claim.
- Release-defined per-request and whole-assessment deadlines bound every run. A slow
  or unavailable target produces scoped partial truth and reason codes; Milestone 1
  does not silently retry in the background.
- A Posture Snapshot is bound to one admitted Target identity for one Observation
  Session. If endpoint, namespace, or validated peer continuity changes during that
  session, the run is `partial` and cannot assemble a single posture claim.
- A locally verifiable Operational Attestation after each posture assessment, kept
  internal in Milestone 1: no public attestation route and no portable provenance
  claim.
- Do not publish the OpenBao side of the trinity schema/vector contract unilaterally.
  The first public trinity contract and producer versions ship as one coordinated
  release once OpenTofu, OpenWonton, Containers, and OpenBao are aligned.
- A mandatory operator-selected `OPENBAO_EVIDENCE_ROOT`; Context Doctor explains a
  missing, unsafe, or unavailable root, and assessment never creates a hidden default.
- One explicit Evidence Root is bound for the entire plugin launch. The runtime
  refuses any mid-session root change; an operator restarts cleanly to use another
  root, preserving stable Evidence Run lineage.
- The runtime holds one exclusive local Evidence Root lock for its launch. A second
  runtime targeting that root is refused rather than interleaving or racing Evidence
  Runs.
- A release-defined conservative Evidence Root capacity guard admits an assessment
  only when its complete Evidence Run budget is available. It refuses before starting
  rather than creating a half-written record or exhausting local storage; retention
  and cleanup remain operator-managed in Milestone 1.
- A conservative zero-token `platform` path where OpenBao permits observation;
  `access` requires Observation Authority and reports absent/insufficient authority
  as an explicit visibility limit.
- For `access`, an explicit environment-variable reference in the Named Context;
  the token value is supplied only at launch and is never stored in configuration or
  evidence. Context Doctor checks only that the named variable is locally present and
  non-empty; it does not print, probe, or otherwise use the token before the operator
  explicitly chooses `Assess access`.
- Identity Posture, Capability Profile checks, bounded target admission, consistency,
  transport, topology, compatibility, audit-assurance, and runtime-mode facts.
- One exact pinned, fixture-backed upstream OpenBao server version only, recorded in
  the release-qualification manifest. Compatibility outside its release-and-
  projection matrix is `unsupported` or `indeterminate`, never an inferred
  Vault/OpenBao compatibility claim.
- Freeze the then-current upstream stable OpenBao release at implementation kickoff.
  The later-version compatibility/adoption policy is intentionally deferred rather
  than implied by this milestone.
- Decision State, State Narrative, safe text/structured fallback, and a read-only
  Console Projection where host support permits it. The dashboard renders only
  evidence-safe projections, has no direct OpenBao access, and exposes no mutation
  affordance in this milestone.
- A bundled visual system using original neutral artwork plus offline-safe operational
  SVG/sparkline graphics. Dashboard visuals make no runtime asset requests and retain
  complete text equivalents. Fonts, icons, and graphics are bundled locally with
  system fallbacks; no CDN, analytics pixel, external font, or third-party asset
  request is permitted. Official OpenBao asset use awaits separate review.
- Milestone 1 macOS qualification requires keyboard access, screen-reader narration,
  reduced-motion behavior, and non-colour state encoding across the splash, Decision
  State, evidence review, and text fallback. This is a tested release criterion, not
  a claim of universal host accessibility certification.
- Follow the host's light/dark theme from Milestone 1 with the same operational
  hierarchy and uncertainty encoding in both. Custom themes remain deferred.
- Use a quiet persistent left rail with a small OpenBao mark, current context/Target
  Scope anchor, and only Contexts/Doctor, Current Posture, and Evidence Review.
  Reserve the main panel for the current Decision State and its safe supporting facts.
- Milestone 1 has no global search.
- Evidence, disclosure, projection, adapter, and invariant conformance fixtures,
  together with supported-host empirical qualification. Fixtures inject synthetic
  secret-shaped canaries and fail release qualification if a canary reaches tool
  output, dashboard projection, evidence, logs, or error text. Qualification also
  kills an active assessment and proves a later launch never mistakes its incomplete
  Evidence Run for a completed Posture Snapshot.

**Acceptance condition:** an operator can select a Named Context, receive a
redacted, evidence-backed, conservative posture and one safe next action, and
diagnose every unavailable/partial/unsupported condition without exposing secret
material or possessing any mutation authority.

**Operational documentation:** ship an Evidence Root runbook covering ownership,
inspection, retention, and manual cleanup. Cleanup automation remains deferred.

## Milestone 2 — Guarded Change Path (want-list)

Begin only after Milestone 1 is empirically qualified on supported hosts and
OpenBao fixtures.

**Trinity gate:** release the first public trinity schema, fixture vectors, and
aligned producer versions only after all four plugins have their observation
foundations. No member begins a change-authority workflow before that coordinated
read-only contract release.

- Isolated Capability Broker, Broker Supervisor, Credential Custody, local
  Operator-Session Binding, and Instance Fence.
- Additional Observation/Change Authority secret-source adapters, only behind
  Credential Custody after macOS host qualification.
- Package-trust hardening: signing-key rotation, revocation, trusted-key migration,
  and release-manifest compatibility testing.
- Start mutations with policy desired-state changes only, including explicit
  `absent` and documented policy CAS where the pinned OpenBao release supports it.
  Prove the full broker, confirmation, impact, verification, recovery, and no-replay
  path before adding another adapter.
- Unlock the next adapter only after the policy slice passes supported-host fault
  injection, OpenBao fixture conformance, unknown-outcome recovery, disclosure and
  invariant checks, and a real development/staging operator workflow—not on a
  calendar.
- Then expand the Typed Change Compiler and finite configuration/lifecycle adapter
  registry: mount desired-state changes next, then auth methods, then audit devices,
  and only afterward exact lifecycle actions one at a time. Never a generic command
  engine.
- Prepared/Consumed Operation lifecycle, Approval Verifier, Dispatch Revalidation,
  Resource Identity Guard, Impact Assessment, and exact confirmation.
- Local exact confirmation for development/staging policy changes, with a required
  external Approval Receipt for production-class Named Contexts. Every environment
  still passes fresh dispatch revalidation.
- Production-class mutation remains unavailable until a real external approval
  adapter is selected and qualified; no placeholder proof is accepted.
- Defer selecting that issuer until a real operating approval authority exists; the
  Approval Verifier retains only its narrow adapter seam in the meantime.
- Local Control-Plane Commit Protocol, Persistent State Evolution, Convergence,
Verification, Recovery Cases, and non-replayable `unknown` handling.
- Change campaigns, target write scheduling, action realizability, and guarded
  interactive commit flows through the existing broker path only.
- For local interactive operators, the dashboard Review Sheet is the primary mutation
  review surface for Target Scope, impact, confirmation, and postcondition. MCP and
  agent callers cross the same guarded path; the dashboard never receives direct
  authority.
- Policy bodies and diffs never enter the Review Sheet, MCP output, Evidence Runs,
  or attestations. Review uses canonical source hash, change class, impact, capability
  requirements, confirmation, and postcondition; the operator reviews policy text in
  their local editor/version-control workflow.
- Git is not required for the first mutation slice. Desired-State Source Custody
  admits only configured allowed local roots and binds a Source Receipt; Git presence
  alone is never treated as approval.
- Permit one operator-managed desired-state source root for the plugin installation;
  each Named Context selects only a constrained subtree beneath it.
- `engines` and `full` posture profiles, after their mount-specific safe projections
  and OpenBao fixtures are qualified.
- Any non-read-only dashboard behavior, routed only through the established guarded
  broker path and never through direct OpenBao/browser credentials.
- Guarded change and lifecycle skills in v2 only as their typed adapters are
  individually qualified; advanced trinity/coordinating skill surfaces in v3 or later.
- A Podman container-fixture adapter for v2, preserving the same fixture contract
  rather than coupling tests to OrbStack/Docker.
- Guided Named Context setup and editing, retaining token-free configuration,
  Configuration Admission, Context Integrity, and Target Rebind Ceremony rules.

**Entry condition:** no mutation capability is enabled merely because the UI, MCP
connection, or an OpenBao token exists. Every route must pass fresh admission,
authority separation, evidence-capacity, target/resource identity, and confirmation
checks.

## Milestone 3 — Distribution and Native Experience (want-list)

- Guided installer UX, preserving explicit package-integrity verification rather than
  silently selecting a `latest` release.
- Any opt-in update experience, only after its separate outbound-consent, disclosure,
  retention, and failure-mode design is selected.
- Plugin-managed at-rest encryption for the Evidence Root, with an explicit local key
  custody, recovery, rotation, retention, and failure-mode design. Until then,
  Milestone 1 relies on the operator's protected macOS filesystem and strict local
  permissions.
- A local evidence database, with its data model, plaintext/encryption posture,
  migration, corruption recovery, locking, privacy, inspection, export, retention,
  and compatibility choices deliberately deferred until Milestone 3 design work.
- Signed, tamper-evident Evidence Runs, with local signing-key custody, recovery,
  rotation, verification, failure handling, and any relationship to portable
  attestations designed together rather than implied by a content digest.
- Client-certificate authentication (mTLS), only with an explicit client-key custody,
  local-reference, rotation, disclosure, recovery, and transport-failure design.
- A small native, non-web GUI that consumes the same local authority, evidence, and
  projection contracts as the plugin rather than creating a parallel control plane.
- Expanded dashboard interaction and workflow surfaces, only after their authority,
  interaction-binding, disclosure, accessibility, and recovery choices are designed;
  no such choices are implied by the Milestone 1 console.
- Symlink support for contexts, CA material, and Evidence Roots, only with an explicit
  canonical-resolution, integrity, ownership, race-handling, and evidence-lineage
  design.
