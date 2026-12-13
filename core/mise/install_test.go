package mise

import (
	"archive/zip"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alexflint/go-filemutex"
	"github.com/stretchr/testify/require"
)

func TestDownloadArchiveClassifiesStatusCodes(t *testing.T) {
	tests := []struct {
		status      int
		isTemporary bool
	}{
		{status: http.StatusOK},
		{status: http.StatusNotFound},
		{status: http.StatusForbidden},
		{status: http.StatusRequestTimeout, isTemporary: true},
		{status: http.StatusTooManyRequests, isTemporary: true},
		{status: http.StatusInternalServerError, isTemporary: true},
		{status: http.StatusServiceUnavailable, isTemporary: true},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("status-%d", tt.status), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.status)
			}))
			defer server.Close()

			err := downloadArchive(server.URL, filepath.Join(t.TempDir(), "mise.tar.gz"))

			if tt.status == http.StatusOK {
				require.NoError(t, err)
				return
			}

			require.Error(t, err)
			require.Equal(t, tt.isTemporary, IsTemporary(err))
		})
	}
}

func TestDownloadArchiveWritesTheResponseBody(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		_, _ = w.Write([]byte("archive contents"))
	}))
	defer server.Close()

	archivePath := filepath.Join(t.TempDir(), "mise.tar.gz")
	require.NoError(t, downloadArchive(server.URL, archivePath))

	// the download is attempted once; retries are the caller's decision
	require.EqualValues(t, 1, requests.Load())

	contents, err := os.ReadFile(archivePath)
	require.NoError(t, err)
	require.Equal(t, "archive contents", string(contents))
}

func TestDownloadArchiveTransportFailureIsTemporary(t *testing.T) {
	// closing the server up front guarantees a connection error rather than a response
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	url := server.URL
	server.Close()

	err := downloadArchive(url, filepath.Join(t.TempDir(), "mise.tar.gz"))
	require.True(t, IsTemporary(err))
}

// the install path wraps the download error several times before a caller sees it
func TestEnsureInstalledKeepsTemporaryFailuresDetectable(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()

	originalBase := githubReleaseBase
	githubReleaseBase = server.URL
	t.Cleanup(func() { githubReleaseBase = originalBase })

	_, err := ensureInstalled(filepath.Join(t.TempDir(), "mise"))
	require.Error(t, err)
	require.True(t, IsTemporary(err))
}

func TestEnsureInstalledUsesBinaryInstalledWhileWaiting(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	originalBase := githubReleaseBase
	githubReleaseBase = server.URL
	t.Cleanup(func() { githubReleaseBase = originalBase })

	cacheDir := t.TempDir()
	// holding the lock stands in for another process that is mid-install
	mu, err := filemutex.New(filepath.Join(cacheDir, "install.lock"))
	require.NoError(t, err)
	require.NoError(t, mu.Lock())

	type result struct {
		path string
		err  error
	}
	done := make(chan result, 1)
	go func() {
		path, err := ensureInstalled(cacheDir)
		done <- result{path, err}
	}()

	select {
	case <-done:
		t.Fatal("ensureInstalled did not wait for the install lock")
	case <-time.After(200 * time.Millisecond):
	}

	require.NoError(t, os.WriteFile(getBinaryPath(cacheDir), []byte("installed"), 0755))
	require.NoError(t, mu.Close())

	got := <-done
	require.NoError(t, got.err)
	require.Equal(t, getBinaryPath(cacheDir), got.path)
	require.Zero(t, requests.Load())
}

func writeTestZip(t *testing.T, names ...string) string {
	t.Helper()

	archivePath := filepath.Join(t.TempDir(), "mise.zip")
	f, err := os.Create(archivePath)
	require.NoError(t, err)

	w := zip.NewWriter(f)
	for _, name := range names {
		entry, err := w.Create(name)
		require.NoError(t, err)
		_, err = entry.Write([]byte("contents of " + name))
		require.NoError(t, err)
	}
	require.NoError(t, w.Close())
	require.NoError(t, f.Close())

	return archivePath
}

func TestExtractZipSelectsTheMiseBinary(t *testing.T) {
	// same layout as the official windows archive, with the shim ahead of the real binary
	archivePath := writeTestZip(t, "mise/README.md", "mise/bin/mise-shim.exe", "mise/bin/mise.exe")
	binaryPath := filepath.Join(t.TempDir(), "mise-1.2.3.exe")

	require.NoError(t, extractZip(archivePath, binaryPath))

	contents, err := os.ReadFile(binaryPath)
	require.NoError(t, err)
	require.Equal(t, "contents of mise/bin/mise.exe", string(contents))
}

func TestExtractZipFailsWithoutTheMiseBinary(t *testing.T) {
	// the shim alone must not be installed as mise
	archivePath := writeTestZip(t, "mise/bin/mise-shim.exe")
	installDir := t.TempDir()

	err := extractZip(archivePath, filepath.Join(installDir, "mise-1.2.3.exe"))
	require.ErrorContains(t, err, "binary not found in archive")

	// no binary or temp file is left behind
	entries, err := os.ReadDir(installDir)
	require.NoError(t, err)
	require.Empty(t, entries)
}

func TestIsTemporaryUnwrapsWrappedErrors(t *testing.T) {
	temporary := &TemporaryError{URL: "https://example.com", Err: fmt.Errorf("i/o timeout")}

	require.True(t, IsTemporary(fmt.Errorf("failed to ensure mise is installed: %w", temporary)))
	require.False(t, IsTemporary(fmt.Errorf("binary not found in archive")))
	require.False(t, IsTemporary(nil))
}
