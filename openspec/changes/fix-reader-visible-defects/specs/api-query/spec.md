## ADDED Requirements

### Requirement: The root of a results tree always answers

A results tree asked for its root (no `node`) SHALL answer 200 for every testrun the caller may
read, in every grouping, the defect grouping included. Where no result matches the filter, or the
testrun has no result, the answer SHALL be the empty level: `children` an empty list, `results` 0,
`levels` named as for any other root. A NAMED node that matches no result SHALL keep its 404
`tree-node-not-found`, and a testrun that does not exist or is not visible SHALL keep its own 404.

#### Scenario: A filter that matches nothing

- **WHEN** the root is asked with `filter=flaky==true` over a testrun of 8 passed results, by suite
  and by defect
- **THEN** each answers 200 with an empty `children`, `results` 0 and its `levels`; the root sent
  through the named node's check reds the test in that grouping

#### Scenario: A testrun with no result

- **WHEN** the root of a testrun that has just started is asked with no filter
- **THEN** it answers 200 with an empty level

#### Scenario: A named node that matches nothing

- **WHEN** a node that the filter left empty, or that never existed, is asked by its path
- **THEN** the answer is 404 `tree-node-not-found`, as before
