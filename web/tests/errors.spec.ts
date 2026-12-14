/**
 * Error-tracking init (lib/errors.ts) hardening (fix-round):
 * 1. The @sentry/vue 11.x DEFAULT integrations carry nothing session-,
 *    tracing- or replay-shaped (error events only: the telemetry law).
 * 2. beforeSend strips every path-shaped field (request URL with
 *    project/run ids, breadcrumbs) before anything reaches a transport:
 *    the ROUTE NAME is the only navigation datum that survives.
 * The SDK is initialized against a RECORDING transport (vi.mock wraps
 * init and injects it): nothing leaves the test, and the envelope the
 * transport sees is the post-beforeSend truth.
 */
import { describe, it, expect, vi } from 'vitest'
import { createApp } from 'vue'
import { createRouter, createMemoryHistory, type Router } from 'vue-router'

// The SDK's public surface does not re-export the Envelope/Transport
// types in this generation: structural shapes at the seam.
interface SentEnvelope {
  body?: unknown
}
type ActualInitOptions = NonNullable<Parameters<typeof import('@sentry/vue').init>[0]>

// Hoisted recording state: the mock factory runs before imports.
const sent: SentEnvelope[] = []
vi.mock('@sentry/vue', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@sentry/vue')>()
  return {
    ...actual,
    init: (options: Parameters<typeof actual.init>[0]) =>
      actual.init({
        ...options,
        dsn: 'http://publickey@127.0.0.1:9/1', // never dialed: the transport below records
        transport: () =>
          ({
            send: (request: SentEnvelope) => {
              sent.push(request)
              return Promise.resolve({ statusCode: 200 })
            },
            flush: () => Promise.resolve(true),
          }) as unknown as ReturnType<NonNullable<ActualInitOptions['transport']>>,
      }),
  }
})

// Imported AFTER the mock registration (vitest hoists vi.mock anyway).
const Sentry = await import('@sentry/vue')
const { initErrors } = await import('@/lib/errors')

function freshRouter(): Router {
  return createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/projects/:project/testruns/:id/report', name: 'testrun-report', component: { render: () => null } },
    ],
  })
}

function boot(dsn = 'http://publickey@127.0.0.1:9/1') {
  sent.length = 0 // shared recording state: each test starts clean
  const app = createApp({ render: () => null })
  const router = freshRouter()
  initErrors(app, router, dsn)
  return { app, router }
}

describe('error tracking init (lib/errors.ts)', () => {
  it('ships no session/tracing/replay integrations (error events only)', () => {
    const { app } = boot()
    const client = Sentry.getClient()
    expect(client).toBeTruthy()
    const integrations = (client?.getOptions()?.integrations ?? []) as Array<{ name?: string }>
    const names = integrations.map((i) => i.name ?? '')
    expect(names.length).toBeGreaterThan(0) // the defaults DID resolve
    for (const name of names) {
      expect(
        name,
        `integration "${name}" violates the telemetry law (no sessions, replays, tracing, router instrumentation)`,
      ).not.toMatch(/session|replay|tracing|router|feedback/i)
    }
    app.unmount()
  })

  it('beforeSend strips request URLs + breadcrumbs; the route NAME survives', async () => {
    const { app, router } = boot()
    app.unmount()
    // Land on the report route so currentRoute carries its NAME.
    await router.push('/projects/acme/testruns/9/report')
    Sentry.captureEvent({
      message: 'redact-me',
      request: { url: 'http://localhost/projects/acme/testruns/9/report' },
      breadcrumbs: [{ type: 'navigation', data: { from: '/projects/acme', to: '/projects/acme/testruns/9' } }],
    } as Parameters<typeof Sentry.captureEvent>[0])
    await Sentry.flush(3000)
    expect(sent.length).toBeGreaterThan(0)
    const raw = JSON.stringify(sent)
    expect(raw).toContain('redact-me')
    expect(raw).toContain('testrun-report') // the ROUTE NAME tag survives
    expect(raw).not.toContain('/projects/acme') // paths never leave
    expect(raw).not.toContain('breadcrumbs')
    expect(raw).not.toContain('"request"')
  })

  it('an empty DSN is a true no-op: no client is created at all', () => {
    sent.length = 0
    const before = Sentry.getClient()
    const app = createApp({ render: () => null })
    const router = freshRouter()
    expect(() => initErrors(app, router, '')).not.toThrow()
    expect(Sentry.getClient()).toBe(before) // nothing was initialized
    expect(sent.length).toBe(0)
    app.unmount()
  })
})
