# Credit-series only 1 (Source list)

## Summary

On 2026-12-02 the owner set the next Source milestone. The design from
before the Credit-series update was a prototype: it is not supported and
not compatible with the Credit-series node in any way. Nothing built
before a release the owner has agreed is kept for compatibility (D596).
So the paths that D524 and W-51 (D495) kept "until the tag's floor" go
now:

- the pool-wide path: message types 11 to 13, D512's exception, the D419
  finders, `poolWideAsk`, `notePoolWide`, `carried`, `nopoolwide.go`, and
  the pool-wide policy switches;
- the old build forms: `-pool-wide` builds, `-parent`'s pool-wide form,
  `GET /v1/layers`, and bounty's RPC `entry`;
- any other pre-Credit-series compatibility form found on the way.

The milestone adds no feature and changes no Credit-series consensus
rule. Two nodes of the new build with the same data must still agree on
the valid ledger, and no node policy may make a heavier ledger
unacceptable. It ends when every item's test passes, two full local runs
of `scripts/checks.sh` on the final `main` are all ok (one by the lead,
one by Black), and Black confirms.

Grey wrote this list at the clean-up milestone's end, under AGENTS.md
"Milestone lists, triage and the part log". Black agrees the list and its
done tests in the first working round's Part D. Items join only through
triage. Ids are CO-NN. The steps are an order of work. If CO-01's map
shows more than about three rounds of work, the lead splits steps 2 and
3 into a second milestone and says so in the next Part A.

**How rounds run (owner, 2026-12-02):** lanes are paused; the Grey lead
does all of Part A itself and everything a milestone needs, including
notifying Rainbow. Working rounds use `scripts/checks.sh -skip-long`;
full runs only for CO-09 (owner, D600). Local checks alone stay the merge basis
(GitHub Actions off).

What the milestone starts from (`main` after the clean-up records,
a2e1501):

- "pool-wide" (any spelling) appears in 48 non-test files and 67 test
  files under `pkg/`, about 630 lines, and in 7 GUI files.
- The S9-24 whole-step matrix, C43, C44 and the step 8 joins run with
  pool-wide on and off. Black's conditions C5, C7, C9 and C12.3 are
  written for both.
- The clean-up milestone is confirmed (Black R87 D, #1024). CU-03's GUI
  side stays with GUI Grey and GUI White; CO-09 checks `watch.mjs` again.

**Split (R89 A, D597).** CO-01's map (`co-01-map.md`) found that the
pool-wide path runs through the engine core (the pool-wide history,
entries and pending pool, which the credit path still leans on). So this
list is milestone 1: it closes every way pool-wide data enters or leaves a
node (wire, switches, builds, RPC, CLI, cluster, tests, docs, GUI), in
about three working rounds. Milestone 2 (`credit-series-only-2.md`) takes
the engine core (CO-12) and the simulator (CO-10) and holds the final
check. R89 A triage also widened CO-02 (all pool-wide types), made every
removed name a plain unknown (CO-03, CO-04), took Black's four asks into
the done tests and added CO-11.

## Status key

- **done**: built and reviewed; its test is named.
- **open**: not started.

## Step 1: the map

| Id | Item | Status | Depends on | Done test |
| --- | --- | --- | --- | --- |
| CO-01 | Map every pre-Credit-series path: each symbol, message type, flag, setting, RPC route, reply field, test and doc that exists only for the pool-wide path or another prototype form. Give each a verdict (remove; or keep, saying which Credit-series rule it serves) and the round it goes in | done (R89 A, `co-01-map.md`; Black reads in R89 D) | none | `docs/milestones/source/co-01-map.md` lists every hit of `git grep -i 'pool.\?wide'` and of the D524 list, each with a verdict. Black reads it in Part D before any removal it marks "Black reads" |

## Step 2: wire and network

| Id | Item | Status | Depends on | Done test |
| --- | --- | --- | --- | --- |
| CO-02 | Types 11 to 13, 20 to 28 and 40 to 54 are no longer sent, taken or answered (14 and 19 stay as the in-memory forms of 84, C49). Their codecs, `nopoolwide.go`, the D419 finders, `poolWideAsk`, `notePoolWide`, `carried`, `pushPoolWide`, the pool-wide counters and the test-only switches are removed. The hello's features and `wire.Floors` say only what the Credit-series node speaks | done (R90 A, D599; `co-02-inventory.md`; Black and White read in R90 D) | CO-01 | A peer that sends any removed type gets the same answer as any unknown type (tested). A removed type number is never reused (D516). The credit path's message types are taken and answered as before, the credit vectors stay byte for byte and S9-12's cross-version verdicts are unchanged (tested). C9 on the credit path alone (S9-28 terms 2 and 3) is shown in the same PR. White checks the bytes on every kept link |
| CO-03 | The grind job's `pool_wide` field and the pool-wide comments in `pkg/nodepolicy` are removed (there is no node.json pool-wide key; the switches are test-only and go with CO-02). A job file that still holds `pool_wide` takes the generic unknown-key path (that job refused, W-64), with no special message (D597) | done (R91 A, D602) | CO-02 | Load and refusal tests for a job holding `pool_wide`. White reads the stored-format change |

## Step 3: node, RPC, CLI and GUI

| Id | Item | Status | Depends on | Done test |
| --- | --- | --- | --- | --- |
| CO-04 | `-pool-wide` on build, claim and work, `-parent`'s pool-wide form, work's `-entry`, `-credit-path=false`, the grind CLI's `-pool-wide` and the engine paths only they use are removed | moved to milestone 2 (R92 A, D604): it goes with CO-12, since 25 CLI tests read pool-wide state these flags build; the R92 attempt is kept in `/mnt/project-files/source/co04-attempt-r92.patch`. When it is done, the PR lists each moved CLI test with its old and new check (Black, R91 D) | CO-02 | `poon build`, `poon claim -parent` and `poon work` on the credit path pass unchanged (S9-28's tests). A removed flag is a plain unknown flag (D597) |
| CO-05 | `GET /v1/layers`, bounty's RPC `entry`, the pool-wide layer offer (`KindLayer`, level name `pool-wide`) and `pool_wide` on `/v1/build` and `/v1/work` are removed | in part (R91 A, D602: `GET /v1/layers`); `pool_wide` on `/v1/build` and `/v1/work`, bounty `entry` and the kind 1 offer moved to milestone 2 with CO-04 (R92 A, D604) | CO-02 | RPC tests: each answers as an unknown route or field. The bounty tests on the credit path pass. GUI-facing: the coordinator is told before merge; White reads |
| CO-11 | `poon sim cluster -pool-wide`, `poon sim sandbox -pool-wide`, `ClusterReport.PoolWide`, `poolWideAgree` and `poolWideHoldings` are removed (added R89 A by triage) | done (R91 A, D602) | CO-02 | Cluster and sandbox tests pass on the credit path; `-pool-wide` is a plain unknown flag |
| CO-14 | `poon submit entry` and `poon submit layer` with `/v1/entry` and `/v1/layer`, which take pool-wide entries and layers (added R91 A, D602) | moved to milestone 2 with CO-04 (R92 A, D604): submit takes what `-pool-wide` builds | CO-02 | A pool-wide item is refused as unknown; the credit path's submit forms pass unchanged. White reads the `/v1` change |
| CO-06 | Tests: each test that checked the pool-wide path is removed with its path, or moved to the credit path where its check still means something there. Nothing is skipped or quarantined. The S9-24 matrix, C43, C44 and the step 8 joins run the credit path only | done (R93 A, D605; `co-06-inventory.md`: the on/off double runs folded, C50.1 to C50.3 tested; `S924_ALL=1` and `C43_BARE=100000` run in CO-09) | CO-02, CO-03, CO-11, CO-05's milestone 1 part | A test inventory row per removed or moved test in the PR. `S924_ALL=1` and `C43_BARE=100000` pass in the full run. The S9-24 credit half passes at every floor and ceiling, with S9-28, C18.2 and `TestOrange083Adoption`, in the same run as each removal. Also (Black, R91 D, C50): C50.1, the RED-043 bundle settings floor and ceiling hold on the credit path; C50.2, D186 term 3 (a floor-only peer, or one whose hello lies, is still taken); C50.3, a doctor test where `disk_wait_since` warns. `step8whole_test.go`'s `noPoolWide` on/off double runs fold into one credit-path run |
| CO-07 | Docs (milestone 1 part: wire, builds, RPC, CLI; the engine core's docs finish in milestone 2): architecture, wire, the consensus audit, the module pages, the guides and the glossary describe the Credit-series node only (what milestone 1 removed; what moved to milestone 2 is documented there) | done for milestone 1 (R93 A, D605: wire spec, p2p and RPC module pages, the consensus audit, encoding, architecture, guides; what stays current until milestone 2 is named as such) | CO-02, CO-03, CO-11, CO-05's milestone 1 part | `go test ./pkg/cli -run 'TestDocs|TestModulePages'` passes. `git grep -i 'pool.\?wide'` in `docs/` outside the archives and records names nothing as current |
| CO-08 | GUI: the 7 GUI files that name the pool-wide path, the parity entries, and the GUI e2e scripts. This is the GUI team's item, through the coordinator, after Source's removals land (milestone 1's part: `/v1/layers`, the grind job field, the cluster report fields; the build, work, submit and bounty parts follow milestone 2) | open | CO-03, CO-05's milestone 1 part, CO-11 | All 12 GUI e2e scripts pass. GUI White confirms |

## Step 4: the milestone check

| Id | Item | Status | Depends on | Done test |
| --- | --- | --- | --- | --- |
| CO-09 | The milestone check (milestone 1) | done (R95 D, CREDIT-ROUND-95D: the lead's full run on `4010e19` in R95 A and Black's full run on the same commit, both all ok; Black confirmed milestone 1) | all | Black rewrites C5, C7, C9 and C12.3 for the credit path alone and confirms they hold. Two full `scripts/checks.sh` runs pass on the same final `main` commit, by two runners: the lead in the last Part A, Black in the confirming Part D. Every step runs, the long step included, with no `-skip-long` and not under nohup. Each run is all ok, with its summary recorded. `watch.mjs` passes in both runs' GUI e2e steps. Black confirms in Part D |

## Next items

**R90 A:** CO-02 with its tests (done, D599). White in R90 D.
**R91 A:** CO-03, CO-11 and CO-05's `GET /v1/layers`, with their tests (D602).
**R92 A:** the header's stated weight and the five retired hello features (W-74, D604; White in R92 D). CO-04, CO-14 and the rest of CO-05 moved to milestone 2 (D604).
**R93 A:** the rest of CO-06 (with Black's C50 asks) and CO-07's milestone 1 part (D605). CO-08 can go to GUI now.
**R94 A:** Blue's BLUE-105 (D606) and Black's R93 D asks (the audit's deep-fork forms, C51 on CO-10), then CO-09's first full run (D607). **R94 C:** Orange (ORANGE-091, no slowdown); Blue's BLUE-106 (RED-228, D608). **R94 D:** Black's dry run on `e4d6c80`; confirmation moved to R95 (D609).
**R95 A:** BLUE-106 merged, milestone 1's line stated (D609), the lead's full run on the final `main`. **R95 D:** Black's full run on the same commit, and Black confirms milestone 1.

## Count

11 items: 7 done (CO-01, CO-02, CO-03, CO-06, CO-07, CO-09, CO-11), 1 in part (CO-05, the rest in milestone 2 as CO-05b), 2 moved to milestone 2 (CO-04, CO-14, R92 A), 1 with GUI (CO-08). CO-10 and CO-12 are in milestone 2. **Milestone 1 confirmed by Black in R95 D.** The final milestone 2 list is `credit-series-only-2.md`.
