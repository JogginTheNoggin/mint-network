# Credit-series Round 26, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 26 as it stands for Part D:

- `main` at `c1cd792`:
  - #615: Round 25 merged. #611 (RED-184), #612 (ORANGE-081), #613
    (BLUE-076, D295) and Black's CREDIT-ROUND-25D.
  - #616: step 6k (D296, C6). A credit or pool entry over its sender's
    roll budget (`Deferred`) is kept in the chase, not dropped, and
    taken in again uncharged at `p2p.chase_items_per_second`.
    `creditchain` now checks a credit entry's form and work before it
    charges a roll.
- Red's PR #617 (RED-185: the chase re-takes 1,024 entries a second
  whatever their roll cost, so a peer alternating two long branches of
  its own credit can fill the single work loop).
- Orange's PR #618 (ORANGE-082). It measures step 6k:
  - **P1** takes a kept entry as soon as it's kept, while a token
    bucket at the chase's pace allows. On `main` a rival chain came in
    10 entries a second, one per 100 ms tick, whatever the pace.
  - **P2** keeps the chase's order as queues, so keeping one more in a
    full chase costs about 1 to 3 µs, not 11 to 63 µs.
- Blue's PR #619 (BLUE-077, D297). The chase's re-takes pay their rolls
  from one node-wide budget, `p2p.chase_steps_per_second` (default
  200,000, 1 to 10,000,000). One over what's left comes back `Deferred`
  and is kept again.

**Result: 8 clear, 1 with a condition, 0 blocked. Nothing needs the
owner.**

- **Nothing here changes what is taken, judged or weighed.** Step 6k,
  ORANGE-082 and BLUE-077 change only when a `Deferred` entry is taken
  in again and what that costs. Every entry still goes through
  `AddCreditEntry` or `AddPoolPage`, with the same checks.
- **C6 is met by step 6k.** A roll cost now delays an entry and never
  drops it, and the chase doesn't charge the sender (C6.1, C6.2, C6.4).
  Before step 6k, a node with a revert budget of 1 never took even a
  first history of 3 from a peer that pushed once.
- **C18.2 holds, measured.** Black ran Orange's catch-up harness (a
  chain of 1,000, 25 ms each way) on `main`, #618, #619 and a trial
  merge of the two. Every build took the chain in about 2 to 2.1 s, with
  one peer at 8 and 32 KiB and with three peers at 8 and 64 KiB. Nothing
  there goes over a budget, so the chase isn't used.
- **ORANGE-082 P1 is what makes the chase keep pace.** With a revert
  budget of 1, a heavier rival of 1,000 pool entries from the pool root
  was selected after 99.8 s on `main` and on #619, and after 0.90 s on
  #618 and on the merge.
- **#619 needs one change: a roll over the whole step budget can be
  starved.** D297 lets such a roll pass only in a second where nothing
  else was spent yet. The chase takes kept entries oldest first and puts
  a refused one back at the end. So while other kept entries with small
  rolls are taken each second, a deep roll passes only if it happens to
  be the first spend after the second turns over. Black simulated #619's
  `chaseSteps` with #618's queue: one roll of 300,000 steps among small
  re-takes was not taken in 10 minutes with 50, 200 or 5,000 others
  kept, and took 79 s with 1,000. A deep heavier branch would then wait
  for as long as other entries keep coming, which no peer can fix by
  sending it again. Giving a refused roll the next second fixes it: the
  same simulation took it in 1 to 7.3 s. See row 8 and Notes (C19).
- **The bytes bound is a delay, not a depth limit.** An entry pushed out
  of a full chase is taken when sent again, and an entry that builds on
  it waits and asks for it (D288, D292). The bound is per peer (a
  quarter), so one peer can't push out the rest.
- **#618 and #619 merge with no conflict.** The step 6k, BLUE-077,
  ORANGE-082, C17, C18, BLUE-07x and ORANGE-07x/08x tests pass on the
  merge.
- **Tests.** `go vet` and the full suite pass on both code PR branches.
  With `-race`, every listed package passes on both. Black's step 2 id
  tests pass on both.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #615: #611, #612, #613 and CREDIT-ROUND-25D merged | clear | As reviewed in CREDIT-ROUND-25D, merged as Black advised (#613's memo with #612's stall cover) |
| 2 | #616, D296: a `Deferred` entry kept for the chase and taken in again uncharged, through the work loop, in order with its sender's messages | clear (C6 met) | Same checks as a push. Taken, it's rewarded and passed on, or not if it answered an ask (FW 8). Never an offence and never marked bad (C6.4) |
| 3 | #616: `creditchain` checks a credit entry's form and work before charging its roll | clear | Only the order of checks. An entry that fails them was refused before too, once taken. A `Deferred` entry has now passed them, as pool entries already had |
| 4 | #616: `p2p.chase_items_mib` (1 to 256, default 16, a quarter per peer) and `p2p.chase_items_per_second` (1 to 100,000, default 1,024) | clear | Settings with floors and ceilings. An entry pushed out is taken when sent again or asked for, so the bound only delays |
| 5 | #617, RED-185 (finding only) | clear | CPU on the work loop. Red asks for no rule |
| 6 | #618, ORANGE-082 P1: the chase takes an entry as it's kept, within a token bucket at its pace | clear | Same entries taken, sooner: a rival of 1,000 in 0.90 s against 99.8 s. The pace still bounds the re-takes |
| 7 | #618, P2: the chase's order kept as queues, compacted | clear | Keeps, pushes out and takes as before (checked against step 6k's list on 100,000 random operations in Orange's test). Speed only |
| 8 | #619, BLUE-077, D297: re-takes pay their rolls from `p2p.chase_steps_per_second`; one over what's left is kept again | **clear with a condition (C19)** | Bounds RED-185's CPU, and a roll over the whole budget can pass. But it passes only as the first spend of a second, so other re-takes can starve it for good (simulated: not taken in 10 minutes). Give a refused roll the next second before #619 merges. See Notes |
| 9 | #618 and #619 merge | clear | No conflict. The trial merge passes the tests above and keeps both results: catch-up in about 2 s, a rival of 1,000 in 0.90 s |

## Notes

- **C19: the chase's step budget mustn't starve a roll.** Before #619
  merges, or with it:
  - When a re-take is refused because its roll is over what's left this
    second, `chaseSteps` notes it (its hash). In the next second, no
    other re-take spends until that one has been tried and passed.
  - The note is let go once the entry is taken, pushed out, or its peer
    leaves, or after a second in which it wasn't tried, so a lost entry
    can't hold the budget.
  - Add a regression test: one roll over the whole budget, kept with a
    steady stream of small re-takes from another peer, is taken within
    a few seconds.

  This keeps D297's bound on CPU: a reserved second spends one roll,
  as an empty second does now. With #618's kick, refused re-takes are
  tried again only at the chase's pace, so the wait costs no more than
  the pace already allows.
- **Black's simulation.** An internal test on the trial merge used
  #619's `chaseSteps.spend` and #618's `itemChase`: 102 re-takes every
  100 ms, one roll of 300,000 steps, and other re-takes of 2 steps, each
  taken one replaced by a new one. A second variant gave a refused roll
  the next second. It's in How Black checked. It isn't part of any PR.
- **Rolls between a peer and the chase.** An honest peer that sends the
  entry again pays from its own revert budget, which lets one roll over
  it pass in an empty minute. But a peer that pushes once, as Orange's
  harness does, sends nothing again. So the chase must get the roll
  through on its own.
- **Still to come:** C12.1 (a `Dropped` version stated heavier, also
  where a walk meets one), C13.2 (unfollowed pools through the claim
  chase, C3), asks for a batch's pools and for layers (C11 paging), and
  stated weights (G14.4).
- **Carried conditions:**
  - C1, C4, C6, C13.1 and C14 to C18: met.
  - C19: new, on #619.
  - C3 and C13.2: next steps.
  - C5, C7 and C9: hold.
  - C8, C10 and C11: met on the push, ask and walk paths.
  - C12.1 and C12.3: with stated weights.

  All still hold.

## How Black checked

- Read #615 and #616 on `main` at `c1cd792`: D296, `pkg/p2p/itemchase.go`
  (`itemChase`, `keepForChase`, `chaseItemsLoop`, `chaseItemsDue`),
  `credititems.go` (`takeCreditItemFree`, the `deferred` path),
  `inbox.go` (`job.free`), `host.go`, `pkg/creditchain` (`AddPaying`)
  and `pkg/nodepolicy`. Checked them against FW 4 to 8, SB 8.1 to 8.4,
  C6, C15, C16.2 and C18.
- Read RED-185 (#617), ORANGE-082 (#618: `chaseRef`, `queues`,
  `compactLocked`, the token bucket and `kicked`) and BLUE-077 with D297
  (#619: `chaseSteps.spend`, `takeCreditItemFree`,
  `BoundChaseStepsRate`).
- On #618 and #619: `go vet ./...` and `go test -count=1 ./...`, plus
  `-race` on `node`, `nodepolicy`, `store`, `tracking`, `wire`,
  `daemon`, `batchver`, `seriesver`, `series`, `poolentry`,
  `creditpool`, `creditchain`, `poolhist`, `tally`, `credit`, `engine`
  and `p2p`. Black's step 2 id tests ran again on both.
- C18.2: Orange's `TestOrange079Catchup` and `TestOrange079Fan`
  (`ORANGE079=1`, a chain of 1,000, 25 ms each way):

  | Build | 1 peer, 8 KiB | 1 peer, 32 KiB | 3 peers, 8 KiB | 3 peers, 64 KiB |
  | --- | --- | --- | --- | --- |
  | `main` | 2.09 s | 1.97 s | 2.08 s, 2.08 MB | 1.97 s, 1.44 MB |
  | #618 | 2.09 s | 1.98 s | 2.09 s, 2.08 MB | 1.98 s, 1.44 MB |
  | #619 | 2.09 s | 1.97 s | 2.09 s, 2.08 MB | 1.97 s, 1.44 MB |
  | trial merge | 2.09 s | 1.98 s | 2.09 s, 2.08 MB | 1.97 s, 1.44 MB |

- A heavier rival from the pool root: Orange's `TestOrange082Adoption`
  (`ORANGE082=1`, revert budget 1, default pace), copied onto `main`
  and #619 for the run:

  | Build | Rival of 256 | Rival of 1,000 |
  | --- | --- | --- |
  | `main` | 25.5 s | 99.8 s |
  | #618 | 0.15 s | 0.90 s |
  | #619 | 25.5 s | 99.8 s |
  | trial merge | 0.16 s | 0.90 s |

  The rolls here are small (the selected history is 3), so #619's step
  budget doesn't slow them.
- The starvation simulation (row 8), one roll of 300,000 steps at the
  default 200,000 a second:

  | Others kept | As #619 | Refused roll given the next second |
  | --- | --- | --- |
  | 50 | not taken in 600 s | 1.0 s |
  | 200 | not taken in 600 s | 1.0 s |
  | 1,000 | 79 s | 1.4 s |
  | 5,000 | not taken in 600 s | 7.3 s |
