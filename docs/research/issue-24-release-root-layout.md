# Issue 24 research: release-root layout names

## Question

Finding 3 asks whether the repeated local filesystem names under a release root
(`versions`, `active-release.json`, `.activation.lock`, and the temporary
prefixes) justify a separate module and interface.

## Evidence

- `filepath.Join` is the standard-library operation for assembling the paths:
  it uses the operating-system separator, ignores empty elements, and cleans the
  result.  It does not itself establish filesystem containment or any durable
  layout contract.  [Go `filepath.Join` documentation](https://pkg.go.dev/path/filepath#Join)
  The stronger lexical containment guarantee is available only for a path first
  shown local by `filepath.IsLocal`; that guarantee explicitly excludes the
  effect of symbolic links.  [Go `filepath.IsLocal` documentation](https://pkg.go.dev/path/filepath#IsLocal)

- Candidate Admission creates its staging directory directly below the supplied
  release root with `os.MkdirTemp(root, ".activation-")`; the Go contract makes
  its random name collision-resistant for concurrent callers and assigns cleanup
  to the caller.  This is why the prefix appears both in production cleanup and
  in the command-level leftover assertion.  [Go `os.MkdirTemp` documentation](https://pkg.go.dev/os#MkdirTemp)
  The concrete use is at `internal/activation/activation.go:91-102` and
  `integration/activation_command_test.go:312-318`.

- The Immutable Release Store owns the remaining durable paths: version
  directories, the cooperative lock, and the active selector
  (`internal/activation/activation.go:267-337`).  `os.Rename` moves the staged
  directory to `versions/<version>`; Go documents replacement/error behavior
  and cautions that platform-specific restrictions apply across directories.
  [Go `os.Rename` documentation](https://pkg.go.dev/os#Rename)
  The supported-host qualification, rather than a generic layout abstraction,
  is where this repository claims the required locking, permissions, and
  atomic-finalization behavior (`docs/m1-qualification-matrix.md:8`).

- Outside this implementation, the only repeated literals are black-box command
  tests that deliberately inspect the release-root representation
  (`integration/activation_command_test.go:89`, `:287-318`, and `:338`).  No
  second production adapter consumes this layout, and no documented public
  command option exposes any individual child path; callers provide only the
  root (`cmd/openbao-activate/main.go`).

## Implications

The evidence supports treating these names as the implementation of the one
local-filesystem adapter, not as a separate module with its own interface.  The
existing Immutable Release Store already concentrates the non-trivial work:
locking, revalidation, rename, sealing, and selector update.  Moving a handful
of `filepath.Join` calls behind a layout interface would not add leverage or
locality; deleting that wrapper would simply put those joins back in the Store.

The test literals are valuable because they verify observable filesystem effects
through the command seam.  They do not by themselves establish a second adapter
or a caller-facing layout contract.  Reassess only if another production adapter
must independently create, migrate, inspect, or retain this layout; that would
turn the currently hypothetical seam into a real one.
