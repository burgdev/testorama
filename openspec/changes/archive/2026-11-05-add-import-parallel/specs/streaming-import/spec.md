# streaming-import

## MODIFIED Requirements

### Requirement: Preflight sizing (best-effort, transport-aware)

After classification and BEFORE fetching any body, the import MUST
report what the transport can know: zip archives (one HEAD for total
bytes — the bytes cap decided instantly; file count via a Range-fetched
central directory when the server supports ranges), Apache-style
listings (exact count and size sum), nginx-style bare listings (exact
count, sizes unknown), static reports (approximate count from the
report's own index, marked ~), tar.gz (total from HEAD; count only by
streaming). Estimates MUST be marked; the mid-stream caps always remain
as the backstop; refusal when over MUST carry the projected numbers —
unless the operator's explicit --max-* overrides accommodate them.

Listing estimates MUST count through every listable page: a subtree
whose page will not list is skipped and named in the notes, the rest
of the tree is still counted, and a partial walk NEVER claims
exactness. Static-report estimates MUST account for attachments by
bounded sampling: a few index-listed case files are read (each capped
at a listing page's budget) and their attachment density extrapolated,
marked ~, with the sampling evidence in the notes — never a case-only
denominator that hides an order of magnitude of attachment files.

#### Scenario: Oversized source fails before download

- **WHEN** a source projects over the file-count cap
- **THEN** the import refuses with projected numbers and zero body
  bytes fetched

#### Scenario: One unlistable subtree does not freeze the count

- **WHEN** a listing tree's walk hits a subdirectory whose page is
  not a parseable listing
- **THEN** the estimate keeps counting every other page, marks the
  count approximate (~) and names the skipped subtree count in its
  notes

#### Scenario: Static report projects attachments

- **WHEN** a static-host report's index names cases whose bodies
  reference attachments
- **THEN** the estimate samples a bounded set of cases, extrapolates
  the attachment files into an ~-marked projection, and carries the
  sampling evidence in its notes
