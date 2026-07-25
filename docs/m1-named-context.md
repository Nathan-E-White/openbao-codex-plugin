# Milestone 1 Named Context Registry

M1 uses one explicitly supplied external YAML registry, named by
`OPENBAO_CONTEXTS_FILE`. This is an operator-authored configuration boundary, not a
credentials store. The bundled template is commented and Context Doctor validates it
locally before any network contact.

## Illustrative v1 shape

```yaml
version: 1
contexts:
  - id: team-dev
    label: Team development
    environment: development
    endpoint: https://bao.dev.example.invalid:8200
    namespace: team-a                 # optional; never inherited from environment
    tls:
      ca_file: /absolute/direct/path/team-a-ca.pem
    proxy:
      mode: direct                    # direct | openbao_proxy
    access_token_env: OPENBAO_OBSERVE_TOKEN  # optional; access profile only

  - id: disposable-fixture
    label: Disposable fixture
    environment: fixture
    fixture_disposable: true
    endpoint: http://127.0.0.1:18200
    proxy:
      mode: direct
```

The example contains no real endpoint, certificate, or credential. `endpoint` is
required, but it is treated as sensitive operational metadata: it does not appear in
public result, evidence, or dashboard projections.

## Admission rules

- The registry path is explicitly supplied. M1 does not scan directories, follow
  includes, watch for changes, or discover contexts.
- The registry and every referenced CA path must be direct, non-symlink paths with
  accepted ownership and permissions. M1 rejects symlinked registry, CA, and Evidence
  Root paths.
- Context `id` is unique and matches lowercase letters, digits, and hyphens. `label`
  is for human orientation only and is not a lookup key.
- `environment` is exactly one of `fixture`, `development`, `staging`, or
  `production`; it is never inferred from the endpoint or infrastructure naming.
- `https` is required for every ordinary operator context. `http` is admitted only
  for a context that is both `environment: fixture` and `fixture_disposable: true`.
- An ordinary TLS context supplies a direct CA-material reference when the platform
  trust store is insufficient. Verification is never disabled.
- M1 supports server certificate validation only. It has no client certificate or
  private-key fields.
- `proxy.mode` is `direct` or `openbao_proxy`. The proxy route is explicit and uses
  release-owned required header behavior; the registry cannot supply an arbitrary
  header map, ambient proxy setting, or proxy credential.
- `namespace`, if present, is part of the Target identity. It is never inherited from
  an ambient environment variable.
- `access_token_env`, if present, names one environment variable. The token is given
  only to the launch environment; it is never written to YAML, evidence, UI, logs, or
  public results. Preflight checks presence/non-emptiness only.

## Change and rebind

The runtime reads the registry at admission. It does not observe later file changes.
To change a context, the operator edits the registry safely, asks for explicit reload,
and acknowledges the Target Rebind Ceremony. The new admitted facts receive a new
Target Generation; previous posture claims remain historical rather than silently
retargeted.

## Deliberate omissions

- No embedded token, private key, mTLS, skip-verify, arbitrary request headers,
  arbitrary profile/path, repository include, context directory, or context editor.
- No automatic proxy, namespace, peer, HA, redirect, or failover discovery.
- No YAML-driven behavior beyond the narrow fields above. The schema chooses a target;
  it does not program the OpenBao adapter.
