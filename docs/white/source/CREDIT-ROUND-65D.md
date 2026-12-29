# Credit-series Round 65: compatibility review (White, Part D)

## Summary

Black's Part D called White in, alongside Part C, for R65 A on `main`
at `1f96b8c` (#779). What matters for compatibility:

- **S8-08 (D365):** grind jobs at a level. `nodepolicy.GrindJob` (the
  `grind.jobs` entries in `node.json`, which are the schedule file) and
  `grind.Spec` (the RPC job body) gain two optional keys, `level`
  (`pool-entry`, `credit-entry` or `transaction`) and `pool_id`. A job
  with them grinds leveled layers on its target hash, and the node passes
  each layer it finds to peers as type 17.
- **S8-02/S8-04 (D363, D364), BLUE-095:** the builder's choice among
  pending credit entries, and holdings read per credit. These are
  in-memory reads. They add no file, stored or wire form.

| Item | Verdict |
|---|---|
| Type 17 from a node's own grind | **compatible**: no new wire form. It is the existing credit-items 1 message, on the same path and with the same gate as a relayed layer, and never at the batch level |
| `node.json` job without `level` read by the new build (upgrade) | **compatible**: it reads as the pool-wide target, as before |
| `node.json` job with `level` read by an older build (downgrade) | **compatible, with a backlog note (W-64)**: the older build drops both keys and loads a pool-wide job on the hash. That job only waits, and the next save loses the level |
| Policy bundle with a leveled job, read by an older build | **compatible**: refused whole (`json: unknown field "level"`). This is the same message W-62 asks to make clearer |
| RPC `POST /v1/grind` with `level` sent to an older node | **compatible**: `decodeBody` is strict, so the older node refuses the job and never runs it as a pool-wide one |
| Stored formats | **no change** |

**Older nodes keep working, and nothing blocks the round.** There is one
new backlog finding, W-64, about grind job entries, and it should be
settled before the tag.

Checks run at `1f96b8c`:

- `go vet ./pkg/grind ./pkg/nodepolicy ./pkg/p2p ./pkg/engine ./pkg/cli`
- `go test ./pkg/grind ./pkg/nodepolicy ./pkg/wire`
- `go test ./pkg/engine -run 'S808|S804|Blue095'`
- `go test ./pkg/cli -run S808`
- `go test ./pkg/p2p -run S802` (this includes `TestS808LeveledLayersAPeerTakes`)

All of them pass. White also ran a scratch test, not committed, in a
worktree at `fb8684e9` (the build before R65). It loaded a `node.json`
with a leveled job, checked the job, saved the file and read it as a
bundle. Its results are quoted below.

## What White checked

- **Wire.** `onBuilt` sends the ground layer with
  `PassCreditItem(wire.TypeLeveled, ...)` and `wire.EncodeLeveled`. That
  is the same function, bytes and peer filter (`FeatureCreditItems` at 1
  or more, the scope list and the batch hold) as for a layer taken from a
  peer. `WorkLeveled` refuses `LevelBatch`, and `wire.md` already says
  type 17 never carries a batch layer. A peer below `credit-items` 1 gets
  nothing, as before. No hello, feature or version changes.
- **Upgrade.** `level` and `pool_id` are `omitempty`. A job without them
  goes through the old `Check` path, so every schedule from before R65
  reads as the pool-wide target. This is the first half of S8-08's
  "from before the change" done test. A `pool_id` without a `level` is
  refused with a clear message (`pool_id goes with a level`).
- **Downgrade, `node.json`.** The scratch test gave these results for the
  build before R65:
  - `Load` succeeded and named
    `grind.jobs[0].level` and `grind.jobs[0].pool_id` in `UnknownDropped`.
    The node logs this at start ("the next save of node.json drops them",
    GREEN-057).
  - The job loaded as `{target: <hash>, series: <id>}` with no level,
    and the old `grind.Check` accepted it (`<nil>`).
  - The old run loop treats a hash target as a pool-wide entry. That
    entry doesn't exist, so the job waits ("no followed pool holds the
    entry yet") and grinds nothing.
  - After a `Save`, `level` was gone from the file. Back on the new
    build, the job is still pool-wide and still waits. The level is lost
    without any message beyond that first start-up warning.

  So nothing wrong is ground or sent, but a rollback quietly turns a
  leveled job into a pool-wide job that does nothing. See W-64.
- **Downgrade, bundle.** The older build refuses the whole bundle with
  `json: unknown field "level"`, as Grey noted. Nothing is half imported.
- **RPC.** `pkg/rpc` decodes `grind.Spec` with `DisallowUnknownFields`.
  A newer `poon grind start -level ...` aimed at an older node is
  refused, so the job never runs as a pool-wide one.
- **Holdings and builder choice (D363, D364, BLUE-095).**
  `creditpool.Series.Holdings` and the builder's
  `better` (more transactions first, then the one seen first) are reads
  over held state, and nothing is written. Black owns the question of
  whether the choice is policy only.

## Findings

### W-64 (backlog, before the tag): an unknown key in a grind job entry turns it into a different job

`node.json` keeps unknown settings inside objects, but not inside list
entries (GREEN-057). For most lists that only loses a setting. A grind
job is different, because its keys change what the job targets. When an
older build drops `level`, the job becomes a pool-wide job on the same
hash. Today that job only waits, but a later key could turn into
something that does work. The `follow` list already refuses this case:
an unknown key in a follow entry refuses the file, "rather than read as
following more than the entry names" (`followUnknown`).

**Suggested fix (Grey's choice):** treat `grind.jobs` like `follow`. An
unknown key in a job entry refuses that job, with a log line naming the
key and the job, while the rest of `node.json` loads. Or, if refusing
the whole file is wanted, use the same rule as `follow`. Either way, do
it before the first tag, so every tagged build already refuses. The
builds from before R65 can't be changed, but no build has been published
yet. Add a test in which a job with an unknown key is refused and the
other jobs still start. For the freeze list, record that a new grind job
key must be safe to refuse, never safe to drop.

## Still open from earlier

- W-62 (a clear message when an older build refuses a newer bundle) and
  W-63 (the bundle round trip should walk every bound) are still backlog.
  This round's bundle refusal is another case for W-62.

## For the freeze list

- `grind.jobs[].level` takes `pool-entry`, `credit-entry` or
  `transaction` (and `tx`), and `pool_id` is a hex pool id that only goes
  with a level. These freeze at the tag. A new level name must be
  refused by older builds, which `ParseLevel` already does on the new
  build.
- Type 17 is unchanged: a node's own ground layers and relayed ones have
  the same bytes.

## Handed to

- Grey, for a later Part A: W-64 (backlog, before the tag).
- Black: no wire, hello or stored change. Type 17 from a node's own grind
  uses the relay path.
