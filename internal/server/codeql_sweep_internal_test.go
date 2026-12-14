package server

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/config"
)

// TestDecodeJSONResultsSanitizesAndRefusesHostileUUIDs pins
// fix-codeql-first-sweep M2 on both single-object and array JSON uploads.
func TestDecodeJSONResultsSanitizesAndRefusesHostileUUIDs(t *testing.T) {
	s := &Server{cfg: &config.Config{Limits: config.Limits{
		MaxBodyBytes: 1 << 20, MaxFileBytes: 1 << 20, ZipBombFactor: 10,
	}}}

	hostile := []struct {
		label string
		body  string
	}{
		{"single_dotdot_lead", `{"uuid":"../../escape","name":"t","status":"passed"}`},
		{"single_dotdot_inner", `{"uuid":"a/b/../../c","name":"t","status":"passed"}`},
		{"single_vanishing", `{"uuid":"a/b/../..","name":"t","status":"passed"}`},
		{"single_backslash_lead", `{"uuid":"..\\..\\escape","name":"t","status":"passed"}`},
		{"single_backslash_inner", `{"uuid":"a\\..\\b","name":"t","status":"passed"}`},
		{"single_backslash_dir", `{"uuid":"dir\\file","name":"t","status":"passed"}`},
		{"single_nul_byte", `{"uuid":"a\u0000b","name":"t","status":"passed"}`},
		{"single_win_drive", `{"uuid":"C:/Windows/Temp/x","name":"t","status":"passed"}`},
		{"array_dotdot_inner", `[{"uuid":"ok-1","name":"t","status":"passed"},{"uuid":"a/b/../../c","name":"t2","status":"passed"}]`},
		{"array_backslash", `[{"uuid":"a\\..\\b","name":"t","status":"passed"}]`},
		{"array_nul_byte", `[{"uuid":"a\u0000b","name":"t","status":"passed"}]`},
	}
	for _, tc := range hostile {
		t.Run(tc.label, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/projects/p/uploads", bytes.NewReader([]byte(tc.body)))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			files, ok := s.decodeJSONResults(rec, req)
			if ok || rec.Code != http.StatusBadRequest {
				t.Errorf("decodeJSONResults(%s): ok=%v status=%d files=%+v, want ok=false status=400", tc.label, ok, rec.Code, files)
			}
			if !strings.Contains(rec.Body.String(), `"bad-filename"`) {
				t.Errorf("decodeJSONResults(%s): body=%q, want bad-filename", tc.label, rec.Body.String())
			}
		})
	}

	// Clean single and array payloads continue to decode normally.
	req := httptest.NewRequest(http.MethodPost, "/api/v1/projects/p/uploads", bytes.NewReader([]byte(`{"uuid":"clean-1","name":"t","status":"passed"}`)))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	files, ok := s.decodeJSONResults(rec, req)
	if !ok || len(files) != 1 || files[0].Name != "clean-1-result.json" {
		t.Fatalf("clean single: ok=%v files=%+v", ok, files)
	}
	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/projects/p/uploads", bytes.NewReader([]byte(`[{"uuid":"a1"},{"uuid":"sub/a2"}]`)))
	req2.Header.Set("Content-Type", "application/json")
	rec2 := httptest.NewRecorder()
	files2, ok2 := s.decodeJSONResults(rec2, req2)
	if !ok2 || len(files2) != 2 || files2[0].Name != "a1-result.json" || files2[1].Name != "sub/a2-result.json" {
		t.Fatalf("clean array: ok=%v files=%+v", ok2, files2)
	}
}

// TestValidatePluginDirSymlinkAndSymlinkedRoot pins fix-codeql-first-sweep M4:
// symlinked plugin dirs pointing outside root are refused, real subdirs under
// both real and symlinked roots (macOS /var -> /private/var shape) are
// admitted, and non-existent candidate dirs under either root are refused.
func TestValidatePluginDirSymlinkAndSymlinkedRoot(t *testing.T) {
	s := &Server{}
	base := t.TempDir()
	realRoot := filepath.Join(base, "real-plugins")
	outside := filepath.Join(base, "outside-plugin")
	goodSub := filepath.Join(realRoot, "hello")
	for _, d := range []string{realRoot, outside, goodSub} {
		if err := os.MkdirAll(d, 0o750); err != nil {
			t.Fatal(err)
		}
	}
	writePlugin := func(dir, id string) {
		t.Helper()
		manifest := "id: " + id + "\nversion: 1.0.0\napi: \">=1.0.0 <2.0.0\"\nentrypoint: ./run\n"
		if err := os.WriteFile(filepath.Join(dir, "plugin.yaml"), []byte(manifest), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "run"), []byte("#!/bin/sh\n"), 0o700); err != nil { //nolint:gosec // G306: test fixture executable entrypoint
			t.Fatal(err)
		}
	}
	writePlugin(outside, "test.escape")
	writePlugin(goodSub, "test.hello")

	// Symlink directory inside plugin root pointing outside.
	escapeLink := filepath.Join(realRoot, "linked-outside")
	if err := os.Symlink(outside, escapeLink); err != nil {
		t.Fatal(err)
	}
	// Symlinked plugin root itself (macOS /var -> /private/var shape).
	symRoot := filepath.Join(base, "sym-plugins")
	if err := os.Symlink(realRoot, symRoot); err != nil {
		t.Fatal(err)
	}

	rtReal := &pluginRuntime{dir: realRoot, settings: &config.PluginsSettings{Dir: realRoot}}
	rtSym := &pluginRuntime{dir: symRoot, settings: &config.PluginsSettings{Dir: symRoot}}

	if err := s.validatePluginDir(rtReal, "test.escape", escapeLink); err == nil {
		t.Errorf("symlink inside real root pointing outside was accepted, want error")
	}
	if err := s.validatePluginDir(rtSym, "test.escape", filepath.Join(symRoot, "linked-outside")); err == nil {
		t.Errorf("symlink inside symlinked root pointing outside was accepted, want error")
	}
	if err := s.validatePluginDir(rtReal, "test.hello", goodSub); err != nil {
		t.Errorf("real subdir under real root refused: %v", err)
	}
	if err := s.validatePluginDir(rtSym, "test.hello", filepath.Join(symRoot, "hello")); err != nil {
		t.Errorf("real subdir under symlinked root refused: %v", err)
	}
	if err := s.validatePluginDir(rtReal, "test.hello", filepath.Join(realRoot, "missing")); err == nil {
		t.Errorf("non-existent candidate under real root accepted, want error")
	}
	if err := s.validatePluginDir(rtSym, "test.hello", filepath.Join(symRoot, "missing")); err == nil {
		t.Errorf("non-existent candidate under symlinked root accepted, want error")
	}
}

// TestNewOrgRoutingHardensProtocolRelativeAndBackslash pins
// fix-codeql-first-sweep M7 on hand-built orgRouting configs.
func TestNewOrgRoutingHardensProtocolRelativeAndBackslash(t *testing.T) {
	if rt := newOrgRouting("", "//o"); rt.prefix != "/o" || !rt.on {
		t.Errorf("newOrgRouting(\"\", \"//o\") = %+v, want prefix=\"/o\" on=true", rt)
	}
	if rt := newOrgRouting("", "///o/"); rt.prefix != "/o" || !rt.on {
		t.Errorf("newOrgRouting(\"\", \"///o/\") = %+v, want prefix=\"/o\" on=true", rt)
	}
	for _, bad := range []string{`/\o`, `\o`, `/o\x`, "//", "///"} {
		if rt := newOrgRouting("", bad); rt.prefix != "" || rt.on {
			t.Errorf("newOrgRouting(\"\", %q) = %+v, want prefix=\"\" on=false", bad, rt)
		}
	}
}
