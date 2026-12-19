# config Specification (delta)

## ADDED Requirements

### Requirement: OIDC just-in-time provisioning keys
The loader SHALL carry six `auth` keys, each with a file spelling, an environment spelling and a default, validated on the merged (file + env) view at boot so that a malformed value fails the boot naming its key — never a sign-in:

| file key (under `[auth]`) | environment | default | shape |
| --- | --- | --- | --- |
| `oidc_auto_create_users` | `TESTORAMA_OIDC_AUTO_CREATE_USERS` | `false` | a boolean |
| `oidc_roles_claim` | `TESTORAMA_OIDC_ROLES_CLAIM` | *(off)* | 1–128 characters of letters, digits, `_ - . : /` |
| `oidc_org_role_map` | `TESTORAMA_OIDC_ORG_ROLE_MAP` | *(off)* | comma-separated `pattern=role` entries |
| `oidc_default_role` | `TESTORAMA_OIDC_DEFAULT_ROLE` | `viewer` | one of the five org roles |
| `oidc_require_claim` | `TESTORAMA_OIDC_REQUIRE_CLAIM` | *(off)* | one claim value, 1–256 characters, no glob |
| `oidc_takeover_existing` | `TESTORAMA_OIDC_TAKEOVER_EXISTING` | `false` | a boolean |

Every one of the six SHALL require the single sign-on pair (`auth.oidc_issuer_url` + `auth.oidc_client_id`): a provisioning key with the door off refuses the boot. The map SHALL require its claim, the required-claim value SHALL require it too, and the take-over flag SHALL require the map. A map entry SHALL be `pattern=role` with the role one of `owner`, `admin`, `maintainer`, `developer` or `viewer`; the pattern 1–256 characters without `,` or `=` (the whitespace around an entry and around its `=` trimmed; `*` and `?` are globs); an entry without `=`, an unknown role, an empty entry (a trailing comma is one) or a pattern written twice SHALL fail the boot naming the key and the offending entry. The generated schema SHALL advertise every key with its default and its enum where one exists, and the schema minor SHALL move from 7 to 8. `config export` SHALL name the keys per surface: the TOML and JSON exports print the two flags and the default role with their defaults under a configured pair (as `oidc_allow_missing_email_verified` does) and the claim, the map and the required value only when set, and a commented block naming the keys when the pair is off; the env export prints every key always, unset included; the import preview (`DiffSummary`) carries one comparison line per key, so an import that turns the map on shows its line. The environment SHALL overlay the file as for every key.

#### Scenario: A malformed map fails at boot
- **WHEN** the map holds an entry without `=` (`platform-admin,team-dev=developer`), an unknown role (`team-dev=superuser`), an empty entry or a trailing comma (`a=viewer,b=viewer,`) or one pattern twice (`team-*=viewer,team-*=developer`)
- **THEN** the boot fails naming `TESTORAMA_OIDC_ORG_ROLE_MAP` (or `auth.oidc_org_role_map`) and the offending entry, and no server starts

#### Scenario: The keys need each other and the door
- **WHEN** the map is set without `oidc_roles_claim`, the required claim without it, the take-over flag without the map, a claim name holding a space, a default role outside the five, or any of the six keys while issuer and client id are unset
- **THEN** the boot fails naming the key and what it needs — never a sign-in

#### Scenario: The defaults keep today's law
- **WHEN** the server boots with none of the six keys set
- **THEN** the single sign-on callback behaves as before this change, the schema's golden files carry the six keys with their defaults under `schema_version` `1.8.0`, and `config export` prints none of the three optional keys (the claim, the map, the required value) and the three defaults (the two flags and the default role) only under a configured issuer

#### Scenario: The import preview names the keys
- **WHEN** a config import turns the role map on
- **THEN** the preview's diff carries the `auth.oidc_org_role_map` line naming the map

#### Scenario: The environment overlays the file
- **WHEN** `testorama.toml` sets `oidc_default_role = "developer"` and the environment carries `TESTORAMA_OIDC_DEFAULT_ROLE=viewer`
- **THEN** the merged value is `viewer`, validated once on the merged view
