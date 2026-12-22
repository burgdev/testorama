/**
 * THE VIEWER-COOKIE WORLD, STATED OR SKIPPED (openspec
 * fix-viewer-cookie-journey-world): the facts the hand-run recipe writes
 * (web/tests/journey/viewer-cookie-recipe.sh serve →
 * .journey-viewer/world.json: the run id, the attachment hash, a result
 * id), read by the three cells of the P0 (fix-report-viewer-session-cookie:
 * viewerCookie.e2e.ts, viewerCookieLoop.e2e.ts).
 *
 * WHEN THE FILE IS ABSENT the cell ends as a SKIP that names the world and
 * the recipe — the settings-detection-policy-plugins precedent: every way a
 * journey cannot run ends in a skip that says why, never a throw. The
 * seeded journey gate (`just journey`: an auth=none server without an
 * issuer) carries no such world, so it reports these three cells as skips;
 * the cells RUN under their own recipe (`just journey-viewer-cookie`:
 * auth=keys, the loopback IdP stub as the issuer, the seeded run), which
 * ci.yaml's tier-3 tail runs on every push to main.
 */
import { existsSync, readFileSync } from 'node:fs'
import { join } from 'node:path'
import { test, expect } from './helpers'

export interface ViewerCookieWorld {
  run: string
  hash: string
  result: string
}

/** the recipe's state directory sits at the repository root (the cells run from web/) */
function worldFile(): string {
  return join(process.cwd(), '..', '.journey-viewer', 'world.json')
}

/** the world the recipe stated — or the cell skips, naming the world and the recipe */
export function viewerCookieWorld(): ViewerCookieWorld {
  const file = worldFile()
  if (!existsSync(file)) {
    test.skip(
      true,
      'this journey needs the viewer-cookie recipe\'s world (a logged-in server and the loopback identity provider): run just journey-viewer-cookie first (web/tests/journey/viewer-cookie-recipe.sh serve writes .journey-viewer/world.json)',
    )
    throw new Error('unreachable: test.skip did not stop the journey (the viewer-cookie world is absent)')
  }
  const facts = JSON.parse(readFileSync(file, 'utf8')) as ViewerCookieWorld
  expect(facts.run, 'the recipe must have seeded the world (viewer-cookie-recipe.sh serve)').toBeTruthy()
  return facts
}
