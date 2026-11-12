# virtual-projects Specification

## ADDED Requirements

### Requirement: Scope-set resolution for project-keyed reads

Reads that key rows by project but cannot host the WHERE seam's
compiled predicate SHALL resolve through the scope's project id set:
`[project]` for a real project, the EFFECTIVE member set for a
virtual one (resolved live at every read — dynamic membership by
construction: a member added or removed changes the view on the next
request, with in-process cache invalidation on the mutation making it
immediate on the serving node). This law SHALL cover:

- the failure-reason census' first-occurrence probe (the `since`/
  `sinceRun` fields walk every member's results; a NON-member's
  earlier occurrence is never the answer);
- the defect-grouped results tree's confirmed links (a member
  project's defects group under the virtual URL exactly as under the
  real one; a defect outside the member set never groups);
- the RSQL typed-property registry (the typed semantics of the
  aggregate view are the UNION of the members' confirmed
  property_keys, first-wins in stored member order — a key typed
  differently in two members keeps the earlier member's type, never a
  mix, and no key silently degrades to text comparison under a
  virtual URL);
- the synthesis report endpoints (report status and per-result
  attachments): when the URL project is a virtual id, the synthesis
  SHALL key on the run's REAL member project (resolved after the
  visibility gate proved the run viewable — the resolution redirects
  the build, never the access; a virtual-store failure on that path
  fails closed 503 like the query seam).

#### Scenario: Failure census across members

- **WHEN** a failure key's earliest occurrence lives in member A and the queried run lives in member B of the same virtual project, while an even earlier occurrence lives in a non-member project
- **THEN** the census through the virtual URL reports member A's occurrence as `since`/`sinceRun`, never the non-member's

#### Scenario: Defect tree through the virtual URL

- **WHEN** a member run's results carry confirmed-defect links in their (member) project and the tree is requested with group=defect through the virtual URL
- **THEN** the defect groups render exactly as under the real member URL, and a defect owned by a non-member project leaves its result a defectless leaf

#### Scenario: Typed filter semantics survive the virtual URL

- **WHEN** member A confirms `build.number` as int with runs carrying 10 and 9, and the filter `build.number=gt=9` runs through the virtual URL
- **THEN** only the 10-run matches (numeric semantics held — a text comparison would match nothing, since '10' sorts before '9')

#### Scenario: Report status through the virtual URL

- **WHEN** a viewer opens a member run's report-status endpoint under the virtual project's URL
- **THEN** the endpoint answers the run's synthesis (the mode envelope), byte-equivalent to the real member URL — not a 404 from a virtual-id project equality; a run outside the member set stays the honest 404

#### Scenario: Removing a member drops its runs immediately

- **WHEN** an admin PUTs a smaller member list and the same viewer re-reads the virtual project's run list
- **THEN** the removed member's runs are gone from the list on that very read, and its runs answer 404 through the virtual URL while the remaining members keep serving
