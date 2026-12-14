/**
 * TorInput's types — moved out of the SFC by fix-micro-2026-12-06
 * (item 14): a plain TypeScript server cannot see an SFC's NAMED exports
 * (the `*.vue` shim, `src/shims-vue.d.ts`, declares the default alone),
 * so they live in this sibling module, where every language tool resolves
 * them; the SFC imports and re-exports them. Types only: nothing here
 * runs.
 */

/** the native types this field renders: text-like only. A checkbox, a
 *  radio or a button is not a text field and never wears the law. */
export type TorInputType = 'text' | 'search' | 'url' | 'tel' | 'email' | 'password' | 'number'
