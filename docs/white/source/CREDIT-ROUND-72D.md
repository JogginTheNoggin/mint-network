# Credit-series Round 72: compatibility review (White, Part D)

## Summary

Grey called White into Part D on `main` at `a4b8943` (after #826). What
matters for compatibility:

- **D404 and D405 (#823):** a payment taken on the credit path alone is
  now forwarded on type 10 as any pending transaction is. It is also kept
  across a restart in a new stored file, `creditpending.log`, in the
  node's directory. The file is a `store` log of `KindTx` records, each
  one `tx.Encode`, and it is rewritten with what is still held at start,
  at a clean close, and when it grows past twice what is held.
- **D406 (#824):** the last RPC routes and JSON fields are renamed into
  credit-series names. `POST /v1/series/release` becomes
  `/v1/batch/release`, and `/v1/series/batch-layer` becomes
  `/v1/batch/layer`, with the old paths answering 404. Fields:
  `serial` becomes `credit_serial_id` in four replies, `parent` becomes
  `previous`, `branches` becomes `inactive_histories`, and the metric
  `poon_pool_branches` becomes `poon_pool_inactive_histories`.
  `poon status` and `poon layers` keep the old field names beside the new
  ones until S8-18.

| Item | Verdict |
|---|---|
| `creditpending.log`, upgrade | **compatible**: the file is created empty, with no change to any existing file |
| `creditpending.log`, downgrade | **compatible**: an older binary never opens it (the directory scans look only in `pools/` and `poolitems/`), so the credit-only pending payments are lost on a rollback, as they were before D405, and the wallet resends them (RK10.2). On upgrade again, each record is checked in full at its credit's head, and those that no longer apply are dropped |
| A credit-only payment forwarded to an older peer | **compatible**: the older peer refuses it (missing input) with **no offence**, because only a bad witness is an offence on type 10 (RED-009). Its bytes are the transaction's bytes, unchanged |
| RPC route and field renames, within this repository | **compatible**: every `poon` command and the GUI use `rpc.Client` from the same build. `poon status` and `poon layers` keep the old names until S8-18 |
| RPC renames, outside this repository | **not true that nothing outside calls the RPC**: the Website team's exporter does (W-68, backlog, Website team) |
| Wire and stored forms, other than the new file | **no change** |

**Nothing blocks the round.** There is one new backlog finding, W-68,
for the Website team, and nothing can reach it today because the
exporter is held off.

Checks run at `a4b8943`:

- `go vet ./pkg/node ./pkg/rpc ./pkg/watch ./pkg/engine ./pkg/p2p`
- `go test ./pkg/node -run 'D405|Credit'`
- `go test ./pkg/p2p -run 'D404|D401|S819'`
- `go test ./pkg/rpc ./pkg/watch`
- `go test ./pkg/cli -run 'Status|Layers|Release|Batch|S810'`

All of them pass.

## What White checked

- **The new file's form.** It is the same `store` log as the pool logs:
  header, records and a cut damaged end. It holds only `KindTx` with
  `tx.Encode`, so it adds no new record kind and no new byte form. A
  record that doesn't decode is counted as dead and dropped, and so is a
  record of another kind. A future release adding a field to these
  records would need a new kind number, as kind 8 did (R57).
- **Downgrade and upgrade again.** An older binary doesn't know the file
  and doesn't scan the top of the node's directory, so it neither reads
  nor deletes the file. If the owner upgrades again later, the stale
  records are taken with origin `Stored`, never forwarded from the file,
  and checked in full. They are held only if they still apply under
  `credit.pending_tx_per_credit` and `max_pending`. So a stale file costs
  nothing but pending payments.
- **Forwarding to older peers.** `forward.go` sends `ev.Forward` items on
  type 10 to every peer of the section, whatever its version. A peer from
  before D388 checks the transaction against its pool-wide pending pool,
  which lacks the inputs, and refuses it as a lack of information.
  `HandleTxFrom`'s caller marks only `tx.ErrWitness` as an offence, so an
  honest forwarder is never punished. A peer from D388 to D403 refuses it
  the same way, because it took credit-only payments but did not take
  them from peers. This costs the sender some of each peer's
  `KindTx` budget, at the rate it already forwards payments.
- **The renames within this repository.** `TestS810RenamedRoutesAndFields`
  walks the route table and checks that no old word remains. The GUI e2e
  runs pass unchanged, because the two fields it reads (`branches` and
  `parent`) are kept until S8-18. The metric rename affects any
  dashboard on a node's `/metrics`. No release has shipped, so this goes
  in the first release's notes only if a release is cut before S8-18.

## Findings

### W-68 (backlog, Website team, before the exporter goes live): the Website exporter calls the node RPC

D406 says nothing outside this repository calls the RPC. The Website
repository's exporter does (`internal/export` in mint-net-webpage, held
off until the owner turns it on). It reads:

- `/v1/hello`, `/v1/status`, `/v1/peers?counts=1` and `/v1/series`.
  These are unchanged, and the exporter reads only `release` and
  `counts` from `/v1/status`, not `branches`.
- `/v1/pools` and `/v1/unspent`, which are pool-wide reads. They still
  answer, but S8-19 retires the pool-wide path for a credit series, so
  they will go empty or away.
- `/v1/ledger`, which today's node doesn't serve. The node has
  `/v1/history`, from before this round, so the exporter's claims read
  already fails against `main`.

**Suggested fix:**

- **For the Website team** (through the coordinator, like W-61): before
  the exporter goes live, move its reads to the credit-series routes.
  That means `/v1/history`, or `/v1/pool/history` with `/v1/credit/...`
  in place of `/v1/pools` and `/v1/unspent`, which also follows the
  credit-series data the site shows. Its tests mock the old routes, so
  they pass today while the real node refuses.
- **For Source (Grey):** list the routes the exporter uses as an outside
  caller in `docs/modules/rpc.md`, so a later rename names the Website
  team in its decision.

Nothing can reach it today, because the exporter is not running.

## Still open

W-62 to W-66 are still backlog.

## For the freeze list

- `creditpending.log` holds `store` `KindTx` records of `tx.Encode`
  bytes. A new field means a new record kind.
- The RPC routes and JSON names after D406 are local, but the Website
  exporter depends on some of them (W-68).

## Handed to

- Grey: no in-round item. Note W-68 in `docs/modules/rpc.md`.
- The coordinator, for the Website team: W-68 (backlog, before the
  exporter goes live).
- Black: no change to consensus. Only bytes peers already accept are
  forwarded, and the new file is local.
