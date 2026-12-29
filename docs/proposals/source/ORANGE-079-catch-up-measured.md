# ORANGE-079: Step 6h measured; a late host with little room now takes a chain of 300, but one 800 or more behind with 32 to 128 KiB stalled for good (fixed here)

| Field | Value |
| --- | --- |
| Status | P1 merged with #600; P2 built as step 6i (D292) |
| Based on | `main` @ `7bb9068` (#597 round 22 fixes, with ORANGE-078 P1; #598 step 6h, D290), against `9c8013f` (the main of Round 22 Part B) |
| Area | `pkg/p2p` |
| Effort | two fixes prototyped on this branch, with a test; one note for Grey |
| Decided by | Grey |

Credit-series Round 23, Part B. Grey's Part A merged #597 (the round 22
fixes: ORANGE-078 P1, with BLUE-073) and #598, step 6h (D290, C18):

- An entry taken as requested data is passed on once another peer
  pushes it (C18.1).
- When the wait bounds are full, the oldest chain answer kept from that
  peer is pushed out and its ask put on a stack (`redo`); once nothing
  from the peer is kept, the top of the stack, the lowest part missing,
  is asked again (`resumeChains`), and on a 1 s timer after 2 s with no
  answer. Waiting while this goes on charges nothing (C18.2).

## Summary

- **Step 6h fixes the walk past the wait bounds for chains up to about
  700.** A late host with 64 KiB of wait bytes, one 50 ms round trip
  behind host a, takes a chain of 300 in 0.61 s, as with room to spare
  (0.56 s); with 8 KiB, 0.61 s. On the round 22 fixes it never took it,
  and walked to the bottom fetching 1.7 MB it could not keep.
- **One 800 or more behind with 32 to 128 KiB stalled for good.** Each
  entry of an answer asked again that an older ask still named is taken
  as asked, and calls `resumeChains`. With nothing kept, each such call
  popped the next ask off the stack. So, for a chain of 1,000 at 64 KiB,
  some 50 asks went out at once. Their 3,000 or so entries overflowed the late
  host's inbox (`QueueLimit`, 1,024), and what was dropped was never
  asked for again: its asks stayed open, nothing was left on the stack,
  and the kept answers above the gaps held the walk. The host never took
  the chain, 3 runs of 3, and the same with 3 upstream peers. At 8 KiB
  and at 256 KiB it did (2.0 s and 1.8 s), by luck of timing.
  **P1, prototyped:** at most 8 asks made again are open at once
  (`resumeWindow`), and on the timer one whose answer has not come is
  sent once more, then given up for the next. A chain of 1,000 is then
  taken at every size tried: 2.06 s at 8 KiB, 1.94 to 1.95 s at 64 KiB and 1.83
  to 1.85 s at 256 KiB, against 1.69 to 1.70 s with room to spare, and at
  8 KiB with 2.09 MB through the proxy, not 2.88 MB.
- **With several upstream peers, an answer held already held the walk
  4 s.** A late host walking with 3 peers often takes an entry from one
  before another's answer brings it. Taken as requested but held, that
  answer left its ask open, so with P1's first part 2 runs in 7 took 7.4
  s, not 2.0 s. **P1 also:** a requested entry held already ends its ask,
  and what waits on it from that peer is taken in. With both parts, 10
  of 11 runs took 1.96 s; one took 4.5 s, a single resend's wait.
- **Each upstream peer walks the chain.** With 3 peers holding the
  chain, the late host fetches it from each: 2.35 MB for a chain of 1,000
  where one peer costs 0.80 MB, and 4.3 MB at 64 KiB. See P2.
- **Nothing else moved because of Part A beyond its usual spread.** See
  the benchmarks below.
- **The network did not get slower.** See the clusters and the
  simulation below.

## Measurements

Machine: 4 vCPU Intel Xeon at 2.10 GHz (SHA-NI, AVX-512), Go 1.27.4.
The base was built in a worktree at `9c8013f`, the round 22 fixes at
`78bd6a6`. 3 runs each for the catch-up, 2 for every package. Medians or
ranges are given.

### One late host catching up (`TestOrange079Catchup`, `ORANGE079=1`)

The line harness of ORANGE-075 with one late host, through a proxy that
delays each byte 25 ms each way (a 50 ms round trip), with `WaitBytes`
set as shown (default 4 MiB). The time is from a push of one more pool
entry into a until the late host holds it; the bytes are what the proxy
handed on, both ways, meanwhile.

| Chain | Room | Round 22 fixes | Main | Prototype |
| ---: | ---: | --- | --- | --- |
| 300 | 4 MiB | 552-558 ms, 237 KB | 555-558 ms, 237 KB | 547-550 ms, 237 KB |
| 300 | 64 KiB | never, 1.69 MB | 608-615 ms, 322 KB | 600-605 ms, 322 KB |
| 300 | 8 KiB | (not run) | 607-613 ms, 421 KB | 649-654 ms, 421 KB |
| 1,000 | 4 MiB | 1.71-1.72 s, 805 KB | 1.72 s, 805 KB | 1.69-1.70 s, 805 KB |
| 1,000 | 256 KiB | (not run) | 1.77-1.78 s, 1.11 MB | 1.83-1.85 s, 1.11 MB |
| 1,000 | 64 KiB | never, 7.90 MB | never, 1.52-1.55 MB | 1.94-1.95 s, 1.45 MB |
| 1,000 | 8 KiB | (not run) | 1.97-1.99 s, 2.88 MB | 2.06 s, 2.09 MB |

"Never" is not within 60 s, 3 runs of 3; the bytes are what had crossed
by then, after which nothing more did. Without a delay (1 ms each way),
main took chains of 500 to 700 at 32 and 64 KiB in 70 to 105 ms and
none of 800, 900 or 1,000.

### Three upstream peers (`TestOrange079Fan`, `ORANGE079=1`)

Three hosts in a line hold the chain of 1,000; the late host connects to
all three, each through such a proxy.

| Room | Main | First part of P1 | Both parts |
| ---: | --- | --- | --- |
| 4 MiB | 1.70-1.72 s, 2.35-2.40 MB | 1.71-1.72 s, 2.35-2.38 MB | 1.70-1.71 s, 2.66 MB |
| 64 KiB | never, 3.35-3.39 MB | 2.0 s 5 of 7, 7.4-7.5 s 2 of 7 | 1.96 s 10 of 11, 4.5 s 1 of 11; 4.3-4.7 MB |

With both parts each peer's walk no longer waits on an answer held
already, so all three go on in parallel and fetch more: 4.3 MB at 64
KiB, against 3.1 to 3.4 MB.

### Late hosts in a line (`TestOrange075LateLine`)

Four late hosts in a line behind a chain of 120, a 50 ms round trip:
the fourth held the new entry after 0.95 to 0.96 s on main and 0.94 s
on the prototype.

### Benchmarks across the board (O14.1)

Base and main, 2 interleaved runs each over all packages. Nothing was
slower by more than 10%. Faster: `SetPoolsSelected/batches=1024/rivals=0`
−13% (12% spread), `OpenWithRivals/rivals=1000` −11%,
`TakeRival/rivals=10` −11%, `Check/first` −10%. Part A changes only
`pkg/p2p`'s ask and wait paths, which none of these run: the machine's
spread, as in earlier rounds.

### Churn clusters and the simulation (O8.2)

`poon sim cluster -series default -min-entry-strength 12
-min-layer-strength 16 -nodes 6 -kill-every 3s -down 5s -for 120s
-settle 8m`, seeds 1 to 4, base, main and the prototype alternating,
each run limited to 15 minutes. The default series is implied, so no
credit item, ask or rival release crosses the wire in it.

| Build | Agreed after (s), sorted | Timed-out chases |
| --- | --- | ---: |
| Base `9c8013f` | 1, 1, 2, 18 | 0 |
| Main `7bb9068` | 1, 1, 1, 20 | 2 |
| Prototype | 0, 2, 6, 10 | 1 |

Every run agreed and none hung. Neither main nor the prototype changes
code the cluster runs; the slow runs are the bimodal spread ORANGE-074
found on every build.

`poon sim load -series default -min-entry-strength 12
-min-layer-strength 16 -nodes 64 -builders 16 -runs 3` took 16.73 and
16.76 s on the base, and 16.78 and 16.86 s on main. Every run agreed and
conserved. Both sides sent and settled the same payments (197/195,
196/195 and 199/196), with mean waits of 0.49 to 0.55 s.

## Proposals

### P1. Make asks again a few at a time, and end an ask its answer's entry already held (prototyped here)

In `pkg/p2p/creditask.go`, `resumeChains` keeps the asks it made again
in `peer.resumed`, at most `resumeWindow` (8) open: answers come in the
order asked, lowest first, so those in flight never wait on each other,
and 8 answers of up to 64 entries stay within the inbox. On the timer,
after `resumeIdle` with no answer, an open one is sent once more, and
the next time given up (it expires with the asks). In
`pkg/p2p/credititems.go`, an entry taken as requested that is held
already takes in what waits on it from its sender, forgets the ask, and
lets `resumeChains` go on. Node policy; not consensus.

The line harness's seeding host is given a larger inbox, so it keeps
the whole chain its raw peer pushes at once; with 1,600 messages it
dropped some 1 run in 10.

Test: `TestALateHostTakesALongChainWithLittleRoom` (a chain of 800 at
64 KiB; fails on main, passes 15 of 15).

### P2. Walk a chain with one peer at a time (note, for Grey)

Every peer that pushes the new entry starts its own walk, so a late host
with k upstream peers fetches the chain k times, each walk using that
peer's wait bytes. Walking with the first peer whose push needs it, and
letting the other peers' items wait on that walk (they name the same
entries), would fetch it once. The cost is a slower walk when that
peer is slow; a stalled walk could hand over to the next peer.

## Tests

`go vet ./pkg/p2p/` is clean, and `go test -short ./...` passes. The new
test, C15, C18, RED-177 and RED-178 pass under `-race`.

## Harness

`/mnt/project-files/node-testing/orange-cs-r23/` holds the run scripts,
cluster summaries, simulation outputs, the benchmark outputs (`b-*`),
and the catch-up, fan and line runs (`e-catchup.txt`, `e-fan.txt`,
`e-line.txt`; `proto2` rows are the prototype with both parts of P1,
`proto` rows the first part alone). `ORANGE079=1 O79_CHAIN=n O79_KIB=k
go test -run TestOrange079Catchup -v ./pkg/p2p/`, and with `O79_PEERS`
for `TestOrange079Fan`.
