package activation

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func FuzzParseManifestRejectsMalformedInput(f *testing.F) {
	f.Add([]byte(`{"version":"1.0.0","files":[{"path":"plugin.txt","sha256":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}]}`))
	f.Add([]byte(`{"version":"1.0.0"}{}`))
	f.Add([]byte(`not json`))
	f.Fuzz(func(t *testing.T, input []byte) {
		parsed, err := parseManifest(input)
		if err == nil {
			_ = validateManifest(parsed, map[string][]byte{})
		}
	})
}

func FuzzMalformedManifestCannotChangeActiveRelease(f *testing.F) {
	f.Add([]byte(`not json`))
	f.Add([]byte(`{"version":"2.0.0","files":[]}`))
	f.Fuzz(func(t *testing.T, malformedManifest []byte) {
		root := t.TempDir()
		t.Cleanup(func() { restoreWritableFixture(root) })
		installValidatedFixture(t, root)
		before, err := os.ReadFile(filepath.Join(root, "active-release.json"))
		if err != nil {
			t.Fatalf("read active record before malformed activation: %v", err)
		}
		request := malformedActivationRequest(t, root, malformedManifest)
		if _, err := Activate(request); err == nil {
			t.Fatal("malformed manifest activation succeeded")
		}
		after, err := os.ReadFile(filepath.Join(root, "active-release.json"))
		if err != nil {
			t.Fatalf("read active record after malformed activation: %v", err)
		}
		if !bytes.Equal(before, after) {
			t.Fatal("malformed manifest activation changed the active record")
		}
	})
}

func restoreWritableFixture(root string) {
	_ = filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err == nil {
			_ = os.Chmod(path, 0o700)
		}
		return nil
	})
}

func installValidatedFixture(t *testing.T, root string) {
	t.Helper()
	payload := []byte("known-good")
	digest := sha256.Sum256(payload)
	manifestContents, err := json.Marshal(manifest{Version: "1.0.0", Files: []manifestFile{{Path: "plugin.txt", SHA256: hex.EncodeToString(digest[:])}}})
	if err != nil {
		t.Fatalf("marshal active fixture manifest: %v", err)
	}
	directory := filepath.Join(root, "versions", "1.0.0")
	if err := os.MkdirAll(directory, 0o700); err != nil {
		t.Fatalf("create active fixture: %v", err)
	}
	if err := os.WriteFile(filepath.Join(directory, "manifest.json"), manifestContents, 0o444); err != nil {
		t.Fatalf("write active fixture manifest: %v", err)
	}
	if err := os.WriteFile(filepath.Join(directory, "plugin.txt"), payload, 0o444); err != nil {
		t.Fatalf("write active fixture payload: %v", err)
	}
	if err := os.Chmod(directory, 0o555); err != nil {
		t.Fatalf("seal active fixture: %v", err)
	}
	manifestDigest := sha256.Sum256(manifestContents)
	if err := writeActiveReleaseRecord(root, ActiveReleaseRecord{Version: "1.0.0", ManifestSHA256: hex.EncodeToString(manifestDigest[:])}); err != nil {
		t.Fatalf("write active fixture record: %v", err)
	}
}

func malformedActivationRequest(t *testing.T, root string, manifestContents []byte) Request {
	t.Helper()
	archive := filepath.Join(root, "candidate.tar.gz")
	var contents bytes.Buffer
	gzipWriter := gzip.NewWriter(&contents)
	tarWriter := tar.NewWriter(gzipWriter)
	if err := tarWriter.WriteHeader(&tar.Header{Name: "manifest.json", Mode: 0o600, Size: int64(len(manifestContents))}); err != nil {
		t.Fatalf("write malformed manifest tar header: %v", err)
	}
	if _, err := tarWriter.Write(manifestContents); err != nil {
		t.Fatalf("write malformed manifest: %v", err)
	}
	if err := tarWriter.Close(); err != nil {
		t.Fatalf("close malformed manifest tar: %v", err)
	}
	if err := gzipWriter.Close(); err != nil {
		t.Fatalf("close malformed manifest archive: %v", err)
	}
	archiveContents := contents.Bytes()
	if err := os.WriteFile(archive, archiveContents, 0o600); err != nil {
		t.Fatalf("write malformed archive: %v", err)
	}
	digest := sha256.Sum256(archiveContents)
	checksum := archive + ".sha256"
	if err := os.WriteFile(checksum, []byte(hex.EncodeToString(digest[:])+"  candidate.tar.gz\n"), 0o600); err != nil {
		t.Fatalf("write malformed checksum: %v", err)
	}
	trust := filepath.Join(root, "trust.pub")
	if err := os.WriteFile(trust, []byte(base64.StdEncoding.EncodeToString(make(ed25519.PublicKey, ed25519.PublicKeySize))), 0o600); err != nil {
		t.Fatalf("write malformed trust fixture: %v", err)
	}
	signature := archive + ".sig"
	if err := os.WriteFile(signature, make([]byte, ed25519.SignatureSize), 0o600); err != nil {
		t.Fatalf("write malformed signature fixture: %v", err)
	}
	return Request{Archive: archive, DetachedHash: checksum, ManifestProof: signature, TrustFile: trust, Root: root}
}
