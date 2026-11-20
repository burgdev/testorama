# Confirm with pattern: signature editing at suggestion confirm

## Why

The owner asked: "Why can I only edit the signature for confirmed
defects and not suggested?" The structural answer (the archive's
investigation): a suggestion's regexes are client-generated from its
fingerprint — nothing stored exists to edit; the pattern store is
defect-scoped. The advisor ruled GO on the designed fix.

## What Changes

1. THE DRAFT EDITOR: the existing PatternEditor runs in draft mode
   with no defect id — preview runs against the draft; save disabled.
2. THE CONFIRM CARRIES THE PATTERN: confirm sends the edited pattern
   in the confirm request; the server creates the defect AND its
   pattern in one transaction. A bad regex rejects with nothing
   created (red-first test both ways: pattern applies on create;
   bad regex => 400 + no defect).
3. THE ID-CHIP TITLE (the advisor's d): the registry row's id chip
   gains the full ULID in its hover title (rule 9 — the long id rides
   in the title attribute).

## Follow-ups (review findings, deferred by ruling: semantics
changes, NOT this round)

- A confirm-carried pattern the suggestion's OWN sample does not
  match is accepted: the defect is born with a pattern that does not
  claim its first failure (the editor warns in the browser preview;
  the server does not refuse). A server-side guard would need a
  ruling on wildcard semantics first.
- The pattern-carrying confirm writes the pattern-override EVENT but
  no audit_log row of its own (the confirm's audit row covers the
  suggestion resolve; the override rides the event stream only).
  Aligning it with SavePatternOverride's audit trail is its own
  change.
