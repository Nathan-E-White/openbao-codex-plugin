# Issue 24: Release-Tree Validation Evidence

**Status:** research note for the updated issue-24 architecture review
**Research date:** 2026-07-26
**Scope:** the distinction between a staged Admitted Release Candidate and an installed immutable release tree in `internal/activation/activation.go`. This note records Go standard-library facts and their implications; it does not propose an interface or implementation change.

## Findings

1. **The two validations share a tree shape but not the root-state requirement.**
   Candidate Admission creates a staging directory and seals every descendant while
   deliberately leaving its root unchanged (`Admit` and
   `sealCandidateContents`, lines 79–123 and 428–440). The Immutable Release Store
   validates that candidate, renames its root into `versions/`, then seals the
   installed root; validation of a selected Active Release Record requires that
   root to have no write bits (lines 339–397 and 276–300). Thus the source already
   expresses one common payload-and-descendant check with two lifecycle states:
   **staged candidate** and **installed release**.

2. **`os.Lstat` and `filepath.Walk` support the intended non-following tree
   inspection.** `os.Lstat` describes a symbolic link itself and does not follow
   it. [Go `os.Lstat`](https://pkg.go.dev/os#Lstat) `filepath.Walk` visits the root
   and every descendant, does not follow symbolic links, and its implementation
   obtains metadata with `os.Lstat` before walking. [Go `filepath.Walk`](https://pkg.go.dev/path/filepath#Walk) [Go `filepath.Walk` source](https://go.dev/src/path/filepath/path.go)
   The present validation first `Lstat`s the root and then walks descendants; its
   regular-file test rejects a symlink because `FileMode.IsRegular` is true only
   when no mode-type bits are set. [Go `FileMode.IsRegular`](https://pkg.go.dev/io/fs#FileMode.IsRegular)

3. **The write-bit condition is a Unix-permission policy, not a portable
   immutability primitive.** `FileMode.Perm` identifies the Unix permission bits,
   and Go documents that not all mode bits apply on every system. [Go `FileMode`](https://pkg.go.dev/io/fs#FileMode) [Go `FileMode.Perm`](https://pkg.go.dev/io/fs#FileMode.Perm)
   `os.Chmod` likewise uses different subsets of mode bits by operating system;
   on Windows it uses only the owner-write bit to control the read-only attribute.
   [Go `os.Chmod`](https://pkg.go.dev/os#Chmod) The current `& 0o222` predicate
   therefore states the repository's local Unix-style release policy; it does not
   establish a filesystem-independent claim of immutable storage.

4. **Rename is a lifecycle transition with stated platform limits.** Go defines
   `os.Rename` as moving `oldpath` to `newpath`, documents OS-specific
   restrictions for different directories, and only describes same-directory
   atomicity negatively for non-Unix systems. [Go `os.Rename`](https://pkg.go.dev/os#Rename)
   The current code stages beneath the release root and renames into its
   `versions/` child. The standard library does not make a crash-durability or
   cross-platform atomicity promise that would collapse the two validation states
   into one.

## Implications for the finding

- The evidence supports naming the policy according to the observable lifecycle
  state at the root: a staged candidate admits a writable transport root, whereas
  an installed release requires an unwritable root. Both require the same signed
  manifest, complete payload, non-writable descendants, and regular-file
  restriction.
- The existing private `releaseTreePolicy` is a local implementation detail. The
  evidence supplies no reason to widen the activation module's interface or add
  an adapter: callers already cross the single `Activate(Request)` seam.
- Tests that mutate either a descendant's type/write state or the installed root's
  write state exercise distinct facts. A test that only distinguishes the enum
  labels would not add filesystem evidence.

## Sources

- [Go `os.Lstat`](https://pkg.go.dev/os#Lstat)
- [Go `filepath.Walk`](https://pkg.go.dev/path/filepath#Walk)
- [Go `filepath.Walk` source](https://go.dev/src/path/filepath/path.go)
- [Go `io/fs.FileMode`](https://pkg.go.dev/io/fs#FileMode)
- [Go `io/fs.FileMode.IsRegular`](https://pkg.go.dev/io/fs#FileMode.IsRegular)
- [Go `io/fs.FileMode.Perm`](https://pkg.go.dev/io/fs#FileMode.Perm)
- [Go `os.Chmod`](https://pkg.go.dev/os#Chmod)
- [Go `os.Rename`](https://pkg.go.dev/os#Rename)
