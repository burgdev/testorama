package auth

// oidc_state.go — the single sign-on flow state's home (openspec
// add-oidc-state-store): one row per authorize round-trip, written when a
// sign-in starts and CLAIMED BY DELETE at its callback, so any replica
// finishes a sign-in another replica started. It replaces the provider's
// in-memory map (add-mcp-oidc's design D4, superseded: the store keeps
// its bounds, its sweep and its ten-minute budget and moves into the
// database, where every replica reads it).
//
// THE ROW is keyed by the state's SHA-256 digest. The state value is
// public by protocol (it rides the browser's URL and the issuer's logs),
// so there is nothing to pepper — but a reader of the table must not find
// a live flow's preimage: with a live state VALUE and a stolen code, a
// reader could set the cookie in their own browser and redeem the flow at
// Testorama. The digest is the session plane's real guard.
//
// THE VERIFIER IS SEALED AT REST: AES-256-GCM under HKDF-SHA256 of the
// deployment pepper (RFC 5869: extract under the zero salt, one expand
// block, the info separating the key from every other use of the pepper),
// the row's digest as additional data — a reader of the column holds
// ciphertext; a row sealed under another pepper does not open (the
// callback refuses with reason state and removes it). A verifier cannot
// be hashed — it is replayed once to the token endpoint — and the secrets
// class law's "hash-only at rest" is met in its purpose: never plaintext.
//
// PUT IS ONE TRANSACTION on the write pool: the sweep, the two counts
// (the per-IP and the global cap — counted AFTER the sweep, under
// SQLite's write lock, so exact there; Postgres keeps a racing batch's
// overshoot, bounded by the limiter and the sweep), the verdict, the
// insert. The transaction's statements run through a private DBTX
// adapter that applies d.Rebind — never (*Queries).WithTx bare, which
// wraps the *sql.Tx without rebinding (a `?` would reach pgx un-rebound).

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"

	"github.com/burgdev/testorama/internal/db"
	dbqueries "github.com/burgdev/testorama/internal/db/queries"
)

// The store's error classes — never one of the flow's refusals
// (ErrOIDCState, ErrOIDCBusy, ErrOIDCDiscovery): the handlers answer a
// store failure with the logged 500 the session mint's failure gets.
var (
	// ErrOIDCStore is a store failure (the database answered an error).
	ErrOIDCStore = errors.New("oidc state store failed")
	// ErrOIDCSeal is a row that does not open: sealed under another
	// pepper (an ephemeral one per process, a rotation) or altered. The
	// row is removed all the same; the provider maps it to ErrOIDCState.
	ErrOIDCSeal = errors.New("oidc flow state cannot be opened")
)

// oidcFlowSealInfo is HKDF's info for the flow verifier's sealing key:
// the one derivation of the deployment pepper this store makes, separate
// by construction from the token hashes (sha256(pepper || token)) and
// from any other HKDF use of the pepper.
const oidcFlowSealInfo = "testorama/oidc-flow-verifier"

// OIDCFlowRecord is one row as the domain sees it: the verifier in the
// clear inside the process (sealed only inside Put, opened inside Take),
// the state as its digest, never its value.
type OIDCFlowRecord struct {
	StateHash   string
	Issuer      string
	RedirectURI string
	Verifier    string
	NextPath    string
	ClientIP    string
	CreatedAt   int64 // unix ms
	ExpiresAt   int64 // unix ms
}

// OIDCPutVerdict is Put's answer to the caps: the row was written, or a
// cap refused it (the caller maps the refusal to ErrOIDCBusy).
type OIDCPutVerdict int

const (
	// OIDCPutOK: the row is written.
	OIDCPutOK OIDCPutVerdict = iota
	// OIDCPutPerIPCap: the client IP holds its cap of live flows.
	OIDCPutPerIPCap
	// OIDCPutGlobalCap: the store holds its cap of live flows.
	OIDCPutGlobalCap
)

// OIDCStateStore owns the oidc_flow_states table.
type OIDCStateStore struct {
	d    *db.DB
	r, w *dbqueries.Queries
	gcm  cipher.AEAD
	log  *slog.Logger
}

// NewOIDCStateStore binds the store to the database and the deployment
// pepper (TESTORAMA_KEY_PEPPER — the one every replica shares for the
// session and key hashes; an unset one is ephemeral and per process, so
// a flow minted on one replica is refused on another under it). The
// construction never fails: a key derivation fault (impossible for a
// 32-byte key) leaves the store refusing every seal with ErrOIDCStore.
func NewOIDCStateStore(d *db.DB, pepper []byte) *OIDCStateStore {
	s := &OIDCStateStore{
		d:   d,
		r:   dbqueries.NewRebind(d.Read, d.Rebind),
		w:   dbqueries.NewRebind(d.Write, d.Rebind),
		log: slog.Default(),
	}
	key, err := hkdfSHA256(pepper, nil, []byte(oidcFlowSealInfo), 32)
	if err != nil {
		s.log.Error("oidc state store: the sealing key did not derive", "err", err.Error())
		return s
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		s.log.Error("oidc state store: the sealing cipher did not build", "err", err.Error())
		return s
	}
	g, err := cipher.NewGCM(block)
	if err != nil {
		s.log.Error("oidc state store: the sealing AEAD did not build", "err", err.Error())
		return s
	}
	s.gcm = g
	return s
}

// hkdfSHA256 is RFC 5869's HKDF with SHA-256, hand-rolled from the
// standard library (the house's precedent: usercontent.go derives its
// pepper subkey with one stdlib HMAC): extract under salt (a nil salt is
// HashLen zeros, §2.2), then expand `length` bytes with info (§2.3, one
// HMAC per 32-byte block, the counter from 1). Test case 1 of the RFC
// pins it (oidc_state_test.go), so a swapped argument or a missing
// counter byte reds instead of round-tripping.
func hkdfSHA256(ikm, salt, info []byte, length int) ([]byte, error) {
	if length < 0 || length > 255*sha256.Size {
		return nil, fmt.Errorf("hkdf: invalid length %d", length)
	}
	if salt == nil {
		salt = make([]byte, sha256.Size)
	}
	extract := hmac.New(sha256.New, salt)
	extract.Write(ikm)
	prk := extract.Sum(nil)
	out := make([]byte, 0, length)
	var t []byte
	for i := byte(1); len(out) < length; i++ {
		mac := hmac.New(sha256.New, prk)
		mac.Write(t)
		mac.Write(info)
		mac.Write([]byte{i})
		t = mac.Sum(nil)
		out = append(out, t...)
	}
	return out[:length], nil
}

// seal seals the verifier for the row named by stateHash: a fresh 96-bit
// nonce, the digest as additional data (a ciphertext transplanted into
// another row fails the tag), base64url(nonce || ciphertext || tag).
func (s *OIDCStateStore) seal(stateHash, verifier string) (string, error) {
	if s.gcm == nil {
		return "", fmt.Errorf("%w: no sealing key", ErrOIDCStore)
	}
	nonce := make([]byte, s.gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", fmt.Errorf("%w: nonce: %w", ErrOIDCStore, err)
	}
	buf := make([]byte, 0, len(nonce)+len(verifier)+s.gcm.Overhead())
	buf = append(buf, nonce...)
	buf = s.gcm.Seal(buf, nonce, []byte(verifier), []byte(stateHash))
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// open undoes seal; a row that does not open is ErrOIDCSeal (never
// ErrOIDCStore: the store is healthy, the row is not).
func (s *OIDCStateStore) open(stateHash, sealed string) (string, error) {
	if s.gcm == nil {
		return "", fmt.Errorf("%w: no sealing key", ErrOIDCStore)
	}
	raw, err := base64.RawURLEncoding.DecodeString(sealed)
	if err != nil || len(raw) < s.gcm.NonceSize()+s.gcm.Overhead() {
		return "", fmt.Errorf("%w: malformed column", ErrOIDCSeal)
	}
	pt, err := s.gcm.Open(nil, raw[:s.gcm.NonceSize()], raw[s.gcm.NonceSize():], []byte(stateHash))
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrOIDCSeal, err)
	}
	return string(pt), nil
}

// Put writes one flow in ONE write-pool transaction: the sweep of every
// expired row (the sweep rides the next sign-in start), the two live
// counts AFTER it (the expiry predicate kept, so the queries stand
// alone), the cap verdict, then the insert — the verifier sealed before
// it leaves the process for the row. The counts sit inside the
// transaction by design: under SQLite's write lock (`_txlock=immediate`
// at BEGIN) they are exact, so two concurrent starts from one IP cannot
// overshoot; on Postgres a racing batch may overshoot by its own width.
// The transaction COMMITS on a cap refusal too (the sweep stands; only
// the insert is skipped). An error is always ErrOIDCStore.
func (s *OIDCStateStore) Put(ctx context.Context, rec OIDCFlowRecord, perIPCap, globalCap int64) (OIDCPutVerdict, int64, error) {
	sealed, err := s.seal(rec.StateHash, rec.Verifier)
	if err != nil {
		return OIDCPutOK, 0, err
	}
	tx, err := s.d.Write.BeginTx(ctx, nil)
	if err != nil {
		return OIDCPutOK, 0, fmt.Errorf("%w: put: begin: %w", ErrOIDCStore, err)
	}
	defer func() { _ = tx.Rollback() }() // the commit's path leaves nothing to roll back; a refusal's is the intent
	q := dbqueries.New(txRebindDB{tx: tx, rebind: s.d.Rebind})
	if _, err := q.SweepOIDCFlowStates(ctx, rec.CreatedAt); err != nil {
		return OIDCPutOK, 0, fmt.Errorf("%w: put: sweep: %w", ErrOIDCStore, err)
	}
	perIP, err := q.CountLiveOIDCFlowStatesForIP(ctx, rec.ClientIP, rec.CreatedAt)
	if err != nil {
		return OIDCPutOK, 0, fmt.Errorf("%w: put: per-IP count: %w", ErrOIDCStore, err)
	}
	if perIP >= perIPCap {
		if err := tx.Commit(); err != nil {
			return OIDCPutPerIPCap, perIP, fmt.Errorf("%w: put: commit: %w", ErrOIDCStore, err)
		}
		return OIDCPutPerIPCap, perIP, nil
	}
	total, err := q.CountLiveOIDCFlowStates(ctx, rec.CreatedAt)
	if err != nil {
		return OIDCPutOK, 0, fmt.Errorf("%w: put: count: %w", ErrOIDCStore, err)
	}
	if total >= globalCap {
		if err := tx.Commit(); err != nil {
			return OIDCPutGlobalCap, total, fmt.Errorf("%w: put: commit: %w", ErrOIDCStore, err)
		}
		return OIDCPutGlobalCap, total, nil
	}
	if err := q.InsertOIDCFlowState(ctx, dbqueries.InsertOIDCFlowStateParams{
		StateHash: rec.StateHash, Issuer: rec.Issuer, RedirectUri: rec.RedirectURI,
		Verifier: sealed, NextPath: rec.NextPath, ClientIp: rec.ClientIP,
		CreatedAt: rec.CreatedAt, ExpiresAt: rec.ExpiresAt,
	}); err != nil {
		return OIDCPutOK, 0, fmt.Errorf("%w: put: insert: %w", ErrOIDCStore, err)
	}
	if err := tx.Commit(); err != nil {
		return OIDCPutOK, 0, fmt.Errorf("%w: put: commit: %w", ErrOIDCStore, err)
	}
	return OIDCPutOK, 0, nil
}

// Take claims one flow: the read by digest, then the delete that IS the
// claim — exactly one caller affects the row; a caller that finds the
// row gone answers (zero, false, nil), the replay's shape. The row is
// consumed whatever the verdict (today's law: single-use even on
// failure): an expired, foreign-issuer or unopenable row is removed all
// the same. The verifier is opened here; a row that does not open is
// (zero, false, ErrOIDCSeal). A store failure is ErrOIDCStore.
func (s *OIDCStateStore) Take(ctx context.Context, stateHash string) (OIDCFlowRecord, bool, error) {
	row, err := s.r.GetOIDCFlowState(ctx, stateHash)
	if errors.Is(err, sql.ErrNoRows) {
		return OIDCFlowRecord{}, false, nil
	}
	if err != nil {
		return OIDCFlowRecord{}, false, fmt.Errorf("%w: take: read: %w", ErrOIDCStore, err)
	}
	n, err := s.w.TakeOIDCFlowState(ctx, stateHash)
	if err != nil {
		return OIDCFlowRecord{}, false, fmt.Errorf("%w: take: claim: %w", ErrOIDCStore, err)
	}
	if n == 0 {
		return OIDCFlowRecord{}, false, nil // another callback claimed it first
	}
	verifier, err := s.open(stateHash, row.Verifier)
	if err != nil {
		return OIDCFlowRecord{}, false, err
	}
	return OIDCFlowRecord{
		StateHash: row.StateHash, Issuer: row.Issuer, RedirectURI: row.RedirectUri,
		Verifier: verifier, NextPath: row.NextPath, ClientIP: row.ClientIp,
		CreatedAt: row.CreatedAt, ExpiresAt: row.ExpiresAt,
	}, true, nil
}

// OIDCStateDigest is the row's key: the hex SHA-256 of the state value.
func OIDCStateDigest(state string) string {
	return hex.EncodeToString(DigestToken(state))
}

// txRebindDB adapts a *sql.Tx to dbqueries.DBTX, rewriting `?`
// placeholders through the dialect's rebind first: RebindDB wraps a
// *sql.DB alone and (*Queries).WithTx wraps the bare transaction, so a
// `?` inside a transaction would reach pgx un-rebound (a syntax error).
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
