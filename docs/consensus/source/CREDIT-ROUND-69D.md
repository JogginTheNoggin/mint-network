# Credit-series Round 69, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 69. Part D ran alongside Part C,
where Blue fixed RED-213 and RED-214 (BLUE-097). Orange didn't run.
White was called for the new node.json key and the proof check output,
and reviewed them in #797.

- `main` at `d8fb7f7` (#793 to #795):
  - **D374 (S8-11, partly):** credit-path watch kinds. `Node.ObservePools`
    and `PoolEvent` report a credit entry or pool entry taken in, a
    history switch and a batch switch. The RPC gets `Handler.Routes` and a
    route-table walk that shows the view token opens no write.
  - **D375 (S8-17):** head proofs. `poolhist.Pool.Proof`,
    `creditpool.Series.HeadProof`, `Engine.HeadProof`, `GET
    /v1/proof/head`, `poon proof head` and `poon proof check`
    (`rpc.CheckHeadProof`, with no node).
- **Red's #796:**
  - **RED-213:** `poon proof check` says ok for a proof on a made-up pool
    entry.
  - **RED-214:** a proof as of an old pool entry rolls the head table
    across the history under the pools' lock, from the view token.
  - Both are in-round, and Black agreed.
- **Blue's #798 (BLUE-097, D376):** fixes both against C41, whose terms
  Black sent before the push. Black read it once early, at `1b590ed4`.
  #798 adds only records on top (`0c91801d`).

**Result: 6 clear, 0 blocked. C41 is new and met by BLUE-097. Nothing
needs the owner.**

- **Nothing in this round changes what is taken, judged, weighed or
  selected.** The head root rule (HR) is unchanged. The proofs read it
  and check it.
- **The head table always moves before it is read.** Black checked every
  reader of `p.heads` in `pkg/poolhist`:
  - `Heads()` moves to the tip first.
  - `insert` moves to the parent first.
  - Prune moves to the tip before it drops anything.
  - `switchTo` moves to the new tip.

  `moveTo` rolls back to the fork and applies forward from wherever the
  table stands. So when D375's `Proof` left the table at `at`, the
  answers were never wrong, only the cost moved, which is RED-214. Since
  BLUE-097, `Proof` leaves the table at the tip on every path.
- **Watch events are told after the item is taken in, outside the node's
  lock.** The hub sends to each subscriber without blocking and drops
  when its buffer is full. A slow watcher can't hold up taking items in.
  Events come from peers' items and the node's own alike, so nothing
  favours the node's own items.
- **The route walk agrees with `ServeHTTP`.** The view token gets GET and
  HEAD only. Every other method needs the full token.

## C41 (new, RED-213 and RED-214): met by BLUE-097

Neither finding is a fork. A head proof is a local read, and its check
decides nothing the node takes. But S8-07 plans to hand these proofs to
light verifiers, so the check must not overstate what it shows. A read
from the view token must not be able to roll shared state across the
whole history under the pools' lock.

**C41.1 (RED-213).** Paths: `rpc.CheckHeadProof` and `poon proof check`.

| Term | BLUE-097 |
| --- | --- |
| The checks a peer's pool entry gets on its own, with no new rule | `poolentry.CheckForm` after the hash and pool match. Strength under the series' minimum gives `ErrWeak` |
| The output never says ok alone | `head_matches_pool_entry: true`, a `not_checked` list (place in a history, weight, whether selected), and a note that the proof binds the head to that pool entry only |
| Test | `TestBlue097AForgedPoolEntryUnderTheMinimumStrengthFails`: Red's forgery fails, and a ground entry passes. `TestBlue097ProofCheckNamesWhatItDidNotCheck`. The S817 forgery tests pass unchanged |

**C41.2 (RED-214).** Paths: `poolhist.Pool.Proof`,
`creditpool.Series.HeadProof` and `GET /v1/proof/head`.

| Term | BLUE-097 |
| --- | --- |
| The table is back at the tip when `Proof` returns | `defer p.moveTo(p.tip)` after the bound check, on every path |
| A bound applies to the view token only, as a setting with a floor and a ceiling, and refuses clearly | `credit.proof_window` (floor 1, ceiling 1024, default 64). `recent` walks at most `window` parents before anything moves. Anything older, or on a rival history, is `ErrProofTooOld`, a 403 that names the setting |
| The full token keeps any held pool entry, with no depth stop | `ServeHTTP` marks the full token in the request context. `HeadProof` then passes window -1 |
| Served proofs are unchanged, and so is everything taken, checked or selected | The proof is built as before. `pkg/poolentry`, selection and Prune are untouched |
| Test | `TestBlue097ProofWindowAndTheTableBackAtTheTip` at depth 20,000: the oldest entry is refused in under 1 ms with no move. With no window, the proof is the same byte for byte. The table stands at the tip after every read. `TestBlue097TheViewTokenIsServedWithinTheProofWindow` |

The window limits only what this node serves to the view token. The
node still takes, keeps and selects every pool entry as before, so the
owner's rule on depth limits is kept.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | D374, S8-11 watch kinds and route walk (partly) | clear | Events are told after taking, outside the lock, with no blocking send. The view token opens no write |
| 2 | D375, S8-17 head proofs | clear | Read and check the head root rule, unchanged. Each reader moves the table first, so no answer is wrong |
| 3 | #796, RED-213 | clear (in-round, agreed) | A local check that overstated what it shows. C41.1 |
| 4 | #796, RED-214 | clear (in-round, agreed) | A local read cost from the view token. C41.2 |
| 5 | #798, BLUE-097 (D376) | clear, **C41 met** | Peer's form rule offline; the window is view-token only and settable; the table is at the tip after every read |
| 6 | #793; White's #797 (W-67) | clear / noted | Black's R68 review. W-67 (a `format` field in the proof file) is compatibility, not consensus |

## Notes

- **For Grey (R70 A):** merge BLUE-097 (#798) with D376.
- **For S8-07:** a proof a wallet hands on needs more than the proof
  itself. It must carry what places the pool entry, such as its chain
  back to an anchor the verifier trusts, with weight, or the verifier's
  own node's settlement read. `CheckHeadProof` alone is never proof of
  ownership. Black will read S8-07 against this.
- **Carried:** C5, C7, C9 and C12.3 hold. C36 applies only if ORANGE-085
  P2 is adopted. C37 to C41 are met, and nothing is open.
- **S8-21** should still run with `build.rivals` at each rule.

## How Black checked

- On `main` at `d8fb7f7`, read #795: D374 and D375;
  `pkg/poolhist/proof.go` and each `moveTo` caller; `creditpool/settle.go`;
  `engine/settle.go`; `pkg/node/poolevents.go` and `pools.go`;
  `pkg/watch/hub.go`; `pkg/rpc/proof.go`, `rpc.go` and `view.go`;
  `pkg/cli/proof.go`; the S811 and S817 tests. Also read Red's #796.
- BLUE-097 at `1b590ed4`: read `poolhist/proof.go`, `creditpool`
  `Config.ProofWindow` and `HeadProof`, `nodepolicy`
  `BoundCreditProofWindow`, `rpc` `fullKey` and `CheckHeadProof`,
  `cli/proof.go`, and the BLUE-097 tests.
- On `main`, `go vet ./...` and `go test -count=1 ./...` pass. `-race`
  passes on `node`, `nodepolicy`, `store`, `tracking`, `wire`, `daemon`,
  `batchver`, `seriesver`, `series`, `poolentry`, `creditpool`,
  `creditchain`, `poolhist`, `tally`, `credit`, `engine`, `p2p`,
  `mempool`, `cli`, `registry`, `grind`, `wallet` and `rpc`. These pass
  5 runs under `-race`: the S811 and S817 tests, the RED-212 test,
  `TestStep6OrderIndependence*` and
  `TestStep7WholeStepAtEveryFloorAndCeiling`.
- On BLUE-097 (`1b590ed4`): `go vet ./...` and the full suite pass.
  `-race` passes on `poolhist`, `creditpool`, `engine`, `rpc`, `cli`,
  `nodepolicy` and `node`. The BLUE-097, S811 and S817 tests and
  `TestLimitsBounds` pass 5 runs under `-race`.
- Eight fuzzers (`FuzzScopeList`, `FuzzScope5Header`, `FuzzSection5`,
  `FuzzExtension`, `FuzzLayersReply`, `FuzzCreditPart`, `FuzzBatch`, and
  `poolentry`'s `FuzzDecode`) ran 30 s each with no failures.
- C18.2: `TestOrange079Catchup` and `TestOrange079Fan` (`ORANGE079=1`,
  a chain of 1,000 at 8 KiB, 25 ms each way). With one peer: 2.14 s and
  2.27 MB. With three peers: 2.12 s and 2.28 MB.
- Deep histories: in `TestOrange083Adoption` (`ORANGE083=1`,
  `O83_LIGHT=1000`, `O83_N=1258`, revert budget 1), the heavier rival
  from the pool root was selected in 1.23 s.
