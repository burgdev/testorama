#!/usr/bin/env node
/**
 * idp-stub.mjs — the loopback OIDC issuer for the browser journey
 * (openspec fix-report-viewer-session-cookie, design §1/§6): the tree's
 * Go-test idpStub (internal/server/it_oidc_test.go) is the lane's
 * oracle shape (discovery, authorize, PKCE S256, token, userinfo); this
 * is its BROWSER half — the same endpoints, but the authorize step
 * auto-authenticates the one user the journey maps (the provider's
 * "user signed in" stand-in), so a real Chromium can walk the REAL
 * round trip: /login → the server's 302 into the flow → this issuer →
 * the callback → the __Host-session cookie → /login?sso=ok.
 *
 * Usage: node idp-stub.mjs <port>   (default 9222; the journey recipe
 * boots it on the lane's port band)
 */
import { createServer } from 'node:http'
import { createHash } from 'node:crypto'

const port = Number(process.argv[2] ?? 9222)
const issuer = `http://127.0.0.1:${port}`

/** the one user this issuer authenticates: alice@example.com, mapped
 *  onto a local account by the server under test (the journey seeds
 *  that account and its project role) */
const USER = { sub: 'idp-sub-alice', email: 'alice@example.com', email_verified: true }

/** code → { challenge, redirectUri } (the OAuth law: the token
 *  request's redirect_uri equals the authorize request's) */
const codes = new Map()
let seq = 0

const json = (res, status, body) => {
  res.writeHead(status, { 'content-type': 'application/json' })
  res.end(JSON.stringify(body))
}

createServer((req, res) => {
  const u = new URL(req.url, issuer)
  if (u.pathname === '/.well-known/openid-configuration') {
    return json(res, 200, {
      issuer,
      authorization_endpoint: `${issuer}/authorize`,
      token_endpoint: `${issuer}/token`,
      userinfo_endpoint: `${issuer}/userinfo`,
    })
  }
  if (u.pathname === '/authorize' && req.method === 'GET') {
    const state = u.searchParams.get('state')
    const redirect = u.searchParams.get('redirect_uri')
    const challenge = u.searchParams.get('code_challenge')
    if (!state || !redirect || !challenge) {
      return json(res, 400, { error: 'invalid_request' })
    }
    const code = `idp-code-${(++seq).toString(16).padStart(4, '0')}`
    codes.set(code, { challenge, redirectUri: redirect })
    const cb = new URL(redirect)
    cb.searchParams.set('code', code)
    cb.searchParams.set('state', state)
    res.writeHead(302, { location: cb.toString() })
    return res.end()
  }
  if (u.pathname === '/token' && req.method === 'POST') {
    let body = ''
    req.on('data', (c) => { body += c })
    return req.on('end', () => {
      const form = new URLSearchParams(body)
      const code = form.get('code')
      const verifier = form.get('code_verifier')
      const rec = codes.get(code)
      const want = createHash('sha256').update(verifier ?? '').digest('base64url')
      if (!rec || rec.challenge !== want || form.get('redirect_uri') !== rec.redirectUri) {
        return json(res, 400, { error: 'invalid_grant' })
      }
      if (form.get('client_id') === '' || form.get('grant_type') !== 'authorization_code') {
        return json(res, 400, { error: 'invalid_request' })
      }
      codes.delete(code)
      return json(res, 200, { access_token: code })
    })
  }
  if (u.pathname === '/userinfo' && req.method === 'GET') {
    const tok = (req.headers.authorization ?? '').replace(/^Bearer /, '')
    if (!tok) return json(res, 401, { error: 'invalid_token' })
    return json(res, 200, {
      sub: USER.sub, email: USER.email, email_verified: USER.email_verified,
      preferred_username: USER.email, name: USER.email,
    })
  }
  return json(res, 404, { error: 'not_found' })
}).listen(port, '127.0.0.1', () => {
  console.log(`idp-stub: ${issuer} (user ${USER.email})`)
})
