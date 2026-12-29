# Clean-up milestone (Source list)

## Summary

The owner set the next Source milestone on 2026-12-01: clean up the work
before any other milestone starts. The Credit-series update is done.
Step 9 was confirmed by Black in R82 D (#964), with 28 of 28 items. This
list covers what that work left behind:

- a CI that now runs but is red on two timing tests;
- records and a backlog that grew across nine steps;
- code that step 9 made unreachable;
- docs that still describe an earlier stage.

It adds no feature and changes no consensus rule. The milestone ends when
every item's test passes, two full local runs of `scripts/checks.sh` on
the final `main` are all ok, and Black confirms.

**Local checks alone (owner, 2026-12-02).** GitHub Actions stopped on
2026-12-02 at about 01:04 UTC (the account's spending limit). The owner
decided the milestone finishes on local checks alone, with Actions left
off. In R87 A the lead rewrote every done test that named a CI run
(CU-01 to CU-04, CU-13, CU-16) to rest on `scripts/checks.sh` on the
4-core container class Grey and Black use; Black agrees them in R87 D.
Re-timing on the runner is a backlog row for when Actions run again.

Grey wrote this list at the step 9 milestone end (after R82, before the
warm-up), under AGENTS.md "Milestone lists, triage and the part log", in
the format of [step 9's](credit-series-step-9.md). Black agrees the list
and its "done" tests in the first working round's Part D. Items join only
through triage.

What the clean-up starts from (checked on `main` after #965):

- **CI.** GitHub Actions run since 2026-12-01. The first real run (#965's
  PR, run 46756103355) failed three ways:
  - `pkg/p2p` `TestS609AStepBackGoesTwiceAsFarEachTime` failed with "no
    peer to ask" after 0.21 s;
  - `pkg/p2p` `TestAPoolFollowerTakesTheSeriesReleases` timed out at
    `step6_coverage_test.go:34` waiting for the pool follower to take
    batch 2;
  - the GUI script `gui/e2e/watch.mjs:90` failed with "the watch has a
    stream".

  Every other package passed. On the runner, `pkg/p2p` took 785 s under
  race (the step's timeout is 20 min) and `pkg/sim` took 535 s. The long
  step did not run because the test step failed. Both p2p tests pass
  locally, every run.
- **The 100,000 bare run** (`C43_BARE=100000`) took 974 s (the test; 999 s wall with the build) on this
  4-core container on `main` 4065e8a; in R82's checks it took 974 to
  1,096 s. Its CI timeout is 30 min, and the runner is slower than this
  container (p2p race is 785 s there against about 490 s here), so it may
  pass 30 min there.
- **Records.** At the start, `docs/decisions.md` held D425 to D530 in
  full; D1 to D424 were archived. Since R84 A (CU-07), Source's step 9
  entries are in `docs/archive/decisions/credit-step-9.md` and
  decisions.md keeps index lines, with GUI's step 9 entries in full.
  `docs/backlog/source.md` had about 50 open rows, some from Round 27.
  Several of them describe the pool-wide era that S9-04 and S9-28 ended
  (D414, D419, S8-19 rows).
- **Code.**
  - The feature floors (D515) made some feature gates always true. The
    retire plan step 3's second part names them (`peer.scope5`,
    `peer.disc5`, the scope-list check, `layers-by-arrival` in
    `chase.go`).
  - D512's exception, `-pool-wide` builds, `GET /v1/layers` and bounty's
    RPC `entry` stay until the first tag's floor (D524). This milestone
    does not remove them.
- **GUI condition C-G1** still holds. The batch rows' old range names
  (`first_serial`, `last_serial`, `first_pool`, `last_pool`) stay until
  GUI Grey fixes the Crypto view's Batches table and GUI White confirms.

Decision numbers D531 to D535 are reserved for GUI R19 A; Source's next
free is D536. Ids are CU-NN. The steps are an order of work, not separate milestones.

## Status key

- **done**: built and reviewed; its test is named.
- **partly**: the named part is left.
- **open**: not started.
- **waits**: waits on the owner or another team.

## Step 1: CI green and the checks in one place

| Id | Item | Status | Needs | "Done" test |
| --- | --- | --- | --- | --- |
| CU-01 | `TestS609AStepBackGoesTwiceAsFarEachTime` fails on the CI runner ("no peer to ask" after 0.21 s): find the cause and wait on a condition (a peer connected and verified), not a longer sleep, without changing what it checks | done (R84 A, #985, D537: the p2p helper `verified` waited for any verified peer; S608A fixed with it) | none | The cause is named in the PR. The test fails on the CI runner before the fix and passes there after it. It passes `-race -count=20` locally and in two CI runs in a row (R87 A, local checks alone: in the two full `scripts/checks.sh` runs of CU-16 instead). A cause in node code, not the test, is a Part D item for Black (R83, Black) |
| CU-02 | `TestAPoolFollowerTakesTheSeriesReleases` times out on the CI runner waiting for batch 2 (`step6_coverage_test.go:34`): find the cause, then use a condition wait or a bound scaled to the runner | done (R84 A, #985, D536: a node gap, releases taken while a peer was verified were lost; Black reads in R84 D) | none | As CU-01 |
| CU-03 | `gui/e2e/watch.mjs:90` "the watch has a stream" fails on the CI runner. This is a GUI item for GUI Grey, with GUI White confirming. Source tracks it here because CI is shared, and gives GUI Grey the log | waits (GUI team) | none | The `gui-e2e` job passes on `main` in two CI runs in a row. R87 A, local checks alone: `watch.mjs` passes in every GUI e2e step of the two full `scripts/checks.sh` runs of CU-16; the runner failure itself joins CU-04's backlog row (re-time on the runner once Actions run again). GUI White confirms the GUI side |
| CU-04 | The CI timings on the runner. Re-time the long step's runs (`C43_BARE=100000`, `S924_ALL`, the heavier history set) on the runner, and the race run of `pkg/p2p` (785 s against a 20 min step timeout). Set each timeout with at least a third of margin, or move a test behind its gate. No hard-fork test (`S924_ALL`, `C43_BARE=100000`, the heavier history set, S9-28's tests) leaves every regular run: each stays in a CI job or in Black's Part D checks, named in the PR (R83, Black). No pace changes for real nodes | done (R87 A, #1018, D591: two full local runs on 8acc5e2; every timeout already had a third of margin, tightest `C43_BARE` 974 s of 30 min; times in CONTRIBUTING.md, AGENTS.md and the `ci.yml` comments; runner re-time is a backlog row) | CU-01, CU-02 | R87 A, local checks alone: from two full `scripts/checks.sh` runs on `main` on the 4-core container, each step's time, each long-step test's time and the race time of `pkg/p2p`, `pkg/sim` and `pkg/cli` are recorded; every timeout in `ci.yml` and `checks.sh` has at least a third of margin over the slower run (raised in both files where not, `TestDocsChecksScriptMirrorsCI` green). The times are recorded, dated and marked "local 4-core container", in CONTRIBUTING.md and AGENTS.md's long-tests rule. No hard-fork test leaves a regular run. A backlog row re-times on the runner once Actions run again. (Was: every CI step under its timeout with a third of margin, in two CI runs on `main`) |
| CU-05 | `scripts/checks.sh` in the repo, the local mirror of `ci.yml`. Grey's copy lives only in a scratchpad today and is rebuilt in each fresh container. One script, its steps the same as `ci.yml`'s, used by Grey, lanes and Black. It runs the long step by default, with `-skip-long` and `-only-long` (promised to Black, R83) | done (R84 A, #982, D539: `scripts/checks.sh [-skip-long] [-only-long] <logdir>`; `TestDocsChecksScriptMirrorsCI`) | none | `scripts/checks.sh <logdir>` runs every `ci.yml` step and writes a summary. A test or check fails when `ci.yml` gains a step `checks.sh` lacks. The handovers name the script |
| CU-06 | The "CI never runs" lines. AGENTS.md and the handovers said CI never runs; now it does. Done at the step 9 end in Grey's handover PR, which also touches the GUI handovers' wording only | done (Grey, milestone-end PR) | none | No doc says CI does not run (`git grep -i "ci never\|actions do not run\|ci doesn't run"` is empty outside round logs) |

## Step 2: records and backlog

| Id | Item | Status | Needs | "Done" test |
| --- | --- | --- | --- | --- |
| CU-07 | Archive the Credit-series decisions as P5 asks at a milestone end. Move D425 to D530's finished Source entries to `docs/archive/decisions/credit-step-9.md`, in the way step 8's went to `credit-step-8.md`. GUI's entries stay where GUI's rules put them. `docs/decisions.md` keeps its index and a pointer | done (R84 A, #983: D425 to D530's Source entries in `docs/archive/decisions/credit-step-9.md`, GUI's kept in decisions.md; `scripts/check-decisions.sh`) | none | Every decision number from D1 to D530 is found exactly once, in `decisions.md` or an archive. The text of each entry is unchanged (a script compares old and new). Links to moved entries resolve. Docs tests pass |
| CU-08 | Backlog triage. Every open row in `docs/backlog/source.md` ends this milestone as one of: done (with its PR); closed as obsolete with the reason (for example the pool-wide-era rows S9-04 and S9-28 ended); taken into this list through triage; or kept, marked with the milestone or event it waits on (the tag, a performance milestone, the owner) | done (R84 A #983 first pass; R85 A #1004 second pass: no open row without a named milestone or event; ORANGE-033 rows kept for a performance milestone; nothing new closed as obsolete) | none | No row is left marked "open" without a named milestone or event. Black reads the closed-as-obsolete rows and every row Black raised, in Part D (R83, Black) |
| CU-09 | The batch rows' old range names (`first_serial`, `last_serial`, `first_pool`, `last_pool`) dropped once GUI condition C-G1 is met. This drops the D382 pattern for batch rows | done (R84 A, #989, D546, D547: only the new range names; pkg/cli's old-name map removed) | GUI Grey's fix, GUI White's confirmation | `poon batch list` and `check` print only the new names. Every GUI e2e script passes. Parity is unchanged. White's freeze list notes it |
| CU-10 | FEATURES and THREADS. The status cells in `docs/FEATURES.md` show what is built, with no row naming a retired object as current. `docs/team-system/source/THREADS.md` lists step 9's closed threads and the clean-up threads | done (R85 A, #1004: six FEATURES cells brought to the present; THREADS.md names every current thread) | the warm-up round's thread ids | `TestDocsNameRealCommands` passes. A read of every FEATURES row by the pins lane finds none stale. THREADS.md names every current thread |

## Step 3: code made unreachable by step 9, and the test suite

| Id | Item | Status | Needs | "Done" test |
| --- | --- | --- | --- | --- |
| CU-11 | Dead code. Remove what step 9 made unreachable: the gates the D515 floors made always true (the retire plan step 3's second part, if Black agrees they can go before the tag), with the handshake floor still refusing a hello without them and the node still listing them in its own hello (else White is called: a wire change); helpers and test helpers nothing calls. The D419 finders are not dead: D512 holds them to the pool-wide ask and D524 keeps that path until the tag's floor (C9). Everything D524 keeps until the tag's floor stays (R83, Black) | done (R84 A #984 report, D545; R85 A #1006, D573, D574; R86 A #1012, D588: C48 term 4, the dead four-field pong and peer-list forms removed, the live follow-reply and frame forms kept) | Black agrees the gates' removal (Part D of the round that takes it) | A dead-code report (`go run golang.org/x/tools/cmd/deadcode@<pinned> ./...`, or staticcheck's U1000 if the module proxy refuses it) lists no symbol without a written reason to keep it. No test is skipped or deleted without a test inventory row. S9-24's whole-step test at every floor and ceiling, pool-wide on and off, and S9-28's rival-claim tests pass unchanged. No consensus, wire or stored-format change |
| CU-12 | Timing-sensitive tests on the backlog. `TestBlue098ManySiblingRivalsReadInLinearTime`'s wall-clock bound becomes a relative one, or one with room for load (it failed on the CI runner at 71 s, run 46765420956, GUI White R83; taken by the ci lane in R84). C44 path 2's minute-long waits under race get a cause or a condition wait. The raw test peer that resends what the node drops (R27) is built or closed with a reason | done (R84 A #985, D537, D538; R85 A #1007, D576, D577; R86 A #1012, D587: `TestS804ChooseAt10kPortions` relative, in CPU time) | CU-01, CU-02 (same habit) | Each test passes `-race -count=20` and in the CI runner's race run. What each test checks is unchanged. Any test-settable constant goes through a test hook; production defaults are unchanged (R83, Black) |
| CU-13 | The test suite's time. With CI running, the plain and race times of `pkg/p2p`, `pkg/sim` and `pkg/cli` are measured on the runner. The slowest sequential tests (the six bound by `askTTL`, R76) get test-settable constants where that shortens them without changing what they check, only through a test hook, with production defaults unchanged and pinned by a test (R83, Black) | done (R87 A, #1018, D592, D593: local race `pkg/p2p` 480 s to 339 s alone, 29% faster, and 380 s against 478 to 491 s inside the full run; `pkg/sim` 379 s to 273 s; real-node values pinned by `TestD592HostBoundsKeepTheDefaults`; Black reads D592 in R87 D. The lead's first full run on 8fd3a88 then stuck once in the S9-22 join under load: node behaviour, the rival cursor skipped picks with no room; fixed in R87 A, #1019, D594, Black reads. The second full run stuck once in `TestS904ARivalClaimReachesDefaultPeers`: a test race, pushed before the links were verified; fixed in #1020, D595) | CU-04 | R87 A, local checks alone: the local race run of `pkg/p2p` on the 4-core container is at least a quarter faster than its R86 time (about 450 to 490 s), or the PR shows why it can't be. The tests over 60 s under race are included. Every test still runs and checks the same thing. No pace changes for real nodes. (Was: the runner's race run at least a quarter faster than 785 s) |

## Step 3b: reads the GUI asked for (GUI Grey, R18 warm-up)

| Id | Item | Status | Needs | "Done" test |
| --- | --- | --- | --- | --- |
| CU-17 | Each row of `poon pools -credit-path` (and its RPC route) carries the pool's credit range, so the GUI Pools screen stops reading the plain pool-wide `poon pools` (GUI GB-15, GC-12). New fields only, added beside the existing ones | done (R84 A, #982, D540: `start_credit_serial_id`, `end_credit_serial_id`) | none | Each row prints its first and last credit serial for every kind of series (implied and explicit chain). The names are in the PR body for GUI Grey. Parity and all 12 GUI e2e scripts pass. No stored-format or wire change |
| CU-18 | `poon bounty list` prints an offer's level by name (`batch`, `pool-entry`, `credit-entry`, `transaction`) beside the number, as the D382 pattern keeps old fields (GUI GB-11, GC-13) | done (R84 A, #982, D541: `level_name`) | none | Every offer kind prints its level name. The numeric field stays until the GUI moves. Parity and all 12 GUI e2e scripts pass |

## Step 4: docs and the milestone check

| Id | Item | Status | Needs | "Done" test |
| --- | --- | --- | --- | --- |
| CU-14 | A docs sweep. Cover stale "until S9-nn" text, pages that name a retired object as current, and module pages (`docs/modules/*.md`) that no longer match their package's exported names. The GUI's own "until S9-04" comments in `gui/web/static/views/pools.js` go to GUI Grey | done (R84 A, #984, D544: living pages swept; pools.js went to GUI Grey, GC-09) | none | `TestDocs` and `TestModulePages` pass. `git grep "until S9-"` names, among living pages (docs/modules, docs/guide, the top-level docs, docs/protocol; dated records excluded, D544), only GUI files that GUI Grey has. Each changed page group gets a Summary and a three-line TLDR for the lead |
| CU-15 | White's before-the-tag compatibility rows (W-62 to W-66: strict bundles, the bounds walk, unknown keys in grind jobs, the `build` section's size, later `rivals` values). Each is done, or kept for the tag with White's reason | done (R85 A #1005 groundwork, D581; White confirmed R85 D, #1009; R86 A #1013, D582 to D586: W-62 to W-66 with W-72) | White called into that Part D | Each row has its test or White's recorded reason |
| CU-16 | The milestone check: CI green on `main`, every item done or waiting with a reason, Black's confirmation | open | all | R87 A, local checks alone (Black's wording, R86 D): two full `scripts/checks.sh` runs on the same final `main` commit, by two runners (the lead in the last Part A, Black in the confirming Part D), every step including the long step (`C43_BARE=100000`, `S924_ALL=1`, the heavier history set), no `-skip-long`, not under nohup; each run all ok, its summary recorded (the lead's in the records PR, Black's in the review). (Was: two CI runs in a row on `main` pass every job.) S9-24's whole-step test at every floor and ceiling, pool-wide on and off, passes, and C5, C7, C9 and C12.3 still hold (R83, Black). Black confirms in Part D |

## Team process (for the owner, through Rainbow)

Rainbow's ROUND-82 review (#965) proposes one full merged-tree check per
round, at the end of Part A. Grey's view: with CI running on each lane
PR, CI can be the per-PR gate (each lane PR green on its own head). Grey
then runs `checks.sh` once on the merged tree at the end of Part A,
before the records PR, instead of once per merge. That would save about
40 to 120 minutes a round. If the end-of-part check fails, Grey bisects
by lane PR. This changes AGENTS.md's merged-tree rule and the merge basis
("local checks are the merge basis"), so it needs the owner's approval on
Rainbow's card. It is not part of this list.

Rainbow's second proposal, that the owner sets the next goal before the
warm-up, has already happened this time.

## Next items

Named at the end of each Part A. **First working round (R84 A, done):**
CU-01, CU-02, CU-05, CU-07, CU-08's first pass, CU-11's report, CU-14,
CU-17 and CU-18, and CU-09 once GUI White confirmed C-G1 (GUI R19 D,
#987).

**R85 A (done):** CU-11's removals (C48 terms 1, 2, 3, 5), CU-12's rest
(C33.1 walk-only case, D576's walk delay, the R27 serving peer), CU-08's
second pass, CU-10, the stale code comments (D580) and CU-15's groundwork.

**R86 A (done):** CU-15 (W-62 to W-66 with W-72), CU-11's C48 term 4,
CU-12's last test.

**R87 A:** the owner chose local checks alone (2026-12-02). The lead
rewrote the done tests of CU-01 to CU-04, CU-13 and CU-16 onto
`scripts/checks.sh` (Black agrees in R87 D). The ci lane takes CU-04 and
CU-13 locally (both done, #1018, D591 to D593); the code lane took
White's W-73 (a later grind job target or hours form refuses that job;
#1017, D589, D590).

**Confirmed (R87 D, Black, #1024):** Black's CU-16 run was all ok on the
same tree as the lead's (4ecbabf), Black agreed the local-check done
tests, and confirmed the milestone. CU-03's `watch.mjs` passed in both
runs; its GUI side stays with GUI Grey and GUI White. The owner then set
the next milestone, "Credit-series only" (D596,
[credit-series-only.md](credit-series-only.md)). The clean-up's
decisions are archived in `docs/archive/decisions/clean-up.md`.

**Left after R87 A (since done in R87 D):** CU-16, the milestone check (the lead's full run is
in R87 A's records PR; Black's run and confirmation in Part D), and
CU-03's GUI side with GUI Grey and GUI White.

## Count

Confirmed by Black in R87 D (#1024; see Next items). At R87 A's end, 18 items: 16 done (CU-01, CU-02, CU-04 to CU-15, CU-17, CU-18), 1
waiting on the GUI team (CU-03, its runner part on the two local runs),
1 open (CU-16, the milestone check: the lead's full run in R87 A's
records, Black's run and confirmation in R87 D).
