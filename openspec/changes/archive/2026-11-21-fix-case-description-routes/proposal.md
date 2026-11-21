# The case-description routes (the web half's flagged follow-up)

## Why

The case-descriptions web half landed with the card 404-degrading:
the Go seam's query service + the OpenAPI schemas exist, but the
HTTP routes (GET|PUT /projects/{p}/testcases/{c}/description +
POST .../description/reset) never landed. The web's interim probe
(journey/helpers.ts) documents the exact 404 to remove.

## What Changes

1. THE ROUTES: GET|PUT description + POST reset in internal/server
   (the query service's SetCaseDescription/Reset/ListRevisions/
   CaseDescription already landed); scopes comments:write for
   writes, testcases:read reads; the OpenAPI route entries added
   to the declared schemas; the golden regenerated.
2. THE WEB PROBE: remove the interim 404 probe from
   web/tests/journey/helpers.ts; the card answers 200.
3. Gates: the server IT red-first (get/put/pin/reset/404s); the
   OpenAPI golden; the web journey probe removal; vocabulary.
