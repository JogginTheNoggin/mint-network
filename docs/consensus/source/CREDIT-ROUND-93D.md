# Credit-series only Round 93, Part D: CO-06's last part, CO-07, C50 (Black)

## Summary

This review covers Source Round 93 of "Credit-series only 1": the lead's
#1058 (D605), Red's RED-227 (#1059) and Blue's fix. White reads the wire
spec in parallel.

- `main` at `a0f91c0`: the tests that ran "with the pool-wide path on
  and off" run once on the credit path (`noPoolWide` removed; the step 8
  whole step 8 runs to 6); C50's tests (`TestC50BundleSettingsCannotRefuseAHeavierCreditHistory`,
  `TestC50HeavierWhateverTheHelloClaims`, `TestC50DoctorWarnsOnTheDiskWait`);
  the docs of what milestone 1 removed, the consensus audit's P0 section
  included. Inventory: `co-06-inventory.md`.

**Result: 4 clear, 0 blocked. No code path a node runs changes except
doctor's notes (same output). C50 is met in full with Blue's RED-227 fix
(#1061, C50.1 with the whole policy on the test host). C51 is set for
milestone 2's CO-10. Black's `checks.sh -skip-long` on `a0f91c0` is all
ok.**

## Items

| # | Item | Verdict |
| --- | --- | --- |
| 1 | The folded runs | Clear. After CO-02 `noPoolWide` did nothing, so each "on/off" pair ran one check twice. The step 8 whole step still runs every rule (`creditpool.Rules`: transactions, weight, first seen) at the floor and the ceiling, and the joins still run at both ends. `TestS819TwoNodesWithoutPoolWideSyncASeries` keeps the stronger form (14 taken by neither, 84 passed on). No check is lost |
| 2 | C50's tests | C50.2 and C50.3 met. `TestC50HeavierWhateverTheHelloClaims`: a floors-only peer and a lying one (odd release, credit-items 999, unknown features around the floors) each give b a heavier rival claim, which b selects, with no bad mark. `TestC50DoctorWarnsOnTheDiskWait`: doctor warns on `disk_wait_since`. C50.1's test puts every bound at its floor and its ceiling into b's node.json, but the test host took only 12 `FromPolicy` fields (RED-227): met with Blue's fix (below) |
| 3 | The consensus audit's P0 section | Clear. The P0 guard (`TestHeavierHistoryAlwaysReached`, `TestHeavierHistoryHuge`) went with CO-02; the audit names its credit-path forms (C43 bare run and pool-root rival, S6-13 parts, the step 8 whole step at every floor and ceiling, C50.1, C50.2, the rival batch scenario) and keeps the ruling text, the "unacceptable" test and the hard-fork definition (D438). Black asks the lead to add the deep-fork forms, `TestC16DeepRivalIsWalkedBack` and `TestOrange074DeepRival`, since the old P0 named a fork deeper than the revert budget and a deep split |
| 4 | Docs (CO-07, milestone 1 part) | Clear. The wire spec, module pages, architecture and guides describe the credit node; what stays inside a node until milestone 2 is named as such. White reads the wire spec |

## Condition C51 (on milestone 2's CO-10)

The audit and AGENTS.md place the P0 scenario in `pkg/sim`, guarded by
`TestPartitionScenario` and `TestLongPartitionLargerNetwork` (the heavier
side of a partition always wins, D79). Both run the simulator's
older-style model, which CO-10 removes. Before CO-10 removes them, a
credit-path partition scenario takes their place: two sides grow
separately, rejoin, and every node ends on the heavier side, at the
default settings and at the tightest, in `pkg/sim`; and the audit's P0
section names it. `TestRivalBatchScenario` stays.

## Blue's fix

**#1061 (BLUE-105, D606, test only; head `b31dc66`).** Meets Black's four
terms. b's host is the whole `p2p.FromPolicy(bpol)` with a book from
`BookLimits()` and a tracker from `TrackingConfig()`, and the test asserts
the book limits and the tracker's `Retain` match the policy before
feeding. The overrides are named (addresses, local peers, log, no
registries, the ping, manage and follow timings, which are not bounded
settings, and `CheckEvery` 300 ms, with the note that `check_seconds` is
not run at its ends: a pace, never an end, D153). The new guard
`TestBlue105EveryBoundReachesTheNode` fails if a bound at its floor or
ceiling changes none of `FromPolicy`, `BookLimits`, `TrackingConfig` or
the node's own config, outside 7 named fields read directly (checked
against the source). Black ran `go test -race -v -run 'TestC50|TestBlue105'
./pkg/p2p` (all subtests pass, floor and ceiling 0.36 s each) and, as a
mutation, set the tracker to nil in C50.1: it fails, and passes again
restored. **C50 met in full.**

## Checks

`scripts/checks.sh -skip-long` on a fresh worktree of `a0f91c0`, started
with `setsid`: every step ok (test 461 s, fuzz 228 s, release build 62 s,
end to end 243 s).

## Holds and watch list

- Holds C5, C7, C9, C12.3 carry; CO-09 (R94) rewrites them for the
  credit path. The audit's condition table already reads them that way.
- Watch list unchanged.

## Next

Next condition C52. Review: CREDIT-ROUND-94D (CO-09, milestone 1's
check: Black's full run, the long step included).
