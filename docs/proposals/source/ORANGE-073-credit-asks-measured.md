# ORANGE-073: Step 6b measured; a host that joins late never took a pool entry by asking, an ask cost the answering host every pool it holds, and each pushed credit entry was hashed again (all three fixed here)

| Field | Value |
| --- | --- |
| Status | adopted: P1, P3 merged with #564; P2 as BLUE-068 (D279); P5 built in step 6c (D280); P4 noted |
| Based on | `main` @ `578f511` (#561 round 16 fixes, BLUE-067/D277; #562 step 6b, D278), against `5006920` (before Round 17 Part A) |
| Area | `pkg/p2p`, `pkg/creditpool` |
| Effort | three fixes prototyped on this branch, with tests and benchmarks; two notes for Grey |
| Decided by | Grey |

Credit-series Round 17, Part B. Grey's Part A merged #561 (BLUE-067,
D277: a switch settles first and keeps its set-asides) and #562, step 6b
(D278):

- Wire type 18, a credit ask, asks a peer for what a pushed item waits
  on. It names the batch holding an unknown pool id (kind 1), or missing
  credit entries (kind 2) or pool entries (kind 3) by hash, up to 64
  hashes. It is sent only to peers that list `credit-items` at version 2.
- An item that waits is dropped, never kept as seen (C8). Its sender is
  charged only once the same ask is 30 s old and unanswered (C15).
- Answers are taken as requested: not a first delivery, passed on, never
  charged. Releases sent in answer to a batch-of ask spend no entry
  budget.
- The inbox's drops are logged (ORANGE-072 P3), and requested entries
  are passed on (ORANGE-072 P4).

The UNREVIEWED row asks Orange for the cost of an ask per waiting item
(one message per item, not batched) and for the release walk. Both are
below. So are the end-to-end measures on real hosts of an issuer-named
series, with the checks of
[orange-to-check.md](../credit-series/orange-to-check.md) (O8.2, O14.1).

## Summary

- **On main, a host that joins late never takes a new pool entry by
  asking.** Host b joins after host a took a pool entry and its credit
  entry. A new pool entry after it, pushed into a, reaches b, which lacks
  the one before, so b asks a for it. a answers, but the answer waits in
  turn on its credit entry. b then:
  - drops the answer, as a waiting item;
  - does not ask for what the answer waits on, since a requested item
    that is not taken returns before `waiting`;
  - never takes the new pool entry, which waited and was dropped.

  Nothing sends either one again: a holds both, so a push into a again is
  Known there and is not passed on. b holds the new pool entry neither 2
  s later nor after a second push. **P1, prototyped:**
  - an answer that waits asks for what is older (never charged);
  - each item waiting on an entry asked for is kept under that ask, at
    most 256 a peer, only while the ask is held, and never as seen;
  - a kept item is taken in again when its entry is;
  - an ask is forgotten once its answer is taken, not when it arrives,
    so the items waiting on an answer that waits do not ask for it again.
    In a first version, which forgot it on arrival, each pool entry of a
    50-entry chain was asked for 8 times and the chain never came back.

  With it, b takes back a chain of 10 pool entries in 4.5 to 7.9 ms, 50
  in 8.4 to 10.6 ms and 120 in 22 to 25 ms. A chain of 250 is not taken, most likely because it
  needs about two asks a step, past the 256 asks a peer may hold. See P4.
- **Answering an ask looked in every pool, for each hash.**
  `creditpool.Series.CreditEntry` and `PoolEntry` looked in each pool
  holding items in turn, under the series' lock, and `Holder` did so for
  each version. A hash not held, which costs the asker nothing to name,
  cost the most:
  - 0.4 to 0.6 µs at 32 pools;
  - 15 to 22 µs at 1,024 pools;
  - 0.5 to 0.8 ms at 16,384 pools.

  One ask of 64 hashes at 16,384 pools held a version's pools for 34 to
  54 ms. At the request budget's 600 asks a minute, one peer could hold
  them for a third to a half of every minute. **P2, prototyped:** `creditAt` and `poolAt`
  name each held entry's pool, so a lookup reads one pool: 21 to 27 ns at
  any width. An entry's place is checked when it is asked for. Credit
  entries leave the index with their chain's Prune. Pool entries their
  pool let go are swept on a Prune that dropped any. This costs about 70
  bytes of memory per entry held.
- **Each pushed credit entry was hashed again.** To see whether an item
  answers an ask, the receiver works out its hash: 0.8 to 0.9 µs for a
  credit entry with one transaction, 6.4 to 7.2 µs with 16 and 95 to 107
  µs with 256, beside
  the same work in the pools. It did so for every credit and pool entry
  pushed, though asks are rare. **P3, prototyped:** open asks are counted
  by kind, and the hash is worked out only while one of its kind is open.
- **The ask messages and the release walk.**
  - A waiting item sends its own ask: 35 bytes for one hash. The chain of
    120 above sent about 240.
  - Each ask is one unit of the asked host's request budget (600 a
    minute), so a host that joins late takes back about 300 steps a
    minute from one peer.
  - A batch-of ask for one pool id can be answered with up to 64 releases
    (312 bytes each, 20 KB in all), walking back from its batch to one on
    the answering host's running chain. That is up to about 570 times the
    ask's own bytes.

  See P4 and P5.
- **Nothing else moved because of Part A beyond its usual spread.**
  BLUE-067 changes the switch and the start: a switch of 100 batches read
  18% faster, and a start that takes 10^6 batch layers in again 11%
  slower, both within what those runs have spread over past rounds.
- **The network did not get slower.** See the clusters and the
  simulation below.

## Measurements

Machine: 4 vCPU Intel Xeon at 2.10 GHz (SHA-NI, AVX-512), Go 1.27.4.
The base was built in a worktree at `5006920`. Base and main alternated
over every package, 2 runs each. Main and the prototype alternated over
the new benchmarks, 3 runs each. Medians or ranges are given.

### A host that joins late (`TestOrange073LateChain`, `ORANGE073=1`)

Host a, on an explicit series (`testutil.OpenChainParams`, 2 batches),
takes a pool entry and its credit entry, then a chain of n more. Each
pool entry holds one credit entry after the last of its credit, and the
pool's 4 credits are used in turn. Host b then starts with the same
releases and connects to a. A raw peer pushes the next credit entry and
pool entry into a, which passes them on. The time is from the pool
entry's push until b holds it.

| Chain behind | Main | Prototype (3 runs) |
| --- | --- | --- |
| 3 (`TestCreditAsksBringAChainBack`) | never | taken |
| 10 | never | 4.5 to 7.9 ms |
| 50 | never | 8.4 to 10.6 ms |
| 120 | never | 21.6 and 25.0 ms (and 1.6 ms once, see below) |
| 250 | never | never: past the 256 asks a peer may hold |

In one run of 120, b connected while a was still taking the chain from
the raw peer, so a passed most of it on to b as it took it, and only the
rest was asked for (1.6 ms).

### Answering an ask (`BenchmarkCreditAskLookup`)

A version's pools with n pools holding items, looking up one hash they
do not hold:

| Pools holding items | Main: credit entry | Main: pool entry | Prototype |
| --- | ---: | ---: | ---: |
| 32 | 0.53 to 0.61 µs | 0.41 to 0.48 µs | 21 to 27 ns |
| 1,024 | 17 to 22 µs | 15 to 16 µs | 21 to 27 ns |
| 16,384 | 0.53 to 0.84 ms | 0.67 to 0.81 ms | 22 to 24 ns |

### Hashing a pushed credit entry (`BenchmarkCreditEntryHash`)

| Transactions | Time |
| --- | ---: |
| 1 | 0.82 to 0.92 µs |
| 16 | 6.4 to 7.2 µs |
| 256 | 95 to 107 µs |

Main pays this for every pushed credit entry; the prototype only while
an ask for a credit entry is open with its sender.

### Benchmarks across the board (O14.1)

Base and main, 2 interleaved runs each over all packages:

- Slower: `BLAKE3Grinder/prefix=8224` +23%, `BuildTry/sha3-256/txs=1`
  +22%, `New/batches=1000` +12%, `SeriesID` +10%, and
  `BatchLayerLog/open/layers=1000000` +11% (1.98 to 2.20 s).
- Faster: `Grinder/sha3-256` −36%, `Grind/sha3-256` −18%,
  `Switch/batches=100/moved=100` −18%, `CreditPoolExtend` −11%.

Part A changes none of the code of the grinders, the builders or the
series. Between main and the prototype only the ask lookups moved:
`ItemRepeat`, `InboxDeep` and `CreditEntryHash` read the same on both.

### Churn clusters and the simulation (O8.2)

`poon sim cluster -series default -min-entry-strength 12
-min-layer-strength 16 -nodes 6 -kill-every 3s -down 5s -for 120s
-settle 8m`, seeds 1 to 4, base, main and the prototype alternating,
each run limited to 15 minutes.

| Build | Agreed after (s), sorted | Paced chases | Timed-out chases |
| --- | --- | ---: | ---: |
| Base `5006920` | 1, 1, 16, 28 | 0 | 3 |
| Main `578f511` | 2, 22, 33, 45 | 1 | 6 |
| Prototype | 1, 2, 27, 59 | 5 | 3 |

Every run agreed and none hung. The slow runs fell on different seeds on
each side (the base's on 3 and 4, main's on 1, 3 and 4, the prototype's
on 1 and 2), as in earlier rounds. The cluster runs the default series,
which is implied, so no credit item or ask crosses the wire in it. The
late-joiner runs above measure the explicit series.

`poon sim load -series default -min-entry-strength 12
-min-layer-strength 16 -nodes 64 -builders 16 -runs 3`:

took 34.2 and 27.0 s on the base, and 28.4 and 26.0 s on main. The
simulation runs no credit-series code, so the first base run's 34 s is
the machine, not the base. Every run agreed
and conserved. Both sides sent and settled the same payments (197/195,
196/195 and 199/196), with mean waits of 0.49 to 0.55 s.

## Proposals

### P1. Keep what waits on an ask, and take it in again with the answer (prototyped here)

In `takeCreditItem`, an item not taken calls `waiting` whether or not it
was requested. A requested one is never charged. It is then kept with
`keepWaiting` under each credit or pool entry its result Wants that is
asked of the peer. An entry taken from the peer, requested or not, takes
in again the items kept under it (`takeWaiting`), which may in turn take
in what waited on them. `answered` no longer forgets the ask. `forget`
does, once the answer is taken. A kept item is dropped with its ask's
expiry (4 × askTTL). At most `maxWaiting` (256) are kept a peer. Nothing
is kept as seen, so the same item sent again is taken as before. The
kept items are the peer's own messages, waiting on the peer's own
answers, so they cost no one else. Node policy; not consensus.

Test: `TestCreditAsksBringAChainBack` (fails on main).

### P2. Index the entries an ask can name (prototyped here)

`creditpool.Series` keeps `creditAt` and `poolAt`, from entry hash to
pool, set where a credit entry joins its chain and a pool entry its
history. `CreditEntry` and `PoolEntry` read that pool only, and drop an
index entry whose pool let it go. Test: `TestAskLookupFindsEachPool`.

### P3. Hash a pushed entry for asks only while one is open (prototyped here)

`peer.askedN` counts the asks held by kind. `takeCreditItem` works out a
credit or pool entry's hash only when one of its kind is open, or when
items wait on asks to that peer. Test: `TestAskedCountsFollowAsks`.

### P4. Batch the asks, and let a deep chain come back in more than one pass (note)

Each waiting item sends its own ask, and the asks a peer may hold (256)
bound how far back one push can reach. Two small steps would lift both:

- coalesce the asks to a peer for a few ms, up to 64 hashes, so a chain
  coming back costs one request a step's batch, not one per item;
- when the asks to a peer are full, keep the item that could not ask
  (within `maxWaiting`), and ask again as answers free places.

### P5. Bound a batch-of answer by bytes (note, for Grey and Red)

A batch-of ask for one pool id of a deep rival can be answered with up
to 64 releases, 20 KB, for 35 bytes. `askReleases` bounds the count.
Charging the asker's request budget by releases sent, or answering one
pool id with its batch's release alone and letting the asker ask for
what it then lacks, would keep the answer in proportion to the ask.

## Tests

`go vet ./pkg/...` is clean, and `go test -short` passes for `node`,
`p2p`, `tracking`, `seriesver`, `engine`, `store`, `creditpool`, `credit`,
`rpc`, `sim` and `cli`.

## Harness

`/mnt/project-files/node-testing/orange-cs-r17/` holds the run scripts,
cluster summaries, simulation outputs and the benchmark outputs: base
and main over all packages (`b-*`), main and the prototype over the new
benchmarks (`n-*`) and the late-joiner runs (`e-*`). The late-joiner
runs are `ORANGE073=1 O73_CHAIN=n go test -run TestOrange073LateChain -v
./pkg/p2p/`.
