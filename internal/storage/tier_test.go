package storage

// The pair's construction (openspec add-cold-storage-tier): the roots must
// be disjoint, the capability check reads the backend, and each root holds
// its own write gate.

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/testutil/fakes3"
)

func coldSpell(endpoint, path string) string {
	return "s3://" + path + "?endpoint=" + url.QueryEscape(endpoint) + "&region=us-east-1&pathstyle=1"
}

// K19 — equal and nested roots fail the boot, naming the key and the env.
func TestColdK19BootRefusesOneStoreTwice(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY_ID", "test")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "test")
	fake := fakes3.Start(t)
	dir := t.TempDir()
	hot := filepath.Join(dir, "hot")
	if err := os.MkdirAll(hot, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(hot, filepath.Join(dir, "link")); err != nil {
		t.Fatal(err)
	}
	refused := map[string][2]string{
		"equal":          {"fs://" + hot, "fs://" + hot},
		"inside":         {"fs://" + hot, "fs://" + filepath.Join(hot, "cold")},
		"around":         {"fs://" + hot, "fs://" + dir},
		"a symlink":      {"fs://" + hot, "fs://" + filepath.Join(dir, "link")},
		"s3 equal":       {coldSpell(fake.URL(), "b/p"), coldSpell(fake.URL(), "b/p")},
		"s3 inside":      {coldSpell(fake.URL(), "b/p"), coldSpell(fake.URL(), "b/p/cold")},
		"s3 around":      {coldSpell(fake.URL(), "b/p"), coldSpell(fake.URL(), "b")},
		"s3 slash":       {coldSpell(fake.URL(), "b"), coldSpell(fake.URL()+"/", "b")},
		"malformed":      {"fs://" + hot, "not-a-url"},
		"unknown scheme": {"fs://" + hot, "ftp://x"},
	}
	for name, urls := range refused {
		_, err := OpenPair(urls[0], urls[1], OpenOptions{})
		if err == nil || !strings.Contains(err.Error(), "storage.cold_url") || !strings.Contains(err.Error(), "TESTORAMA_STORAGE_COLD") {
			t.Errorf("%s: err = %v, want a refusal naming the key and the env", name, err)
		}
	}
	allowed := map[string][2]string{
		"two directories": {"fs://" + hot, "fs://" + filepath.Join(dir, "cold")},
		"two prefixes":    {coldSpell(fake.URL(), "b/hot"), coldSpell(fake.URL(), "b/hot-cold")},
		"two buckets":     {coldSpell(fake.URL(), "b"), coldSpell(fake.URL(), "c")},
		"fs beside s3":    {"fs://" + hot, coldSpell(fake.URL(), "b")},
	}
	for name, urls := range allowed {
		if _, err := OpenPair(urls[0], urls[1], OpenOptions{}); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	if st, err := OpenPair("fs://"+hot, "", OpenOptions{}); err != nil || ColdOf(st) != nil {
		t.Errorf("unset: %v, cold=%v", err, ColdOf(st))
	}
}

// plainStorage has no Stored capability.
type plainStorage struct{ s Storage }

func (p plainStorage) Put(ctx context.Context, k string, r io.Reader) (Object, error) {
	return p.s.Put(ctx, k, r)
}
func (p plainStorage) Get(ctx context.Context, k string) (io.ReadCloser, error) {
	return p.s.Get(ctx, k)
}
func (p plainStorage) Exists(ctx context.Context, k string) (bool, error) { return p.s.Exists(ctx, k) }
func (p plainStorage) Delete(ctx context.Context, k string) error         { return p.s.Delete(ctx, k) }
func (p plainStorage) List(ctx context.Context, k string) ([]Object, error) {
	return p.s.List(ctx, k)
}

// K19 — a backend without Stored behind the compression wrapper turns the
// moves off with one WARN.
func TestColdK19CapabilityReadsTheBackend(t *testing.T) {
	hot, err := NewFS(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	back, err := NewFS(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	wrapped, err := NewCompressed(plainStorage{back}, DefaultCompression())
	if err != nil {
		t.Fatal(err)
	}
	var log bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&log, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })

	pair := NewTiered(hot, wrapped, "fs")
	if ColdOf(pair).Movable() {
		t.Error("a backend without the capability counts as movable")
	}
	if n := strings.Count(log.String(), "level=WARN"); n != 1 {
		t.Errorf("%d WARN lines, want one: %s", n, log.String())
	}
	log.Reset()
	good, err := NewCompressed(back, DefaultCompression())
	if err != nil {
		t.Fatal(err)
	}
	if !ColdOf(NewTiered(hot, good, "fs")).Movable() || log.Len() != 0 {
		t.Errorf("a capable backend: %s", log.String())
	}
}

// K23 — each root has its own gate: every cold slot held, a hot write and
// a hot admission go through.
func TestColdK23EachRootItsOwnGate(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY_ID", "test")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "test")
	fake := fakes3.Start(t)
	pair, err := OpenPair(coldSpell(fake.URL(), "hot"), coldSpell(fake.URL(), "cold"),
		OpenOptions{MaxInflight: 1, InflightWait: 100 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	coldGate := GateOf(ColdOf(pair).Store())
	if coldGate == nil || GateOf(pair) == nil {
		t.Fatal("both roots carry a gate")
	}
	release, err := coldGate.Hold(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	if _, err := ColdOf(pair).Store().Put(ctx, "k", strings.NewReader("x")); err == nil {
		t.Error("a cold write with every cold slot held went through")
	}
	_, done, err := GateOf(pair).Admit(ctx, 1)
	if err != nil {
		t.Fatalf("the hot admission waits on the cold gate: %v", err)
	}
	done()
	if _, err := pair.Put(ctx, "k", strings.NewReader("x")); err != nil {
		t.Errorf("a hot write: %v", err)
	}
}
