# Give every page its own tab title, and an unknown address a way home

## Why

The owner's order of Dec 25, verbatim: "Do complete ux review, mobile and
desktop. Try to simplify if possible, more modern." This change is the
fifth of the queue made from that review and carries two of its findings.

Read at `main` `14bdbdf5`:

- **UX23, every browser tab is called "Testorama".** Nothing under
  `web/src` writes `document.title`; the one title is the constant in
  `web/index.html`. Two runs open in two tabs cannot be told apart, nor
  can the entries of the browser's history (WCAG 2.4.2, Page Titled).
  Preferences is also missing from the breadcrumb: the trail there ends
  at "Projects".
- **UX13, an unknown address is a dead end.** The server's page
  (`Server.serveUIShell404`) shows its JSON answer in monospace, with no
  link, and its title holds an em dash. The in-app page (`NotFoundView`)
  has a link to the projects, but its sentence explains the router to the
  reader.

## What Changes

1. **Every route has a title**: the page's own name, then the project,
   then "Testorama", as in "Nightly #141 · demo · Testorama". A selected
   test names the test, then its run. One helper holds one table.
2. **The title follows the data**: until a name is loaded the title shows
   the short id (`RUN-2S4RW67`) or the page's noun, never a full id.
3. **Preferences gets its breadcrumb leaf.**
4. **An unknown address says what happened and what to do next**, on the
   server's page and in the app, with a link to the projects and a second
   link: the reader's last project in the app, the start page on the
   server's page.
5. **The docs**: `web-navigation.md` gains a short section on tab titles.

## What must land first

`fix-umami-auto-track` (a new change, not opened yet). The tag we inject
for Umami carries `data-auto-pageview="false"`, an attribute Umami does
not read; its switch is `data-auto-track`. So Umami's own tracking is on
today and sends resolved paths. It also sends the page title, which is
harmless while the title is a constant. With this change it would send
the names of projects, runs and tests, which the analytics spec forbids.
Design, "The landing condition".

## What does not change

- The reserved planes (`/api/`, `/files/`, `/testruns/`) keep their JSON
  404: their callers are API clients.
- The 404 status, its headers, the escaped path and the JSON payload in
  the server page's source.
- Every heading on every page, and the breadcrumb's other segments.
- The vendored Allure report's own title.

## Capabilities

- `web-ui-shell`: three ADDED requirements. No requirement in
  `openspec/specs/` describes the tab's title or the unknown address's
  links, so nothing is MODIFIED. The capability `web-ui-navigation` does
  not exist.

## Impact

Fourteen product files, three of them new, plus tests and docs; no new
dependency, no API change, no migration. The zone map is in the design.
It is wider than the review's estimate, because seven views must publish
the name they load.
