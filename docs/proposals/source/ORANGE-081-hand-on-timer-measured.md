# ORANGE-081: Step 6j measured; failover is quicker, but each tick of the hand-on timer walked every held-back ask down its whole walk, and with little room a late host fetches the chain 2 to 3 times (both fixed here)

| Field | Value |
| --- | --- |
| Status | P1 replaced by BLUE-076's per-tick memo (D295); P2 merged (R26); P3 kept as a note; P4: bound 2 MB under `-race` only |
| Based on | `main` @ `d4df221` (#609 round 24 fixes, with ORANGE-080 P1 and BLUE-075; #610 step 6j, D294), against `f3b6ca7` (the main of Round 24 Part B) and `7ee640a` (main before step 6j) |
| Area | `pkg/p2p` |
| Effort | two fixes prototyped on this branch, with two tests and a benchmark; two notes for Grey |
| Decided by | Grey |

Credit-series Round 25, Part B. Grey's Part A merged #609 (the round 24
fixes: ORANGE-080 P1, the hedge, and BLUE-075, an entry ask held only
while its peer walks the chain below it, D293) and #610, step 6j (D294,
ORANGE-080 P2):

- Asks held back for another peer are looked at every `handOnEvery`
  (125 ms) by `handOnDue`, not on the 1 s ask timer, while
  `Host.deferredN` says any are held back.
- `linkBelow` links an ask only to an ask sent to the same peer, so a
  walk still streaming is not handed on.

## Summary

- **Failover is quicker with 3 peers.** A walking peer that freezes is
  left after 2.33 to 2.34 s, not 2.96 s; one slowed to 250 ms each way
  after 2.21 to 2.59 s, not 2.95 to 2.96 s. A cut one, 1.98 to 2.00 s,
  as before. With nothing wrong the chain is fetched once, 0.80 MB, not
  0.92 MB. On the main of Round 24 Part B, which had none of ORANGE-080,
  the slowed case took 13.6 s and the frozen one 7.0 s.
- **Two failover cases are a little worse.** With 2 peers, the slowed
  case takes 2.53 to 2.54 s, against 2.04 s before step 6j. And the cut
  case fetches 1.31 to 1.51 MB, against 1.17 to 1.23 MB. See P3.
- **With little wait room and 3 peers, the chain is fetched 2 to 3
  times again.** Since the round 24 merge, a late host with 64 KiB of
  wait bytes fetches a chain of 1,000 as 2.6 to 3.4 MB, not 1.44 MB as
  on the base, and with 8 KiB 4.2 to 5.8 MB. Its own bounds pause the
  walk (C18.2); the asks it makes again are not linked below the held
  ask (D293), so a pause longer than the hedge (ORANGE-080, 250 ms
  here) hands the walk on, and the next peer meets the same bounds.
  BLUE-075 alone and ORANGE-080 alone each fetched 1.44 MB; it is the
  two together. **P2, prototyped:** an ask whose entry the peer sent
  holds for `askHandoff` from when that peer's held-up walk last went
  on. Then 1.44 MB in 1.98 s, as on the base, and 2.08 MB at 8 KiB.
- **Each tick walked every held-back ask down its whole walk.**
  `coveredBy` follows an ask down the walk below it (D293), one map
  lookup per ask of the walk, under `askMu`, for every peer that holds
  it back. The timer now does this 8 times a second while anything is
  held back. With 64 peers holding back the top of a walk 4,096 asks
  deep, one tick took 16.8 ms; with 64 such walks 256 deep, 94 ms, so
  75% of a core while the walks last, with `askMu`, which every item
  and answer takes, held 1.5 ms at a time. **P1, prototyped:** the
  latest send time down the walk from each ask looked at is kept until
  the asks next change, so a tick walks each chain once. Those two
  cases take 0.25 ms and 2.1 ms, and no case is slower. The decisions
  are the same: run against the old walk on every call through the
  step 6i, 6j, BLUE-075 and ORANGE-080 tests, they never differed.
- **My ORANGE-080 test of the slowed peer fails under `-race` on main
  about 1 run in 5.** `TestALateHostLeavesASlowPeerForAQuickerOne`
  fetched 1.78 MB where it allows 1.6 MB; it took the chain in time.
  See P4.
- **Nothing else moved because of Part A.** 22 benchmarks were 10 to
  26% slower than the base and 12 faster, all outside `pkg/p2p`, which
  is all Part A changed. See the benchmarks below.
- **The network did not get slower.** See the clusters and the
  simulation below.

## Measurements

Machine: 4 vCPU Intel Xeon at 2.10 GHz (SHA-NI, AVX-512), Go 1.27.4.
The base was built in a worktree at `f3b6ca7`, main before step 6j at
`7ee640a`. 3 runs each for the failover, catch-up, fan and line runs, 2
for every package. Ranges are given.

### Failover (`TestOrange080Failover`, `ORANGE080=1`)

The harness of ORANGE-080: three hosts in a line hold a chain of 1,000
pool entries, and a late host connects to all three, each through a
proxy that delays each byte 25 ms each way. One more pool entry is
pushed into the first; 300 ms later the link the late host walks the
chain with is left alone, slowed to 250 ms each way, frozen, or cut.

| Walking peer | Base `f3b6ca7` | Before step 6j `7ee640a` | Main `d4df221` | Prototype |
| --- | --- | --- | --- | --- |
| left alone | 1.72-1.73 s, 0.80 MB | 1.72-1.73 s, 0.92 MB | 1.72-1.74 s, 0.80 MB | 1.72-1.75 s, 0.80 MB |
| slowed | 13.64-13.89 s, 0.80 MB | 2.95-2.96 s, 1.14 MB | 2.21-2.59 s, 1.14-1.21 MB | 2.57-2.58 s, 1.18-1.21 MB |
| frozen | 6.95-6.98 s, 0.85-1.02 MB | 2.96 s, 1.04 MB | 2.33-2.34 s, 0.85 MB | 2.33-2.34 s, 0.85 MB |
| cut | 2.96-2.99 s, 0.91-1.08 MB | 1.99-2.01 s, 1.17-1.23 MB | 1.98-2.00 s, 1.31-1.51 MB | 2.00-2.06 s, 0.85-1.46 MB |
| slowed, 2 peers | 13.66-13.68 s, 0.80 MB | 2.04 s, 0.92 MB | 2.53-2.54 s, 0.93 MB | 2.54 s, 0.93 MB |

With the default 4 MiB of wait room, no walk is held up by the node's
own bounds, so P2 does not come in, and P1 takes the same decisions as
main: the prototype matches main within the spread.

### The hand-on timer (`BenchmarkOrange081HandOn`)

One tick of `handOnDue` with nothing to send: a walking peer holds
walks of the depth shown, each ask's entry got and linked to the next
(D293), the top sent 10 s ago and only the bottom within the hedge, and
every other peer holds back the top of every walk. Between ticks an ask
changes, so what the prototype knew is stale each tick.

| Peers | Walks | Depth (asks) | Main | Prototype |
| ---: | ---: | ---: | ---: | ---: |
| 3 | 1 | 16 | 2.0-2.8 µs | 1.2-1.9 µs |
| 3 | 1 | 256 | 24-29 µs | 15-24 µs |
| 3 | 1 | 4,096 | 0.50-0.58 ms | 0.24-0.30 ms |
| 64 | 1 | 16 | 55-78 µs | 13-18 µs |
| 64 | 1 | 256 | 0.87-0.94 ms | 30-78 µs |
| 64 | 1 | 4,096 | 16.4-17.0 ms | 0.28-0.33 ms |
| 64 | 64 | 16 | 4.0-4.4 ms | 0.46-0.54 ms |
| 64 | 64 | 256 | 95-101 ms | 2.0-2.3 ms |

3 runs of 100 ticks each. At 8 ticks a second, main's worst case here
is 76 to 81% of a core, the prototype's under 2%.

A walk is one ask per answer, and an answer carries up to 64 entries
(D288), so a walk 256 asks deep is some 16,000 entries behind, and
4,096 (`maxAsked`) about 260,000. With no ask held back the timer reads
one counter and returns.

Each item held back from a peer also calls `coveredBy` as it comes
(`waitOn`), so on main each such item walked the chain too; with P1 it
does so once per change of the asks.

### One late host catching up (`TestOrange079Catchup`, `ORANGE079=1`)

| Room | Before step 6j | Main | Prototype |
| ---: | --- | --- | --- |
| 4 MiB | 1.72-1.73 s, 0.80 MB | 1.72-1.74 s, 0.80 MB | 1.72-1.74 s, 0.80 MB |
| 256 KiB | (not run) | (not run) | 1.87-1.89 s, 1.11 MB |
| 64 KiB | 1.97-1.98 s, 1.45 MB | 1.98-1.99 s, 1.45 MB | 1.97-1.98 s, 1.45 MB |

One peer, a chain of 1,000, through a 25 ms proxy each way.

### Three upstream peers (`TestOrange079Fan`, `ORANGE079=1`)

| Room | Base `f3b6ca7` | Before step 6j | Main | Prototype |
| ---: | --- | --- | --- | --- |
| 4 MiB | (R24: 1.71-1.73 s, 0.80 MB) | 1.72-1.76 s, 0.93-0.95 MB | 1.73 s, 0.80 MB | 1.72-1.74 s, 0.80 MB |
| 256 KiB | (not run) | (not run) | 1.71-1.73 s, 1.92-1.93 MB | 1.87-1.88 s, 1.10 MB |
| 64 KiB | 1.98-2.05 s, 1.44 MB | 2.95-2.96 s, 2.90-2.98 MB | 2.15-2.28 s, 2.59-3.38 MB | 1.98-1.99 s, 1.44 MB |
| 8 KiB | (not run) | (not run) | 2.23-2.38 s, 4.18-5.84 MB | 2.07-2.09 s, 2.08 MB |

At 64 KiB, the merge of BLUE-075 alone (`0cffc3d`) fetched 1.44 MB in
1.97 s, 2 runs, as did ORANGE-080's branch alone in Round 24. At 256
KiB main is 0.15 s quicker than the prototype, by fetching with
several peers at once.

### Late hosts in a line (`TestOrange075LateLine`)

Four late hosts in a line behind a chain of 120, a 50 ms round trip:
the fourth held the new entry after 0.96 to 0.97 s on main, 0.96 to
0.97 s before step 6j and 0.95 to 0.96 s on the prototype.

### Benchmarks across the board (O14.1)

Base and main, 2 interleaved runs each over all packages. Slower by
more than 10% and more than the spread: 22, among them
`BatchCheck` +26% (23% spread), `PoolRival/depth=1000` +23%,
`SeriesID` +22%, `ImpliedBatches` +21% (12%), `OpenWithRivals/rivals=100`
+17%, `Version/batches=10000` +17%, `TallyAdd` +15% and
`HeadRootInitial/pool=65536` +14% (8%). Faster: 12, among them
`GrindLeveled/blake2b-256/level=0` −18%, `SetPoolsSelected` −12 to −17%
in four shapes, and `CreditEntryTry` −14%. None of them runs `pkg/p2p`,
and `SeriesID` (one hash) moving 22% says the machine drifted between
runs; more of the list leans slower than in earlier rounds, so a
rerun on a quiet machine is worth it before reading anything into it.
While the first base run went, I ran the prototype's tests beside it.

### Churn clusters and the simulation (O8.2)

`poon sim cluster -series default -min-entry-strength 12
-min-layer-strength 16 -nodes 6 -kill-every 3s -down 5s -for 120s
-settle 8m`, seeds 1 to 4, base, main and the prototype (P1 only)
alternating, each run limited to 15 minutes. The default series is
implied, so no credit item, ask or rival release crosses the wire in
it.

| Build | Agreed after (s), sorted | Timed-out chases |
| --- | --- | ---: |
| Base `f3b6ca7` | 0, 1, 10, 27 | 2 |
| Main `d4df221` | 3, 24, 31, 61 | 9 |
| Prototype | 2, 53, 57, 61 | 12 |

Every run agreed and none hung. Neither main nor the prototype changes
code the cluster runs (the hand-on timer reads one counter and returns
with no entry ask held back); the slow runs are the bimodal spread
ORANGE-074 found on every build, more of them this time on main and
the prototype than on the base.

`poon sim load -series default -min-entry-strength 12
-min-layer-strength 16 -nodes 64 -builders 16 -runs 3` took 21.9 and
22.2 s on the base, and 22.5 and 23.3 s on main. Every run agreed and
conserved. Both sides sent and settled the same payments (197/195,
196/195 and 199/196), with mean waits of 0.49 to 0.55 s.

## Proposals

### P1. Walk each chain once a tick (prototyped here)

In `pkg/p2p/askone.go`, `coveredBy` asks `walkFreshLocked` for the
latest send time of the ask and of the asks down the walk below it with
the same peer, and compares it with the hedge. `walkFreshLocked` keeps
each result in `Host.walkMemo` until `Host.askGen` changes:
`noteEntryAsk`, `gotEntry`, `dropEntryAsk` and `linkBelow` each bump
it, under `askMu`. A time, not a yes or no, is kept, so the hedge
passing needs no change to be seen. Node policy; not consensus.

Test: `TestOrange081AWalkIsKnownOnlyUntilTheAsksChange` (covered through
a walk of 300; handed on once its last ask is forgotten; covered again
once it is sent anew; not past its hedge). Benchmark:
`BenchmarkOrange081HandOn`.

### P2. Hold an ask while this node's own bounds hold up the walk below it (prototyped here)

`peer.stallAt` is set, under the peer's lock, when a walk with that
peer is held up by this node's wait bounds (`redoKindLocked`) and when
it goes on (`resumeChains`: an answer comes while the walk is held up,
or asks are made again). In `coveredBy`, once the walk below an ask is
not live within the hedge, an ask whose entry that peer sent (`got`)
still holds for `askHandoff` from `stallAt`. Those pauses are the
node's own, at its pace, not the peer's; handed on, the next peer's
walk meets the same bounds. A peer that freezes while such a walk is
held up keeps its asks up to `askHandoff`, as before ORANGE-080. Node
policy; not consensus.

Test: `TestALateHostWithLittleRoomWalksWithOnePeer` (3 peers, 64 KiB, a
chain of 1,000 within 2 MB; main fetches 3.2 MB).

### P3. Two failover cases that got a little worse (note, for Grey)

With 2 peers the slowed case takes 0.5 s longer than before step 6j,
and the cut case fetches about 0.2 MB more. Not traced. A likely cause
for both: once an ask is handed on, the next ask of the new walk can be
held back again for the old peer while that peer's last ask down its own
walk is within the hedge, and at 125 ms that happens more often than at
1 s.

### P4. `TestALateHostLeavesASlowPeerForAQuickerOne` under `-race` (note, for Grey)

On main under `-race` it failed 1 run in 5 (and 2 in 3 on the
prototype, whose decisions are the same), fetching 1.75 to 1.80 MB
against its bound of 1.6 MB. Without `-race` the case fetches 1.20 to
1.21 MB. Step 6j hands on sooner, so more of the slowed peer's answers
already in flight are fetched as well, and the race detector's
slowdown makes that worse. The test still checks the time it was
written for (it took the chain in time in every run). Raising the byte
bound to 2 MB keeps it a check that the chain is not fetched once a
peer (2.6 MB). That is Grey's call, as it changes a test's bound.

## Tests

`go vet ./pkg/p2p/` is clean, and `go test -short ./...` passes. The new
tests and the step 6i, 6j, BLUE-075 and frozen-peer tests pass under
`-race`.

## Harness

`/mnt/project-files/node-testing/orange-cs-r25/` holds the run scripts,
cluster summaries, simulation outputs, the benchmark outputs (`b-*`),
the hand-on timer runs (`e-handon.txt`), and the failover, catch-up,
fan and line runs (`e-failover.txt`, `e-catchup.txt`, `e-fan.txt`,
`e-line.txt`; rows marked `proto2` and `head2` were run after P2, the
`proto` rows before it).
