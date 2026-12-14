/**
 * The detector editor's starter script and its one-line contract (openspec
 * add-js-detector-runtime, Zone F). The starter is the docs guide's own
 * shape in miniature (docs/guides/js-detectors.md, "Write a detector"):
 * one global `key(result)`, the result arriving as a JSON string, a
 * string out, nothing else read. An empty editor opens on it so the first
 * save already previews clean.
 */

/** the contract under the editor: what `key` receives and answers. */
export const DETECTOR_CONTRACT =
  'The server calls key(result) once per failing result. The result arrives as a JSON string (status, message, trace, stable_key). Return a string: results with the same key form one group. Return nothing to leave a result alone.'

/** the editor's own hint, the contract line's last sentence while the code
 *  can be EDITED (the UX review's ruling): the keys are bound in
 *  TorCodeEditor, so the hint never promises what the field does not do.
 *  A read-only view has no keys to name, so the hint is not shown there
 *  (the opus re-check's P2: it showed in the off state's View and in an
 *  earlier version). */
export const DETECTOR_KEYS_HINT = 'Ctrl+] indents a line and Ctrl+[ outdents it.'

export const STARTER_CODE = `// Key a failure by the shape of its first message line.
// The same input must always give the same key: no clock, no
// randomness, no state from an earlier result.
function key(result) {
  const r = JSON.parse(result);
  const head = String(r.message || '')
    .split('\\n')[0]
    .replace(/\\d+/g, '#');
  return head ? r.status + '|' + head : '';
}
`
