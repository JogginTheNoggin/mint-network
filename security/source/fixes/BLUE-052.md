# BLUE-052: old follow entries fail closed, and retired names are named

| Field | Value |
| --- | --- |
| Fixes | RED-150 (low to medium), RED-151 (low) |
| Branch | `claude/project-thread-ggo8dt` (PR against `main`) |
| Base | `main` @ `a015f44` (Credit series round 1 Part C) |
| Code | `ea2be13` |
| Decisions | D234 |
| Review | No consensus change. No migration: old names are refused or dropped as D233 says, only failing closed and with the right message. |

## Summary

- **RED-150.** `nodepolicy.Load` refuses a follow entry holding a key this release does not know (`followUnknown`), naming the entry and the key, so `{"series": X, "mints": [3, 4]}` no longer loads as a follow of the whole series. The coordinator's note asked for the refusing fix over reading `mints` as `credits`, which would be a one-key migration against D233.
- **RED-151.** `series.RetiredKey` lists the keys the renames retired. Series and release JSON, bundle imports (`strictJSON`), the node's start warnings and `poon doctor` (`nodepolicy.Retired`) name a retired key with its new name. `ErrUnknownKey` says "from another version" instead of "from a later version".

## Consensus

None.

## Tests

- `pkg/nodepolicy/blue052_test.go`: `TestBlue052FollowWithUnknownKeyRefused`, `TestBlue052RetiredNamesNamed`
- `pkg/series/blue052_test.go`: `TestBlue052RetiredSeriesKeysNamed`
- `pkg/cli/blue052_test.go`: `TestBlue052DoctorNamesRetiredKeys`
- All four fail on the code before the fix.
- `pkg/cli/green057_test.go` now puts its second dropped key in a series entry, since a follow entry with an unknown key is refused.
