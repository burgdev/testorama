import { createApp } from 'vue'
import { createPinia } from 'pinia'
import App from './App.vue'
import { router } from './router'
import { patchThirdPartyAria } from './lib/a11y'

// Layer 1+2 (Allure vars) first, then our brand seam + aliases + base.
// App.vue (shell layout) and router live beside this entry point.
import '@allurereport/web-components/index.css'
import '@fontsource/ibm-plex-sans/400.css'
import '@fontsource/ibm-plex-sans/500.css'
import '@fontsource/ibm-plex-sans/600.css'
import '@fontsource/jetbrains-mono/400.css'
import './styles/brand.css'
import './styles/tokens.css'
import './styles/base.css'

const app = createApp(App).use(createPinia()).use(router)
app.mount('#app')
// third-party ARIA patches (naive-ui's select loading role=img, P1-7)
patchThirdPartyAria()
