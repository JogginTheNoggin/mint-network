# Credit-series only Round 105, Part D (Black)

## Summary

This review covers Source Round 105 of "Credit-series only 2": the
lead's #1134 (D627: CO-07b's doc pass, CO-15's test waits, and the fix
for the shutdown hang Black found in R104 D). Red found nothing this
round, so there is no Part C and no Blue fix. White was not called: no
wire, stored-format, `node.json` or RPC change.

- `main` at `837e5fa`. Outside tests and docs the change is code
  comments, three unused `pkg/p2p` fields and the unused `checkRounds`,
  and `node.Close`'s order (`node.go`, `aging.go`). No file in `tx`,
  `poolhist`, `poolentry`, `creditpool`, `seriesver`, `batchver`,
  `tally`, `wire`, `vectors`, `series`, `layer` (one comment) or `hash`
  changes in code.

**Result: 4 clear, 0 blocked; Black's R104 D finding is fixed.** C51 and C52 stay met. Next condition C53 (not
used this round).

## Items

| # | Item | Verdict |
| --- | --- | --- |
| 1 | D627, the shutdown hang (Black's R104 D finding) | **Fixed.** `Close` now stops the aging timer before it takes `n.mu`, and `stopAging` runs once (`sync.Once`), so a second `Close` returns at once. The other goroutine `Close` waits for under `n.mu`, indexing, takes only `versionsMu` and engine locks, so no second deadlock of this shape is left. `TestCloseDoesNotWaitForAnAgingTickUnderTheLock` holds the node's lock until an aging tick waits on it. Mutation by Black: moving `stopAging` back under `n.mu` fails it at its 10 s bound. The test and `TestBlue094TheTimerLetsAgedPendingTransactionsGo` pass 5 runs in a row. Liveness only |
| 2 | D627, CO-07b (the doc pass) | Clear. The current docs describe the credit path as the only path, and records keep their history. `consensus-audit.md` keeps every rule row's meaning: the no-depth-limit note now names only the credit path's walk (C43, D408), since the pool-wide chase it also named is gone. In `encoding.md` the old entry form stays as a record because the vectors' two entry hashes are frozen literals of it (C52.7). The plain layer is described as the grind's form, not consensus: the leveled layer is the only layer a node takes or weighs. That matches the code |
| 3 | D627, the `pkg/p2p` fields | Clear. `noPoolWide` and `poolWideAlways` were set only by tests, and `showedPoolWide` and `checkRounds` had no readers |
| 4 | D627, CO-15 (the test waits) | Clear. The p2p tests that slept after connecting now wait until both sides cover the section (`linked`, `linkedFor`), so a push no longer races the handshake. The sleeps left check that nothing happens within a window, or space a raw peer's replies on purpose. Tests only |

## Checks

`scripts/checks.sh -skip-long` on `837e5fa`, started without `nohup`:
every step passes. That is gofmt, vet, build, cross-build, test (844 s),
gui, demo, fuzz (222 s), release build, browser and end to end. This is
the first fully green short run of milestone 2's later rounds.

GitHub Actions do not start on this account (spending limit), so local
checks are the basis.

## Holds and watch list

- C5, C7, C9, C12.3 hold for the credit path. C51 met (R103). C52 met in
  full (R104).
- Watch list unchanged: no pace may turn into an end; follows are node
  policy (G17.4), weighing is not; margin is direct conflicts only.

## Next

Next condition C53. R106: CO-13's full runs (`checks.sh` with the long
step) and Black's milestone confirmation of Credit-series only 2 (C5,
C7, C9, C12.3, C51, C52).
