# BLUE-048: init -force keeps a copy and never replaces the real node's policy by accident; -testnet takes only test series

| Field | Value |
| --- | --- |
| Fixes | RED-138 (low), RED-139 (low), RED-140 (low) |
| Branch | `claude/project-thread-ggo8dt` (PR against `main`) |
| Base | `main` @ `b8dc351` (Source Round 47 Part C), with GREEN-070 (#417) merged in |
| Code | `c4527d0` |
| Decisions | D222 |
| With | GREEN-070 (#417), carried: it changes `initCmd` too. |
| Review | No consensus change. |

## Summary

- **RED-138.** Plain `init -force` with the `testnet` policy current is refused; a plain `init` there says it wrote `default`.
- **RED-139.** `keepOld`: every `init -force` keeps `node.json.bak` and names what it replaced; `testnetOnto` refuses accepted issuers.
- **RED-140.** `-testnet` refuses non-test `-series` files and `-example`; `testnetOnto` runs for the `testnet` policy too.

## Consensus

None.

## Tests

- `pkg/cli/blue048_test.go`: `TestBlue048PlainForceWithTestnetCurrent`, `TestBlue048ForceKeepsACopy`, `TestBlue048TestnetTakesTestSeriesOnly` (all fail on the code before the fix)
