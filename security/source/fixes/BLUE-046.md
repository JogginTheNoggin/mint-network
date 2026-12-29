# BLUE-046: A given seed needs -alg unless option 0 is Ed25519; a broken node policy is an error; a name must be one some series allows

| Field | Value |
| --- | --- |
| Fixes | RED-132 (low), RED-133 (low), RED-134 (low) |
| Branch | `claude/project-thread-ggo8dt` (PR against `main`) |
| Base | `main` @ `af7c93e` (Source Round 45 Part C) |
| Code | `6a111a4` |
| Decisions | D218 |
| With | Nothing merged. |
| Review | No consensus change. For White: a seed given with no `-alg` is refused where option 0 is not Ed25519 (nothing released). |

## Summary

- **RED-132.** `pickSeedAlg` for every seed or key the user gives; the restore notice comes before the write.
- **RED-133.** `keySeriesAll`: only a missing `node.json` is no policy; one that does not load is an error unless `-series` names the built-in default series.
- **RED-134.** `keySeriesFor`: with several series, a name is taken only if some series allows it.

## Consensus

None.

## Tests

- `pkg/cli/blue046_test.go`: `TestBlue046GivenSeedNeedsAlg`, `TestBlue046BrokenPolicyIsAnError`, `TestBlue046NameNoSeriesAllows` (all fail on the code before the fix)
