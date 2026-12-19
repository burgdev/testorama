/**
 * useErrorCopy (openspec fix-error-copy-by-kind-everywhere, design §2):
 * THE ONE SHAPE a failed load's copy takes — the projects store's getter
 * (`stores/projects.ts`: the thrown value kept, `errorCopy` derived by
 * failure kind) at a component's own lifetime. The host keeps the THROWN
 * value in `failure` (an `ApiError` carries its status; a string or a
 * flattened message loses the kind) and derives `copy` from it through the
 * one error-copy helper (`loadFailureCopy`, the landed kind table): a
 * network failure and a 401/403 keep the reachability hint; a 5xx reads
 * "server error (<status>)" with the correlation id whole as sent and
 * never the API key hint; a 4xx keeps its own message and guidance; no
 * status keeps the message and wears no hint. Never a literal hint, never
 * a literal operation handed to `TorErrorState`: the operation is named
 * ONCE, here, as `what` ("<Thing> unavailable", sentence case).
 *
 *   const { failure, copy } = useErrorCopy('Test runs unavailable')
 *   …
 *   failure.value = null            // a reload's start (or `clear()`)
 *   } catch (err) { failure.value = err }   // (or `fail(err)`)
 *   <TorErrorState v-else-if="copy" :message="copy.message" :guidance="copy.guidance"
 *                  :correlation-id="copy.correlationId" @retry="load" />
 *
 * Two calls share nothing (`CustomPatternsSection` holds two: its list and
 * its plugin switches). The two stale-note hosts read the server's message
 * for the strip's reason off `failure` (`errorText(failure).message`): the
 * strip is the one-line contract, not this rung (design R5).
 */
import { computed, ref, type ComputedRef, type Ref } from 'vue'
import { loadFailureCopy, type FailureCopy } from '@/lib/errorText'

export interface ErrorCopyState {
  /** the thrown value of the last failed load (null = none): kept WHOLE,
   *  never flattened to its message */
  failure: Ref<unknown>
  /** `TorErrorState`'s props by failure kind; null while nothing failed */
  copy: ComputedRef<FailureCopy | null>
  /** record a failure: the thrown value, exactly as caught */
  fail(err: unknown): void
  /** nothing failed (a reload's start) */
  clear(): void
}

export function useErrorCopy(what: string): ErrorCopyState {
  const failure = ref<unknown>(null)
  // an empty string reads as no failure, as the projects store's getter reads it
  const copy = computed<FailureCopy | null>(() =>
    failure.value === null || failure.value === '' ? null : loadFailureCopy(failure.value, what),
  )
  return {
    failure,
    copy,
    fail(err: unknown) {
      failure.value = err
    },
    clear() {
      failure.value = null
    },
  }
}
