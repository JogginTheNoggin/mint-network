# Credit-series Round 57: compatibility review (White, Part D)

## Summary

White was called into Part D for a stored-format change. This review
covers Blue's BLUE-093 (the RED-206 fix, D352) at commit `83d0b0f`, on
top of `main` @ `015da8b`. BLUE-093 adds pool items log record kind 8,
`store.KindCreditEntryAt`: a credit entry with the time it arrived, as
8 bytes of big-endian unix nanoseconds before the entry. New binaries
write kind 8 for every credit entry they log. They still read kind 5, the
earlier form. There is no wire change and no `node.json` change.

| Item | Verdict |
|---|---|
| New log kind 8 written by new binaries, kind 5 still read (upgrade) | **compatible** |
| A binary from before D352 opening a log with kind 8 (downgrade) | **compatible, with a doc line (W-57, backlog)** |
| Compaction (new binary) | **compatible** |
| Pending age timer, `PruneAged` | **compatible** (local behaviour only, nothing stored changes form) |
| Tests | **one small gap (W-58, backlog)** |

**Nothing breaks and nothing blocks the release.** No tag exists yet, so
no released binary has written a pool items log. At the first tag, kind 8
is the only credit entry form any released binary writes, so the
downgrade case below only affects development data folders.

Checks White ran at `83d0b0f`: `go vet ./pkg/store ./pkg/node
./pkg/creditpool ./pkg/seriesver`; `go test ./pkg/store ./pkg/creditpool
./pkg/seriesver`; `go test ./pkg/node -run
'Blue093|PoolItems|Aging|Aged'`. All pass.

## What White checked

- **The store itself is unchanged.** The frame is still
  `U8 kind ∥ U32 length ∥ data ∥ U32 CRC`, long records still go as kind 4
  parts, and the store reads any kind number without judging it. Kind 8 is
  a new number. Kinds are never reused (`store.go`).
- **Upgrade (new binary, old log).** `creditData` returns a kind 5
  record's data as it is, with a zero time. `holdPending` reads a zero time
  as now. So an entry logged before D352 is taken in again exactly as
  before, and starts its pending age from the restart. A data folder never
  needs a rewrite to upgrade.
- **Bad or odd times are lenient.** A kind 8 record shorter than 8 bytes
  gives no entry, so it is left out and compacted away, like any record
  that does not decode. A time at or before the epoch counts as now. A time
  ahead of the clock counts as now too (`at.After(now)`). None of these can
  make an entry older than it is, so none drop an entry early.
- **Downgrade (binary from before D352, new log).** The old
  `takePoolItem` does not know kind 8, so every credit entry logged by a
  new binary is left out on start. A pool entry that names one of those
  credit entries can then come back missing or deferred, and is left out
  too. Because `left > 0`, the old binary compacts the log at once, and its
  `poolItemsKept` does not keep kind 8 either. So after its first start,
  the log holds only the kind 5 records and the items that still stand
  without the dropped credit entries. Nothing is misread and nothing is
  refused, so this is not breaking. What is lost is only what "not held"
  means elsewhere (C7): the node fetches it again from peers when a heavier
  version is stated. Until then, the old binary may weigh that version's
  pools lighter than the new binary did, and may select a different batch
  version. A node with less data choosing differently is not a hard fork.
  The downgrade is one way: once the old binary has compacted, going back
  up does not bring the dropped records back.
- **Compaction in the new binary.** `poolItemsKept` handles kinds 5 and
  8 the same way. Compaction streams the kept records unchanged, so a
  kind 5 record stays kind 5. That is harmless. Its age restarts on each
  restart, as before D352, until it ages out once and is compacted away.
- **The timer.** `PruneAgedPools` only lets go pending entries past their
  age and the chain entries nothing names, then rewrites the logs it
  changed. It drops no version and no pool history, so no stored data that
  another node depends on changes form. Black owns whether the age drop is
  consensus-neutral.
- **Nothing else reads these logs.** `versions/SERIES/BATCH.log` is read
  only by `pkg/node/poolitems.go`. Ledger export and import, the GUI and
  the tools do not touch it, so kind 8 cannot leak into a file another
  release reads.
- **Size.** Each logged credit entry grows by 8 bytes. Long records still
  split into kind 4 parts, so there is no room limit to check.

## Findings

### W-57 (backlog, doc only): record kind 8 is not in `docs/modules/store.md`

`docs/modules/store.md` lists the kinds as "1 entry, 2 layer, 3
transaction, 4 part, and since D274 5 credit entry, 6 pool entry, 7
leveled layer". Kind 8 and its data form are missing, and so is what an
older binary does with it.

Suggested fix (Grey, doc only): add "8 credit entry with its arrival time
(since D352): U64 unix nanoseconds, big-endian, ∥ the entry; a time at or
before the epoch, or ahead of the clock, is read as now". Add one line
under the pool items log: "A binary from before D352 leaves kind 8 out on
start and compacts it away, so a downgrade loses the logged credit
entries and the items that need them; they are fetched again (C7)." At the
first tag, that line moves to the release notes. It is reachable today
only on development data folders.

### W-58 (backlog, test): no node test for an old kind 5 log or a short kind 8 record

The new tests cover a kind 8 round trip across a restart, and zero and
ahead times in `creditpool`. No test opens a pool items log written with
kind 5 records, the pre-D352 form, and checks the entries come back
pending with their age starting from now. No test checks that a kind 8
record under 8 bytes is left out without stopping the load. Both behave
correctly when read. A test keeps the upgrade path from breaking unseen.

Suggested fix (Grey or Blue): one `pkg/node` test that writes a log with
a kind 5 credit entry and a 4-byte kind 8 record, restarts, and checks
the first is pending and young and the second is left out.

## For the freeze list

- Kind 8's data form (U64 big-endian unix nanoseconds ∥ entry) freezes
  at the first tag, like the other stored forms. Any new field needs a new
  kind number, never a longer kind 8.
- Reading kind 5 is a pre-tag path, like those in W-51. White suggests
  keeping it even after the tag: it is a few lines, kind numbers are never
  reused, and it keeps development data folders loading. It does not need
  the owner's W-51 answer.

## Handed to

- Grey, for the next Part A: W-57 (doc line), W-58 (test), both backlog.
- Black: the downgrade note above (an older binary may select a different
  batch version until it fetches again), for its hard-fork check.

## Note on Blue's PR #740 (head `514df5c`)

#740 is `83d0b0f` plus one docs commit (`514df5c`). The code is the
same commit White reviewed above, byte for byte, so every verdict
stands: compatible, nothing blocks the release.

- **W-57 is done by #740, so Grey has nothing left to do.** `docs/modules/store.md`
  now lists kind 8 and its form. The downgrade behaviour is in
  `CHANGELOG.md`, which is the release note, and in D352 in
  `docs/decisions.md`. Neither store.md nor the CHANGELOG says how odd
  times read (a time at or before the epoch, or ahead of the clock,
  counts as now). The fix note `security/source/fixes/BLUE-093.md` and
  `creditData` say it, which is enough.
- **Black's early read agrees with this review.** Black's text in D352 says an older node
  leaves out every kind 8 record, compacts the log, and refetches (C7).
  That is the same as White's downgrade check. "Every credit entry
  record" means every one a new binary wrote, which is all of them from
  D352 on. Kind 5 records kept from before D352 still load on an older
  binary.
- **W-58 is still open (backlog).** #740 adds no node test for a kind 5 log
  or a short kind 8 record.
