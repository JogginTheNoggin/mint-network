# ORANGE-080: Step 6i measured; the chain is fetched once, but a walking peer that slows down keeps the walk for good (fixed here)

| Field | Value |
| --- | --- |
| Status | P1 merged with #606 (with BLUE-075, D293); P2 built as step 6j (D294) |
| Based on | `main` @ `f3b6ca7` (#603 round 23 fixes, with ORANGE-079 P1; #604 step 6i, D292), against `7bb9068` (the main of Round 23 Part B) and `61c4dbf` (main before step 6i) |
| Area | `pkg/p2p` |
| Effort | one fix prototyped on this branch, with two tests; one note for Grey |
| Decided by | Grey |

Credit-series Round 24, Part B. Grey's Part A merged #603 (the round 23
fixes: ORANGE-079 P1, with BLUE-074 and its re-ask cap dropped) and
#604, step 6i (D292, ORANGE-079 P2): a missing entry is asked of one
peer at a time. Another peer's item that names the same entry waits on
that ask, uncharged, while it is live: sent within `askHandoff` (2 s),
or within `askTTL` (30 s) while its peer answered something within
`askHandoff`. When that peer leaves or goes quiet, the ask is sent to
the next on the 1 s ask timer.

## Summary

- **Step 6i fetches the chain once.** A late host with 3 upstream peers
  holding a chain of 1,000, each a 50 ms round trip away, takes it in
  1.71 to 1.72 s with 0.80 MB through the proxies, against 2.63 to 2.67
  MB before step 6i, as Grey measured. With 64 KiB of wait bytes, 1.44
  MB, not 4.3 MB. The time is the same.
- **A walking peer that slows down keeps the walk for good.** If the
  peer the late host walks with slows to 250 ms each way (a 500 ms round
  trip) 300 ms in, the other two still at 25 ms, the chain is taken
  after 13.6 s, not 1.7 s, 3 runs of 3, and the same with 2 peers. That
  peer keeps answering, so its asks stay live, and every other peer's
  items wait on it. Before step 6i the other walks went on: 1.71 s.
- **One that stops answering without leaving held the walk 7 s.** A
  peer that freezes (its link open, nothing handed on) held its asks
  until `askHandoff` after its last answer, then the ask timer, and the
  next asks it was holding each waited again: 6.95 to 6.97 s.
- **One that leaves held it about 1 s.** Its asks went on at the next
  tick of the ask timer: 2.95 s.
- **P1, prototyped:** an entry ask holds the others back for `hedge`
  (4 times the quickest first answer lately seen, 250 ms to
  `askHandoff`), or while its peer answered something within `hedge`,
  and never while that peer's answers take longer than `hedge` on
  average. A peer that leaves hands its asks on at once. Then the slowed
  peer's walk is taken after 2.94 to 2.96 s (3.02 to 3.04 s with 2
  peers), the frozen peer's after 2.95 s, the cut peer's after 1.98 to
  1.99 s, and with no change 1.70 to 1.72 s with 0.80 MB, as on main.
  Handing on fetches a little twice: 0.85 to 0.93 MB.
- **Nothing else moved beyond its usual spread.** Four benchmarks were
  10 to 26% slower than the base and 14 faster, none in code Part A
  changed. See the benchmarks below.
- **The network did not get slower.** See the clusters and the
  simulation below.

## Measurements

Machine: 4 vCPU Intel Xeon at 2.10 GHz (SHA-NI, AVX-512), Go 1.27.4.
The base was built in a worktree at `7bb9068`, main before step 6i at
`61c4dbf`. 3 runs each for the failover, catch-up, fan and line runs, 2
for every package. Ranges are given.

### Failover (`TestOrange080Failover`, `ORANGE080=1`)

The fan harness of ORANGE-079: three hosts in a line hold a chain of
1,000 pool entries, and a late host connects to all three, each through
a proxy that delays each byte 25 ms each way. One more pool entry is
pushed into the first; 300 ms later the link the late host walks the
chain with (the one that has handed on the most bytes) is, by
`O80_MODE`: left alone; slowed to 250 ms each way; frozen (open, handing
on nothing more); or cut. The time is from the push until the late host
holds the new entry; the bytes are what all proxies handed on, both
ways, meanwhile.

| Chosen peer | Before step 6i (`61c4dbf`) | Main (`f3b6ca7`) | Prototype |
| --- | --- | --- | --- |
| left alone | 1.71-1.72 s, 2.63-2.67 MB | 1.71-1.72 s, 0.80 MB | 1.70-1.72 s, 0.80 MB |
| slowed | 1.71-1.72 s, 2.28-2.35 MB | 13.64-13.65 s, 0.80 MB | 2.94-2.96 s, 0.93 MB |
| frozen | 1.71-1.72 s, 2.08-2.35 MB | 6.95-6.97 s, 0.85 MB | 2.95-2.96 s, 0.85 MB |
| cut | 1.71-1.72 s, 2.11-2.15 MB | 2.95 s, 0.85-1.13 MB | 1.98-1.99 s, 0.85-0.93 MB |
| slowed, 2 peers | 1.71 s, 1.36-1.40 MB | 13.64-13.65 s, 0.80 MB | 3.02-3.04 s, 0.93 MB |

By 300 ms main and the prototype had fetched 392 KB over the chosen
link and 4 KB over each other one; before step 6i each link had fetched
some 300 to 480 KB.

Why main is slow:

- **Slowed.** Each answer from the slowed peer still comes, so
  `answeredAt` stays fresh and every ask it holds stays live for up to
  `askTTL`. The other peers' items wait on those asks, so the rest of
  the walk, some 600 entries, goes at the slowed peer's pace: each ask
  a 500 ms round trip at least, and 64 entries on a link that hands
  them on slowly.
- **Frozen.** Its last answer is fresh for `askHandoff`, 2 s; then the
  1 s timer sends the deferred asks to another peer. That took 7 s,
  not 3 s, in every run, so the walk waited more than once; the asks
  noted against the frozen peer as the walk went on are the likely
  cause, not traced further.
- **Cut.** The asks it held go on at the next tick of the ask timer,
  about 1 s later.

Where the prototype's 2.95 s goes: a slowed or frozen peer loses cover
within `hedge` (250 ms here), but the deferred asks are sent on the 1 s
ask timer, so about 1 s passes before the walk goes on. See P2.

### One late host catching up (`TestOrange079Catchup`, `ORANGE079=1`)

| Chain | Room | Main | Prototype |
| ---: | ---: | --- | --- |
| 1,000 | 4 MiB | 1.71-1.72 s, 805 KB | 1.71-1.72 s, 805 KB |
| 1,000 | 64 KiB | 1.95-2.03 s, 1.45 MB | 1.96-1.97 s, 1.45 MB |

### Three upstream peers (`TestOrange079Fan`, `ORANGE079=1`)

| Room | Main | Prototype |
| ---: | --- | --- |
| 4 MiB | 1.71-1.73 s, 0.80 MB | 1.71-1.72 s, 0.80 MB |
| 64 KiB | 1.95-1.97 s, 1.44 MB | 1.96 s, 1.44 MB |

With one peer, or with nothing going wrong, the prototype changes
nothing: each ask is answered within `hedge`, so it stays live as on
main.

### Late hosts in a line (`TestOrange075LateLine`)

Four late hosts in a line behind a chain of 120, a 50 ms round trip:
the fourth held the new entry after 0.95 to 0.96 s on main and on the
prototype.

### Benchmarks across the board (O14.1)

Base and main, 2 interleaved runs each over all packages. Slower by
more than 10% and more than the spread: `ItemRepeat/new-layer` +26%
(17% spread), `Grinder/sha3-256/prefix=32` +20% (12%),
`CreditEntryHash/txs=256` +13% (10%) and `PoolItemLog/open/items=10000`
+12% (7%). Faster: 14, among them `Append/sync=true` −19%,
`PoolLayer/height=10000` −17%, `Version/batches=1000` −17%,
`Version/batches=10` −15% and `HeadRootInitial/pool=65536` −13%. Part A
changes only `pkg/p2p`'s ask paths, which none of these run: the
machine's spread, as in earlier rounds.

### Churn clusters and the simulation (O8.2)

`poon sim cluster -series default -min-entry-strength 12
-min-layer-strength 16 -nodes 6 -kill-every 3s -down 5s -for 120s
-settle 8m`, seeds 1 to 4, base, main and the prototype alternating,
each run limited to 15 minutes. The default series is implied, so no
credit item, ask or rival release crosses the wire in it.

| Build | Agreed after (s), sorted | Timed-out chases |
| --- | --- | ---: |
| Base `7bb9068` | 1, 4, 7, 30 | 3 |
| Main `f3b6ca7` | 1, 1, 2, 32 | 2 |
| Prototype | 0, 2, 6, 60 | 1 |

Every run agreed and none hung. Neither main nor the prototype changes
code the cluster runs; the slow runs are the bimodal spread ORANGE-074
found on every build, one seed a build.

`poon sim load -series default -min-entry-strength 12
-min-layer-strength 16 -nodes 64 -builders 16 -runs 3` took 19.7 and
20.4 s on the base, and 19.3 and 20.5 s on main. Every run agreed and
conserved. Both sides sent and settled the same payments (197/195,
196/195 and 199/196), with mean waits of 0.49 to 0.55 s.

## Proposals

### P1. Hand an entry ask on when its peer stops answering or answers far slower (prototyped here)

In `pkg/p2p/askone.go`:

- `hedge` is `hedgeFactor` (4) times `Host.quickest`, the quickest
  first answer to an entry ask from any peer lately, clamped to
  `hedgeMin` (250 ms) and `askHandoff` (2 s). `quickest` is lowered at
  once by a quicker answer, and otherwise kept for `askTTL`.
- As a requested entry is taken (`takeCreditItem`), `sampleAnswer` times
  the first answer to its ask from that peer: from when the ask was sent
  to now. That goes into `quickest` and into the peer's running answer
  time, `peer.answerLat` (half the old, half the new).
- `coveredBy` holds an ask live while it was sent within `hedge`, or
  within `askTTL` while its peer answered something within `hedge` (was
  `askHandoff`), and never while its peer's `answerLat` is over
  `hedge`.
- When a peer leaves, `handOn` sends every other peer the deferred asks
  nothing covers any more, at once, not on the next tick.

What it costs: a peer with a true round trip over 4 times the quickest
peer's, and over 250 ms, is never waited on for an entry while another
peer names it, so its items' asks go to both. That fetches some entries
twice, as before step 6i, but only from such peers. On a path where
every peer is that slow, `quickest` is that slow too, and nothing
changes. Node policy; not consensus.

Tests: `TestALateHostLeavesASlowPeerForAQuickerOne` (the slowed case
within 8 s and 1.6 MB; main takes 13.6 s) and
`TestALateHostLeavesAFrozenPeerForAnother` (the frozen case within 5
s; main takes 7.0 s). Both fail on main and pass on the prototype. The
step 6i tests pass unchanged.

### P2. Send deferred asks on a quicker timer (note, for Grey)

A deferred ask that loses cover waits for the 1 s ask timer, so the
prototype's slowed and frozen cases take 2.95 s, not about 2.0 s.
Running `sendDeferred` for a peer once `hedge` has passed since an ask
it holds back was sent (a timer per walk, or the ask timer at `hedge`
while anything is deferred) would close most of that gap. Not
prototyped: it adds a timer path, and the gain is about 1 s once per
failover.

## Tests

`go vet ./pkg/p2p/` is clean, and `go test -short ./...` passes. The two
new tests and the step 6i tests pass under `-race`.

## Harness

`/mnt/project-files/node-testing/orange-cs-r24/` holds the run scripts,
cluster summaries, simulation outputs, the benchmark outputs (`b-*`),
and the failover, catch-up, fan and line runs (`e-failover.txt`, in the
order before step 6i, main, prototype, three rounds; `e-catchup.txt`,
`e-fan.txt`, `e-line.txt`). `ORANGE080=1 O80_MODE=m go test -run
TestOrange080Failover -v ./pkg/p2p/` with m 0 (left alone), 1 (slowed),
2 (frozen) or 3 (cut), and `O80_PEERS`, `O80_CHAIN`, `O80_AT_MS` and
`O80_SLOW_MS` to change the setup.
