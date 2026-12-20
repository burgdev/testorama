// session_detached_pin_test.go — the detached writes' request-context pin
// (openspec fix-test-mechanics-batch-10, item 1). THE LAW, by behaviour:
// a detached write runs on a context the request cannot cancel. The
// standing pins miss it — the threading of the request's context into a
// detached closure (M1-a the touch, M1-b the delete) passes
// TestMCPSessionStoreDetachedWritesCarryNoRequestValues (its closure is the
// test's own), TouchThrottle and ExpiryDeleteIsDetached (their contexts are
// never cancelled) and the hosted wire pins alike — because nothing cancels
// a request while its detached write is parked.
//
// THE POLE (design §1.1) is the existing TestMCPSessionStoreExpiryDeleteIsDetached's
// hold turned into an oracle: SQLite's write pool has ONE connection, so a
// transaction held open on it parks every later write statement until the
// release — the write cannot complete inside the request's lifetime. The
// pin inserts a row past the touch threshold (or an expired row), holds the
// writer, validates on a cancellable request context carrying a caller
// (WithCaller — the shape the transport hands), cancels the request's
// context, releases the writer, flushes and reads the row. The write's
// completion order relative to the cancel is fixed by the hold: no race
// window remains. On the lawful tree the statement carries detach's own
// background context (context.WithTimeout(context.Background(), …)) and
// lands; with the request's context threaded in, the statement resumes only
// after the release, fails on the cancelled context, and the row is left
// unadvanced (or survives). Deterministic at both poles — measured by the
// spec pass's probe (02-, 03-item1-*.log).
//
// The static read P1-b holds the shape beside the pole: no function literal
// a validate hands to s.detach names the request's context variable, at any
// depth — the threading restored reds it too, naming the literal. It is a
// record of a choice, never a ban: the ruled construction (a detach taking
// a function with no context parameter, the two writes built by methods of
// the digest alone) removes these literals, and the change that lands it
// updates the read in the same change.
package mcp

import (
	"context"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/db"
)

// heldWriterPole is the two poles' shared mechanics: insert the row, hold
// the single writer, validate on a cancellable WithCaller request context,
// cancel the request's context, release the writer, flush the detached
// writes. The verdict is the caller's row read; wantErr is the validate's
// own verdict (nil for the touch, the expired refusal for the delete).
func heldWriterPole(t *testing.T, seen int64, wantErr error) (*db.DB, string) {
	t.Helper()
	d := testDB(t)
	s := NewMCPSessionStore(d, time.Hour)
	t0 := time.UnixMilli(1_700_000_000_000).UTC()
	fixedNow(t, t0)
	id, err := newSessionID()
	if err != nil {
		t.Fatal(err)
	}
	hash := sessionDigest(id)
	insertSession(t, d, hash, t0.UnixMilli()-2*time.Hour.Milliseconds(), seen)
	// Hold the single writer: SQLite's write pool has one connection; the
	// detached write's statement parks until the release.
	held, err := d.Write.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = held.Rollback() }() // the failure paths' safety net; the release below is the pole's act
	reqCtx, cancel := context.WithCancel(WithCaller(context.Background(), "tor_bearer_of_the_request", "192.0.2.1:9"))
	if err := s.Validate(reqCtx, id); !errors.Is(err, wantErr) {
		t.Fatalf("validate under the held writer = %v, want %v", err, wantErr)
	}
	cancel() // the request's context dies while its write is parked
	if err := held.Rollback(); err != nil {
		t.Fatal(err)
	}
	awaitDetached(s)
	return d, hash
}

// TestMCPSessionStoreDetachedTouchSurvivesRequestCancel (P1-a, the touch's
// pole): a row past a sixth of the TTL since its last touch; the request's
// context cancelled right after the call. The touch still lands — the row's
// last-seen advances to the validated now. M1-a (the request's context
// threaded into the touch's closure: s.touchRow(ctx, h)) reds here, at the
// write: the UPDATE resumes only after the release, fails on the cancelled
// context and the last-seen is left behind.
func TestMCPSessionStoreDetachedTouchSurvivesRequestCancel(t *testing.T) {
	t0 := time.UnixMilli(1_700_000_000_000).UTC()
	d, hash := heldWriterPole(t, t0.UnixMilli()-(time.Hour.Milliseconds()/6)-1, nil)
	if _, seenAt, ok := sessionRow(t, d, hash); !ok {
		t.Fatal("the row vanished (the touch's pole wants it advanced, not deleted)")
	} else if seenAt != t0.UnixMilli() {
		t.Fatalf("the touch did not survive the request's cancellation: last_seen_at = %d, want %d (M1-a: the request's context threaded into the detached touch fails on the cancelled context)", seenAt, t0.UnixMilli())
	}
}

// TestMCPSessionStoreDetachedDeleteSurvivesRequestCancel (P1-a, the expiry
// delete's pole): an expired row; the request's context cancelled right
// after the refusal. The delete still lands — the row is removed. M1-b (the
// request's context threaded into the delete's closure: s.deleteRow(ctx, …))
// reds here: the delete resumes only after the release, fails on the
// cancelled context and the row survives.
func TestMCPSessionStoreDetachedDeleteSurvivesRequestCancel(t *testing.T) {
	t0 := time.UnixMilli(1_700_000_000_000).UTC()
	d, hash := heldWriterPole(t, t0.UnixMilli()-time.Hour.Milliseconds()-1, errExpiredSessionID)
	if _, _, ok := sessionRow(t, d, hash); ok {
		t.Fatal("the expired row survived the release of the writer past the cancelled request (M1-b: the request's context threaded into the detached delete fails on the cancelled context)")
	}
}

// TestMCPSessionStoreValidateDetachLiteralsNameNoRequestContext (P1-b,
// design §1.3): the static read beside the poles — parsed whole by Go's
// parser (mode 0), it finds the method Validate of *MCPSessionStore and its
// request-context parameter by position, then walks the body for every call
// whose function is the receiver's detach selector and whose sole argument
// is a function literal: the literal's body must contain NO identifier equal
// to the request-context parameter's name, at any depth. Refusals are by
// name: the method gone, two Validate methods on the receiver, no
// context.Context parameter, a literal naming the request's context (M1-a,
// M1-b red here, naming the literal). A non-literal argument (a method
// value or a job call — the ruled construction's shape) is lawful: the read
// passes it and says so. THE RE-ANCHOR NOTE: the construction removes the
// literals; the change that lands it updates this read in the same change —
// a record of a choice, never a ban.
func TestMCPSessionStoreValidateDetachLiteralsNameNoRequestContext(t *testing.T) {
	src, err := os.ReadFile("session_store.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "session_store.go", src, 0)
	if err != nil {
		t.Fatalf("session_store.go does not parse: %v", err)
	}
	var validates []*ast.FuncDecl
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv == nil || fn.Name.Name != "Validate" || fn.Body == nil {
			continue
		}
		star, ok := fn.Recv.List[0].Type.(*ast.StarExpr)
		if !ok {
			continue
		}
		if id, ok := star.X.(*ast.Ident); !ok || id.Name != "MCPSessionStore" {
			continue
		}
		validates = append(validates, fn)
	}
	if len(validates) == 0 {
		t.Fatal("session_store.go: the method Validate of *MCPSessionStore is gone — the detached writes' scheduler is the pin's subject")
	}
	if len(validates) > 1 {
		t.Fatalf("session_store.go: %d methods named Validate on *MCPSessionStore — the read refuses the ambiguity", len(validates))
	}
	validate := validates[0]
	var recvName, ctxName string
	if names := validate.Recv.List[0].Names; len(names) > 0 {
		recvName = names[0].Name
	}
	for _, field := range validate.Type.Params.List {
		sel, ok := field.Type.(*ast.SelectorExpr)
		if !ok {
			continue
		}
		pkg, ok := sel.X.(*ast.Ident)
		if !ok || pkg.Name != "context" || sel.Sel.Name != "Context" {
			continue
		}
		if len(field.Names) > 0 {
			ctxName = field.Names[0].Name
		}
		break
	}
	if recvName == "" || ctxName == "" {
		t.Fatal("session_store.go: Validate of *MCPSessionStore carries no context.Context request parameter — the request's context is the pin's subject")
	}
	literals := 0
	others := 0
	ast.Inspect(validate.Body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		x, ok := sel.X.(*ast.Ident)
		if !ok || x.Name != recvName || sel.Sel.Name != "detach" {
			return true
		}
		if len(call.Args) != 1 {
			t.Fatalf("session_store.go: %s.detach called with %d arguments at %s — the read reads the one-argument detach", recvName, len(call.Args), fset.Position(call.Pos()))
		}
		lit, ok := call.Args[0].(*ast.FuncLit)
		if !ok {
			others++
			t.Logf("session_store.go: Validate hands detach a non-literal at %s — a method value or a job call is lawful (the ruled construction); the read passes it and says so", fset.Position(call.Pos()))
			return true
		}
		literals++
		named := false
		ast.Inspect(lit.Body, func(m ast.Node) bool {
			if id, ok := m.(*ast.Ident); ok && id.Name == ctxName {
				named = true
			}
			return true
		})
		if named {
			t.Fatalf("session_store.go: a function literal handed to %s.detach inside Validate names the request's context variable %q at %s (M1-a/M1-b: the request's context threaded into a detached write) — a detached write runs on a context the request cannot cancel; the RE-ANCHOR NOTE: the ruled construction (a detach taking a func with no context parameter, the two writes built by methods of the digest alone) removes these literals and updates this read in the same change", recvName, ctxName, fset.Position(lit.Pos()))
		}
		return true
	})
	if literals == 0 && others == 0 {
		t.Fatalf("session_store.go: Validate hands %s.detach nothing — the detached writes are the pin's subject", recvName)
	}
	t.Logf("session_store.go: %d detach literal(s) checked, %d non-literal argument(s) passed: none names the request's context %q", literals, others, ctxName)
}
