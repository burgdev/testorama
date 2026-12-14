//go:build ignore

// semgrep unit-test fixtures for the .semgrep/go.yml repo rules
// (openspec: add-security-gates SG-1). This file is NEVER compiled: the
// build tag plus the dot-directory keep every Go toolchain out; semgrep
// parses it syntactically only. The local stubs (ctx, netguardClient,
// the ldapNS surface) exist purely so standalone analyzers see a
// well-formed file - no real ldap module is involved. The marker comment
// sits on the line before an expected match; the ok-marker on a line
// before an explicit negative. Run: just _sec-semgrep.

package demo

import (
	"context"
	"crypto/tls"
	"database/sql"
	"fmt"
	"net/http"
	"strings"
)

func ctx() context.Context { return context.Background() }

func netguardClient() *http.Client { return &http.Client{} }

// ldapNS mimics the go-ldap API shapes the rules match against.
type ldapNS struct{ ScopeWholeSubtree int }

type ldapConn struct{}

func (ldapNS) EscapeFilter(s string) string { return s }

func (ldapNS) NewSearchRequest(base string, scope, deref, size, time int, typesOnly bool, filter string, attrs []string, ctrls any) any {
	return nil
}

func (ldapConn) SearchWithPaging(req any, n int) any { return nil }

var ldap = ldapNS{ScopeWholeSubtree: 1}

func sqlShapes(db *sql.DB, table string) {
	// pi-lens-ignore: field_identifier
	// ruleid: go-sql-string-concat
	db.Exec(fmt.Sprintf("SELECT * FROM %s WHERE id = %s", table, "1"))
	// ruleid: go-sql-string-concat
	db.Query("SELECT * FROM t WHERE name = " + table)
	// ruleid: go-sql-string-concat
	db.QueryRowContext(ctx(), strings.Join([]string{"SELECT * FROM ", table}, ""))
	// pi-lens-ignore: field_identifier
	// ruleid: go-sql-string-concat
	db.ExecContext(ctx(), fmt.Sprintf("DELETE FROM t WHERE id = %d", 1))
	// ok: go-sql-string-concat
	db.Exec("SELECT * FROM t WHERE id = $1", 1)
	// ok: go-sql-string-concat
	db.Query("SELECT count(*) FROM t")
}

func serverShapes(h http.Handler) {
	// ruleid: go-http-server-read-header-timeout
	_ = &http.Server{Handler: h}
	// ruleid: go-http-server-read-header-timeout
	_ = http.Server{Addr: ":8080", Handler: h}
	// ok: go-http-server-read-header-timeout
	_ = &http.Server{Handler: h, ReadHeaderTimeout: 10_000_000_000}
}

func cookieShapes(w http.ResponseWriter, secure bool) {
	// ruleid: go-http-cookie-flags
	http.SetCookie(w, &http.Cookie{Name: "s", Value: "v"})
	// ruleid: go-http-cookie-flags
	http.SetCookie(w, &http.Cookie{Name: "s", Value: "v", HttpOnly: true})
	// ok: go-http-cookie-flags
	http.SetCookie(w, &http.Cookie{Name: "s", Value: "v", HttpOnly: true, Secure: secure})
}

func tlsShapes() {
	// ruleid: go-insecure-skip-verify
	_ = &tls.Config{InsecureSkipVerify: true}
	// ok: go-insecure-skip-verify
	_ = &tls.Config{MinVersion: tls.VersionTLS12}
}

func outboundShapes(u string) {
	// ruleid: go-outbound-http-direct
	resp, _ := http.Get(u)
	_ = resp
	// ruleid: go-outbound-http-direct
	_, _ = http.Post(u, "application/json", nil)
	// ok: go-outbound-http-direct
	_, _ = netguardClient().Get(u)
}

func ldapShapes(c ldapConn, uid string) {
	// ruleid: go-ldap-filter-unescaped
	c.SearchWithPaging(ldap.NewSearchRequest("ou=people", ldap.ScopeWholeSubtree, 0, 0, 0, false, fmt.Sprintf("(uid=%s)", uid), nil, nil), 100)
	// ok: go-ldap-filter-unescaped
	c.SearchWithPaging(ldap.NewSearchRequest("ou=people", ldap.ScopeWholeSubtree, 0, 0, 0, false, fmt.Sprintf("(uid=%s)", ldap.EscapeFilter(uid)), nil, nil), 100)
}
