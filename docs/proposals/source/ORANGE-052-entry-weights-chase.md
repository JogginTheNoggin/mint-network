# ORANGE-052: Round 42 measured; the entry-weights chase saves most bytes, but asks once per entry

| Field | Value |
| --- | --- |
| Status | proposed |
| Based on | `main` @ `480eba0` |
| Area | `pkg/p2p` (`topUpGaps`, `entryGaps`, `hashChain`, `layersByArrival`; D211), `pkg/ledger` (`order`, `LayersByArrival`), `pkg/watch` (`LayersOf`, D210, from UNREVIEWED.md) |
| Effort | measurements only; three proposals |
| Decided by | Grey |

## Summary

D211 sends each entry's stated weight and layer count beside the hashes
of a hash chain reply. With them, a chase asks only about the entries
where the sender has more, for their newest layers in arrival order.
BASE.md asked for four things:
- the memory of the arrival order;
- the cost of the stats in large hash chain replies;
- the lock time of a layers by arrival reply on an entry with many
  layers;
- the bytes and requests saved against the walk.

I also took D210's layers view from UNREVIEWED.md.

**1. When a few entries differ, the new chase sends 30 to 99% fewer
bytes. When many differ, it costs more, and above about 470 it waits a
minute.**

Node b holds the same chain as node a, and a has extra layers on some
entries. b chases a through a proxy that counts bytes, once with entry
weights off (the walk) and once on:

| chain, where a has more | walk: to a, back | entry weights: to a, back | targeted asks |
| --- | --- | --- | --- |
| 64 entries, 1 entry +16 layers | 3.2 KB, 6.7 KB | 1.3 KB, 3.9 KB | 1 |
| 64 entries, 8 entries +16 | 3.2 KB, 7.6 KB | 2.8 KB, 5.9 KB | 8 |
| 512 entries, 1 entry +16 | 17.2 KB, 44.3 KB | 1.3 KB, 21.8 KB | 1 |
| 512 entries, 1 entry +1,000 | 17.2 KB, 52.0 KB | 1.3 KB, 29.5 KB | 1 |
| 64 entries, 1 entry of 10,000 layers +16 | 3.3 KB, 84.8 KB | 1.3 KB, 3.9 KB | 1 |
| 64 entries, 1 entry of 50,000 layers +16 | 3.3 KB, 397 KB | 1.3 KB, 3.9 KB | 1 |
| 512 entries, 128 entries +4 | 17.2 KB, 48.2 KB (22 ms) | 28.3 KB, 46.3 KB (42 ms) | 128 |
| 512 entries, all 512 +1 | 17.2 KB, 48.2 KB (22 ms) | done after 61 to 65 s | 512 |

- When the extra layers are on one entry with many layers, the walk
  pages through all of that entry's layers, strongest first. The new
  chase asks for the newest 16 and is done: 99% fewer bytes at 50,000
  layers.
- The hash chain reply is most of what remains: 41 bytes a hash with
  stats, against 32 without (Section 2).
- The new chase sends one request per entry with a gap. The walk asks
  about many entries in one layers request. At 128 entries with gaps,
  it already sends 65% more bytes to the sender and takes twice as long.
- At 512 entries with gaps (the same in two runs), the first 478 asks
  went out, and then the chase reached `request_pace`: 480 requests a
  minute to one peer. Every later chase yielded with "requests to the
  sender paced". 34 entries stayed short until the window passed, about
  60 s later; then b caught up.
- That is slowness, not disagreement: b had a lighter view of the same
  entries for a minute. But it is a common case. A peer that was
  forwarded layers across the recent entries has a small gap on each of
  them. The walk took 22 ms for the same 512 entries.

**2. The stats add 9 bytes and 0.1 ms per 4,096 hashes.**

A hash chain reply of 4,096 hashes on a 4,096-entry chain, each entry
with one layer:

| | under the engine lock | reply bytes | per hash |
| --- | --- | --- | --- |
| without stats | 0.38 ms mean, 1.9 ms worst | 131,077 | 32.0 B |
| with stats (entry-weights) | 0.48 ms mean, 1.2 ms worst | 167,941 | 41.0 B |

- `EntryStat` is one map lookup, 55 to 60 ns at any layer count, and it
  runs 4,096 times under the lock.
- An entry stat is 4 + weight + 4 bytes. The weight is small here; at
  most it is 72 bytes, so 104 bytes a hash. Replies are already split
  into chunks.

**3. An arrival page takes 4 to 107 µs under the lock at 200,000 layers.
The old strongest-first order takes 3.9 ms.**

| layers on the entry | newest 4,096 | 4,096 after the oldest | 4,096 before the newest | anchor not held | `LayerNonces` (layers-from order) |
| --- | --- | --- | --- | --- | --- |
| 10,000 | 10 µs | 20 µs | 20 µs | 3.7 µs | 0.15 ms |
| 50,000 | 4.9 µs | 3.4 µs | 21 µs | 16 µs | 0.89 ms |
| 200,000 | 5.3 µs | 4.2 µs | 107 µs | 114 µs | 3.9 ms |

- `slices.Index` walks the order from the oldest. An anchor near the
  newest, or one not held, costs the whole walk: about 0.55 ns a layer,
  so about 0.6 ms at 1,000,000 layers.
- The chase pages back from the newest. So its second and later pages
  pay the walk, but each is still cheaper than one page of the
  strongest-first order it replaces.

**4. The arrival order costs 8 bytes a layer, within the noise of a
node's 440 to 600 bytes a layer.**

200,000 layers taken in on one entry came to 440 to 513 bytes of heap
each before D211 (three runs at `c3db9e1^`), and 452 to 505 bytes with
it. The order's 8 bytes a layer (16 just after the slice grows) is under
2% of that. The rest is the layers map and the node's own records of
each layer.

**5. From UNREVIEWED.md: the layers view holds the engine lock 57 ms on
an entry with 200,000 layers.**

| layers on the entry | `Layers` under the lock | `watch.LayersOf` in all |
| --- | --- | --- |
| 10,000 | 2.1 ms (4.0 worst) | 7.7 ms |
| 50,000 | 13 ms (19 worst) | 44 ms |
| 200,000 | 57 ms (71 worst) | 224 ms |

`LayersOf` hashes outside the lock, as its comment says. But
`Pool.Layers` builds a slice from the layers map and sorts it by nonce
under the lock. While it does, the node takes no transaction, entry or
layer. The view is local, behind the view token, so only the node's own
user can ask for it.

## Proposals

**Proposal 1: ask about many gaps in one request.** When more than a few
entries have gaps, take the ones whose stated layer count fits a layers
reply whole. Ask for them with one layers request (`askLayers` already
takes a list of hashes), as the walk does. Keep the arrival request for
entries with many layers, where it saves the most. Alternatively, stop
the targeted asks after a few dozen and let the walk take the rest. Either
way, the 512-gap case would take a few requests instead of a minute's
pace. This changes only which requests a chase makes.

**Proposal 2: copy the layers view's nonces without sorting under the
lock.** `LayersOf` could copy the entry's nonces under the lock with
`LayersInArrival`, or a plain copy, and then sort and hash outside. That
would make 57 ms at 200,000 layers well under 1 ms. The reply stays the
same, since the view sorts by strength after hashing.

**Proposal 3 (optional): an index for arrival anchors.** If entries with
millions of layers become real, a map from nonce to arrival index would
make an anchor lookup constant time. It would cost about 16 to 24 bytes a
layer more. Today the walk is under 0.2 ms at 200,000 layers, so this can
wait.

## Measurements

The machine has 4 vCPUs (Xeon with SHA-NI, AVX2 and AVX-512), has 15 GiB
of memory and runs Go 1.27.3. The harnesses were internal test files in
`pkg/p2p`, outside the commit.

- **Chase:**
  - Two nodes from the `pkg/p2p` tests on the example series, where every
    nonce is a layer.
  - Node a grew N entries, and b got a copy of every entry and layer.
  - Then a took the extra layers directly (`HandleLayer` of fresh
    nonces), and for the many-layers rows the base layers first.
  - b connected to a through a TCP proxy that counted the bytes each way,
    from the hello until both nodes stated the same state.
  - Each pair ran with `NoEntryWeights` true and false, in two runs, which
    gave the same bytes.
  - The 512-gap run was then repeated alone with a 5 s status and b's
    chase log.
- **Stats:** 4,096 entries grown on node a. `Chain(1, 4096)` with and
  without 4,096 `EntryStat` calls under `Engine().Ledger`, 50 times. Then
  raw peers with and without the entry-weights feature asked for 4,096
  hashes, and the reply bodies were summed.
- **Arrival and layers view:**
  - One entry given 10,000, 50,000 and 200,000 layers.
  - Each call timed inside `Engine().Ledger`, 50 times. `LayersOf` was
    timed whole, 10 times.
  - Heap is `HeapInuse` after two GCs, before and after the layers were
    taken in. The "before D211" figures are from a worktree at
    `c3db9e1^`.

## What changed

Only this document and its row in the proposals README.

## Consensus impact

None. This PR changes no code.
- Proposal 1 changes which requests a chase sends, and every layer
  still goes through the engine.
- Proposals 2 and 3 change how long the node holds its lock.
- No verdict changes and no depth limit is added.
