// config_export_test.go: `config export` writes its document to stdout
// through one checked write (fix-lint-gosec, R-LG-2, the oracle M-G3).
// Before, each format's os.Stdout.Write discarded its error, so an
// export lost to a stdout whose write fails (ENOSPC on a full disk
// behind a redirect; here a pipe whose reader is gone, which is not
// fd 1 and so returns EPIPE) answered nil: exit 0 having printed
// nothing, and a `testorama config export --format toml > testorama.toml`
// in a script replaced the file with nothing without a word. The control
// row proves the swap itself writes: an open pipe takes the document and
// the command answers nil.
package full

import (
	"io"
	"os"
	"strings"
	"testing"
)

// exportFormats is the command's own format list.
var exportFormats = []string{"yaml", "toml", "json", "env"}

func TestConfigExportSurfacesStdoutWriteError(t *testing.T) {
	t.Setenv("TESTORAMA_CONFIG_DIR", t.TempDir())
	for _, format := range exportFormats {
		t.Run(format, func(t *testing.T) {
			r, w, err := os.Pipe()
			if err != nil {
				t.Fatal(err)
			}
			defer w.Close()
			swapStdout(t, w)
			// The reader is gone: the next write to the pipe fails with
			// EPIPE (a pipe's write end is not fd 1 or 2, so no SIGPIPE).
			if err := r.Close(); err != nil {
				t.Fatal(err)
			}
			err = configExportCmd([]string{"--format", format})
			if err == nil {
				t.Fatal("configExportCmd returned nil for a dead stdout, want the write's error")
			}
			if !strings.Contains(err.Error(), "config export: write to stdout") {
				t.Fatalf("the error does not name the export's write: %v", err)
			}
		})
	}
}

func TestConfigExportWritesEveryFormatToStdout(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("TESTORAMA_CONFIG_DIR", dir)
	for _, format := range exportFormats {
		t.Run(format, func(t *testing.T) {
			r, w, err := os.Pipe()
			if err != nil {
				t.Fatal(err)
			}
			defer r.Close()
			swapStdout(t, w)
			page := make(chan string, 1)
			go func() {
				b, _ := io.ReadAll(r)
				page <- string(b)
			}()
			if err := configExportCmd([]string{"--format", format}); err != nil {
				t.Fatalf("configExportCmd = %v, want nil", err)
			}
			if err := w.Close(); err != nil {
				t.Fatal(err)
			}
			got := <-page
			if strings.TrimSpace(got) == "" {
				t.Fatalf("format %s wrote nothing to stdout", format)
			}
		})
	}
}
