# Proposal: add-message-search (FTS over the message dictionary)

## Why (owner ruling, verbatim)

> "I think sooner or later we need to search on message and traceback."
> "Yrs, also do all other follow ups and improvements.."

The owner's instinct + the specimen data: 802 failed results carry only
145 distinct messages. A message dictionary (hash → text, deduped) with
FTS5 over the dictionary only gives full-text search for KBs, not MBs.

## What changes

1. **The dictionary table**: `messages(hash TEXT PK, text TEXT)` —
   deduped across all results (the specimen's 145 texts at ~50 bytes
   average); results carry `message_id` (and `trace_id` for tracebacks)
   referencing the dictionary. The raw columns stay during migration
   (dual-write) then retire in a follow-up once all readers migrate.
2. **FTS5 virtual table** over the dictionary only (not the results):
   `messages_fts` using contentless-external-content mode against the
   dictionary. The index is ~1-2x the dictionary text = KBs at real
   scale. Prefix search for autocomplete, standard tokenization.
3. **The query surface**: a new filter dimension in the RSQL/structured
   filter grammar — `message~=<text>` (contains) that resolves the FTS
   matches to message_ids then joins to results. The search box's
   suggestion list gains the message dimension (label chips already
   exist as the pattern).
4. **Tracebacks**: same shape (`traces` dictionary + FTS) but the
   search surface is the defect detail's message/trace filter, not the
   global box (tracebacks are too long for suggestion lists).
5. **Migration**: backfill the dictionaries from existing
   test_results.message/trace (chunked, resumable — the storage-v2
   pattern), then set the id columns.

## Impact

internal/db (migration + the dictionaries), internal/ingest (the writer
resolve/dedupe), internal/query (the FTS join surface), web (the filter
dimension chip + suggestion surface). Search semantics: structured
fields unchanged; the message dimension is ADDITIVE.

## Prerequisite

The storage-v2 dictionary infrastructure (migration 00043, the batch
memo pattern) — landed.
