# Credit-series Round 82: compatibility review (White, Part D)

## Summary

Black's Part D called White in on `main` at `a749c90` (records #960) for
the new request forms and reply fields of S9-28 (#959, D522 to D524)
and `poon work -level batch` (#957, D527, D528), and to change WHITE-001
so the pool-wide paths stay "until the tag's floor".

| Item | Verdict |
|---|---|
| `poon claim -parent` on the credit path; `-pool-wide` for the older form | **compatible**: same CLI, new default meaning (release note added). Items travel as existing types 15 and 16 |
| `POST /v1/build` with `previous` and `txs` and no `pool_wide` (was 400); `previous` takes `before-claim:N` | **compatible**: a request that used to be refused now builds; nothing that worked changes. An R80 or R81 node refuses it with its old 400 |
| `rpc.Client.BuildCreditOn`, reply `PendingBuildReply` plus `layer` and `next` in the CLI | **compatible**: the RPC reply is the default build's shape |
| `POST /v1/work/leveled` level `batch`; `LeveledReply.reloading` | **compatible**: a new value for an existing field and an optional new reply field. An older node refuses level `batch` with a clear message |
| Pool-wide paths kept until the tag's floor (D524) | **agreed**; WHITE-001 now says so |
| Bytes, wire types, stored formats, `node.json` | **no change** |

**Nothing blocks the round.** No new finding. GUI condition C-G1 (the
batch rows' old range names) still holds, before the tag.

Checks run at `a749c90`:

- `go vet ./pkg/rpc ./pkg/node ./pkg/engine ./pkg/cli`
- `go test ./pkg/engine -run S928`
- `go test ./pkg/rpc -run 'S928|Leveled|Batch'`
- `go test ./pkg/cli -run 'S928|RivalClaim|BuildNext|Work|TestDocs'`
- `go test ./pkg/p2p -run S928`

All of them pass.

## What White checked

**S9-28 (#959).**

- **On the wire** a credit-path rival claim is a credit entry (15) and
  a pool entry (16) that peers already take and check. No type, form or
  feature is added. A node at the floors (R81) takes and passes it on as
  any rival (Black's terms 2 to 5).
- **RPC.** `/v1/build` without `pool_wide` used to refuse `previous` and
  `txs` with 400. Now it builds the rival when both are given; `previous`
  alone is still 400, and a parent not held or a claim not selected is
  409. So the change only turns an error into a result. `before-claim:N`
  is a new value of `previous`; an older node refuses it as not a hash.
- **Mixed node and CLI.** A new `poon claim -parent` against an R80 or
  R81 node gets the old 400 (`previous` needs `pool_wide`), a clear
  refusal. Against a build from before R80 it would build pool-wide and
  print an empty credit-path reply, the same mixed-version quirk noted in
  CREDIT-ROUND-80D. CLI and node ship together, so this is fine before
  the tag.
- **CLI.** `claim -parent` changes meaning; scripts that want the old
  form add `-pool-wide`. That is a release-note line, now in WHITE-001.

**`poon work -level batch` (#957).**

- `POST /v1/work/leveled` with level `batch` grinds a batch layer and
  takes it in through `AddBatchLayer`, the same path as
  `POST /v1/batch/layer`. The batch layer's bytes and `batchlayers.log`
  are unchanged.
- `reloading` is a new optional reply field (left out when false). On a
  switch the node writes node.json and reloads, as `/v1/batch/layer`
  already did, so no new stored change.
- An older node's `/v1/work/leveled` refused level `batch` by name, so a
  new CLI against it gets a clear error.

**What stays until the tag's floor (D524).** D512's exception, the
`-pool-wide` builds, `GET /v1/layers` and bounty post's RPC `entry` stay
while nodes take types 11 to 13. The owner's W-51 answer (option A) drops
the pre-tag paths at the first tag, so these go at the tag's floor with
11 to 13 and do not become public RPC. This replaces the line in
CREDIT-ROUND-81D's freeze list ("drop them with S9-28") and the R81 line
in WHITE-001.

## For the freeze list

- At the tag's floor: types 11 to 13 stop being taken, and D512's
  exception, the `-pool-wide` builds and `pool_wide`, `GET /v1/layers`
  and bounty's RPC `entry` go with them. Check that the tag build has
  none of them.
- `/v1/build` with `previous` and `txs`, `before-claim:N`, level `batch`
  on `/v1/work/leveled` and `reloading` are public RPC from the tag.
- C-G1 (batch rows' old range names) still open.

## Handed to

- Grey: no new finding. WHITE-001 now has the R82 lines and keeps the
  pool-wide paths until the tag's floor.
- Black: no wire, stored or consensus change from White's side.
