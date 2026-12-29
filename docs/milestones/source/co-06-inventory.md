# CO-06 test inventory (R93 A)

## Summary

CO-06's last part (R93 A, D605). After CO-02 the test-only `noPoolWide`
edit did nothing, so every test that ran "with the pool-wide path on and
off" ran the same credit-path check twice. Each is folded into one
credit-path run, and Black's C50 gaps get their tests. Nothing is skipped
or quarantined, and no check is weakened: the run that stays is the one
the default node takes.

## Folded runs

| Test or helper | Before | After |
| --- | --- | --- |
| `noPoolWide`, `orDefault`, `settingName` (`s819_test.go`) | the no-op edit and its names | removed |
| `poolWideOnOff` (`s819_twins_test.go`) | ran f with nil, then with `noPoolWide` | `creditRun`: runs f once |
| `TestStep8WholeStepAtEveryFloorAndCeiling` | 8 runs: each end, the transactions rule with `noPoolWide` on and off, the other rules on | 6 runs: each end, each rule once |
| `TestStep8WholeStepJoins` | each join at each end, `noPoolWide` on and off | each join at each end; `step8Join.run` loses its `poolWide` argument |
| C43, C44, C46, S9-22, S9-28 and followed-batch joins | built an edit from `poolWide` | no edit |
| `TestS819TwoNodesWithoutPoolWideSyncASeries` | "setting on" (propagation c to a to b) and "default" (84 taken directly by b and c) | one run: a writes no pool-wide type, sends 84; a raw 14 is taken by neither b nor c (D516); 84 pushed to c reaches b through c and a |
| `TestS819TwoNodesWithoutPoolWideAdoptAHeavierRival`, `TestS819C18LongChainWithoutPoolWide` | "setting on" and "default" | one run |
| `TestS904PrunedIsFetchedAgainWithItsLayers`, `TestS928APrunedRivalClaimIsFetchedAgainWithItsLayers` | "default" and "pool-wide off" | one run |
| `TestS928ARivalClaimReachesEveryNodeOnTheCreditPath`, the C43, C44, C46 and S8-19 twins using `poolWideOnOff` | on and off | one run (`creditRun`) |
| `rivalPastTheBudgetNodes` (S9-22, D594) | `poolWide` argument | none |
| D510, D518, BLUE-100, BLUE-101, RED-219, S9-25 and followed-batch tests | called `noPoolWide(c)` in their edit | the call is gone; the rest of the edit stays |

## Black's C50 (R90 D, R91 D)

| Item | Test |
| --- | --- |
| C50.1, RED-043 on the credit path | `p2p.TestC50BundleSettingsCannotRefuseAHeavierCreditHistory`: every bound in `nodepolicy.Bounds()` at its floor, then its ceiling, `k` 0, `chunk_size` 1 and 2^32-1, b's p2p settings from its node.json; b reaches a's heavier rival claim |
| C50.2, D186 term 3 | `p2p.TestC50HeavierWhateverTheHelloClaims`: a raw peer whose hello lists only `wire.Floors`, and one that lies (release `99.0.0-odd`, `credit-items` 999, unknown features around the floors), each sends a heavier rival claim, which b selects; no mark or flag |
| C50.3, doctor reads the disk wait | `cli.TestC50DoctorWarnsOnTheDiskWait` (doctor's chase notes split out as `chasesNotes`) |
| C50 ask 4, the step 8 double runs | folded above |

`S924_ALL=1` and `C43_BARE=100000` run in CO-09's full runs.
