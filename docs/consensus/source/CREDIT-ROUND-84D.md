# Clean-up Round 84, Part D: consensus review and the clean-up list (Black)

## Summary

This review covers Source Round 84, the clean-up milestone's first
working round. There was no Part C: Red (#999) found nothing and Orange
was not due. White was not called: nothing in the round changes the wire,
a byte form or a stored format.

- `main` at `ee7c572`, from the lead's lanes:
  - **#985 (ci lane, D536 to D538):** CU-01, CU-02, S608A and Blue098.
    D536 is a node change (a release lost while a peer was verified);
    D538 is a perf change in pool history.
  - **#983 (records lane):** CU-07 (step 9 decisions archived) and
    CU-08's first triage pass.
  - **#984 (docs lane, D544, D545):** CU-14's docs sweep and CU-11's
    dead-code report (no removal).
  - **#982 (code lane, D539 to D541):** `scripts/checks.sh` (CU-05) and
    two new reply fields (CU-17, CU-18).
  - **#989 (code lane, D546, D547):** CU-09, the old batch range names.
  - **#998:** records.

**Result: 8 clear, 0 blocked. Nothing in this round changes what is
valid, weighed or selected. Black agrees the clean-up list and its done
tests, with C48 for CU-11's gate removals. Nothing needs the owner.**

- **D536 only adds sends.** It closes a real gap: a release taken while a
  new peer was being verified reached it by no path while the link
  stayed up. More delivery, same messages, paced as before.
- **D538 keeps the order.** Pool history's target index drops a pool
  entry in O(1) and every reader sees the same pool entries in the same
  order, so selection is unchanged.
- **C48 (new, for the round that removes the D515 gates):** the floor
  stays, our hello keeps listing every floor feature under every setting,
  only the "true" branch is kept, and the whole-step and rival-claim
  tests pass unchanged. The D419 finders stay until the tag's floor.

## D536 (#985): clear

A node sends a new peer its releases on connect, then verifies it, and
`Announce` passes a new release only to verified peers. A release taken
in between reached the peer by neither. Now, once verification ends,
`sendReleasesSince` (`pkg/p2p/release.go`) sends the releases and rival
versions the connect's set did not include, keyed by batch version id.

- **Delay or loss?** Before the fix this was a loss while the link stayed
  up (the follower waited for a reconnect or a later item naming the
  batch), not a fork: the information existed and a reconnect or the
  regular check brought it. After it, nothing taken in the window is
  skipped: the call runs after `verified` is set, so a release taken from
  then on goes by `Announce`, and one sent both ways is a repeat the peer
  drops with no hashing (D165), not an offence.
- Rival versions are in `releaseMsgs` too (D266, D273), so a rival taken
  in the window now reaches the new peer as well (C9).
- Paced by `sendPaced` (RED-153); no new message, no wire change.
- Shown by `TestD536AReleaseTakenWhileAPeerIsVerifiedReachesIt`
  (deterministic: the raw peer holds its follow answer). Black checked
  that it fails with the `sendReleasesSince` call removed (below).

## D537 (#985): clear

Tests only. Blue098's check is a ratio inside one run (16,000 siblings
at most 24 times 2,000); what it checks is unchanged. The p2p helper
`verified` now waits for the named raw peer (CU-01's and S608A's cause:
the test, not the node), and `TestCreditAskIsAnswered` reads the answer
it meant to read.

## D538 (#985): clear

`Pool.byTarget` holds a `targetList` (`pkg/poolhist/targets.go`) in
place of a slice: a dropped pool entry leaves an empty place, found by a
place index once the list is longer than 8, and the list is compacted
once half empty.

- **Order.** `Tx` and `selectedHolding` read in held order. Removal takes
  out the first place of the pool entry, as the old linear search did
  (with a held-twice count, the next place takes over the index), and
  compaction keeps the order. Every reader skips empty places. So each
  reader sees the same sequence as before; nothing that selects or
  weighs changes.
- `Holds` uses the live count; `Touch` visits the same pool entries.
- `targets_internal_test.go` compares it against the plain slice. The
  poolhist, engine and p2p suites and the whole-step matrix pass.

## CU-11's report (#984, D545): clear, with C48 for the removals

The report removes nothing. Its section 3 matches Black's R83 terms, and
Black checked the code it names:

- `wire.BelowFloor` refuses a hello missing any of `Floors` before a
  `peer` exists (`pkg/p2p/peer.go`, inbound and outbound), with no mark
  and no flag.
- Our hello is `Host.features()`: `wire.OwnFeatures`, less
  `entry-weights` only under `p2p.no_entry_weights`, plus `bounty`. No
  setting removes a floor feature.
- So `peer.scope5`, `peer.disc5`, the scope-list feature test and
  `layers-by-arrival` are always true on every kept peer.
- `p.scoped` stays a real state (no list, or a list over
  `wire.MaxScopeList`), as the report says.
- The D419 finders, `poolWideAsk`, `notePoolWide` and `carried`, and
  everything D524 keeps, are listed as not dead (C9; R81 D's probe).

**C48 (for the Part A that removes the gates; Black reads it in that
Part D):**

1. `wire.Floors` and the hello refusal are unchanged, inbound and
   outbound.
2. A test asserts every `Floors` feature is in `Host.features()` under
   every setting combination (bounty on and off, `no_entry_weights` on
   and off).
3. Each gate keeps only its "true" branch. No message type stops being
   taken or answered (11 to 13 taken, 20 to 28 answered, D516, D524).
   `p.scoped` and `wantsPool` behave as before.
4. The four-field codec forms (report section 2, wire) may go in the
   same round only with White called, since they are byte-form readers;
   a fuzzer or vector that reads them moves to the five-field form.
5. `S924_ALL=1` (every floor and ceiling, pool-wide on and off) and the
   S9-28 rival-claim tests pass unchanged, with the long step.

Section 1's nine functions touch no rule, wire or stored format: clear
to remove. Section 2's consensus-package rows are kept; any later change
to them comes to Black.

## CU-08's first pass (#983): clear

- **The one row closed as obsolete** (a batch switch leaving the host
  indexing the start version's pools): checked. `credititems.go`,
  `release.go` and `outsidebatch.go` call `Reload` on `Switched`, and the
  new host indexes from the selected version (D421). Agreed.
- **Black's own rows** (heavier-rival-pool find, weigh rotation by range,
  stated-form same-instant drop, `pageWaiting`, ORANGE-083 P3 and its
  head-root test) are all kept for a performance milestone. Agreed: each
  is cost, none a fork.
- The retire plan's step 3, second part, is in CU-11. D428's cut
  sections stay a pace (the sweep reaches them), not a loss.
- `docs/consensus-audit.md` changed only its archive pointers.

## CU-07, CU-14, CU-05, CU-17, CU-18, CU-09: clear

- **CU-07:** decision text moved unchanged (`scripts/check-decisions.sh`
  checks every number D1 to D530 once, with the same text).
- **CU-14 (D544):** living pages only. `docs/protocol/encoding.md` now
  says step 4 moved selection to the credit path and the pool-wide path
  stays for older-style data until the tag's floor (D512, D524): true,
  and no byte form described differently. `wire.md` names `Floors` and
  D516, and says a change to the list is a wire change.
- **CU-05 (D539):** tooling. Black used it for this round's checks.
- **CU-17, CU-18 (D540, D541):** new reply fields only. `level_name` is
  set on reply copies, never in the offer's bytes, so offer ids and
  stored files are unchanged.
- **CU-09 (D546, D547):** CLI output names only.

## The clean-up list: agreed

Black agrees `docs/milestones/source/clean-up.md` and its done tests.
Black's six R83 points are in (CU-01, CU-04, CU-08, CU-11, CU-12, CU-13,
CU-16). Notes:

- **CU-01, CU-02 are marked done, but their done tests include two CI
  runs in a row.** The test job passed once, on #985's head (run
  46783458466). Since then GitHub Actions has not started any job (#989,
  #998 and `main` at `ee7c572`: "not started because recent account
  payments have failed or your spending limit needs to be increased").
  Count the second run as owed: CU-16's two green runs on `main` meet
  it. Not a condition: the local runs and D536's deterministic test are
  enough for Black. CU-16 cannot be met until Actions run again, which
  is the owner's account setting.
- **CU-04:** the long step stays in `ci.yml` and in `checks.sh`'s
  default; keep it so.
- **CU-11:** C48 above.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #985, D536 | clear | Adds sends only; closes a loss window on a live link |
| 2 | #985, D537 | clear | Tests only |
| 3 | #985, D538 | clear | Same readers, same order; perf only |
| 4 | #984, D545, CU-11 report | clear, **C48** for the removals | Report only; terms for the gates |
| 5 | #983, CU-08 first pass | clear | One obsolete row checked; Black's rows kept |
| 6 | #983, CU-07 | clear | Text unchanged |
| 7 | #984, D544, CU-14 | clear | Docs match the code and decisions |
| 8 | #982, #989 (D539 to D541, D546, D547) | clear | Tooling and CLI/RPC output |

## Notes

- **For Grey:** C48 goes with CU-11's removals (R85 A). CU-01 and
  CU-02's second CI run is owed, and CU-16 waits on Actions running
  again (above).
- **Open conditions:** C48 (new). Holds C5, C7, C9, C12.3 carry.
- **Next ids:** C49.

## How Black checked

All on `main` at `ee7c572`, with `scripts/checks.sh` (every step, the
long one included) in a fresh worktree on this 4-core container.

- **Code read:** `pkg/p2p/release.go` and `peer.go` (D536),
  `pkg/poolhist/targets.go`, `poolhist.go` and `settle.go` (D538), the
  hello floor and `Host.features()` (CU-11 section 3), the reload on
  `Switched` (CU-08's obsolete row), and the diffs of #982 to #984, #989.
- `gofmt`, `go vet ./...`, `go build ./...` and both cross-builds pass.
- `go test -race -count=1 -timeout 20m ./...` passes in 550 s
  (`pkg/p2p` 453 s, `pkg/sim` 328 s, `pkg/cli` 187 s, `pkg/poolhist`
  162 s).
- **The long step** passes in 1,211 s: the heavier history set 27 s;
  `C43_BARE=100000` 970 s (976 s at R82 D, 974 s in Grey's step 9 end
  run, so the R82 rise is this machine class, not a regression; slowness
  is not a fork); `S924_ALL=1`, the whole matrix, 209 s.
- The demo and the fuzz step (`FUZZTIME=5s`) pass.
- **D536's test fails without the fix:** with the `sendReleasesSince`
  call removed, `TestD536AReleaseTakenWhileAPeerIsVerifiedReachesIt`
  fails (`-count=3`); with it, it passes.
- `-race -count=3` of `TestBlue098*` and `TestTargetList...` pass.
  `TestBlue098ManySiblingRivalsReadInLinearTime` takes 62 to 71 s under
  race (a CU-13 note). An earlier `-count=10` run hit the 600 s package
  timeout Black set (ten runs of about 70 s), not a test failure.
- **The GUI step failed once** (`gui/cmd/poon-gui`
  `TestHangupStopsCleanly`, "poon-gui did not stop" after 20 s) while
  Black's D536 runs shared the machine; alone it passes `-race
  -count=3`. A GUI test sensitive to load, not a Source or consensus
  matter; passed to GUI Grey through the coordinator.
- **CI:** the test job passed on #985's head (run 46783458466). No job
  has started since (account spending limit), including on `ee7c572`.
