# Credit-series Round 82, Part D: consensus review and step 9 milestone check (Black)

## Summary

This review covers Credit-series Round 82, step 9's last round. Part C
was Orange only: Red found nothing, so Blue had no fixes. White is in
this Part D too.

- `main` at `a749c90`, from the lead's lanes:
  - **#959 (sim lane, D522 to D524):** S9-28, a rival claim on the
    credit path.
  - **#956 (follows lane, D525, D526):** RED-219 met by D511 and D521;
    condition waits in two timing tests.
  - **#957 (suite lane, D527, D528):** `poon work -level batch` adds a
    batch layer from the CLI; the whole-step test uses it.
  - **#958 (pins lane, D529, D530):** docs for S9-28, and where each
    whole-step term is shown.
  - **#954:** BLUE-101 (D521), already reviewed in CREDIT-ROUND-81D.
  - **#960:** records, step 9 at 28 of 28.
- **Orange (Part C):** ORANGE-089, #963, docs only, two notes.

**Result: 7 clear, 0 blocked. S9-28 is done, with no new consensus
rule. All 28 step 9 items meet their done tests, no condition is open,
and the whole-step terms hold. Black confirms the step 9 milestone.
Nothing needs the owner.**

- **Nothing in this round changes what is valid, weighed or selected.**
  S9-28 adds a builder. The credit entry and pool entry it builds are
  taken through `AddCreditEntry` and `AddPoolPage` with the full checks,
  like any peer's. D527 adds a way to grind a batch layer, which is
  counted as `POST /v1/batch/layer` counts one.
- **No wire or byte form changes.** S9-28 uses types 15 and 16 as they
  are.

## S9-28 (D522 to D524): clear, done

| Term (R81 D) | Round 82 |
| --- | --- |
| 1 No new consensus rule | `pkg/engine/rival.go` only builds: `CreditHeadAt` replays the heads at a parent from held pool entries, `BuildCreditEntryOn` and `BuildPoolEntryOn` grind on them, and `BeforeClaim` finds the parent of the pool entry naming the claim. No check in `credit`, `creditpool`, `poolentry` or `seriesver` changed. The designs, PO, D248/D257 and G3.6 already take and select such a rival (`TestS928ARivalClaimOnTheCreditPathIsTakenAndSelected`). The owner was not needed |
| 2 Reaches every node | `TestS928ARivalClaimReachesEveryNodeOnTheCreditPath`: in a line at the default with no regular check, by push; a fresh node, and one holding only the other claim, take it by asking once it is heavier. D513's counter stays 0 |
| 3 Selected when heavier, kept when not | Kept while lighter, selected once heavier by layers at its pool entry or credit entry; a tie keeps the held history (`TestS928ATiedRivalClaimKeepsTheHeldHistory`) |
| 4 Both kinds, every end | Joined to the whole-step test on both kinds, at the floors and ceilings, with the pool-wide path on and off |
| 5 C5, C7, C9 | `TestS928APrunedRivalClaimIsFetchedAgainWithItsLayers`: fetched again with its layers on the credit path only |
| 6 What leaves | D524: D512's exception, `-parent`'s pool-wide form (now only behind `-pool-wide`), `GET /v1/layers` and bounty's RPC `entry` stay while nodes take 11 to 13, until the tag's floor, so an older-style rival claim still reaches every node and can be read and offered. A recorded reason, as term 6 allows |

**Clear. S9-28 is done.**

## The other changes

- **D525 (RED-219 met).** RED-219 closes with no new code. D511's
  segments go on to the goal or the root, a partial search never counts
  as done, and D521's marks skip only within the bound. Shown by
  `TestRED219ADueChaseDoesNotPageTheHistoryEachTime`, which fails on the
  code before D511. That meets R78 D's terms. **Clear.**
- **D526.** Two tests now wait on conditions, not on time. What each
  checks is unchanged. **Clear.**
- **D527, D528.** `poon work -level batch` grinds the strongest batch
  layer it finds and takes it in as `POST /v1/batch/layer` does, so
  D487 passes it on. Which batch layers count is unchanged. The
  whole-step test now drives batch layers through the CLI too.
  **Clear.**
- **Red's note on D521 (not filed).** A raise of this node's own weight
  in a pool reopens that pool's search mark. That costs more searches,
  never fewer, and a peer can raise this node's weight only by handing
  it layers that count, which is real work. It is node policy. **No
  condition.**

## ORANGE-089 (#963): clear

- No regression against step 9's start (214 benchmarks, median ratio
  1.03; every one over 1.25 rechecked at 1.13 or below).
- **C18.2 holds on the default, which is now credit path only.** A late
  host takes a chain of 1,000 in about 2.1 s at 8 KiB; adoption of a
  heavier rival of 1,258 from the pool root takes 5 to 6 ms per step.
  Black's own runs agree (below).
- **P1** (S9-24's cases settle in 10 to 63 s against a 120 s limit) and
  **P2** (74% of a catch-up's bytes at an 8 KiB bound are entries sent
  again, unchanged since ORANGE-085) are notes. Neither is a stop or a
  fork: P2 is cost, and C36 applies only if ORANGE-085 P2 is adopted.

## Step 9 milestone check

All 28 items are done (the list, R82 A). Black read each done test
against its evidence, using D530's "Where each whole-step term is
shown".

| Area | Items | Black |
| --- | --- | --- |
| GUI moved, old names gone | S9-01, S9-02, S9-03 | Met. `TestDocsNameRealCommands` and parity pass. The batch rows' old range names stay under GUI condition C-G1, which GUI White holds |
| Pool-wide path retired at the default | S9-04, S9-27, S9-28 | Met. Nothing a node makes at the default travels pool-wide; D512's exception carries only older-style data until the tag's floor; the S6-02 done test passes at the default; C5, C7 and C9 hold on the credit path alone (R81 D, this review) |
| Simulator and sandbox | S9-05, S9-06, S9-07 | Met (R76 D, R77 D) |
| Pins and vectors | S9-08 to S9-12, S9-14 | Met. Every id comes from a build; the cross-version file was re-baselined with no verdict flipped (R78 D) |
| Properties and worked examples | S9-13, S9-15 | Met (R77 D, R78 D) |
| Audit and docs | S9-16 to S9-21 | Met (R77 D to R79 D) |
| Before the first tag | S9-22, S9-23, S9-25, S9-26 | Met. S9-22's trim never refuses a heavier history and the sweep still weighs a trimmed pool (G17.4). S9-23's floor (wire, White R80 D). C46 (R78 D) and C47 (R80 D) met |
| Whole-step test | S9-24 | Met. A real cluster driven only through the CLI and RPC, both kinds, every floor and ceiling, pool-wide on and off, with kills; no node sends a pool-wide type (D513) |

**The whole-step terms:**

- **The update is finished.** Met (S9-03, S9-04, S9-27, S9-28).
- **What policy may never do (G17.4).** Met (S9-22, C43, C44, every
  floor and ceiling).
- **Pins are made, not typed.** Met (S9-08 to S9-12).
- **Wire and stored formats.** No byte form changed in step 9. S9-23's
  floor changes which peers are kept, with White in R80 D.

**Conditions.** C37 to C47 are met. No condition is open. C5, C7, C9
and C12.3 carry as holds. C36 applies only if ORANGE-085 P2 is adopted.

**Backlog carried (none blocks the milestone):** RED-220 (cost, R79 D
terms); retire plan step 3's second part and the gates the floors made
always true; W-71's leftovers; types 11 to 13 and D524's list at the
tag's floor.

**Step 9 milestone: confirmed (Black, R82 D).** Every item's done test
is met, the whole-step terms hold, no condition is open, and the long
checks pass on `a749c90`: the full race run, C18.2, the 100,000 bare
run and the whole-step matrix.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #959, S9-28 (D522 to D524) | clear, **done** | Builder only; terms 1 to 6 met; the owner was not needed |
| 2 | #956, D525 | clear | RED-219 met by D511 and D521 |
| 3 | #956, D526 | clear | Tests only |
| 4 | #957, D527, D528 | clear | A CLI form of an existing take |
| 5 | #958, D529, D530 | clear | Docs |
| 6 | Red's D521 note | clear (no condition) | More searches, never fewer |
| 7 | #963, ORANGE-089 | clear (notes) | No regression since step 9's start; C18.2 holds on the credit-path-only default |

## Notes

- **For Grey:** step 9 is confirmed. Archive step 9's decisions and
  start the milestone move (handover notes, fresh threads). Carry
  RED-220, step 3's second part, W-71's leftovers and D524's list (at
  the tag's floor). The 100,000 bare run took 976 s here, against 665 to
  726 s at R74. Orange's benchmarks show no regression, so it may be the
  machine, but it is worth one timed run in the next milestone's first
  Part A. Slowness is not a fork.
- **Next ids:** C48.

## How Black checked

All on `main` at `a749c90`.

- **Code read:** `pkg/engine/rival.go`, `pkg/node/builder.go` and the
  `rpc/creditbuild.go` change; no check in `credit`, `creditpool`,
  `poolentry` or `seriesver` changed in #959. The step 9 list's done
  tests against D530's evidence list.
- `go vet ./...` passes.
- Plain `go test -count=1 ./...` passes (`pkg/p2p` 378 s, `pkg/cli`
  134 s, `pkg/sim` 57 s).
- `go test -race -count=1 -timeout 25m` on 26 packages passes
  (`pkg/p2p` 492 s, `pkg/sim` 404 s, `pkg/cli` 203 s).
- **C18.2:** `ORANGE079=1 O79_CHAIN=1000`: a chain of 1,000 taken in
  1.76 s (one peer and three); `ORANGE083=1 O83_N=1258`: a heavier
  rival of 1,258 from the pool root selected in 1.17 s.
- `C43_BARE=100000`: `TestC43EmptyNodeTakesAHundredThousandBareRun`
  passes in 976 s.
- `S924_ALL=1`: `TestS924WholeStep`, the whole matrix, passes in 145 s.
