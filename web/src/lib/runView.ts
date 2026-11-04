/**
 * Run view mode persistence (ladder item 1): the OVERVIEW is the default
 * landing for a testrun; an explicit switch (Show report / Overview) is
 * remembered for the session only — a fresh session always starts on the
 * overview. sessionStorage (not localStorage): the choice is a browsing
 * habit of THIS session, not a preference to survive restarts.
 */

export type RunViewMode = 'overview' | 'report'

const KEY = 'tor-run-view'

export function readRunView(): RunViewMode | '' {
  try {
    const v = sessionStorage.getItem(KEY)
    return v === 'report' || v === 'overview' ? v : ''
  } catch {
    return '' // storage blocked (private mode) — the overview default stands
  }
}

export function rememberRunView(v: RunViewMode): void {
  try {
    sessionStorage.setItem(KEY, v)
  } catch {
    /* storage blocked — the explicit query still carries this session's choice */
  }
}
