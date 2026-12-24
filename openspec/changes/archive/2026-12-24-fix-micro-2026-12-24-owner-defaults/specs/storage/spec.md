# storage Specification (delta)

## MODIFIED Requirements

### Requirement: Disk hygiene floor
M0 SHALL ship a disk-cap alarm and manual delete; full GC/rebuild/snapshots land in
add-storage-ops (architecture §12 phasing). The manual delete SHALL keep a pack
that a live attachment or run-artifact row still names a member of, and the
response's `retained` count SHALL tell how many packs were kept.

#### Scenario: Disk pressure
- **WHEN** storage exceeds the configured cap ratio
- **THEN** ingest pauses with an alarm event rather than silently filling the disk

#### Scenario: A held pack survives the manual delete
- **WHEN** a run's storage is deleted manually while a live attachment or run-artifact
  row names a member of one of its packs
- **THEN** the pack is kept and counted in the response's `retained`, the run's other
  stored objects go, and once the last hold is gone a later delete takes the pack; a
  manual delete that drops a held pack, or a `retained` that counts anything but the
  kept packs, reds the pin
