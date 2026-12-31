# docs Specification (delta)

## MODIFIED Requirements

### Requirement: The handbook documents cold storage
The self-hosting storage page SHALL carry a cold storage section that states: what moves
and what never does; the setting and the age; the hot, cold and delete ages per kind of
data; the order of a move; what a cold read costs on a second disk or bucket and on S3
storage classes, and that a class needing a restore cannot be used; that both roots share
credentials and both need a backup; that a fresh upgrade has no access history yet; how to
leave the tier; and the provider's own lifecycle rules as the alternative for S3 providers
with storage classes, with its limits (by age, not by access, and not on Garage). The
configuration page SHALL list both keys. The troubleshooting page SHALL carry a row for a
cold root that is unset, unmounted or wrong, and the row SHALL name the answer a reader gets,
503 `storage-cold-unavailable`.

#### Scenario: An operator adds a cold disk
- **WHEN** a self-hoster reads the section to add a second disk
- **THEN** it names the one setting to add, says when objects start to move, and says that
  both disks belong in the backup

#### Scenario: The cold disk is not mounted
- **WHEN** old attachments answer errors after a reboot
- **THEN** the troubleshooting row names the answer and the server's log line, says that nothing was lost
  or flagged, and says to mount the disk or restore the setting

#### Scenario: An operator leaves the tier
- **WHEN** a self-hoster wants to retire the cold root
- **THEN** the section gives the steps in order: stop, copy the objects back, unset the
  key, start
