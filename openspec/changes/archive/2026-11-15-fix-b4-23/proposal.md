# Bind tracker tokens to the declared host (B4-23)

## Why

The Block 4 round-2 review (block-4-fable.md, B4-23, graded should-high,
"first in line after B4-20") found the tracker token guard does not survive
a restart: the guard is a session-scoped sync.Map (trkTokenHosts). Delete
the tracker definition, restart the process, recreate the same name at
ANOTHER host: the provisioned env token resolves there. First creation of
a name whose env token is already provisioned binds the same way. Two more
leaks ride along: the refusal message names the remembered host, and
trackers.name is a global key, so one org can learn another's host; an
https-to-http change on the SAME host also passes.

## What Changes

The FABLE-DECIDED fix (the advisor's call, logged verbatim in the round-2
doc): a token resolves only for the host the OPERATOR declared —
TESTORAMA_TRACKER_<NAME>_HOST in the environment, or "host" beside the
token in the file layer. Undeclared means the type's public default host
and nothing else. Any other host resolves NO token, and the request needs
https unless the host is on [trackers] allow_private_hosts. The PUT guard
and the tombstone stay as the early, friendly refusal, with a uniform
message that names no host.

The restart escape closes because the binding no longer depends on the
memory of the last host: the operator's declaration IS the authority.

## Capabilities

### tracker-security

- A provisioned tracker token never resolves outside the operator-declared
  host, across restarts, deletes, and recreations.
