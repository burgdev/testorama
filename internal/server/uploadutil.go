package server

import (
	"archive/zip"
	"bytes"
	"path"
	"strings"
	"time"
)

// timeNow is swappable in tests.
var timeNow = time.Now

// sanitizeUploadName reduces a client-supplied filename (multipart part or
// zip entry) to a safe relative path: backslashes normalized, directory
// traversal and absolute paths rejected, dotfiles kept but never hidden
// segments like ".." (spec 02 zip guards).
func sanitizeUploadName(name string) string {
	name = strings.ReplaceAll(name, "\\", "/")
	name = path.Clean(name)
	name = strings.TrimPrefix(name, "/")
	segs := strings.Split(name, "/")
	out := make([]string, 0, len(segs))
	for _, seg := range segs {
		if seg == "" || seg == "." || seg == ".." {
			continue
		}
		out = append(out, seg)
	}
	if len(out) == 0 {
		return "unnamed"
	}
	return strings.Join(out, "/")
}

// newZipBytes opens an in-memory zip archive for entry iteration.
func newZipBytes(data []byte) (*zip.Reader, error) {
	return zip.NewReader(bytes.NewReader(data), int64(len(data)))
}
