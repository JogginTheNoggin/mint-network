# RED-152: A release built on a rival batch version is an invalid-item offence, so two honest halves block each other

| Field | Value |
| --- | --- |
| Severity | Medium (honest nodes time out and then block honest nodes for a day. It needs only an issuer that signs two versions of one batch, by mistake or on purpose, in an explicit chain) |
| Status | fixed |
| Found | Credit-series Round 2 Part B, on `main` @ `d3ea39c` (D235) |
| Area | `pkg/series/batch.go` (`addRelease`, `CheckReleaseSigned`), `pkg/p2p/release.go` (`handleRelease`, `takeRelease`) |
| Fixed by | `claude/project-thread-ggo8dt` @ df3fcb3 (BLUE-053) |
| For Black | D235 and Black's C1 say "a valid rival release must never become an offence". The rival itself is handled (a repeat), but the next batch built on it is not. |

## What is wrong

In an explicit chain (fields that do not follow), the issuer in force can sign two versions of batch n, for example with different pool counts. Node A takes version X and node B takes version Y. A rival of a held batch is `ErrOtherVersion`, which `handleRelease` counts as a repeat, as D235 intends.

Batch n + 1 is different. B passes on batch n + 1, built on Y (its `previous` is Y's id) and validly signed. At A, `CheckReleaseSigned` runs `checkFields` against A's own batch n, which is X. The previous id does not match, so it returns `ErrRelease`, and `handleRelease` turns that into `invalidItem`. That is the `invalid-item` offence: severity 5 for 24 hours. With rotation allowed, Y may also name a different issuer, so the witness fails as well, with the same result.

The comment on `handleRelease` says a release that does not check "depends only on the series, so no honest node passes one on". That stopped being true once versions exist: whether n + 1 checks depends on which version of n the node holds.

`sendReleases` sends every release of an explicit chain on each connect. So B repeats the offence on every reconnect. Two offences (10) reach the time-out total, and after three time-outs the address is blocked for 24 hours. The followers split into two camps that block each other, each camp holding a different set of credits.

## How I checked it

- A throwaway series test (copy kept by Red): two `Series` take rival batch 0 versions (2 and 3 pools, both signed by the issuer), and the second builds batch 1. At the first, the rival batch 0 gives `ErrOtherVersion` (good). Batch 1 gives `series: invalid release: batch 1: previous must be the batch before it` (`ErrRelease`), and the credits differ (200 against 300).
- A throwaway p2p test: nodes a and b hold the two versions; b holds batch 1 on its version; b connects to a three times. a's log has three `p2p: warning: invalid item … passed on a release that does not check: … previous must be the batch before it`.

## Suggested fix (Blue's call)

- In `addRelease` and `CheckReleaseSigned`, when batch k = n is next but its `previous` names an id that is not the held batch n − 1, return a non-offence error (such as `ErrOtherVersion` or a new `ErrOtherChain`), not `ErrRelease`. The same applies when the witness fails only because the issuer in force differs between the held version and the release's chain. Only a release that fails on its own fields and the series is an offence.
- A cheap way to tell the cases apart: check the witness against the issuer the release's own chain implies, which is only possible once versions are kept (step 4). Until then, treat any batch at or after a point where this node has seen `ErrOtherVersion` for the series as "not this node's chain": dropped, no offence.
- Add a p2p test with two rival versions and a child, checking that no peer is flagged.

## Not tested

A chain with rotation where the versions name different issuers. That path is a code read only, and ends the same way.

## Resolution

Fixed by BLUE-053 (D236), the first suggested fix. `series.addRelease` checks the previous first for the next batch of an explicit chain: one that is not the batch held returns `ErrOtherChain`, with no other check, since its fields and issuer in force follow from the other version. `handleRelease` counts it as a repeat, as it counts another version, and `takeRelease` and the chain worker drop it. A release on the node's own chain that does not check is still an invalid item. Tests: `TestBlue053ReleaseOnRivalVersion`, `TestBlue053RivalChainNoOffence` (three connects, no offence).
