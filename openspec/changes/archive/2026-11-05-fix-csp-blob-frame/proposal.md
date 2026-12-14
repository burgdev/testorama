# CSP: allow blob: in frame-src for the sandboxed HTML-attachment viewer

## Why

The user hit: "Framing 'blob:http://127.0.0.1:8670/87370bae-...' violates
the following Content Security Policy directive: \"frame-src 'self'\". The
request has been blocked." The HTML-attachment viewer renders untrusted
HTML in a SANDBOXED iframe (no allow-same-origin; scripts blocked unless
the user opts in) via an object URL (AttachmentChip, BareAttachmentView)
— the shell CSP's frame-src lacked blob:, so every HTML attachment
rendered blank.

## What Changes

1. The shell CSP (routes_ui.go serveUIFile): `frame-src 'self' blob:` —
   safe because the iframe sandbox keeps the blob origin-less (the
   frame cannot reach the parent regardless).
2. TestUIShell pins the token (the shell-CSP regression guard).

## Tasks

- [x] 1. frame-src carries blob: + the TestUIShell pin
- [x] 2. Gates: TestUIShell green, build clean
