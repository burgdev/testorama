# storage Specification (delta) — S3 credential construction (env-key default, ambient opt-in)

## ADDED Requirements

### Requirement: S3 credentials resolve from env keys by default; the ambient chain is explicit opt-in

The s3 backend SHALL construct its client directly from static env
credentials — `AWS_ACCESS_KEY_ID` + `AWS_SECRET_ACCESS_KEY` (plus
`AWS_SESSION_TOKEN` when present) — with the region resolved in order
`?region=` on the storage URL, then `AWS_REGION`, then
`AWS_DEFAULT_REGION`. The AWS SDK's ambient discovery chain (shared
config/credentials files, IMDS instance profiles, web identity, ECS
container credentials, SDK env endpoint/CA discovery) SHALL be available
only behind `?ambient=1` on the storage URL, and SHALL NOT be linked
into the serverless flavor's dependency closure (openspec
reduce-srv-binary: the chain is ~2.4 MB of the flavor's binary).

#### Scenario: Env-key deployment boots unchanged

- **WHEN** the storage URL is `s3://bucket/prefix?region=eu-west-1` and
  `AWS_ACCESS_KEY_ID`/`AWS_SECRET_ACCESS_KEY` are set in the process env
- **THEN** the backend opens with those credentials and that region, and
  every operation (put/get/head/delete/list, multipart above 8 MB)
  behaves as before

#### Scenario: Missing credentials fail closed at open, never silently

- **WHEN** the default lane finds no env keys (or no region from any of
  the three sources)
- **THEN** `storage.Open` returns an error at boot naming the fixes —
  the env keys (and `?region=`/`AWS_REGION` for region), or
  `?ambient=1` for the full chain — and the server never starts into a
  state that would 403 on first write

#### Scenario: Ambient chain is opt-in and flavor-honest

- **WHEN** the storage URL carries `ambient=1`
- **THEN** the full SDK chain resolves credentials exactly as the
  pre-change default did (shared files, IMDS, container creds included),
  provided the build carries the chain (the full `testorama` binary);
  a build without it (the serverless flavor) refuses at open with an
  error naming env keys as the supported path — the chain is not
  silently half-present

#### Scenario: The serverless flavor's closure stays free of the chain

- **WHEN** the srv flavor is built or its closure guard runs
- **THEN** none of `aws-sdk-go-v2/config`, `feature/ec2/imds`,
  `service/sts`, `service/sso`, `service/ssooidc`, `service/signin`
  appears in the dependency closure (pinned by srv_test.go's closure
  guard and the justfile `_build-srv` dep gate)
