# Credit-series Round 63: compatibility review (White, Part D)

## Summary

Black's Part D called White in for R63 A on `main` at `082e282` (#769). The round brings:

- **S8-01 (D357):** a credit series' pending transactions are held per
  credit (`mempool.Credits`), next to the pool-wide pool. There is one new
  `node.json` key, `credit.pending_tx_per_credit`: floor 4, ceiling 4,096,
  default 64, and 0 or left out means the default.
- **S8-13 (D358):** a new `poon batch new|sign|info|check|list|add`
  command. The old `series release|batches|add-release` subcommands stay,
  and their usage names the new ones.

| Item | Verdict |
|---|---|
| `node.json` with the new key, read by a newer node (upgrade) | **compatible** |
| `node.json` with the new key, read and saved by an older node (downgrade) | **compatible**: kept and written back (W-1, D184) |
| Policy bundle with the new key, read by an older node | **compatible**: the whole bundle is refused, never half imported. The message could say why (W-62, backlog) |
| Wire and stored formats | **no change**: the per-credit set is in memory only, and `HandleTx` answers the same until S8-19 |
| `poon batch` | **compatible**: a release from `batch sign` has the same bytes as one from `series release` |
| W-59 and W-60 (owed since R60, D354) | **confirmed** by a test run |
| S7-07 bundle (owed since R61, D355) | **confirmed**: an older node refuses a newer bundle as a whole; see W-62 |

**Older nodes and files keep working, and nothing blocks the round.**
The two findings are backlog items: one is a message, the other is a
test gap.

Checks run at `082e282`:

- `go vet ./pkg/nodepolicy ./pkg/mempool ./pkg/engine ./pkg/cli ./pkg/registry`
- `go test ./pkg/nodepolicy ./pkg/mempool ./pkg/registry ./pkg/seriesver`
- `go test ./pkg/engine -run 'S801|Credit'`
- `go test ./pkg/cli -run 'S813|S702|S707|Bundle|Batch|Release'`

All of them pass. White also ran two scratch tests, which are not
committed. The first, in a worktree at `b3a192ab` (the binary before
R63), ran the older binary's `Load`, `Save` and `ReadBundle` on files
that hold the new key. The second, at `082e282`, took the new key
through a bundle at 0, 4 and 4,096, and below the floor. Their results
are quoted below.

## What White checked

- **Upgrade.** The key is `omitempty`, and 0 means the default. A
  `node.json` or bundle from before R63 doesn't have the key, so it loads
  with 64. A value under 4 is refused with the bound in the message
  (`credit.pending_tx_per_credit is 3; it takes 4 to 4096 (0 or left out:
  64)`). A value over 4,096 is lowered on load like every other bound.
- **Downgrade, `node.json`.** The binary before R63 loaded
  `{"format":1,"credit":{"pending_per_credit":8,"pending_tx_per_credit":16}}`
  without error and kept `pending_per_credit` at 8. A `Save` wrote
  `pending_tx_per_credit` back unchanged, so a rollback loses nothing.
- **Downgrade, bundle.** The bundle reader is strict
  (`DisallowUnknownFields`), so the older binary refused the whole bundle,
  and refused a bare `node.json` passed as a bundle, with
  `not a node policy bundle: json: unknown field "pending_tx_per_credit"`.
  Nothing was half imported, which is the right way round. The key is only
  written when it is set, so a bundle from a newer node that leaves it at
  the default still imports into an older one. This also covers the check
  White owed on S7-07's bundle (`batch_sources`), which goes through the
  same reader.
- **Round trip on the new build.** A policy with the key at 0 writes no
  key. At 4 and 4,096 the key goes out in the policy and comes back
  through `ReadBundle` with the same value.
- **Wire and stored formats.** `pkg/wire`, `pkg/p2p` and the stored logs
  don't change. `HandleTx` stores the per-credit hold in
  `TxResult.Credit`, which changes nothing the node answers or forwards
  until S8-19. `mempool.Credits` is never written to disk, so it adds no
  stored format and nothing to downgrade. A restart starts the set empty,
  as the pool-wide pool already does.
- **`max_pending`.** This existing key now also bounds each series'
  pending transactions per credit. Its name, bounds and default are
  unchanged, so a file that sets it is read the same by older and newer
  builds.
- **`poon batch`.** `TestS813BatchRoundTripsAReleaseImplied` checks that
  `batch sign` prints the same bytes as `series release -batch 1`. So a
  release made by either command is read by `series add-release`,
  `batch add`, a batch file (D353) and older nodes alike. The output of
  `batch new` (`{"batch", "batch_id", "units"}`) is a new intermediate
  that only `batch sign` and `batch info` read, and no node reads it.
  `readBatch` ignores the extra keys. The old subcommands still run
  (`series release` made the release this test compares against), and
  with no arguments their usage names `poon batch` (the same test,
  line 108). For the view-only token, `batch add` acts,
  like `series add-release`, and the rest are read-only (`scope.go`).

## Findings

### W-62 (backlog, before the tag): say why an older node refuses a newer bundle

An older node refuses a bundle that sets a key it doesn't know with
`json: unknown field "<key>"`. Nothing breaks, but a person sees a decode
error, unlike the format check just above it, which says "a newer poon
made it". This will happen for every setting that step 8 adds.

**Suggested fix:** in `strictJSON` (`pkg/nodepolicy/bundle.go`), when the
unknown field is not a retired key, add a hint to the error, for example
`a setting this release does not know (from a newer poon? upgrade, or
export from the newer node without it)`. Add a test in which a bundle
with an unknown `credit` key is refused, with that hint. Before the tag,
Grey should also record that bundles stay strict: a new policy key makes
older nodes refuse a bundle that sets it. That is unlike `node.json`,
which keeps the key. Not reachable as a fault today, and it is a message
only.

### W-63 (backlog, test): the bundle round trip should cover every bound

`TestS707EveryStep7SettingInLimitsAndTheBundle` walks `step7Bounds`,
which is a hand list. So `credit.pending_tx_per_credit`, and every later
setting, isn't part of its floor and ceiling round trip through the
bundle. White's scratch run shows that the new key does round-trip today.

**Suggested fix:** walk `nodepolicy.Bounds()` (as RK13.1 walks the route
table, not a hand list), or add the step 8 keys to a `step8Bounds` list
in the same test.

## For the freeze list

- The policy bundle stays format 1 and strict. A bundle that sets a
  newer key is refused whole by older nodes, so each new setting needs no
  format bump, only a clear refusal (W-62).
- `credit.pending_tx_per_credit`'s name and its "0 or left out means the
  default" rule freeze at the tag. Its default, floor and ceiling are
  local and can change.
- The unsigned batch form from `poon batch new` is CLI output, and only
  `poon batch sign` and `poon batch info` read it. If the GUI or a
  script stores it, readers should keep ignoring keys they don't know.

## Handed to

- Grey, for a later Part A: W-62 and W-63 (backlog).
- Black: nothing changes on the wire or in a stored format, and the
  per-credit hold changes no answer before S8-19.
