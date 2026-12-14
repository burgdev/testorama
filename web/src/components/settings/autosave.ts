/**
 * The autosave write queue (add-ui-page-anatomy, design 10: the owner's
 * "Autosave", 2026-12-02). A standing setting's change writes at once: a
 * select or a toggle on its change, a text field on its commit (the
 * native `change` event: blur or Enter), never per keystroke. The forms
 * of the Settings family share two rules, kept here so no form invents
 * its own:
 *
 *   ONE WRITE AT A TIME. A change while a write is in flight does not
 *   start a second one beside it (two PUTs of one resource race on the
 *   wire, and the later answer could land first). The LAST change is
 *   held and written when the current write settles; the held write
 *   composes its body when it RUNS, so it carries every change made
 *   meanwhile (the state it reads is the latest, never a snapshot).
 *   THE LAST HELD WRITE IS THE ONE THAT RUNS: a write composing only its
 *   caller's own field drops another field's held change (compose from
 *   EVERY dirty draft, or hold one write per key).
 *
 *   THE CLIENT'S GATE IS RE-CHECKED WHEN THE WRITE RUNS. A write that
 *   composes its body from the live state reads what the user typed
 *   meanwhile; a value the client's check refuses, committed after the
 *   write was enqueued, is never written by it. So every such write
 *   re-checks its gate as its first act inside the callback (the gate at
 *   the call site stays too: it keeps an empty write from being held). A
 *   gate held only at the call site does not cover a held write.
 *
 *   THE ERROR STAYS WITH THE FORM. A write the server refuses is the
 *   caller's to show (at the field, the user's text kept): the queue
 *   runs the write and never reports it. The write handles its own
 *   refusal and resolves; a rejection it lets go is swallowed here so
 *   the held write still runs after it.
 */
import { ref, type Ref } from 'vue'

export interface WriteQueue {
  /** a write is in flight or held (a form may quiet its controls while one runs) */
  busy: Ref<boolean>
  /** start the write now, or hold it behind the running one (the last held wins) */
  run: (write: () => Promise<void>) => void
  /** true while a write is in flight or held */
  isBusy: () => boolean
}

export function useWriteQueue(): WriteQueue {
  const busy = ref(false)
  let running = false
  let held: (() => Promise<void>) | null = null

  async function drain(): Promise<void> {
    while (held) {
      const write = held
      held = null
      try {
        await write()
      } catch {
        /* the write shows its own refusal at the field */
      }
    }
    running = false
    busy.value = false
  }

  function run(write: () => Promise<void>): void {
    if (running) {
      held = write
      return
    }
    running = true
    busy.value = true
    void (async () => {
      try {
        await write()
      } catch {
        /* the write shows its own refusal at the field */
      }
      await drain()
    })()
  }

  return { busy, run, isBusy: () => running }
}
