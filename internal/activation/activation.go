// Package activation admits locally supplied, signed release archives.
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
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
)

var versionPattern = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+(?:[-+][0-9A-Za-z.-]+)?$`)

// Request identifies all local inputs required to activate one candidate.
// It intentionally contains no URL, key-discovery, or release-selection fields.
type Request struct {
	Archive       string
	DetachedHash  string
	ManifestProof string
	TrustFile     string
	Root          string
}

// ActiveReleaseRecord is the only mutable selector. Its release directory is immutable.
type ActiveReleaseRecord struct {
	Version        string `json:"version"`
	ManifestSHA256 string `json:"manifest_sha256"`
}

type admittedCandidate struct {
	record  ActiveReleaseRecord
	staging string
}

type candidateAdmission struct{}

type immutableReleaseStore struct {
	root string
}

type releaseTreePolicy uint8

const (
	candidateReleaseTree releaseTreePolicy = iota
	installedReleaseTree
)

type manifest struct {
	Version string         `json:"version"`
	Files   []manifestFile `json:"files"`
}

type manifestFile struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

// Activate admits one release candidate and asks the immutable store to select it.
func Activate(request Request) (ActiveReleaseRecord, error) {
	candidate, err := (candidateAdmission{}).Admit(request)
	if err != nil {
		return ActiveReleaseRecord{}, err
	}
	defer os.RemoveAll(candidate.staging)
	return (immutableReleaseStore{root: request.Root}).Apply(candidate)
}

func (candidateAdmission) Admit(request Request) (admittedCandidate, error) {
	if err := validateRequest(request); err != nil {
		return admittedCandidate{}, err
	}
	archiveContents, err := verifyDetachedHash(request.Archive, request.DetachedHash)
	if err != nil {
		return admittedCandidate{}, err
	}
	publicKey, err := readTrustKey(request.TrustFile)
	if err != nil {
		return admittedCandidate{}, err
	}
	if err := os.MkdirAll(request.Root, 0o700); err != nil {
		return admittedCandidate{}, fmt.Errorf("create release root: %w", err)
	}
	staging, err := os.MkdirTemp(request.Root, ".activation-")
	if err != nil {
		return admittedCandidate{}, fmt.Errorf("create activation staging directory: %w", err)
	}
	keepStaging := false
	defer func() {
		if !keepStaging {
			_ = os.RemoveAll(staging)
		}
	}()
	contents, parsed, err := unpackAndValidate(archiveContents, staging)
	if err != nil {
		return admittedCandidate{}, err
	}
	proof, err := os.ReadFile(request.ManifestProof)
	if err != nil {
		return admittedCandidate{}, fmt.Errorf("read manifest signature: %w", err)
	}
	if !ed25519.Verify(publicKey, contents["manifest.json"], proof) {
		return admittedCandidate{}, errors.New("manifest signature verification failed")
	}
	if err := validateManifest(parsed, contents); err != nil {
		return admittedCandidate{}, err
	}
	if err := sealCandidateContents(staging); err != nil {
		return admittedCandidate{}, err
	}
	manifestDigest := sha256.Sum256(contents["manifest.json"])
	keepStaging = true
	return admittedCandidate{record: ActiveReleaseRecord{Version: parsed.Version, ManifestSHA256: hex.EncodeToString(manifestDigest[:])}, staging: staging}, nil
}

func validateRequest(request Request) error {
	if request.Archive == "" || request.DetachedHash == "" || request.ManifestProof == "" || request.TrustFile == "" || request.Root == "" {
		return errors.New("archive, checksum, signature, trust file, and root are required")
	}
	return nil
}

func verifyDetachedHash(archive, checksumFile string) ([]byte, error) {
	checksum, err := os.ReadFile(checksumFile)
	if err != nil {
		return nil, fmt.Errorf("read detached checksum: %w", err)
	}
	fields := strings.Fields(string(checksum))
	if len(fields) != 2 || fields[1] != filepath.Base(archive) || !isDigest(fields[0]) {
		return nil, errors.New("detached checksum is invalid")
	}
	archiveContents, err := os.ReadFile(archive)
	if err != nil {
		return nil, fmt.Errorf("read release archive: %w", err)
	}
	digest := sha256.Sum256(archiveContents)
	if !strings.EqualFold(fields[0], hex.EncodeToString(digest[:])) {
		return nil, errors.New("release archive checksum verification failed")
	}
	return archiveContents, nil
}

func readTrustKey(path string) (ed25519.PublicKey, error) {
	file, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return nil, fmt.Errorf("open trust file: %w", err)
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return nil, fmt.Errorf("inspect trust file: %w", err)
	}
	if !info.Mode().IsRegular() || info.Mode()&0o022 != 0 {
		return nil, errors.New("trust file is not a safe regular file")
	}
	contents, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("read trust file: %w", err)
	}
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(contents)))
	if err != nil || len(decoded) != ed25519.PublicKeySize {
		return nil, errors.New("trust file does not contain one Ed25519 public key")
	}
	return ed25519.PublicKey(decoded), nil
}

func unpackAndValidate(archiveContents []byte, destination string) (map[string][]byte, manifest, error) {
	gzipReader, err := gzip.NewReader(bytes.NewReader(archiveContents))
	if err != nil {
		return nil, manifest{}, errors.New("release archive is not a gzip tar archive")
	}
	defer gzipReader.Close()
	tarReader := tar.NewReader(gzipReader)
	contents := make(map[string][]byte)
	for {
		header, err := tarReader.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, manifest{}, fmt.Errorf("read release archive: %w", err)
		}
		if !header.FileInfo().Mode().IsRegular() || !safeArchivePath(header.Name) {
			return nil, manifest{}, errors.New("release archive contains an unsafe entry")
		}
		if _, exists := contents[header.Name]; exists {
			return nil, manifest{}, errors.New("release archive contains duplicate entries")
		}
		if header.Size < 0 || header.Size > 64<<20 {
			return nil, manifest{}, errors.New("release archive entry exceeds the activation limit")
		}
		bytes, err := io.ReadAll(io.LimitReader(tarReader, header.Size+1))
		if err != nil || int64(len(bytes)) != header.Size {
			return nil, manifest{}, errors.New("release archive entry is incomplete")
		}
		contents[header.Name] = bytes
		path := filepath.Join(destination, filepath.FromSlash(header.Name))
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			return nil, manifest{}, fmt.Errorf("create release directory: %w", err)
		}
		if err := os.WriteFile(path, bytes, 0o600); err != nil {
			return nil, manifest{}, fmt.Errorf("stage release file: %w", err)
		}
	}
	manifestContents, exists := contents["manifest.json"]
	if !exists {
		return nil, manifest{}, errors.New("release archive has no manifest")
	}
	parsed, err := parseManifest(manifestContents)
	if err != nil {
		return nil, manifest{}, errors.New("release manifest is invalid")
	}
	return contents, parsed, nil
}

func parseManifest(contents []byte) (manifest, error) {
	var parsed manifest
	decoder := json.NewDecoder(strings.NewReader(string(contents)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&parsed); err != nil {
		return manifest{}, err
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return manifest{}, errors.New("trailing manifest data")
	}
	return parsed, nil
}

func validateManifest(parsed manifest, contents map[string][]byte) error {
	if !versionPattern.MatchString(parsed.Version) || parsed.Version == "latest" || len(parsed.Files) == 0 {
		return errors.New("release manifest has an invalid version or empty file set")
	}
	if len(contents) != len(parsed.Files)+1 {
		return errors.New("release manifest does not describe exactly the archive contents")
	}
	seen := make(map[string]struct{}, len(parsed.Files))
	for _, declared := range parsed.Files {
		if declared.Path == "manifest.json" || !safeArchivePath(declared.Path) || !isDigest(declared.SHA256) {
			return errors.New("release manifest contains an unsafe file declaration")
		}
		if _, exists := seen[declared.Path]; exists {
			return errors.New("release manifest contains duplicate file declarations")
		}
		seen[declared.Path] = struct{}{}
		contents, exists := contents[declared.Path]
		if !exists {
			return errors.New("release manifest describes a missing file")
		}
		digest := sha256.Sum256(contents)
		if !strings.EqualFold(declared.SHA256, hex.EncodeToString(digest[:])) {
			return errors.New("release manifest file checksum verification failed")
		}
	}
	return nil
}

func (store immutableReleaseStore) Apply(candidate admittedCandidate) (ActiveReleaseRecord, error) {
	if err := os.MkdirAll(filepath.Join(store.root, "versions"), 0o700); err != nil {
		return ActiveReleaseRecord{}, fmt.Errorf("create release root: %w", err)
	}
	unlock, err := acquireActivationLock(store.root)
	if err != nil {
		return ActiveReleaseRecord{}, err
	}
	defer unlock()
	if err := validateActiveReleaseRecord(store.root); err != nil {
		return ActiveReleaseRecord{}, err
	}
	if err := validateCandidate(candidate); err != nil {
		return ActiveReleaseRecord{}, err
	}
	finalDirectory := filepath.Join(store.root, "versions", candidate.record.Version)
	if _, err := os.Lstat(finalDirectory); err == nil {
		if err := validateInstalledRelease(finalDirectory, candidate.record); err != nil {
			return ActiveReleaseRecord{}, err
		}
		if err := writeActiveReleaseRecord(store.root, candidate.record); err != nil {
			return ActiveReleaseRecord{}, err
		}
		return candidate.record, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return ActiveReleaseRecord{}, fmt.Errorf("inspect release destination: %w", err)
	}
	if err := os.Rename(candidate.staging, finalDirectory); err != nil {
		return ActiveReleaseRecord{}, fmt.Errorf("install immutable release: %w", err)
	}
	if err := os.Chmod(finalDirectory, 0o555); err != nil {
		return ActiveReleaseRecord{}, fmt.Errorf("seal immutable release directory: %w", err)
	}
	if err := writeActiveReleaseRecord(store.root, candidate.record); err != nil {
		return ActiveReleaseRecord{}, err
	}
	return candidate.record, nil
}

func acquireActivationLock(root string) (func(), error) {
	lock, err := os.OpenFile(filepath.Join(root, ".activation.lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, fmt.Errorf("open activation lock: %w", err)
	}
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		lock.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) || errors.Is(err, syscall.EAGAIN) {
			return nil, errors.New("activation already in progress")
		}
		return nil, fmt.Errorf("acquire activation lock: %w", err)
	}
	return func() {
		_ = syscall.Flock(int(lock.Fd()), syscall.LOCK_UN)
		_ = lock.Close()
	}, nil
}

func validateActiveReleaseRecord(root string) error {
	contents, err := os.ReadFile(filepath.Join(root, "active-release.json"))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read active release record: %w", err)
	}
	var record ActiveReleaseRecord
	if err := json.Unmarshal(contents, &record); err != nil || !versionPattern.MatchString(record.Version) || !isDigest(record.ManifestSHA256) {
		return errors.New("active release record is invalid")
	}
	return validateInstalledRelease(filepath.Join(root, "versions", record.Version), record)
}

func validateInstalledRelease(directory string, record ActiveReleaseRecord) error {
	return validateReleaseTree(directory, record, installedReleaseTree)
}

func validateReleaseTree(directory string, record ActiveReleaseRecord, policy releaseTreePolicy) error {
	info, err := os.Lstat(directory)
	if err != nil || !info.IsDir() || (policy == installedReleaseTree && info.Mode()&0o222 != 0) {
		return errors.New("installed release is not an immutable directory")
	}
	manifestContents, err := os.ReadFile(filepath.Join(directory, "manifest.json"))
	if err != nil {
		return errors.New("active release record does not select an installed release")
	}
	digest := sha256.Sum256(manifestContents)
	if record.ManifestSHA256 != hex.EncodeToString(digest[:]) {
		return errors.New("active release record does not match its immutable release")
	}
	parsed, err := parseManifest(manifestContents)
	if err != nil || parsed.Version != record.Version {
		return errors.New("installed release manifest is invalid")
	}
	contents := map[string][]byte{"manifest.json": manifestContents}
	if err := filepath.Walk(directory, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if path == directory {
			return nil
		}
		if info.IsDir() {
			if info.Mode()&0o222 != 0 {
				return errors.New("release has a writable directory")
			}
			return nil
		}
		if !info.Mode().IsRegular() || info.Mode()&0o222 != 0 {
			return errors.New("release has a writable or unsafe file")
		}
		relative, err := filepath.Rel(directory, path)
		if err != nil {
			return err
		}
		name := filepath.ToSlash(relative)
		if name == "manifest.json" {
			return nil
		}
		contents[name], err = os.ReadFile(path)
		return err
	}); err != nil {
		return fmt.Errorf("inspect installed release: %w", err)
	}
	if err := validateManifest(parsed, contents); err != nil {
		return fmt.Errorf("installed release payload verification failed: %w", err)
	}
	return nil
}

func validateCandidate(candidate admittedCandidate) error {
	return validateReleaseTree(candidate.staging, candidate.record, candidateReleaseTree)
}

func writeActiveReleaseRecord(root string, record ActiveReleaseRecord) error {
	contents, err := json.Marshal(record)
	if err != nil {
		return fmt.Errorf("encode active release record: %w", err)
	}
	temporary, err := os.CreateTemp(root, ".active-release-")
	if err != nil {
		return fmt.Errorf("create active release record: %w", err)
	}
	path := temporary.Name()
	defer os.Remove(path)
	if err := temporary.Chmod(0o600); err != nil {
		temporary.Close()
		return fmt.Errorf("secure active release record: %w", err)
	}
	if _, err := temporary.Write(contents); err != nil {
		temporary.Close()
		return fmt.Errorf("write active release record: %w", err)
	}
	if err := temporary.Close(); err != nil {
		return fmt.Errorf("close active release record: %w", err)
	}
	if err := os.Rename(path, filepath.Join(root, "active-release.json")); err != nil {
		return fmt.Errorf("select active release: %w", err)
	}
	return nil
}

func sealCandidateContents(path string) error {
	return filepath.Walk(path, func(current string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if current == path {
			return nil
		}
		if info.IsDir() {
			return os.Chmod(current, 0o555)
		}
		return os.Chmod(current, 0o444)
	})
}

func safeArchivePath(path string) bool {
	return path != "" && !strings.HasPrefix(path, "/") && filepath.ToSlash(filepath.Clean(path)) == path && path != "." && !strings.HasPrefix(path, "../")
}

func isDigest(value string) bool {
	if len(value) != sha256.Size*2 {
		return false
	}
	_, err := hex.DecodeString(value)
	return err == nil
}
