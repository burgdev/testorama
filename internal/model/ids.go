// Package model: ID grammar (openspec add-orgs-tenancy, design rule 1).
//
// ONE global ID grammar across the platform: `<prefix>_` + a 26-char
// Crockford base32 ULID-format body (48-bit unix-millisecond timestamp +
// 80 bits of entropy) — 30 chars total, TEXT/VARCHAR(30) in the schema,
// URL-safe. The prefix makes entity TYPE visible at a glance and
// greppable in logs, dumps and URLs; the validation regex at the API
// boundary catches type confusion at parse (a res_ id passed where a
// run_ id is expected never reaches a query).
//
// Prefix registry (design rule 1, pinned):
//
//	org_ organizations   spc_ spaces        pro_ projects
//	run_ testruns        res_ results       usr_ users
//	grp_ groups          dfc_ defects       dsh_ dashboards
//	sug_ triage suggestions (fix-suggestion-lifecycle: SUG- display)
//	lnk_ external links (add-defect-typed-links: LNK- display)
//
// Secrets are NEVER ULIDs (design rule 9): bearer tokens are prefix +
// 32+ random bytes, hash-only at rest (internal/auth). ULIDs identify,
// secrets authenticate; the two grammars must never converge.
package model

import (
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// ID prefixes (the registry; see package comment).
const (
	PrefixOrg       = "org_"
	PrefixSpace     = "spc_"
	PrefixProject   = "pro_"
	PrefixRun       = "run_"
	PrefixResult    = "res_"
	PrefixUser      = "usr_"
	PrefixGroup     = "grp_"
	PrefixDefect    = "dfc_"
	PrefixDashboard = "dsh_"
	// PrefixSuggestion (fix-suggestion-lifecycle, the ULID display law):
	// triage queue rows mint sug_ ids so the UI can render SUG-XXXXXXX
	// (prefix + the LAST 7 ULID chars) the same law defects render DFC-.
	PrefixSuggestion = "sug_"
	// PrefixLink (add-defect-typed-links, the ULID display law): the
	// generic external_links rows mint lnk_ ids (LNK-XXXXXXX — prefix +
	// the LAST 7 ULID chars, the collision-safe entropy cut; defect and
	// testcase owners share the one store).
	PrefixLink = "lnk_"
	// PrefixPattern (add-custom-patterns, the ULID display law): tier-0
	// custom patterns mint cpt_ ids so the UI renders CPT-XXXXXXX the
	// same law defects render DFC- and suggestions SUG-.
	PrefixPattern = "cpt_"
)

// DefaultOrgID is the migration-seeded default organization. Slice 1
// stamps every row with it (schema DEFAULT); slice 2's org-resolution
// middleware replaces the stamp with the caller's real org. The literal
// is a valid grammar-conforming id (all-zero ULID body with marker bit)
// and appears VERBATIM throughout the base migration chain (00001 seeds
// the orgs row and stamps every org_id column DEFAULT) — keep the two
// in sync (pinned by db.TestDefaultOrgIDMatchesMigrationLiteral).
const DefaultOrgID = PrefixOrg + "00000000000000000000000001"

// crockford is the Crockford base32 alphabet: 0-9 and A-Z minus I, L, O,
// U (the visually ambiguous letters). Encoding is uppercase-only here;
// decode additionally folds the lowercase mirror (input leniency only —
// minted ids are always uppercase).
const crockford = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"

// idBodyLen is the ULID body length: 26 chars × 5 bits = 130 bits ≥ 128
// (the standard ULID layout — the first char carries the timestamp's top
// 3 bits over 2 zero pad bits and is therefore always one of 0-7; the
// body is exactly the 48-bit ms timestamp followed by 80 bits of
// entropy).
const idBodyLen = 26

// tsChars/entropyChars split the body: 10 chars hold the 48-bit
// timestamp top-padded with 2 zero bits into the 50-bit char span (the
// canonical ULID layout, byte-identical to the spec's reference
// encoding), 16 chars hold the 80 entropy bits exactly.
const (
	tsChars      = 10
	entropyChars = idBodyLen - tsChars
)

var crockfordVal = func() [256]int8 {
	var v [256]int8
	for i := range v {
		v[i] = -1
	}
	for i := 0; i < len(crockford); i++ {
		v[crockford[i]] = int8(i)
		v[crockford[i]|0x20] = int8(i) // lowercase mirror folds on decode
	}
	return v
}()

// idRe is THE validation regex at the API boundary (design rule 1: one
// regex, type confusion caught at parse). Anchored: prefix + 26-char
// Crockford body, nothing else. The FIRST body char is capped at [0-7]:
// it encodes the top of the 50-bit timestamp span, whose 2 pad bits are
// always zero for a 48-bit timestamp — a body starting 8-Z cannot be a
// minted id and cannot round-trip IDTimestamp, so the boundary rejects
// it up front (slice-1 review ruling 1).
var idRe = regexp.MustCompile(`^(org|spc|pro|run|res|usr|grp|dfc|dsh|sug)_[0-7][0-9A-HJKMNP-TVWXYZ]{25}$`)

// ValidID reports whether s is a grammar-conforming entity id of ANY
// registered kind. This is the boundary check; handlers that know their
// entity kind use IDKind instead (stricter).
func ValidID(s string) bool { return idRe.MatchString(s) }

// IDKind returns the prefix of a grammar-conforming id ("", s is not a
// registered id). Callers compare against the Prefix* constants to
// catch type confusion at parse:
//
//	if model.IDKind(p) != model.PrefixRun { … 400 bad-id … }
func IDKind(s string) string {
	if !ValidID(s) {
		return ""
	}
	return s[:4]
}

// NewID mints a RANDOM id (standard ULID): current unix millisecond +
// 80 crypto-random bits. Interactive entities (usr_, grp_, dfc_, dsh_,
// spc_ …) — anything where idempotency is NOT the point.
func NewID(prefix string) string {
	var e [10]byte
	if _, err := rand.Read(e[:]); err != nil {
		panic(fmt.Sprintf("model: crypto/rand failed: %v", err))
	}
	return prefix + encodeULIDBody(uint64(time.Now().UnixMilli()), e)
}

// DeterministicID mints a DETERMINISTIC id: the 48-bit ULID timestamp
// prefix (time-sortable inserts — slice-1 review ruling 1: KEEP the
// timestamp; the id is NOT a pure hash) plus 80 bits of sha256 over the
// joined identity inputs. The same inputs at the SAME millisecond mint
// the same id (rebuild parity); at a DIFFERENT millisecond they mint a
// DIFFERENT id — ingest idempotency does NOT ride the id, it rides the
// natural-key unique indexes (uq_testruns_project_ref, the upload-file
// version registry, labels (result_id, name, value); pinned by
// ingest.TestReuploadDedupeByNaturalKey). Inputs are joined with NUL
// separators (no concatenation ambiguity):
//
//	run_ = DeterministicID(PrefixRun, now, orgID, projectID, externalRef)
//	res_ = DeterministicID(PrefixResult, now, runID, filename, occurrence)
func DeterministicID(prefix string, ts int64, parts ...string) string {
	h := sha256.Sum256([]byte(strings.Join(parts, "\x00")))
	var e [10]byte
	copy(e[:], h[:10])
	return prefix + encodeULIDBody(uint64(ts), e) //nolint:gosec // G115: ts is the ingest clock's UnixMilli (nowMillis, post-epoch and below 2^48 until the year 8921); the encoder takes the low 48 bits (fix-lint-gosec, R-LG-1)
}

// IDTimestamp extracts the embedded 48-bit unix millisecond from a
// grammar-conforming id (ok=false for malformed input, including a
// timestamp span that exceeds 48 bits — the first-char [0-7] cap of
// idRe makes that unreachable for validated ids). The deterministic
// minting pays off twice: at partition day the owning partition resolves
// FREE from this prefix (design rule 11).
func IDTimestamp(id string) (int64, bool) {
	if len(id) != 4+idBodyLen {
		return 0, false
	}
	var v uint64
	for i := 0; i < tsChars; i++ {
		d := crockfordVal[id[4+i]]
		if d < 0 {
			return 0, false
		}
		v = v<<5 | uint64(d)
	}
	if v >= 1<<48 { // out-of-range span: no 48-bit timestamp mints it
		return 0, false
	}
	return int64(v), true
}

// InternalRid derives the storage-tier bigint for a hot-plane row from
// its public/natural key (design rule 4's internal dual-key half;
// slice-1 review ruling 2: the hash-based bigint IS the design —
// NOT `GENERATED ALWAYS AS IDENTITY`, which SQLite cannot express in
// the shared portable DDL (rule 3 bans dialect forks) — the Go-side
// deterministic 63-bit hash is the portable interpretation, and only
// the 4 hot tables carry it). Never exposed (no API/URL/event/export/
// log), unique in practice wherever it is consumed — the hot-plane
// composite PK (created_at, rid) only collides when two rows share BOTH
// the same millisecond AND the same 63-bit hash — and stable across
// rebuilds.
func InternalRid(parts ...string) int64 {
	h := sha256.Sum256([]byte(strings.Join(parts, "\x00")))
	var u uint64
	for _, b := range h[:8] {
		u = u<<8 | uint64(b)
	}
	return int64(u & (1<<63 - 1))
}

// encodeULIDBody renders ts + entropy as the 26-char Crockford body in
// the canonical ULID layout: the 48-bit timestamp top-padded with 2 zero
// bits fills the first 10 chars (first char = ts>>45, always 0-7 — the
// idRe first-char cap), the 80 entropy bits fill the last 16 exactly.
// Byte-identical to the spec's reference encoding (pinned against the
// ULID spec example by TestULIDLayoutMatchesSpec).
func encodeULIDBody(ts uint64, e [10]byte) string {
	var b [idBodyLen]byte
	v := ts // 48 bits, top-padded by 2 zero bits into the 50-bit span
	for i := tsChars - 1; i >= 0; i-- {
		b[i] = crockford[v&31]
		v >>= 5
	}
	for i := 0; i < entropyChars; i++ {
		var c byte
		for k := 0; k < 5; k++ {
			bit := i*5 + k
			c = c<<1 | (e[bit/8]>>(7-uint(bit%8)))&1
		}
		b[tsChars+i] = crockford[c]
	}
	return string(b[:])
}
