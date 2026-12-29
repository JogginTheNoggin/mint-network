# RED-208: holding back a bundle's releases under no_import compares every release with every local one, so the import grows quadratically

| Field | Value |
| --- | --- |
| Severity | Low. No fork, and no remote peer can trigger it: someone has to import the bundle on the node. But a bundle (up to 16 MiB, so tens of thousands of releases) imported while `batch_sources.no_import` is on takes time quadratic in releases, inside `Merge` (the RPC import and `poon policy import`) |
| Label (triage) | **Backlog** (proposed). The fix is a few lines; Grey may take it in the hardening round after step 7. Grey decides; Black may override |
| Status | open |
| Fixed by | |
| Found | Credit-series Round 61 Part B (step 7 full sweep), on `main` @ `e089704` (#752, S7-07 / D355) |
| Area | `pkg/nodepolicy/bundle.go` (`withLocalReleases`, `sameRelease`) |
| For Black | No consensus rule is touched |
| Tested | Yes. A throwaway `pkg/nodepolicy` test (not committed) |

## What is wrong

For each release in the file, `withLocalReleases` runs `slices.ContainsFunc(keep, sameRelease)`, and `sameRelease` encodes both releases each time. With F releases in the file and L held locally for the same series, that is F × L comparisons and 2 × F × L encodings. It runs before `withoutBadReleases`, so forged releases cost this too, with no signature check in front of it.

## Measured

An open chain series, the node holding L releases, and a replace import of a file with the same number of forged (wrong-signer) releases:

| Releases (L = F) | Merge, `no_import` on | Merge, `no_import` off |
| --- | --- | --- |
| 2,000 | 3.2 s | (both sizes together: 5.4 s) |
| 8,000 | 27.6 s | |

Four times the releases take about nine times as long. A real node holds one release per explicit batch, so large L needs a long-lived growing series; the file side is limited only by the 16 MiB bundle size.

## Suggested fix (Red does not implement)

- Build a set of the local releases once (their encodings, or their batch ids under the series hash) and look each file release up in it: O(F + L).
- Optionally cap the releases one series may bring in a bundle (for example at `registry.MaxReleases`, 4096), as the batch file reader does.

## Test to keep

The test above at 8,000 releases: the merge takes about the same time with `no_import` on as off.
