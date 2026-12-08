package updater

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestArtifactNames(t *testing.T) {
	for _, tc := range []struct{ system, arch, archive, exe string }{
		{"linux", "amd64", "mailrail_0.1.0_linux_amd64.tar.gz", "mailrail"},
		{"darwin", "arm64", "mailrail_0.1.0_darwin_arm64.tar.gz", "mailrail"},
		{"windows", "amd64", "mailrail_0.1.0_windows_amd64.zip", "mailrail.exe"},
	} {
		t.Run(tc.system, func(t *testing.T) {
			name, binary := artifactNames("v0.1.0", tc.system, tc.arch)
			if name != tc.archive || binary != tc.exe {
				t.Fatalf("got %q and %q, want %q and %q", name, binary, tc.archive, tc.exe)
			}
		})
	}
}

func TestUpdate(t *testing.T) {
	const tag = "v0.2.0"
	archiveName, binaryName := artifactNames(tag, runtime.GOOS, runtime.GOARCH)
	archive := testArchive(t, binaryName)
	releaseURL := downloadPrefix + tag + "/"
	for _, tc := range []struct {
		name, current, wantBinary, wantErr string
		badChecksum, missingAsset          bool
	}{
		{name: "new stable release", current: "v0.1.0", wantBinary: "new"},
		{name: "already installed", current: "0.2.0", wantBinary: "old"},
		{name: "keeps a newer build", current: "v0.3.0", wantBinary: "old"},
		{name: "stable replaces a development version", current: "v0.2.0-0.20260101000000-123456789abc", wantBinary: "new"},
		{name: "checksum mismatch", current: "v0.1.0", wantBinary: "old", wantErr: "checksum does not match", badChecksum: true},
		{name: "wrong architecture only", current: "v0.1.0", wantBinary: "old", wantErr: "has no asset named", missingAsset: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			executable := filepath.Join(t.TempDir(), binaryName)
			if err := os.WriteFile(executable, []byte("old"), 0755); err != nil {
				t.Fatal(err)
			}
			name := archiveName
			if tc.missingAsset {
				name = "mailrail_0.2.0_other_arch.zip"
			}
			release := githubRelease{TagName: tag, Assets: []asset{
				{Name: name, URL: releaseURL + name},
				{Name: checksumsName, URL: releaseURL + checksumsName},
			}}
			metadata, err := json.Marshal(release)
			if err != nil {
				t.Fatal(err)
			}
			checksum := fmt.Sprintf("%x", sha256.Sum256(archive))
			if tc.badChecksum {
				checksum = strings.Repeat("0", 64)
			}
			get := func(url string) (*http.Response, error) {
				var data []byte
				switch url {
				case releasesURL:
					data = metadata
				case releaseURL + checksumsName:
					if tc.current == "0.2.0" || tc.current == "v0.3.0" {
						t.Fatal("up-to-date check unexpectedly downloaded an asset")
					}
					data = fmt.Appendf(nil, "%s  %s\n", checksum, archiveName)
				case releaseURL + archiveName:
					data = archive
				default:
					t.Fatalf("unexpected request for %q", url)
				}
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewReader(data))}, nil
			}
			err = update(tc.current, executable, get, io.Discard)
			if tc.wantErr == "" && err != nil || tc.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tc.wantErr)) {
				t.Fatalf("update returned %v, want %q", err, tc.wantErr)
			}
			got, err := os.ReadFile(executable)
			if err != nil || string(got) != tc.wantBinary {
				t.Fatalf("executable is %q (%v), want %q", got, err, tc.wantBinary)
			}
		})
	}
}

func TestReplaceWindowsRestoresOldExecutable(t *testing.T) {
	dir := t.TempDir()
	executable := filepath.Join(dir, "mailrail.exe")
	replacement := filepath.Join(dir, "new.exe")
	if err := os.WriteFile(executable, []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	injected := errors.New("rename blocked")
	err := replaceWindows(executable, replacement, func(from, to string) error {
		if from == replacement {
			return injected
		}
		return os.Rename(from, to)
	})
	if !errors.Is(err, injected) {
		t.Fatalf("got %v, want %v", err, injected)
	}
	got, err := os.ReadFile(executable)
	if err != nil || string(got) != "old" {
		t.Fatalf("executable is %q (%v) after rollback", got, err)
	}
}

func testArchive(t *testing.T, binaryName string) []byte {
	t.Helper()
	var buffer bytes.Buffer
	if strings.HasSuffix(binaryName, ".exe") {
		archive := zip.NewWriter(&buffer)
		file, err := archive.Create(binaryName)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(file, "new"); err != nil {
			t.Fatal(err)
		}
		if err := archive.Close(); err != nil {
			t.Fatal(err)
		}
	} else {
		compressed := gzip.NewWriter(&buffer)
		archive := tar.NewWriter(compressed)
		if err := archive.WriteHeader(&tar.Header{Name: binaryName, Mode: 0755, Size: 3}); err != nil {
			t.Fatal(err)
		}
		if _, err := archive.Write([]byte("new")); err != nil {
			t.Fatal(err)
		}
		if err := errors.Join(archive.Close(), compressed.Close()); err != nil {
			t.Fatal(err)
		}
	}
	return buffer.Bytes()
}
