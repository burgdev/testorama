// Space icon pipeline, server seam (openspec fix-nav-selectors): the
// operator-uploaded square icon (svg or png) that renders in the rail's
// space selector. THE DIVISION OF LABOR is the owner's ruling verbatim
// ("svg or png, with crop option and reduce it before storing. Store as
// blob in DB"): the CLIENT crops and downscales to a 128px square
// before upload (web/src/lib/spaceIcon.ts); THIS seam re-verifies every
// cap (never trusting the client), SANITIZES svg server-side, stores
// the bytes on the BLOB PLANE (content-addressed object + blobs ledger
// row, blobledger.Referrers names spaces as a referrer) and serves the
// icon with the space's API shape (spaces records + the projects
// listing carry iconUrl; the letter fallback answers when absent).
//
// Serving follows the attachment plane's document laws: svg carries the
// inline CSP pin (default-src 'none'; style-src 'unsafe-inline') and
// nosniff, so even a directly-navigated icon URL can neither script nor
// fetch. ETag is the content hash; the URL's ?v= rotates on every
// change, so long freshness windows are safe.
package server

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/binary"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/blobledger"
	"github.com/burgdev/testorama/internal/ingest"
)

// The caps (one place): the upload read bound, the stored-byte bound,
// the svg bound and the raster dimension bound. The client targets a
// 128px square; 512px of raster and 128 KiB of stored bytes accepts
// every honest pipeline output and refuses everything else.
const (
	spaceIconMaxUpload = 2 << 20   // 2 MiB read bound (raw photos enter; downscaled bytes leave the client)
	spaceIconMaxStored = 128 << 10 // 128 KiB stored bound (png)
	spaceIconMaxSVG    = 64 << 10  // 64 KiB sanitized svg bound
	spaceIconMaxDim    = 512       // raster px bound
)

// errSpaceIcon is the family every icon-validation failure reports
// (the handler folds it into one honest 400).
var errSpaceIcon = errors.New("space icon: not an accepted svg or png image")

// sniffSpaceIcon maps the body to its SERVE mime by content (the
// declared Content-Type is a hint, never the truth): png answers the
// magic signature, svg answers an XML document whose root is <svg>.
func sniffSpaceIcon(body []byte, declared string) (mime string, png, svg bool) {
	if len(body) >= 8 && bytes.Equal(body[:8], []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}) {
		return "image/png", true, false
	}
	t := strings.TrimSpace(string(body))
	if strings.HasPrefix(t, "<") && strings.Contains(t, "<svg") {
		return "image/svg+xml", false, true
	}
	_ = declared
	return "", false, false
}

// validateSpaceIconPNG checks the png grammar (IHDR first chunk) and
// the dimension cap. A png that does not parse answers the family
// error — one shape for every refusal.
func validateSpaceIconPNG(body []byte) error {
	// 8 signature + 4 len + 4 type + IHDR payload head (w/h)
	if len(body) < 8+4+4+8 {
		return errSpaceIcon
	}
	if !bytes.Equal(body[12:16], []byte("IHDR")) {
		return errSpaceIcon
	}
	w := binary.BigEndian.Uint32(body[16:20])
	h := binary.BigEndian.Uint32(body[20:24])
	if w == 0 || h == 0 || w > spaceIconMaxDim || h > spaceIconMaxDim {
		return errSpaceIcon
	}
	return nil
}

// sanitizeSpaceIconSVG rebuilds the svg through an XML token filter:
// SCRIPT-CAPABLE ELEMENTS DROP (script, foreignObject, iframe, object,
// embed), EVENT HANDLERS DROP (every on* attribute), and URL-BEARING
// ATTRIBUTES keep only fragment refs (#…) and data:image payloads —
// external targets never survive. DOCTYPEs and processing instructions
// never re-emit (xml.Decoder is strict: undefined entities already
// error). The output is the same document, minus everything that could
// act; the CSP pin at serve time is the second, independent layer.
func sanitizeSpaceIconSVG(body []byte) ([]byte, error) {
	dec := xml.NewDecoder(bytes.NewReader(body))
	dec.Strict = true
	var out bytes.Buffer
	enc := xml.NewEncoder(&out)

	drop := map[string]bool{"script": true, "foreignObject": true, "iframe": true,
		"object": true, "embed": true}

	sawRoot := false
	// depth of the subtree currently being dropped (0 = emitting)
	var dropping int
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, errSpaceIcon
		}
		switch t := tok.(type) {
		case xml.ProcInst, xml.Directive, xml.Comment:
			continue // never re-emitted
		case xml.StartElement:
			local := t.Name.Local
			if !sawRoot {
				if local != "svg" {
					return nil, errSpaceIcon
				}
				sawRoot = true
			}
			if dropping > 0 || drop[local] {
				dropping++
				continue
			}
			attrs := make([]xml.Attr, 0, len(t.Attr))
			for _, a := range t.Attr {
				name := a.Name.Local
				if name == "href" || name == "src" {
					// namespace-blind on purpose: every href-like local
					// name gets the URL law
					if !safeSpaceIconURL(a.Value) {
						continue
					}
				}
				if strings.HasPrefix(name, "on") {
					continue
				}
				attrs = append(attrs, a)
			}
			t.Attr = attrs
			if err := enc.EncodeToken(t); err != nil {
				return nil, errSpaceIcon
			}
		case xml.EndElement:
			if dropping > 0 {
				dropping--
				continue
			}
			if err := enc.EncodeToken(t); err != nil {
				return nil, errSpaceIcon
			}
		case xml.CharData:
			if dropping > 0 {
				continue
			}
			if err := enc.EncodeToken(t); err != nil {
				return nil, errSpaceIcon
			}
		}
	}
	if !sawRoot {
		return nil, errSpaceIcon
	}
	if err := enc.Flush(); err != nil {
		return nil, errSpaceIcon
	}
	return out.Bytes(), nil
}

// safeSpaceIconURL is the URL-bearing attribute law: fragments and
// inline image data only.
func safeSpaceIconURL(v string) bool {
	return v == "" || strings.HasPrefix(v, "#") || strings.HasPrefix(v, "data:image/")
}

// prepareSpaceIcon runs the full validate/cap/sanitize pipeline and
// answers the STORABLE bytes with their serve mime.
func prepareSpaceIcon(body []byte, declared string) ([]byte, string, error) {
	mime, png, svg := sniffSpaceIcon(body, declared)
	switch {
	case png:
		if len(body) > spaceIconMaxStored {
			return nil, "", errSpaceIcon
		}
		if err := validateSpaceIconPNG(body); err != nil {
			return nil, "", err
		}
		return body, mime, nil
	case svg:
		clean, err := sanitizeSpaceIconSVG(body)
		if err != nil {
			return nil, "", err
		}
		if len(clean) > spaceIconMaxSVG {
			return nil, "", errSpaceIcon
		}
		return clean, mime, nil
	default:
		return nil, "", errSpaceIcon
	}
}

// spaceIconRef is the content-addressed blob key (the org-scoped blob
// plane layout).
func spaceIconRef(org, hash string) string { return org + "/blobs/" + hash }

// setSpaceIcon stores the prepared bytes and flips the space's live
// reference in ONE transaction: the ledger unrefs the previous hash and
// refs the new one beside the row update, so reconcile/GC/quota see a
// consistent world even on crash (the worst case is an orphan blob,
// which the sweep collects).
func (s *Server) setSpaceIcon(ctx context.Context, org, id string, body []byte, declared string) (string, error) {
	clean, mime, err := prepareSpaceIcon(body, declared)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(clean)
	hash := hex.EncodeToString(sum[:])
	now := time.Now().UnixMilli()
	// The ledger decides the write (fix-storage-trust-registered-blobs): a
	// registered icon hash issues no request; a new or flagged one writes
	// once and the landing clears any flag.
	if _, perr := s.blobs.Land(ctx, org, hash, int64(len(clean)), bytes.NewReader(clean), nil); perr != nil {
		return "", perr
	}
	tx, terr := s.db.Write.BeginTx(ctx, nil)
	if terr != nil {
		return "", terr
	}
	q := func(sql string) string { return s.db.Rebind(sql) }
	var old string
	if rerr := tx.QueryRowContext(ctx, q(
		`SELECT icon_hash FROM spaces WHERE id = ? AND org_id = ?`), id, org).Scan(&old); rerr != nil {
		_ = tx.Rollback()
		if errors.Is(rerr, sql.ErrNoRows) {
			return "", auth.ErrSpaceNotFound
		}
		return "", rerr
	}
	if _, uerr := tx.ExecContext(ctx, q(
		`UPDATE spaces SET icon_hash = ?, icon_size = ?, icon_mime = ?, icon_at = ? WHERE id = ? AND org_id = ?`),
		hash, len(clean), mime, now, id, org); uerr != nil {
		_ = tx.Rollback()
		return "", uerr
	}
	if old != "" && old != hash {
		if uerr := blobledger.Unref(ctx, tx, q, org, old); uerr != nil {
			_ = tx.Rollback()
			return "", uerr
		}
	}
	if old != hash {
		if rerr := blobledger.Ref(ctx, tx, q, org, hash, int64(len(clean)), 0, now); rerr != nil {
			_ = tx.Rollback()
			return "", rerr
		}
	}
	if cerr := tx.Commit(); cerr != nil {
		return "", cerr
	}
	return auth.SpaceIconURL(id, hash), nil
}

// clearSpaceIcon drops the reference (and its ledger refcount) — the
// bytes stay on the content-addressed plane until the sweep collects
// them, like every replaced blob.
func (s *Server) clearSpaceIcon(ctx context.Context, org, id string) (bool, error) {
	tx, terr := s.db.Write.BeginTx(ctx, nil)
	if terr != nil {
		return false, terr
	}
	q := func(sql string) string { return s.db.Rebind(sql) }
	var old string
	if rerr := tx.QueryRowContext(ctx, q(
		`SELECT icon_hash FROM spaces WHERE id = ? AND org_id = ?`), id, org).Scan(&old); rerr != nil {
		_ = tx.Rollback()
		if errors.Is(rerr, sql.ErrNoRows) {
			return false, auth.ErrSpaceNotFound
		}
		return false, rerr
	}
	res, uerr := tx.ExecContext(ctx, q(
		`UPDATE spaces SET icon_hash = '', icon_size = 0, icon_mime = '', icon_at = 0 WHERE id = ? AND org_id = ?`), id, org)
	if uerr != nil {
		_ = tx.Rollback()
		return false, uerr
	}
	if n, _ := res.RowsAffected(); n == 0 {
		_ = tx.Rollback()
		return false, auth.ErrSpaceNotFound
	}
	if old != "" {
		if uerr := blobledger.Unref(ctx, tx, q, org, old); uerr != nil {
			_ = tx.Rollback()
			return false, uerr
		}
	}
	if cerr := tx.Commit(); cerr != nil {
		return false, cerr
	}
	return true, nil
}

// spaceIconServedFor is the GET lane's visibility decision (the
// blobServedFor law, one space instead of a hash): the operator lane
// keeps the bare access; every tenant needs the org stamp, and a
// project-scoped principal additionally needs a member project of THIS
// space inside their scoped list. Foreign orgs answer the same 404 as
// unknown ids (no existence oracle).
func (s *Server) spaceIconServedFor(r *http.Request, spaceOrg, spaceID string) bool {
	p := auth.PrincipalFromContext(r.Context())
	if p == nil {
		return false
	}
	if p.OrgID == "" && p.Kind != auth.KindUser && p.AllProjects() {
		return true // the operator lane (admin token / none-mode anonymous)
	}
	org := auth.OrgFromContext(r.Context())
	if org == "" || spaceOrg != org {
		return false
	}
	// The readable-project predicate (blobServedFor's law): an org
	// member reads every in-org project; an org-unrestricted key
	// likewise; otherwise the principal's scoped list decides.
	if p.OrgRole != "" || (p.Kind == auth.KindKey && len(p.Projects) == 0) {
		return true
	}
	if len(p.Projects) == 0 {
		return false
	}
	ph := make([]string, 0, len(p.Projects))
	args := make([]any, 0, len(p.Projects)+1)
	args = append(args, spaceID)
	for _, pr := range p.Projects {
		ph = append(ph, "?")
		args = append(args, pr)
	}
	var one int
	err := s.db.Read.QueryRowContext(r.Context(), s.db.Rebind(
		`SELECT 1 FROM projects WHERE space_id = ? AND id IN (`+strings.Join(ph, ",")+`) LIMIT 1`), args...).Scan(&one)
	return err == nil
}

// handleSpaceIconSet is the admin upload: the RAW body is the image
// (svg or png — the client pipeline downscaled it already); the stored
// bytes answer in {data:{iconUrl}}.
func (s *Server) handleSpaceIconSet(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	org := resolveCreateOrg(w, r, s, "")
	if org == "" {
		return // response written
	}
	if _, serr := s.users.GetSpace(r.Context(), org, id); serr != nil {
		s.writeUserErr(w, serr, "space")
		return
	}
	body, rerr := io.ReadAll(http.MaxBytesReader(w, r.Body, spaceIconMaxUpload))
	if rerr != nil {
		s.writeJSON(w, http.StatusRequestEntityTooLarge, &ingest.APIError{Status: 413, Code: "icon-too-large",
			Message: "the icon upload exceeds 2 MiB", Guidance: "crop and downscale the image first (the picker does this automatically)"})
		return
	}
	url, err := s.setSpaceIcon(r.Context(), org, id, body, r.Header.Get("Content-Type"))
	if err != nil {
		if errors.Is(err, errSpaceIcon) {
			s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-icon", Message: err.Error(),
				Guidance: "upload a square svg or png image, at most 512px and 128 KiB"})
			return
		}
		s.writeSpaceErr(w, err)
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "space.icon.set", Target: "space:" + id,
		After: map[string]any{"iconUrl": url}, SourceIP: s.clientIP(r),
	})
	s.writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"iconUrl": url}})
}

// handleSpaceIconClear removes the icon (the letter fallback answers).
func (s *Server) handleSpaceIconClear(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	org := resolveCreateOrg(w, r, s, "")
	if org == "" {
		return
	}
	if _, serr := s.users.GetSpace(r.Context(), org, id); serr != nil {
		s.writeUserErr(w, serr, "space")
		return
	}
	ok, err := s.clearSpaceIcon(r.Context(), org, id)
	if err != nil {
		s.writeSpaceErr(w, err)
		return
	}
	if !ok {
		s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "space-not-found", Message: "no such space"})
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "space.icon.clear", Target: "space:" + id, SourceIP: s.clientIP(r),
	})
	w.WriteHeader(http.StatusNoContent)
}

// handleSpaceIconGet serves the icon bytes on the content plane: the
// space's members read their own icon, the mime laws + CSP pin + ETag
// follow the attachment plane, and the URL's ?v= makes long freshness
// safe.
func (s *Server) handleSpaceIconGet(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var org, hash, mime string
	err := s.db.Read.QueryRowContext(r.Context(), s.db.Rebind(
		`SELECT org_id, icon_hash, icon_mime FROM spaces WHERE id = ?`), id).Scan(&org, &hash, &mime)
	if err != nil || hash == "" {
		// byte-identical miss: unknown id, foreign org and iconless
		// space all answer the same 404 (no oracle)
		s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "not-found", Message: "no such icon"})
		return
	}
	if !s.spaceIconServedFor(r, org, id) {
		s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "not-found", Message: "no such icon"})
		return
	}
	rc, gerr := s.store.Get(r.Context(), spaceIconRef(org, hash))
	if gerr != nil {
		s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "not-found", Message: "no such icon"})
		return
	}
	defer func() { _ = rc.Close() }()
	w.Header().Set("Content-Type", mime)
	w.Header().Set("ETag", quoteETag(hash))
	w.Header().Set("Cache-Control", "private, max-age=86400")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Disposition", "inline")
	attachmentInlineCSP(w, mime) // the svg CSP pin (default-src 'none')
	if etagMatch(r.Header.Get("If-None-Match"), hash) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	if _, err := io.Copy(w, rc); err != nil {
		s.log.Error("serve space icon", "id", id, "err", err)
	}
}
