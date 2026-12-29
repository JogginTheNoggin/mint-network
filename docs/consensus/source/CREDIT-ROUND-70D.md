# Credit-series Round 70, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 70, the first round in which
Grey's Part A ran in lanes. Red re-tested RED-213 and RED-214 as fixed,
and its only new finding, RED-215, is backlog, so there was no Part C.
Orange didn't run. White was called for D378's wallet format 2 and
D377's proof format number, and reviewed them in #807.

- `main` at `b52c09b` (#800 to #805):
  - **#800 (D376):** lands BLUE-097. Its Go code is identical to
    `1b590ed4`, which Black read in R69 D.
  - **Wallet lane, #803:**
    - D377 (S8-07): credit proofs a wallet keeps and hands on, the
      credit chain read, and proof file formats (W-67).
    - D378: the wallet's `PO-` tags and wallet format 2.
    - D379: payment legs name their credit_id.
  - **History lane, #804:**
    - D380: the `batch` watch kind.
    - D381: carried and void on the credit path.
    - D382 (S8-16): `poon history` fields in credit-series names.
  - **Reads lane, #801:**
    - D383: batch versions and chain reads, and `poon batch list
      -versions`.
    - D384: the pool history read.
    - D385: the layers-by-level read.
  - **Bounty lane, #802:**
    - D386 (S8-09): bounty offers name a level and target.
    - D387: an offer can't be replayed at another level or target.
  - **#805:** the shared records.
- **Red's #806:** RED-215, a credit proof replays every credit entry from
  the credit root. Labelled backlog, and Black agrees.

**Result: 8 clear, 0 blocked. No new condition. Nothing needs the
owner.**

- **Nothing in this round changes what is taken, judged, weighed or
  selected.** The consensus packages changed only by adding reads:
  - `creditchain.Chain.Path`
  - `batchver.Versions.Parts`
  - `seriesver.Holder.Versions`, `Chain` and `BatchLayerStat`
  - `poolhist.Switch.Included`, filled inside `switchTo` from what it
    already holds
  - `poolhist.Pool.Below`, which walks parents and moves nothing

  `pkg/tx`, `pkg/layer`, `pkg/poolentry`, `pkg/credit` and `pkg/wire`
  are unchanged.
- **The credit proof carries what places its pool entry**, as R69 D
  asked for S8-07:
  - `CheckCreditProof` checks the head proof as `CheckHeadProof` does.
  - Each pool entry below goes through the peer's `poolentry.CheckForm`,
    linked by `previous` from the anchor to the proved one.
  - It replays the credit chain from the credit root through
    `creditchain.Chain.Add`, the node's own path with every witness
    checked, and that chain ends at the proved head.
  - The work it sums above a trusted anchor is each hash's own strength,
    with no layers. Its output names what it didn't check: a heavier
    rival, layers, other credits' entries, and an untrusted anchor. So it
    claims no selection.
- **The view token's reach stays bounded (C41.2).** `back` defaults to
  `credit.proof_window`. The view token never reaches the pool root, and
  the full token does. The head proof inside is taken at the selected
  tip, so the head table doesn't roll.
- **D378 and D379 are wallet habits.**
  - The witness message (`PO-witness-v1` ∥ tid) and the tid are
    unchanged. Since the tid covers credit_id, the network already
    refuses a witness made for another credit. D379 only checks that
    earlier, in the wallet's files.
  - The new key tags change which keys a seed gives. They don't change
    what a policy or address means.
  - `policy.NewSigner`'s HKDF info is left alone, so issuer and node
    keys in node policies don't move.
- **D381 keeps D357's lock order.** `recheckCredits` takes `ctMu`, then
  each credit's pools lock through `AtHead`. It is called from
  `afterPoolResults` with no engine lock held. Re-offering displaced
  transactions to the per-credit set is BLUE-094's existing step. The
  sort only names each one carried or void, and selection is untouched.
  B3.21 holds, since nothing here refuses a peer's credit entry.
- **The reads are local and bounded (RK13.2).**
  - Every page has a default and a ceiling.
  - The pool history read walks `After`, which costs the branches plus
    the page, never the history's length before the anchor.
  - A pool the node holds nothing of makes no pool history (D357).
  - As GETs, they open to the view token and change nothing.
- **The bounty market stays outside the history (D196).** D315's offer
  form is unchanged. A claim's nonce is checked as a layer at the
  offer's level on its target (`layer.Leveled`), so a layer ground
  elsewhere doesn't count. Workers still state their maximum strength
  (D202), and a claim under the series' floor is still an offence
  (Round 36).

## RED-215 (backlog, agreed): terms for the fix

No fork and no wrong answer. Empty credit entries with no holder
signature are the existing rule, which this finding doesn't question.
But the proof file format freezes at the first tag. A fix should
therefore land before the tag, as White also prefers (#807). Black's
terms for any fix:

- **A `since` start must give the same holdings as a full replay.** It
  is checked against state the receiver already holds (a kept proof),
  never against anything the sender states alone. A `since` entry that
  isn't on the chain is refused.
- **The proof from the credit root stays the default and stays
  checkable.** No check limit may make a credit's proof unprovable for
  good. "Delay or loss": a holder who can never hand on a checkable
  proof has lost something. So the fix must keep the limit above any
  proof the node makes and warn early, or offer `since`.
- **Pages on `GET /v1/credit/chain`** follow the other S8-10 reads: a
  default, a ceiling and `more`.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #800, BLUE-097 landed (D376) | clear | Code as read in R69 D. C41 holds |
| 2 | D377, S8-07 credit proofs and the credit chain read; W-67 | clear | Offline replay through the node's own checks. Names what it doesn't check. View-token reach bounded |
| 3 | D378, wallet format 2 and `PO-` tags | clear | Wallet only. Witness and policy meanings unchanged |
| 4 | D379, credit_id on payment legs | clear | The tid already binds credit_id. The wallet now checks it earlier |
| 5 | D380 to D382, batch watch kind, carried and void, S8-16 renames | clear | Told after taking. D357's lock order kept. Local names |
| 6 | D383 to D385, batch, pool history and layer reads | clear | Local reads, bounded, with no depth walk |
| 7 | D386, D387, S8-09 bounty at a level | clear | Market only. D315's form, with level and target bound in the offer id and the layer hash |
| 8 | #806, RED-215 | clear (backlog agreed) | Proof format only. Fix terms above, before the tag |

## Notes

- **Carried:** C5, C7, C9 and C12.3 hold. C36 applies only if ORANGE-085
  P2 is adopted. C37 to C41 are met, and nothing is open.
- **S8-21** should still run with `build.rivals` at each rule.

## How Black checked

- Read #800 to #805 on `main` at `b52c09b`: D376 to D387, and the diffs of
  `creditchain`, `batchver`, `seriesver` and `poolhist`. Also read
  `pkg/rpc/creditproof.go`, `poolhist.Pool.Below`,
  `engine.recheckCredits` and `afterPoolResults`, and the S807, S809,
  S810, S811, S813, S816, RK54, RK55 and W-67 tests. Read Red's #806.
- On `main`, `go vet ./...` and `go test -count=1 ./...` pass. `-race`
  passes on `node`, `nodepolicy`, `store`, `tracking`, `wire`, `daemon`,
  `batchver`, `seriesver`, `series`, `poolentry`, `creditpool`,
  `creditchain`, `poolhist`, `tally`, `credit`, `engine`, `p2p`,
  `mempool`, `cli`, `registry`, `grind`, `wallet` and `rpc`.
- These pass 5 runs under `-race`:
  - the S807, S809, S810, S811, S813, S816 and S817 tests;
  - the RK54, RK55, W-67 and BLUE-097 tests;
  - `TestSwitchNamesTheIncludedTIDs` and the bounty market tests;
  - `TestStep6OrderIndependence*` and
    `TestStep7WholeStepAtEveryFloorAndCeiling`.
- Eight fuzzers (`FuzzScopeList`, `FuzzScope5Header`, `FuzzSection5`,
  `FuzzExtension`, `FuzzLayersReply`, `FuzzCreditPart`, `FuzzBatch`, and
  `poolentry`'s `FuzzDecode`) ran 30 s each with no failures.
- C18.2: `TestOrange079Catchup` and `TestOrange079Fan` (`ORANGE079=1`, a
  chain of 1,000 at 8 KiB, 25 ms each way). With one peer: 2.10 s and
  2.27 MB. With three peers: 2.08 s and 2.28 MB.
- Deep histories: in `TestOrange083Adoption` (`ORANGE083=1`,
  `O83_LIGHT=1000`, `O83_N=1258`, revert budget 1), the heavier rival
  from the pool root was selected in 1.23 s.
