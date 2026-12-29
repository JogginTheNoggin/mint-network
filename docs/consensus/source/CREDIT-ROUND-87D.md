# Clean-up Round 87, Part D: consensus review and the CU-16 run (Black)

## Summary

This review covers Source Round 87, the clean-up milestone's last round.
Red found nothing. Orange (low cadence) runs in this round's Part C, as
the last round before Black confirms requires. White reviews W-73 in
parallel.

- `main` at `a2e1501` (tree `4ecbabf`), from the lead's lanes:
  - **#1017 (code lane, D589, D590):** W-73, a later grind job target or
    hours form refuses that job.
  - **#1018 (ci lane, D591 to D593):** CU-04's local times, and CU-13's
    faster tests through test-only host settings.
  - **#1019 (ci lane, D594):** the regular check's rival cursor no longer
    skips picks the peers have no room for. Node code.
  - **#1020 (ci lane, D595):** S9-04 tests wait for verified links.
  - **#1021:** records, with the lead's CU-16 run.

**Result: 6 clear, 0 blocked. Nothing in this round changes what is
valid, weighed or selected. Black agrees the rewritten local-check done
tests. Black's CU-16 run is all ok on the same tree as the lead's.
Black confirms the milestone once Orange's Part C output is read
(below).**

- **D594 removes a delay, not a rule.** A rival version's pool whose
  weight ask had no room was skipped until the cursor's next lap. Now the
  rival picks are capped at the room the peers have, so a refused pick
  waits for the next round instead. Every ask still goes through
  `weigh()` and the same pace.
- **D592 changes no real node.** The bounds and waits that tests used to
  change for the whole process are constants again; a test sets them per
  host through unexported fields, and a test pins the defaults.

## D594 (#1019): clear

The regular check walks each contested version's pools with a cursor,
each pool asked of every peer in turn (RED-202, C31, D345). Before
D594, a pick whose `weigh()` was refused (the peer at `maxWeightAsks`,
or its request pace spent) still moved the cursor, so that pool was not
asked again until the next lap (about 40 s at 2,049 pools). That is the
S9-22 join's rare timeout.

- **Delay or loss?** Before: a delay (the cursor wraps; C31's bound
  held). After: a shorter one. Picks are capped at `weighRoom` after the
  followed asks, as D446 caps the C44 sweep, so with one peer or equal
  room nothing is picked that cannot go out.
- **Unequal room across peers:** a pick can still land on a peer with no
  room while another has some. That pick waits for the next lap, as
  before D594, and the pool is still asked of every peer in turn. Open
  weight asks expire after `askTTL`, so room returns. A pace, not an end.
- **Nothing skipped for good, no new limit:** `rest`, the cursor's wrap
  and `weigh()` are unchanged. Shown by
  `TestD594ARivalPoolWithNoRoomIsAskedOnceThereIsRoom` (fails 6 of 6
  without the fix, per the PR) and the S9-22 join (52 of 52 on the
  slowed box).

## D592, D593 (#1018): clear

- `maxTips` (4,096), `maxUnplaced` (65,536) and `releasePace` (10 a
  second) are constants; `askTTL` stays 30 s. A host uses
  `Config.tipsMax`, `unplacedMax`, `releasesPace` and `layersAskTTL`
  only when set, and those fields are unexported: only `export_test.go`
  sets them, and no node setting reaches them.
  `TestD592HostBoundsKeepTheDefaults` pins every default and shows one
  host's setting does not reach another.
- C44's sweep past `maxTips` (lesson 6) still runs at the real bound on
  real nodes; tests lower it per host, as before per process.
- D593's parallel tests check the same things; C47A's "not asked again
  too soon" bound scales with the shortened wait (5/6 of it, as before).
  `pkg/p2p` race 480 s to 339 s.

## D591 (#1018), D595 (#1020), D589, D590 (#1017): clear

- **D591:** times only; every timeout keeps a third of margin; no
  hard-fork test moved out of a regular run (CU-04, R83 point 2).
- **D595:** tests only; the S9-04 rival-claim test now waits for
  verified links before its push. What it checks is unchanged (C9).
- **D589, D590 (W-73):** this node's grind jobs, as D584 (R86 D).
  A refused job is a lack of this node's work, never a refusal of a
  peer's layer.

## The rewritten done tests: agreed

CU-01, CU-02, CU-03, CU-04, CU-13 and CU-16 now rest on
`scripts/checks.sh` on the local 4-core container, as the owner chose
(2026-12-02). CU-16 is Black's R86 wording. Agreed, with one reading:

- **"The same final `main` commit"** means the same tree. A later
  commit that changes only records or docs (Orange's report, Black's
  review, the milestone-end records) does not reset CU-16. Any code
  change does.

## CU-16: Black's full run

`scripts/checks.sh <logdir>`, no flag, started with `setsid` (not
`nohup`), on `main` `a2e1501`, tree
`4ecbabf6796fc0bb4913ce5173914461b6430139`, the same tree as the lead's
run in #1021.

```
gofmt                                         ok        0s
vet                                           ok       28s
build                                         ok        4s
cross-build                                   ok       23s
test                                          ok      603s
gui                                           ok       15s
heavier history, large items and long runs    ok     1187s
demo                                          ok        0s
fuzz                                          ok      249s
release build                                 ok      159s
browser                                       ok        1s
end to end                                    ok      245s
```

- Every step ok, the same twelve steps as the lead's run.
- Race: `pkg/p2p` 388 s (453 to 462 s in R84 to R86 D, so CU-13's
  speed-up shows here too), `pkg/sim` 341 s, `pkg/cli` 228 s.
- Long step: heavier history set 32 s; `C43_BARE=100000` 973 s;
  `S924_ALL=1`, the whole matrix, 174 s.
- End to end: all 12 GUI scripts pass, `watch.mjs` among them (CU-03's
  Source side).

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #1019, D594 | clear | A shorter delay; same asks and pace |
| 2 | #1018, D592, D593 | clear | Test-only host settings; defaults pinned |
| 3 | #1018, D591 | clear | Times only |
| 4 | #1020, D595 | clear | Tests only |
| 5 | #1017, D589, D590 | clear | This node's grind jobs |
| 6 | Rewritten done tests (CU-01 to CU-04, CU-13, CU-16) | agreed | Local checks alone (owner) |

## The milestone

**ORANGE-090 (#1023, Part C): clear.** Measurements only, no code. No
regression against the clean-up start (205 benchmarks, median 0.98; the
three flagged rows do not repeat at 6 rounds and their code changed only
in comments). C18.2 holds byte for byte (a chain of 1,000 at 8 KiB in
about 2.1 s, 2,263,966 bytes on both sides), and adoption of a heavier
rival is unchanged (5 to 6 ms). D594 leaves the one-peer case unchanged.
Its P1 note (benchmark noise) is cost only.

**White (R87 D, #1022):** W-73 closed; nothing for Black.

**Clean-up milestone: confirmed (Black, R87 D).**

- All 18 items meet their done tests or wait with a reason: 17 done, and
  CU-03's GUI side with GUI Grey and GUI White (its Source side, `watch.mjs`
  in the end-to-end step, passes in both CU-16 runs).
- CU-16: two full `scripts/checks.sh` runs on the same tree, the lead's
  (#1021) and Black's (above), every step ok, long step included.
- S9-24's whole-step test (`S924_ALL=1`, every floor and ceiling,
  pool-wide on and off) passes in both runs. C5, C7, C9 and C12.3 hold;
  no change in the milestone touched what is valid, weighed or selected.
- No condition is open: C48 was met in R86 D.
- **Carried to the next milestone:** the four standing holds; types 11 to
  13, D512's exception and D524's list at the tag's floor; RED-220; the
  runner re-time (CU-04's backlog row) once Actions run again.

## How Black checked

- **Code read:** the #1019 diff of `pkg/p2p/creditcheck.go` with
  `weighRoom` and `rivalCursors.picks`; the #1018 changes to
  `catchup.go`, `unplaced.go`, `releasechain.go`, `sendlater.go`,
  `layersask.go` and `host.go`, and `d592_internal_test.go`; D589 to
  D595; the rewritten rows of `docs/milestones/source/clean-up.md`.
- The full `scripts/checks.sh` run above.
