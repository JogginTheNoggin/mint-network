# Credit-series only Round 104, Part D (Black)

## Summary

This review covers Source Round 104 of "Credit-series only 2": the
lead's #1129 (D625, CO-12e: `pkg/history`, `pkg/entry`, `pkg/chase` and
the pool-wide mempool go; conditions C52.7 and C52.8), Red's RED-237 and
Blue's fix for it (#1131, BLUE-115, D626). White reads `GET /v1/chases` and the sim
reports beside Black.

- `main` at `87f7db1`. `pkg/history`, `pkg/entry` and `pkg/chase` go
  whole. In the packages the credit path reads, `layer` loses its unused
  byte codec and `GrindSearchChunk`, `weight` loses `OfHashes`,
  `mempool` keeps only the set per credit, and `credit`, `creditchain`
  and `creditpool` change only in comments. No file in `tx`, `poolhist`,
  `poolentry`, `seriesver`, `batchver`, `tally`, `series` or `hash`
  changes, `wire` changes only in tests, and `testdata/` is untouched.

**Result: 6 clear, 1 finding for R105 A (a shutdown deadlock, not consensus), 0 blocked. C52.7 and C52.8 are met, so C52 is met in full.**
C51 stays met. Next condition C53 (not used this round).

## Items

| # | Item | Verdict |
| --- | --- | --- |
| 1 | C52.7, the vectors | **Met.** `testdata/vectors.json`, `entries.json` and `batches.json` are unchanged, and so are `formDigest` and `TestByteFormDigest`. As Black asked before Part A, only `entry_1_hash` and `entry_2_hash` are frozen literals: they are the pool-wide entry form, which no path builds. `layer_nonce`, `layer_hash` and `layer_strength` are still computed by the live `layer.Grind(s.Hash(), h1, 0, 4000)`. Mutation by Black: changing what `Layer.Hash` hashes fails `TestGolden`, so the layer hash and strength rule are still guarded |
| 2 | C52.8, S14 and the rest of `pkg/credit` | **Met.** `pkg/credit`'s comments stop naming pool-wide entries. The credit entry's transaction count stays uncapped (D117), and no count or size cap is added. S16 and S18 were local and closed in CO-12c and CO-12d |
| 3 | D625, the removed packages and codecs | Clear. Nothing outside their own tests reached `pkg/history`, `pkg/entry`, `pkg/chase`, the pool-wide `mempool.Pool`, `layer.Encode`/`Decode` (the credit path sends layers as `layer.Leveled`, whose codec is unchanged and covered by `entries.json`) or `weight.OfHashes`. The build proves it. `Layer`, `H(entry ∥ nonce)` and `Strength` stay. The set per credit runs the full `tx.Check` as before. The item chase (`itemchase.go`), which is the credit path's way to find a heavier history, stays; only the pool-wide chase queue goes. `GET /v1/chases` loses `groups`, which has been empty since CO-02 |
| 4 | D625, ties in `sim load` and `churn` | Clear (sim reports only). A pool whose nodes select different tips of exactly the same weight counts as `tied`, not as a disagreement. `partition` stays strict, so a tie still fails C51. `TestSimLoadCountsATieApart` pins the case White found. Suggestion (not blocking): `PoolTied` compares only the selected tips' weights, so a node that never received the other tip would also count as tied. Requiring every node to hold each differing tip, as a rival of the same weight, would keep a propagation gap visible as `agree: false` |
| 5 | A shutdown deadlock from D621 (not consensus; for R105 A) | `node.Close` takes `n.mu` (`node.go:575`), then `stopAging` waits for the aging goroutine. If an aging tick is running, `pruneAged` calls `emitDropped` (added in D621, CO-12d), which takes `n.mu` (`poolevents.go:141`). Each waits on the other, so `Close` never returns and the node's logs are not closed. Black's checks run hit it: `TestBlue094TheTimerLetsAgedPendingTransactionsGo` hung and `pkg/node` timed out after 20 minutes. A rerun of `pkg/node` passes in 3 s, so it depends on timing. This is liveness, not consensus: no verdict, weight or selection changes, and a restart recovers the credit state. **Correction to R102 D:** Black's item 3 there cleared the dropped queue without seeing this lock order. Sent to the Grey lead for a fix: stop aging before taking `n.mu` in `Close`, or keep `emitDropped` off `n.mu` on the aging path |
| 6 | RED-237 | Clear: findings only (the grind device's automatic choice, the bench path) |
| 7 | BLUE-115 (#1131, D626, head `30b2e29`) | Clear. Only the node's own grind jobs change: which device the automatic choice picks, their thread count, and the path the bench measures. A device whose hasher runs on the host (`Grinder.HostNew`, set by OpenCL) now ranks below the CPU's fast grinder, and a GPU plan runs its hasher on the CPU's cores. `RunBench` measures the plan's real hasher. `Layer.Hash`, `Strength` and every verdict, weight, selection, byte form and policy limit are unchanged. The `poolentry` change is a comment only. gofmt and vet are clean, and `grind` and `poolentry` pass on the head. Mutation by Black: with the `HostNew` rank rule disabled, `TestBlue115AutoPicksWhatTheEngineRuns` fails |

## Checks

`scripts/checks.sh -skip-long` on `87f7db1`. The container restarted during the first run, so this is a second run, started without `nohup`.

- gofmt, vet, build, cross-build, gui, demo, fuzz (230 s), release build, browser and end to end pass.
- The test step failed only in `pkg/node`: the hang in item 5. Every other package passed, and `pkg/node` passes alone on a rerun.
- `pkg/vectors` passes (`TestGolden`, `TestByteFormDigest`, `TestGoldenEntries`, `TestGoldenBatches`). On #1131's head, `grind` and `poolentry` pass.

GitHub Actions do not start on this account (spending limit), so local checks are the basis.

## Holds and watch list

- C5, C7, C9, C12.3 hold for the credit path. C51 met (R103). C52 met in
  full (C52.1 to C52.8).
- Watch list unchanged: no pace may turn into an end; follows are node
  policy (G17.4), weighing is not; margin is direct conflicts only.

## Next

Next condition C53. R105 A: CO-07b and CO-15. R106: CO-13's full runs
and Black's milestone confirmation (C5, C7, C9, C12.3, C51, C52).
