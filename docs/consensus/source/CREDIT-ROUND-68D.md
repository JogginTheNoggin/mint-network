# Credit-series Round 68, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 68. Red found nothing new and
re-tested RED-212 as fixed, so there was no Part C. Orange didn't run.
White wasn't called, because nothing changed on the wire or on disk.

- `main` at `6603e75` (#791, #792):
  - **D372 (RED-212):** `poolhist.Pool.Settle` reads settlement from
    branch sums instead of walking the history. Beside the existing
    own(p) tree, each branch keeps a Fenwick tree over each pool entry's
    pool part (`pbit`) and one per credit over own(m) (`xs`). `Touch`
    keeps them current.
  - **D373 (S8-10, S8-14, both partly):** three GET reads
    (`/v1/settlement`, `/v1/credit/holdings`, `/v1/credit/pending`), a
    credit-path wallet node, and `-credit-path` on the wallet commands
    and `poon pay`. `poon claim` refuses a closed-batch claim to any
    address other than the claim address before sending.

**Result: 3 clear, 0 blocked. Nothing needs the owner, and no condition
is open.**

- **D372 sits beside selection and doesn't change it.** It touches
  `pkg/poolhist`, the package that selects a pool's history, so Black
  read each change:
  - `node.own`, `branch.bit`, `cum`, `after` and `fork`, the sums that
    selection reads, are unchanged.
  - The new `pw`, `xw`, `xi`, `pbit` and `xs` are only written by
    `insert`, `drop` and `Touch`, and only read by `Settle` (`pcum`,
    `xcum`).
  - A fall rebuilds that branch's tree. Branches only grow at the end and
    pop from the end, so a branch's positions never move.
- **RED-212's terms are met (R67 D).** The test compares the full walk,
  kept as `settleWalk`, with the new read and gets the same Pool, Credit,
  Own, From and Bar in every case: three transactions, 50 entries above,
  layers below and above p, a switch to a heavier rival that keeps p, and
  20,000 entries above. The read stops at no depth: it costs the forks on
  the selected history times log n.
- **The reads are local (B3.28).** Each one answers from checked state
  under the selected batch versions. Every input is bounded (RK13.2). As
  GETs, they open to the view token (G21.5), and they change nothing.
- **The claim refusal is TE 3's rule, applied early.** `pkg/tx` is
  untouched. `poon claim` refuses before sending what the network would
  refuse anyway (D370's rule for the key-file command).
- **Order independence and the whole-step tests still hold** with the
  new sums: `TestStep6OrderIndependence*` and
  `TestStep7WholeStepAtEveryFloorAndCeiling` each pass 5 runs under
  `-race`.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | D372, RED-212 settlement sums | clear | Same numbers as the walk, with no depth stop; selection's sums untouched |
| 2 | D373, S8-10 reads and S8-14 credit-path wallet (partly) | clear | Local reads and wallet; the claim refusal is TE 3's rule, before sending |
| 3 | #791 | clear | Black's R67 review |

## Notes

- **Carried:** C5, C7, C9 and C12.3 hold. C36 applies only if ORANGE-085
  P2 is adopted. C37 to C40 are met, and nothing is open.
- **S8-21** should still run with `build.rivals` at each rule.

## How Black checked

- Read #792 on `main` at `6603e75`: D372 and D373; the
  `pkg/poolhist/poolhist.go`, `branch.go` and `settle.go` changes and
  `red212_test.go`; `pkg/rpc/creditread.go` and `walletnode.go`;
  `pkg/cli/node.go` and `wallet.go`; the S8-10 and S8-14 tests.
- On `main`, `go vet ./...` and `go test -count=1 ./...` pass. `-race`
  passes on `node`, `nodepolicy`, `store`, `tracking`, `wire`, `daemon`,
  `batchver`, `seriesver`, `series`, `poolentry`, `creditpool`,
  `creditchain`, `poolhist`, `tally`, `credit`, `engine`, `p2p`,
  `mempool`, `cli`, `registry`, `grind`, `wallet` and `rpc`. The
  RED-212, S806, S810, S814, step 6 order and step 7 whole-step tests
  pass 5 runs under `-race`.
- Eight fuzzers (`FuzzScopeList`, `FuzzScope5Header`, `FuzzSection5`,
  `FuzzExtension`, `FuzzLayersReply`, `FuzzCreditPart`, `FuzzBatch`, and
  `poolentry`'s `FuzzDecode`) ran 30 s each with no failures.
- C18.2: `TestOrange079Catchup` and `TestOrange079Fan` (`ORANGE079=1`, a
  chain of 1,000 at 8 KiB, 25 ms each way) took 2.08 s and 2.27 MB with
  one peer, and 2.08 s and 2.27 MB with three.
- Deep histories: in `TestOrange083Adoption` (`ORANGE083=1`,
  `O83_LIGHT=1000`, `O83_N=1258`, revert budget 1), the heavier rival
  from the pool root was selected in 1.23 s.
