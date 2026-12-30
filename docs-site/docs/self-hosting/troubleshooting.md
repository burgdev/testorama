# Troubleshooting

Symptom → fix, grouped by where it hurts. When in doubt:
`curl /readyz`, `testorama doctor`, and the boot banner
(`db=… storage=… auth=…`) answer most "what is this box doing"
questions.

## Boot

| Symptom | Fix |
| --- | --- |
| `db: migrate up: failed … unable to open database file (14)` | Volume permissions, not corruption: named volumes are root-owned and the server runs as uid 65532. `docker run --rm -v testorama-data:/data alpine:3 chown -R 65532:65532 /data` once. |
| Boot refuses: `auth=none on non-loopback bind` | Enable auth (`TESTORAMA_AUTH=keys` or `single-admin`), keep the bind loopback behind a proxy, or opt in explicitly with `TESTORAMA_AUTH_INSECURE_BIND=1` for trusted networks. |
| `unknown key "sever"` (with a nearest-match suggestion) | The config loader rejects typos at boot instead of dropping them: fix the key. |
| `auth.admin_token is a secret` (startup error) | Secrets never live in the config file: move it to env (`TESTORAMA_ADMIN_TOKEN`). |
| Migration failed at boot | The server aborted and kept the old schema; restart with the previous image. See [Upgrade](upgrade.md). |
| Old attachments answer `503 storage-cold-unavailable`, the boot logged `storage: rows say cold …`, and the server log carries `storage: the cold storage is away …` (at most one line a minute) while reads fail | The cold root is unset, unmounted or wrong. **Nothing is lost and nothing is flagged missing.** Mount the disk, fix the bucket or set `storage.cold_url` (`TESTORAMA_STORAGE_COLD`) again, and the reads work. To retire the root on purpose, follow [Leaving the tier](database-storage.md#leaving-the-tier). |
| Serverless boot: `sqlite:// refused` | The srv flavor is Postgres-only. See [Serverless](serverless.md). |

## Ingest

| Symptom | Fix |
| --- | --- |
| Uploads answer `507 disk-full` | The storage volume hit `TESTORAMA_DISK_CAP`. Free space (per-testrun storage delete, retention sweep) or raise the cap. See [Monitoring](monitoring.md). |
| `413 body-too-large` / `file-too-large` / `too-many-parts` / `zip-bomb` | The upload caps: `TESTORAMA_MAX_BODY`, `MAX_FILE`, `MAX_PARTS`, `ZIP_FACTOR`. Big video/trace attachments are the usual reason to raise the first two. |
| `404 project-not-found` on upload | `TESTORAMA_AUTO_CREATE_PROJECTS=false` is on: create the project explicitly (admin API or the UI's New project). |
| `409 testrun-closed` | The run is closed; late batches are rejected and quarantined. Send results as a new test run (new external ref). |
| Uploads answer `429 storage-slow` (+ `Retry-After`) | The object storage is slow or saturated: the batch was refused before anything was written (mid-batch, with a message saying whether the results were indexed) — never a `500`. The CLI waits the `Retry-After` and sends smaller batches; any other uploader re-sends the same batch after the header (ingest is idempotent). Raise `[storage] max_inflight` / `inflight_wait` for a store that can take more, or fix the store; watch `testorama_storage_backpressure_total{stage}` and `testorama_storage_s3_request_duration_seconds`. See [Slow storage](database-storage.md#slow-storage). |
| Files show `quarantined` in the batch receipt | Read the `detail`: unparsable files are parked under the run's `quarantine/` prefix, never silently dropped. See [Monitoring](monitoring.md). |
| A CI fleet shares one IP and trips 429s | The pre-auth per-IP cap (600/min); raise `TESTORAMA_IP_RATE_PER_MIN` for local load. |

## Login and auth

| Symptom | Fix |
| --- | --- |
| Login always answers the same 401 | By design: unknown login, wrong password, disabled account, and no-membership are indistinguishable (no user oracle). Check membership is active and the password is set. |
| Login 429s | Per-IP login cap (10/min). On multi-replica deployments the bucket is per instance; it is a flood guard, not a lockout policy. |
| SSO button missing | OIDC is off: `TESTORAMA_OIDC_ISSUER_URL` and `TESTORAMA_OIDC_CLIENT_ID` are a both-or-neither pair; restart after setting. |
| SSO login fails on first try | The bootstrap requires a **verified** email matching an existing account — or, with `TESTORAMA_OIDC_AUTO_CREATE_USERS=true`, no account carrying it. Check the redirect URI is exactly `…/api/v1/auth/oidc/callback` and that the app allows your http redirect (Zitadel: Development Mode). The `no-account` page also answers a disabled account, a duplicate email, a login that cannot be derived (a one-character username, a plus-addressed email) or is taken, an empty install (create the first user through the admin API first), and a missing `TESTORAMA_OIDC_REQUIRE_CLAIM` group; the server log names which. |
| A PAT stops working mid-script | Every request re-validates: a demotion, disable, or delete narrows or revokes it immediately. Mint-scopes can never exceed the minter's own. |

## Proxy, UI, browsers

| Symptom | Fix |
| --- | --- |
| Login seems to work, then you are logged out | Cross-origin split without opt-in: set `TESTORAMA_UI_ORIGINS` (same-site split) or add `TESTORAMA_BEARER_MODE=1` (cross-site). The 403 names both fixes. |
| The live view freezes behind nginx after ~60 s | SSE needs `proxy_buffering off` and a long `proxy_read_timeout`. See [Reverse proxies](reverse-proxy.md). |
| Sessions never stick on plain http | The `__Host-` session cookie is `Secure` unconditionally; terminate TLS at a proxy or the server. |
| Everyone behind the proxy shares one rate bucket | List the proxy network in `server.trusted_proxies` so client IPs resolve from `X-Forwarded-For` for trusted peers only. |
| Redirect loop at the proxy edge | Stale org/project slugs on unclean paths answer a 301 to the normalized remainder; check the proxy does not re-dirty paths. |
| `migrations-behind-binary` on `/readyz` | A replica booted without migrating and the database is behind: run the migrate Job / `testorama migrate`. See [Upgrade](upgrade.md#controlled-migrations-fleets). |

## Still stuck?

- The API's error envelopes carry a `guidance` field naming the fix,
  read it before guessing.
- `testorama doctor` reports the loaded config file, schema drift,
  and storage posture in one pass.
- The admin audit log answers "who changed what" for every mutation.
