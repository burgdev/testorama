/** Module shim for .vue imports under classic TS tooling; vue-tsc
 *  understands SFCs natively, but editors/linters using the plain TS
 *  server need this ambient declaration. */
declare module '*.vue' {
  import type { DefineComponent } from 'vue'
  const component: DefineComponent<object, object, unknown>
  export default component
}
