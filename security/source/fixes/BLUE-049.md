# BLUE-049: the cluster runs on a test copy, stops on an interrupt and fails when it tested nothing; init -force keeps every backup

| Field | Value |
| --- | --- |
| Fixes | RED-141 (low to medium), RED-142 (low), RED-143 (low), RED-144 (low) |
| Branch | `claude/project-thread-ggo8dt` (PR against `main`) |
| Base | `main` @ `3887505` (Source Round 48 Part C) |
| Code | `8147b82` |
| Decisions | D224 |
| Review | No consensus change. |

## Summary

- **RED-141.** `testCopy`: the cluster always runs on a test-marked copy of its series (`base_id` names the original). `clusterDir` refuses a `-dir` holding `current`, `policies` or `node.json`; `setUp` leaves no cluster node current.
- **RED-142.** The cluster takes the command's context: an interrupt stops the loops and the nodes, writes the partial result with `"interrupted": true`, exits 1 and removes the temporary folder, which is named on standard error.
- **RED-143.** `"vacuous": true` and exit 1 when a pool used never moved past its root (cluster) or nothing was settled (`sim load`, `sim churn`). `conserve` fails a taken claim that never landed; the cluster waits for its ring before claiming and builds again at the end while a taken claim is not yet held.
- **RED-144.** `writeBackup`: `node.json.bak`, then `.bak.1` up to `.bak.99`, created with `O_EXCL` (0600), so a backup is never overwritten and a symlink is never followed.

## Found on the way

A transaction a node takes while it has no path to a builder is not sent again once its links come up. Before the ring wait, a short cluster run could lose a claim that way. This is relay behaviour, not consensus; left to Grey.

## Consensus

None.

## Tests

- `pkg/cli/blue049_test.go`: `TestBlue049ClusterOnTestCopy`, `TestBlue049ClusterInterrupt`, `TestBlue049VacuousRunsFail`, `TestBlue049BackupsKept` (all fail on the code before the fix)
