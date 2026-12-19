# auth-tenancy Specification (delta)

## MODIFIED Requirements

### Requirement: The mint answer carries the token under data
Both mint routes SHALL answer 201 with the new key's record under `data`
and the plaintext token inside it as `data.token` — `POST /api/v1/admin/keys`
and `POST /api/v1/me/tokens` alike; the top-level `token` field SHALL carry
the same value and stay in this release for older clients. Both fields SHALL
be equal and non-empty and SHALL appear in the mint answer only: the key
record type SHALL NOT gain a token field, so the key list, the key read,
the token list and the audit rows SHALL carry no key named `token` at any
depth. THE RECORD UNDER `data` SHALL BE THE RECORD THE KEY READ
ANSWERS, on every field, `prefix` included: the prefix is the plaintext
token's own first characters, the display hint, and never more of the
token. The top-level `token` is deprecated by the same change and SHALL be
removed in the first release cut on or after 2027-02-15, by its own change
under the API's compatibility law (in alpha a breaking change lands in
every version under review; from the first customer it cuts a dated
version). The OpenAPI artifact SHALL document the created-key schema as the
key view record plus `token` under `data`, the top-level `token` marked
deprecated with its removal date, and both mint routes' descriptions naming
`data.token`; the committed artifact and its dated docs copy SHALL be recut
together. The pages that document the mints SHALL show both fields in the
mint example and name `data.token` as the one to read.

#### Scenario: The admin mint answers the token under data
- **WHEN** an admin mints a key through `POST /api/v1/admin/keys`
- **THEN** the 201 answer carries `data.token` and the top-level `token`,
  the same non-empty `tor_` value, and `data` without `token` equals the
  record the key read answers for `data.id` on every field, `prefix`
  included; with `data.token` not written, written with another value, or
  the top-level `token` removed, the pin fails

#### Scenario: The minted record carries its prefix
- **WHEN** a key is minted through either route
- **THEN** `data.prefix` is the plaintext token's own first characters
  (`tor_` and two), the value the key read answers for that key; with
  the record's `prefix` left empty, another value than the row's, or
  more of the token than the hint, the pin fails

#### Scenario: The personal token mint answers the same shape
- **WHEN** a login user mints a personal token through `POST /api/v1/me/tokens`
- **THEN** the 201 answer carries `data.token` equal to the top-level
  `token`; a personal token route left on the old shape fails the pin

#### Scenario: The token is shown exactly once
- **WHEN** the key list, the key read, the token list and the audit rows of
  the mint are read after either mint
- **THEN** no answer carries a key named `token` at any depth; a token
  field placed on the record itself, so that the list or the read carries
  it, fails the pin

#### Scenario: The artifact documents both fields
- **WHEN** the OpenAPI artifact is read after the change
- **THEN** the created-key schema documents `data` as the key view record
  plus `token`, the top-level `token` carries `deprecated: true` and its
  removal date in its description, and both mint routes' descriptions name
  `data.token`; the committed artifact and its dated docs copy are
  byte-identical after the recut and the diff is the change's own lines;
  an artifact not recut, or recut without `data.token`, fails the pin

#### Scenario: The docs name the field to read
- **WHEN** a reader opens the key-mint guide or the API page's credential
  section
- **THEN** the mint example shows the token under `data` and at the top
  level with one value, and the sentence names `data.token` as the one to
  read and the removal date of the other
