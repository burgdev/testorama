# web-ui-defects Specification (delta)

## ADDED Requirements

### Requirement: The defect picker's linked mark names its disabled row

The defect picker's linked mark SHALL render exactly on the options
that are `aria-disabled="true"` (in the defect picker of the result's
defect links, `ResultDefectLinks.vue`: the defects already linked; the
mark's condition `.rdl-linked` and the row's attribute name the one
expression), and the mark's rule SHALL spell that
disabled row in its selector (`.rdl-cand[aria-disabled='true']
.rdl-linked`) and keep `--color-text-muted`: an inactive component's
text, outside the contrast requirement (WCAG 1.4.3's exception), the
muted-on-fill law's own disabled grammar (design-system's L21, as
`CustomRuleControls.vue` spells `.na:disabled`). No step-up SHALL be
added for the mark: the row fades to 0.7 opacity by its disabled rule
(the text-opacity law's own exemption), under which no tier reaches
4.5:1 (measured on the cursor's fill over the panel's overlay: 2.61:1
muted and 3.09:1 secondary in the dark theme, 2.73:1 and 3.28:1 in the
light one), and the disabled grammar is the zone's own. No rule of the
selector `.rdl-linked` alone SHALL remain (a plain muted rule would
read as a word on an enabled row).

#### Scenario: The mark and the disabled row are one state

- **WHEN** the picker lists candidates of which some are already linked
- **THEN** every option carrying the "linked" mark carries
  `aria-disabled="true"`, every option carrying the attribute shows the
  mark, and no other does; the mark's computed colour is the muted
  token in both themes, on a plain row and on the keyboard cursor's row
  alike, as before this change

#### Scenario: The mark's rule spells the disabled row

- **WHEN** the component's style is read
- **THEN** a rule of the selector `.rdl-cand[aria-disabled='true']
  .rdl-linked` declares the muted token, and no rule of the selector
  `.rdl-linked` alone remains; with the selector respelled back to
  `.rdl-linked` the pin fails and the muted-on-fill scan reads the
  mark as a word on an enabled row
