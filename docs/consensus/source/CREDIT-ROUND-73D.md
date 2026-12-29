# Credit-series Round 73, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 73, Grey's fourth round in lanes.
Red found nothing, so there was no Part C. Orange didn't run. White wasn't
called, since there was no format change.

- `main` at `a619414` (#829 to #834):
  - **Catch-up lane, #833:** C43.
    - D408: a walk stopped at the ask bound goes on from the regular
      check.
    - D409: a deep rival of a held pool, and when an unplaced pool is let
      go.
    - D410: C43 recorded.
  - **Whole-step lane, #832:** S8-21's whole-step test (D411, D412).
  - **Credit-path lane, #831:**
    - D413: stranded credit-only payments are resent.
    - D414: a batch switch's pending transactions are told as void.
  - **Pending-set lane, #830:**
    - D415: selected credit entries leave the pending set.
    - D416: a turned-away credit entry is only a delay.
  - **#829 and #834:** records.

**Result: 7 clear, 1 clear with a condition (C44, for R74 A), 0 blocked.
C43 is met on paths 1 and 2. Nothing needs the owner.**

- **Nothing in this round changes what is taken, judged, weighed or
  selected.** `pkg/tx`, `layer`, `poolentry`, `credit`, `creditchain`,
  `poolhist` and `wire` are unchanged. What changed is when the node
  asks (p2p), what it keeps pending and resends (node policy), and tests.
- **C43's unplaced set (D408, D409) is a pace:**
  - A pushed entry that waits notes its pool. The regular check weighs
    every noted pool, held or not.
  - A peer stating it heavier starts a chase from the node's tip, or from
    the pool root (`chaseAnchor`). Pages build on each other, so
    `maxAsked` no longer ends catch-up.
  - A pool leaves the set when its noted entry is held, or when every
    peer the check weighs with has stated it no heavier. One peer can't
    drop a pool that another states heavier, since a heavier answer
    clears the noted ones.
  - The layers-ask share (`layersRoom`) and the one-paging-per-peer rule
    only reorder asks inside the same window. Nothing is asked less, and
    the peer's request budget holds.
- **C43 is met on paths 1 and 2:**

  | Path | Shown by |
  | --- | --- |
  | 1. A pushed tip of an unheld pool | `TestC43PushedTipOfAnUnheldPoolIsTaken`, `TestC43PushedTipPastTheAskBoundIsTaken` (4,200), `TestC43EmptyNodeTakesAHundredThousandBareRun` (972 s here), `TestS819ALongRunOfBarePoolEntriesIsTaken` at 4,200 (Black's repro, now 6.6 s) |
  | 2. A rival forking past `maxAsked` below a held tip | `TestC43HeavierRivalFromThePoolRootIsSelected` (10,000 back, 3.3 s). The held pool's chase steps back twice as far each time, never capped |
  | 4. With `noPoolWide` on and off | `poolWideOnOff` in each test. All of them join `step8Joins` at both ends |

  **Path 3 (connect tips) is not met.** See C44.
- **D411 and D412 meet S8-21's done test.**
  - Every step 8 setting runs at its floor and its ceiling: every
    `credit.*` bound, `build.rivals` at each rule (as R66 D asked),
    `build.for` at its narrowest and widest, the wallet's thresholds, and
    `noPoolWide`.
  - The settlement read never moves anything.
  - n, m and a peer holding heavier items end up selecting the same tips,
    the heavier ones, whatever n's rule (C9, R63 D amendment 3).
  - `TestStep8BoundsListEveryCreditBound` makes a later bound fail until
    it joins.
- **D415 only moves earlier what Prune already did.**
  - An included credit entry no longer builds on its head, so letting it
    leave the pending set at selection is `prunePending`'s step done
    sooner.
  - Displaced entries are kept pending again, as they were before.
  - The entry stays in its chain, and its targets stay in the tally
    (C7), so no weight changes.
- **D416 shows the turn-away was always a delay.** A pool entry naming
  the 65th entry is taken at once while it is held, and fetched again
  once it is pruned.
- **D413 and D414 are node policy.** D413 resends a credit-only payment
  to new peers on type 10 under RED-145's bounds, and a peer pushing it
  back costs nothing. D414 lets go of pending transactions in pools that
  a batch switch makes void (SB 7.4), which were already void on the
  chain run after the reload.

## C44 (new, for R74 A): catch-up never waits on a reconnect or a new push

`sendTips` stops at `maxTips` (4,096), and its order is fixed: versions
by serial and seq, then `Tips()` sorted by pool index. So every connect
sends the same first 4,096 tips. A node holding nothing of a quiet pool
past them learns that pool only from a new push in it, and a reconnect
doesn't help. With 1,024 pools a batch, a series passes 4,096 tips at
its fifth batch. `maxUnplaced`'s "noted again on the next push or
reconnect" leans on the same thing. The regular check weighs unheld
pools only for rival versions (the rival cursor) and for unplaced pools,
never for the selected chain.

It's not a fork. But it's a loss, the same kind as C43's, so C43's path
3 isn't met. Under Rainbow's step 6 rule, a gap found with no Part C
left becomes a condition for the next Part A. Black sent these terms to
Grey before this review, and Grey agreed to make it R74 A's first lane.

**C44:** catch-up of every followed pool of the held versions must never
depend on a reconnect or a new push. Grey has chosen the first of the
two ways Black offered: the regular check weighs every followed pool of
the held versions, held or not, in its paced rotation, as the rival
cursor already does for rival versions. That also covers `maxUnplaced`.
`maxTips` may stay as a per-connect pace. There is no new depth stop or
cap.

Paths:

1. Connect tips past `maxTips`.
2. A pool not noted at `maxUnplaced`.
3. Both with `noPoolWide` on and off.

Tests:

- A series whose held versions have more than 4,096 pool tips (a small
  test value for the bound is fine). A fresh node connected once, with
  no reconnect and no new pushes, takes every pool's history.
- A pool turned away at a lowered `maxUnplaced` is still taken with no
  new push.
- Both join `step8Joins`.

S8-19's done mark and D403's switch wait on C44, as they waited on C43.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | D408, the unplaced set | clear | A pace: the walk goes on from the regular check until the history is placed or shown lighter |
| 2 | D409, deep rival, drop rule, paging pace | clear | Path 2 met. Only one peer's lighter answer is never enough. Asks reordered, not cut |
| 3 | D410, C43 recorded | **clear with a condition (C44)** | Paths 1, 2 and 4 met. Connect tips past `maxTips` still depend on a new push |
| 4 | D411, D412, S8-21 whole-step test | clear | Every step 8 setting at both ends. Order independence. Heavier wins whatever the rule |
| 5 | D413, D414 | clear | Node policy for resending and pending |
| 6 | D415, D416 | clear | Prune's step done earlier. The turn-away is only a delay |
| 7 | #829, #834 | clear | Records |

## Notes

- **For Grey (R74 A):** C44 as above.
- **Test plumbing (to Grey):** `TestC43EmptyNodeTakesAHundredThousandBareRun`
  is gated only on `-short` and `-race` and takes about 16 minutes. So a
  plain `go test -count=1 ./...` now fails `pkg/p2p` at Go's 10-minute
  default timeout. CI's long-runs step doesn't list it, so it never runs
  in CI. Grey agreed to fix it in R74 A's setup PR: an env switch (`C43_BARE`),
  the long-runs step with `-timeout 30m`, and `checks.sh` to match.
- **Carried:** C5, C7, C9 and C12.3 hold. C36 applies only if ORANGE-085
  P2 is adopted. C37 to C42 are met. C43 is met on paths 1, 2 and 4, and
  its path 3 continues as C44, which is open.

## How Black checked

- Read #829 to #834 on `main` at `a619414`: D408 to D416;
  `pkg/p2p/unplaced.go`, the `creditCheck` rotation, `chaseAnchor`,
  `askpace.go` and `peer.paging`; `catchup.go` (`sendTips`, `maxTips`);
  `creditpool.Tips` and `seriesver.Holder.Held` (for order);
  `releaseIncluded` and `afterSwitch`; the C43, S8-21, D413 to D416
  tests.
- On `main`, `go vet ./...` passes. `go test -count=1 ./...` passes
  except `pkg/p2p`, which times out at 10 minutes in the 100,000 run
  (see Notes). Without that test, `pkg/p2p` passes (494 s). The C43
  tests and the three whole-step tests pass, run alone with `-timeout
  60m`: the 100,000 run in 972 s with the pool-wide path on and off,
  the 10,000 rival in 3.3 s, the joins in 35 s.
- `-race` passes on `node`, `nodepolicy`, `store`, `tracking`, `wire`,
  `daemon`, `batchver`, `seriesver`, `series`, `poolentry`,
  `creditpool`, `creditchain`, `poolhist`, `tally`, `credit`, `engine`,
  `p2p`, `mempool`, `cli`, `registry`, `grind`, `wallet` and `rpc`.
- These pass 5 runs under `-race`:
  - the S804, S806, S807, S819, S821 and C43 short tests;
  - the D404 to D416, RK and BLUE-098 tests;
  - `TestStep6OrderIndependence*` and
    `TestStep7WholeStepAtEveryFloorAndCeiling`.
- Eight fuzzers (`FuzzScopeList`, `FuzzScope5Header`, `FuzzSection5`,
  `FuzzExtension`, `FuzzLayersReply`, `FuzzCreditPart`, `FuzzBatch`, and
  `poolentry`'s `FuzzDecode`) ran 30 s each with no failures.
- C18.2: `TestOrange079Catchup` and `TestOrange079Fan` (`ORANGE079=1`, a
  chain of 1,000 at 8 KiB, 25 ms each way). With one peer: 2.09 s and
  2.27 MB. With three peers: 2.08 s and 2.27 MB.
- Deep histories: in `TestOrange083Adoption` (`ORANGE083=1`,
  `O83_LIGHT=1000`, `O83_N=1258`, revert budget 1), the heavier rival
  from the pool root was selected in 1.23 s.
