# One reproducible command owns repository quality gates

**Status:** accepted

Issue 2 will provide one Repository Quality module with the interface
`quality verify → quality report + non-zero exit on any required finding`. Both local
development and CI invoke that exact command. The module owns pinned tool versions,
the `./...` package/build scope, deterministic tool retrieval, ordered execution of
`go test`, `go vet`, Staticcheck, and govulncheck, complete report collection, and the
finding policy for each tool.

## Considered options

- Repeat four commands independently in developer instructions and CI.
- Give each analyzer a separate public command and policy.
- Use one quality command that owns the four required checks.

Repeated or separately exposed checks drift in version, scope, and failure handling.
The selected module preserves the required tools while concentrating their operational
contract, giving local and CI callers one small interface and reproducible evidence.
