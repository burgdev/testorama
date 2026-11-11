# TLS and reverse proxies

The recommended deployment puts a reverse proxy in front of Testorama:
the proxy terminates TLS, and Testorama serves plain HTTP on loopback or
a private network behind it. This page covers both directions — the
proxy path (Caddy, nginx) and the built-in static-cert listener for
proxy-less or airgapped boxes — plus the **three deployment shapes**
you can put behind that proxy (single origin, UI/API split, and the
user-content domain for hosted instances).

## Set `base_url`

Whatever terminates TLS, set the externally visible URL so links,
webhooks and the UI agree on it:

```toml
[server]
base_url = "https://testorama.example"
```

Env spelling: `TESTORAMA_BASE_URL=https://testorama.example`.

## The three shapes behind the proxy

**Single origin (the default and the recommendation).** One vhost
proxies everything — UI, `/api`, `/testruns` report mounts, `/files`.
Browser sessions ride the host-only `__Host-session` cookie with no
CORS anywhere. This is the whole config:

```caddyfile
testorama.example {
    reverse_proxy 127.0.0.1:8080
}
```

**UI/API split (same site, different hosts).** The SPA is served from
its own host; the API host runs Testorama. Set
`TESTORAMA_UI_ORIGINS=https://ui.example.test` on the server — it
answers the credentialed CORS and the cookie-write Origin check itself
(no CORS block at the proxy, and one must not be added back: a proxy
blanket-echoing origins re-opens what the Origin check closes). The
cookie stays host-only on the API host; the SPA's fetches send it
cross-origin under the server's exact-origin CORS. Cross-**site**
splits (different registrable domains) need opt-in bearer mode or a
BFF — see [Serve the web UI separately](static-ui.md#deployment-modes-for-browser-auth)
for the trade-offs.

**User-content domain (hosted/SaaS).** A second vhost for
`usercontent.example.com` proxying to the **same** Testorama process:

```caddyfile
testorama.example, usercontent.example.com {
    reverse_proxy 127.0.0.1:8080
}
```

The server recognizes the content host by its `Host` header and serves
only signed, short-lived content URLs there (no cookie, no API) — the
`raw.githubusercontent.com` model for HTML/SVG attachments and raw
report files. Configure it with `[server] user_content_domain =
"usercontent.example.com"` and read the full contract in
[Serve the web UI separately](static-ui.md#serve-user-content-from-a-separate-domain-saas).
It must be a separate **registrable** domain (validated at boot
against `base_url` and `org_host_suffix`) — same-site placement would
defeat the point.

## Caddy (recommended)

Caddy provisions and renews certificates on its own — the whole proxy is
three lines:

```caddyfile
testorama.example {
    reverse_proxy 127.0.0.1:8080
}
```

That's it: auto-HTTPS, HTTP→HTTPS redirect, and SSE-safe streaming by
default.

## nginx

nginx needs explicit help for server-sent events (the live stream) —
turn response buffering off and raise the read timeout, or the SSE
connection stalls after 60s:

```nginx
server {
    listen 443 ssl;
    server_name testorama.example;

    ssl_certificate     /etc/letsencrypt/live/testorama.example/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/testorama.example/privkey.pem;

    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_http_version 1.1;
        proxy_set_header Host              $host;
        proxy_set_header X-Forwarded-For   $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;

        # SSE: stream frames as they arrive, hold the stream open
        proxy_buffering off;
        proxy_cache off;
        proxy_read_timeout 1h;
    }
}

server {
    listen 80;
    server_name testorama.example;
    return 301 https://$host$request_uri;
}
```

## Trust the proxy for client IPs (`trusted_proxies`)

By default Testorama **ignores `X-Forwarded-For`** — the header is
client-spoofable, so the peer address is the only honest signal. The
cost behind a proxy: the pre-auth rate limiter and the audit log see the
*proxy's* IP, so one abusive client 429s everyone behind the proxy.

Once the proxy network is listed, requests whose **direct peer** matches
a trusted CIDR resolve their forwarded chain right-to-left (first
untrusted hop = the client); everyone else keeps the peer IP exactly as
before — a spoofed header from a direct client changes nothing:

```toml
[server]
addr            = "127.0.0.1:8080"    # behind the proxy: loopback is enough
trusted_proxies = ["127.0.0.1/8"]     # where the proxy actually connects from
```

Env spelling: `TESTORAMA_TRUSTED_PROXIES=10.0.0.0/8,192.168.1.5`
(comma-separated). Bare IPs are accepted and treated as single-host
CIDRs; a malformed entry is a startup error, not a skip.

!!! warning "Keep the list tight"
    Listing a range wider than your proxy network lets any host in it
    spoof client IPs in rate-limit buckets and audit rows. A `/8` or
    `/16` that covers exactly the docker bridge / k8s pod network the
    proxy dials from is the norm.

## Serving TLS directly (no proxy)

For a single box, an appliance, or an airgapped lab where no proxy is
wanted, Testorama can terminate TLS itself with static certificate
files — no ACME, no renewal logic (that complexity is exactly what a
proxy buys you):

```toml
[server]
addr = "0.0.0.0:8443"

[server.tls]
cert_file = "/etc/testorama/cert.pem"
key_file  = "/etc/testorama/key.pem"

[auth]
mode = "keys"                # non-loopback bind needs real auth… (env: TESTORAMA_AUTH)
```

The auth mode lives in its own `[auth]` table (`mode = "keys"`), not
under `[server]` — the config loader rejects unknown keys at boot, so
`auth = "keys"` inside `[server]` fails startup instead of silently
ignoring the mode.

Env spelling: `TESTORAMA_TLS_CERT_FILE` / `TESTORAMA_TLS_KEY_FILE`. Both
must be set together — a cert without a key (or vice versa) fails
startup. The boot banner shows the full `https://…` URL. Certificates
are loaded once at boot; renewals restart the process (or run behind
the reload window your orchestrator provides).

One protocol note: this listener serves **HTTP/1.1 only**. The
stdlib listener is wired without ALPN, so `h2` is never negotiated —
which is fine for the UI and the SSE live stream (SSE is plain
HTTP/1.1, and proxies streaming it work exactly the same). Want
http/2 multiplexing or HTTP/3? Terminate TLS with the proxy instead.

Mint a self-signed pair for a lab with:

```console
$ openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:P-256 \
    -keyout key.pem -out cert.pem -days 365 -nodes -subj "/CN=testorama.local"
```

### Optional HTTP→HTTPS redirect

`server.tls.redirect_http = true` (env `TESTORAMA_TLS_REDIRECT_HTTP=1`)
opens an extra plain listener on **:80** that 308-redirects every
request to the https URL. It defaults to **false** because proxied
deployments don't want it — your proxy owns port 80. Binding :80
requires the usual privileges (Linux: `CAP_NET_BIND_SERVICE`).

### No auth at all? (`insecure_bind`)

A non-loopback bind with `mode = "none"` (auth mode none) is refused
at boot unless you explicitly opt in — see
[Configure with testorama.toml](configuration.md) (`insecure_bind`) for
the knob and its trade-offs. Prefer `mode = "keys"` whenever the server
is reachable by anything you don't fully control.
