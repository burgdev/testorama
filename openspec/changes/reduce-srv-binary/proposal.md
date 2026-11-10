# Reduce the testo-server binary

## Why (owner ask, verbatim, 2026-11-10)

"Why is testo-server still >40MB. Can it be reduced?"

The flavor lands at 43.38 MiB stripped. The weight is the keep-list:
18 aws-sdk-go-v2 modules (the config package's ambient discovery
pulls imds + the S3 transfer manager + endpoints machinery beyond the
S3 service itself), pgx, otel, tusd, MCP.

## What changes

Measure-first candidates: (1) direct S3 client construction (static/
env credentials, explicit region/endpoint - sheds the ambient
machinery; documented credential sources keep working); (2) UPX as an
opt-in variant recipe if the startup budget holds; (3) exclusion-tag
arithmetic reported, not implemented.

## Verification

The size line prints per candidate; the closure guard + startup
budget hold; the storage tests green.
