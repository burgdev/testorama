// Testorama runtime environment (openspec: add-static-ui).
//
// This file ships in the dist VERBATIM — the bundler never processes it,
// and it is loaded by index.html BEFORE the app bundle. A deployment that
// serves it untouched gets the safe defaults: EMPTY values mean
// same-origin, the exact behavior of the UI embedded in the Go binary.
//
// The UI container image (docker/Dockerfile.ui) rewrites the @@…@@
// placeholders from container env at startup:
//
//   TESTORAMA_API_URL    → apiUrl     base of the JSON API (/api/v1/…)
//   TESTORAMA_REPORT_URL → reportUrl  base of the report + viewer mounts
//                                     (/testruns/…); defaults to apiUrl
//                                     because the mounts live on the API
//                                     server
//
// The reader (src/lib/runtimeEnv.ts) only accepts absolute http(s)
// values — anything else (empty string, an unrewritten placeholder) is
// treated as unset, i.e. same-origin. Split deployments additionally
// need CORS at the API edge; see docs/self-hosting/reverse-proxy/.
window.__TESTORAMA_RUNTIME_ENV__ = {
  apiUrl: '@@TESTORAMA_API_URL@@',
  reportUrl: '@@TESTORAMA_REPORT_URL@@',
}
