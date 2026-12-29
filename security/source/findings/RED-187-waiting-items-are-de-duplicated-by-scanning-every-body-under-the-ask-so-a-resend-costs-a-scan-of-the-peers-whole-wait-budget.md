# RED-187: waiting items are de-duplicated by scanning every body under the ask, so each resend costs a scan of the peer's whole wait budget

| Field | Value |
| --- | --- |
| Severity | Medium. A delay, not a fork: nothing is refused or marked. But one peer at about 1 to 4 MB/s keeps the single work loop busy, and every other peer's items in the same inbox queue wait behind it or are dropped |
| Label (triage) | **In-round** (proposed). It is new this round (ORANGE-083 in #629), works on the current code at a realistic cost, and the fix is small. Grey decides; Black may override |
| Status | fixed |
| Fixed by | `claude/project-thread-ggo8dt` @ 57764ab2 (BLUE-079) |
| Found | Credit-series Round 28 Part B, on `main` @ `9c93bd2` (#629: ORANGE-083 `waitsOnLocked`) |
| Area | `pkg/p2p/creditask.go` (`keepWaiting` calls `waitsOnLocked` for the batch-of ask and for each ask in `Want`; `waitsOnLocked` compares `m.Body` with every message kept under the ask) |
| For Black | No consensus rule is touched. The suggested fix keeps ORANGE-083's behaviour (an item waits once under each ask) |
| Tested | Yes: a throwaway internal test fills one peer's waits through the real `waitOn` and `keepWaiting` with the default bounds, then times a resend of the last item kept |

## What is wrong

ORANGE-083 stops an item from being kept twice under the same ask. Before `keepLocked`, `keepWaiting` now calls `waitsOnLocked(k, m)`, which walks `p.waits[k]` and runs `bytes.Equal(w.Body, m.Body)` on each item kept there. This happens on the work loop, with `p.mu` held, for every item that comes back `Missing` or `Unknown`.

The walk is as long as everything the peer has waiting under that ask. The bound on that is the bytes (`p2p.wait_bytes`, 4 MiB by default), not the count: `maxWaiting` is 4 × 4,096 = 16,384, so the bytes run out first. All of a peer's waits can sit under one ask, the `Previous` of a set of orphan credit entries.

`bytes.Equal` checks the length first and then compares from the front. Credit entries put the nonce last, so entries that differ only in their nonce are equal in length and share everything up to the last 8 bytes. Each comparison then reads the whole body.

The attack:

1. The peer sends orphan credit entries that all name the same unknown `Previous`. They differ only in their nonce, and each meets the series' entry strength. This node asks the peer for `Previous` and keeps the entries waiting under that ask until the peer's 4 MiB is full. The peer never answers.
2. The peer then sends the last entry kept again and again. A resend within `askTTL` is not charged (`waitAsk` charges only an ask older than 30 s). Each resend goes through the engine to `Missing` and into `keepWaiting`. There `waitsOnLocked` compares it with every item kept and finds it last.
3. After about 30 s to 2 minutes the ask expires and the waits are let go. The peer sends its set again (4 MiB) and repeats. The entries are made once and reused, against this node and any other.

Before #629, a resend once the bytes were spent stopped at `reserveWait` and cost almost nothing.

## Measured

These numbers come from the throwaway test. It uses the real `waitOn` and `keepWaiting` with default config (WaitBytes 4 MiB) and times 300 resends of the last item kept, on 4 cores at 2.1 GHz.

| Body size | Items kept | One resend | Resend rate that fills one core |
| --- | --- | --- | --- |
| 128 B | 10,922 | 109 µs | 1.2 MB/s |
| 512 B | 5,461 | 141 µs | 3.6 MB/s |
| 3,840 B | 1,024 | 161 µs | 24 MB/s |

For comparison, SHA-256 of a 512 B body takes 0.6 µs. The scan is many times the cost of the rest of the item's checks.

The inbox is one FIFO per sender category, not per peer (`inbox.round`). A peer in the same category as honest peers fills that queue with resends, so honest items queue behind about 110 µs jobs, or are dropped once the queue reaches its count.

Making the set is cheap. On the test series (entry strength 12), 10,922 entries take about 45 M hashes, a few seconds on a CPU. At strength 20 they take about 11 G hashes, minutes on one GPU, and they are made once.

Several peers multiply the cost: each has its own 4 MiB and scans only its own, up to `p2p.wait_bytes_total` (64 MiB, 16 such peers).

## Suggested fix (not implemented)

1. **Look items up by hash, not by scanning.** Keep, next to `p.waits`, a set per ask of what waits there, for example `map[askKey]map[hash.Hash]struct{}` holding the item's hash (`itemHash`, or a SHA-256 of type and body, which costs about 1 µs). `waitsOnLocked` then becomes a map lookup. The set is updated wherever `p.waits[k]` is: `keepLocked`, `takeWaiting`, `forget` and expiry, `evictLocked`, and the peer's close. This keeps ORANGE-083's behaviour and makes the check O(1).
2. If (1) is too wide for this round: compare only items whose hash matches, by storing the hash with each kept message (a `[]struct{m wire.Message; x hash.Hash}`). A walk over hashes is still O(n), but reads 32 bytes per item, not the whole body. That is about 10,922 × 32 B = 350 KB at worst, so (1) is better.
3. A test: fill one peer's 4 MiB with same-length items under one ask, resend the last one, and check that the resend's cost does not grow with the number kept (for example, 1,000 resends finish in under 10 ms).

## Also checked this round (no finding)

- **RED-186 under D298:** fixed. The R27 throwaway test was moved to the new `itemChase` (`ring`, `next`) and `chaseTried`. One sender keeps its quarter (7,544 entries) full of rolls costing 1/2, 1/10, 1/100 or 1/1,000 of the step budget. In every case the honest 10-step entry kept once is taken in the first tick (it was 23 min at 1/10 and more than an hour at 1/2).
- **Sybils under D298:** turns are per peer, as D298 says, so k sender peers wait an honest entry about k ÷ 3 seconds when their rolls each take half the budget. That is documented and accepted in D298, so it is not re-filed.
- **Ring upkeep:** `leaveLocked` is linear in the senders keeping any, which is bounded by the peers. `take`, `after` and the re-keep of an entry refused for inbox room keep `next` in range, and a sender that leaves and joins again goes last, as documented. No stale refs are left now that every removal goes through `popLocked`.
- **ORANGE-083 pool roll steps (`poolhist.stepsOf`):** roll costs grow with credit entries per pool entry. That is only what each sender is charged, so a heavier rival may come in later but is never refused (no fork). `steps` is a sum of `uint64` counts that cannot overflow.
- **D299 (S6-28):** test only, through the unlisted inbox queue. Nothing to attack.

## Resolution

Fixed by BLUE-079 (D300). Suggestion 1 is built. `peer.waitSet` counts the items waiting under each ask by their type and bytes (`retookKey`), and `waitsOnLocked` looks an item up there. The three places that change `waits` keep the set in step: `keepLocked`, `evictLocked` and `dropWaiting`, which `takeWaiting`, `takeBatchWaits`, expiry, `forget` and a peer leaving all reach. ORANGE-083's behaviour is unchanged. In the test (suggestion 3), 1,000 resends of the last of 10,922 same-length 128-byte entries take the same time as with 10 kept, about 0.34 ms (2.8 s with the scan, under `-race`).

Suggestion 2 is not built: the lookup is O(1).

Test: `TestBlue079AResendDoesNotScanWhatWaits`.
