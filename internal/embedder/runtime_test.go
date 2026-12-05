package embedder

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func runtimeWheel(t *testing.T, entries map[string]string) ([]byte, string) {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, body := range entries {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatalf("create zip entry: %v", err)
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Fatalf("write zip entry: %v", err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("close zip: %v", err)
	}
	data := buf.Bytes()
	sum := sha256.Sum256(data)
	return data, hex.EncodeToString(sum[:])
}

func TestInstallRuntimeLibrary(t *testing.T) {
	data, sum := runtimeWheel(t, map[string]string{ortLibraryEntry: "library-bytes"})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(data)
	}))
	defer server.Close()

	libPath := filepath.Join(t.TempDir(), ortLibraryName)
	if err := installRuntimeLibrary(server.URL, sum, libPath); err != nil {
		t.Fatalf("installRuntimeLibrary: %v", err)
	}
	got, err := os.ReadFile(libPath)
	if err != nil {
		t.Fatalf("read installed library: %v", err)
	}
	if string(got) != "library-bytes" {
		t.Errorf("library content = %q, want %q", got, "library-bytes")
	}
	if info, err := os.Stat(libPath); err != nil || info.Mode().Perm()&0100 == 0 {
		t.Errorf("installed library is not executable: %v", err)
	}
	if err := installRuntimeLibrary(server.URL, sum, libPath); err != nil {
		t.Fatalf("reinstall over existing library: %v", err)
	}
}

func TestInstallRuntimeLibraryChecksumMismatch(t *testing.T) {
	data, _ := runtimeWheel(t, map[string]string{ortLibraryEntry: "library-bytes"})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(data)
	}))
	defer server.Close()

	libPath := filepath.Join(t.TempDir(), ortLibraryName)
	err := installRuntimeLibrary(server.URL, "00", libPath)
	if err == nil {
		t.Fatal("expected checksum mismatch error")
	}
	if _, statErr := os.Stat(libPath); !os.IsNotExist(statErr) {
		t.Errorf("library should not be installed after checksum mismatch")
	}
}

func TestInstallRuntimeLibraryMissingEntry(t *testing.T) {
	data, sum := runtimeWheel(t, map[string]string{"onnxruntime/capi/other.so": "x"})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(data)
	}))
	defer server.Close()

	libPath := filepath.Join(t.TempDir(), ortLibraryName)
	if err := installRuntimeLibrary(server.URL, sum, libPath); err == nil {
		t.Fatal("expected missing entry error")
	}
}

func TestPrepareRuntimeLibraryHonorsExplicitPath(t *testing.T) {
	t.Setenv("CHROMAGO_ONNX_RUNTIME_PATH", "/custom/libonnxruntime.so")
	if err := PrepareRuntimeLibrary(); err != nil {
		t.Fatalf("PrepareRuntimeLibrary: %v", err)
	}
	if got := os.Getenv("CHROMAGO_ONNX_RUNTIME_PATH"); got != "/custom/libonnxruntime.so" {
		t.Errorf("explicit path overwritten: %q", got)
	}
}
