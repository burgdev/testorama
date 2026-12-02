package commands

// usage_render.go — the styled usage writer both mains share (fat
// overview, thin overview): plain bytes when the writer is not a styled
// TTY, bold section headers and accented command phrases when it is —
// the same parity law as every other UI surface. Extracted verbatim
// from the old main.go writeUsage (add-thin-client).
import (
	"fmt"
	"io"
	"regexp"
	"strings"

	"github.com/burgdev/testorama/internal/cli"
)

// RenderUsage renders a usage text: every line listed in headers (the
// trimmed form) and every `section …` line goes bold; command phrases
// (the first column, two-space separated) get the accent. Unstyled
// writers receive the text verbatim.
func RenderUsage(w io.Writer, text string, headers ...string) {
	u := cli.New(w)
	if !u.Styled() {
		// The usage page is written on the exit path (help exits 0, a usage
		// error 2) by the mains' void usage(), so no caller can act on a
		// lost page: the write's error is discarded explicitly (R-LR-5).
		_, _ = io.WriteString(w, text)
		return
	}
	headerSet := make(map[string]bool, len(headers))
	for _, h := range headers {
		headerSet[h] = true
	}
	sectionRe := regexp.MustCompile(`^section ([a-z& ]+)$`)
	cmdRe := regexp.MustCompile(`^(  )([^ ].*?)(\s{2,}|$)`)
	for _, line := range strings.Split(text, "\n") {
		if headerSet[strings.TrimSpace(line)] || sectionRe.MatchString(line) {
			line = u.Bold(line)
		} else if m := cmdRe.FindStringSubmatch(line); m != nil {
			line = m[1] + u.Accent(m[2]) + strings.TrimPrefix(line, m[1]+m[2])
		}
		fmt.Fprintln(w, line)
	}
}

// RenderError prints a command error the platform way: the message
// prefixed by the binary name, red+bold on a styled terminal, the same
// plain "bin: …" line everywhere else. Every main (fat and thin) maps
// runtime failures through this one renderer.
func RenderError(w io.Writer, bin string, err error) {
	cli.New(w).ErrorLine(bin, err.Error())
}
