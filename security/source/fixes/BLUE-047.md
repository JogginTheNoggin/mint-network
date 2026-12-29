# BLUE-047: init -testnet leaves another node's current policy, and never replaces a real node's policy

| Field | Value |
| --- | --- |
| Fixes | RED-135 (low), RED-136 (low). RED-137 is Grey's call. |
| Branch | `claude/project-thread-ggo8dt` (PR against `main`) |
| Base | `main` @ `8c675bf` (Source Round 46 Part C), with GREEN-069 (#413) merged in |
| Code | `9a6e863` |
| Decisions | D220 |
| With | GREEN-069 (#413), carried: it changes `initCmd` too; its rule that a plain `init` never writes the test node's policy is kept. |
| Review | No consensus change. |

## Summary

- **RED-135.** An implicit `init -testnet` next to an existing current policy writes the testnet policy without making it current, and says how to run the test node.
- **RED-136.** `testnetOnto`: `-testnet -force` refuses a policy (other than `testnet`) that knows or follows another series, follows by issuer, or does not load.

## Consensus

None.

## Tests

- `pkg/cli/blue047_test.go`: `TestBlue047TestnetKeepsCurrent`, `TestBlue047TestnetForceKeepsRealPolicy` (both fail on the code before the fix)
