// session_store.go — the hosted MCP endpoint's session registry (openspec
// add-mcp-session-store, design §2 and §3): mcp-go's SessionIdManager seam
// answered from the DATABASE instead of the library's in-process maps, so
// any replica serves a session another replica minted and a session ended
// on one replica is refused on every replica. The transport keeps its
// ephemeral per-request session objects and sweeps its OWN memory on the
// TTL; the store owns which ids are live, everywhere.
//
// THE SEAM: (*MCPSessionStore).Resolver answers the library's
// SessionIdManagerResolver — a REQUEST resolves to a request-bound manager
// (the mint, the read, the client's DELETE: all on the database); a NIL
// request — the library's documented contract for its sweeper and
// CloseSessions — resolves to the BOOKKEEPING manager, whose Terminate
// deletes nothing, so a replica's own memory sweep never ends a session
// that is live on another replica. Never nil: the sweeper's recover sits
// outside its loop, and a nil manager's panic would end its sweeps for the
// process's life.
//
// THE ROW (mcp_sessions): the session id's SHA-256 digest and two
// timestamps — nothing else. The id never reaches the table or the log.
// A session carries no authority: the mount authenticates every /mcp
// request BEFORE the session is read, and every tool call runs as that
// credential.
//
// THE LIFECYCLE: MINT — one write transaction (a bounded batch sweep of
// expired rows, then the insert) on the initialize alone (a GET carrying no
// session id asks the request-bound manager too and is answered "", the
// library's anonymous-stream path: nothing is written). VALIDATE — the
// shape check before any read, one read by primary key; an expired row is
// refused at once and deleted DETACHED; the last-seen time advances at most
// once per sixth of the TTL per session, DETACHED. TERMINATE — the shape
// check first (the empty id a session-less DELETE presents, junk: no
// statement), then one unconditional, idempotent delete. The DETACHED
// writes run under context.Background() with a timeout, never the
// request's context (it carries the caller's bearer): a detached statement
// needs none of its values.
package mcp

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/burgdev/testorama/internal/db"
	dbqueries "github.com/burgdev/testorama/internal/db/queries"
	mcpserver "github.com/mark3labs/mcp-go/server"
)

// SessionIDPrefix is the session id's prefix — the transport's convention
// (the library's own managers issue "mcp-session-" + uuid; the MCP
// specification calls the id opaque).
const SessionIDPrefix = "mcp-session-"

// sessionIDBytes is the id's entropy: the secrets class's floor
// (assertSecretShape's 32 bytes) — the id is not a bearer secret under that
// law (it authenticates nothing; the mount authenticates first), but it
// travels in a header like one and the floor is free (design §3).
const sessionIDBytes = 32

// sweepBatch bounds the rows one mint's sweep deletes: the write-lock hold
// stays short under SQLite however many rows a hostile burst left (design §5).
const sweepBatch = 500

// detachedWriteTimeout bounds one detached write (the touch, the expiry
// delete) — touchLastUsed's five seconds.
const detachedWriteTimeout = 5 * time.Second

// Now is the store's clock seam — auth.Now's shape, as a package var here:
// the package imports no auth package (design §6.14).
var Now = func() time.Time { return time.Now().UTC() }

// sessionReads counts the store's reads by digest (the pins' seam: the gate
// order at the mount proves no read happened before the auth verdict, and
// the shape check proves junk never reached the database). Diagnostics only.
var sessionReads atomic.Int64

// SessionReads answers the store's read counter (sessionReads).
func SessionReads() int64 { return sessionReads.Load() }

// ErrMCPSessionStore is a store failure — the database answered an error.
// Never one of the refusals: a refusal is the client's (404), a failure the
// store's (logged at Error, fail closed).
var ErrMCPSessionStore = errors.New("mcp session store failed")

// The refusals — each answers the transport's 404 (every Validate error
// maps to it); none is logged above Debug, and none carries the id.
var (
	errInvalidSessionID = errors.New("mcp session id: malformed")
	errUnknownSessionID = errors.New("mcp session: unknown")
	errExpiredSessionID = errors.New("mcp session: expired")
)

// MCPSessionStore owns the mcp_sessions table.
type MCPSessionStore struct {
	d    *db.DB
	r, w *dbqueries.Queries
	ttl  time.Duration
	log  *slog.Logger
	wg   sync.WaitGroup // the detached writes in flight (flush waits them)
}

// NewMCPSessionStore binds the store to the database; ttl <= 0 is
// DefaultIdleTTL. The SAME value must feed the transport's
// WithSessionIdleTTL: one TTL, both sweepers (the store's clock and the
// library's memory sweep).
func NewMCPSessionStore(d *db.DB, ttl time.Duration) *MCPSessionStore {
	if ttl <= 0 {
		ttl = DefaultIdleTTL
	}
	return &MCPSessionStore{
		d:   d,
		r:   dbqueries.NewRebind(d.Read, d.Rebind),
		w:   dbqueries.NewRebind(d.Write, d.Rebind),
		ttl: ttl,
		log: slog.Default(),
	}
}

// Resolver answers the library's SessionIdManagerResolver: the two answers
// of design §2 (a request → the request-bound manager; nil → the
// bookkeeping manager, never nil).
func (s *MCPSessionStore) Resolver() mcpserver.SessionIdManagerResolver {
	return sessionResolver{store: s}
}

// sessionResolver is (*MCPSessionStore).Resolver's answer.
type sessionResolver struct{ store *MCPSessionStore }

// ResolveSessionIdManager carries out the library's contract: "Implementations
// must handle a nil r, which may be passed from non-request contexts such as
// the session idle TTL sweeper."
func (r sessionResolver) ResolveSessionIdManager(req *http.Request) mcpserver.SessionIdManager {
	if req == nil {
		return bookkeepingManager{}
	}
	// A GET carrying no session id is the library's anonymous-stream path:
	// its Generate's answer never reaches the client, so nothing is written
	// (design §3's MINT — round 1's D1).
	idlessGET := req.Method == http.MethodGet && req.Header.Get(mcpserver.HeaderKeySessionID) == ""
	return requestManager{store: r.store, ctx: req.Context(), idlessGET: idlessGET}
}

// requestManager is the request-bound manager: the mint, the read and the
// client's DELETE, on the database, under the request's context.
type requestManager struct {
	store     *MCPSessionStore
	ctx       context.Context
	idlessGET bool
}

var _ mcpserver.SessionIdManager = requestManager{}

// Generate mints on an initialize; an id-less GET is answered "" (nothing
// written). A failed mint answers "" too — the transport then issues no
// session id (the failure shapes of design §3: fail closed, never a memory
// fallback).
func (m requestManager) Generate() string {
	if m.idlessGET {
		return ""
	}
	id, err := m.store.Generate(m.ctx)
	if err != nil {
		return ""
	}
	return id
}

// Validate reports whether the id is live; isTerminated is never true (no
// tombstone is kept: an ended id and a never-issued id are one refusal).
func (m requestManager) Validate(sessionID string) (bool, error) {
	return false, m.store.Validate(m.ctx, sessionID)
}

// Terminate is the client's DELETE /mcp (handleDelete is the library's only
// request-path caller): the shape check, then the unconditional delete.
func (m requestManager) Terminate(sessionID string) (bool, error) {
	return false, m.store.Terminate(m.ctx, sessionID)
}

// bookkeepingManager is the NIL-request answer: the library's own memory
// sweep (and CloseSessions) asks with no request, and it deletes no row —
// a replica ends only ITS transport state for the session (design §2).
type bookkeepingManager struct{}

var _ mcpserver.SessionIdManager = bookkeepingManager{}

func (bookkeepingManager) Generate() string { return "" }

// Validate is never called on this manager (the sweep and CloseSessions
// only Terminate); it refuses rather than guess.
func (bookkeepingManager) Validate(string) (bool, error) { return false, errUnknownSessionID }

// Terminate deletes nothing and reports no error: the transport answers
// its 200 and frees its own memory.
func (bookkeepingManager) Terminate(string) (bool, error) { return false, nil }

// refusingResolver is the NIL-store answer: a transport built without the
// store refuses every session and issues none. Never a nil resolver — the
// library turns that into its StatelessSessionIdManager, which validates
// EVERY id (a fail-open stateless server) — design §2.
type refusingResolver struct{}

func (refusingResolver) ResolveSessionIdManager(*http.Request) mcpserver.SessionIdManager {
	return refusingManager{}
}

type refusingManager struct{}

func (refusingManager) Generate() string               { return "" }
func (refusingManager) Validate(string) (bool, error)  { return false, errUnknownSessionID }
func (refusingManager) Terminate(string) (bool, error) { return false, nil }

// Generate mints one session and answers its id: ONE transaction on the write
// pool — the batched sweep of expired rows, then the insert — every
// statement through the private rebinding adapter over the *sql.Tx (never
// (*Queries).WithTx bare: a `?` would reach pgx un-rebound). A failure logs
// at Error and answers ErrMCPSessionStore; the caller (the transport's
// Generate) issues no session id.
func (s *MCPSessionStore) Generate(ctx context.Context) (string, error) {
	id, err := newSessionID()
	if err != nil {
		s.log.Error("mcp session store: the mint's randomness failed", "err", err.Error())
		return "", fmt.Errorf("%w: mint: entropy: %w", ErrMCPSessionStore, err)
	}
	now := Now().UnixMilli()
	tx, err := s.d.Write.BeginTx(ctx, nil)
	if err != nil {
		s.log.Error("mcp session store: the mint's transaction did not open", "err", err.Error())
		return "", fmt.Errorf("%w: mint: begin: %w", ErrMCPSessionStore, err)
	}
	defer func() { _ = tx.Rollback() }() // the commit's path leaves nothing to roll back
	q := dbqueries.New(txRebindDB{tx: tx, rebind: s.d.Rebind})
	swept, err := q.SweepMCPSessions(ctx, now-s.ttl.Milliseconds(), sweepBatch)
	if err != nil {
		s.log.Error("mcp session store: the mint's sweep failed", "err", err.Error())
		return "", fmt.Errorf("%w: mint: sweep: %w", ErrMCPSessionStore, err)
	}
	if err := q.InsertMCPSession(ctx, sessionDigest(id), now, now); err != nil {
		// A primary-key collision is 2^-256; any other cause is the store's.
		s.log.Error("mcp session store: the mint's insert failed", "err", err.Error())
		return "", fmt.Errorf("%w: mint: insert: %w", ErrMCPSessionStore, err)
	}
	if err := tx.Commit(); err != nil {
		s.log.Error("mcp session store: the mint's commit failed", "err", err.Error())
		return "", fmt.Errorf("%w: mint: commit: %w", ErrMCPSessionStore, err)
	}
	if swept > 0 {
		s.log.Debug("mcp session store: the mint swept expired rows", "swept", swept)
	}
	return id, nil
}

// Validate answers nil for a live session and a refusal for a malformed,
// unknown or expired id (each the transport's 404); a store failure is
// ErrMCPSessionStore. The shape check precedes any read (junk never reaches
// the database); the read is one by primary key on the read pool. An expired
// row is refused at once and its delete runs detached; a fresh row older than
// a sixth of the TTL since its last touch is touched, detached.
func (s *MCPSessionStore) Validate(ctx context.Context, sessionID string) error {
	if !ValidSessionID(sessionID) {
		s.log.Debug("mcp session refused", "reason", "malformed")
		return errInvalidSessionID
	}
	hash := sessionDigest(sessionID)
	sessionReads.Add(1)
	row, err := s.r.GetMCPSession(ctx, hash)
	if errors.Is(err, sql.ErrNoRows) {
		s.log.Debug("mcp session refused", "reason", "unknown", "digest", hash)
		return errUnknownSessionID
	}
	if err != nil {
		s.log.Error("mcp session store: the read failed", "err", err.Error())
		return fmt.Errorf("%w: validate: read: %w", ErrMCPSessionStore, err)
	}
	now := Now().UnixMilli()
	ttlMs := s.ttl.Milliseconds()
	if now-row.LastSeenAt >= ttlMs {
		// The 404 is decided; the delete never makes the request wait on the
		// single writer (design §3, round 1's D4).
		h := hash
		s.detach(func(dctx context.Context) { s.deleteRow(dctx, h, "the expired row's delete") }) //nolint:contextcheck // the detached delete's lifetime is its own (5s, context.Background in detach), never the request's context: that one carries the caller's bearer and a detached statement needs none of its values (add-mcp-session-store design §3, round 1's D5)
		s.log.Debug("mcp session refused", "reason", "expired", "digest", hash)
		return errExpiredSessionID
	}
	if now-row.LastSeenAt >= ttlMs/6 {
		h := hash
		s.detach(func(dctx context.Context) { s.touchRow(dctx, h) }) //nolint:contextcheck // the touch's lifetime is its own (5s, context.Background in detach), never the request's context, which carries the caller's bearer (add-mcp-session-store design §3, round 1's D5)
	}
	return nil
}

// Terminate deletes the row — unconditional, idempotent (an unknown id
// affects zero rows and is no error). The shape check comes first: the
// empty id a session-less DELETE presents, and junk, issue no statement (the
// transport's 200). A failed delete is ErrMCPSessionStore — the transport's
// 500, the row kept for the client's retry.
func (s *MCPSessionStore) Terminate(ctx context.Context, sessionID string) error {
	if !ValidSessionID(sessionID) {
		s.log.Debug("mcp session terminate: no statement for a malformed id")
		return nil
	}
	if _, err := s.w.TerminateMCPSession(ctx, sessionDigest(sessionID)); err != nil {
		s.log.Error("mcp session store: the termination's delete failed", "err", err.Error())
		return fmt.Errorf("%w: terminate: delete: %w", ErrMCPSessionStore, err)
	}
	return nil
}

// touchRow advances the row's last-seen time to now (a detached write; a
// failure is a Warn — the touch is best effort, the row is the throttle).
func (s *MCPSessionStore) touchRow(ctx context.Context, hash string) {
	if _, err := s.w.TouchMCPSession(ctx, Now().UnixMilli(), hash); err != nil {
		s.log.Warn("mcp session store: the touch failed", "digest", hash, "err", err.Error())
	}
}

// deleteRow deletes one row by digest (a detached write; a failure is a Warn
// — the refusal already stands, and the next mint's sweep removes the row).
func (s *MCPSessionStore) deleteRow(ctx context.Context, hash, what string) {
	if _, err := s.w.TerminateMCPSession(ctx, hash); err != nil {
		s.log.Warn("mcp session store: a detached delete failed", "what", what, "digest", hash, "err", err.Error())
	}
}

// detach runs fn on a goroutine under context.Background() with a timeout —
// never the request's context: the transport's request context carries the
// caller's bearer (WithCaller) and a detached statement needs none of its
// values (design §3, round 1's D5).
func (s *MCPSessionStore) detach(fn func(ctx context.Context)) {
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		defer func() {
			if r := recover(); r != nil {
				s.log.Error("mcp session store: panic in a detached write", "panic", r)
			}
		}()
		ctx, cancel := context.WithTimeout(context.Background(), detachedWriteTimeout)
		defer cancel()
		fn(ctx)
	}()
}

// flush waits for the detached writes in flight — the pins' seam (a test
// awaits the touch or the expiry delete it asserts); production never calls it.
func (s *MCPSessionStore) flush() { s.wg.Wait() }

// newSessionID mints "mcp-session-" + 32 bytes of crypto/rand as base64url
// (43 chars, 256 bits).
func newSessionID() (string, error) {
	buf := make([]byte, sessionIDBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return SessionIDPrefix + base64.RawURLEncoding.EncodeToString(buf), nil
}

// ValidSessionID reports whether id has the minted shape: the prefix and
// exactly 32 base64url bytes (43 chars). It is the shape check both
// Validate and Terminate run before any statement.
func ValidSessionID(id string) bool {
	if !strings.HasPrefix(id, SessionIDPrefix) {
		return false
	}
	body := id[len(SessionIDPrefix):]
	if len(body) != base64.RawURLEncoding.EncodedLen(sessionIDBytes) {
		return false
	}
	raw, err := base64.RawURLEncoding.DecodeString(body)
	return err == nil && len(raw) == sessionIDBytes
}

// sessionDigest is the row's key: the hex SHA-256 of the session id — the
// bare digest (auth.DigestToken's shape, the sign-in state's precedent): a
// 256-bit random has no dictionary, and the pepper guards values that ARE
// authority; the id is never stored.
func sessionDigest(id string) string {
	sum := sha256.Sum256([]byte(id))
	return hex.EncodeToString(sum[:])
}

// txRebindDB adapts a *sql.Tx to dbqueries.DBTX, rewriting `?` placeholders
// through the dialect's rebind first: RebindDB wraps a *sql.DB alone and
// (*Queries).WithTx wraps the bare transaction, so a `?` inside a
// transaction would reach pgx un-rebound (a syntax error). The sign-in
// state's private adapter, copied (lifting it to internal/db widens the
// zone — design §3).
type txRebindDB struct {
	tx     *sql.Tx
	rebind func(string) string
}

func (t txRebindDB) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	return t.tx.ExecContext(ctx, t.rebind(query), args...)
}

func (t txRebindDB) PrepareContext(ctx context.Context, query string) (*sql.Stmt, error) {
	return t.tx.PrepareContext(ctx, t.rebind(query))
}

func (t txRebindDB) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	return t.tx.QueryContext(ctx, t.rebind(query), args...)
}

func (t txRebindDB) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	return t.tx.QueryRowContext(ctx, t.rebind(query), args...)
}
