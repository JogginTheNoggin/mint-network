# Credit-series only Round 98, Part D (Black)

## Summary

This review covers Source Round 98 of "Credit-series only 2": the lead's
#1091 (D613: CO-04 with CO-14, S1, S2 and S20), Red's #1092 (RED-231)
and Blue's fix for it (#1094, BLUE-109, D614, head `c2a668c`). White reviews beside Black (the `/v1`
shape and node.json `until_from` changed).

- `main` at `96fb483`. The change touches no consensus package: in
  `pkg/` it changes only `cli`, `rpc`, `grind/jobs.go`, `node/import.go`,
  `nodepolicy` and `watch/export.go`, outside tests. The local ways to
  build, work, submit, export and import pool-wide items go; none of
  those items has travelled between nodes since CO-02 (D599).

**Result: 6 clear, 0 blocked.** C51 stays open on CO-10. C52's terms carry to
CO-12b to CO-12e. Next condition C53 (not used this round).

## Items

| # | Item | Verdict |
| --- | --- | --- |
| 1 | D613, CO-04 and CO-14 (#1091) | Clear. `-pool-wide` on build, claim and work, build's `-parent`, work's `-entry`, `pool_wide` on `/v1/build` and `/v1/work`, `poon submit entry|layer` and `POST /v1/entry|layer` go as plain unknowns (Red checked them on a live node). `poon claim -parent` stays on the credit path (S9-28). The moved and dropped tests are listed with old and new checks; none of the C5, C7, C9, C12.3 or P0 tests is among them. The `buildPW`/`workPW` test helpers call the node directly until CO-12c removes the pool-wide intake: test-only |
| 2 | D613's grind runner and `until_from` | Clear. The runner's payment, pool-wide build, work and `fromOf` go; a job's target runs on the credit path (pending, or a leveled layer). `until_from` in node.json is an unknown key and its job is listed as refused, kept as written (W-64, D184): node policy, no verdict reads it. D603 stands: no payment measure on the credit path |
| 3 | D613's S1, history export and import | Clear. D609's exception ends: `poon history export|import`, its two routes, `watch.Export` and `node.ImportItems` go with the pool-wide history file. No unchecked import is left: `node.ImportItems` had no other caller, and no other import path changed |
| 4 | D613's S2 and S20 | Clear. The true-only `-credit-path` and `-bytes` go; build and work replies carry no entry or layer hex. Display and flags only |
| 5 | RED-231 (#1092) | Clear: findings only. **Red's C49 question: `wire.EntryItem` is not a form C49 keeps.** C49 (D598) keeps only types 14 (`TypeRelease`) and 19 (`TypeAnswerRelease`) as 84's in-memory release forms. `EntryItem` wraps a pool-wide `entry.Entry` with its layers' nonces; on `96fb483` nothing outside `pkg/wire` calls it, and no test or vector uses it. It may go now (CO-12e still has to stop `wire` importing `pkg/entry`) |
| 6 | BLUE-109 (#1094, D614; code `bb52d9a`, records `c2a668c`) | Clear, on the terms Black sent before the push. `device`, `threads` and `for` on `POST /v1/build` are plain unknown fields; `poon build` drops `-for` and refuses `-device` and `-threads` without `-work`, and with `-work` they reach `WorkLeveled` unchanged, so a credit-path build makes the same item and the same work. `wire.EntryItem` and its codec go and `messages.go` stops importing `pkg/entry` (CO-12e's wire part, done early); no type number or kept codec changes, `pkg/vectors` (`TestByteFormDigest`) and `pkg/wire` pass on `bb52d9a`, and no fuzz target used it. `cli.poolArgs` and `rpc.PoolRef.key` go. Mutation reproduced by Black: `GrindOptions` put back in `BuildRequest` fails `TestBlue109` (9 lines), restored passes |

## Checks

`scripts/checks.sh -skip-long` (D600) on a fresh worktree of `96fb483`, started with `setsid`, 4 cores, 09:53 to 10:11 UTC: gofmt, vet, build, cross-build ok; test ok 491 s; gui ok; demo ok; fuzz ok 240 s; release build ok; browser ok; end to end ok 244 s (`gui watch e2e: ok`). "checks.sh: every step passed".

## Holds and watch list

- C5, C7, C9, C12.3 hold for the credit path (no test of theirs moved).
  C51 open on CO-10. C52.1 to C52.8 wait on their parts.
- Red's note: bounty `-entry` (kind 1) is now untested and unreachable
  until CO-05b removes it in R99. Kind 1 has not travelled since D608.
- Watch list unchanged: no pace may turn into an end; follows are node
  policy (G17.4), weighing is not; margin is direct conflicts only.

## Next

Next condition C53. R99 A: CO-05b (bounty kind 1, `KindLayer`, level
`pool-wide`, RPC `entry`); White reads the offer bytes.
