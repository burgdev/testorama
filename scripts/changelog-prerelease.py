#!/usr/bin/env python3
"""git-cliff changelog post-processing for the prerelease lifecycle.

The release flow (justfile, `release` recipe) renders every changelog
with `git-cliff --tag <tag>`; this script then applies the prerelease
lifecycle decisions (openspec: add-ci-build-labels):

  fold FILE [--keep-version X.Y.Z]
      Prerelease sections (`## [X.Y.Z-<pre>.N] - date`) are transient.
      A STABLE cut folds them into the same-version stable section:
      union of entries, dedup by PR number (first occurrence wins),
      then the prerelease sections and their auto notes are removed.
      Orphan prerelease sections (their stable version never shipped)
      are dropped — the next stable section's scope already contains
      their entries, so nothing is lost.

      `--keep-version X.Y.Z` is the prerelease-cut pass: prerelease
      sections of THAT version stay in the changelog (transient, for RC
      reviewers) and each header gets the auto pre-release note line,
      idempotently; everything else folds as above. Because git-cliff
      re-renders the whole changelog from tags on every cut, old folded
      prerelease tags reappear in each render and get folded again —
      deterministic, same output every time.

  extract FILE --version X.Y.Z
      Print one section (header line + body) of an already-folded
      changelog. release.yml uses this to build the GitHub Release
      notes from the committed CHANGELOG.md, so the notes match the
      folded changelog section exactly (rc entries included) instead of
      git-cliff's --latest, which is scoped since the last prerelease
      tag and would miss them.

Deterministic, stdlib only. Folding a changelog without prerelease
sections is a byte-stable no-op.
"""

import argparse
import re
import sys

# Section headers as rendered by cliff*.toml:
#   ## [0.2.0] - 2026-01-30 / ## [0.2.0-rc.1] - 2026-01-30 / ## [Unreleased]
SECTION_RE = re.compile(r"^## \[([^\]]+)\](?: - (\S+))?\s*$")
PRE_RE = re.compile(r"^(\d+\.\d+\.\d+)-(rc|beta|alpha)\.(\d+)$")
GROUP_RE = re.compile(r"^#### (.*)$")
ENTRY_RE = re.compile(r"^- ")
LINK_RE = re.compile(r"^\[[^\]]+\]: \S")
PR_LINK_RE = re.compile(r"\(\[#\d+\]\([^)]*\)\)")
PR_RE = re.compile(r"\[#(\d+)\]")


def note_line(version, channel):
    # The prerelease publishes a GitHub Release marked prerelease with the
    # client's archives (openspec add-prerelease-client-assets, the
    # reversal of the Dec 15 "no pre release" ruling); the note names it
    # as the client's install path beside the images.
    return (
        f"> Pre-release ({channel}) — not the stable cut; "
        f"the client's archives on the GitHub prerelease v{version}, "
        f"images tagged v{version}"
    )


def parse(text):
    """Split a changelog into (preamble, sections).

    preamble = every line before the first `## [` header, verbatim.
    section  = dict(header, version, body) with body verbatim.
    """
    preamble, sections, cur = [], [], None
    for line in text.split("\n"):
        m = SECTION_RE.match(line)
        if m:
            cur = {"header": line, "version": m.group(1), "body": []}
            sections.append(cur)
        elif cur is None:
            preamble.append(line)
        else:
            cur["body"].append(line)
    return preamble, sections


def split_entries(body):
    """Split a section body into (groups, other).

    groups: ordered {group name: [entry, …]}, entry = list of lines
            (the `- ` line plus attached `> ⚠️ …` operator callout).
    other:  every non-entry line (blanks, `[x.y.z]: url` compare links,
            stray lines) in order — kept for the rebuild.

    Raises ValueError on malformed sections — an entry outside any
    `#### group` (a stray blank line splitting a group, say) or an
    empty group header — instead of silently re-rendering those
    entries under a bare `#### ` header.
    """
    groups, other, group, entry = {}, [], "", None

    def flush():
        nonlocal entry
        if entry is not None:
            if not group:
                raise ValueError(
                    "entry outside any '#### ' group (stray blank "
                    f"line inside a group?): {entry[0].strip()!r}"
                )
            groups.setdefault(group, []).append(entry)
            entry = None

    for line in body:
        gm = GROUP_RE.match(line)
        if gm:
            flush()
            group = gm.group(1).strip()
            if not group:
                raise ValueError(f"empty '#### ' group header: {line!r}")
            groups.setdefault(group, [])
        elif ENTRY_RE.match(line):
            flush()
            entry = [line]
        elif entry is not None and line.lstrip().startswith(">"):
            entry.append(line)  # operator callout belongs to its entry
            # (the template indents it under the entry — keep verbatim)
        else:
            flush()
            group = ""  # no current group — a following entry is malformed
            other.append(line)
    flush()
    return groups, other


def entry_key(entry):
    """Dedup key: PR number when the entry links one, else its title."""
    m = PR_RE.search(entry[0])
    if m:
        return ("pr", m.group(1))
    title = PR_LINK_RE.sub("", entry[0])
    return ("title", re.sub(r"\s+", " ", title).strip())


def render_body(groups, other):
    """Rebuild a section body: group blocks, then non-blank other lines
    (the compare links) separated by blanks."""
    out = []
    for name, entries in groups.items():
        out += ["", f"#### {name}"]
        for entry in entries:
            out += entry
    for line in other:
        if line.strip():
            out += ["", line]
    return out


def merged_body(stable_body, pre_bodies, version, previous_stable):
    """Union a stable section with its prerelease sections (ascending N):
    stable entries first, then rc.N entries in order; per group, first
    occurrence of a PR wins. Groups unseen in the stable section are
    appended in their prerelease order. The section's compare link is
    rebased onto the previous STABLE version — the folded content spans
    that range, not since-the-last-rc."""
    groups, other = split_entries(stable_body)
    seen = {k for es in groups.values() for k in map(entry_key, es)}
    for body in pre_bodies:
        pre_groups, _ = split_entries(body)
        for name, entries in pre_groups.items():
            bucket = groups.setdefault(name, [])
            for entry in entries:
                key = entry_key(entry)
                if key not in seen:
                    seen.add(key)
                    bucket.append(entry)
    tag_link = None
    if previous_stable:
        base = f"v{previous_stable}"
    elif pre_bodies:
        # first release ever (no stable section below): mirror the oldest
        # prerelease's link — rebase onto its compare range base, or use
        # the releases/tag shape when the oldest rc had no previous either
        base = None
        for line in pre_bodies[0]:
            m = re.search(r"^\[[^\]]+\]: (\S+)$", line)
            if not m:
                continue
            url = m.group(1)
            cm = re.search(r"/compare/(.+?)\.\.\S+$", url)
            if cm:
                base = cm.group(1)
            else:
                tag_link = re.sub(
                    r"/releases/tag/\S+$", f"/releases/tag/v{version}", url
                )
            break
    else:
        base = None
    if base:
        other = [
            re.sub(
                rf"^(\[{re.escape(version)}\]: \S+/compare/)\S+$",
                rf"\g<1>{base}..v{version}",
                line,
            )
            for line in other
        ]
    elif tag_link:
        other = [
            f"[{version}]: {tag_link}"
            if re.match(rf"^\[{re.escape(version)}\]: \S+$", line)
            else line
            for line in other
        ]
    return render_body(groups, other)


def ensure_note(section):
    """Insert the auto pre-release note under the section header
    (idempotent — re-running on an already-noted changelog is a no-op)."""
    version = section["version"]
    match = PRE_RE.match(version)
    assert match, f"ensure_note on non-prerelease section {version!r}"
    note = note_line(version, match.group(2))
    for line in section["body"]:
        if not line.strip():
            continue
        if line.strip() == note:
            return section  # already noted
        break
    body = section["body"]
    rest = body[1:] if body and body[0] == "" else body
    # blank between note and content; the leading blank sits under the header
    prefix = ["", note, ""] if (rest and rest[0] != "") else ["", note]
    return {**section, "body": prefix + rest}


def read_file(path):
    try:
        with open(path, encoding="utf-8") as fh:
            return fh.read()
    except OSError as err:
        sys.exit(f"{path}: {err.strerror or err}")


def synth_stable(version, pairs):
    """Build the stable section for `version` from its prerelease
    sections (ascending N) when cliff rendered no stable section —
    git-cliff skips the new version when the unreleased range is empty
    (a stable cut immediately after the last rc: HEAD already carries
    the rc tag). Header date = newest rc's date; the compare link is
    rebased from the OLDEST rc's range so it spans the full content."""
    newest = pairs[-1][1]
    oldest = pairs[0][1]
    newest_match = SECTION_RE.match(newest["header"])
    assert newest_match, f"unparsed section header {newest['header']!r}"
    newest_date = newest_match.group(2) or ""
    body = merged_body(
        [], [pair[1]["body"] for pair in pairs], version, None
    )
    # link: reuse the oldest rc's range base so the compare spans the
    # full folded content; fall back to the releases/tag shape
    link = None
    for line in oldest["body"]:
        m = re.match(rf"^\[{re.escape(oldest['version'])}\]: (\S+)$", line)
        if not m:
            continue
        url = m.group(1)
        base = re.search(r"/compare/(.+?)\.\.\S+$", url)
        if base:
            prefix = url[: base.start() + len("/compare/")]
            link = f"[{version}]: {prefix}{base.group(1)}..v{version}"
        else:
            link = f"[{version}]: " + re.sub(
                r"/releases/tag/\S+$", f"/releases/tag/v{version}", url
            )
        break
    header = f"## [{version}]" + (f" - {newest_date}" if newest_date else "")
    body_lines = list(body)
    if link:
        body_lines += ["", link]
    return {"header": header, "version": version, "body": body_lines}


def cmd_fold(path, keep_version, fold_into):
    if keep_version and not re.match(r"^\d+\.\d+\.\d+$", keep_version):
        sys.exit(f"fold: --keep-version must be a bare X.Y.Z (got {keep_version!r})")
    if fold_into and not re.match(r"^\d+\.\d+\.\d+$", fold_into):
        sys.exit(f"fold: --fold-into must be a bare X.Y.Z (got {fold_into!r})")
    original = read_file(path)

    had_newline = original.endswith("\n")
    source = original[:-1] if had_newline else original
    preamble, sections = parse(source)

    pre_count = sum(
        1 for s in sections if PRE_RE.match(s["version"])
    )
    if pre_count == 0 and keep_version is None and fold_into is None:
        return 0  # nothing to fold — leave the file byte-identical

    # Prerelease sections by base version, ascending N — cliff renders
    # newest first, so sort instead of trusting file order. N is captured
    # here, while PRE_RE is known to match.
    pre_by_base = {}
    for section in sections:
        m = PRE_RE.match(section["version"])
        if m:
            pre_by_base.setdefault(m.group(1), []).append((int(m.group(3)), section))
    for pres in pre_by_base.values():
        pres.sort(key=lambda pair: pair[0])

    out = []
    for i, section in enumerate(sections):
        m = PRE_RE.match(section["version"])
        if not m:
            pairs = pre_by_base.pop(section["version"], [])
            if pairs:
                # the next non-prerelease section below this one (the
                # file renders newest-first, so it comes LATER in the
                # list) is the previous stable version
                below = next(
                    (
                        s["version"]
                        for s in sections[i + 1 :]
                        if not PRE_RE.match(s["version"])
                    ),
                    None,
                )
                section = {
                    **section,
                    "body": merged_body(
                        section["body"],
                        [pair[1]["body"] for pair in pairs],
                        section["version"],
                        below,
                    ),
                }
            out.append(section)
        elif keep_version and m.group(1) == keep_version:
            out.append(ensure_note(section))
        elif (
            fold_into
            and m.group(1) == fold_into
            and fold_into in pre_by_base
            and not any(s["version"] == fold_into for s in out)
        ):
            # cliff rendered no stable section (empty unreleased range)
            # — synthesize it at the topmost rc's position
            out.append(
                synth_stable(fold_into, pre_by_base.pop(fold_into))
            )
        # else: dropped — folded above if its stable section exists,
        # orphan otherwise (entries already live in the next stable
        # section's scope).

    rendered = "\n".join(preamble)
    if rendered:
        rendered += "\n"
    for section in out:
        rendered += section["header"] + "\n" + "\n".join(section["body"])
        if section is not out[-1]:
            # exactly one blank line between sections, whatever the
            # rebuilt bodies ended with
            if not (section["body"] and section["body"][-1] == ""):
                rendered += "\n"
            rendered += "\n"
    if had_newline:
        rendered += "\n"

    if rendered != original:
        try:
            with open(path, "w", encoding="utf-8") as fh:
                fh.write(rendered)
        except OSError as err:
            sys.exit(f"{path}: {err.strerror or err}")
    return 0


def cmd_extract(path, version):
    _, sections = parse(read_file(path))
    for section in sections:
        if section["version"] == version:
            body = list(section["body"])
            while body and not body[-1].strip():
                body.pop()
            sys.stdout.write(section["header"] + "\n" + "\n".join(body) + "\n")
            return 0
    sys.exit(f"extract: no section [{version}] in {path}")


def main(argv):
    parser = argparse.ArgumentParser(
        description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter
    )
    sub = parser.add_subparsers(dest="command", required=True)

    fold = sub.add_parser("fold", help="fold prerelease sections (see module docstring)")
    fold.add_argument("--file", required=True, help="changelog file to fold in place")
    fold.add_argument(
        "--keep-version",
        metavar="X.Y.Z",
        default=None,
        help="keep (and note) prerelease sections of this version; fold the rest",
    )
    fold.add_argument(
        "--fold-into",
        metavar="X.Y.Z",
        default=None,
        help=(
            "fold prerelease sections into this stable version; "
            "synthesize the section when cliff rendered none"
        ),
    )

    extract = sub.add_parser("extract", help="print one section of a folded changelog")
    extract.add_argument("--file", required=True, help="folded changelog file")
    extract.add_argument("--version", required=True, metavar="X.Y.Z")

    args = parser.parse_args(argv)
    if args.command == "fold":
        try:
            return cmd_fold(args.file, args.keep_version, args.fold_into)
        except ValueError as err:
            sys.exit(f"fold: {args.file}: {err}")
    return cmd_extract(args.file, args.version)


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]) or 0)
