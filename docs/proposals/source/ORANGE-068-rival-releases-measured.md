# ORANGE-068: Step 4d-3b-1 measured; each new rival rewrote versions.json in full, so a burst of rivals was quadratic (fixed here)

| Field | Value |
| --- | --- |
| Status | proposed |
| Based on | `main` @ `3b09c3a` (#531 review merge, D264 and D265; #532 step 4d-3b-1, D266 and D267), against `81b9935` (before Round 12 Part A) |
| Area | `pkg/node` |
| Effort | one small fix prototyped on this branch, with benchmarks and a test; two notes for step 4d-3b-2 |
| Decided by | Grey |

Credit-series Round 12, Part B. Grey's Part A merged the review round
(#531): BLUE-062, RED-166 to RED-168 and ORANGE-067 P1 (D264, D265). It
also merged step 4d-3b-1 (#532, D266): the engine keeps one `Holder` per
explicit series, and a rival release from the RPC or a peer is checked
against its own chain, held, passed on, sent on connect and kept in
`versions.json`, which a start checks again in full. D267 fixes a p2p
chase race: a chase that switched offers a sender's stated weight again,
and a fetched layer that moves no tip is announced by a notice.

The UNREVIEWED rows for #532 ask Orange what `TakeRival` costs, since it
writes versions.json for each new rival, what `syncVersions` costs per
release, and how many notices a long chase sends. All three are below,
with the checks of [orange-to-check.md](../credit-series/orange-to-check.md)
(O3.4, O4.1, O14.1).

## Summary

- **A burst of rivals was quadratic.** `TakeRival` called `SaveVersions`
  for each new rival, which read and parsed the whole versions.json,
  encoded every rival the series holds, indented it, and wrote it with an
  fsync. A node taking a rival chain of 1,000 releases, as a peer sends on
  connect or a chase brings, spent 11 ms a rival, 11 s in all, and
  allocated 7.9 GB; 96% of it in versions.json. At 100 rivals it was
  2.7 ms a rival.
- **The prototype writes once a second.** `TakeRival` marks the series,
  and a timer writes versions.json `VersionsWriteDelay` (1 s) after the
  first mark, for every series marked since; `Close` writes what is left.
  The same 1,000 rivals take 0.41 ms each (0.18 ms at 10 and 0.20 ms at
  100), an 89 to 96% cut, with 0.37 GB allocated.
  - A rival lost on a crash within that second is only not held. It is
    taken again when a peer passes it on, and every peer sends its rivals
    on connect (D266). Nothing is refused or misjudged in between.
  - A new test checks that nothing is written before the delay, that
    `Close` writes every rival, that a start takes them all in again, and
    that a write due while the node runs holds every rival taken. It
    fails on main (written at once) and without the write on `Close`.
- **`syncVersions` copied the running chain on every rival.** It called
  `Series.Releases()`, a copy of the whole chain (1,001 releases here),
  before finding that the versions were up to date. The prototype checks
  the newest batch id first and returns; the chain is walked only after
  the running chain took a release. This was about 10% of what was left
  after the write.
- **What remains grows with the rival chain's depth.** Each rival built on
  a rival copies its parent's chain once in `Series.Extend` (ORANGE-067's
  remainder), about 365 KB a rival at depth 1,000. Taking in 1,000 rivals
  on start costs 0.24 to 0.29 s against 0.10 to 0.13 s with none, and
  allocates 390 MB for the same reason. See P2.
- **The new layer notices are few.** In three churn clusters a build that
  counts them sent 1,593 to 1,812 a run over 6 nodes, of which about half
  reached no peer (the only peer was the sender); 528 to 914 messages in
  all. No peer was closed for a full queue. See P3.
- **Nothing else moved because of Part A.** The benchmarks that read apart
  beyond their spread between the base and main are grinders and builders
  (faster on main) and one book benchmark that the prototype, with the
  same code, reads back at the base.
- **The network did not get slower.** All cluster runs agreed, and the
  64-node simulation took 20.7 to 21.1 s on both sides, with the same
  payments and waits.

## Measurements

Machine: 4 vCPU Intel Xeon at 2.10 GHz (SHA-NI, AVX-512), Go 1.27.4.
The base was built in a worktree at `81b9935`. The runs alternated base,
main and the prototype, 3 runs each, and medians are given.

### Rival releases at the node (O3.4, O4.1)

Step 4d-3b-1 added no benchmarks, so this branch adds them in
`pkg/node/versions_bench_test.go`. A node runs an explicit chain of 1,001
batches of the open-chain example series. `TakeRival` is timed through
`AddRelease` for each release of a rival chain of m releases that forks
at batch 0 (each batch holds two pools where the running one holds one),
on a new node each time. `OpenWithRivals` times `Open` and `Close` of a
node whose versions.json keeps such a chain.

| Benchmark | Main | Prototype |
| --- | ---: | ---: |
| TakeRival, 10 rivals, per rival | 1.70 ms | 0.18 ms |
| TakeRival, 100 rivals, per rival | 2.70 ms (1.0 MB) | 0.20 ms (53 KB) |
| TakeRival, 1,000 rivals, per rival | 11.1 ms (7.9 MB) | 0.41 ms (365 KB) |
| OpenWithRivals, none | 120 ms | 116 ms |
| OpenWithRivals, 100 | 131 ms | 150 ms |
| OpenWithRivals, 1,000 | 244 ms (390 MB) | 292 ms (390 MB) |

- **Where main's time goes.** In a profile of TakeRival at 1,000 rivals,
  `SaveVersions` is 96% of `TakeRival`: `json.Unmarshal` of the file
  (each release's `UnmarshalJSON`), `MarshalIndent` of every rival, and
  the fsync. Each new rival pays for all the rivals before it.
- **The prototype.** What is left per rival is the release's signature
  check (about a third), `Extend`'s copy of the parent's chain, and the
  version's own `creditpool` and `batchver` entry. The one write at the
  end, which the benchmark leaves out with `Close`, costs one encode of
  every rival.
- **Start.** Both sides run the same `loadVersions`, which checks each
  kept rival in full (D266): about 0.13 to 0.17 ms a rival. Three more
  runs of the 1,000-rival case read 244 to 268 ms on main and 266 to
  294 ms on the prototype, within each other's spread.

### Benchmarks across the board (O14.1)

All benchmarks, 3 interleaved runs on each side. Between the base and
main, beyond their spread: AddFullBookLearned +20% (the prototype, with
the same code, reads it back at the base), and grinders with SHA3-256,
BuildTry and Version at 10,000 batches 14 to 25% faster. Part A changes
none of the code these call. Between main and the prototype, only
TakeRival moved because of the change; PoolEntryBuild read 15% apart in
code that is the same on both sides.

### Churn clusters, notices and the simulation (O8.2)

`poon sim cluster -series default -min-entry-strength 12
-min-layer-strength 16 -nodes 6 -kill-every 3s -down 5s -for 120s
-settle 8m`, seeds 1 to 5, alternating, each run limited to 15 minutes.
"Main, counting" is main with one log line where `onKept` sends the D267
notice for a fetched layer, giving the number of peers it went to; it was
run on seeds 1 to 3 only.

| Build | Agreed after (s), sorted | Paced chases | Timed-out chases |
| --- | --- | ---: | ---: |
| Base `81b9935` | 2, 21, 62, 90, 122 | 0 | 6 |
| Main `3b09c3a` | 17, 18, 34, 35, 62 | 1 | 9 |
| Main, counting (seeds 1 to 3) | 2, 26, 30 | 0 | 3 |

Every run agreed and none hung. The timed-out chases stay in the range of
the last rounds (6 to 11 for 6 seeds), all stalled chases of pool 0.

| Seed | Layer notices | To no peer | To 1 / 2 / 3 peers | Messages |
| --- | ---: | ---: | --- | ---: |
| 1 | 1,593 | 833 | 657 / 52 / 51 | 914 |
| 2 | 1,812 | 1,290 | 517 / 4 / 1 | 528 |
| 3 | 1,702 | 920 | 739 / 39 / 4 | 829 |

A notice is sent once for each fetched layer that moves no tip, to each
peer of the pool but the one it came from, so a chase of L layers to a
node with k peers on the pool sends at most L × (k − 1) notices of 32
bytes plus the header, beside the L layers it fetched. No peer was closed
for a full send queue (4,096) in any run.

`poon sim load -series default -min-entry-strength 12
-min-layer-strength 16 -nodes 64 -builders 16 -runs 3`:

took 21.1 and 20.9 s on the base, and 20.8 and 20.7 s on main. Every
run agreed and conserved. Both sides sent and settled the same payments
(197/195, 196/195 and 199/196), with mean waits of 0.49 to 0.55 s.

## Proposals

### P1. Write versions.json on a timer, not per rival (prototyped here)

- `TakeRival` no longer writes. It marks the series (`versionsChanged`),
  and the first mark starts a timer; `writeVersions` writes every series
  marked since, after `VersionsWriteDelay` (1 s), under `versionsMu`.
- `Close` stops the timer and writes what is marked (`closeVersions`);
  marks after that write nothing.
- `SaveVersions` keeps its behaviour for any caller.
- `syncVersions` returns at once when the batch versions hold the running
  chain's newest batch, without copying the chain.

The file and what a start takes in are as before. The only change seen
from outside is that a rival taken within a second of a crash may not be
in versions.json; it is held again when a peer passes it on, as every
peer does on connect. This follows RED-154, where node.json is written
once for any number of releases taken. `TestOrange068RivalsWrittenOnce`
covers it, and passes with `-race`. Not consensus.

### P2. Share a rival chain's batches with its parent (not built)

A rival built on a rival copies its parent's chain in `Series.Extend`,
so a rival chain of depth d costs d²/2 copied releases to take in, on the
peer path and on every start (390 MB at depth 1,000). Letting the first
child append into its parent's backing arrays when the parent is the end
of its own chain, as ORANGE-067 described, would make it linear. It
needs care in `pkg/series` that the parent's view never sees the child's
batches. Worth doing if 4d-3b-2 shows deep rival chains in practice.
Not consensus.

### P3. For step 4d-3b-2: coalesce the layer notices of one fetched page (small, not built)

The D267 notice is sent per fetched layer. A peer only needs the latest:
the notice carries the node's stated weight, which covers every layer
before it. Sending one notice per entry at the end of a fetched page
would cut them by up to the page size on a long chase. They are cheap
today, so this matters only if 4d-3b-2 feeds more chases. Not consensus.

## Tests

`go vet ./pkg/...` is clean, and `go test -short` passes for `node`,
`p2p`, `series`, `seriesver`, `batchver`, `creditpool`, `engine`, `rpc`,
`sim` and `cli`. `go test -race -run 'Orange068|RivalReleases'
./pkg/node/` passes 3 times.

## Harness

`/mnt/project-files/node-testing/orange-cs-r12/` holds the run scripts,
cluster summaries (with the notice counts), simulation outputs and the
benchmark outputs (base, main and prototype).
