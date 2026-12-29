# Credit-series Round 63, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 63, step 8's first working round.
Part D ran alongside Part C (Blue's BLUE-094 and Orange's early run).

- `main` at `082e282` (#764 to #769):
  - the R62 warm-up handover notes (#764 to #768), docs only;
  - **D356:** ORANGE-085 P1 recorded as merged (cleared in R61 D);
  - **D357 (S8-01):** pending transactions per credit
    (`mempool.Credits`, engine `HoldCreditTx` and `RecheckCredits`,
    node policy `credit.pending_tx_per_credit`, floor 4, ceiling 4,096);
  - **D358 (S8-13, partly):** `poon batch new|sign|info|check|list|add`.
- **Red's #770 (RED-209):** the per-credit set never let go of a
  transaction the pool-wide path included, so it filled and stayed full.
  In-round, agreed.
- **Blue's BLUE-094 (`claude/project-thread-h0luti`, D359):** the set
  lets go of what the pool-wide path is done with, takes back what a
  switch carries, and has an age bound on the aging timer. Read once
  early, against C37's terms sent before the push.
- **Orange's #773 (ORANGE-086):** called early by the cadence rule
  (`BenchmarkHandleTxParallel` 1.32x). P1 to P4 prototyped: the per-credit
  checks move outside `ctMu` and the credit pools' lock, with a
  generation count (`ctGen`) that reruns a stale check under `ctMu`.
  Labelled backlog. Filtered here before Grey decides.
- Blue's fix is #772; White's review is #771.
- White was called for the new node.json key `credit.pending_tx_per_credit`.

**Result: 8 clear, 0 blocked. C37 is new and met by BLUE-094. Step 8's
list and done tests are agreed, with five amendments. Nothing needs the
owner.**

- **Nothing in this round changes what is taken, judged or weighed.**
  Nothing that checks or selects reads the per-credit set:
  `pkg/creditpool`, `pkg/poolhist`, `pkg/seriesver` and `pkg/tally` do
  not import `pkg/mempool`, and until S8-19 the pool-wide pool still
  decides what `HandleTx` answers (`TxResult.Credit` only reports the
  set's answer).
- **C12.3 holds.** The set's bounds (per credit, per series) only choose
  what this node keeps to build from. A full set refuses a peer's
  transaction with `ErrFull`, which is not `ErrInvalid` (B3.21); no peer
  is cut off or marked, and no history or pool entry is refused.
- **`AtHead`'s shortcut is safe.** A pool not in `c.pools` answers with
  the credit root. A pool is dropped from `c.pools` only when it holds
  no chain, no pending entry, no history and nothing fresh
  (`dropIfEmpty`), so the root is its true head.
- **Lock order** (D357): `ctMu`, then a credit pools' lock, then `e.mu`.
  `afterPoolResults`, `RecheckCredits` and BLUE-094's `syncCredits` run
  after `e.mu` is released.

## Step 8's list and done tests: agreed with amendments

Black agrees `docs/milestones/source/credit-series-step-8.md` (S8-01 to
S8-20) and its done tests, with these amendments. Grey folds them into
the list in R64 A.

1. **S8-01 is done only with C37** (BLUE-094 merged in R64 A). Its done
   test gains RED-209's: a transaction included on the pool-wide path
   leaves the set, a switch that carries one back puts it back, and one
   no path includes leaves by age.
2. **S8-01 and S8-02, B3.21 on every path.** A credit entry that holds
   a transaction this node's set refused (second seen, or spending a
   pending output) is still taken and weighed as TE 3 says, on the take,
   push, ask and chase paths. Test, in S8-02's round: a peer's credit
   entry holding the second seen of two conflicting transactions is
   taken, and its pool history selected when heavier.
3. **S8-02 and S8-03, no advantage for the node's own items.** The
   builder builds only on the selected tip; its own credit and pool
   entries get no weight or choice advantage, and a peer's heavier
   history replaces them (C9). RPC writes (S8-10) and imports go through
   the same full checks as a peer's item (every import fully verified).
4. **A whole-step test, written now (step 7's lesson).** Every step 8
   setting at its floor and at its ceiling (`credit.pending_tx_per_credit`,
   `credit.pending_age_seconds` now that it also bounds pending
   transactions, the building choices, the wallet's thresholds): a
   connected peer's heavier history and heavier batch version are
   fetched by the chase and selected, no setting limits by depth, and
   order independence holds at the floors. It closes the milestone.
5. **S8-19 and S8-03 keep their done tests unchanged** (S6-02's and
   S7-06's), with Black and White in those Part Ds. S8-20 waits on the
   owner's W-51 answer.

The holds C5, C7, C9 and C12.3 carry, mapped in the list. C36 stays
conditional on ORANGE-085 P2.

## C37 (new, RED-209): met by BLUE-094

**C37:** the per-credit pending set lets go of every transaction the
pool-wide path is done with, and nothing in the fix touches what is
taken, weighed or selected. Paths, and how BLUE-094 covers each:

| Path | BLUE-094 |
| --- | --- |
| Included in a selected type 11 entry, a peer's (`HandleEntry`) and the node's own (`Build`, which calls `HandleEntry`) | `afterSwitch`'s `Revalidate` removals are tracked (`Pool.Track`/`Untrack`) and removed from the set by `syncCredits` |
| The pool-wide pool's own drops: `Revalidate`, `AddCarried`'s conflicts, its limit | the first two tracked as above; the limit only refuses (`ErrFull`) and never lets a held transaction go |
| A switch that carries transactions back | each carried transaction the pool-wide pool still holds is offered to the set at its credit's head (`holdCreditTx`, peer) |
| A transaction no path includes | the age bound (`credit.pending_age_seconds`, floor 600 s), on the node's one-minute aging timer, removing pending transactions only; no Prune runs, so no grace is taken (C35) |

`syncCredits` takes `ctMu` only after `e.mu` is released. An own payment
is still checked in full before it makes room, so a bad one never pushes
out a peer's (`TestBlue094FullSetRefusesAPeerBeforeTheCheck`).

Blue's note on Red's "a spend is then held" is accepted: the set checks a
spend at the credit-path head, which a type 11 entry never moves, so the
answer is that head's until S8-02 and S8-19. That's D357's design.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #764 to #768, handover notes | clear | Docs |
| 2 | D356, ORANGE-085 P1 recorded | clear | As cleared in R61 D |
| 3 | D357, S8-01 per-credit pending set | clear (done with C37) | Node policy only; nothing that checks or selects reads it; bounds refuse no history (C12.3, B3.21) |
| 4 | D357, `credit.pending_tx_per_credit` | clear | Floor 4, ceiling 4,096; White on the key |
| 5 | D358, S8-13 `poon batch` (partly) | clear | `batch add` is `series add-release`'s path: full check, `no_import` |
| 6 | #770, RED-209 | clear (in-round agreed) | No consensus matter |
| 7 | BLUE-094 (D359) | clear, **C37 met** | Every path in the table; only pending transactions are let go |
| 8 | #773, ORANGE-086 P1 to P4 (backlog) | clear | Only where and under which lock the per-credit checks run; the same answer for the same head; nothing taken or weighed changes |
| 9 | White's #771 | noted | Compatibility, White's matter |

## ORANGE-086, filtered

No consensus or wire change in any part. Everything it touches is the
per-credit pending set, which nothing that checks or selects reads.

- **P1 (check before `ctMu`):** a head that moves between the check and
  `ctMu` bumps `ctGen`, and the check runs again under `ctMu`
  (`TestOrange086StaleCheckRunsAgain` fails without it). A move no
  recheck follows is stale on `main` too. Even a stale answer only
  changes what this node holds pending (B3.21).
- **P2 (empty root view outside the lock):** the same answer as the
  chain's view at its root, for a pool `dropIfEmpty` let go.
- **P3 and P4:** one engine lock fewer per transaction, and the node
  holds per credit after its own lock. Same precedence (versions first).
- **Merge note for Grey, if adopted:** #773 conflicts with BLUE-094 in
  `pkg/mempool/credits.go` and `pkg/engine/credittx.go`. Merge BLUE-094
  first (mandatory). Then BLUE-094's `syncCredits` carried path and
  `PruneAgedCreditTx` must go through the same `ctGen` rule, and the six
  BLUE-094 tests and `TestOrange086StaleCheckRunsAgain` must pass on the
  merged tree. Black reads the merged code in R64 D.

## Notes

- **For Grey (R64 A):** merge BLUE-094 (#772) with D359 and mark S8-01
  done; fold the five amendments into the list; if ORANGE-086 is taken,
  follow the merge note above.
- **Carried:** C5, C7, C9, C12.3 hold; C36 only if ORANGE-085 P2 is
  adopted. Every other condition met.

## How Black checked

- Read #769 on `main` at `082e282`: D356 to D358; `pkg/mempool/credits.go`,
  `pkg/engine/credittx.go`, the `engine.go`, `pools.go` and
  `creditpool.go` changes; `pkg/cli/batch.go`; the S8-01 and S8-13 tests;
  the step 8 list's changes. Read Red's #770. Read BLUE-094 at `fb5bce5`
  (records `8bf4e4f`): `mempool.go` (`Track`, `Untrack`), `credits.go`
  (`SetAge`, `PruneAged`), `engine.go`, `credittx.go`, `aging.go`, and its
  tests; checked every pool-wide pending removal goes through
  `afterSwitch`.
- On `main`: `go vet ./...` and `go test -count=1 ./...` pass; `-race`
  passes on `node`, `nodepolicy`, `store`, `tracking`, `wire`, `daemon`,
  `batchver`, `seriesver`, `series`, `poolentry`, `creditpool`,
  `creditchain`, `poolhist`, `tally`, `credit`, `engine`, `p2p`,
  `mempool`, `cli` and `registry`.
- On BLUE-094: `go vet` on the changed packages and the full suite pass;
  the six BLUE-094 tests with S801, Blue050 and Blue051 pass 5 runs under
  `-race`; `-race` passes on `engine`, `mempool`, `node`, `p2p` and
  `creditpool`.
- On #773: `go vet` on the changed packages and the full suite pass; the
  ORANGE-086 and S801 tests pass 5 runs under `-race`.
- Eight wire fuzzers (`FuzzScopeList`, `FuzzScope5Header`,
  `FuzzSection5`, `FuzzExtension`, `FuzzLayersReply`, `FuzzCreditPart`,
  `FuzzBatch`, `tx` `FuzzDecode`), 30 s each, with no failures.
- C18.2: `TestOrange079Catchup` and `TestOrange079Fan` (`ORANGE079=1`,
  a chain of 1,000 at 8 KiB, 25 ms each way): 2.08 s, 2.27 MB with one
  peer; 2.08 s, 2.28 MB with three.
- Deep histories: `TestOrange083Adoption` (`ORANGE083=1`,
  `O83_LIGHT=1000`, `O83_N=1258`, revert budget 1): the heavier rival
  from the pool root selected in 1.23 s.
