/**
 * The JS detector surface's product words and small laws (openspec
 * add-js-detector-runtime, Zone F). PURE functions: no Vue, no API. The
 * copy law lives here once: sentence case, no em dashes, the testrun /
 * testcase vocabulary, and THE PRODUCT-WORDS LAW (the dispatch): the
 * reader never meets "tier-0" or "generation" jargon. A tier is where a
 * detector applies (Org / Space / Project); a generation is a VERSION
 * of the code (the active version, a newer draft, an earlier one).
 *
 * The wording follows the docs guide (docs-site/docs/guides/
 * js-detectors.md), so the GUI and the documentation say the same thing:
 * a detector keys failures, a preview tries a draft on recent failures,
 * activation makes projects key their recent failures again.
 *
 * THE THREE ZERO CAUSES (the UX review's fix round): a preview whose
 * counts are all zero is one of three different drafts, and the wire
 * names which (n = keyed + errorCount + declinedCount, plus compileError):
 * one that does not COMPILE, one that FAILS on every result, one that
 * DECLINES everything. Each reads in its own words here; none of them
 * ever reads as the green "can be activated" verdict.
 */
import type { Detector, DetectorCapabilities, DetectorGenerationState, DetectorPreview, DetectorTier } from '@/api/types'

/** the plane order (outermost first): the listing's own order */
export const TIERS: readonly DetectorTier[] = ['org', 'space', 'project']

export const TIER_LABEL: Record<DetectorTier, string> = {
  org: 'Org',
  space: 'Space',
  project: 'Project',
}

/** the type name's first letter of a sentence that follows a label */
const lowerFirst = (s: string): string => (s ? s[0]!.toLowerCase() + s.slice(1) : s)

/** where a tier's detector applies, in product words */
export function tierReach(tier: DetectorTier): string {
  switch (tier) {
    case 'org':
      return 'Every project in this organization.'
    case 'space':
      return 'Every project in the space this project belongs to.'
    case 'project':
      return 'This project alone.'
  }
}

/** who may author the tier (the 403's law, in product words) */
export function tierAuthor(tier: DetectorTier): string {
  switch (tier) {
    case 'org':
      return 'Only the org owner writes org detectors.'
    case 'space':
      return 'Only a space admin who sees every project of the space unfiltered writes space detectors.'
    case 'project':
      return 'A project maintainer or admin writes project detectors.'
  }
}

/** a tier the caller may NOT author, said beside the picker (the disabled
 *  option's reason, visible without a tooltip) */
export function tierLockedCopy(tier: DetectorTier): string {
  return `${TIER_LABEL[tier]}: ${lowerFirst(tierAuthor(tier))}`
}

/** the tiers the caller may author, in plane order */
export function authorableTiers(caps: DetectorCapabilities | null | undefined): DetectorTier[] {
  if (!caps) return []
  return TIERS.filter((t) => (t === 'org' ? caps.org : t === 'space' ? caps.space : caps.project))
}

/** the tier a NEW detector starts on: the NARROWEST one the caller may
 *  author (the UX review's fix round: the widest reach is never the
 *  default, above all from a project's settings page) */
export function defaultTier(caps: DetectorCapabilities | null | undefined): DetectorTier {
  return authorableTiers(caps).at(-1) ?? 'project'
}

/** the type name of a tier + slug: js:<g|s|p>.<slug> */
const TIER_LETTER: Record<DetectorTier, string> = { org: 'g', space: 's', project: 'p' }

export function detectorType(tier: DetectorTier, slug: string): string {
  return `js:${TIER_LETTER[tier]}.${slug}`
}

/** the slug's grammar (the server's jsdetector.slugRe): a lowercase kebab
 *  segment, an alphanumeric head, at most 64 characters, no dots */
const SLUG_RE = /^[a-z0-9][a-z0-9-]{0,63}$/

/** the slug's problem in product words ('' when lawful) */
export function slugProblem(slug: string): string {
  if (slug === '') return 'Give the detector a slug. It becomes the end of the type name.'
  if (slug.length > 64) return 'The slug is at most 64 characters.'
  if (slug.includes('.')) return 'The slug has no dots: it names exactly one detector.'
  if (!/^[a-z0-9]/.test(slug)) return 'The slug starts with a lowercase letter or a digit.'
  if (!SLUG_RE.test(slug)) return 'Use lowercase letters, digits and hyphens only.'
  return ''
}

/** a slug proposed from a name (the author may edit it before saving) */
export function slugFromName(name: string): string {
  return name
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '')
    .replace(/^([a-z0-9])/, '$1')
    .slice(0, 64)
    .replace(/-+$/g, '')
}

/** the code cap in bytes (the server's jsdetector.MaxCodeBytes) */
export const MAX_CODE_BYTES = 64 * 1024
const encoder = new TextEncoder()

/** a string's UTF-8 size (the cap counts bytes, not characters) */
export function byteLength(text: string): number {
  return encoder.encode(text).length
}

/** the code's problem in product words ('' when lawful) */
export function codeProblem(code: string): string {
  if (code.trim() === '') return 'Write the detector: a global function named key.'
  const bytes = byteLength(code)
  if (bytes > MAX_CODE_BYTES) return `The script is ${bytes.toLocaleString()} bytes. The cap is ${MAX_CODE_BYTES.toLocaleString()}.`
  return ''
}

/** a row's lifecycle, read from its two generation handles */
export type DetectorLifecycle = 'draft' | 'active' | 'active-with-draft'

export function lifecycleOf(row: Pick<Detector, 'activeGenerationId' | 'draftGenerationId'>): DetectorLifecycle {
  if (row.activeGenerationId && row.draftGenerationId) return 'active-with-draft'
  if (row.activeGenerationId) return 'active'
  return 'draft'
}

export function lifecycleLabel(lifecycle: DetectorLifecycle): string {
  switch (lifecycle) {
    case 'draft':
      return 'Draft, never activated'
    case 'active':
      return 'Active'
    case 'active-with-draft':
      return 'Active, newer draft waiting'
  }
}

/** the kill switch's reason: what happened and what to do next. The
 *  listing carries the switch (capabilities.runtime), so the note shows
 *  from the start; a write's 409 js_detectors_off is the fallback when a
 *  listing carried none. RUNTIME_OFF_SHORT rides a failed action's toast
 *  ("Detector not created: …"); the section's note adds what stays true
 *  meanwhile (the list is readable). */
export const RUNTIME_OFF_SHORT = 'JS detectors are off on this server. An operator turns them on with triage.js_detectors.'
export const RUNTIME_OFF_REASON = `${RUNTIME_OFF_SHORT} What is here stays readable.`

/** the off state's read-only verb: the same dialog, nothing writable */
export const VIEW_WHILE_OFF_TITLE = 'View the detector and its code. JS detectors are off, so nothing can be changed here.'

/** the delete confirm's consequence (the inline two-step) */
export function deleteCopy(row: Pick<Detector, 'name' | 'type'>): string {
  return `Delete ${row.name}? New failures stop matching it and the type name ${row.type} frees for a new detector. Results it grouped before keep their groups. The code history stays as a record.`
}

/** the activate confirm's consequence (the dialog). THE POLICY CONDITION
 *  COMES FIRST (the UX review's fix round): activation changes which
 *  version a policy uses, and only a project whose policy lists the
 *  detector keys anything again. The ask never promises the effect. */
export function activateCopy(row: Pick<Detector, 'type' | 'activeGenerationId'>): string {
  const head = `This version becomes the one every policy that lists ${row.type} uses.`
  const stand = row.activeGenerationId ? ' It replaces the version that is active now.' : ' This is its first active version.'
  return `${head}${stand} Projects whose policy lists it key their recent failures again in the background. No policy lists it, no effect.`
}

/** the staleness re-check, surfaced before the act (the spec: "the
 *  activate flow with the staleness re-check surfaced") */
export const ACTIVATION_RECHECK_NOTE =
  'Your authorship is checked again when you activate. If your access to this scope changed since the draft was saved, the draft stays a draft and nothing goes live.'

/** the guide's section that explains the step an activation leaves
 *  (docs-site/docs/guides/js-detectors.md: "## Add the detector to a
 *  policy"; the Docusaurus heading id). Since add-policy-picker the
 *  activation result leads into the detection policy EDITOR (the in-app
 *  link below); the anchor stays the editor's own help link and the
 *  copy spec's pin (the heading is byte-unchanged) */
export const POLICY_GUIDE_ANCHOR = 'add-the-detector-to-a-policy'
export const POLICY_GUIDE_LINK_TEXT = 'Add the detector to a policy'

/** the activation result's link into the policy editor (add-policy-picker
 *  §6): the author's loop closes in the app. The text says which step is
 *  left: nobody's policy lists the type yet (add it here), or projects
 *  already key under it (check this one). Activation itself ticks
 *  nothing: the editor lands on the row and the user ticks and saves */
export const POLICY_LINK_TEXT_ADD = "Add it to this project's policy"
export const POLICY_LINK_TEXT_CHECK = "Check this project's policy"
export function policyLinkText(reseedProjects: number): string {
  return reseedProjects <= 0 ? POLICY_LINK_TEXT_ADD : POLICY_LINK_TEXT_CHECK
}

/** the activation's result, from the structured answer (never the server's
 *  raw message: it carries an em dash and re-seed jargon) */
export function activatedCopy(row: Pick<Detector, 'name' | 'type'>, reseedProjects: number): string {
  if (reseedProjects <= 0) {
    return `${row.name} is active. No project lists ${row.type} in its policy yet, so nothing is keyed again until one does.`
  }
  let projects = `${reseedProjects.toLocaleString()} projects under this organization key`
  if (reseedProjects === 1) projects = '1 project under this organization keys'
  return `${row.name} is active. ${projects} recent failures again in the background.`
}

/** the result's next step, the lead-in to the policy editor's link (the
 *  link itself is markup: policyLinkText). The lead-in's "it" is the
 *  detector the line above names (activatedCopy), so the row itself is
 *  not read here; the parameter stays for the call site's shape */
export function activatedFollowUp(_row: Pick<Detector, 'type'>, reseedProjects: number): string {
  if (reseedProjects <= 0) return `To make it key anything, add it to this project's policy:`
  return `Projects whose policy lists it key recent failures again. For this project:`
}

// ── the preview, in words ────────────────────────────────────────────

/** how many window results got a key (the wire's tally: every result is
 *  keyed, declined or errored) */
export function keyedCount(preview: Pick<DetectorPreview, 'n' | 'errorCount' | 'declinedCount'>): number {
  return Math.max(0, preview.n - preview.errorCount - preview.declinedCount)
}

/** which of the zero causes a preview is: null when some result got a key
 *  (or nothing was tried) */
export type ZeroCause = 'compile' | 'failed' | 'declined' | 'mixed'

export function zeroCause(preview: Pick<DetectorPreview, 'n' | 'errorCount' | 'declinedCount' | 'compileError'>): ZeroCause | null {
  if (preview.n <= 0 || keyedCount(preview) > 0) return null
  if (preview.compileError) return 'compile'
  if (preview.errorCount > 0 && preview.declinedCount > 0) return 'mixed'
  return preview.errorCount > 0 ? 'failed' : 'declined'
}

/** the compile verdict: the server's refusal, with nothing run */
export const COMPILE_HEADLINE = 'The script does not compile, so the server refused it and nothing ran.'

/** a draft that ran and FAILED on every result (or declined and failed on
 *  all of them): nothing can be grouped yet */
export function failedAllCopy(preview: Pick<DetectorPreview, 'n' | 'errorCount' | 'declinedCount'>): string {
  const { n, errorCount, declinedCount } = preview
  const count = n.toLocaleString()
  if (declinedCount > 0) {
    // failed on some, answered nothing for the rest: none got a key
    const failed = errorCount === 1 ? 'failed on 1' : `failed on ${errorCount.toLocaleString()}`
    if (n === 1) return 'No result got a key. The script failed on the only result tried, so there is nothing to compare.'
    return `No result got a key. The script ${failed} of the ${count} results and answered nothing for the rest, so there is nothing to compare.`
  }
  const all = n === 1 ? 'the only result tried' : `all ${count} results`
  return `The script failed on ${all}, so nothing can be grouped yet.`
}

/** a draft that DECLINED every result: a lawful answer, nothing to compare */
export function declinedAllCopy(preview: Pick<DetectorPreview, 'n'>): string {
  return preview.n === 1
    ? 'No result got a key. The script answered nothing for the only result tried, so there is nothing to compare.'
    : `No result got a key. The script answered nothing for all ${preview.n.toLocaleString()} results, so there is nothing to compare.`
}

/** how the window was tried (the count rides the figure beside it: the
 *  sentence never repeats a number) */
export function previewWindowCopy(): string {
  return 'Every result is tried twice: in the order they failed, then shuffled.'
}

/** what the counts compare against */
export function baselineCopy(preview: Pick<DetectorPreview, 'baseline'>): string {
  return preview.baseline === 'active'
    ? 'Counted against the version that is active now.'
    : 'Counted against each result on its own, as before a first active version.'
}

/** what the preview will do (the panel before any answer) */
export const PREVIEW_IDLE_COPY =
  'Preview tries the saved draft on this project\'s most recent failed results, twice, and shows how they would group.'

/** the same panel when there is no draft and nothing typed: the shown code
 *  IS the active version (after an activation), and the sentence says so
 *  instead of promising a draft that does not exist */
export const PREVIEW_IDLE_NOTHING_COPY =
  'This code is the active version, so there is nothing to preview. Edit it and save a draft to see how the change would group.'

/** the preview's headline: what the counts mean, in product words */
export function previewHeadline(preview: Pick<DetectorPreview, 'n' | 'baseline' | 'mergeCount' | 'splitCount'>): string {
  const { n, mergeCount, splitCount } = preview
  if (n === 0) return 'No failed results in this project to try the script on.'
  if (preview.baseline !== 'active') {
    if (mergeCount === 0) return 'No two results share a key.'
    return mergeCount === 1 ? '1 result joins a group.' : `${mergeCount.toLocaleString()} results join a group.`
  }
  // each count reads as a whole sentence on its own (either may be zero)
  const bits: string[] = []
  if (mergeCount > 0) bits.push(mergeCount === 1 ? '1 result now groups with others it was apart from' : `${mergeCount.toLocaleString()} results now group with others they were apart from`)
  if (splitCount > 0) bits.push(splitCount === 1 ? '1 result that was together with others now stands apart' : `${splitCount.toLocaleString()} results that were together with others now stand apart`)
  // MEASURED ON THE REAL WIRE: the server counts a move only for a result
  // the active version KEYED; one it left without a key joins or leaves a
  // group uncounted. Zero is therefore "no counted move", never "same
  // grouping": the sample groups say what the draft does.
  if (bits.length === 0) return 'No result the active version keyed changes group. Results it left without a key are not counted: the sample groups show what this draft does.'
  return `${bits.join(' and ')}.`
}

/** the results the script failed on or left alone while OTHERS got a key
 *  (what happens to them: the built-in signature groups them instead).
 *  One result is "it", never "them" (the opus re-check's P2). */
export function outcomeCopy(preview: Pick<DetectorPreview, 'errorCount' | 'declinedCount'>): string {
  const e = preview.errorCount
  const d = preview.declinedCount
  const results = (k: number) => (k === 1 ? '1 result' : `${k.toLocaleString()} results`)
  const instead = (k: number) => `The built-in signature groups ${k === 1 ? 'it' : 'them'} instead.`
  if (e > 0 && d > 0) return `The script failed on ${results(e)} and gave no key for ${d === 1 ? '1 more' : `${d.toLocaleString()} more`}. The built-in signature groups them instead.`
  if (e > 0) return `The script failed on ${results(e)}. ${instead(e)}`
  if (d > 0) return `The script gave no key for ${results(d)}. ${instead(d)}`
  return ''
}

/** the verdict of a clean preview: only when some result got a key (a
 *  preview where nothing got a key NEVER shows the green verdict). With
 *  failures OR declined results beside the keys the sentence says the two
 *  runs agreed, never "every result the same key": that wording
 *  overclaimed beside an outcome line that says 7 of 8 got no key (the
 *  opus re-check's P2). Only a preview where every result got a key
 *  reads "every result the same key". */
export function previewVerdictCopy(preview: Pick<DetectorPreview, 'n' | 'errorCount' | 'declinedCount'>): string {
  if (preview.n === 0 || keyedCount(preview) === 0) return ''
  if (preview.errorCount > 0 || preview.declinedCount > 0) return 'The shuffled run agreed with the first run on every result, so the script can be activated.'
  return 'The shuffled run gave every result the same key. The script reads nothing that changes with batch order, so it can be activated.'
}

/** the failed verdict's jump (the compile refusal has its own button:
 *  its message and position in one line). A RUNNING script's failure
 *  quotes the engine's sentence above the button, so the button carries
 *  the position alone, in the panel's words (the sibling verb: "Go to
 *  the problems"). */
export function locateLineCopy(line: number, column: number): string {
  return `Go to line ${line.toLocaleString()}, column ${column.toLocaleString()}`
}

/** the client lint's verdict on the saved draft, said in the panel: the
 *  server refuses a script with a problem (errors say what happened) */
export function clientProblemsCopy(count: number): string {
  const problems = count === 1 ? '1 problem' : `${count.toLocaleString()} problems`
  const them = count === 1 ? 'it is' : 'they are'
  return `The lint marks ${problems} in this script. The server refuses it until ${them} fixed.`
}

/** the verdict of a mismatching preview (the 422) */
export const MISMATCH_HEADLINE = 'This script reads something that changes with batch order. It cannot be activated until it is fixed.'

export const MISMATCH_GUIDANCE =
  'A detector sees one result at a time. It must not read its position in a batch, keep state from an earlier result, or use the clock or randomness. Fix the script and preview again.'

/** the rate limit's copy (the 429); `seconds` is the server's Retry-After */
export function rateLimitedCopy(seconds: number): string {
  return seconds > 0
    ? `Another preview for this organization is running. One runs at a time; this one can retry in ${seconds}s.`
    : 'Another preview for this organization is running. One runs at a time.'
}

/** the sample group's flag, in words */
export function sampleFlag(group: Pick<DetectorPreview['samples'][number], 'merge' | 'split'>): string {
  if (group.merge) return 'Grouped together'
  if (group.split) return 'Split apart'
  return ''
}

// ── the editor's wait reasons (a disabled verb's title) ──────────────

/** what holds Activate back */
export type ActivationWait = 'saving' | 'unsaved' | 'no-draft' | 'problems' | 'mismatch' | 'compile' | 'failed-all'

/** the Activate verb's reason while it waits: what happened and what to do
 *  next. A draft KNOWN BAD (the lint's problems, a 422, a compile failure,
 *  a preview that failed on every result) stays gated until it is fixed
 *  and previewed again; a draft never previewed is not gated. */
export function activateWaitCopy(wait: ActivationWait, count = 0): string {
  switch (wait) {
    case 'saving':
      return 'Saving…'
    case 'unsaved':
      return 'Save the draft first.'
    case 'no-draft':
      return 'This code is the active version. Edit it and save a draft to activate a change.'
    case 'problems':
      return count === 1
        ? 'The script has 1 problem the server would refuse. Fix it and save.'
        : `The script has ${count.toLocaleString()} problems the server would refuse. Fix them and save.`
    case 'mismatch':
      return 'The shuffled run disagreed with the first run. Fix the script and preview again before activating.'
    case 'compile':
      return 'The script does not compile. Fix it and preview again.'
    case 'failed-all':
      return 'The script failed on every result in the preview. Fix it and preview again.'
  }
}

/** the Activate verb's title when it is ready */
export function activateReadyCopy(name: string, previewed: boolean): string {
  return `Make this draft the active version of ${name}.${previewed ? '' : ' It has not been previewed yet.'}`
}

/** the Preview verb's reason when there is nothing to run */
export const PREVIEW_NOTHING_TITLE = 'Nothing to preview: this code is the active version. Edit it to make a draft.'

/** the Preview verb's label: the save is never a surprise (the ruling) */
export function previewVerbCopy(willSave: boolean): string {
  return willSave ? 'Save and preview' : 'Preview'
}

// ── the code history ─────────────────────────────────────────────────

/** a version's state in the trail. Every version that is not the one
 *  active now and not the waiting draft reads EARLIER: a draft that was
 *  superseded before it ever went live was never "retired" (the fact
 *  column says when it was replaced). */
export function trailStateLabel(state: DetectorGenerationState): string {
  if (state === 'active') return 'Active now'
  if (state === 'draft') return 'Draft'
  return 'Earlier'
}

/** the strip over the editor while an earlier version is viewed */
export function viewingVersionCopy(version: { state: string; codeHashPrefix: string; fact: string }): string {
  return version.state === 'active'
    ? `Viewing the version that is active now (${version.codeHashPrefix}), ${version.fact}.`
    : `Viewing an earlier version (${version.codeHashPrefix}), ${version.fact}.`
}

/** the code history's short hash of a full one (the wire's row carries the
 *  whole sha256; the trail shows the first 8 characters, as the server's
 *  CodeHashPrefix does) */
export function shortHash(hash: string | undefined): string {
  return hash ? hash.slice(0, 8) : ''
}
