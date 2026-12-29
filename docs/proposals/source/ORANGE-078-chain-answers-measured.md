# ORANGE-078: Step 6g measured; a chain of 120 now reaches the fourth late host in 0.96 s, not 25.1 s, but a host 250 or more pool entries behind never caught up (fixed here)

| Field | Value |
| --- | --- |
| Status | P1 merged with #594; P2 noted; P3 met another way by step 6h (D290) |
| Based on | `main` @ `9c8013f` (#591 round 21 fixes, with ORANGE-077 P1; #592 step 6g, D288), against `d0d25f8` (the main of Round 21 Part B) |
| Area | `pkg/p2p` |
| Effort | one fix prototyped on this branch, with tests; two notes for Grey |
| Decided by | Grey |

Credit-series Round 22, Part B. Grey's Part A merged #591 (the round 21
fixes: ORANGE-077 P1) and #592, step 6g (D288):

- An ask for a credit or pool entry, from a peer that lists
  `credit-items` at version 4, is answered with that entry and the
  entries before it, oldest first, up to 64 messages or `answerBytes`,
  each naming the asked hash as its request id, and sent unpaced but
  never filling more than half the peer's send queue (`sendRoomy`).
- The asker takes up to 64 such entries an ask as requested data (not
  rewarded, not passed on, not charged), and an entry of the answer that
  waits on an earlier one of the same answer notes an ask without
  sending it (`chainSeen`).

## Summary

- **Step 6g does what ORANGE-075 P2 asked for.** Late hosts b to e in
  a line behind host a, which holds a chain of 120 pool entries they
  lack, through proxies that delay each byte 25 ms each way: the fourth
  holds a new pool entry pushed into a after 0.96 s on main, against
  25.1 s on the base, 26 times faster. Each hop costs 0.24 s, about
  five round trips, where it cost 126. For a chain of 50, 0.54 s
  against 10.7 s. Without the delay, 38 to 52 ms against 74 to 83 ms.
- **A host about 250 or more pool entries behind never caught up.**
  Every entry of a chain answer that waits notes an ask and is kept
  under it, and both are capped at 256 a peer (`maxAsked`,
  `maxWaiting`). Past that, the deepest entries were neither asked for
  nor kept, so when the bottom of the chain arrived nothing above it
  could be taken, and the late host never held the new entry: a chain of
  300 did not arrive in 120 s, on main and on the base alike (the base's
  one-at-a-time walk keeps the same items). The node never asks again:
  the entries above the gap are gone, and the host before it passes on
  nothing it was answered (D282). **P1, prototyped:** asks are capped at
  4,096 a peer, kept items at 16,384, and each kept item counts 256
  bytes of overhead against the wait bytes, so the bytes (4 MiB a peer,
  64 MiB in all) bound what kept items hold. A chain of 300 then
  reaches the second late host in 1.1 s, 500 in 1.75 s and 1,000 in
  3.4 s, at the same 50 ms round trip.
- **One ask now brings back 64 entries where it brought one.** An ask
  for the newest pool entry of a chain the asker otherwise holds brought
  64 messages and 7,168 bytes, against one message of 140 bytes on the
  base. See P2.
- **Nothing else moved because of Part A beyond its usual spread.** See
  the benchmarks below.
- **The network did not get slower.** See the clusters and the
  simulation below.

## Measurements

Machine: 4 vCPU Intel Xeon at 2.10 GHz (SHA-NI, AVX-512), Go 1.27.4.
The base was built in a worktree at `d0d25f8`. Base, main and the
prototype alternated, 3 runs each for the line and the answers, 2 for
every package. Medians or ranges are given.

### Late hosts in a line (`TestOrange075LateLine`, `ORANGE075=1`)

The harness of ORANGE-075: host a takes a chain of n pool entries, each
with one credit entry; hosts b to e connect in a line behind it, each
through a proxy that hands on every read 25 ms later, each way, when
there is a delay. Times are from a push of one more pool entry into a
until each late host holds it.

| Chain | Round trip | Build | b | c | d | e |
| ---: | ---: | --- | --- | --- | --- | --- |
| 50 | none | base | 9.1-12.6 ms | 19-24 ms | 29-40 ms | 38-55 ms |
| 50 | none | main | 5.9-8.2 ms | 11-16 ms | 14-25 ms | 19-31 ms |
| 50 | none | prototype | 6.2-10.6 ms | 10-15 ms | 12-21 ms | 18-25 ms |
| 120 | none | base | 19-22 ms | 38-42 ms | 55-65 ms | 74-83 ms |
| 120 | none | main | 8.9-15.9 ms | 21-25 ms | 30-38 ms | 38-52 ms |
| 120 | none | prototype | 9.7-14.3 ms | 19-24 ms | 27-32 ms | 37-43 ms |
| 50 | 50 ms | base | 2.66-2.67 s | 5.33-5.34 s | 7.99-8.00 s | 10.66-10.68 s |
| 50 | 50 ms | main | 0.134-0.136 s | 0.268-0.269 s | 0.403-0.405 s | 0.536-0.538 s |
| 50 | 50 ms | prototype | 0.135-0.136 s | 0.267-0.270 s | 0.404-0.405 s | 0.538-0.544 s |
| 120 | 50 ms | base | 6.28-6.30 s | 12.56-12.59 s | 18.83-18.88 s | 25.10-25.17 s |
| 120 | 50 ms | main | 0.237-0.242 s | 0.478-0.481 s | 0.718-0.723 s | 0.956-0.962 s |
| 120 | 50 ms | prototype | 0.239-0.241 s | 0.481-0.482 s | 0.721-0.724 s | 0.961-0.962 s |

### Longer chains (`TestOrange078LongLine`, `ORANGE078=1`)

The same line with two late hosts, at a 50 ms round trip:

| Chain | Main | Prototype, b | Prototype, c |
| ---: | --- | --- | --- |
| 300 | not in 60 s, 3 of 3 | 0.56 s | 1.11-1.13 s |
| 500 | (not run) | 0.87-0.88 s | 1.75 s |
| 1,000 | (not run) | 1.72 s | 3.43-3.44 s |

Without a delay, one late host, main held a chain of 200 after 0.4 s a
hop and none of 250, 258, 300 or 500 within 120 s; the base none of
300. With asks alone raised to 4,096, a chain of 1,000 still failed:
its kept items filled 4,096 slots (a pool entry waits under each entry
it lacks), which is why the kept items are now bounded by their bytes.

### One ask (`TestOrange078AnswerSize`, `ORANGE078=1`)

Host a holds a chain of 120. A raw peer listing `credit-items` at
version 4 asks for one pool entry and counts what comes back in 1 s:

| Build | Asked | Entries | Bytes | Last after |
| --- | --- | ---: | ---: | --- |
| base | the newest | 1 | 140 | 72-226 µs |
| main | the newest | 64 | 7,168 | 0.66-0.96 ms |
| prototype | the newest | 64 | 7,168 | 0.48-0.79 ms |
| base | 60 back | 1 | 140 | 0.21-0.32 ms |
| main | 60 back | 64 | 7,168 | 0.41-0.58 ms |

### Benchmarks across the board (O14.1)

Base and main, 2 interleaved runs each over all packages:

- Slower: `PoolItemLog/open/items=10000` +16% (with a 12% spread),
  `BatchLayers/write/layers=1000` +15%, `OwnPool/credits=32,tids=1`
  +14%, `History/pools=1000` +12% (11% spread),
  `PoolItemLog/add/items=10000` +12% (11% spread),
  `CreditEntryTry/sha512-256/txs=256` +11%.
- Faster: `Grinder/blake3/prefix=8224` −12%, `SetPoolsSelected` at 1,024
  batches −11 to −12%, `SetPoolsRival/batches=1024/rivals=256` −12%,
  `From` −11%, `OpenWithRivals/rivals=1000` −11%,
  `CreditAskLookup/pools=32/credit-entry` −10%.

Part A changes only `pkg/p2p`'s ask and answer paths, which none of
these run: the machine's spread, as in earlier rounds.

### Churn clusters and the simulation (O8.2)

`poon sim cluster -series default -min-entry-strength 12
-min-layer-strength 16 -nodes 6 -kill-every 3s -down 5s -for 120s
-settle 8m`, seeds 1 to 4, base, main and the prototype alternating,
each run limited to 15 minutes. The default series is implied, so no
credit item, ask or rival release crosses the wire in it.

| Build | Agreed after (s), sorted | Timed-out chases |
| --- | --- | ---: |
| Base `d0d25f8` | 2, 2, 2, 6 | 0 |
| Main `9c8013f` | 2, 6, 11, 18 | 1 |
| Prototype | 2, 5, 26, 32 | 6 |

Every run agreed and none hung. Neither main nor the prototype changes
code the cluster runs (no credit asks are made in an implied series);
the slow runs fall on different seeds on each build, the bimodal spread
ORANGE-074 found on every build, a clean rebuild of main included.

`poon sim load -series default -min-entry-strength 12
-min-layer-strength 16 -nodes 64 -builders 16 -runs 3` took 24.14 and
25.63 s on the base, and 25.79 and 25.51 s on main. Every run agreed and
conserved. Both sides sent and settled the same payments (197/195,
196/195 and 199/196), with mean waits of 0.49 to 0.55 s.

## Proposals

### P1. Let a late host catch up a long chain on one push (prototyped here)

In `pkg/p2p/creditask.go`: `maxAsked` 256 → 4,096; `maxWaiting`
becomes 4 × `maxAsked`, a backstop; and each kept item counts
`waitOverhead` (256) bytes beyond its body against `WaitBytes` and
`WaitBytesTotal` (`waitSize`), so the byte bounds, not the count, decide
how many items wait. `chainSeen` is capped at `maxAsked`, not
4 × `answerCap`, and `retook` stays at `maxAsked`. Node policy; not
consensus.

Memory: 4,096 asks hold about 0.5 MB a peer. Kept items stay within
4 MiB a peer and 64 MiB in all, overhead included, where before the
count held them to 256 items and their overhead was not counted. While
a peer's asks are full, each new orphan scans them for a stale one,
now 4,096, about 20 µs; that is only at the cap.

Tests: `TestALateHostCatchesUpALongChain` (a chain of 300, one late
host; fails on main). The RED-177 and RED-178 tests count their items'
overhead (`orphanWait` keeps an item that counts the size it is given).

### P2. Stop a chain answer at what the asker holds (note, for Grey)

An answer walks back 64 messages whatever the asker holds, so an ask
from a host one entry behind brings back 63 it has: 64 times the bytes
of the base, and the asker decodes and hashes each (a credit entry with
256 transactions costs about 100 µs to hash, ORANGE-073), up to 1 MiB
and some 6 ms an ask. The answerer could stop at an entry it sent the
asker or took from it lately, a bounded set a peer, or the ask could
say how far back to go, a wire change. Most asks today come from late
hosts, where the whole answer is news, so this matters only if asks
from hosts nearly in step turn out common.

### P3. A walk past the wait bounds fetches what it cannot keep (note)

With P1 the bounds are bytes, but past them the walk still goes on:
each answer's oldest entry asks for the next before it is dropped, so a
host far behind fetches the whole chain to the bottom and keeps only
what fits, then stalls as before. Stopping the walk once the peer's
wait bytes are spent would save that traffic; resuming it needs a
forward ask, a wire change.

## Tests

`go vet ./pkg/p2p/` is clean, and `go test -short ./...` passes. The new
test, C15, RED-177 and RED-178 pass under `-race`.

## Harness

`/mnt/project-files/node-testing/orange-cs-r22/` holds the run scripts,
cluster summaries, simulation outputs, the benchmark outputs (`b-*`),
the line runs (`e-line.txt`, `e-long.txt`) and the answers
(`e-answer.txt`). The line runs are `ORANGE075=1 O75_CHAIN=n O75_HOPS=4
O75_DELAY_MS=ms go test -run TestOrange075LateLine -v ./pkg/p2p/`, and
`ORANGE078=1 O78_CHAIN=n go test -run TestOrange078LongLine -v
./pkg/p2p/`.
