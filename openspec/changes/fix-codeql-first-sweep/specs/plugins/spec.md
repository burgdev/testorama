# plugins Specification (delta)

## MODIFIED Requirements

### Requirement: Plugin core (manifest, lifecycle, version negotiation)
The host SHALL discover plugins from the configured plugin dir via validated manifests,
negotiate plugin-API versions with both sides named on refusal, and manage each plugin
as an isolated subprocess with crash-restart backoff and an auto-disable circuit
breaker. API-supplied registration directories (`Server.validatePluginDir`) SHALL
resolve symlinks on both the configured plugin root and the candidate
directory (`filepath.EvalSymlinks`), verify that the resolved directory
lies strictly beneath the resolved plugin root (`filepath.Rel` and
root-prefix check), and pass the reconstructed root-confined path to
`plugin.LoadManifest` and `plugin.ValidateRegistrationDir` so a symlink
directory inside the plugin root cannot direct manifest or entrypoint
reads outside the plugin root (`fix-codeql-first-sweep`).

#### Scenario: Incompatible version refused, both sides named
- **WHEN** a manifest's `api` range excludes the host plugin API (or the handshake
  reports a version outside it)
- **THEN** the plugin is refused without a retry loop, and the error names the plugin
  id, its declared range/version, and the host's current API version and supported
  range

#### Scenario: Crash-looping plugin auto-disabled
- **WHEN** a plugin process exits, or its hook calls time out, on 3 consecutive
  failures without 30 s of stable uptime between them
- **THEN** it is restarted with exponential backoff (250 ms doubling, cap 2 s) until the
  breaker disables it; a disabled plugin exposes no hooks and never blocks the host

#### Scenario: Plugins never see host secrets
- **WHEN** a plugin process starts
- **THEN** its environment contains only injected identity variables and explicitly
  configured non-secret literals — never the host's environment — and hook payloads
  carry no server credentials

#### Scenario: Symlinked plugin directory pointing outside plugin root is refused
- **WHEN** a plugin registration request supplies a directory path inside
  the configured plugin root that is a symlink resolving outside that root
- **THEN** `Server.validatePluginDir` refuses the request before
  `plugin.LoadManifest` or `checkEntrypoint` reads any file outside the
  root, while real subdirectories under a real or symlinked plugin root
  continue to validate and a non-existent candidate directory is refused
