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
