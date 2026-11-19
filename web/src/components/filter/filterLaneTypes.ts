/**
 * The lane contract (fix-filter-blocks): TorFilterLane renders a
 * bracket group's body; TorFilter owns the model and passes a state
 * snapshot + an ops controller. Addresses are hop paths (TermHop[]),
 * so every inner chip edit addresses exactly like a top-level one.
 */
import type { FilterToken, Op, TermHop } from '@/lib/rsql'

/** reactive lane state (TorFilter builds one object; the lane reads it) */
export interface FilterLaneState {
  /** handles + drop zones render only while editing */
  editing: boolean
  /** settings-defined field keys */
  offered: Set<string>
  /** the field chip's op glyph */
  opSymbol: (op: Op) => string
  /** chip value list (in=/out= aware) */
  valuesOf: (t: FilterToken) => string[]
  noValue: (t: FilterToken) => boolean
  closedVocab: (key: string) => string[] | null
  /** the inline value edit (ask 7), addressed by key */
  valueEdit: { addrKey: string; v: string; input: string } | null
  /** the condition popover's open token (aria-expanded) */
  condAtKey: string | null
  /** the block-move selection (Shift+click / Shift+Space) */
  selected: Set<string>
  /** the drag in flight (null at rest) */
  drag: { fromKey: string; overKey: string | null } | null
  /** the keyboard-armed grip (Space toggles; arrows move) */
  armedKey: string | null
}

/** the controller: every edit is an op on TorFilter's model */
export interface FilterLaneOps {
  openCondition(addr: TermHop[], key: string): void
  valueClick(addr: TermHop[], v: string): void
  editValueInput(v: string): void
  commitValueEdit(): void
  cancelValueEdit(): void
  removeValue(addr: TermHop[], v: string): void
  removeTerms(addrs: TermHop[][]): void
  /** toggle the gap AFTER the term at (hops, {ci, ti}) */
  toggleTermGap(hops: TermHop[], at: TermHop): void
  tokenKeydown(e: KeyboardEvent, tokKey: string): void
  gripDown(e: PointerEvent, addr: TermHop[]): void
  gripKey(e: KeyboardEvent, addr: TermHop[]): void
  toggleSelect(addrKey: string): void
  ungroupAt(addr: TermHop[]): void
  ungroupTitle(addr: TermHop[]): string
}
