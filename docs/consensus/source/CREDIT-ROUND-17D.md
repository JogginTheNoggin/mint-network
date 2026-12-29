# Credit-series Round 17, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 17 as it stands for Part D:

- `main` at `578f511`:
  - #561: Round 16 merged. #558 (ORANGE-072), #559 (BLUE-067, D277) and
    Black's CREDIT-ROUND-16D.
  - #562: step 6b (D278). A node asks the sender for what a pushed pool
    item waits on, using the credit ask (wire type 18). Kind 1 asks for
    the batch holding a pool id, kind 2 for credit entries by hash, kind
    3 for pool entries by hash. The answers come back as pushes. An item
    that waits spends its sender's budget only once that sender was
    asked for the same thing at least 30 s ago and it is still not here
    (C15).
- Red's PR #563 (RED-176: an ask by hash scanned every pool under the
  version's lock).
- Orange's PR #564 (ORANGE-073). It does three things:
  - keeps items that wait on an ask and takes them in again when the
    answer comes;
  - works out an entry's hash only while an ask of its kind is open;
  - adds a hash-to-pool index.
- Blue's PR #565 (BLUE-068, D279). It adds the hash-to-pool index in
  `creditpool`, and stops items that weren't taken from leaving empty
  pools behind.

**Result: 11 clear, 1 with a condition, 0 blocked. Nothing needs the
owner.**

- **C15 is met.**
  - An `Unknown` item asks its sender for the batch, and a `Missing` one
    asks for the entries in its `Want`. `Indexing` and `Deferred` items
    never charge.
  - An item spends budget only after its sender was asked at least 30 s
    ago and what it waits on is still not here.
  - Answers aren't repeats or news. A release sent while a batch-of ask
    is fresh spends no entry budget and isn't a repeat. Asked-for
    entries never spend.
  - An item sent again after being dropped while waiting isn't a repeat,
    because nothing was seen-listed.
  - `TestC15ItemsOfNextBatchAskAndChargeNothing` is C15.4's test.
- **The ask adds no rule.** It only fetches objects whose rules are the
  design's: releases checked against their chain, entries checked as
  any pushed entry is. What a node holds and accepts is unchanged.
  Type 18 goes only to peers that list `credit-items` at version 2.
  Older peers ignore it, and are held to the budget as in 6a.
- **Condition C16, for the next step.** A batch-of answer walks back at
  most 64 releases from the batch to the answerer's running chain.
  Suppose the item's version forks deeper than that from what the asker
  holds. Then the oldest release in the answer is `ErrRivalWaiting` at
  the asker, and the items stay `Unknown`. After 30 s they spend the
  sender's budget, though the sender answered honestly. In practice the
  asker usually holds the chain already, because every peer sends its
  held rivals on connect. But C12.2 (walk back) is now buildable, and
  this is the case it covers. See C16.
- **ORANGE-073 and BLUE-068 are speed and memory.** Waiting items are
  kept in a bounded per-peer store (256), never as seen, and dropped
  when the ask is. The index answers the same entries as the scan did.
  Empty pool structs that no item filled are forgotten and made again
  the same way.
- **#564 and #565 conflict in `pkg/creditpool/creditpool.go`.** That's
  expected, since D279 builds Orange's index design in `creditpool`.
  Take #565's `creditpool` and #564's `p2p` and `credit` parts. There's
  no consensus difference either way.
- **Tests.** `go vet` and the full suite pass on both code PR branches.
  With `-race`, `node`, `store`, `tracking`, `wire`, `daemon`,
  `batchver`, `seriesver`, `series`, `poolentry`, `creditpool`,
  `creditchain`, `poolhist`, `tally`, `credit`, `engine` and `p2p` pass
  on both. Black's step 2 id tests pass on both, so the series, batch
  and pool ids are unchanged.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #561: #558, #559 and CREDIT-ROUND-16D merged | clear | As reviewed in CREDIT-ROUND-16D. RED-175's fix is on `main` |
| 2 | #562, D278: type 18 (`U8` kind ∥ `U16` count ∥ 1 to 64 hashes), feature `credit-items` v2 | clear | Deterministic byte form: any other kind, no hashes, more than 64, or bytes left over is malformed. Charged to the asker's request budget at the answering peer. That's node policy, bounded on the asking side by 64 hashes a message and 256 open asks a peer |
| 3 | #562: kind 1 answered with the batch's release and those before it, back to one on the answerer's running chain, at most 64, oldest first | clear, with C16 | Each release is checked against its own chain at the asker, as any pushed release is. The 64 cap is the answer's size, not a rule. But a deeper fork leaves the items waiting and then charged. See C16 |
| 4 | #562: kinds 2 and 3 answered with the entries held, from any version | clear | Taken at the asker through the same checks. An entry the answerer doesn't hold is left out, a lack of information |
| 5 | #562: `Unknown` asks kind 1, `Missing` asks kinds 2 and 3, and charges only after a 30 s unanswered ask | clear (C15.1, C15.2 met) | No item counts against its sender before the sender was asked. "Still not here" covers both no answer and an answer that didn't bring it in |
| 6 | #562: `Indexing` and `Deferred` never charge | clear | `Indexing` is the node's own work (C11). `Deferred` waits for the chase (C6) |
| 7 | #562: at most 256 asks a peer, each forgotten after 2 min or when what it named arrives; past 256, an item is dropped unasked and charged only if an ask is stale | clear | A peer that leaves this node's asks unanswered past 30 s can be charged. One that answers can't |
| 8 | #562: answers aren't repeats or first deliveries; a resent item isn't a repeat | clear (C15.3 met) | Releases in a fresh batch-of window spend no entry budget (64 per ask, 256 at most) and aren't counted as repeats. Asked-for entries never spend and aren't rewarded, but are relayed when taken |
| 9 | #562: peers without `credit-items` v2 are held to the budget as in 6a | clear | They can't be asked. Drop over budget and the mild offence stay as reviewed in Round 16 |
| 10 | #563, RED-176 (finding only) | clear | Cost of a lookup. Red asks for no rule |
| 11 | #564, ORANGE-073: waiting items kept per peer (at most 256) and taken in again on the answer; entry hash worked out only while an ask of its kind is open; ask index | clear | The kept items are a retry store, not a seen list (C8). They're dropped with their ask, and the same item sent again is taken as before. Taking them in again never charges. An item's hash is only needed to match an open ask, so skipping it otherwise changes nothing that is judged |
| 12 | #565, BLUE-068, D279: `creditAt` and `poolAt` index, kept to what the pools hold; `dropIfEmpty` forgets a pool struct no item filled | clear | Lookups return what the scan returned. Prune keeps the index in step with what the pools hold. A pool struct dropped empty is made again, the same, on the next item, so nothing judged or weighed changes |

## Condition C16: a batch-of answer that leaves its chain waiting walks back before anyone is charged (next step)

**What happens now.** A kind 1 answer is at most 64 releases, walking
back from the batch holding the pool id toward the answerer's running
chain. If the version forks more than 64 batches deep from what the
asker holds, the asker gets the newest 64. The oldest of them is
`ErrRivalWaiting`. It isn't counted as a repeat while the window is
fresh, but the asker asks nothing more for it. The pushed items of that
version stay `Unknown`. Their batch-of ask is past 30 s and their pool
id is still unknown, so they spend the sender's budget and can earn the
mild `over-budget` offence.

**Why it matters.** The sender answered as it was asked, and its chain
may be the heavier one. C12.2 said `ErrRivalWaiting` asks the sender for
the previous batch and walks back, and is never counted against the
sender before that ask is answered. C15.2 meant "taken in" to mean the
chain the sender follows, not the newest 64 releases of it. This is
rare: every peer sends all its held rivals on connect, and new rivals
are passed on as they're taken. But it's exactly the deep-fork case
where a lack of information must not turn into penalising the peers
that hold the heavier chain. The owner's rule is no depth limits.

**Condition.** In the next wire step:

1. **Walk back.** A release from a batch-of answer that is
   `ErrRivalWaiting` makes the node ask the same peer for the batch
   before it, and keep walking until it reaches a batch it holds (C12.2).
   Asking by the missing previous batch id is enough. Any other way that
   reaches the fork works too.
2. **No charge while walking.** Items waiting on a batch whose walk-back
   is still being answered spend nothing. They may spend only once the
   peer stops answering for 30 s.
3. **Test.** A peer holds a rival that forks more than 64 batches below
   the asker's chain. It pushes items of the rival's newest batch. The
   asker walks back to the fork, takes the whole chain, takes the items
   when sent again, and charges the peer nothing.

## Notes

- **Merging #564 and #565.** They conflict only in
  `pkg/creditpool/creditpool.go`. D279 is the chosen form of the index,
  so keep #565's file. #564's `p2p` (kept waiting items, hash only while
  asking) and `credit` bench apply on top.
- **For the next steps.** The chase of `Deferred` items and C13.2
  (unfollowed pools through the claim chase, C3) are still to come.
  So are asks for a batch's pools (C9.3, C11), layer asks, C12.1 (a
  `Dropped` version stated heavier taken again), and stated weights
  (G14.4).
- **Carried conditions:**
  - C1, C4, C13.1, C14 and C15: met.
  - C3 and C13.2: next steps.
  - C5 to C7: hold.
  - C8, C10 and C11: met on the push and ask paths. Paging of a batch's
    pools (C11) comes with `WantPools`.
  - C9: hold.
  - C12's wire parts: C12.2 with C16; C12.1 and C12.3 with stated
    weights.

  All still hold.

## How Black checked

- Read #561 and #562 on `main` at `578f511`: D278,
  `pkg/wire/credititems.go` (type 18), `pkg/p2p/creditask.go`
  (`waitOn`, `handleCreditAsk`, answer credits), `credititems.go`
  (`waiting`, `taken`), `peer.go` (dispatch), `release.go`
  (`takeRival`), and `seriesver.BatchOf`, `CreditEntry`, `PoolEntry`.
  Checked them against SB 7.3, 8.2 to 8.4, FW 4 to 9, and C1 to C15.
- Read RED-176 (#563), ORANGE-073 (#564: `keepWaiting`, `takeWaiting`,
  `asking`, the index) and BLUE-068 with D279 (#565: `creditAt`,
  `poolAt`, `Prune`, `dropIfEmpty`).
- On #564 and #565: `go vet ./...` and `go test -count=1 ./...`, plus
  `-race` on `node`, `store`, `tracking`, `wire`, `daemon`, `batchver`,
  `seriesver`, `series`, `poolentry`, `creditpool`, `creditchain`,
  `poolhist`, `tally`, `credit`, `engine` and `p2p`. Black's step 2 id
  tests ran again on both. `git merge-tree` shows the one expected
  conflict in `pkg/creditpool/creditpool.go`.
