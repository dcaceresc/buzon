package updater

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	goversion "go/version"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/dcaceresc/mailrail/internal/httpclient"
)

const (
	releasesURL    = "https://api.github.com/repos/dcaceresc/mailrail/releases/latest"
	downloadPrefix = "https://github.com/dcaceresc/mailrail/releases/download/"
	checksumsName  = "checksums.txt"
	maxArchiveSize = 128 << 20
)

var stableTag = regexp.MustCompile(`^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)

type githubRelease struct {
	TagName string  `json:"tag_name"`
	Assets  []asset `json:"assets"`
}

type asset struct {
	Name string `json:"name"`
	URL  string `json:"browser_download_url"`
}

// RunUpdateCLI installs the latest stable binary published on GitHub Releases.
func RunUpdateCLI(current string) error {
	executable, err := os.Executable()
	if err != nil {
		return fmt.Errorf("locate running executable: %w", err)
	}
	executable, err = filepath.EvalSymlinks(executable)
	if err != nil {
		return fmt.Errorf("resolve running executable: %w", err)
	}
	client := httpclient.NewWithRedirectCap(httpclient.UpdateCheckTimeout, 5)
	return update(current, executable, client.Get, os.Stdout)
}

func update(current, executable string, get func(string) (*http.Response, error), output io.Writer) error {
	body, err := download(get, releasesURL)
	if err != nil {
		return fmt.Errorf("check GitHub Releases: %w", err)
	}
	defer body.Close()

	var release githubRelease
	if err := json.NewDecoder(io.LimitReader(body, 1<<20)).Decode(&release); err != nil {
		return fmt.Errorf("read GitHub release: %w", err)
	}
	if !stableTag.MatchString(release.TagName) {
		return fmt.Errorf("invalid stable release tag %q", release.TagName)
	}
	if !isNewer(release.TagName, current) {
		fmt.Fprintf(output, "Mailrail is already up to date (%s).\n", current)
		return nil
	}

	assetName, binaryName := artifactNames(release.TagName, runtime.GOOS, runtime.GOARCH)
	assetURL, err := release.assetURL(assetName)
	if err != nil {
		return err
	}
	checksumsURL, err := release.assetURL(checksumsName)
	if err != nil {
		return err
	}
	expected, err := archiveChecksum(get, checksumsURL, assetName)
	if err != nil {
		return err
	}

	dir, err := os.MkdirTemp("", "mailrail-update-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)

	archivePath := filepath.Join(dir, assetName)
	if err := downloadArchive(get, assetURL, archivePath, expected); err != nil {
		return err
	}
	if err := replaceExecutable(executable, func(dst io.Writer) error {
		return extractBinary(dst, archivePath, binaryName)
	}); err != nil {
		return err
	}
	fmt.Fprintf(output, "Updated Mailrail to %s.\n", release.TagName)
	return nil
}

func isNewer(tag, current string) bool {
	current = strings.TrimPrefix(current, "v")
	core, suffix, _ := strings.Cut(current, "-")
	core, _, _ = strings.Cut(core, "+")
	currentVersion := "go" + core
	if !goversion.IsValid(currentVersion) {
		return true // Local development builds have no comparable version.
	}
	comparison := goversion.Compare("go"+strings.TrimPrefix(tag, "v"), currentVersion)
	return comparison > 0 || comparison == 0 && suffix != ""
}

func artifactNames(tag, system, arch string) (archive, executable string) {
	archive = fmt.Sprintf("mailrail_%s_%s_%s", strings.TrimPrefix(tag, "v"), system, arch)
	if system == "windows" {
		return archive + ".zip", "mailrail.exe"
	}
	return archive + ".tar.gz", "mailrail"
}

func (release githubRelease) assetURL(name string) (string, error) {
	for _, asset := range release.Assets {
		if asset.Name == name {
			if asset.URL != downloadPrefix+release.TagName+"/"+name {
				return "", fmt.Errorf("unexpected GitHub download URL for %s", name)
			}
			return asset.URL, nil
		}
	}
	return "", fmt.Errorf("GitHub release %s has no asset named %s", release.TagName, name)
}

func download(get func(string) (*http.Response, error), url string) (io.ReadCloser, error) {
	response, err := get(url)
	if err != nil {
		return nil, err
	}
	if response.StatusCode != http.StatusOK {
		response.Body.Close()
		return nil, fmt.Errorf("GitHub returned HTTP %d", response.StatusCode)
	}
	return response.Body, nil
}

func archiveChecksum(get func(string) (*http.Response, error), url, name string) (string, error) {
	body, err := download(get, url)
	if err != nil {
		return "", fmt.Errorf("download checksums: %w", err)
	}
	defer body.Close()
	data, err := io.ReadAll(io.LimitReader(body, 1<<20))
	if err != nil {
		return "", fmt.Errorf("read checksums: %w", err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 2 && fields[1] == name {
			sum, err := hex.DecodeString(fields[0])
			if err != nil || len(sum) != sha256.Size {
				return "", fmt.Errorf("invalid SHA-256 checksum for %s", name)
			}
			return strings.ToLower(fields[0]), nil
		}
	}
	return "", fmt.Errorf("release checksums do not include %s", name)
}

func downloadArchive(get func(string) (*http.Response, error), url, path, expected string) error {
	body, err := download(get, url)
	if err != nil {
		return fmt.Errorf("download release archive: %w", err)
	}
	defer body.Close()
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	hash := sha256.New()
	copyErr := copyBounded(io.MultiWriter(file, hash), body)
	if err := errors.Join(copyErr, file.Close()); err != nil {
		return fmt.Errorf("save release archive: %w", err)
	}
	if hex.EncodeToString(hash.Sum(nil)) != expected {
		return fmt.Errorf("SHA-256 checksum does not match for %s", filepath.Base(path))
	}
	return nil
}

func copyBounded(dst io.Writer, src io.Reader) error {
	size, err := io.Copy(dst, io.LimitReader(src, maxArchiveSize+1))
	if err != nil {
		return err
	}
	if size == 0 {
		return errors.New("release artifact is empty")
	}
	if size > maxArchiveSize {
		return errors.New("release artifact exceeds the maximum size")
	}
	return nil
}

func extractBinary(dst io.Writer, archivePath, binaryName string) error {
	if strings.HasSuffix(archivePath, ".zip") {
		archive, err := zip.OpenReader(archivePath)
		if err != nil {
			return err
		}
		defer archive.Close()
		for _, entry := range archive.File {
			if entry.Name == binaryName && entry.Mode().IsRegular() {
				file, err := entry.Open()
				if err != nil {
					return err
				}
				return errors.Join(copyBounded(dst, file), file.Close())
			}
		}
	} else {
		file, err := os.Open(archivePath)
		if err != nil {
			return err
		}
		defer file.Close()
		compressed, err := gzip.NewReader(file)
		if err != nil {
			return err
		}
		defer compressed.Close()
		archive := tar.NewReader(compressed)
		for {
			entry, err := archive.Next()
			if err == io.EOF {
				break
			}
			if err != nil {
				return err
			}
			if entry.Name == binaryName && entry.FileInfo().Mode().IsRegular() {
				return copyBounded(dst, archive)
			}
		}
	}
	return fmt.Errorf("release archive does not contain %s", binaryName)
}

func replaceExecutable(executable string, write func(io.Writer) error) error {
	stage, err := os.MkdirTemp(filepath.Dir(executable), ".mailrail-update-*")
	if err != nil {
		return fmt.Errorf("prepare replacement: %w", err)
	}
	defer os.RemoveAll(stage)

	replacement := filepath.Join(stage, filepath.Base(executable))
	file, err := os.OpenFile(replacement, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0755)
	if err != nil {
		return err
	}
	writeErr := write(file)
	if writeErr == nil {
		writeErr = file.Sync()
	}
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return fmt.Errorf("prepare new executable: %w", err)
	}

	if runtime.GOOS != "windows" {
		return os.Rename(replacement, executable)
	}
	return replaceWindows(executable, replacement, os.Rename)
}

// Windows permits renaming the current executable but may block overwriting it.
func replaceWindows(executable, replacement string, rename func(string, string) error) error {
	backup := executable + ".old"
	if err := rename(executable, backup); err != nil {
		return fmt.Errorf("move existing executable: %w", err)
	}
	if err := rename(replacement, executable); err != nil {
		if restoreErr := rename(backup, executable); restoreErr != nil {
			return fmt.Errorf("replace executable: %w; restore failed: %v (backup at %s)", err, restoreErr, backup)
		}
		return fmt.Errorf("replace executable: %w", err)
	}
	return nil
}
