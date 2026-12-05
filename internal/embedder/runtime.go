package embedder

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

// Microsoft removed the onnxruntime GitHub repository and its release assets in
// November 2026, so pure-onnx's bootstrap download can no longer resolve the
// shared library. The official PyPI wheel still ships the same library, so
// fetch and cache it from there instead.
//
// Pin: onnxruntime 1.23.1, cp310 manylinux x86_64 wheel (the shared library is
// not Python ABI specific). Checksum taken from the PyPI JSON API file digest.
const (
	ortWheelURL       = "https://files.pythonhosted.org/packages/d8/b6/f42e0ca852226fccb34fa9949ea1b31d0170561e6731b9417bd94e19fd4e/onnxruntime-1.23.1-cp310-cp310-manylinux_2_27_x86_64.manylinux_2_28_x86_64.whl"
	ortWheelSHA256    = "740f8b32903a28d96eb70ad5d2ec586443768018b3e1211db986d6fa9b4d0ca1"
	ortLibraryName    = "libonnxruntime.so.1.23.1"
	ortLibraryEntry   = "onnxruntime/capi/" + ortLibraryName
	ortMaxWheelSize   = 64 << 20
	ortMaxLibrarySize = 128 << 20
)

// PrepareRuntimeLibrary makes an ONNX Runtime shared library available before
// the embedder is built and points chroma-go at it, which skips the broken
// bootstrap download. An explicit user setting always wins. Other platforms are
// left to the bootstrap path; releases only target linux/amd64.
func PrepareRuntimeLibrary() error {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		return nil
	}
	if os.Getenv("CHROMAGO_ONNX_RUNTIME_PATH") != "" || os.Getenv("ONNXRUNTIME_LIB_PATH") != "" {
		return nil
	}
	libPath, err := ensureRuntimeLibrary()
	if err != nil {
		return fmt.Errorf("prepare ONNX Runtime shared library: %w (set CHROMAGO_ONNX_RUNTIME_PATH to an installed libonnxruntime.so to skip the download)", err)
	}
	// chroma-go reads this when the embedding function is constructed.
	return os.Setenv("CHROMAGO_ONNX_RUNTIME_PATH", libPath)
}

func ensureRuntimeLibrary() (string, error) {
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("resolve cache directory: %w", err)
	}
	libPath := filepath.Join(cacheDir, "notebrain", "onnxruntime", ortLibraryName)
	if isReadableNonEmptyFile(libPath) {
		return libPath, nil
	}
	if err := installRuntimeLibrary(ortWheelURL, ortWheelSHA256, libPath); err != nil {
		return "", err
	}
	return libPath, nil
}

func installRuntimeLibrary(url, checksum, libPath string) error {
	if err := os.MkdirAll(filepath.Dir(libPath), 0755); err != nil {
		return fmt.Errorf("create runtime cache: %w", err)
	}
	stage, err := os.MkdirTemp(filepath.Dir(libPath), ".download-*")
	if err != nil {
		return fmt.Errorf("stage runtime download: %w", err)
	}
	defer os.RemoveAll(stage)
	wheelPath := filepath.Join(stage, "onnxruntime.whl")
	if err := downloadWheel(url, checksum, wheelPath); err != nil {
		return err
	}
	return extractRuntimeLibrary(wheelPath, libPath)
}

func downloadWheel(url, checksum, dest string) error {
	const attempts = 3
	var err error
	for attempt := 1; attempt <= attempts; attempt++ {
		if err = downloadWheelOnce(url, checksum, dest); err == nil {
			return nil
		}
		if attempt < attempts {
			time.Sleep(time.Duration(attempt) * 2 * time.Second)
		}
	}
	return err
}

func downloadWheelOnce(url, checksum, dest string) error {
	client := &http.Client{Timeout: 10 * time.Minute}
	resp, err := client.Get(url)
	if err != nil {
		return fmt.Errorf("download ONNX Runtime wheel: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download ONNX Runtime wheel: unexpected HTTP status %s", resp.Status)
	}
	out, err := os.Create(dest)
	if err != nil {
		return fmt.Errorf("stage ONNX Runtime wheel: %w", err)
	}
	hash := sha256.New()
	_, copyErr := io.Copy(io.MultiWriter(out, hash), io.LimitReader(resp.Body, ortMaxWheelSize+1))
	closeErr := out.Close()
	if copyErr != nil {
		return fmt.Errorf("download ONNX Runtime wheel: %w", copyErr)
	}
	if closeErr != nil {
		return fmt.Errorf("close ONNX Runtime wheel: %w", closeErr)
	}
	if info, statErr := os.Stat(dest); statErr != nil {
		return fmt.Errorf("stat ONNX Runtime wheel: %w", statErr)
	} else if info.Size() > ortMaxWheelSize {
		return fmt.Errorf("ONNX Runtime wheel exceeds %d byte limit", ortMaxWheelSize)
	}
	if actual := hex.EncodeToString(hash.Sum(nil)); actual != checksum {
		return fmt.Errorf("ONNX Runtime wheel checksum mismatch: expected %s, got %s", checksum, actual)
	}
	return nil
}

func extractRuntimeLibrary(wheelPath, libPath string) error {
	archive, err := zip.OpenReader(wheelPath)
	if err != nil {
		return fmt.Errorf("open ONNX Runtime wheel: %w", err)
	}
	defer archive.Close()

	var entry *zip.File
	for _, f := range archive.File {
		if f.Name == ortLibraryEntry {
			entry = f
			break
		}
	}
	if entry == nil {
		return fmt.Errorf("ONNX Runtime wheel is missing %s", ortLibraryEntry)
	}

	// Write to a temp file beside the destination so a partial extract never
	// replaces a usable library.
	tmp, err := os.CreateTemp(filepath.Dir(libPath), ".libonnxruntime-*")
	if err != nil {
		return fmt.Errorf("stage ONNX Runtime library: %w", err)
	}
	defer os.Remove(tmp.Name())
	src, err := entry.Open()
	if err != nil {
		_ = tmp.Close()
		return fmt.Errorf("read ONNX Runtime library: %w", err)
	}
	n, copyErr := io.Copy(tmp, io.LimitReader(src, ortMaxLibrarySize+1))
	closeSrcErr := src.Close()
	closeErr := tmp.Close()
	if copyErr != nil {
		return fmt.Errorf("extract ONNX Runtime library: %w", copyErr)
	}
	if n > ortMaxLibrarySize {
		return fmt.Errorf("ONNX Runtime library exceeds %d byte limit", ortMaxLibrarySize)
	}
	if closeSrcErr != nil {
		return fmt.Errorf("close ONNX Runtime library entry: %w", closeSrcErr)
	}
	if closeErr != nil {
		return fmt.Errorf("close staged ONNX Runtime library: %w", closeErr)
	}
	if err := os.Chmod(tmp.Name(), 0755); err != nil {
		return fmt.Errorf("mark ONNX Runtime library executable: %w", err)
	}
	if err := os.Rename(tmp.Name(), libPath); err != nil {
		return fmt.Errorf("install ONNX Runtime library: %w", err)
	}
	return nil
}
