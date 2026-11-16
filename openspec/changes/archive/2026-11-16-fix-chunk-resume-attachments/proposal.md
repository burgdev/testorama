# Proposal: fix-chunk-resume-attachments (resume must not re-send attachment bytes)

## Why (the chunking review's should, 2026-11-16)

The landed-hash probe (`Service.LandedHashes`, the add-chunked-uploads
B5-02 resume seam) reports only `upload_files` hashes. Same-batch
blob-plane attachments keep NO `upload_files` row (add-storage-v3's
registry skip — the attachments row plus the blobs refcount are the
record), so on a chunked-upload resume the probe does not answer their
hashes: the resuming CLI skips the landed RESULT files but re-POSTs
their ATTACHMENT files. Arriving without a same-batch result, each
re-sent attachment takes the raw-Put path and writes the raw
`upload_files` mirror rows the blob plane was built to avoid.

Correctness holds today (bytes dedupe by hash; linking by source name)
but the resume re-uploads attachment bytes and bloats the registry —
the exact re-POST storm the probe exists to prevent, one plane further
down.

## What changes

### 1. The probe answers blob-plane landings (server-authoritative)

`LandedHashes` unions the run's LIVE `attachments.hash` set into its
answer (bounded IN-lists, the same batching law): a hash whose bytes
landed and are still linked on the blob plane counts as landed. A
tombstoned ref (`deleted_at` set) does NOT count — its bytes may be
GC'd, a re-send is a legitimate re-store (the `attachmentsLinkedTx`
law). A resuming CLI then skips landed attachment files exactly like
landed result files: zero attachment bytes re-POSTed.

### 2. The mirror-row guard (defense in depth, same zone)

A lone re-send of attachment-class bytes the run already links (a
stale CLI that never got the probe answer, a manual curl, the tus
lane's overlap) stops taking the raw-Put path: staging probes
`attachmentsLinkedTx` for attachment-class files without a same-batch
declared ref, and a linked hit lands as a blob-plane noop — no raw
copy, no `upload_files` mirror row, outcome noop (the idempotent
re-upload contract). Fresh attachments and orphans keep today's raw
path untouched.

## The fix choice

The review offered two options: the probe-side `attachments.hash`
match, or a CLI-side skip of attachments whose referencing result
landed. The probe-side match is server-authoritative (one truth: the
server's live-attachment set, tombstones respected) and needs no CLI
change — the CLI already skips by probed hash, so the CLI-side skip
rides for free inside the existing mechanism. A separate client-side
rule would duplicate the server's linking state with no tombstone
sight and can drift; not taken. The mirror-row guard (change 2) is
added because the probe only ADVISES clients — the server must also
hold the law for clients that do not ask.

## Gates

- Red → green: `TestLandedHashesAnswersBlobPlaneAttachments` (the
  probe answers a blob-plane-landed attachment hash) and
  `TestLoneAttachmentResendIsBlobPlaneNoop` (a lone re-send of linked
  bytes writes no registry row, no raw object, reports noop)
- The live probe (throwaway server): a killed mid-chunk resume
  re-POSTs ZERO attachment bytes (the landed set covers them) and the
  registry grows no mirror rows — pre-fix vs post-fix numbers
- Existing batteries stay green: `TestLandedHashes*`,
  `TestUploadDir*`, the raw-dedupe/registry-skip laws
  (`TestRegistrySkipClassification`, `TestBlobPlaneReuploadIdempotent`,
  `TestUnreferencedBinaryKeepsRaw`)
