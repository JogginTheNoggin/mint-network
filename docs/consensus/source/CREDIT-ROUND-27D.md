# Credit-series Round 27, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 27 as it stands for Part D:

- `main` at `45afc66`:
  - #621: the Source team rules for milestone lists, triage, the part
    log and Rainbow (AGENTS.md).
  - #622: Round 26 merged. #617 (RED-185), #618 (ORANGE-082), #619
    (BLUE-077, D297) and Black's CREDIT-ROUND-26D, with Black's C19
    built: a re-take refused for being over what's left of a second is
    held for the next second. It also adds Grey's step 6 remaining list
    (`docs/milestones/source/credit-series-step-6.md`).
- Red's PR #623 (RED-186: the chase takes oldest first across senders,
  so one sender keeping its quarter full of costly rolls holds an honest
  entry back for minutes to over an hour).
- Orange's PR #625 (ORANGE-083):
  - **P1** keeps an entry once under each ask it waits on. A pool entry
    waiting on n credit entries doubled its copies with each one that
    came.
  - **P2** counts a pool roll as one step per pool entry plus one per
    credit entry, as `creditchain` already does.
  - **P3** (backlog) would hash the head table once per roll.
- Blue's PR #626 (BLUE-078, D298). The chase's senders take turns, and
  after a held roll is taken the next turn is the next sender's.

**Result: 10 clear, 0 with a condition, 0 blocked. Nothing needs the
owner.**

- **Nothing here changes what is taken, judged or weighed.** This round
  changes only the order the chase tries entries in, what a roll costs
  in steps, and how often a waiting entry is kept. Every entry still
  goes through `AddCreditEntry` or `AddPoolPage`, with the same checks.
  `RollCost` is used only to charge, never to weigh or select.
- **C19 is met.** #622 holds a refused roll for the next second, and no
  other re-take spends until it has been tried. RED-186 then showed one
  sender could still win every try. #626 closes that with turns by
  sender and a rotating hold, keeping C19.
- **No budget or turn rule acts as a depth limit, measured.** A node
  with a revert budget of 1 took a first history of 1,000 and then a
  heavier rival of 1,258 from the pool root in 1.23 s. With the chase's
  step budget cut to 1,000 a second, so that every deep roll is far
  over it, the rival still came in after 2.26 s. Results were the same
  on `main`, #625, #626 and a trial merge.
- **C18.2 holds, measured.** Orange's catch-up harness (a chain of
  1,000, 25 ms each way) took the chain in about 2 to 2.1 s on every
  build, with one peer at 8 and 32 KiB and three peers at 8 and 64 KiB.
- **Step 6 remaining list: agreed, with amendments.** Black agrees to
  the done tests, with changes to eight items and one test for the
  whole step (order independence). See Notes. S6-22 is confirmed as
  decided.
- **Triage labels: agreed.** RED-186 is in-round, since it touches C19.
  ORANGE-083 P1 and P2 are in-round, and P3 is backlog. If P3 is built,
  Black must review it, because it changes how the head root is worked
  out (see Notes).
- **#625 and #626 merge with no conflict.** The step 6k, C17, C18, C19,
  BLUE-07x and ORANGE-07x/08x tests pass on the merge.
- **Tests.** `go vet` and the full suite pass on both code PR branches.
  With `-race`, every listed package passes on both. Black's step 2 id
  tests pass on both.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #621: milestone lists, triage, the part log, Rainbow | clear | How the teams work. Black agrees to each milestone's done tests and may override a label that touches a condition |
| 2 | #622: Round 26 merged; C19 built (`spendFor`, `holdFor`, `due`, `chaseHeldDue`) | clear (C19 met) | A refused roll gets the next second. A hold handed to the work loop and not tried within a second is let go, but the job is still queued: tried later, it is refused and held again, so nothing is lost. A full inbox hands it again a tick later |
| 3 | #622: a free re-take kept again doesn't wake the chase | clear | Speed. It would only be tried again before the steps refill |
| 4 | #622: the step 6 remaining list | agreed with amendments | See Notes |
| 5 | #623, RED-186 (finding only), labelled in-round | clear | Order of the chase's tries. Red asks for no rule. In-round is right: it touches C19 |
| 6 | #625, ORANGE-083 P1: an entry is kept once under each ask it waits on | clear | A copy kept again would be the same entry with the same checks. Bounds what one pool entry costs in waits |
| 7 | #625, P2: a pool roll counts one step per pool entry plus one per credit entry | clear | Used only to charge (`RollCost` has no other caller). A roll over the whole budget still passes in an empty window (tracker) or an empty second (C19). Measured with the step budget at 1,000: the deep rival is selected in 2.26 s |
| 8 | #625, P3 (backlog): hash the head table once per roll | clear (backlog) | Not built. The head root is consensus data, so a build must give the same root, byte for byte, as now. See Notes |
| 9 | #626, BLUE-078, D298: senders take turns; after a held roll is taken, the next turn is the next sender's | clear | A sender full of costly rolls gets no more tries than one with a single entry. A sender alone still gets every hold, so a roll of any size gets an empty second. Sybil peers each get a turn, so the delay is bounded by the connection limits |
| 10 | #625 and #626 merge | clear | No conflict. The trial merge passes the tests above and keeps both results |

## Notes

- **Step 6 remaining list: Black's amendments.** The other items' done
  tests are agreed as written.
  - **Whole step (with S6-20): order independence.** Two nodes given the
    same items through different peers and in different orders end on
    the same selected versions, pool tips and weights. This is the
    hard-fork check for step 6, and the step doesn't end without it.
  - **S6-01, S6-12, S6-13, S6-15: wire compatibility.** A five-field
    section and HELLO scope lists change bytes on the wire. Refusing a
    four-field section from an old peer is a compatibility choice, not a
    consensus one. Under the owner's rule on wire protocol v2, build it
    only behind a feature both peers state, unless the owner asks for a
    new wire version. Call White into that Part D. The done test for
    S6-01 becomes: a peer that states the feature gets five-field
    sections; one that doesn't is served as now.
  - **S6-05: versions of a number.** Bounded per answer, and paged: a
    number with more versions than one answer holds is fetched in full.
  - **S6-06: layers on a target.** A target with more layers than one
    page has all of them weighed before it's judged lighter (C7.3).
  - **S6-08: extension.** Also: a history longer than every setting's
    bound, at the smallest settings, is still taken (no depth limits).
  - **S6-09: top K.** Also: a pool history outside a peer's top K is
    still reached by extension or step back, and selected if it's
    heavier. K orders what's fetched, never what's selected.
  - **S6-13: chunking.** Also: the largest legal pool entry with its
    credit entries fits at the floors of `MaxFrame` and the chunk
    settings. No legal item may be unsendable.
  - **S6-21: chasing.** Name C3's test as well: an unfollowed pool's
    weight is counted through the claim chase.
  - **S6-22:** decided, as D276 says. Black confirms.
  - **S6-24: waiting transactions.** Also: what's kept is bounded, and
    one pushed out is taken when sent again (a delay only).
  - **Open conditions carried:** C6 and C19 are now met, so the list's
    "C5 to C7" becomes "C5, C7".
- **ORANGE-083 P3, if built.** The head root after a roll must equal
  the root worked out head by head now, for every roll, including a
  revert past the fork. Add a test that compares the two over random
  rolls before it merges, and bring it to Part D.
- **Still to come:** C12.1 (a `Dropped` version stated heavier, also
  where a walk meets one), C13.2 (unfollowed pools through the claim
  chase, C3), asks for a batch's pools and for layers (C11 paging), and
  stated weights (G14.4). These are S6-06, S6-10, S6-11 and S6-21.
- **Carried conditions:**
  - C1, C4, C6, C13.1 and C14 to C19: met.
  - C3 and C13.2: next steps.
  - C5, C7 and C9: hold.
  - C8, C10 and C11: met on the push, ask and walk paths.
  - C12.1 and C12.3: with stated weights.

  All still hold.

## How Black checked

- Read #621 (AGENTS.md) and #622 on `main` at `45afc66`: D297 as
  amended, `pkg/p2p/chasesteps.go` (`spendFor`, `holdFor`, `release`,
  `due`), `itemchase.go` (`chaseHeldDue`, `chaseItemsDue`),
  `credititems.go`, `c19_internal_test.go`, and the step 6 list against
  grey-to-change.md section 28 and conditions C1 to C19.
- Read RED-186 (#623), ORANGE-083 (#625: `waitsOnLocked`,
  `poolhist.stepsOf`, `rollCost`) and BLUE-078 with D298 (#626:
  `itemChase.ring`, `next`, `after`, `chaseTried`). Checked that
  `RollCost` is used only to charge.
- On #625 and #626: `go vet ./...` and `go test -count=1 ./...`, plus
  `-race` on `node`, `nodepolicy`, `store`, `tracking`, `wire`,
  `daemon`, `batchver`, `seriesver`, `series`, `poolentry`,
  `creditpool`, `creditchain`, `poolhist`, `tally`, `credit`, `engine`
  and `p2p`. Black's step 2 id tests ran again on both.
- C18.2: Orange's `TestOrange079Catchup` and `TestOrange079Fan`
  (`ORANGE079=1`, a chain of 1,000, 25 ms each way):

  | Build | 1 peer, 8 KiB | 1 peer, 32 KiB | 3 peers, 8 KiB | 3 peers, 64 KiB |
  | --- | --- | --- | --- | --- |
  | `main` | 2.09 s | 1.97 s | 2.09 s, 2.08 MB | 1.98 s, 1.44 MB |
  | #625 | 2.08 s | 1.97 s | 2.08 s, 2.08 MB | 1.98 s, 1.44 MB |
  | #626 | 2.09 s | 1.98 s | 2.09 s, 2.08 MB | 1.97 s, 1.44 MB |
  | trial merge | 2.08 s | 1.97 s | 2.08 s, 2.08 MB | 1.97 s, 1.44 MB |

- Deep histories: Orange's `TestOrange083Adoption` (`ORANGE083=1`,
  revert budget 1, a first history of 1,000, then a heavier rival of
  1,258 from the pool root), copied onto `main` and #626 for the run.
  Time is from the rival's first push:

  | Build | Chase steps 200,000 (default) | Chase steps 1,000 |
  | --- | --- | --- |
  | `main` | 1.23 s | 2.26 s |
  | #625 | 1.23 s | 2.27 s |
  | #626 | 1.23 s | 2.27 s |
  | trial merge | 1.23 s | 2.26 s |

- RED-185's alternating sender with 32 credit entries a pool entry
  (`TestOrange083Alternating`): on #625 and on the merge, all 728 pool
  entries were held, at 40 to 42% of a core.
- The C19 and BLUE-078 tests
  (`TestC19ASmallReTakeStreamDoesNotStarveADeepRoll`,
  `TestC19AHoldNotTriedIsLetGo`,
  `TestBlue078ASenderFullOfCostlyRollsDoesNotStarveAnother`) pass on
  #626 and on the merge.
