# auth-tenancy Specification (delta)

## ADDED Requirements

### Requirement: A project's repository (address and provider)

Every REAL project SHALL carry at most one repository: a normalized web
address and a provider (`gitlab` | `github`), stored on the project row
itself (two columns on `projects`, set together or empty together; never
a settings-KV key and never a template) and read on the project read
(the listing's rows unchanged). The address SHALL be normalized, never guessed: surrounding
whitespace dropped, one trailing `/` dropped, one trailing `.git`
dropped, the scheme and the host folded to lower case, the parsed
address re-serialized so a quote in the path is stored percent-encoded.
The platform SHALL refuse, by name and before anything is written,
every other form, each a `400 bad-repo` whose message says what is
wrong: half a pair (an address without a provider, or the reverse); an
address with no `http` or `https` scheme (a bare host, a path, the git
remote forms `git@host:path` and `ssh://`); any other scheme
(`javascript:`, `data:`, `ftp:`, `file:`, `vbscript:`); no host; a user
name or a password in the address; a host outside the host-name
grammar (a quote, an angle bracket or an apostrophe in the host, a
unicode name: an international name is pasted in its ASCII form); a
query string (the `?` alone too); a `#` fragment; no repository path
after the host; a path with an empty, `.` or `..`
segment, a backslash, a space or a control character; whitespace or a
control character anywhere else; an address longer than 2048
characters; a provider outside the two; and a provider that contradicts a
known host, judged by the host's name without its port or a trailing
dot (`github.com:443` is GitHub's; `github.com` is GitHub's,
`gitlab.com` is GitLab's; any other host takes either). The setting SHALL be written only by
principals holding `project-settings:write` in that project (the
maintainer bundle and above, on the project plane; never a viewer, a
developer, the content-blind org admin, or a CI or service key) and
read by every principal that reads the project; both writes SHALL be
audited (`project.repo.set` when a value lands, `project.repo.clear`
when one leaves, and no row when nothing changes). Setting and reading
the repository SHALL make no outbound request of any kind: the platform
constructs links and never contacts the repository host. A virtual
project has no repository of its own and answers the same `404` an
unknown project does.

#### Scenario: The pair round-trips normalized
- **WHEN** a maintainer PUTs `https://Git.Example.com/team/tool.git/` with provider `gitlab`, then reads the project
- **THEN** the answer carries `repo: {url: "https://git.example.com/team/tool", provider: "gitlab"}`, the audit log carries one `project.repo.set` row with the pair, and PUTting the same value again answers 200 with no new audit row

#### Scenario: Each refused form is refused by name
- **WHEN** a maintainer PUTs any refused form (a `javascript:` address, the remote `git@host:team/tool.git`, an address with a password, one with `?private_token=`, one with `#readme`, `https://gitlab.com` with no path, a `..` segment, provider `gitea`, `https://github.com/a/b` with provider `gitlab`, an address ending in a bare "?", `https://github.com:443/a/b` with provider `gitlab`, or `https://git.example.com"/a/b`)
- **THEN** each answer is `400 bad-repo` whose message names that one form and what to do, nothing is written, and the audit log carries no `project.repo` row

#### Scenario: Who may write it
- **WHEN** the two routes are called by each org role and by a CI key
- **THEN** a project maintainer, a project admin, an org maintainer, the org owner and the operator token reach the handler; a viewer, a developer, the content-blind org admin and a service key (`results:write`) answer 403; every reader sees the pair on the project read

#### Scenario: Cleared together
- **WHEN** a maintainer DELETEs the repository of a project that has one, and of a project that has none
- **THEN** the first answers 204, the project read no longer carries `repo`, and `project.repo.clear` is audited with the pair that left; the second answers 204 and writes no audit row

#### Scenario: No outbound request
- **WHEN** the repository address points at a local listener that counts connections, and the pair is set, then the project, a test run detail and a report status are read
- **THEN** the listener counts zero connections
