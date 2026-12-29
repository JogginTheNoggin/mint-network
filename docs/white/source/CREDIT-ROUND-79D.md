# Credit-series Round 79: compatibility review (White, Part D)

## Summary

Black's Part D called White in on `main` at `189e8d9` (records #925) to
review the RPC and CLI changes in #911 (D478 to D481): the new CLI reads
for the GUI, `poon credit batch`, `poon policy build` with its new
`POST /v1/policy/build`, and S9-03's first part, which drops the old
names and commands.

| Item | Verdict |
|---|---|
| New reads (`history -credit-path`, `layers -level`, `settlement`, `credit chain`, `credit batch`) | **compatible**: they read routes an older node already serves (D384, D385, `/v1/settlement`, `/v1/credit/chain`) and print the reply unchanged |
| `POST /v1/policy/build` | **compatible**: an older running node answers 404, and the CLI then refuses with "the node is running but its node policy could not be read or changed, so nothing was changed" (the older node holds the node.json lock). Nothing is half-written. `node.json`'s `build` form is unchanged, so an older build loads what this one saves |
| Old names dropped from views, status, layers and the watch stream | **compatible inside the release**: the GUI (built with the same `poon`) no longer reads any of them, except the batch range names, which stay. **Outside caller:** the Website exporter still reads three of them (W-70) |
| `poon series release|batches|add-release` and `bounty post -entry` dropped | **compatible before the tag**: nothing outside the release calls them. They now fail as an unknown subcommand or flag |
| Batch rows print new and old range names | **compatible**; the old names must go before the tag (freeze list) |
| Bytes, features, wire, stored forms | **no change** |
| BLUE-098 (owed since R71 D) | **no form change**: `pkg/poolhist` internals and a doc comment in `pkg/rpc`. Closed |

**Nothing blocks the round.** One new finding, W-70, for the Website
team (backlog, not reachable: the exporter is not live).

Checks run at `189e8d9`:

- `go vet ./pkg/rpc ./pkg/watch ./pkg/nodepolicy ./pkg/cli`
- `go test ./pkg/watch ./pkg/nodepolicy`
- `go test ./pkg/rpc -run 'S810|Policy|Build'`
- `go test ./pkg/cli -run 'S903|S816|S813|TestDocs'`
- the built `poon` run on each dropped subcommand and flag

All of them pass.

## What White checked

- **Mixed node and CLI.** The new reads use routes from step 8, so a new
  `poon` against a step 8 node works. A change through `poon policy
  build` against an older node gets the plain 404 path in
  `rpc.Client.do` (not an `rpc.Error`), falls back to `lockPolicy`, finds
  the lock held, and refuses with the node's error. The CLI never writes
  node.json while a node runs. With no node, it writes node.json under
  the lock. A new node also answers 404 (`not_found`) when it cannot
  reload; the message there says what to do.
- **node.json and the bundle.** `BuildChange` only fills the existing
  `Build` struct and runs the same `validate` as a load, so the saved
  form is the one an R66 build reads (CREDIT-ROUND-66D). The default
  rule is saved as an empty `rivals`, as before. `settings export`
  already carried `build`; #911 does not change the bundle.
- **W-65 and W-66 now have a writer.** `poon policy build -for` (and the
  GUI form for G9-13) can write a `for` list up to 256 scopes of 4,096
  numbers, far past the 64 KiB an older build keeps on save (W-65), and
  `-rivals` writes the rule an older build may refuse at start (W-66).
  Both still hurt only a downgrade, so they stay backlog, but they are
  now one command away. Settle them before the tag.
- **Outside callers of the dropped names.** GUI: `grep` over
  `gui/web/static` finds only `crypto.js:178` reading `first_serial`,
  `last_serial`, `first_pool` and `last_pool`, which #911 keeps on batch
  rows. Website exporter (`internal/export/export.go` in the Website
  repo): see W-70.
- **Dropped commands.** `poon series release` prints `unknown series
  subcommand "release"`, and `bounty post -entry` prints `flag provided
  but not defined`. No hint names `poon batch`, which is fine before the
  tag because nothing published uses them.

## Findings

### W-70 (backlog, Website team): the exporter reads fields #911 dropped

The Website exporter decodes the node's `/v1/pools` rows with
`first_serial` and `last_serial`, and its transactions and holdings with
`serial`. #911 removed those names from the views (`watch.Pool`,
`watch.Tx`, `watch.Holding`), leaving only `start_credit_serial_id`,
`end_credit_serial_id` and `credit_serial_id`. Go's decoder ignores the
missing keys, so the exporter would not fail. It would write 0 for every
pool range and serial, silently.

Not reachable: the exporter is not live, and W-68 already says it must
move to the credit-series routes first. **Fix (Website team, through the
coordinator):** with W-68, read the new names, and fail an export when a
pool row has no `end_credit_serial_id`, so a later rename stops it
instead of zeroing it.

## For the freeze list

- The batch rows' old names (`first_serial`, `last_serial`,
  `first_pool`, `last_pool` in `batch list`, `batch check` and `series
  info`) must go once the GUI's Crypto view reads the new names, before
  the tag. Otherwise they freeze as public JSON.
- `poon address` still defaults to the pool-wide path (S9-03's rest).
  Settle it before the tag too.
- `POST /v1/policy/build` and its reply (`build`, `saved`, `reloading`)
  are new RPC forms. They are local and not consensus, but scripts and
  the GUI will call them, so the release notes should list them with
  the other `/v1` routes.

## Handed to

- Grey: W-70 to the backlog as a Website row (beside W-68). W-65 and
  W-66 now have a writer; settle them before the tag. Close BLUE-098's
  owed White note.
- Coordinator: W-70 for the Website team with W-68.
- Black: no wire, stored or consensus change. node.json's form is
  unchanged.
