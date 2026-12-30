# Design: effective-version-label

Basis: `fix-version-label-scope-view` and its review (option B; "Option A replaces the line");
`web-ui-settings`, "Four settings planes with stated-source resolution" and "The version label's
form states a global value it cannot read"; STYLEGUIDE's inheritable row (`InheritableSetting`);
`fix-late-answers-and-order` and its standing rule (W5, read past this base).
Allure parity (hard rule 6): the vendored report has no settings; nothing to match.
Read on `main` `f09a18f2`.

## The state today

| Fact | Where |
|---|---|
| The label in force: the project's row, else the instance row, else off | `caseVersionLabelTx` |
| It is applied when a manual revision is written: the revision's tag | `captureRevisionTagTx` |
| The instance row is read by `settings:read` on the instance plane only | `handleSettingsList`, `adminResources`, `instancePlaneGate` |
| The effective read asks `project-settings:read` in the project | the route table in `internal/auth` |
| `read:*` covers `project-settings:read` and never `settings:read` | `adminResources` |
| The effective read resolves `overlappingKeys` over user, project, space, org, default | `EffectiveSettings` |
| No code under `web/src` calls the effective read | searched |

Two facts shape the format:

- **The label has its own ladder.** It never asks the user, space or org plane. Each of them can
  still hold a row of that name: a user's preferences and a space's settings are open stores that
  accept `cases.version_label`.
- **The instance row is untrusted text.** `PUT /api/v1/settings` checks no shape for this name, and
  its caller may flag the row secret. A secret row is write-only everywhere (`SettingView`), yet
  `caseVersionLabelTx` applies it.

## The format

**F1. One new top-level field beside `data`:**

```json
{
  "data": [ {"key": "theme", "value": "dark", "source": "user"} ],
  "caseVersionLabel": {"value": "label:version", "source": "global"}
}
```

| `source` | `value` | Meaning |
|---|---|---|
| `project` | `label:<kind>`, `property:<key>` | the project's own key |
| `project` | `""` | the project turned the label off, or stores a text that is no key (S5) |
| `global` | `label:<kind>`, `property:<key>` | the instance's key, inherited |
| `global` | `""` | an instance row stands and means off (empty, or no valid key), flagged or not |
| `global` | `null` | an instance row stands, parses to a key and is flagged secret: it applies, its text is not stated |
| `default` | `""` | no row on either plane: off |

The field is always present, with exactly these two members.

**F2. Why a field, not a seventh entry of `data`.** `data` is one ladder's answer: every entry is
resolved over the five planes and its source is one of `user`, `project`, `space`, `org`,
`default`. The label asks two planes, and its `global` is a word `data` never emits. A client that
walks the list, counts it or maps the source to a closed set would meet a key and a word it does
not know; a client that reads `data` does not see a new sibling. The price: a reader looking for
every effective setting reads two places. The reference says so.

**F3. Why this name.** `caseVersionLabel` is the wire's camelCase of the setting's own name
(`cases.version_label`) and of its heading ("Case version label").

**F4. The word is `global`,** as the settings shell and the row's own text say it. The instance
plane has no other name on this surface. The reference's description of the field says which
plane it is: the instance's row, the plane the detection policy's read names `instance` and the
web already maps to `global`.

**F5. The reference is put right where it describes this response.** The schema says a list
entry's source is "user | project | global | default", and the route's description names the same
four planes. The server answers `space` and `org` and never `global`. Both texts are corrected in
this change, because the new field's `global` would otherwise read as the list's. Words only.
The requirement's own ladder and ungrouped sentences, its resolution and ungrouped
scenarios, and the guide's ladder sentence, say `global` for that tier as well and are
corrected in the same breath.

## The server

**S1. One resolver, two callers.** The answer comes from the function that tags the revisions:
`caseVersionLabelTx` also gives the plane that answered and whether the row is secret, and both
the revision's tag and the read use it. A second walk written for the read would drift, and the
read would then state a label the server does not apply.

**S2. The key never joins `overlappingKeys`.** A reader's own preference, or a space's row, would
answer for it while the revisions ignore both.

**S3. The value is the parsed key, never the stored text.** The read states
`CaseVersionKey.String()` or `""`. An instance row that does not parse reads as off, as the
resolver treats it, and its text is not sent. The parse is the gate: the grammar admits a
label kind's shape or a property key of 1 to 128 characters, and what it admits is disclosed.
A credential under this name is a writer's misuse of a documented setting; that the instance
plane's writers check no shape is the queue's line (Q5a), not this change's.

**S4. A secret row is not stated.** `null` with `global`, for every reader, the instance admin
included: the flag means write-only. The tag is still captured, as today. The parse
comes first: a flagged row whose text is no key is off and answers `""`, its text
nowhere. The pair states one bit beyond the value, that the row is flagged; it names no
other row (question 4: accepted).

**S5. A corrupt project value reads as off.** Today a project row that is not a JSON string is off,
while a string that is no valid key makes `caseVersionLabelTx` fail, and the edit with it. Both
writers of the project plane check the shape (`validateSettingValue`, on the write and on the
import), so only a hand-edited database holds one. With the shared resolver that error would turn a
200 of the effective read into a 500 for all its clients. It becomes off, the law the function
states for its other corrupt rows. The failure protected no reader: both writers of the
project plane refuse the shape, so only a hand-edited database holds one, and until it was
mended by hand every manual edit of the project's testcases failed with it.

**S6. Order in the handler.** `EffectiveSettings` first: its 404 for an unknown project stands, and
nothing of the label is read for it. A database fault while reading the label is the opaque 500,
never a `default`.

**S7. No migration.** Both rows, the secret flag and every column exist. No query file changes
either: the statements live in the resolver.

## The permission

**P1. The route table does not change.** The read keeps `project-settings:read`, bound to the
project.

| Reader | `GET /settings` (instance) | The label in the effective read |
|---|---|---|
| viewer, developer, maintainer, project admin | refused, unchanged | new: value and source |
| a key or token with `read:*` or `project-settings:read` on the project | refused, unchanged | new |
| anonymous, where single-admin mode allows anonymous reads | refused, unchanged | new |
| the service role | refused | refused, 403 |
| a reader without the project | refused | 404, the no-leak answer |
| a virtual project's address | - | 400, unchanged |
| instance admin | reads it | reads it |

**P2. What is disclosed, at most.** One key name an instance admin chose, in the grammar
`label:<kind>` or `property:<key>` (128 characters at most), and one of three words. The same
readers can already see its effect: the tag on each manual revision of their testcases. One
row serves every org (`settings` is keyed by name alone): a viewer in any org reads the same
key, as the instance applies one label to every project; nothing of the reader's org reaches
the query (P4). In single-admin mode with anonymous reads on, the anonymous viewer reads it
with the rest of the project's content (P1); it is withheld from no one who reads the project.

**P3. Never more.** Not another instance setting, not its writer or time, not the raw text, not
that a secret row holds something other than a label, and not the instance's value behind a
project's override.

**P4. The name is fixed.** The query binds the constant `CaseVersionLabelKey`; nothing of the
request reaches it.

## The web

**W1. At the project scope the effective read is the form's source.** It replaces the project's
settings read in this form: `project` gives the project's stored value, `global` the inherited
one, `default` neither. One answer cannot disagree with itself.

**W2. The instance read is asked at the project scope in one case:** the source is `project`. The
chain ("all layers") then shows the global row to a reader who may see it, as today, and "not
visible to this role" to one who may not. Where the project inherits, a maintainer's page no longer
sends a request that must be refused.

**W3. What a maintainer reads**, through the row as it is (`InheritableSetting` does not change):

| The answer | The selector | The preview |
|---|---|---|
| `label:version`, `global` | Inherit from global | label:version from global |
| `""`, `global` | Inherit from global | off · revisions untagged from global |
| `""`, `default` | Inherit | the built-in default |
| `property:v`, `project` | Manual | property:v from this project |
| `""`, `project` | Manual (Off checked) | off · revisions untagged from this project |
| `null`, `global` | Inherit from global | not visible to this role from global |

**W4. Manual starts from the known value** and writes it at once, for every reader who may write:
the rule the form already has for a value it knows. The guard of option B stays for a value it does
not know: a `null`, a refused or failed effective read, or an answer without the field. Nothing is
then written until a value is picked.

**W5. A failed effective read** shows the phrase in the global layer ("not visible to this role"
for a 403, else "could not be read") and speaks the toast a failed project read speaks today. A
re-read that fails after a write keeps what stood. A read is keyed to its ask (the standing
rule of `fix-late-answers-and-order`): its project and a sequence each newer ask raises; an
answer or a failure lands only while both are still the form's, so a former project's late
answer or failure moves nothing, and a failure for a newly chosen project clears the former
project's values.

**W6. The Global tab does not change:** the instance read, its phrase and the message on Off.

W1 also closes a note of the last review: the project's own failed read was taken as "not set",
so an admin's Manual could write the global key over a stored value. There is no such second
read left. It is a consequence, pinned by U5; nothing else of that note is in scope.

## Cells and mutants

Each cell is written first and seen red. C: Go; U: unit cells of the form; J: journey.

| Cell | It pins | The mutant that reds it |
|---|---|---|
| C1 | The resolver's answer for every line of F1's table, an instance row stored plain and stored JSON-quoted alike; and in each case a revision written next carries the tag that answer implies | the project's `""` taken as no row; the read given its own walk that skips the JSON-quoted form |
| C2 | A user preference and a space row named `cases.version_label` move nothing | the key added to `overlappingKeys` and read from the list |
| C3 | An instance row holding a marker text that is no key answers `""`, `global`; the marker is nowhere in the body | the stored text sent when the parse fails |
| C4 | A secret row answers `null`, `global` to a viewer and to the instance admin, its key nowhere in either body, the revision tagged; the same row with a text that is no key answers `""`, `global`, the text nowhere, the revision untagged | the flag not read; a flagged text that is no key answered `null` |
| C5 | A project string that is no key answers `""`, `project`; the read is 200 and an edit succeeds | the parse error returned |
| C6 | A `read:*` key is refused `GET /settings` and reads the label with its source; the object has two members, the project inheriting and the project storing `label:mine` over an instance `label:theirs` alike, and in the second case `label:theirs` is nowhere in the body; with other instance rows stored, none of their names or values is in the body | a third member added, under an override or at all; the instance rows sent whole |
| C7 | `data` holds the same six entries in the same order as before, with the label set on both planes | the label appended to `data` |
| C8 | The service role is refused; a reader without the project gets the 404 of an unknown project, with no `caseVersionLabel` in it | the label resolved and written before the project is checked |
| C9 | The API reference declares the field, `value` nullable, and the list's five source words; the two committed copies equal the generated one | the field left out of the schema (the golden cell) |
| U1 | A maintainer (the instance read refused, the answer `label:version`, `global`): the preview reads "label:version from global", and no request goes to `/api/v1/settings` | the inherited layer taken from the instance read |
| U2 | That reader's Manual writes `label:version` once | the guard of the unknown value left on for a known one |
| U3 | `""`, `default`: "the built-in default"; `""`, `global`: "off · revisions untagged" from global | `global` with `""` taken as not set |
| U4 | `null`, `global`: "not visible to this role", and Manual writes nothing | `null` taken as `""` |
| U5 | The effective read answering 403, 500, or 200 without the field: the phrase, no write on Manual, the toast for the two failures | a missing answer taken as `default` |
| U6 | The project's own value: Manual is chosen, the preview names this project; the chain's global row holds the instance's value for a reader who may read it and the phrase for one who may not; Inherit deletes the row and the preview then names the global value | the instance read dropped at the project scope |
| U7 | `""`, `project`: Manual, Off checked, "off · revisions untagged from this project", and no write on load | the project's empty value read as unset (Inherit chosen, the inherited preview shown) |
| U8 | The switch from a project storing `property:old` to one storing no value, the first read answering, then failing, after the second's: the second's answer stands and each late event moves nothing; away and back: only the last ask's answer lands | an answer or failure applied without the key; the key on the project alone |
| J1 | Settings, Labels and properties, as a maintainer: "label:version from global" at 390 and 1440, no axe finding | red at the base, which reads "not visible to this role" |

The cells that exist: the Global tab's cells and the autosave cells of `caseVersionLabelForm`
keep their assertions. The cells at the project scope keep what they assert about writes and
change what the wire answers; the two of option B that assert the refusal at the project scope are
U1 and U5 now. The implementer lists each changed assertion in the handoff.

**J1's condition is staged on the wire**: the journey server has no login, so the cell answers the
instance read with a 403 and the effective read with the field. The real refusal and the real
answer are C6's, on the server. The shot is taken before the assertion (A18): the base leaves its
picture too.

## Zone and lots

Thirteen files outside `openspec/`, over the ten of one lot, so two lots, in this order. The cut
is the wire: lot 1 is whole without lot 2 (a field nobody on the web reads yet), and the security
look reads it alone.

| Lot | Files | Count |
|---|---|---|
| 1, the server | `internal/query/casedesc.go`; `internal/server/routes_settings.go`, `openapi.go`; `api/openapi-v1.json` and `docs-site/static/openapi-specs/2026-11-09.json` (generated, one content); `docs-site/docs/guides/projects-settings.md`; `internal/query/casedesc_test.go`, `internal/server/it_settings_test.go` | 8 |
| 2, the web | `web/src/components/settings/CaseVersionLabelForm.vue`; `web/tests/caseVersionLabelForm.spec.ts`, `caseDescription.spec.ts`; `web/tests/journey/settings-sections.e2e.ts` (J1), `touch-floors-settings.e2e.ts` (`stageLabels` answers the new read) | 5 |

Not in the zone: `internal/auth` (P1), `internal/query/settings.go` (S2), `InheritableSetting`
(W3), migrations (S7). A lot that needs one of them stops and reports. Neither open change
(`fix-touch-floors-rest`, `lane-workspaces-workz`) names a file of this zone.

**Reviews.** Lot 1: the code review with the security look (opus); no pixel moves, since no web
code calls the read. Lot 2: the code review, and the UI review in the cheap form (A18): no markup,
style or control changes, the server's data moves the line. Its pair is J1, before and after, at
390 and 1440, light and dark: one text moves, and the second theme is one shot a side.

## For the security look

1. **The disclosure itself (P2).** Is an instance-chosen key name acceptable for every project
   viewer, given that its effect is already on their testcases' revisions?
2. **Tenants.** The instance row is one for all orgs, so members of every org read the same text.
   Is that acceptable, or does the field belong only to readers of the instance's own org?
3. **Anonymous reads.** Single-admin mode with anonymous reads on makes the anonymous reader a
   viewer. Accepted as such, or withheld?
4. **The secret row (S4).** Is `null` with `global` right, or does the pair itself say too much
   (that a row stands and is secret)?
5. **The grammar (S3).** `property:<key>` admits any characters within 128. An admin could paste a
   credential there. The read sends it JSON-encoded and the web renders it as text. Is the parse
   enough of a gate?
6. **The resolver change (S5).** A corrupt project value stops failing the edit and leaves the
   revision untagged. Any reader for whom the failure was a protection?
7. **The next one.** Does the requirement in `security` hold the line, so that a second instance
   setting cannot join this read without a review of its own?

## Alternatives not taken

- **An entry in `data`**: F2.
- **The instance read opened to project roles**, filtered: the instance plane has one gate for all
  rows, and a filter there is one mistake away from all of them.
- **A route of its own** (as the detection policy has): a new route and scope row for two words.
- **An `inherited` member**, as the detection policy's read has: it would show the instance's value
  behind an override. Useful to a maintainer who weighs Inherit; more than was ruled (P3).
