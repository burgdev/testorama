import { createApp } from 'vue'
import { createPinia } from 'pinia'
import App from './App.vue'
import { router } from './router'
import { patchThirdPartyAria } from './lib/a11y'
import { pageViewRoute } from './lib/analytics'
import { installLayers } from './composables/useLayerRouter'
import { ENTITY_CARDS } from './components/ui/entityCards'
import { entityCardRegistry } from './components/entity/registry'

// Layer 1+2 (Allure vars) first, then our brand seam + aliases + base.
// App.vue (shell layout) and router live beside this entry point.
import '@allurereport/web-components/index.css'
// Binary diet (openspec add-binary-diet): woff2-only latin+latin-ext
// faces, vendored in src/assets/fonts — replaces the four @fontsource
// imports that declared EVERY subset x woff2+woff.
import './styles/fonts.css'
import './styles/brand.css'
import './styles/tokens.css'
import './styles/base.css'

// Bootstrap (openspec add-pluggable-analytics ruling): the Sentry SDK
// init is the FIRST thing this entry does: before the app mounts, so
// unhandled exceptions + Vue error boundaries (render crashes included)
// are captured from the very first frame. The DSN arrives as a
// <meta name="testorama-errors-dsn"> tag injected into the shell by the
// server; absent → the errors module (and the Sentry chunk) never even
// loads: the compiled-in no-op, zero outbound requests.
async function bootstrap(): Promise<void> {
  const app = createApp(App).use(createPinia()).use(router)
  // THE entity-card registry (add-design-system S3, §3.5): provided
  // HERE at app root — never App.vue (zones.md's phase-C note) — so
  // ui/ never imports components/entity/ (the tier law, L5); the
  // styleguide provides its own FIXTURE registry above this one, and
  // without any provider TorEntityId's card action falls back to copy
  app.provide(ENTITY_CARDS, entityCardRegistry())
  // THE layer-stack router binding (add-design-system S2, §2.1/§7.3):
  // installed once, right here — never inside router/index.ts (OUT of
  // this change's zone) and never inside ui/ (the tier law keeps ui/
  // router-free). Creates #tor-toasts/#tor-live and installs the
  // synchronous history.state.position Back guard. Guard order note
  // (§7.3): installLoginDoorGuard (router/index.ts, module scope)
  // still sits AHEAD of this one — the one pre-existing exception.
  installLayers(router)
  const errorsDsn = document
    .querySelector('meta[name="testorama-errors-dsn"]')
    ?.getAttribute('content')
  if (errorsDsn) {
    try {
      const { initErrors } = await import('./lib/errors')
      initErrors(app, router, errorsDsn)
    } catch (err) {
      // A failed error-reporting load must never block first paint.
      console.warn('testorama: error tracking failed to initialize', err)
    }
  }
  app.mount('#app')
  // third-party ARIA patches (naive-ui's select loading role=img, P1-7)
  patchThirdPartyAria()
  // Analytics route tracking (add-pluggable-analytics): the ROUTE NAME,
  // never the resolved path; a no-op shim unless the server injected a
  // provider script into the shell <head>.
  router.afterEach(pageViewRoute)
}

void bootstrap()
