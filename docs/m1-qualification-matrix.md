# Milestone 1 Qualification Matrix

M1 is supported only when the following release-owned checks pass together. The
release-qualification manifest records the exact Apple Silicon macOS host, Codex
Desktop host version, OpenBao server version, plugin release, fixture image digest,
and projection/catalog versions. Passing one row does not widen another support claim.

| Area | Required qualification | Release-proof outcome |
|---|---|---|
| Host | Apple Silicon macOS 26.5.2 build 25F84; supported filesystem, locking, permissions, and atomic-finalization behavior. | Host Capability Matrix names the exact host and any observed limit. |
| MCP host | Exact Codex Desktop version used in qualification. | Tool and `ui://` fixture suite passes against that host. |
| Package activation | Candidate admission verifies the detached checksum, signed manifest, independent public-key trust file, and complete payload; the immutable store selects an active-release record under cooperative local exclusion. | Invalid archive, bad checksum/signature, unsafe trust file, incomplete activation, and a competing local selection all refuse locally. |
| Context admission | One registry file; identifier, permissions, direct paths, CA ref, environment, namespace, proxy, and token-reference checks. | Preflight reports all independent safe local failures with no network contact. |
| Transport | Verified HTTPS, explicit private CA case, explicit proxy case, fixture-only HTTP case, rejected ambient proxy/namespace. | TLS is never skipped; no proxy/namespace/header injection or peer discovery occurs. |
| Profiles | Pinned OpenBao fixture version; zero-token `platform`; explicit token `access`; sealed/unavailable cases. | Only declared typed reads occur; `access` has a fresh platform prerequisite and unrealizable access is refused. |
| Target continuity | Endpoint/namespace/validated peer continuity changes during one session. | Result becomes `partial`; no single complete snapshot is issued. |
| Evidence | Mandatory root, exclusive lock, capacity refusal, atomic finalization, opaque reference, manifest/document mismatch. | No hidden root, concurrent writer, half-complete success claim, path disclosure, or trusted mismatch. |
| Resilience | Per-request/whole-run deadlines, disconnect, operator cancellation, process kill during finalization, relaunch. | `partial`/`cancelled` is durable; restart never promotes incomplete evidence to complete. |
| Disclosure | Fixture responses include synthetic secret-shaped canaries and hostile error strings. | No canary reaches public result, UI, evidence, log, or error text. |
| Public contract | Each tool result validates against its bundled JSON Schema; malformed input is separated from operational outcomes. | Contract fixtures cover additive schema handling and all fixed result states. |
| Dashboard | Static local assets, no external requests, light/dark, keyboard, screen reader, reduced motion, non-colour state, text fallback. | Context chooser/Doctor, Current Posture, and Evidence Review use the same MCP routes only. |
| Skills | Router, observe, and context skills invoke packaged MCP tools only. | No terminal, `bao`, curl, arbitrary command, or hidden capability path. |

## Fixture fault set

The qualification harness must include at least these representative cases:

- missing or unsafe registry, CA material, trust file, and Evidence Root;
- token variable absent, empty, and present without ever projecting its value;
- TLS failure, valid private CA, wrong peer, explicit proxy, and forbidden ambient
  configuration;
- sealed, standby, unavailable, timeout, delayed response, mid-session identity
  change, and insufficient observation authority;
- duplicate same-target assessment, cancellation, MCP disconnect, and hard process
  termination;
- disk-capacity refusal, exclusive-lock refusal, incomplete evidence, and digest
  mismatch;
- a competing local package activation while the release-root lock is held; the
  contender refuses and the prior active-release record remains selected;
- secret-shaped fixture data in normal responses and error-shaped text;
- keyboard-only, screen-reader, reduced-motion, light, dark, and no-network dashboard
  checks.

## Release gate

The container-backed fixture command is opt-in for a developer but mandatory for a
release declaration. The installed plugin never needs OrbStack, Docker, or a
container runtime. A failed, skipped, or version-mismatched qualification makes the
candidate unsupported; it is not a warning to be papered over with a compatibility
claim.
