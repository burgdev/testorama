package full

// serve_banner_test.go — P4 (fix-pg-s3-blockers; server-ops "The boot banner
// states the real bind address"). The banner's fields are read off REAL
// listeners: a wildcard bind prints the address the listener bound — never
// a loopback substituted for it — under its scheme, and base_url rides the
// line only when TESTORAMA_BASE_URL is set. The styled rendering carries the
// same fields in the same order. M3, the loopback substitution restored,
// and M3b, the base_url field dropped, red here.

import (
	"io"
	"net"
	"strconv"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/cli"
)

// addrListener is a listener that reports a fixed TCP address (the banner
// reads Addr() alone; nothing is ever accepted on it).
type addrListener struct {
	net.Listener
	addr *net.TCPAddr
}

func (l addrListener) Addr() net.Addr { return l.addr }

func addrOf(ip string, port int) *net.TCPAddr {
	return &net.TCPAddr{IP: net.ParseIP(ip), Port: port}
}

func portOf(ln net.Listener) string {
	tcp, ok := ln.Addr().(*net.TCPAddr)
	if !ok {
		s := ln.Addr().String()
		return s[strings.LastIndexByte(s, ':')+1:]
	}
	return strconv.Itoa(tcp.Port)
}

const (
	// The deployment shape the spec prints (an example host — never a
	// real deployment's).
	wildcardLine = "testorama: serving on http://0.0.0.0:8080 (db=postgres storage=s3 auth=keys base_url=https://testo.example)"
	pgURL        = "postgres://db.internal:5432/testorama?sslmode=disable"
	s3URL        = "s3://testorama?region=us-east-1&endpoint=http://s3.internal:3900&pathstyle=1"
)

// TestServingBannerStatesTheRealBindAddress: the piped line, byte for byte.
func TestServingBannerStatesTheRealBindAddress(t *testing.T) {
	// The literal the spec states, off a listener reporting 0.0.0.0:8080.
	rec := newServingRecord(addrListener{addr: addrOf("0.0.0.0", 8080)}, "http", pgURL, s3URL, "keys", "https://testo.example")
	if got := rec.piped(); got != wildcardLine {
		t.Fatalf("a wildcard bind with a base URL:\n got %q\nwant %q", got, wildcardLine)
	}

	// The dual-stack twin: the SAME bind on a host whose listener reports the
	// IPv6 wildcard (Go's favoriteAddrFamily picks AF_INET6 for a wildcard
	// listen when the host maps v4 — measured here: net.Listen("0.0.0.0:0")
	// reports [::]:<port>) reads [::]:8080 — the law's other spelling.
	rec = newServingRecord(addrListener{addr: addrOf("::", 8080)}, "http", pgURL, s3URL, "keys", "https://testo.example")
	if got := rec.piped(); got != "testorama: serving on http://[::]:8080 (db=postgres storage=s3 auth=keys base_url=https://testo.example)" {
		t.Fatalf("the IPv6 wildcard reading of the same bind:\n got %q", got)
	}

	// A REAL wildcard bind (the kernel picks the port): the bound address AS
	// THE LISTENER REPORTS IT — one of the law's two spellings on this host
	// — never 127.0.0.1.
	ln, err := net.Listen("tcp", "0.0.0.0:0") //nolint:gosec // G102: test: the wildcard bind IS the pin's subject — a kernel-picked port on this box's own stack, closed at the test's end
	if err != nil {
		t.Fatalf("listen on the wildcard: %v", err)
	}
	defer func() { _ = ln.Close() }()
	rec = newServingRecord(ln, "http", pgURL, s3URL, "keys", "https://testo.example")
	want := "testorama: serving on http://" + ln.Addr().String() + " (db=postgres storage=s3 auth=keys base_url=https://testo.example)"
	if got := rec.piped(); got != want {
		t.Fatalf("a real wildcard bind:\n got %q\nwant %q", got, want)
	}
	if port := portOf(ln); rec.URL != "http://0.0.0.0:"+port && rec.URL != "http://[::]:"+port {
		t.Fatalf("a wildcard bind reads one of the law's two spellings with the bound port; got %q", rec.URL)
	}
	if strings.Contains(rec.piped(), "127.0.0.1") {
		t.Fatalf("a wildcard bind never prints a loopback: %q", rec.piped())
	}
	if got := listenerURL(ln, "http"); got != "http://"+ln.Addr().String() {
		t.Fatalf("listenerURL = the listener's own address; got %q, want %q", got, "http://"+ln.Addr().String())
	}

	// An explicit IPv6 wildcard, when the box has it, keeps its brackets.
	if v6, err := net.Listen("tcp", "[::]:0"); err == nil {
		rec = newServingRecord(v6, "http", pgURL, s3URL, "keys", "")
		want = "testorama: serving on http://" + v6.Addr().String() + " (db=postgres storage=s3 auth=keys)"
		if got := rec.piped(); got != want || !strings.HasPrefix(rec.URL, "http://[") {
			t.Fatalf("an IPv6 wildcard bind:\n got %q\nwant %q", got, want)
		}
		_ = v6.Close()
	}

	// A loopback bind (the kernel-picked port of the default address) with
	// no base URL: the shape the line had before this change, the bound
	// port, and no base_url token.
	lo, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen on the loopback: %v", err)
	}
	defer func() { _ = lo.Close() }()
	rec = newServingRecord(lo, "http", "sqlite://data/testorama.db", "fs://data/blobs", "none", "")
	want = "testorama: serving on http://127.0.0.1:" + portOf(lo) + " (db=sqlite storage=fs auth=none)"
	if got := rec.piped(); got != want {
		t.Fatalf("a loopback bind without a base URL:\n got %q\nwant %q", got, want)
	}
	if strings.Contains(rec.piped(), "base_url") {
		t.Fatalf("no TESTORAMA_BASE_URL, no base_url token: %q", rec.piped())
	}

	// The TLS scheme and the db scheme verbatim (a postgresql:// DSN prints
	// db=postgresql).
	rec = newServingRecord(addrListener{addr: addrOf("127.0.0.1", 8443)}, "https", "postgresql://db/testorama", s3URL, "keys", " https://testo.example ")
	want = "testorama: serving on https://127.0.0.1:8443 (db=postgresql storage=s3 auth=keys base_url=https://testo.example)"
	if got := rec.piped(); got != want {
		t.Fatalf("the TLS scheme, the scheme verbatim, a trimmed base URL:\n got %q\nwant %q", got, want)
	}

	// The e2e reader's contract: the first token after "serving on" is a URL.
	for _, line := range []string{wildcardLine, rec.piped()} {
		rest, ok := strings.CutPrefix(line, "testorama: serving on ")
		if !ok {
			t.Fatalf("the banner keeps its anchor: %q", line)
		}
		tok, _, _ := strings.Cut(rest, " ")
		if !strings.HasPrefix(tok, "http://") && !strings.HasPrefix(tok, "https://") {
			t.Fatalf("the first token after the anchor must be a URL; got %q", tok)
		}
	}
}

// recordingStyle wraps each fragment in a mark naming its style, so the pin
// can read which fragment took which style.
type recordingStyle struct{}

func (recordingStyle) Bold(s string) string   { return "<b>" + s + "</b>" }
func (recordingStyle) Accent(s string) string { return "<a>" + s + "</a>" }
func (recordingStyle) Dim(s string) string    { return "<d>" + s + "</d>" }

// TestServingBannerStyledCarriesTheSameFields: the styled line is the piped
// line's fields in the piped line's order, each under its own style.
func TestServingBannerStyledCarriesTheSameFields(t *testing.T) {
	rec := newServingRecord(addrListener{addr: addrOf("0.0.0.0", 8080)}, "http", pgURL, s3URL, "keys", "https://testo.example")
	styled := rec.styled(recordingStyle{})
	want := "testorama: <b>serving on</b> <a>http://0.0.0.0:8080</a> <d>(db=postgres storage=s3 auth=keys base_url=https://testo.example)</d>"
	if styled != want {
		t.Fatalf("the styled line:\n got %q\nwant %q", styled, want)
	}
	// Stripped of its marks, the styled line IS the piped line.
	stripped := styled
	for _, mark := range []string{"<b>", "</b>", "<a>", "</a>", "<d>", "</d>"} {
		stripped = strings.ReplaceAll(stripped, mark, "")
	}
	if stripped != rec.piped() {
		t.Fatalf("stripped of its marks the styled line is the piped line:\n got %q\nwant %q", stripped, rec.piped())
	}
	// A real UI over a pipe is unstyled: its style calls are the identity,
	// so the styled line renders the piped line byte for byte.
	if got := rec.styled(cli.New(io.Discard)); got != rec.piped() {
		t.Fatalf("an unstyled ui renders the piped line:\n got %q\nwant %q", got, rec.piped())
	}
}
