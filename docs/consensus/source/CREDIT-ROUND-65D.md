# Credit-series Round 65, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 65. Part D ran alongside Part C,
where Blue fixed RED-211. Orange didn't run. White was called for the
new grind job keys and reviewed them in #781.

- `main` at `1f96b8c` (#778, #779):
  - **D363 (BLUE-095) merged** as Black read it in R64 D (C38 met).
  - **D364 (S8-04, partly):** holdings by credit_id read from the credit
    chain (`creditpool.Holdings`, `Engine.CreditHoldings` and
    `CreditBalance`). The wallet pays on the credit path through a
    `wallet.Node` that holds each leg per credit. S8-02 is done: B3.21's
    tests on the ask and chase paths are in
    (`TestS802SecondSeenTakenOnAskAndChasePaths`).
  - **D365 (S8-08, partly):** grind jobs at a level and target.
    `Engine.GrindLeveled` searches; `Node.WorkLeveled` refuses a target
    the node doesn't hold, then takes the layer in through `AddLayer` and
    passes it on as type 17. New optional grind job keys `level` and
    `pool_id`.
- **Red's #780 (RED-211):** BLUE-095 ranked rivals by transaction count,
  so anyone holding two portions of a credit could keep other holders'
  payments out by sending a self-transfer with more transactions.
  In-round, agreed.
- **Blue's #782 (BLUE-096, D366):** rivals are ranked by how many of the
  node's own pending payments for that credit they include, then by
  transaction count, then first seen. Read once early, against C39's
  terms sent before the push.
- **No new wire message.** Type 17 is the existing leveled layer
  (`wire.TypeLeveled`, behind `FeatureCreditItems`), and `pkg/wire` is
  unchanged. The new grind keys are a local format (White, #781).

**Result: 7 clear, 0 blocked. C39 is new and met by BLUE-096. Nothing
needs the owner.**

- **Nothing in this round changes what is taken, judged or weighed.**
- **Holdings are a read.** `Holdings` reads the portions at the credit's
  head through `AtHead` and makes no pool history. A switch to a heavier
  rival spend moves them as the history moves (RK5.1,
  `TestS804HoldingsFollowASwitchToAHeavierRivalSpend`).
- **A ground layer gets a peer's checks.** `WorkLeveled` takes the layer
  in through `AddLayer`, the path a peer's type 17 takes, and sends it
  only when it counted. A target the node doesn't hold is refused before
  any search, since a layer on it wouldn't count (G9.2). A batch layer
  isn't ground here. `TestS808GrindLeveledFindsTheStrongestAndCountsTries`
  shows the midstate search gives the same layer hash as
  `Leveled.Hash`, with one worker and with three.
- **B3.21 is now shown on every path** (push in R64, ask and chase here):
  a peer's credit entry holding a payment this node's set refused is
  taken and selected.

## C39 (new, RED-211): met by BLUE-096

**C39** replaces C38's ranking and keeps its properties.
`PlanPoolEntry` ranks rivals on one head by how many of this node's
pending payments for that credit they include, then by transaction
count, then by first seen. It touches nothing that is taken, checked,
weighed or selected.

| Path | BLUE-096 |
| --- | --- |
| The plan only | `PlanPoolEntryHeld` with `rank.better` (held, then txs, then `pendSeq`). `makeRoom`, `AddCreditEntry`, Prune and selection are unchanged, and an entry with no held payment is still kept and taken |
| Lock order (D357) | `Engine.heldTIDs` takes and releases `ctMu` before `PlanPoolEntryHeld` takes the pools' lock. Nothing reads the per-credit set inside it. A stale snapshot only changes what this node names |
| Owner plays no part | No sender is read. A peer's entry with both held payments beats the node's own with one, and with the same held payments a peer's first-seen entry beats the node's own later one (`TestBlue096HeldPaymentsDecideNotWhoseEntryItIs`, 20 identical builds) |
| Nothing unproven steers it (RK6.3) | Only tids in the node's own set, the transaction count and `pendSeq` are read |
| C38 holds | An empty entry has 0 held and 0 transactions, so it never beats a paying one. BLUE-095's tests pass unchanged |
| A heavier history still wins (C9) | `TestBlue096AHeavierHistoryNamingTheSelfTransferStillWins` |

Held tids are taken only for credits of that pool and matched under the
pool's own series hash, the same one `creditHome` gives. S8-03's rule
must keep C39, and its RK6.3 test should include a rival that carries
more transactions but leaves out a held payment.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | D363, BLUE-095 merged | clear | As read in R64 D; C38 met |
| 2 | D364, S8-04 holdings (partly); S8-02 done | clear | A read at the selected head; B3.21 on every path |
| 3 | D365, S8-08 leveled grind (partly) | clear | Layers taken through `AddLayer` and sent only when counted; no new wire form |
| 4 | D365, grind job keys `level` and `pool_id` | clear | Local format; White's W-64 (an older build drops them from a job entry) is compatibility only, not consensus |
| 5 | #780, RED-211 | clear (in-round agreed) | Node policy (NP 10) |
| 6 | #782, BLUE-096 (D366) | clear, **C39 met** | Only which pending entry this node names |
| 7 | White's #781 | noted | White's matter |

## Notes

- **For Grey (R66 A):** merge BLUE-096 (#782) with D366.
- **Carried:** C5, C7, C9 and C12.3 hold. C36 applies only if ORANGE-085
  P2 is adopted. Every other condition is met (C37 to C39 included).

## How Black checked

- Read #779 on `main` at `1f96b8c`: D363 to D365;
  `creditpool.Holdings`, `pkg/engine/holdings.go` and `leveled.go`,
  `Node.WorkLeveled`, p2p's `onBuilt`, `pkg/grind/jobs.go`; the S8-02
  path tests and the S8-04 and S8-08 tests. Read Red's #780. Read
  BLUE-096 at `a266b37` (records at `fe2c2da`, docs only) and its tests.
- On `main`: `go vet ./...` and `go test -count=1 ./...` pass. `-race`
  passes on `node`, `nodepolicy`, `store`, `tracking`, `wire`, `daemon`,
  `batchver`, `seriesver`, `series`, `poolentry`, `creditpool`,
  `creditchain`, `poolhist`, `tally`, `credit`, `engine`, `p2p`,
  `mempool`, `cli`, `registry`, `grind` and `wallet`. The S802, S804,
  S808 and BLUE-095 tests pass 5 runs under `-race`.
- On BLUE-096: `go vet` on the changed packages and the full suite pass.
  The BLUE-096, BLUE-095 and S802 tests pass 5 runs under `-race`.
- Eight fuzzers (`FuzzScopeList`, `FuzzScope5Header`, `FuzzSection5`,
  `FuzzExtension`, `FuzzLayersReply`, `FuzzCreditPart`, `FuzzBatch`, and
  `layer`'s `FuzzDecode`) ran 30 s each with no failures.
- C18.2: `TestOrange079Catchup` and `TestOrange079Fan` (`ORANGE079=1`, a
  chain of 1,000 at 8 KiB, 25 ms each way) took 2.08 s and 2.27 MB with
  one peer, and 2.08 s and 2.28 MB with three.
- Deep histories: in `TestOrange083Adoption` (`ORANGE083=1`,
  `O83_LIGHT=1000`, `O83_N=1258`, revert budget 1), the heavier rival
  from the pool root was selected in 1.23 s.
