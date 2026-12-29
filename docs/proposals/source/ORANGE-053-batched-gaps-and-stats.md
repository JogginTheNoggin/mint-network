# ORANGE-053: Round 43 measured; batched gaps catch up in 22 ms, and stats cost 9 bytes an entry

| Field | Value |
| --- | --- |
| Status | proposed |
| Based on | `main` @ `4827400` |
| Area | `pkg/p2p` (`topUpBatch`, `entryHints`, `statsTo`, `onKept`; D213), `pkg/watch` (`LayersOf`, D212), `pkg/node` (`emit`) |
| Effort | measurements only; no proposals |
| Decided by | Grey |

## Summary

D213 asks about entries with few layers together in one layers request,
and stops targeted requests after 64. It also sends stated entry weights
on every reply and forward, and keeps them in a hints table. BASE.md
asked for three measurements:
- ORANGE-052's 512-gap case again;
- the hints table's memory and lock;
- the cost of stats in large replies.

From UNREVIEWED.md I also re-measured D212's layers view and the entry
hashing that stats need in extension replies.

**1. The 512-gap case now catches up in 22 ms with one batched
request, down from about a minute.**

This is ORANGE-052's harness on `4827400`: node b holds a's chain, a has
extra layers, and the proxy counts the bytes both ways.

| chain, where a has more | walk: to a, back | entry weights: to a, back, time | Round 42, entry weights |
| --- | --- | --- | --- |
| 64 entries, 1 entry +16 | 3.2 KB, 6.1 KB | 1.3 KB, 3.9 KB, 30 ms | 1.3 KB, 3.9 KB |
| 64 entries, 8 entries +16 | 3.2 KB, 7.0 KB | 1.5 KB, 5.2 KB, 23 ms | 2.8 KB, 5.9 KB (8 asks) |
| 512 entries, 1 entry +16 | 17.2 KB, 39.8 KB | 1.3 KB, 21.9 KB, 22 ms | 1.3 KB, 21.8 KB |
| 512 entries, 1 entry +1,000 | 17.2 KB, 47.5 KB | 1.3 KB, 29.5 KB, 22 ms | 1.3 KB, 29.5 KB |
| 512 entries, 128 entries +4 | 17.2 KB, 43.7 KB | 5.2 KB, 32.5 KB, 27 ms | 28.3 KB, 46.3 KB, 42 ms (128 asks) |
| 512 entries, all 512 +1 | 17.2 KB, 43.7 KB | 17.2 KB, 52.7 KB, 22 ms | about 60 s (512 asks, paced) |
| 64 entries, 1 entry of 10,000 +16 | 3.2 KB, 84.3 KB | 1.3 KB, 3.9 KB, 21 ms | the same |
| 64 entries, 1 entry of 50,000 +16 | 3.2 KB, 397 KB | 1.3 KB, 3.9 KB, 22 ms | the same |

- Every case now needs one targeted request, and none comes near
  `request_pace`.
- At 128 gaps the new chase sends 70% fewer bytes to the sender than the
  walk, and 26% fewer back.
- At 512 gaps it takes the same time as the walk and sends the same to
  the sender. It gets 20% more back, which is the stats beside each
  hash and layer list.
- The many-layers rows are unchanged: 99% fewer bytes than the walk.

**2. The hints table holds at most 19 to 24 MiB. A note takes 0.15 to
0.7 µs under its own lock.**

The table filled to its bound, 16,384 entries with 8 peers each:

| weights in the stats | heap when full | per hint | one note |
| --- | --- | --- | --- |
| small (1 to 100 credits at 20 bits) | 19.1 MiB | 153 B | 335 ns |
| large (2^40 credits at 200 bits) | 23.9 MiB | 192 B | 563 ns |

- On a full table, a new entry forgets the oldest: 680 to 700 ns. A known
  entry takes 150 to 230 ns, and `of` takes 170 to 180 ns.
- The `order` slice stays at 16,384 keys, with a capacity of about
  19,000, after 200,000 new entries. It does not grow without bound.
- Noting a 4,096-hash chunk takes 1.4 to 1.5 ms, made of 4,096 short
  holds of the table's lock, not one long one. That lock is the table's
  own, not the engine's.
- `checkStats` on 4,096 stats takes 0.34 ms.

**3. Stats on every reply add 9 bytes an entry, and no time I could
measure.**

Replies on a 4,096-entry chain, each entry with one layer, asked by raw
peers with and without entry-weights, three times each:

| reply | without stats | with stats | added |
| --- | --- | --- | --- |
| hash chain, 4,096 hashes (Round 42) | 131,077 B | 167,941 B | +28% |
| extension, 1,024 entries with layers | 328,672 B | 337,902 B | +2.8% |
| entries by hash, 1,024 with layers | 362,500 B | 371,730 B | +2.5% |
| layers, 4,090 entries of 1 layer | 184,234 B | 220,797 B | +20% |

- Each stat is one `EntryStat` map lookup, about 60 ns, under the lock
  the reply already holds.
- The round trips were 2.3 to 7.6 ms both with and without stats. The
  difference is inside the noise.
- The byte cost is largest where the item is smallest: a layer list of
  one nonce, or a hash. In replies of entries it is under 3%.

**4. Entry hashing for the stats of an extension reply costs 0.36 µs a
transaction.**

To key the stats, the receiver hashes each entry of an extension chunk
(`Entry.Hash`, every tid again):

| entry | `Entry.Hash` |
| --- | --- |
| 1 claim (272 B) | 0.8 µs |
| 16 claims (3.7 KB) | 5.7 µs |
| 256 claims (58 KB) | 92 µs |
| 1,024 claims (234 KB) | 393 µs |

That is about 0.36 µs a transaction, against tens of µs to check its
signature. It is under 1% of taking the entry in, though it adds to the
tids already computed two or three times per entry.

**5. The layers view (D212) takes 45 ms at 200,000 layers, down from
224 ms.**

| layers on the entry | `watch.LayersOf` in all, Round 42 | Round 43 |
| --- | --- | --- |
| 10,000 | 7.7 ms | 2.8 ms |
| 50,000 | 44 ms | 12 ms |
| 200,000 | 224 ms | 45 ms |

Under the lock it now copies the nonces only (`LayerNonces`): 3.9 ms at
200,000 layers in Round 42, against 57 ms for the sorted copy before.

**6. A correction to ORANGE-052, and the per-item stat lookup.**

The `pkg/p2p` test node records every node event in a slice. Since D213
an event also carries the entry's weight, a `big.Int` per layer. So
"heap per layer" in that harness grew by about 130 bytes (440 to 520
before D213, 616 to 660 after). A heap profile puts that growth in the
test's own observer, not in the node.

ORANGE-052's figure of 440 to 600 bytes a layer included the same
recorder, about 100 bytes of it. The arrival order's 8 bytes are still a
small share.

The node does now read `EntryStat` under the engine lock once more for
each kept entry or layer (`emit`). Taking in 50,000 layers cost 4.5 to
6.0 µs a layer with it, and 4.4 to 5.6 µs without it, inside the noise.

## Proposals

None. The 512-gap case is fixed and the new costs are small.

## Measurements

The machine has 4 vCPUs (Xeon with SHA-NI, AVX2 and AVX-512), has 15 GiB
of memory and runs Go 1.27.3. The harnesses were internal test files
outside the commit. They are kept in the project's node-testing folder
for the next round.

- **Chase:** ORANGE-052's harness, unchanged, on `4827400`:
  - two test nodes, b holding a copy of a's chain;
  - a's extra layers taken in directly;
  - b chasing a through a byte-counting TCP proxy, with `NoEntryWeights`
    true and false.
- **Hints:**
  - An `entryHints` in an internal test, filled to its bound with 32
    peer keys and small or large weights. Heap is `HeapInuse` after two
    GCs.
  - Then 200,000 notes of new entries, and 200,000 notes and `of` calls
    on known ones.
  - Then 20 chunks of 4,096 notes, and `checkStats` on 4,096.
- **Replies:**
  - A node grown to 4,096 entries.
  - Two raw peers, one with entry-weights, asking for an extension from
    the pool id, layers of 4,090 hashes and entries of 1,024 hashes.
  - The ranges were offset so that no request repeats.
  - The reply bodies were summed.
- **Entry hashing:** `Entry.Hash` 200 times on entries of claims built
  by `entry.BuildWorkers`.
- **Layers view:** `watch.LayersOf` 10 times on one entry given 10,000,
  50,000 and 200,000 layers.
- **Per-layer heap and take-in time:**
  - 200,000 layers (50,000 for the take-in time) on one entry, at
    `480eba0`, `b21f86f` and `4827400`, three or four runs each.
  - Heap profiles were written before the test cleanup.
  - The take-in time was measured again with the `emit` lookup taken
    out, by hand and not committed.

## What changed

Only this document and its row in the proposals README.

## Consensus impact

None. This PR changes no code. It measures which requests a chase
makes, what replies carry, and how long locks are held. No verdict
changes and no depth limit is added.
