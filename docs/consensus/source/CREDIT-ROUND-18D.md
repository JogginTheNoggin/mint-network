# Credit-series Round 18, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 18 as it stands for Part D:

- `main` at `5c660dd`:
  - #567: Round 17 merged. #563, #564 (ORANGE-073), #565 (BLUE-068,
    D279; its `creditpool` index kept where the two met) and Black's
    CREDIT-ROUND-17D.
  - #568: step 6c (D280). It does two things:
    - **Walk-back (C16).** A version forked deeper than one answer is
      walked back with a fourth credit ask kind, `AskReleases` (kind 4,
      by batch id). The releases waiting on it are kept per peer, and
      items aren't charged while the walk is being answered.
    - **Settle time setting.** `switch_settle_seconds` is now a
      node.json setting (1 to 600, default 10).
- Red's PR #569 (RED-177: items waiting on an ask were bounded by count,
  not bytes).
- Orange's PR #570 (ORANGE-074). Versions along an `Extend` chain share
  one batch array. Items that waited on a batch-of ask are taken in
  again once a rival is.
- Blue's PR #571 (BLUE-069, D281). Waiting items get byte budgets (4 MiB
  a peer, 64 MiB in all), asks expire on a timer, and waiting items are
  dropped with their ask.

**Result: 12 clear, 0 with a condition, 0 blocked. Nothing needs the
owner.**

- **C16 is met.**
  - A rival release that comes back `ErrRivalWaiting` while an ask to
    its peer is fresh is kept. The peer is asked for the previous batch
    by id, and the walk goes on until it reaches a batch the node holds.
    Then the kept releases are taken in order, up the version (C16.1).
  - Walk answers spend no entry budget and aren't repeats. While a walk
    ask is under 30 s old, items waiting on that peer's batch-of asks
    aren't charged (C16.2).
  - `TestC16DeepRivalIsWalkedBack` is C16.3's test, and it fails without
    the walk.
- **No depth limit on what a node accepts.** The walk keeps at most
  4,096 releases and 16 MiB per peer. A version deeper than that isn't
  walked further by asks, but it still arrives through the rival
  releases every peer sends on connect, each after the one it builds
  on. One small gap: once the walk stops at the node's own bound, items
  waiting on that version can be charged after 30 s, though the peer
  answered. That's mild, and only past 4,096 batches. See Notes.
- **The settle time is a delay, now settable.** It runs 1 to 600 s
  (default 10), read on start. A heavier chain is run at most that late,
  with a fixed deadline. That keeps the owner's preference for settable
  limits with a floor and ceiling.
- **ORANGE-074 touches `pkg/series` and keeps every state the same.** A
  shared `tail` counter (compare-and-swap) decides which state may
  append in place to a shared batch array. Any other state copies first.
  So no version ever sees another's batch. Each view is made under the
  locks of the states it reads. The full suite, Orange's state
  comparisons and `-race` pass, and Black's step 2 id tests give the
  same ids.
- **BLUE-069 and ORANGE-074 P2 are memory and retry policy.** Waiting
  items are a bounded retry store, never a seen list (C8). A dropped
  item is sent again, and nothing judged or weighed changes.
- **#570 and #571 conflict in `pkg/p2p/creditask.go`.** Both change
  `keepWaiting` and the waiting bookkeeping. Merge both behaviours: keep
  #571's byte budget, the timer expiry and drop-with-ask, and add #570's
  batch-of waits and `takeBatchWaits`. No consensus difference either
  way.
- **Tests.** `go vet` and the full suite pass on both code PR branches.
  With `-race`, `node`, `nodepolicy`, `store`, `tracking`, `wire`,
  `daemon`, `batchver`, `seriesver`, `series`, `poolentry`,
  `creditpool`, `creditchain`, `poolhist`, `tally`, `credit`, `engine`
  and `p2p` pass on both. Black's step 2 id tests pass on both, so the
  series, batch and pool ids are unchanged.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #567: #563, #564, #565 and CREDIT-ROUND-17D merged, BLUE-068's `creditpool` kept | clear | As reviewed in CREDIT-ROUND-17D, merged as Black advised |
| 2 | #568, D280: credit ask kind 4 (`AskReleases`, by batch id), answered like kind 1 | clear | It fetches releases, each checked against its own chain at the asker. Unknown kinds are still malformed, and the byte form is deterministic |
| 3 | #568: a rival release `ErrRivalWaiting` during a fresh ask is kept and its previous batch asked for; kept releases are taken in order once the one they name is held | clear (C16.1 met) | `takeRival` loops over `takeRivalOne` up the version. Each release is taken by `TakeRival`, the same as any pushed rival. Nothing is taken that wouldn't be taken arriving in order |
| 4 | #568: walk answers spend no entry budget and aren't repeats; no charge for waiting items while a walk ask is fresh | clear (C16.2 met) | The peer is charged only when it leaves a walk ask unanswered for 30 s. A walk stopped by the node's own bound is the one exception (Notes) |
| 5 | #568: walk bounded at 4,096 releases and 16 MiB per peer, dropped 2 min after the last walk ask | clear | Memory policy. A deeper version still arrives through connect-time rival releases, so nothing deeper is refused |
| 6 | #568: `switch_settle_seconds` (1 to 600, default 10) | clear | Same settle time as D277, now settable with a floor and ceiling. Only delays acting on a selection. A start still switches at once |
| 7 | #568: ORANGE-073 P5, a single ask's answer held to 1 MiB, oldest cut | clear | The walk asks again for what was cut |
| 8 | #569, RED-177 (finding only) | clear | Memory. Red asks for no rule |
| 9 | #570, ORANGE-074: versions share one batch array along an `Extend` chain, with a compare-and-swap `tail` | clear | A state appends in place only when it holds the array's last slot taken, otherwise it copies (`grow`). So two states can never write the same slot, and no state reads a slot past its own length. Views are made under `st.mu` and, for an origin, `o.mu`. Black's id tests and Orange's comparisons give the same state |
| 10 | #570: items waiting on a batch-of ask taken in again once a rival release is added | clear | Taken through the same checks, never charged. Nothing is seen-listed |
| 11 | #571, BLUE-069, D281: byte budgets for waiting items (4 MiB a peer, 64 MiB total; ceilings 64 MiB and 1 GiB); asks expire every 30 s past 2 min | clear | Over budget an item is dropped and sent again (C8). Expiry also drops kept walk releases whose last ask is old. That's a delay, and the walk starts again on the next answer |
| 12 | #571: waiting items go with their ask; a disconnect frees a peer's waiting bytes | clear | Memory only |

## Notes

- **The walk stopped by the node's own bound (for the next wire step,
  not a condition).** When a walk stops because the node's `walkMax` or
  `walkBytesMax` is reached, rather than because the peer stopped
  answering, no new walk ask is sent. After 30 s the items waiting on
  that version can spend the peer's budget, and the first over it adds
  the mild `over-budget` offence. C16.2's intent is that only a peer that
  stops answering is charged. The cheapest fix is to treat a walk
  stopped by the node's own bound like a fresh walk for charging, until
  its kept releases expire. This only arises past 4,096 batches, and the
  version still arrives on connect, so it doesn't block anything.
- **A `Dropped` release in a walk.** If a release kept by a walk names a
  version a Prune dropped, `TakeRival` answers `Dropped` and the walk
  stops there. That's C12.1 (a `Dropped` version stated heavier is
  taken again), which waits for stated weights (G14.4).
- **Merging #570 and #571.** They conflict only in
  `pkg/p2p/creditask.go`. Keep #571's byte budget, `expireLocked`, timer
  and `unask`-drops-waits, and add #570's `keepWaiting(…, pid)`,
  batch-of waits and `takeBatchWaits`. Run `TestBlue069*`,
  `TestOrange074*` and `TestC16DeepRivalIsWalkedBack` on the result.
- **Carried conditions:**
  - C1, C4, C13.1, C14, C15 and C16: met.
  - C3 and C13.2: unfollowed pools through the claim chase, next steps.
  - C5 to C7 and C9: hold.
  - C8, C10 and C11: met on the push, ask and walk paths. Pool paging
    (C11) comes with `WantPools`.
  - C12.1 and C12.3: with stated weights.

  All still hold.

## How Black checked

- Read #567 and #568 on `main` at `5c660dd`: D280,
  `pkg/p2p/rivalwalk.go` (`walkBack`, `walkChild`), `release.go`
  (`takeRival`, `takeRivalOne`), `creditask.go` (kind 4, no charge while
  walking, `answerBytes`), `pkg/wire` (`AskReleases`), and `pkg/node`
  with `pkg/nodepolicy` (`switch_settle_seconds`). Checked them against
  SB 7.3, 8.2 to 8.4, FW 4 to 9, and C1 to C16.
- Read RED-177 (#569), ORANGE-074 (#570: `batchState.tail`, `grow`,
  `view`, `Extend`'s locks, `takeBatchWaits`), and BLUE-069 with D281
  (#571: `waitBudget`, `expireLocked`, `askLoop`, `unask`).
- On #570 and #571: `go vet ./...` and `go test -count=1 ./...`, plus
  `-race` on `node`, `nodepolicy`, `store`, `tracking`, `wire`,
  `daemon`, `batchver`, `seriesver`, `series`, `poolentry`,
  `creditpool`, `creditchain`, `poolhist`, `tally`, `credit`, `engine`
  and `p2p`. Black's step 2 id tests ran again on both. `git merge-tree`
  shows the one conflict in `pkg/p2p/creditask.go`.
