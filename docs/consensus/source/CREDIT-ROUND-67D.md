# Credit-series Round 67, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 67. Red's only finding,
RED-212, was labelled backlog, so there was no Part C. Orange didn't run,
and White wasn't called (no wire or stored-format change).

- `main` at `19634f9` (#787 to #789):
  - **D369 (C40):** `PlanPoolEntryBy` ranks rivals by held pending
    payments first, then a paying entry over an empty one, then the
    rule's own key, then first seen.
  - **D370 (S8-05):** claims on the credit path. The wallet claims a
    closed batch's credit to the batch's claim address, in one output
    signed by its key, or refuses before sending. An open batch's claim
    goes to a fresh address.
  - **D371 (S8-06, partly):** settlement reads per level
    (`Engine.Settlement`, `poolhist.Pool.Settle`,
    `seriesver.Holder.BatchFrom`).
- **Red's #790 (RED-212):** a settlement read walks the selected history
  from the tip under the pools' lock, so it costs more the older the
  payment is. Backlog, to settle before S8-10 exposes the read.

**Result: 5 clear, 0 blocked. C40 is met. Nothing needs the owner.**

- **No validity rule changes.** `pkg/tx` is untouched. The closed and
  open claim rules are TE 3's (`tx.ErrClosedClaim`), unchanged. D370
  changes only what the wallet builds and when it refuses before sending.
- **C40 is met.** In `rank.better`, `paying` comes right after `held`
  under all three rules. `TestC40AnEmptyEntryNeverBeatsAPayingOneUnderAnyRule`
  covers each rule with an empty entry seen first, and with two counted
  layers on it. `TestS803RivalRulesRankHeldFirst` and the BLUE-095 and
  BLUE-096 tests pass unchanged. Only what the node names changes.
- **Settlement is a local read (B3.28).** It reads the tally and the
  history under their locks and changes nothing. A pending item never
  settles (RK5.6, BC3.26). The threshold is the receiver's own. A heavier
  rival without the payment unsettles it, since the read follows the
  selected history (`TestS806SettlementReadsPerLevel`).
- **RED-212, backlog: agreed.** Any fix (a cache, a running sum or a
  pace) must give the same `From` and `Bar` as the full walk, and must
  not stop the walk at a depth. A read that stopped early could call a
  payment settled on less than its real numbers. That would still be
  local, but it would mislead the receiver.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | D369, C40 | clear, **C40 met** | Paying over empty right after held, under every rule |
| 2 | D370, S8-05 claims | clear | Wallet only; TE 3's claim rules unchanged |
| 3 | D371, S8-06 settlement reads (partly) | clear | Local read of the selected history; changes no verdict |
| 4 | #790, RED-212 | clear (backlog agreed) | Local read cost; a fix must give the same numbers with no depth stop |
| 5 | #787, #788 | clear | White's and Black's R66 reviews |

## Notes

- **Carried:** C5, C7, C9 and C12.3 hold. C36 applies only if ORANGE-085
  P2 is adopted. Every other condition is met (C37 to C40).
- **S8-21** should run with `build.rivals` at each rule, as noted in R66
  D.

## How Black checked

- Read #789 on `main` at `19634f9`: D369 to D371; `rank` in
  `pkg/creditpool/creditpool.go`, `pkg/creditpool/settle.go`,
  `pkg/engine/settle.go`, `pkg/poolhist/settle.go`, `BatchFrom`,
  `pkg/wallet/pay.go` and `wallet.go`; the C40, S8-05 and S8-06 tests.
  Read Red's #790.
- On `main`: `go vet ./...` and `go test -count=1 ./...` pass. `-race`
  passes on `node`, `nodepolicy`, `store`, `tracking`, `wire`, `daemon`,
  `batchver`, `seriesver`, `series`, `poolentry`, `creditpool`,
  `creditchain`, `poolhist`, `tally`, `credit`, `engine`, `p2p`,
  `mempool`, `cli`, `registry`, `grind`, `wallet` and `rpc`. The C40,
  S803, S805, S806, BLUE-095 and BLUE-096 tests pass 5 runs under
  `-race`.
- Eight fuzzers (`FuzzScopeList`, `FuzzScope5Header`, `FuzzSection5`,
  `FuzzExtension`, `FuzzLayersReply`, `FuzzCreditPart`, `FuzzBatch`, and
  `tx`'s `FuzzDecode`) ran 30 s each with no failures.
- C18.2: `TestOrange079Catchup` and `TestOrange079Fan` (`ORANGE079=1`, a
  chain of 1,000 at 8 KiB, 25 ms each way) took 2.08 s and 2.27 MB with
  one peer, and 2.08 s and 2.28 MB with three.
- Deep histories: in `TestOrange083Adoption` (`ORANGE083=1`,
  `O83_LIGHT=1000`, `O83_N=1258`, revert budget 1), the heavier rival
  from the pool root was selected in 1.23 s.
