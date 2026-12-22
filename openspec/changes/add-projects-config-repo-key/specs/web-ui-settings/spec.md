# web-ui-settings Specification (delta)

## MODIFIED Requirements

### Requirement: The repository form at the project's Links topic

At the project scope the Settings page's Links topic SHALL open with a
Repository section ahead of the standing "Link types are org-wide"
guidance: the topic heading `Repository`, the help sentence `Link every
test run's commit, branch and merge request to this project's
repository. Paste the repository's web address and pick its provider;
each change saves at once.`, a Provider select (`GitLab`, `GitHub`; no
value when the project has none) and a Repository address field (the
one text field through `TorInput`). The pair SHALL save together,
through the Settings family's autosave queue, when either control
commits and both hold a value (never per keystroke, never half a pair);
an incomplete pair writes nothing and shows no error; clearing the
address restores the stored value on commit (removal is the labelled
`Remove repository` action, which clears the pair). A write the server
refuses SHALL show the server's message verbatim at the field in an
alert, mark the refused control `aria-invalid` through the house rule,
and keep the typed text. A principal without `project-settings:write`
in the project SHALL see the pair read-only with the caption
`Maintainer role required` and no remove action; an absent auth profile
fails closed. The section SHALL render in both themes at 390 and 1440
with no sideways scroll, and its evidence SHALL be the before and after
pair the change's one recipe captures.

#### Scenario: The pair saves together
- **WHEN** a maintainer picks the provider, enters the address and commits either control
- **THEN** one `PUT /api/v1/projects/<id>/repo` leaves with the pair, the field fills with the normalized address the server answers, and a commit while either control is empty sends nothing

#### Scenario: A refused address keeps the reader's text
- **WHEN** the server refuses the pair with its message
- **THEN** the message renders verbatim in the alert beside the field, the refused control is marked `aria-invalid`, the typed text stays, and no second write leaves

#### Scenario: Read-only without the maintain scope
- **WHEN** a viewer, or a browser whose auth profile is absent, opens the Links topic at the project scope
- **THEN** both controls are disabled, the remove action is absent, and the caption `Maintainer role required` shows

#### Scenario: A repository the file set shows as any other
- **WHEN** the config dir declares a project's `repo` and a maintainer opens the Links topic at that project's scope
- **THEN** the Repository section shows the declared pair as it shows a route-set one, with no marker (the repository is the row's own and resolves through no plane), and a change saved on the form stands until the next application of the file, which writes the declared pair back
