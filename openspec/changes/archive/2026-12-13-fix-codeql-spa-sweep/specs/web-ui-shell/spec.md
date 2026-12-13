# web-ui-shell Specification (delta)

## ADDED Requirements

### Requirement: A carried query keeps only safe keys

Every carried-query builder SHALL omit the prototype-chain keys
`__proto__`, `constructor`, and `prototype` when copying and filtering
current route query parameters into a subsequent route query (session-flag
preservation, list and detail tab or filter updates, compare back and mode
links, defect route navigation, metric panel deep-link synchronization,
and legacy settings query normalization), while keeping all legitimate
session flags and query parameters intact. Omitting these three keys
SHALL leave both `Object.prototype` and the resolved route query's
prototype intact, SHALL prevent `__proto__` from being re-emitted into
URLs or mutating the resolved query's prototype, and SHALL prevent
`constructor` native-function text from leaking into written URLs. Bare
object-spread query forwards are outside this requirement.

#### Scenario: Carried-query builders omit prototype-chain keys

- **WHEN** a route or synthetic query carries `__proto__`, `constructor`,
  or `prototype` alongside legitimate session flags or filter parameters
  and a carried-query builder produces the next route query
- **THEN** the resulting route query retains the legitimate flags and
  parameters, omits `__proto__`, `constructor`, and `prototype`, leaves
  both `Object.prototype` and the resolved query's prototype unchanged,
  and emits neither `__proto__` nor `constructor` native-function text in
  the URL
