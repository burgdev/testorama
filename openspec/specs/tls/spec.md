# tls Specification

## Purpose
TBD - created by archiving change add-tls. Update Purpose after archive.
## Requirements
### Requirement: Trusted-proxy client resolution and optional TLS
The server SHALL resolve client IPs from X-Forwarded-For only when the direct
peer matches the configured trusted-proxies list, and SHALL optionally serve
TLS directly from configured cert/key files.

#### Scenario: Rate limiting behind a proxy
- **WHEN** trusted_proxies contains the proxy CIDR and two clients hit the API
- **THEN** each gets an independent rate-limit bucket from their forwarded IP

#### Scenario: Untrusted forwarded header
- **WHEN** a direct (non-proxy) client sends a spoofed X-Forwarded-For
- **THEN** the peer IP is used, as today

