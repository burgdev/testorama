## MODIFIED Requirements

### Requirement: Fixture gate
CI SHALL canonically compare golden responses per supported version; any diff without a
new dated version fails the build.

THE ALPHA AMENDMENT (the owner's ruling of 2026-12-02, verbatim: "We
are in alpha without customer, just add breaking api changes"), added
after the sentence above, which it amends while the product is in
alpha: a breaking change SHALL land in every version (no field gated by
version, no shaper, no dated version cut) and the
goldens of EVERY version SHALL regenerate carrying it, under review:
the regen is the test's own remedy, run focused on the gate, and its
diff is read line by line in the review (the diff is exactly the
change's own lines, nothing else). From the FIRST CUSTOMER the earlier
law returns: a
dated version is frozen, a breaking change cuts a new dated version,
and the earlier versions' goldens stay as cut. The amendment changes
the remedy for an intentional change, never the comparison: the gate
compares exact shapes at every version, the dated ones with the rolling
`latest`, and its red-probe SHALL keep proving the gate reds.

#### Scenario: Accidental shape change
- **WHEN** a response field changes without a version bump
- **THEN** the fixture test fails

#### Scenario: An intentional breaking change in alpha
- **WHEN** a change alters a response shape at every version while the
  product is in alpha
- **THEN** no dated version is cut and no field is gated; the goldens
  of every version regenerate through the gate's own `-update-golden`
  under a focused run, the diff is exactly the change's own lines,
  nothing else, and the review reads it before the landing

#### Scenario: The regen touches nothing else
- **WHEN** the goldens regenerate
- **THEN** the run is focused on the gate's name, and the diff names
  only the golden files under `testdata/apiversion/`: the OpenAPI
  artifact and the documents golden, which read the same flag, are not
  rewritten by it

#### Scenario: The gate still bites after the amendment
- **WHEN** a golden's regenerated line is reverted and the gate runs
- **THEN** that version's subtest reds naming the missing key, and the
  red-probe (an injected rename or added field) still reds as before

#### Scenario: The API reference states the alpha law
- **WHEN** the OpenAPI description of the versions endpoint is read
- **THEN** it says a breaking change lands in every version in alpha,
  never that shape changes cut a new dated version

