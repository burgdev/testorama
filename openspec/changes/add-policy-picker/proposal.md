# The policy picker: the authoring loop's missing half

## Why (the owner, 2026-11-26, verbatim: "1. Add it")

The JS detector GUI's final UX review ruled: "A detector does nothing
until a policy names its type, and `fingerprint_policy` has no GUI. So
a user can author and activate a detector in the browser and then needs
the API to make it do anything." The authoring loop has a hole: the
last step — telling a project which detectors run — lives only in the
settings API and the YAML. This change closes the loop.

## What changes

1. THE DETECTION POLICY EDITOR — a new section in the project settings
   (and the space/org planes where the policy planes allow): the
   `fingerprint_policy` value edited as a form, never raw JSON:
   - **Enabled types** as a checklist: the four built-in windows
     (top, bottom, case_top, case_bottom; assertion_strict opt-in) +
     every custom pattern + every JS detector the vantage may use
     (the detectors table's live rows for this org/space/project —
     `GET /detectors`'s list; a detector of a tier the plane may not
     name is shown disabled with the reason, the plane grammar: the
     instance plane rejects `js:*`, the org plane lists `js:g.*` only,
     `js:s.*` at space+project, `js:p.*` own-project).
   - **Primary / fallback / suggest** as three selects over the enabled
     set (the detection policy's chain), with the live "what happens"
     sentence: "Failures try X first; if X declines, Y; a miss opens a
     suggestion" — the product-words law.
   - **Per-type ordering** (priority) where the policy has order.
2. THE SAVE: through the existing `PUT /settings` with the
   `fingerprint_policy` key — the save-time hook (`jsPolicyHook`) stays
   the one validator: the cross-org 400, the plane grammar, the kill
   switch never consulted (table-based) — the editor surfaces the
   hook's refusal as an inline error naming the entry.
3. THE ACTIVATION HANDOFF: the detector GUI's activate result links to
   this editor pre-focused on the new detector's row ("Add it to this
   project's policy" — one click from the result), replacing the
   docs-only stopgap; the guide's "Add the detector to a policy"
   section becomes the editor's own help.
4. THE READ MODEL: `GET /settings` already returns the policy; the
   editor reads it, the detectors list, and the policy planes' defaults
   to show the INHERITED state honestly ("This project inherits the
   space's policy" with the effective values; an override clears it).
5. THE LAWS: the settings shell's existing sections' shape (the
   settings redesign R1's compact rules, the 640 breakpoint), the
   ui/ primitives, the copy laws, the ghost language; the editor is a
   SETTINGS zone surface (zones.md) and follows the S7-empty ratchet.

## The oracle

The loop closes end-to-end in the browser: create a detector → draft →
preview → activate → the result's link lands in the policy editor with
the row focused → tick it → save → the next failure's fact stores
under the detector's key (the IT on the real sandbox). The plane
grammar's refusals surface inline (the cross-org 400, the instance plane
rejecting js:*). The inherited state reads honestly. The 12px floor,
both themes, 390 and 1440 — the opus UX review live.
