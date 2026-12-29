# Credit-series Round 78, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 78. There was no Part C: Red's
only finding, RED-219, is backlog (#897).

- `main` at `a9c7a3a`, from the lead's lanes:
  - **#880 (follows lane, D445 to D447):** C46.1 and C46.2. Every
    credit-path pull and answer reads one home for either kind of
    series. The C44 sweep asks only with room. Missing layers on a held
    history are asked for.
  - **#881 (sim lane, D448, D449):** C46.3 and C46.4. An implied
    series' pool items are kept over a restart, and the cluster's verdict
    includes the credit path.
  - **#886 (follows lane):** C46 follow-up. Connect tips go through the
    host's spawn, the layered paging starts only from the node's own tip,
    and the package-variable guard reads every whole-step join.
  - **#872 (suite lane, D450, D451):** S9-12's cross-version re-baseline,
    and S9-13's last row (a replaced batch version's pool is void in the
    engine too).
  - **#873 (pins lane, D452, D453):** S9-20's superseded marks, the audit
    names C46, and S9-18's module pages.
  - **#895:** records.
- **Red's #897:** RED-219, backlog.

**Result: 6 clear, 0 blocked. C46 is met. S9-25, S9-12 and S9-18 are
done, and S9-13 and S9-20 are done as far as this round goes. RED-219 is
backlog, with terms for its fix. Nothing needs the owner beyond W-51,
which was already waiting.**

- **Nothing in this round changes what is valid, weighed or selected.**
  D445 changes where reads look. D446 and D447 change what a node asks
  for and when. D448 replays kept items through the full checks. D451
  changes the pending set and watch only.
- **No wire or byte form changes.** D448 reuses the pool items log
  format under a new file name. D450 adds a `labels` field to a test
  vector file. White is not needed.

## C46 (R77 D): met

C46 asked that every credit-path pull and answer cover implied series,
the built-in series among them, as it covers series with batch versions.

| Term | Round 78 |
| --- | --- |
| C46.1 Every pull and answer covers implied series | `engine.PoolHome` and `PoolsHolding` (D445) give either kind's pools. Every credit-path read in `pkg/p2p` uses them: connect tips, weight asks and answers, the weight check, stated items, extension asks and answers (`ownTip`, `chaseAnchor`, `poolWeight`, `pageWaiting`), credit and pool entry asks, the regular check's pools, the C44 sweep and C43's unplaced walk. Black read the 14 `Engine().Versions` uses left in `pkg/p2p`. Each is about batch versions only: batch asks and versions replies, batch scopes, push order behind a release, rival releases, version probation, and the hello's pool section form |
| C46.2 Catch-up and whole-step tests on an implied series too | `creditKinds` runs the C43 and C44 joins on both kinds, and `TestC46*` covers the S8-19, C43 and C44 cases on an implied test copy of the testnet series (`TestC46TheBuiltInSeriesAndTheTestCopyAreImplied` pins that the copy is the same kind as the built-in series). They landed in the same lane as the code, as Black asked |
| C46.3 #868's repro agrees with pool-wide off; a fresh node syncs | Black ran the repro twice. Both agreed on the credit path (`credit_agree` true, three nodes on one tip, two kills and two restarts each). `TestS925AFreshNodeTakesAnImpliedSeriesCreditPath` and `TestC46AnEmptyNodeTakesAnImpliedSeries` take a whole credit-path history with no new push |
| C46.4 Kept over a restart, replayed through the full checks | D448: one pool items log per implied series, each record taken in again through `AddCreditEntry`, `AddPoolPage` and `AddLayer`, and one not taken is left out (`TestS925ImpliedPoolItemsKeptOverARestart`). Pruned with the credit pools, so the log stays bounded (RED-173) |
| C46.5 Nothing valid, weighed or selected changes | Reads, asks and replays only |

**C46 is met. S9-25 is done.**

### D446 and D447: delays, not stops

- **D446 (the sweep asks only with room).** Before, the cursor moved past
  picks whose ask could not go out, so on 1,024 pools most went unasked.
  That was a loss inside C44. Now the cursor stops where the asks stop,
  and goes on next round. A full pass over the testnet's 1,024 pools
  takes a few minutes per peer at the default ask pace. That's a delay
  that ends, and C44 holds on both kinds.
- **D447 (layers on a held history).** A node that held a peer's tip but
  not the layers the peer counted later stayed lighter for good. That is
  R8 B2's class, found by the sim lane on both kinds of series. Now a
  retaken item asks for the layers on what it made newly held. An answer
  from the node's own tip that brings no pool entry, while the peer still
  states heavier, starts one layered paging from the pool root.
  **Clear.** It closes a loss. RED-219 is about its cost (below).

## RED-219 (backlog, agreed, with terms)

A peer that states heavier and sends nothing after the node's tip gets a
whole-history paging from the pool root each time its chase is due.
Nothing remembers that a layered paging already ran for that stated
weight.

- It is node policy: what a node asks for, and how often. The ask pace
  and the chase's doubling wait bound it, and a liar's stated weight
  costs paced asks by design (C29). It is not a fork. **Backlog, agreed.**
- **Terms for the fix, when it is taken:**
  - Red's fix 1 is the safe shape. Remember, per chase, the stated weight
    the last layered paging ran for, and whether it finished. Run another
    only when that peer's stated weight has risen, when the last one
    brought something fresh, or when it did not finish (a peer that
    dropped mid-way, or pages left unasked). A paging that stopped
    partway must not count as done.
  - Red's fix 2 (step back from the tip, stop at the first page with no
    new layer) would **end** the search at a gap. A missing layer deeper
    than that page would never be asked for again: a loss. Black accepts
    stepping back only if it goes on toward the root while the peer
    states heavier, so it is a pace that never stops.
  - D447's tests, and `TestC46LayersOnAHeldTipAreTaken`, still pass.

## The other lanes

- **D450 (#872, S9-12):** the cross-version vectors are re-signed under
  this build's tags, from a real build of `439b369` for `"old"`. Black
  compared all nine vectors before and after. Every `old` and `new`
  verdict is unchanged. Only the addresses moved, because the tags
  changed. Nothing flipped, so amendment 3 had nothing to send.
  **Clear. S9-12 is done.**
- **D451 (#872, S9-13's last row):** a displaced or pending transaction
  in a pool of a replaced batch version is void in the engine's sort,
  as the node's switch already did and PP 6.2 says. It covers the
  pending set and watch only, and it makes the engine and the node agree.
  It is shown to catch a broken copy. **Clear.**
- **D452 and D453 (#873):** superseded notes added under the archive's
  headings, never cutting an entry. The audit names C46. Every package
  has a module page with its types. **Clear.** Now that C46 is met, the
  audit's C46 lines should say "met (R78)" at the next Part A.
- **#886:** connect tips sent from the delayed timer go through the
  host's spawn, so nothing is sent once the host is stopping. The layered
  paging starts only from the node's own tip, which narrows D447. The
  guard reads every whole-step join, and the implied C44 turned-away test
  waits up to 10 minutes, because the sweep walks 1,024 pools at the ask
  pace. **Clear.**

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #880, #881, #886: C46 (D445 to D449) | clear, **C46 met, S9-25 done** | Every credit-path pull and answer covers implied series. Tests on both kinds. The repro agrees. Replays fully checked |
| 2 | D446, D447 | clear | Both close a loss and stay paced |
| 3 | #897, RED-219 | clear (backlog, agreed) | Cost, not a fork. Fix 1 with "did it finish"; fix 2 only if it never stops |
| 4 | #872, S9-12 (D450) | clear, **done** | All nine verdicts unchanged |
| 5 | #872, S9-13 (D451) | clear | Pending set and watch only; engine and node agree |
| 6 | #873, S9-18 and S9-20 (D452, D453) | clear | Docs and a docs test |

## Notes

- **For Grey (R79 A):**
  - Mark the audit's C46 lines met.
  - RED-219 is backlog, with the terms above.
  - S9-24 can now start, on both kinds (`creditKinds`).
- **Next ids:** C47.

## How Black checked

All on `main` at `a9c7a3a`.

- **Code read for C46.1:** every credit-path read in `pkg/p2p` against
  `PoolHome` and `PoolsHolding`, and the 14 `Engine().Versions` uses
  left, each batch-version-only. D447's layered ask in `extension.go`
  runs only from the node's own tip and once per answer (`!o.layered`).
- **#868's repro, twice:** `poon sim cluster -nodes 3 -builders 1
  -pool-wide=false -for 6s -kill-every 3s -down 1s -junk 0 -series
  testnet-quick -min-entry-strength 2 -min-layer-strength 6 -settle
  150s`. Both runs: `credit_agree` true, three nodes on one tip, two
  kills and two restarts each.
- **S9-12:** the nine `crossversion.json` vectors before and after #872.
  Every `old` and `new` verdict is the same; only addresses changed.
- `go vet ./...` passes.
- Plain `go test -count=1 -timeout 30m ./...` passes (`pkg/p2p`
  1,041 s, partly under load from the repro; `pkg/cli` 138 s,
  `pkg/sim` 52 s).
- `go test -race -count=1 -timeout 20m` on 26 packages passes
  (`pkg/p2p` 1,012 s, `pkg/sim` 333 s, `pkg/cli` 207 s).
- **Not consensus, a CI fit:** plain `go test ./pkg/p2p` at Go's
  default 10 minutes times out (`panic: test timed out after 10m0s`, in
  `TestStep8WholeStepJoins/C44/turned-away-at-max-unplaced/implied/ceiling`).
  The implied C44 turned-away join waits on the sweep's ask pace over
  1,024 pools (#886), a delay. The slowest single test is
  `TestC46AnImpliedPoolTurnedAwayAtMaxUnplacedIsTaken` at 138 s. The
  lead takes this as the suite lane's first R79 A row: a plain
  `pkg/p2p` run under 10 minutes without losing C46.2's coverage, by a
  smaller implied test series for that join or a move to CI's long step
  (as with `C43_BARE`). Black will check in R79 D that the implied C44
  turned-away case still runs somewhere.
