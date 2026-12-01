/**
 * The palette's widest verdict word (add-ui-page-anatomy, lane A1; the
 * second fix round): the fixed size every narrow run row's status part
 * takes (RunListRow: the word laid invisibly under the row's own, so
 * every ref starts at one x, the opus UI review's P1-2), and the same
 * sizer the grouped list's notes lay under themselves so a note starts
 * at the ref's x (the same review's P2). ONE definition: the width
 * follows the font and the tokens, never a raw number, and the two
 * surfaces cannot drift apart.
 */
import { STATUS_LABEL } from '@/styles/statusPalette'

/** the palette's widest verdict word: the longest label (the words are
 *  plain, so the letter count ranks them) */
export const WIDEST_VERDICT: string = (Object.keys(STATUS_LABEL) as string[]).reduce((a, b) =>
  STATUS_LABEL[b]!.length > STATUS_LABEL[a]!.length ? b : a,
)
