# RED-129: The layers view copies, hashes and sorts every layer of the entry whatever the limit, and copies them under the engine lock

| Field | Value |
| --- | --- |
| Severity | Low (read-only token on the local port; it needs an entry with very many layers, and the default series' layers cost 2^24 tries each) |
| Status | fixed |
| Found | Source Round 42 Part B, on `main` @ `480eba0` (D210: `LayersOf` in `pkg/watch/layers.go`, `layersView` in `pkg/rpc/view.go`) |
| Area | `pkg/watch/layers.go`, `pkg/ledger/pool.go` (`Layers`) |
| Fixed by | `claude/project-thread-ggo8dt` @ 5109a9e (BLUE-043) |
| For Black | Not a rule: it only reads and recomputes strengths. |

## What is wrong

`GET /v1/layers?entry=H&limit=N` lists at most `limit` layers (at most 10,000), but `LayersOf` does the work for all of them:

- `p.Layers(entry)` builds a slice of every layer of the entry **while holding the engine's lock for that pool** (a map walk and a copy).
- Outside the lock it hashes every layer, builds a `LayerView` with a `weight.Credit` (a heap `big.Int`) for each, and sorts them all.
- Only then does it cut the list to `limit`. A `limit=1` costs what `limit=10000` costs.

The view token (read-only) can call it, as often as it likes, and nothing on the path bounds how many layers an entry holds, only the work they cost to make.

## How I checked it

`pkg/p2p` test (throwaway, removed): the example series (least layer strength 0, so any nonce is a layer), 2,999,999 layers added to one entry with `HandleLayer`, then:

```
copying the entry's layers (under the engine lock): 1.06 s
LayersOf limit 10000 over 3,000,000 layers: 3.7 s, 835 MiB allocated in total, 10,000 listed
LayersOf limit 1: 3.5 s
```

That is about 0.35 µs of lock time, 1.2 µs of CPU and 280 bytes per layer. At the default series' least layer strength (24) a million layers is about 1.7 x 10^13 tries, so a real entry is far from this; 100,000 layers would be about 35 ms of lock time and 28 MiB. I did not run the real series.

## Suggested fix (Blue's call)

- Choose the strongest `limit` layers without a full copy and sort: walk the entry's layers once under the lock keeping a heap of `limit` (hash each there, or keep the strengths the pool already knows), and copy only those out.
- Or keep the lock short by cutting `Count` and the list out of the lock-held walk, and say in the guide that the view costs time in the number of layers.

## Not tested

The same call through HTTP; many calls at once.

## Resolution

Fixed in BLUE-043 (D212). `LayersOf` copies only the entry's nonces under the lock (`LayerNonces`), then hashes each outside it and keeps the strongest `limit` in a heap (same order: strongest first, the lowest nonce first among equals); views and credits are made only for those. At 200,000 layers on the example series: under the lock 57 to 81 ms before, 4 to 5 ms now; the whole call at `limit=1` about 50 ms (ORANGE-052 measured 224 ms before). It still hashes every layer, so it still takes time in the number of layers. `TestBlue043LayersViewBounded` checks the order and count and the bytes a layer (about 290 before, about 140 now).
