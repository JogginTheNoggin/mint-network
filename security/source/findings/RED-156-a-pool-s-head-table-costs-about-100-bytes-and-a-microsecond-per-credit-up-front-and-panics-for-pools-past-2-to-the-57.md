# RED-156: A pool's head table costs about 100 bytes and a microsecond per credit up front, and panics for pools past 2^57

| Field | Value |
| --- | --- |
| Severity | Low now, medium once step 4 wires it in. A valid series with large pools cannot be followed on ordinary hardware. A very large `pool_size` crashes the node rather than being refused |
| Status | fixed |
| Found | Credit-series Round 3 Part B, on `main` @ `47add8c` (D238) |
| Area | `pkg/poolentry/heads.go` (`NewHeads`, `Depth`) |
| Fixed by | `claude/project-thread-ggo8dt` @ dd1d5ef (BLUE-054) |
| For Black | Not a rule change asked for. The cost comes from the head root addendum: every initial leaf differs (it holds the credit's own `credit_root`), so the first head root of a pool needs one hash per credit whatever the code does. Pools and Portions section 8 ("Cost to follow it") does not count the head table, and the owner may want it there. |

## What is wrong

`NewHeads` builds a pool's whole head table and tree at once:

- `pool_size` heads;
- 2^d leaves;
- 2^d − 1 inner nodes.

That is about 96 bytes resident per credit. It also takes about two hashes per credit before the pool's first pool entry can be checked. `pool_size` is any u64 of at least 1 (G3.4), so a valid series can have pools far too large for this:

- `pool_size` 2^24 holds about 1.6 GB per followed pool;
- 2^28 holds about 25 GB.

Each followed pool holds its own table.

Past about 2^57 credits, `make` refuses the length and `NewHeads` panics. At depth 64 (a pool of more than 2^63 credits), `1<<d` is 0 in Go, and the table is broken before that make is reached. When step 4 calls `HeadsOf` while following a series, a node that is given such a series crashes instead of refusing to follow it.

## How I checked it

A throwaway test in `pkg/poolentry` (copy kept by Red):

```
pool size 65,536:     57 ms,   39 MiB allocated
pool size 1,048,576:  0.84 s,  624 MiB allocated
pool size 4,194,304:  3.1 s,   2,496 MiB allocated
pool size 2^62:       panic: runtime error: makeslice: len out of range
pool size 2^63 + 1:   panic: runtime error: makeslice: len out of range (depth 64)
```

The allocated figures include hashing garbage. The resident size by structure is 3 × 32 bytes per credit.

## Suggested fix (Blue's call)

- `NewHeads` (and `HeadsOf`) return an error instead of panicking when the table cannot be held: `size` above what `int` and memory allow, or depth 64.
- Following is node policy, so add a settable ceiling (with a floor) on the `pool_size` a node will follow, as `series_ceiling` does for witness sizes. A series over it is "not followed here", never invalid. This refuses no heavier history, because the node simply does not follow that series.
- Hold less per credit: inner nodes and heads are enough, because a leaf can be worked out from its head when needed, which cuts about a third.
- Count the head table in G24.3's sizing sweep and in the "cost to follow" table, so issuers choose `pool_size` knowing it.

## Not tested

The cost inside the running engine, which comes with step 4.

## Also noted (no finding)

- There are no fuzz targets yet for the new decoders (`credit.Decode`, `poolentry.Decode`), which G26.4 asks for. My throwaway fuzzers found no panic and no second byte form: 3.1 million runs of pool entries in 40 s and 3.9 million of credit entries in 60 s. Committed targets would keep that checked.
- The step 3 hash tags and their preimage lengths do not collide: `PO-pool` against `PO-pool-root` and `PO-pool-entry`, and `PO-credit` against `PO-credit-entry`, always differ in length. The head leaf and node tags differ, and head proofs refuse padding positions and the wrong sibling count.

## Resolution

Fixed by BLUE-054 (D239):

- `NewHeads` and `HeadsOf` return `poolentry.ErrTooLarge` for a pool of 0 credits, of more than 2^40 (`MaxDepth`), or too large for `int`, instead of panicking.
- The table holds heads and inner nodes only and works a leaf out from its head when needed: about 64 bytes a credit instead of 96. The root and proofs are unchanged (the vectors pass, and `TestBlue054HeadsMatchTheAddendum` checks them against a naive full tree).
- A node policy setting, `pool_ceiling` (1,024 to 2^30, default 1,048,576), refuses to follow a series with larger pools: "not followed here" (`ErrPoolCeiling`), never invalid, and it refuses no heavier history.
- Fuzz targets `FuzzDecode` in `pkg/credit` and `pkg/poolentry`.
- Not done, for Black and the owner: counting the head table in Pools and Portions section 8 and the G24.3 sizing sweep is a design document change.
