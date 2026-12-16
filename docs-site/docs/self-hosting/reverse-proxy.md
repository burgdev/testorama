# Reverse proxies

The recommended deployment: a proxy (Caddy, nginx, Traefik) terminates
TLS and enforces access; Testorama serves plain HTTP on loopback or a
private network behind it. Whatever terminates TLS, set the
externally visible URL so links, webhooks and the UI agree on it:

```toml
[server]
base_url = "https://testorama.example"   # env TESTORAMA_BASE_URL
```

## Single origin (the recommendation)

One vhost proxies everything: UI, `/api`, report mounts, `/files`.
Browser sessions ride the host-only `__Host-session` cookie with no
CORS anywhere. The whole Caddy config (auto-HTTPS, HTTP redirect,
SSE-safe streaming included):

```caddyfile
testorama.example {
    reverse_proxy 127.0.0.1:8080
}
```

nginx needs explicit help for the live event stream; turn buffering
off and raise the read timeout, or SSE stalls after 60 s:

```nginx
location / {
    proxy_pass http://127.0.0.1:8080;
    proxy_http_version 1.1;
    proxy_set_header Host              $host;
    proxy_set_header X-Forwarded-For   $proxy_add_x_forwarded_for;
    proxy_set_header X-Forwarded-Proto $scheme;
    proxy_buffering off;          # SSE: stream frames as they arrive
    proxy_read_timeout 1h;        # and hold the stream open
}
```

## Trust the proxy for client IPs

By default Testorama **ignores `X-Forwarded-For`**: the header is
client-spoofable. The cost behind a proxy: the rate limiter and audit
log see the proxy's IP, so one abusive client 429s everyone. List the
proxy network and requests whose direct peer matches resolve the
forwarded chain right-to-left; everyone else keeps the peer IP:

```toml
[server]
addr            = "127.0.0.1:8080"    # behind the proxy: loopback is enough
trusted_proxies = ["127.0.0.1/8"]     # where the proxy actually connects from
```

Keep the list tight: a wider range lets any host in it spoof client
IPs in rate-limit buckets and audit rows.

## Serving TLS directly (no proxy)

For a single box, an appliance, or an airgapped lab: static
certificate files, no ACME, no renewal logic:

```toml
[server]
addr = "0.0.0.0:8443"

[server.tls]
cert_file = "/etc/testorama/cert.pem"   # env TESTORAMA_TLS_CERT_FILE
key_file  = "/etc/testorama/key.pem"    # env TESTORAMA_TLS_KEY_FILE
redirect_http = false                   # true adds a :80 → https 308 listener

[auth]
mode = "keys"    # non-loopback bind needs real auth
```

Both must be set together; the listener serves HTTP/1.1 only (fine
for the UI and SSE). A self-signed pair for a lab:

```console
$ openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:prime256v1 \
    -keyout key.pem -out cert.pem -days 365 -nodes -subj "/CN=testorama.local" \
    -addext "subjectAltName=DNS:testorama.local"
```

The `subjectAltName` is not optional: the image's health check and every
current browser read the certificate's DNS names and IP addresses alone,
and refuse one that carries only its common name (the check names the
cause and exits 1 — the container reads `(unhealthy)`). `prime256v1` is
a curve name OpenSSL knows; it rejects `P256`.

## Serving the web UI separately

The UI ships embedded in the binary (the recommendation). The opt-in
path is the `testorama-ui` image (nginx serving the built SPA,
configured at container start, no rebuild), in two variants:

| Variant | Origins | Config |
| --- | --- | --- |
| `proxy` | one: nginx serves the SPA and proxies the server endpoints | `TESTORAMA_UI_UPSTREAM` only |
| `static` | two: UI host and API host differ | `TESTORAMA_API_URL` on the UI |

The proxy variant's UI service (working setups for both variants in
`examples/config/ui-proxy/` and `examples/config/ui-split/`):

```yaml
--8<-- "examples/config/ui-proxy/docker-compose.yml:ui"
```

The image runs unprivileged — nginx's own unprivileged build, uid 101
from the entrypoint script to the workers — and listens on container
port **8080**; the examples publish it on host port 8090
(`8090:8080`). Map any host port you like: nothing in the image needs
root or a privileged port.

Browser auth follows from where the SPA is served:

| Mode | Setup | What happens |
| --- | --- | --- |
| Same origin (default) | embedded server, or the `proxy` variant | the cookie just works; no CORS |
| Same site, two hosts | `TESTORAMA_UI_ORIGINS=https://ui.example.test` on the server | the server answers credentialed CORS for exactly that origin; no proxy CORS block (one must not be added back) |
| Cross site | `TESTORAMA_BEARER_MODE=1` + the origin list | login returns the token in the body; the SPA keeps it in memory only (a reload means logging in again) |

Cross-site without the opt-in fails with a clear error (`403
origin-not-allowed` naming both fixes). The BFF alternative: serve
the SPA and proxy `/api` from one origin (the `proxy` variant, or
any path-routing proxy).

Hosted multi-tenant instances can additionally keep user-content
bytes off the app's site with `server.user_content_domain`: a
separate registrable domain serving only signed, short-lived content
URLs (the `raw.githubusercontent.com` model). It must share no
registrable domain with `base_url` or the org suffix (validation
refuses a same-site placement at boot).
