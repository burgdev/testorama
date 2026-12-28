## ADDED Requirements

### Requirement: A drained seed unit whose pass is complete calls no plugin

The seed job SHALL NOT call a plugin for a unit whose completion marker
is current under the config and the identity the pass pins, such as a
unit queued while the plugin's describe was absent and drained after it
returned.

#### Scenario: the plugin returns between the discovery and the drain

- **WHEN** a seeded project has a later failure with no fact, a
  discovery runs while the owning plugin is not described, and the
  plugin is described again before the queued unit drains
- **THEN** the drain sends the plugin no detect call and the unit leaves
  the queue
