/** Module shim for .vue imports under classic TS tooling; vue-tsc
 *  understands SFCs natively, but editors/linters using the plain TS
 *  server need this ambient declaration. The props type is an index
 *  signature on purpose: `object` made the plain TS server reject every
 *  prop on every mounted component in every spec (TS 2353). */
declare module '*.vue' {
  import type { DefineComponent } from 'vue'
  const component: DefineComponent<Record<string, unknown>, object, unknown>
  export default component
}
