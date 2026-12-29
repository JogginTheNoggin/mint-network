# ORANGE-090: the clean-up milestone measured at its end; no regression, C18.2 and adoption unchanged

| Field | Value |
| --- | --- |
| Status | Measured only; nothing prototyped. Grey decides |
| Based on | `main` @ `a2e1501` (R87 A records, #1021), against `8196c22` (#973, the clean-up start) |
| Area | the 16 packages the clean-up changed with non-test code; `pkg/p2p` (C18.2, adoption) |
| Effort | Measurements only. No code change |
| Labels | P1 note (benchmark noise). None in-round |
| Decided by | Grey |

Source Round 87, Part C: Orange's low-cadence run in the clean-up's last
round, before Black confirms the milestone, following the run plan in the
Orange handover note.

## Summary

- **No regression from the clean-up.** `scripts/bench-ab.sh` against the
  clean-up start ran 205 benchmarks in 16 packages, 4 rounds each. The
  median ratio is 0.98. Three were flagged over 1.25; at 6 rounds none of
  them repeat, and the code behind all three changed only in comments
  (see Measurements).
- **C18.2 holds and is byte for byte the same.** A chain of 1,000 with
  25 ms each way takes 2.09 to 2.11 s at 8 KiB (start 2.08 to 2.10 s) and
  1.74 s at 4 MiB (start 1.72 to 1.74 s). Both sides send exactly the same
  frames and bytes (2,263,966 at 8 KiB, 564,575 at 4 MiB). D594 (rival
  picks capped at `weighRoom`) leaves the one-peer case unchanged, as its
  record says.
- **Adoption unchanged.** `TestOrange083Adoption`: first history 5.3 to
  5.8 ms, the heavier rival selected after 5.2 to 5.6 ms, on both sides.
- **Test times.** GitHub Actions stay off for this milestone (D591), so
  there are no runner times. The lead's local times (D591, D593) stand:
  race `pkg/p2p` 480 s to 339 s after #1018.

TLDR: the clean-up made the node no slower and sent no extra bytes.
Nothing in-round. One note on benchmark noise.

## Measurements

Container: 4 vCPU, the same class as the earlier runs. One timing job at a
time. "Before" built from a worktree at `8196c22`.

### bench-ab against the clean-up start

`ROUNDS=4 scripts/bench-ab.sh 8196c22` over `bounty cli credit creditpool
engine grind layer node nodepolicy p2p poolentry poolhist rpc series sim
wire` (every package with a non-test change since `8196c22`): 205
benchmarks, median 0.98.

| Benchmark | 4 rounds | 6 rounds (recheck) |
| --- | --- | --- |
| `pkg/series` `BenchmarkVersion/batches=10000` | 1.42 | 0.92 |
| `pkg/creditpool` `BenchmarkO85Evict/max_pending=131072` | 1.37 | 0.73 |
| `pkg/creditpool` `BenchmarkO85AgeSweep/pools=1024/pending=2048/quiet-prune` | 1.25 | 0.81 |
| `pkg/creditpool` `BenchmarkO85AgeSweep/pools=1024/pending=64/quiet-prune` | (not flagged) | 1.33 |

The only clean-up changes in `pkg/creditpool` and `pkg/series` non-test
code are comments (#1005, `creditpool.go` and `batch.go`). The flagged
rows move from run to run on the same code: noise, not a regression.

### C18.2 (TestOrange079Catchup, chain of 1,000, 25 ms each way)

| Case | Start `8196c22` | End `a2e1501` | End, `O79_NOPW=1` | Bytes (all three) |
| --- | --- | --- | --- | --- |
| 8 KiB | 2.101 / 2.082 s | 2.093 / 2.111 s | 2.080 / 2.075 s | 2,263,966 |
| 4 MiB | 1.736 / 1.718 s | 1.742 / 1.737 s | 1.733 / 1.724 s | 564,575 |

Frames by type are identical between start and end (type 90 stated
items: 9,443 frames at 8 KiB, 2,255 at 4 MiB). ORANGE-089 P2 (entries sent
again at 8 KiB) is unchanged, as expected: the clean-up did not touch it.

### Adoption (TestOrange083Adoption)

| Side | First history | Heavier rival selected |
| --- | --- | --- |
| Start | 5.34 / 5.84 ms | 5.59 / 5.23 ms |
| End | 5.92 / 5.45 ms | 5.26 / 5.44 ms |

## Proposals

- **P1 (note, no backlog row).** The `pkg/creditpool` O85 benchmarks and
  `BenchmarkVersion/batches=10000` flip over 1.25 on unchanged code at 4
  to 6 rounds of 200 ms. When Grey's Part A bench-ab flags only these,
  rerun them with `BENCHTIME=1s` before calling Orange early. No code
  change.

## Tests

No test added or changed.

## Harness

`/mnt/project-files/node-testing/orange-cs-r87/` (`run.sh`, `c18.sh`;
the mount is noexec, so run with `bash`): `ab-cleanup.txt`,
`ab-recheck.txt`, `c18-*`, `o83-*`, `times`.
