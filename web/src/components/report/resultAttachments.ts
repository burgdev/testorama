/**
 * THE ONE READING OF A RESULT'S ATTACHMENTS (R3): an attachment has one
 * place on Results, its step, or the end of the Test body when it is the
 * result's own. The body's rows, its counter and the Attachments tab all
 * read this, so the three never disagree.
 *
 * The document repeats every step attachment at the end of the body; those
 * repeats are dropped here, matched by id AND name. By id alone would be
 * wrong: the id names the bytes, and two attachments may share them. What
 * the client cannot tell apart (one name and one content owned by a step
 * and by the result) shows at the step.
 */
import type { ResultDetail, ViewerAttachmentLink, ViewerStep } from '@/api/types'

/** where an attachment was taken, in run order */
export type AttachmentOrigin = 'setup' | 'body' | 'result' | 'teardown'

export const ORIGIN_LABEL: Record<AttachmentOrigin, string> = {
  setup: 'Set up',
  body: 'Test body',
  result: 'Test result',
  teardown: 'Tear down',
}

export interface PlacedAttachment {
  link: ViewerAttachmentLink
  origin: AttachmentOrigin
}

export interface ResultAttachments {
  /** the Test body's first-level rows: its steps, then the result's own
   *  attachments */
  bodyRows: ViewerStep[]
  /** every attachment once per place, in run order */
  placed: PlacedAttachment[]
}

const isAttachment = (s: ViewerStep) => s.type === 'attachment' && !!s.link

const pairOf = (link: ViewerAttachmentLink) => `${link.id}\u0000${link.name}`

/** the attachments the steps hold, depth first: the order they are read in */
function heldBy(steps: ViewerStep[]): ViewerAttachmentLink[] {
  return steps.flatMap((s) => (isAttachment(s) ? [s.link!] : heldBy(s.steps ?? [])))
}

export function resultAttachments(doc: ResultDetail | null | undefined): ResultAttachments {
  const root = doc?.steps ?? []
  const steps = root.filter((s) => !isAttachment(s))
  const setup = heldBy(doc?.setup ?? [])
  const body = heldBy(steps)
  const teardown = heldBy(doc?.teardown ?? [])

  const atStep = new Set([...setup, ...body, ...teardown].map(pairOf))
  const own = root.filter((s) => isAttachment(s) && !atStep.has(pairOf(s.link!)))
  // one the document lists but carries at no row still gets its own
  const rowed = new Set([...atStep, ...own.map((s) => pairOf(s.link!))])
  for (const { link } of doc?.attachments ?? []) {
    if (rowed.has(pairOf(link))) continue
    rowed.add(pairOf(link))
    own.push({ type: 'attachment', name: link.name, link })
  }

  const from = (origin: AttachmentOrigin, links: ViewerAttachmentLink[]) =>
    links.map((link) => ({ link, origin }))
  return {
    bodyRows: [...steps, ...own],
    placed: [
      ...from('setup', setup),
      ...from('body', body),
      ...from('result', own.map((s) => s.link!)),
      ...from('teardown', teardown),
    ],
  }
}
