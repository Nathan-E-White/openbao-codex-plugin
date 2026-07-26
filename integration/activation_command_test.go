package integration_test

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
)

type releaseManifest struct {
	Version string         `json:"version"`
	Files   []manifestFile `json:"files"`
}

type manifestFile struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

type releaseFixture struct {
	archive   string
	checksum  string
	signature string
}

func TestActivationCommandRefusesBadChecksumWithoutChangingActiveRelease(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	t.Cleanup(func() { restoreWritable(t, filepath.Join(root, "releases")) })
	_, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate signing key: %v", err)
	}
	trustFile := writeTrustFile(t, root, privateKey.Public().(ed25519.PublicKey))
	first := writeReleaseFixture(t, root, privateKey, "1.0.0", "known-good")
	activate(t, root, trustFile, first)
	before := activeRelease(t, root)

	second := writeReleaseFixture(t, root, privateKey, "2.0.0", "candidate")
	if err := os.WriteFile(second.checksum, []byte(strings.Repeat("0", 64)+"  "+filepath.Base(second.archive)+"\n"), 0o600); err != nil {
		t.Fatalf("corrupt detached checksum: %v", err)
	}
	command := exec.Command("go", "run", "./cmd/openbao-activate",
		"--archive", second.archive,
		"--checksum", second.checksum,
		"--signature", second.signature,
		"--trust", trustFile,
		"--root", filepath.Join(root, "releases"),
	)
	command.Dir = repositoryRoot(t)
	if output, err := command.CombinedOutput(); err == nil {
		t.Fatal("bad checksum activation succeeded")
	} else if !strings.Contains(string(output), "checksum") {
		t.Fatalf("bad checksum error = %q, want checksum refusal", output)
	}
	if after := activeRelease(t, root); after != before {
		t.Fatalf("active release changed after checksum refusal: before %q, after %q", before, after)
	}
}

func TestActivationCommandSelectsImmutableValidatedReleasesForUpgradeAndRollback(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	t.Cleanup(func() { restoreWritable(t, filepath.Join(root, "releases")) })
	_, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate signing key: %v", err)
	}
	trustFile := writeTrustFile(t, root, privateKey.Public().(ed25519.PublicKey))
	first := writeReleaseFixture(t, root, privateKey, "1.0.0", "first")
	second := writeReleaseFixture(t, root, privateKey, "2.0.0", "second")
	activate(t, root, trustFile, first)
	activate(t, root, trustFile, second)
	if got := activeRelease(t, root); got != "2.0.0" {
		t.Fatalf("active release after upgrade = %q, want 2.0.0", got)
	}
	info, err := os.Stat(filepath.Join(root, "releases", "versions", "1.0.0", "plugin.txt"))
	if err != nil {
		t.Fatalf("stat immutable release file: %v", err)
	}
	if info.Mode().Perm()&0o222 != 0 {
		t.Fatalf("installed release file mode = %o, want no write bits", info.Mode().Perm())
	}
	activate(t, root, trustFile, first)
	if got := activeRelease(t, root); got != "1.0.0" {
		t.Fatalf("active release after rollback = %q, want 1.0.0", got)
	}
}

func TestActivationCommandRefusesModifiedInstalledReleaseDuringRollback(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	t.Cleanup(func() { restoreWritable(t, filepath.Join(root, "releases")) })
	_, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate signing key: %v", err)
	}
	trustFile := writeTrustFile(t, root, privateKey.Public().(ed25519.PublicKey))
	first := writeReleaseFixture(t, root, privateKey, "1.0.0", "first")
	second := writeReleaseFixture(t, root, privateKey, "2.0.0", "second")
	activate(t, root, trustFile, first)
	activate(t, root, trustFile, second)
	installed := filepath.Join(root, "releases", "versions", "1.0.0")
	plugin := filepath.Join(installed, "plugin.txt")
	if err := os.Chmod(installed, 0o755); err != nil {
		t.Fatalf("make installed directory writable: %v", err)
	}
	if err := os.Chmod(plugin, 0o644); err != nil {
		t.Fatalf("make installed payload writable: %v", err)
	}
	if err := os.WriteFile(plugin, []byte("tampered"), 0o644); err != nil {
		t.Fatalf("tamper installed payload: %v", err)
	}
	if err := os.Chmod(plugin, 0o444); err != nil {
		t.Fatalf("reseal installed payload: %v", err)
	}
	if err := os.Chmod(installed, 0o555); err != nil {
		t.Fatalf("reseal installed directory: %v", err)
	}
	command := exec.Command("go", "run", "./cmd/openbao-activate",
		"--archive", first.archive, "--checksum", first.checksum,
		"--signature", first.signature, "--trust", trustFile,
		"--root", filepath.Join(root, "releases"),
	)
	command.Dir = repositoryRoot(t)
	if output, err := command.CombinedOutput(); err == nil {
		t.Fatal("modified installed release was selected during rollback")
	} else if !strings.Contains(string(output), "payload verification") {
		t.Fatalf("modified release error = %q, want payload-verification refusal", output)
	}
	if got := activeRelease(t, root); got != "2.0.0" {
		t.Fatalf("active release after modified rollback = %q, want 2.0.0", got)
	}
}

func TestActivationCommandRefusesUnsafeTrustFileWithoutChangingActiveRelease(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	t.Cleanup(func() { restoreWritable(t, filepath.Join(root, "releases")) })
	_, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate signing key: %v", err)
	}
	trustFile := writeTrustFile(t, root, privateKey.Public().(ed25519.PublicKey))
	first := writeReleaseFixture(t, root, privateKey, "1.0.0", "first")
	activate(t, root, trustFile, first)
	before := activeRelease(t, root)
	if err := os.Chmod(trustFile, 0o666); err != nil {
		t.Fatalf("make trust file unsafe: %v", err)
	}
	candidate := writeReleaseFixture(t, root, privateKey, "2.0.0", "second")
	command := exec.Command("go", "run", "./cmd/openbao-activate",
		"--archive", candidate.archive, "--checksum", candidate.checksum,
		"--signature", candidate.signature, "--trust", trustFile,
		"--root", filepath.Join(root, "releases"),
	)
	command.Dir = repositoryRoot(t)
	if output, err := command.CombinedOutput(); err == nil {
		t.Fatal("unsafe trust file activation succeeded")
	} else if !strings.Contains(string(output), "trust file") {
		t.Fatalf("unsafe trust error = %q, want trust-file refusal", output)
	}
	if after := activeRelease(t, root); after != before {
		t.Fatalf("active release changed after trust refusal: before %q, after %q", before, after)
	}
}

func TestActivationCommandRefusesSymlinkedTrustFileWithoutChangingActiveRelease(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	t.Cleanup(func() { restoreWritable(t, filepath.Join(root, "releases")) })
	_, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate signing key: %v", err)
	}
	trustFile := writeTrustFile(t, root, privateKey.Public().(ed25519.PublicKey))
	first := writeReleaseFixture(t, root, privateKey, "1.0.0", "first")
	activate(t, root, trustFile, first)
	before := activeRelease(t, root)
	linkedTrust := filepath.Join(root, "linked-release.pub")
	if err := os.Symlink(trustFile, linkedTrust); err != nil {
		t.Fatalf("create trust-file symlink: %v", err)
	}
	candidate := writeReleaseFixture(t, root, privateKey, "2.0.0", "second")
	command := exec.Command("go", "run", "./cmd/openbao-activate",
		"--archive", candidate.archive, "--checksum", candidate.checksum,
		"--signature", candidate.signature, "--trust", linkedTrust,
		"--root", filepath.Join(root, "releases"),
	)
	command.Dir = repositoryRoot(t)
	if output, err := command.CombinedOutput(); err == nil {
		t.Fatal("symlinked trust file activation succeeded")
	} else if !strings.Contains(string(output), "trust file") {
		t.Fatalf("symlinked trust error = %q, want trust-file refusal", output)
	}
	if after := activeRelease(t, root); after != before {
		t.Fatalf("active release changed after symlinked trust refusal: before %q, after %q", before, after)
	}
}

func TestActivationCommandRefusesInvalidSignatureWithoutChangingActiveRelease(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	t.Cleanup(func() { restoreWritable(t, filepath.Join(root, "releases")) })
	_, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate signing key: %v", err)
	}
	trustFile := writeTrustFile(t, root, privateKey.Public().(ed25519.PublicKey))
	first := writeReleaseFixture(t, root, privateKey, "1.0.0", "first")
	activate(t, root, trustFile, first)
	before := activeRelease(t, root)
	candidate := writeReleaseFixture(t, root, privateKey, "2.0.0", "second")
	if err := os.WriteFile(candidate.signature, make([]byte, ed25519.SignatureSize), 0o600); err != nil {
		t.Fatalf("corrupt manifest signature: %v", err)
	}
	command := exec.Command("go", "run", "./cmd/openbao-activate",
		"--archive", candidate.archive, "--checksum", candidate.checksum,
		"--signature", candidate.signature, "--trust", trustFile,
		"--root", filepath.Join(root, "releases"),
	)
	command.Dir = repositoryRoot(t)
	if output, err := command.CombinedOutput(); err == nil {
		t.Fatal("invalid signature activation succeeded")
	} else if !strings.Contains(string(output), "signature") {
		t.Fatalf("invalid signature error = %q, want signature refusal", output)
	}
	if after := activeRelease(t, root); after != before {
		t.Fatalf("active release changed after signature refusal: before %q, after %q", before, after)
	}
}

func TestActivationCommandRefusesIncompleteReleaseWithoutChangingActiveRelease(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	t.Cleanup(func() { restoreWritable(t, filepath.Join(root, "releases")) })
	_, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate signing key: %v", err)
	}
	trustFile := writeTrustFile(t, root, privateKey.Public().(ed25519.PublicKey))
	first := writeReleaseFixture(t, root, privateKey, "1.0.0", "first")
	activate(t, root, trustFile, first)
	before := activeRelease(t, root)
	incomplete := writeIncompleteReleaseFixture(t, root, privateKey)
	command := exec.Command("go", "run", "./cmd/openbao-activate",
		"--archive", incomplete.archive, "--checksum", incomplete.checksum,
		"--signature", incomplete.signature, "--trust", trustFile,
		"--root", filepath.Join(root, "releases"),
	)
	command.Dir = repositoryRoot(t)
	if output, err := command.CombinedOutput(); err == nil {
		t.Fatal("incomplete release activation succeeded")
	} else if !strings.Contains(string(output), "does not describe") {
		t.Fatalf("incomplete release error = %q, want incomplete-release refusal", output)
	}
	if after := activeRelease(t, root); after != before {
		t.Fatalf("active release changed after incomplete activation: before %q, after %q", before, after)
	}
}

func TestActivationCommandRefusesCompetingActivationWithoutChangingActiveRelease(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	t.Cleanup(func() { restoreWritable(t, filepath.Join(root, "releases")) })
	_, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate signing key: %v", err)
	}
	trustFile := writeTrustFile(t, root, privateKey.Public().(ed25519.PublicKey))
	first := writeReleaseFixture(t, root, privateKey, "1.0.0", "first")
	activate(t, root, trustFile, first)
	before := activeRelease(t, root)

	lockFile, err := os.OpenFile(filepath.Join(root, "releases", ".activation.lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		t.Fatalf("open activation lock: %v", err)
	}
	defer lockFile.Close()
	if err := syscall.Flock(int(lockFile.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		t.Fatalf("hold activation lock: %v", err)
	}
	defer syscall.Flock(int(lockFile.Fd()), syscall.LOCK_UN)

	candidate := writeReleaseFixture(t, root, privateKey, "2.0.0", "second")
	command := exec.Command("go", "run", "./cmd/openbao-activate",
		"--archive", candidate.archive, "--checksum", candidate.checksum,
		"--signature", candidate.signature, "--trust", trustFile,
		"--root", filepath.Join(root, "releases"),
	)
	command.Dir = repositoryRoot(t)
	if output, err := command.CombinedOutput(); err == nil {
		t.Fatal("competing activation succeeded")
	} else if !strings.Contains(string(output), "already in progress") {
		t.Fatalf("competing activation error = %q, want in-progress refusal", output)
	}
	if after := activeRelease(t, root); after != before {
		t.Fatalf("active release changed after competing activation: before %q, after %q", before, after)
	}
	leftovers, err := filepath.Glob(filepath.Join(root, "releases", ".activation-*"))
	if err != nil {
		t.Fatalf("find candidate staging leftovers: %v", err)
	}
	if len(leftovers) != 0 {
		t.Fatalf("competing activation left staged candidates: %q", leftovers)
	}
}

func activate(t *testing.T, root, trustFile string, fixture releaseFixture) {
	t.Helper()
	command := exec.Command("go", "run", "./cmd/openbao-activate",
		"--archive", fixture.archive,
		"--checksum", fixture.checksum,
		"--signature", fixture.signature,
		"--trust", trustFile,
		"--root", filepath.Join(root, "releases"),
	)
	command.Dir = repositoryRoot(t)
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("activate release: %v; output: %s", err, output)
	}
}

func activeRelease(t *testing.T, root string) string {
	t.Helper()
	contents, err := os.ReadFile(filepath.Join(root, "releases", "active-release.json"))
	if err != nil {
		t.Fatalf("read active release: %v", err)
	}
	var record struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(contents, &record); err != nil {
		t.Fatalf("decode active release: %v", err)
	}
	return record.Version
}

func writeTrustFile(t *testing.T, root string, publicKey ed25519.PublicKey) string {
	t.Helper()
	path := filepath.Join(root, "release.pub")
	if err := os.WriteFile(path, []byte(base64.StdEncoding.EncodeToString(publicKey)+"\n"), 0o600); err != nil {
		t.Fatalf("write trust file: %v", err)
	}
	return path
}

func writeReleaseFixture(t *testing.T, root string, privateKey ed25519.PrivateKey, version, payload string) releaseFixture {
	t.Helper()
	payloadDigest := sha256.Sum256([]byte(payload))
	manifest, err := json.Marshal(releaseManifest{Version: version, Files: []manifestFile{{Path: "plugin.txt", SHA256: hex.EncodeToString(payloadDigest[:])}}})
	if err != nil {
		t.Fatalf("marshal manifest: %v", err)
	}
	archive := filepath.Join(root, version+".tar.gz")
	var bytesBuffer bytes.Buffer
	gzipWriter := gzip.NewWriter(&bytesBuffer)
	tarWriter := tar.NewWriter(gzipWriter)
	writeTarFile(t, tarWriter, "manifest.json", manifest)
	writeTarFile(t, tarWriter, "plugin.txt", []byte(payload))
	if err := tarWriter.Close(); err != nil {
		t.Fatalf("close tar: %v", err)
	}
	if err := gzipWriter.Close(); err != nil {
		t.Fatalf("close gzip: %v", err)
	}
	archiveContents := bytesBuffer.Bytes()
	if err := os.WriteFile(archive, archiveContents, 0o600); err != nil {
		t.Fatalf("write archive: %v", err)
	}
	archiveDigest := sha256.Sum256(archiveContents)
	checksum := archive + ".sha256"
	if err := os.WriteFile(checksum, []byte(hex.EncodeToString(archiveDigest[:])+"  "+filepath.Base(archive)+"\n"), 0o600); err != nil {
		t.Fatalf("write checksum: %v", err)
	}
	signature := archive + ".manifest.sig"
	if err := os.WriteFile(signature, ed25519.Sign(privateKey, manifest), 0o600); err != nil {
		t.Fatalf("write manifest signature: %v", err)
	}
	return releaseFixture{archive: archive, checksum: checksum, signature: signature}
}

func writeIncompleteReleaseFixture(t *testing.T, root string, privateKey ed25519.PrivateKey) releaseFixture {
	t.Helper()
	missingDigest := sha256.Sum256([]byte("missing"))
	manifest, err := json.Marshal(releaseManifest{Version: "2.0.0", Files: []manifestFile{{Path: "missing.txt", SHA256: hex.EncodeToString(missingDigest[:])}}})
	if err != nil {
		t.Fatalf("marshal incomplete manifest: %v", err)
	}
	archive := filepath.Join(root, "incomplete.tar.gz")
	var bytesBuffer bytes.Buffer
	gzipWriter := gzip.NewWriter(&bytesBuffer)
	tarWriter := tar.NewWriter(gzipWriter)
	writeTarFile(t, tarWriter, "manifest.json", manifest)
	if err := tarWriter.Close(); err != nil {
		t.Fatalf("close incomplete tar: %v", err)
	}
	if err := gzipWriter.Close(); err != nil {
		t.Fatalf("close incomplete gzip: %v", err)
	}
	archiveContents := bytesBuffer.Bytes()
	if err := os.WriteFile(archive, archiveContents, 0o600); err != nil {
		t.Fatalf("write incomplete archive: %v", err)
	}
	digest := sha256.Sum256(archiveContents)
	checksum := archive + ".sha256"
	if err := os.WriteFile(checksum, []byte(hex.EncodeToString(digest[:])+"  "+filepath.Base(archive)+"\n"), 0o600); err != nil {
		t.Fatalf("write incomplete checksum: %v", err)
	}
	signature := archive + ".manifest.sig"
	if err := os.WriteFile(signature, ed25519.Sign(privateKey, manifest), 0o600); err != nil {
		t.Fatalf("write incomplete signature: %v", err)
	}
	return releaseFixture{archive: archive, checksum: checksum, signature: signature}
}

func writeTarFile(t *testing.T, writer *tar.Writer, path string, contents []byte) {
	t.Helper()
	if err := writer.WriteHeader(&tar.Header{Name: path, Mode: 0o600, Size: int64(len(contents))}); err != nil {
		t.Fatalf("write tar header: %v", err)
	}
	if _, err := writer.Write(contents); err != nil {
		t.Fatalf("write tar contents: %v", err)
	}
}

func repositoryRoot(t *testing.T) string {
	t.Helper()
	if root := os.Getenv("OPENBAO_TEST_REPOSITORY_ROOT"); root != "" {
		return root
	}
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("resolve test source path")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), ".."))
}

func restoreWritable(t *testing.T, root string) {
	t.Helper()
	_ = filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err == nil {
			_ = os.Chmod(path, 0o700)
		}
		return nil
	})
}
