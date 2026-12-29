# Credit-series Round 64, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 64. Part D ran alongside Part C,
where Blue fixed RED-210. Orange didn't run.

- `main` at `561bd89` (#774, #775):
  - **D359 (BLUE-094) merged** as Black read it in R63 D (C37 met).
  - **D360 (S8-02, partly):** the credit-path builder.
    `Engine.BuildCreditEntry` builds on the credit's head from the
    per-credit pending set. `creditpool.PlanPoolEntry` and
    `Engine.BuildPoolEntry` build a pool entry on the pool's selected
    tip. `Node.BuildCreditEntry` and `BuildPoolEntry` take each item in
    through `AddCreditEntry` or `AddPoolPage`, the same checks a peer's
    item gets, and p2p passes it on as type 15 or 16.
  - **D361 (S8-12):** `series new` refuses the old flags with a pointer;
    `series info` shows `supply_ceiling` and `implied_batches`.
  - **D362:** ORANGE-086 stays backlog.
  - Black's five R63 D amendments are folded into the step 8 list, with
    the whole-step test as S8-21.
- **Red's #776 (RED-210):** the builder named the first seen credit entry
  on a head, so a stranger's empty entry (no key needed) kept a payment
  out of every pool entry. In-round, agreed.
- **Blue's #777 (BLUE-095, D363):** `PlanPoolEntry` names the entry with
  the most transactions, with first seen as the tie-break. Read once
  early, against C38's terms sent before the push.
- No new wire message: built items go out as types 15 and 16 behind
  `FeatureCreditItems`, as a peer's do. No stored-format change, and the
  new `series info` fields are local output. White isn't called.

**Result: 6 clear, 0 blocked. C38 is new and met by BLUE-095. Nothing
needs the owner.**

- **Nothing in this round changes what is taken, judged or weighed.**
- **A built item gets a peer's checks.** It is taken in through
  `AddCreditEntry` or `AddPoolPage`. The only difference is a zero
  `Sender`, which means the item isn't charged to a revert budget (a
  pace, not a check). An item not taken in (`Missing`, `Deferred`,
  `Unknown`) is `ErrNotTaken` and is never sent (RK10.3).
- **The builder gets no advantage (R63 D amendment 3, C9).** It builds
  only on the selected tip (`Head`, `p.hist.Tip()`). Whose entries it
  names plays no part, and what it builds is weighed as any item.
  `TestS802PeerEntryWithSecondSeenTakenAndHeavierWins` shows a peer's
  heavier history replacing the node's own build.
- **B3.21 on the push path is shown.** A peer's credit entry holding the
  transaction this node's set refused is taken, and its pool history is
  selected once heavier. The ask and chase paths go through the same
  `node.AddCreditEntry`, which never asks the pending set. Their tests
  are still owed under S8-02 (D360's "Left").
- **`poolentry.Plan` and `Grind`** split `Build` without changing what it
  makes. `Grind` returns a copy, and the vectors and fuzzers pass.
  Starting the nonce at 0 means two nodes building the same entry make
  the same item, which is harmless.

## C38 (new, RED-210): met by BLUE-095

**C38:** `PlanPoolEntry`'s choice among pending credit entries on one
head prefers what an entry carries, uses first seen only as the
tie-break, and touches nothing that is taken, checked, weighed or
selected. These are the paths, and how BLUE-095 covers each:

| Path | BLUE-095 |
| --- | --- |
| `PlanPoolEntry` only | `better()`: more transactions, then lower `pendSeq`. The pending set's take, `makeRoom`, Prune and selection are unchanged, and an empty entry is still kept and taken |
| Owner plays no part | No `Sender` in the comparison. `TestBlue095WhatAnEntryCarriesDecidesNotWhoseItIs`: a peer's paying entry beats the node's own earlier empty one, and of two one-transaction entries the first seen (a peer's) beats the node's own |
| Nothing unproven steers it (RK6.3) | Only the entry's own transaction count and arrival order are read: no stated weight, no Total |
| Deterministic | `pendSeq` is unique per kept entry, so map order never decides (20 plans give the same entry) |
| A heavier history still wins (C9) | `TestBlue095AHeavierHistoryNamingTheEmptyEntryStillWins` |

Counting transactions in place of `worth` is accepted. Every pending
entry on the head was checked at that head when taken, so a larger count
means more payments valid there. S8-03's rule must keep this property,
and its RK6.3 test should include an empty rival that arrived first.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | D359, BLUE-094 merged | clear | As read in R63 D; C37 met |
| 2 | D360, S8-02 builder (partly) | clear | Built items take a peer's checks and travel only on the credit path; no own advantage (C9) |
| 3 | D361, S8-12 | clear | CLI flags and local output only |
| 4 | D362, ORANGE-086 backlog; the list's amendments and S8-21 | clear | As agreed in R63 D. The list's count line still says 20 items; with S8-21 it is 21 |
| 5 | #776, RED-210 | clear (in-round agreed) | Node policy (NP 10); no consensus matter |
| 6 | #777, BLUE-095 (D363) | clear, **C38 met** | Only which pending entry this node names |

## Notes

- **For Grey (R65 A):** merge BLUE-095 (#777) with D363; fix the step 8
  count line (21 items).
- **Still owed under S8-02:** B3.21 tests on the ask and chase paths.
- **Carried:** C5, C7, C9 and C12.3 hold. C36 applies only if ORANGE-085
  P2 is adopted. Every other condition is met (C37, C38 included).

## How Black checked

- Read #775 on `main` at `561bd89`: D359 to D362; `pkg/engine/builder.go`,
  `pkg/node/builder.go`, `creditpool.Head` and `PlanPoolEntry`,
  `poolentry.Plan` and `Grind`, p2p's `onBuilt`; the S8-02 and S8-12
  tests; the step 8 list's changes. Read Red's #776. Read BLUE-095 at
  `e570ba6` (records `ae3a861`, docs only) and its tests.
- On `main`: `go vet ./...` and `go test -count=1 ./...` pass. `-race`
  passes on `node`, `nodepolicy`, `store`, `tracking`, `wire`, `daemon`,
  `batchver`, `seriesver`, `series`, `poolentry`, `creditpool`,
  `creditchain`, `poolhist`, `tally`, `credit`, `engine`, `p2p`,
  `mempool`, `cli` and `registry`. The S802, S801, BLUE-094, S812 and
  S813 tests pass 5 runs under `-race`.
- On BLUE-095: `go vet` on the changed packages and the full suite pass.
  `-race` passes on `creditpool` and `engine`, and the BLUE-095 and S802
  tests pass 5 runs under `-race`.
- Eight fuzzers (`FuzzScopeList`, `FuzzScope5Header`, `FuzzSection5`,
  `FuzzExtension`, `FuzzLayersReply`, `FuzzCreditPart`, `FuzzBatch`, and
  `poolentry`'s `FuzzDecode`), 30 s each, found no failures.
- C18.2: `TestOrange079Catchup` and `TestOrange079Fan` (`ORANGE079=1`, a
  chain of 1,000 at 8 KiB, 25 ms each way) took 2.09 s and 2.27 MB with
  one peer, and 2.07 s and 2.28 MB with three.
- Deep histories: in `TestOrange083Adoption` (`ORANGE083=1`,
  `O83_LIGHT=1000`, `O83_N=1258`, revert budget 1), the heavier rival
  from the pool root was selected in 1.23 s.
