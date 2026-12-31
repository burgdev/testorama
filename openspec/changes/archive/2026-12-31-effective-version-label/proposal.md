# Proposal: effective-version-label

## Why

The master's queue, verbatim (Dec 28 14:45, the version-label probe): "the effective version label
with its source in GET /projects/{p}/settings/effective (a response format change and one instance
setting readable by project viewers: a security look): about 8 files, no migration; full class.
Until it lands the form says the global value is not visible to this role (option B, the small
class)."

**The state on `main`.** `fix-version-label-scope-view` (option B) stopped the damage: a
maintainer's click on Manual no longer writes an empty value over the global label. It left the
cause. `CaseVersionLabelForm` still asks `GET /api/v1/settings`, which every project role is
refused, so a maintainer reads "not visible to this role from global" about a setting the server
applies to every manual revision in their project. They cannot tell whether a label applies, and
Manual cannot start from it.

**No read can answer them.** `GET /projects/{p}/settings/effective` is the read that states a
value with its source, and it does not carry `cases.version_label`.

## What changes

- **The format.** The response of `GET /projects/{p}/settings/effective` gains ONE top-level field
  beside `data`: `caseVersionLabel`, an object of `value` and `source`. `data` keeps its entries,
  their order and their shape.
- **The permission.** No route, scope or role changes. Who may read the project's settings today
  reads, in addition, the version label in force for that project and one word for where it comes
  from. No other instance setting, no writer, no time.
- **The web.** At the project scope the form reads that field: "label:version from global", and
  Manual starts from it, for a maintainer as for an instance admin.
- **The form's reads are keyed to their ask** (round 1's item, the standing rule of
  `fix-late-answers-and-order`): a former project's late answer moves nothing.

## Not in this change

- **The global value under a project's own.** Where the project overrides the label, the answer is
  the project's; the read does not say what the instance row holds behind it.
- **The Global tab.** It has no project to ask about and keeps the instance read, its phrase and
  its message.
- **Existing damage.** A project where a maintainer clicked Manual before option B keeps its empty
  value: it cannot be told from a chosen Off. The form now says "off · revisions untagged from this
  project", and Inherit restores the global label.
- **Validation of the instance row.** `PUT /api/v1/settings` stores any text under this name. The
  read is built to be safe over that; refusing it at the write is a change of its own.

## Impact

Specs: `web-ui-settings` (two requirements modified), `security` (one added). Two lots: the server
(8 files), then the web (5 files). No migration. Class: full, with a security look at the review.
