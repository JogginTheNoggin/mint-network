# Credit-series only Round 101, Part D (Black)

## Summary

This review covers Source Round 101 of "Credit-series only 2": the
lead's #1109 (D619, CO-12c: the node's pool-wide intake goes; map row
U3, C52.5), Red's #1111 (RED-234) and Blue's fix for it (#1112, BLUE-112, D620).

- `main` at `dfd0895`. Outside tests the change touches
  `engine/credittx.go`, `engine/engine.go`, `filter/filter.go`,
  `node/node.go`, `watch/hub.go` and `watch/view.go`. No file in `tx`,
  `poolhist`, `poolentry`, `creditpool`, `seriesver`, `batchver`,
  `tally`, `wire`, `vectors` or `series` changes, so no credit-path
  verdict, weight, selection or byte form can change; the S9-12 verdicts
  and the credit-series vectors are untouched.
- #1110 (GUI clean-up after R101 A, on `main` after `dfd0895`) touches
  only `gui/` and docs: a display layer, no Source code.

**Result: 5 clear, 0 blocked. C52.5 is met.** C37 (the switch mirror, RED-209)
is retired with the mirror. C51 stays open on CO-10; C52.6 to C52.8 wait
on CO-12d and CO-12e. Next condition C53 (not used this round).

## Items

| # | Item | Verdict |
| --- | --- | --- |
| 1 | D619, the switch mirror (U3, C52.5) | Clear; **C52.5 met.** `syncCredits` and `creditSync` go; `afterSwitch` only brings the pool-wide pending pool in line; `afterPoolResults` and `recheckCredits` are unchanged (no diff in them). A pending transaction per credit leaves only when a selected credit entry includes it, a recheck at its head drops it, or by age. `TestCO12cAPoolWideSwitchLeavesTheSetAlone` replaces the mirror tests (the lead showed it fails with the mirror back); the C5 and C7 tests pass unchanged. **C37 retired:** it kept the set in step with a pool-wide switch, and since CO-02 (D599) no pool-wide item comes from a peer; the only pool-wide switches left are the node's start-up replay of an older pool log (CO-12d) and `pkg/sim`'s older model (CO-10) |
| 2 | D619, the engine and node builders and intake (S22) | Clear. `Build`, `Work`, `BuildEntryOn`, `ClaimParent`, `PreverifyEntry`, `PreverifyPage`, `EntryCost`, and the node's `HandleEntry*`, `HandleLayer*`, `Build*`, `Work*` and floor-kept layers go; nothing outside tests called them after CO-02 and CO-04. The credit path's builders and intake are untouched. The engine's pool-wide core stays for the replay and the simulator (scope correction recorded in D619) |
| 3 | D619, the watch stream (S7, S18) | Clear. The kinds `entry`, `layer`, `switch`, `selected` and `reverted` are unknown kinds, refused at filter build (`TestCO12cPoolWideKindsAreUnknown`), with no list of old names; `tx` stays. Display only; White reads the JSON |
| 4 | RED-234 (#1111) | Clear: findings only (stale docs, unused fields, test-only node writers) |
| 5 | BLUE-112 (#1112, D620, head `e44d0af`) | Clear. The `poon -h` watch list and the docs now list `filter.Kinds` (`TestBlue112WatchKindsInHelpAndDocsAreFilterKinds`; mutation by Black: putting `entry` back in the help list fails it). `engine.Grind` loses `Floor`, `Keep`, `KeepMax` and `KeptCount`; `layer.Keep`, `GrindWithKeep` and the `keep` parameters go. This removes only the side-collection of kept layers: `GrindWith` already called `GrindWithKeep` with a nil keep, so the strongest layer, its strength and `layer.Strength` are unchanged, and no verdict or weight reads them. The `layer_floor` and `layer_rate` policy keys still load (node policy). The test-only pool-log writers stay, named in S8 for CO-12d. `layer`, `engine`, `grind`, `filter` and `cli` tests pass on the head |

## Checks

`scripts/checks.sh -skip-long` on `dfd0895`: gofmt, vet, build,
cross-build, test (454 s), demo, fuzz (245 s), release build, browser and
end to end pass. The gui step failed once on
`TestHangupStopsCleanly` ("poon-gui did not stop" after 20 s): #1109
changes no file under `gui/`, and the test and the whole `gui` module
pass on rerun (`go test -count=1 ./...`), so it is not this change.
(Corrected in R102 D: the run was started under `nohup`, which leaves
SIGHUP ignored, and poon-gui keeps it ignored by design (GUI-011); it
was not a timing flake.) On #1112's head (`e44d0af`) the `layer`,
`engine`, `grind`, `filter` and `cli` tests pass. GitHub Actions do not
start on this account (spending limit); local checks are the basis.

## Holds and watch list

- C5, C7 hold (their tests pass unchanged). C9, C12.3 and P0 not touched.
- C51 open on CO-10. C52.6 to C52.8 wait on their parts. C37 retired.
- Watch list unchanged: no pace may turn into an end; follows are node
  policy (G17.4), weighing is not; margin is direct conflicts only.

## Next

Next condition C53. R102 A: CO-12d (the node, store and policy paths),
under C52.6; White reads the stored-format change.
