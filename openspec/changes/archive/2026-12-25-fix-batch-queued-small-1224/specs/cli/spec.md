## ADDED Requirements

### Requirement: A drain consults the storage throttle before it posts

A drain SHALL NOT post a batch while a 429 `storage-slow` wait stands,
neither from the pending queue nor from the offline journal: it waits the
throttle out first. A 429 `storage-slow` answered to a journal batch
inside a drain SHALL stand as the same throttle: the body is not re-sent
by the retry loop, the entry stays journaled, and the drain waits the
`max(Retry-After, 1s)` before its next post of either queue. A drain is the flush that empties the agent's queues:
`testo run`'s flush after the wrapped command, the watcher's flush at
shutdown, and `testo watch --once`. A throttled round SHALL
NOT count as a round without progress: every file the round took and did
not send is sent by a later round of the same drain.

The waiting SHALL be bounded by the drain's own budget, 90 s: for the
flush after the command and at shutdown, the 90 s the drain already has;
for `--once`, 90 s of throttle waiting in total (time spent uploading is
not counted). When the standing wait would outlast what is left, the drain
SHALL end without posting and print one stderr line, `testorama <mode>:
the storage is still slow; <n> files were not sent`. `testo run` then
finishes the test run and exits with the command's code as today, and the
watcher's shutdown finishes as today; `--once` SHALL exit non-zero without
finishing the test run.

#### Scenario: No post while throttled, then the drain completes
- **WHEN** the server answers the first batch 429 `storage-slow` with
  `Retry-After: 2`, or a drain starts while such a wait already stands
  with files pending or journaled, and every later post is answered 200
- **THEN** no post arrives before the wait ended and every file is sent
  before the drain returns, for the run's flush and for `--once` alike;
  the wait before the round removed reds it with an early post, and a
  throttled round counted as no progress reds `--once` with files never
  sent

#### Scenario: A journal batch's 429 throttles the drain
- **WHEN** a drain replays a journaled batch and the server answers it
  429 `storage-slow` with `Retry-After: 2` four times, then 200
- **THEN** each post comes at least two seconds after the 429 before it
  and the batch lands; the journal's 429 left to the retry loop reds it
  with a post sooner than two seconds after the third 429

#### Scenario: A throttled round loses no big file
- **WHEN** a round of `--once` takes small files and a file above the tus
  threshold, and its batch answers 429 `storage-slow`
- **THEN** the big file returns to the pending queue with the small ones
  and is uploaded before the drain returns; a throttle that returns the
  batch's files alone reds it with the big file never sent

#### Scenario: A throttle past the budget is reported, not posted
- **WHEN** the standing wait is longer than the drain's remaining budget
- **THEN** the drain posts nothing, prints the line once with the number
  of files not sent, and returns without waiting the throttle out;
  `--once` exits non-zero and posts no finish, `testo run` posts its
  finish and keeps the command's exit code; a post at the budget's end
  reds it
