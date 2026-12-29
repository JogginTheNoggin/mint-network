# BLUE-104: a grind job with a tx:TID target, or a hash with no level, is refused

| Field | Value |
| --- | --- |
| Fixes | RED-226 |
| Branch | `claude/project-thread-cvebc8` (PR against `main`) |
| Base | `main` @ `1f8fa54` (Source round 91 Part A, D602) |
| Code | `a359e01` |
| Decisions | D603 |
| Review | Node behaviour only. Black R91 D terms: (1) refuse rather than invent a credit-path payment measure; (2) leveled jobs are unchanged; (3) the guides stop promising a safe weight; (4) tests for RPC, node.json and tip/pending. White (RED-226 conditions, #1052): a node.json job is refused per job and kept, and the node still starts. No wire or consensus change. |

## Summary

- **`grind.Check`** refuses `tx:TID` (`ErrNoLevelTx`) and a hash with no level (`ErrNoLevelHash`). Both errors say the target ground on the pool-wide path, which peers no longer take. `POST /v1/grind`, `poon grind start` and `poon grind run` get a 400.
- **node.json jobs** (`nodepolicy.GrindJob.UnmarshalJSON`): such a job is refused, that job only, with the reason "no level for target T". `RefusedNote` adds "(the pool-wide path it ground on is gone; give a level and pool_id)" rather than "(a newer poon?)". The node starts, the job is kept byte for byte on save, and the other jobs run. A malformed `tx:` (a bad TID, or no `until_from`) is now refused per job too, where before it refused the whole file.
- **Bundles** refuse such a job with the same note, not `NewerKeyHint`.
- **Docs:** `poon grind` help, the headless guides (send, receive, claim a credit, grind, settings reference), the GUI grind guide, and the module pages for grind, nodepolicy and rpc. None of them points at `tx:TID -until-from W` any more, and they say that no job measures a payment as safe.
- **Doctor (W-76, White's note):** the refused-jobs warning no longer says "a key or level this release does not know" or "run the newer poon that wrote them". Each job's own reason says why it was refused, and the fix is "remove them with poon grind schedule, or run the release that wrote them" (`f31b4b4`).
- **Not in this fix:** the GUI Work view's text (`gui/web/static/views/work.js`, lines 32, 38, 231 to 235) is the GUI team's (CO-08). The now-unreachable runner paths go with CO-04.

## Tests

- `grind.TestBlue104NoLevelTargetsRefused`: four specs (tx of a held payment, tx not held, hash, hash with `until_from`) are refused and start nothing. tip and pending still start.
- `rpc.TestBlue104GrindRefusesNoLevelTargets`: `POST /v1/grind` answers 400 with the pool-wide note and starts nothing. tip starts.
- `nodepolicy.TestBlue104NoLevelJobsRefusedTheRestLoad`: five node.json forms are refused per job, while a pending job and a leveled hash job load beside them. The refused job survives a save, and a bundle refuses it.

Test inventory:

| Test | Change |
| --- | --- |
| `grind.TestTxTarget` | replaced by `TestBlue104NoLevelTargetsRefused` (the tx job is gone) |
| `grind.TestCheck` | hash and `tx:` now expected refused; a leveled hash checked as valid |
| `grind.TestJobs` | the pool-wide entry job part removed; the waiting job is a leveled one; done count 2 to 1 |
| `grind` limit and schedule tests (`TestJobLimits`, `TestJobLimitUnderConcurrency`, `TestScheduleIsSerialised`, `TestScheduleAppliesTheDifference`, `TestFullScheduleLeavesRoom`) | their hash jobs carry a level (`lvSeries`, `lvPool`); what they count is unchanged |
| `nodepolicy.TestW73LaterTargetAndHoursRefuseTheJob` | the two `tx:` whole-file cases moved to the per-job test |
