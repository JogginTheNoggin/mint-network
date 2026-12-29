# BLUE-056: the tally forgets what is no longer held

| Field | Value |
| --- | --- |
| Fixes | RED-159 (low, medium once step 4c wires it in) |
| Branch | `claude/project-thread-ggo8dt` (PR against `main`) |
| Base | `main` @ `838fd0f` (Credit series round 5 Part C) |
| Code | `996d52a` |
| Decisions | D246 |
| Review | No consensus change: the tally is a cache, and a layer still counts once, at its level, while its target is held. Step 4c must call `Forget` where targets stop being held (listed in D246). |

## Summary

- `Tally.Forget(level, target) int` drops a target's sum and its layers' hashes; a layer on it added again counts as new. `Targets()` counts the targets held.
- The seen set is kept per (level, target); a leveled layer's hash covers both, so dedupe is unchanged.
- `OwnPool` holds the lock once for p and its credit entries; `History` still locks per pool entry.

## Tests

- `pkg/tally/blue056_test.go`: `TestBlue056Forget` (a forgotten target counts nothing, a re-added layer counts once, other targets and levels keep theirs, 100,000 forgotten layers free their memory). Fails with `Forget` not dropping the target.
