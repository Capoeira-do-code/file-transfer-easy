// Package tunnel locates, installs and runs cloudflared so a local port can be
// reached from the internet through a Cloudflare quick tunnel.
package tunnel

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"
)

const releaseBase = "https://github.com/cloudflare/cloudflared/releases/latest/download"

const (
	downloadTimeout     = 3 * time.Minute // Allow a slow but progressing download.
	downloadIdleTimeout = 20 * time.Second
)

var errDownloadStalled = errors.New("la descarga lleva 20 segundos sin recibir datos. Comprueba tu conexión y vuelve a intentarlo")

// Logf receives human-readable progress messages.
type Logf func(level, format string, args ...any)

// binaryName is the filename cached inside the app's bin directory. The .exe
// suffix is harmless on Unix and keeps one name across platforms.
const binaryName = "cloudflared.exe"

// Locate finds an existing cloudflared: first on PATH, then next to the running
// executable, then in the app's own bin directory.
func Locate(binDir string) string {
	if path, err := exec.LookPath("cloudflared"); err == nil && executable(path) {
		return path
	}

	var candidates []string
	if self, err := os.Executable(); err == nil {
		dir := filepath.Dir(self)
		candidates = append(candidates,
			filepath.Join(dir, "cloudflared"),
			filepath.Join(dir, "cloudflared.exe"),
		)
	}
	candidates = append(candidates,
		filepath.Join(binDir, "cloudflared"),
		filepath.Join(binDir, binaryName),
	)

	for _, candidate := range candidates {
		if executable(candidate) {
			return candidate
		}
	}
	return ""
}

func executable(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular() && info.Size() > 0 &&
		(runtime.GOOS == "windows" || info.Mode().Perm()&0111 != 0)
}

// downloadURL returns the official asset for this platform and whether it is a
// gzipped tar rather than a bare binary.
func downloadURL() (string, bool, error) {
	arch := "amd64"
	if runtime.GOARCH == "arm64" {
		arch = "arm64"
	}

	switch runtime.GOOS {
	case "windows":
		// Cloudflare does not ship a windows/arm64 build; the amd64 one runs
		// fine under emulation on ARM devices.
		return releaseBase + "/cloudflared-windows-amd64.exe", false, nil
	case "darwin":
		return fmt.Sprintf("%s/cloudflared-darwin-%s.tgz", releaseBase, arch), true, nil
	case "linux":
		return fmt.Sprintf("%s/cloudflared-linux-%s", releaseBase, arch), false, nil
	default:
		return "", false, fmt.Errorf("plataforma no soportada: %s", runtime.GOOS)
	}
}

// Ensure returns a usable cloudflared path, downloading the official release
// into binDir when it is not already installed.
func Ensure(ctx context.Context, binDir string, log Logf) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if existing := Locate(binDir); existing != "" {
		return existing, nil
	}
	if log != nil {
		log("info", "Descargando cloudflared desde la versión oficial de Cloudflare…")
	}

	url, isArchive, err := downloadURL()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		return "", fmt.Errorf("no se pudo crear %s: %w", binDir, err)
	}
	target := filepath.Join(binDir, binaryName)
	// A cancelled or interrupted download must never look like an installed
	// executable to the next attempt. Rename only after the file is complete.
	file, err := os.CreateTemp(binDir, ".cloudflared-*")
	if err != nil {
		return "", err
	}
	temporary := file.Name()
	file.Close()
	defer os.Remove(temporary)

	if err := download(ctx, url, temporary, isArchive); err != nil {
		return "", fmt.Errorf("no se pudo descargar cloudflared: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if err := os.Chmod(temporary, 0o755); err != nil {
		return "", fmt.Errorf("no se pudo dar permisos a cloudflared: %w", err)
	}
	if err := os.Rename(temporary, target); err != nil {
		return "", err
	}
	if log != nil {
		log("info", "cloudflared instalado")
	}
	return target, nil
}

type progressReader struct {
	io.Reader
	idle *time.Timer
}

func (r progressReader) Read(p []byte) (int, error) {
	n, err := r.Reader.Read(p)
	if n > 0 {
		r.idle.Reset(downloadIdleTimeout)
	}
	return n, err
}

func download(ctx context.Context, url, target string, isArchive bool) (err error) {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	idle := time.AfterFunc(downloadIdleTimeout, func() { cancel(errDownloadStalled) })
	defer func() {
		idle.Stop()
		if errors.Is(context.Cause(ctx), errDownloadStalled) {
			err = errDownloadStalled
		}
	}()
	client := &http.Client{Timeout: downloadTimeout}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	response, err := client.Do(req)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("respuesta %s al descargar %s", response.Status, url)
	}

	body := progressReader{Reader: response.Body, idle: idle}
	if isArchive {
		return extractBinary(body, target)
	}

	file, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}
	n, err := io.Copy(file, body)
	if err != nil {
		file.Close()
		return err
	}
	if n == 0 {
		file.Close()
		return errors.New("la descarga de cloudflared está vacía")
	}
	return file.Close()
}

// extractBinary pulls the single cloudflared binary out of the macOS .tgz.
func extractBinary(body io.Reader, target string) error {
	gz, err := gzip.NewReader(body)
	if err != nil {
		return err
	}
	defer gz.Close()

	archive := tar.NewReader(gz)
	for {
		header, err := archive.Next()
		if errors.Is(err, io.EOF) {
			return errors.New("el paquete oficial no contiene el binario cloudflared")
		}
		if err != nil {
			return err
		}
		if header.Typeflag != tar.TypeReg || header.Size == 0 || filepath.Base(header.Name) != "cloudflared" {
			continue
		}
		file, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
		if err != nil {
			return err
		}
		if _, err := io.Copy(file, archive); err != nil {
			file.Close()
			return err
		}
		if err := file.Close(); err != nil {
			return err
		}
		// Reading just the tar entry does not verify the gzip trailer. Do
		// not install an interrupted or corrupt macOS download.
		_, err = io.Copy(io.Discard, gz)
		return err
	}
}
