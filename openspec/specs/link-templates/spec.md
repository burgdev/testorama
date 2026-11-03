# link-templates Specification

## Purpose
TBD - created by archiving change add-link-templates. Update Purpose after archive.
## Requirements
### Requirement: Template engine with settings-backed variables
The platform SHALL render `{ns.key}` templates over test run context with locked-vs-editable
variable origins and an allowlisted env namespace, reporting unresolvable placeholders at
save time, and SHALL expose configurable link templates whose rendered URLs surface on
test runs and reports.

#### Scenario: Commit link from properties
- **WHEN** a test run carries props.git_hash and a template https://git/{var.gitlab_host}/{props.project}/-/commit/{props.git_hash} is configured
- **THEN** test run detail and the report links block show the rendered URL; a test run without git_hash shows no broken link (optional placeholder)

#### Scenario: Locked variable wins
- **WHEN** gitlab_host is set both in TESTORAMA_VARS_FILE and via the API
- **THEN** templates render the locked value and the API reports the entry locked: true, refusing API overwrite

#### Scenario: Secrets never template
- **WHEN** TESTORAMA_TEMPLATE_ENV includes a secret-shaped name
- **THEN** it is refused from the {env.*} context regardless of the allowlist

#### Scenario: One links.yaml, two surfaces
- **WHEN** links.yaml carries run links (scope run) alongside triage prefill templates (scope test or defect)
- **THEN** each surface skips the other's entries and both keep working from the same file

#### Scenario: Issue templates share the engine
- **WHEN** the tracker-integrations change ports prefill/issue templates onto the shared engine
- **THEN** the engine is the single substitution surface (namespaces, filters, save-time validation); until then the triage prefill surface keeps its minimal substitution and is unaffected by run-link configuration

