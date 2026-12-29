# Credit-series Round 71, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 71, Grey's second round in
lanes. Part D ran alongside Part C, where Blue fixed RED-216. Orange
didn't run. White reviewed in parallel (#817).

- `main` at `d7ed13d` (#810 to #815):
  - **#810:** lane decision numbers reserved, and RED-215 sent to the
    backlog.
  - **Proof lane, #811:**
    - D391: RED-215 fixed. A credit proof can start after a kept credit
      entry (`since`).
    - D392: a size warning, `-max-mib`, and pages on the credit chain
      read.
  - **Grind lane, #812:**
    - D395: `-work N|auto` on `poon build credit|pool`.
    - D396: O12.3 measured.
    - D397: the S8-19 test inventory.
  - **Margin lane, #813:**
    - D393 (S8-06): the margin against a known rival.
    - D394: the margin on `GET /v1/settlement`.
  - **Pay lane, #814:**
    - D388 (S8-04): a submitted payment taken on the credit path alone.
    - D389: the wallet commands read the credit path by default.
    - D390: `poon address` by credit.
  - **#815:** the shared records.
- **Red's #816 (RED-216):** the margin read paired every conflicting
  spender with every held tip, so a payer could stall it at about N².
  In-round, and Black agreed.
- **Blue's #818 (BLUE-098, D398):** fixes it against C42, whose terms
  Black sent before the push. Black read it once early, at `6c066c9d`.
  #818 adds only records on top.

**Result: 8 clear, 0 blocked. C42 is new and met by BLUE-098. Nothing
needs the owner.**

- **Nothing in this round changes what is taken, judged, weighed or
  selected.** In the consensus packages, R71 added:
  - `creditchain.Depth`, `After` and `PathPage`, which are reads;
  - `seriesver.AllPools`, a read;
  - the `poolhist` spends index, which is written as pool entries are
    held and dropped and read only by `rival`.

  `pkg/tx`, `layer`, `poolentry`, `credit` and `wire` are unchanged.
- **D388 holds a submitted payment only if it is valid under TE 3 at its
  credit's head:**
  - It's taken only when the pool-wide pool refuses it for lacking its
    inputs (`ErrMissingInput`, `ErrNotClaimed`, `ErrDependsOnPending`).
  - The per-credit set then runs the full check, witnesses included.
    It's marked as not the node's own, so it can't make room by evicting
    a peer's transaction.
  - It's not forwarded, and a peer's transaction still goes through
    `HandleTx` unchanged.
  - Peers get the payment inside a credit entry, which they take on the
    credit path whatever their own set holds (B3.21). So nodes still
    agree on each path's valid and heavier history.
  - The C37 sync only removes tids that the pool-wide path lets go of,
    so a credit-only payment leaves only when it is built in or ages
    out.
- **D391 meets Black's R70 D terms for `since`:**
  - `CheckCreditProof` refuses a trimmed proof alone.
  - `CheckCreditProofKept` checks the kept full proof first, in full and
    with nothing trusted. It refuses a kept proof that is trimmed or of
    another credit. It requires `since` on the kept chain, then replays
    the trimmed chain on it through `creditchain.Chain.Add`. So the
    holdings come from the same entries passing the same checks from the
    same credit root as a full replay.
  - The proof from the root stays the default.
- **D392 leaves no proof the node makes unprovable for good.** The check
  limit can be raised (floor 64 MiB, ceiling 4096 MiB), the maker warns
  at half the default, and the chain read has pages.
- **D393's conflict rule is the design's.**
  - A rival is a held inactive history holding another transaction that
    spends one of the payment's portions, or another claim of the same
    credit. A credit's first credit entry holds exactly one claim, and
    the head table refuses a second spend.
  - The same tid elsewhere doesn't count, and a selected entry is never
    a rival.
  - The margin is `cum(tip) − cum(rival)`, the difference selection
    compares after their fork. `Settled`, `From`, `Bar` and `Own` don't
    read it (RK5.6, BC3.26, B3.28).
  - It finds only direct conflicts, not a double spend of an ancestor.
    That is now stated in the reply's documentation (C42.2). The bar
    stays the safe bound (PP 7.5).
- **D389 and D390 are local reads and a client default. D395 to D397
  are grind choices, a measurement and a document.**

## C42 (new, RED-216): met by BLUE-098

**C42.1.** Paths: `poolhist.Pool.rival`, `descends` and `indexSpends`
(on insert and drop), and every caller of `Settle`: `creditpool`
`Settlement`, `Engine.Settlement`, `GET /v1/settlement` and
`WalletNode.creditPayment`.

| Term | BLUE-098 |
| --- | --- |
| Rival and Rivals are exactly today's answers | Conflicts are grouped by branch (`branchConflicts`: positions sorted, with the running lowest tid). Each tip walks its branches as `descends` did, and each branch appears once on a history, so `lowestUpTo(pos)` gives the same spend as checking each conflict. Tip, fork, spend, Payment, Weight and count are unchanged, and the tests compare with the old pairwise read (`RivalPairs`) |
| About conflicts plus leaves times forks, with an O(1) delete | Cost is conflicts·log plus tips·forks·log. Each key's spenders are a set, so a drop removes its own `(n, tid)` only |
| No depth stop, no cap on the named rival | Neither |
| Nothing taken, checked or selected changes | Only `rival` and `indexSpends` changed |
| Tests | 16,000 siblings: `Settle` in 24 ms (1.53 s before), naming the pairwise rival. `Prune(8)` as before D393. Two-conflict cases on one and two branches. `lowestUpTo` against a scan. S806 and RED-212 tests unchanged |

**C42.2.** `rpc.MarginReply`'s comment and `docs/modules/rpc.md` say
that the margin covers conflicts with the transaction's own inputs (or,
for a claim, its credit) only. A reply without it means only that no
such rival is held, never that the payment is safe. The reply bytes are
unchanged.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | D388, S8-04 credit-only submitted payment | clear | Full TE 3 check at the credit's head. Own interface only, not forwarded, no make-room advantage. Peers take it in credit entries (B3.21) |
| 2 | D389, D390, credit-path wallet default and address by credit | clear | Local reads and a client default. Bounded pages |
| 3 | D391, D392, RED-215 fixed | clear | R70 D terms met. A trimmed proof checks only on a kept full proof, with the same holdings. No proof unprovable for good |
| 4 | D393, D394, margin against a known rival | clear | The design's conflict rule. A local read that settles nothing. Scope stated (C42.2) |
| 5 | D395 to D397 | clear | Grind choices, a measurement, a document |
| 6 | #816, RED-216 | clear (in-round, agreed) | A local read cost fed by peers. C42.1 |
| 7 | #818, BLUE-098 (D398) | clear, **C42 met** | Same answers, linear read, O(1) delete. No cap or depth stop |
| 8 | #810, #815; White's #817 | clear / noted | Records |

## Notes

- **For Grey (R72 A):** merge BLUE-098 (#818) with D398.
- **For S8-19 (peer side):** peers must take a credit-only transaction
  the way D388 takes this node's. Until then the node's own submitted
  payments are held pending where a peer's copy isn't. That only affects
  what each node holds pending, not what anyone takes in an entry. Black
  will read it in that Part D.
- **A flaky test, not this round's:** `TestImpliedIDFarOutInBoundedMemory`
  (`pkg/series`) failed once in the full suite on BLUE-098's commit,
  while another test run was loading the machine. It passes 5 runs alone
  on both `main` and BLUE-098, and neither changes `pkg/series`. The
  cause: it reads `HeapAlloc` right after 8 million hashes with no GC, so
  garbage the collector hasn't reached yet counts as growth. Calling
  `runtime.GC()` before the second read would measure only what is
  retained. Backlog, for Grey.
- **Carried:** C5, C7, C9 and C12.3 hold. C36 applies only if ORANGE-085
  P2 is adopted. C37 to C42 are met, and nothing is open.
- **S8-21** should still run with `build.rivals` at each rule.

## How Black checked

- Read #810 to #815 on `main` at `d7ed13d`: D388 to D397;
  `Engine.SubmitTx`, `lacksInputs`, `holdCreditTx` and `syncCredits`;
  `poolhist/settle.go` (`rival`, `indexSpends`, `descends`);
  `rpc.CheckCreditProofKept` and `JoinCreditProof`; the `creditchain`
  and `seriesver` diffs; the S804, S806, S808, S810, S814 and RED-215
  tests. Read Red's #816. Read BLUE-098 at `6c066c9d` and its tests.
- On `main`, `go vet ./...` and `go test -count=1 ./...` pass. `-race`
  passes on `node`, `nodepolicy`, `store`, `tracking`, `wire`, `daemon`,
  `batchver`, `seriesver`, `series`, `poolentry`, `creditpool`,
  `creditchain`, `poolhist`, `tally`, `credit`, `engine`, `p2p`,
  `mempool`, `cli`, `registry`, `grind`, `wallet` and `rpc`. These pass
  5 runs under `-race`:
  - the S804, S806, S807, S808, S809, S810, S811, S813, S814, S816 and
    S817 tests;
  - the RK, RED-215 and BLUE-097 tests;
  - `TestStep6OrderIndependence*` and
    `TestStep7WholeStepAtEveryFloorAndCeiling`.
- On BLUE-098 (`6c066c9d`): `go vet ./...` passes, and the full suite
  passes except `TestImpliedIDFarOutInBoundedMemory` once (see Notes).
  `pkg/series` then passes alone. `-race` passes on `poolhist`,
  `creditpool`, `engine`, `rpc`, `cli`, `nodepolicy` and `node`. These
  pass 5 runs under `-race`: the BLUE-098, S806, S810 and RED-212 tests,
  `TestStep6OrderIndependence*` and
  `TestStep7WholeStepAtEveryFloorAndCeiling`.
- Eight fuzzers (`FuzzScopeList`, `FuzzScope5Header`, `FuzzSection5`,
  `FuzzExtension`, `FuzzLayersReply`, `FuzzCreditPart`, `FuzzBatch`, and
  `poolentry`'s `FuzzDecode`) ran 30 s each with no failures.
- C18.2: `TestOrange079Catchup` and `TestOrange079Fan` (`ORANGE079=1`, a
  chain of 1,000 at 8 KiB, 25 ms each way). With one peer: 2.10 s and
  2.27 MB. With three peers: 2.09 s and 2.28 MB.
- Deep histories: in `TestOrange083Adoption` (`ORANGE083=1`,
  `O83_LIGHT=1000`, `O83_N=1258`, revert budget 1), the heavier rival
  from the pool root was selected in 1.23 s.
