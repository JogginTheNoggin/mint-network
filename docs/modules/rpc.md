# pkg/rpc

## Summary

The node's local control interface: JSON over HTTP on a loopback address,
with a bearer token, for the node's owner and their tools (decision D26).
It submits transactions, entries and layers, asks the node to build entries
and add layers, and reads status, payments and holdings. For the network
it reports on peers, the tracker and a large item's disk wait, and gives the owner
controls over single peers. For watching it has the credit-path reads (pools, a pool's
history, pending transactions, holdings, transactions and addresses), a
live event stream, and endpoints that change what the node follows and apply it at
once ([watch.md](watch.md), [filter.md](filter.md)). `Handler.Routes` lists every route registered, which the view-token test walks (RK13.1, D374). `WalletNode` is a `wallet.Node` over the
interface, so a wallet uses a running node. It is not the peer protocol
(that is `pkg/p2p`). Routes and JSON fields carry the credit-series
names (S8-10, G21.1, D406); old names are not kept. S9-03 (D481) dropped
the old names `poon` printed beside the new ones (D382); the batch
rows' old range names (`first_serial`, `last_serial`, `first_pool`,
`last_pool`) and `poon series info`'s pool rows' `first_serial` and
`last_serial` went in CU-09, once GUI White confirmed C-G1; `poon`
prints no old name now.

## Endpoints

All under `/v1`, all requiring `Authorization: Bearer <token>`, except
`GET /hello`.

**The node proves itself first** (RED-066, D162). `rpc.addr` outlives a
node that stops without cleaning up, and another process may then listen
on its port. So `Dial` and `DialView` first send `GET /hello?nonce=N`
(32 random bytes, no token) and check the reply, `{full, view}`, for
HMAC-SHA256 with their token over `poon-rpc-hello`, the address in
`rpc.addr` and `N`. Only then do they send the token. A stranger knows
neither token, and the node at another address signs that address, so
neither passes. A failed proof is `*NotProvedError`, which wraps
`ErrNotRunning` (a command falls back as when no node runs) and either
the dial error or `ErrNoProof`. Nothing the stranger sent is printed.
`poon doctor` reports either case. An older node has no `/hello`;
restart it after an upgrade.

**Outside callers** (W-68). The Website repository's exporter
(`internal/export` in the website repository, off until it is turned on)
reads `GET /hello`, `/status` (`release`, `counts`), `/peers?counts=1`,
`/series`, and two pool-wide reads this node no longer serves (CO-12a,
D610; they answer 404). The exporter must move to the credit-path reads
(`/credit/pools`, `/credit/holdings`). A rename or retirement of any route it reads must be
told to the Website team.

Two tokens are accepted, both 32 random bytes in hex in files readable
only by the node's user and made on first start. `rpc.token` opens every
endpoint. `rpc.view-token` opens the `GET` endpoints only, and any other
method gets 403 with code `forbidden`. Give the view token to a monitor
(a Prometheus scrape of `/metrics`), a dashboard or any tool that should
only watch the node (GREEN-007). The view token is refused before a body
is read. A request body is at most `MaxBody` (8 MiB), except
`POST /policy/import` with `rpc.token`, which takes up
to `MaxImportBody`, so any bundle `poon policy import` reads fits (RED-045,
D150).

| Method and path | Body or query | Reply |
| --- | --- | --- |
| `GET /status` | | `release` (`version`, `commit`: the running node's release; W-10, D184; a dev build's `commit` is its VCS revision, with `+modified` when its tree had changes, GREEN-059); `series`, a row for each followed series by id (`series`, `builtin` for a built-in series, `pending`: the pending transactions its sets per credit hold; CO-12d, D621); `file_limit` (`known`, `soft`, `need`, `low`; ORANGE-037); `port_map` (D182: `mode`, `state` (off, skipped, trying, advertised, unconfirmed, not_public, failed), `method`, `external`, `advertised`, `lease_seconds`, `since`, `error`, and from GREEN-056 `gateway` (the router asked), `reason` (why a skipped mapping is not asked for) and `next_try` (when a failed or removed mapping is asked for again); absent without a peer host); `bounty` (`post`, `take`, `notes`; W-30); `policy_changed` when node.json differs, outside the grind section, from the policy the node runs, so a change waits for a reload (GREEN-037). The pool rows, `replay`, `snapshots` and `bodies` went with the node's pool logs (CO-12d, D621) |
| `GET /series` | | followed series with their params; a variable series adds `variable{released, next_part, credits, units, release}` (D166); the built-in default series adds `"builtin": "default"`, on its full id only (D170) |
| `POST /batch/layer` | `{series, layer: {level, target, nonce}}` | `{counted, switched, reloading}`: counts a batch layer in the series' batch versions and keeps it in `batchlayers.log` (D272); when the versions then select another chain the node writes it to node.json and reloads (D270) |
| `POST /batch/release` | `{release, no_reload}` | `{series, batch, batches, credits, added, saved, in_place, reloading}`: checks a batch release of a series that grows in full, keeps it in node.json when newer than the one held, and takes it in place (the new batch's pools followed and indexed, the release passed on to peers, `in_place`), or reloads the node when it cannot (`reloading`; `no_reload` only saves); 404 for a series not listed (D166, D168). A release of another version of an explicit chain answers `rival: true`: held in the series' batch versions and kept in `versions.json`, passed on to peers, the chain the node runs unchanged (D266) |
| `POST /tx` | `{tx}` | `{series, pool, tid, forward}`: `Node.SubmitTx`; the transaction is checked in full at its credit's head and held if the pending set per credit takes it, forwarded (D404) and kept in `creditpending.log` (D405). Nothing pool-wide is asked first (CO-12b, D617); `credit_only` went with it |
| `POST /build` | `{series, pool, max_tries, previous, txs}` | On the credit path, the only path since CO-04 (D613; `pool_wide`, `device`, `threads` and `for` are refused as unknown fields, RED-231, D614): the default `PendingBuildReply` (S9-27, D503), `max_tries` at most `MaxBuildTries` (2^24) per entry, 0 meaning that; the search holds no lock and stops if the client goes away (D99). `previous` and `txs` go together and build a rival (S9-28, D522): `txs` (hex, at most 1024) all of one credit of `pool`, in a credit entry on that credit's head after pool entry `previous` (a pool entry hash, `root` for the pool root, or `before-claim:N` with N that credit), and a pool entry on `previous` naming it. With a claim, it is a rival claim. The reply has that one credit entry and the pool entry; 409 for a parent not held or a credit whose claim the selected history does not hold, 400 for `previous` without `txs` or `txs` of two credits |
| `POST /build/credit` | `{series, credit_serial_id, max_tries}` | `{kind: "credit-entry", hash, pool, pool_id, credit_serial_id, txs, strength, known, switched}`: builds credit `credit_serial_id`'s next credit entry on the credit path (`Node.BuildCredit`, S8-15, D368); `max_tries` at most `MaxBuildTries` (0: that); nothing pending is `nothing_pending`, a build the `build` settings leave out `conflict` (D367) |
| `POST /build/pool` | `{series, pool, max_tries}` | `{kind: "pool-entry", hash, pool, pool_id, credits, strength, known, selected, switched}`: builds pool `pool`'s next pool entry (`Node.BuildPool`); `selected` when the pool's selected history now ends in it |
| `POST /work/leveled` | `{series, pool, level, target, start, tries, device, threads, for}` | `{level, target, hash, strength, switched, grind, reloading}`: grinds a layer at `level` (pool-entry, credit-entry, transaction) on a target of that pool the node holds (`Node.WorkLeveled`, S8-08); tries bounded as `/work`'s; a target not held is `conflict`. Level `batch` (D527): `target` is a batch version id the node holds, `pool` and `credit_serial_id` are left out; the layer is ground and taken in as `POST /batch/layer` takes one (`Node.WorkBatchLayer`), counted, kept and passed on; `switched` says the versions now select another chain, and `reloading` that the node reloads to run it; a series with no batch versions (an implied one) is `not_found` |
| `GET /settlement?series&serial&tid[&at&threshold]` | | `{tid, credit_id, level, tx_pending, tx_layers, pending_entry, pending_own, selected, pool_entry, credit_entry, own, from, bar, margin, batch, batch_from, batch_selected}`: what protects the transaction at each level under the selected batch versions (`Engine.Settlement`, S8-06, S8-10, D373); `margin` (`{rival_tip, fork, spend, payment, rival_weight, margin, behind, rivals}`, only when the transaction is selected and the node holds an inactive history with a conflicting spend) is the margin against the heaviest such rival (PP 7.3, D393, D394), a local read that `settled` never uses; it covers conflicts with this transaction's own inputs (or a claim's credit) only, not a double spend of a transaction it builds on, so no `margin` means no such rival is held, not that the payment is safe: `bar` is the safe bound (PP 7.5, D398); the read costs the conflicting spends plus the held tips times the forks, not their product (RED-216, D398); with `at` (transaction, credit-entry, pool-entry, batch) and `threshold` (a weight) also `settled`, a local read; bad input is 400 |
| `GET /credit/holdings?series&serial` | | `[{tid, index, address, amount}]` from the credit's chain at its head in its pool's selected history (`Engine.CreditHoldings`, D373) |
| `GET /credit/pending?series&serial` | | `[{tid, tx}]`: the pending set per credit (D373) |
| `GET /credit/address?series&id[&serial...][&from][&credits][&holdings]` | | `{series, address, balance, credits, holdings: [{credit_id, credit_serial_id, tid, index, amount}], holdings_count, pending: [{credit_id, credit_serial_id, tid, received, spends}], credits_read, next}`: address `id` read by credit on the credit path (`Engine.CreditAddress`, S8-14, D390); the `serial` credits (at most 4,096), or else the credits the node holds a credit entry or pending transaction of from serial `from` on, `credits` at a time (default 256, at most 4,096), `next` the `from` of the rest; `holdings` keeps the first rows, `balance` and `holdings_count` cover all read; bad input is 400 |
| `GET /proof/head?series&serial[&at]` | | `{series, proof: {pool_id, credit_serial_id, pool_entry, head, siblings}, pool_entry_bytes}`: credit `serial`'s head proof as of held pool entry `at` (default: the selected tip); not found before any pool entry or for an entry not held (S8-17, D375). The view token is served only as of the tip or the last `credit.proof_window` pool entries of the selected history (403 `forbidden` past it); the full token as of any held pool entry (RED-214, D376). `rpc.CheckHeadProof(series, proof)` checks one with the series alone, including `poolentry.CheckForm`; it binds the head to that pool entry only, and the pool entry's place in a history, its weight and whether it is selected are not checked (RED-213, D376) |
| `POST /work` | `{series, pool, entry, start, tries, device, threads, for}` | a pool-entry layer on the credit path (since CO-04 the only path, D613; `pool_wide` is refused as an unknown field): on pool entry `entry`, or the pool's selected pool entry when it is zero, with `/work/leveled`'s reply (`LeveledReply`); `tries` 1 to the node's cap, or 0 with `for`; the cap is 2^24, or 2^(floor + 4) for a series whose layer floor (`min_layer_strength`) makes that larger, at most 2^40 (`rpc.WorkTriesFor`, D168) |
| `GET /grind/devices` | | `{devices}`: what the node grinds on ([grind.md](grind.md)) |
| `GET /grind` | | every grind job, running and recently ended |
| `POST /grind` | a `grind.Spec`: `{target, series, pools, device, threads, for, hours, level, pool_id, lease}` | the job; 503 `full` at 16 jobs, 400 for a bad spec (including `tx:TID` or a hash with no level, RED-226; `until_from` is an unknown field since D613), a device that cannot grind (unless `hours` is set), or a `source` other than `user` (D111) |
| `POST /grind/{id}/renew` | | renews the job's lease; the job |
| `GET /grind/schedule` | | `{grind, version, limits}`: `node.json`'s grind section, a name for its content, and the bounds it is checked against (`max_jobs`, `max_threads`; D130) |
| `PUT /grind/schedule` | a grind section `{device, threads, jobs}`; optional `If-Match: "VERSION"` | saves it and applies it without a reload: the policy's jobs taken out stop and the ones added start, the rest run on (all restart when a default changes), and user jobs run on; `{grind, version, started, failed}`: `started` is the running job of each scheduled job, kept or new (D135), with why a job did not start, by index; 422 `invalid` for a section that does not validate; 409 `conflict` when `If-Match` names an older version (D125) |
| `POST /grind/schedule/edit` | `{remove: [{n, job}], remove_all, add: [job], set: {device, threads}, version}` | applies the edit to the section the node holds, under its lock, so edits made at once all apply; a removal names the whole job at number `n`, so a stale number is refused with 409 `conflict` rather than removing another job; reply as for `PUT` (GUI-014, D125) |
| `GET /grind/{id}` | | one job |
| `DELETE /grind/{id}` | | stops it; the job as it ended |
| `DELETE /grind` | `?source=user` (optional) | stops every job (or only those made over the RPC) |
| `GET /peers` | | `{node_id, listen, peers: [{id, addr, key, outbound, agent, listen, coverage, categories: {policy: {category, points, partial}}, since, sent, received, release, claimed_features}], book: [{addr, source, added, last_tried, failures, policies: [{section, state, last_heard}]}]}` With `?counts=1` the book is left out (`book: []`) and `counts: {addresses, connected, states: {state: n}, releases: {release: n}}` is added (`releases` counts connected peers by the release their hello names, D186); an address counts under each state it holds for some scope (D164) |
| `GET /tracking` | `addr` (optional) | without: `{tracked: {key: status}, ranges: {range: until}}`; with: that address's record (`key, status, template, settings, flags, policies: {policy: measures and points}, log`) |
| `GET /chases` | | `{disk_wait_since}`: set while an item sent in parts waits for disk space (C49 term 6); the queue's `groups` went with CO-12e (D625) |
| `POST /peer` | `{addr, action, seconds, range, what, template, label, keep, imported}` | `{key, closed, held, kept, promoted, status}`; actions `timeout`, `block` (`seconds: -1` until unblocked, `range` for the whole network range), `unblock`, `clear` (`what`: flags, measures, all), `template`, `delete`; and (D157) `add` (a candidate for every followed scope, with `label`; `keep` also lists it in node.json's `p2p.peers`), `remove` (delete, and out of `p2p.peers`), `label` (`""` clears it), `connect` (dial `addr` now, or with `imported` and no `addr` make every unlisted address from an imported peer file a candidate) |
| `POST /peers/forget-imported` | `{dry_run}` | `{imported, forgotten}`: counts, or takes out, the addresses known only from imported peer files (`peers.Book.ForgetImported`, RED-058, D158) |
| `POST /peers/import` | `{file, options: {blocks, ranges}, dry_run, if_digest, file_digest}` | `{plan, applied}`: a peer file (`peerport.Import`, D157) into the book and tracker. Every address arrives unlisted; blocks only with `blocks`, range blocks only with `ranges` too, adding or lengthening only. With `if_digest` an apply applies only the plan with that digest, made in the same call (409 `conflict` otherwise, RED-062). `file_digest` is the SHA-256 of the file as the caller read it, which the import digest covers and the file's JSON leaves out (D164). The body may be up to `MaxPeerImportBody`. 422 `invalid` for a file that does not check |

### Views, watching and following

`GET /watch` takes the filter's query parameters (`series`, `pool`,
`serial`, `address`, `policy`, `tid`, `kind`, each comma-separated; see
[filter.md](filter.md)). Where a `series` is needed it may be left out
when the node follows exactly one series. Reply shapes are in
[watch.md](watch.md). The reads of pools, pending transactions,
holdings, transactions and addresses are the credit-path routes above
(D610).

| Method and path | Query or body | Reply |
| --- | --- | --- |
| `GET /watch` | filter | A stream of newline-delimited JSON events with `hello`, `ping`, `missed` and `end` notices; it ends on a reload |
| `GET /follow` | | `{follow, pools}`: the node policy's follow list and the pools followed now, each with `series`, `pool`, `start_credit_serial_id` and `end_credit_serial_id` (the pool-wide numbers went in CO-12d, D621) |
| `POST /follow` | `{remove, replace, issuer, series, pools, credits, no_reload}` | `{follow, pools, reloading}`; saves the changed node policy and, unless `no_reload`, reloads the node after replying. `replace` puts `pools` and `credits` in place of the series' rule in one change (GUI-018, D139) |
| `POST /policy/import` | `{policy, options: {prefer_file, replace, settings, full, series_only, settings_only, map_paths: [{from, to}]}, dry_run, no_reload}` | `{plan, saved, reloading}`: takes only what to follow unless `settings` or `full` (D150), and with `settings_only` only the settings (`poon settings import`, D155); the plan's `fit` lists what may not fit the node's machine; the body may be up to `MaxImportBody` (any bundle the CLI reads); merges a node policy from a bundle into the node's (`nodepolicy.Merge`) under the same lock as `/follow`, saves it unless `dry_run` or nothing changes, and reloads unless `no_reload`. 422 `invalid` when the result would not validate. The `rpc` section is never taken, even with `full`: it changes only in node.json with the node stopped, so a token holder cannot open the interface to the network (D149) |
| `POST /policy/build` | `{change: {off, no_credit_entries, no_pool_entries, rivals, for}, no_reload}` | `{build, saved, reloading}`: changes the building choices of node.json (D367; each field given replaces that choice, `for` the whole list), checked whole before saving, then reloads to apply them; `build` spells out every choice with its default and bounds (`nodepolicy.BuildView`); 422 for a value out of range (S9-03, D480) |
| `POST /policy/limits` | `{set: {NAME: VALUE}, no_reload}` | `{limits, saved, in_place, reloading}`: sets bounded settings of node.json by name (`nodepolicy.Bounds`; 0 is the default), checked whole before saving, then applies them: in place (`in_place`) when every changed limit is one `nodepolicy.InPlace` names and node.json holds nothing else the node does not run yet, else by a reload (`reloading`); 422 for a name or value out of range (D161, D168). Each entry of `limits` has `in_place`, whether a running node applies that limit without a reload (D170) |
| `POST /reload` | `{}` | `{reloading: true}`; the node applies its node policy again. 422 `invalid` when `node.json` does not load, and the node keeps its current policy |
| `GET /metrics` | | What `/status` and `/peers` report, in Prometheus text format 0.0.4 (`poon_series_pending` a followed series, `poon_peers_connected`, …; the `poon_pool_*` and entry cache and body gauges went in CO-12d, D621); a scraper sends the token as a bearer token (GREEN-002) |

A reload restarts the interface: `rpc.addr` is written again and the next
call should `Dial` afresh. `/watch` replies `not_found` without a hub, the grind jobs without a
grind manager (build and work still grind, and `/grind/devices` answers),
and `/reload` and a reloading `/follow` without a reload function (an
interface served by `Serve` rather than `pkg/daemon`).

The p2p endpoints reply `not_found` when p2p is not running. A status is
`{flag_total, timed_out_until, blocked_until, timed_out, blocked,
priority}`.

Items are hex of their byte form; hashes are hex; weights are decimal
strings. Errors are `{"error", "code"}` with codes `bad_request`,
`unauthorized`, `not_found`, `conflict`, `invalid`, `full`,
`nothing_pending`, `waiting`, `internal`, and a matching HTTP status.
`waiting` (409) is a transaction on a part of a variable series that this
node has no release for yet: it is not invalid, and is taken once the
release is given (D166).

## API

- `NewHandler(node, token)` and `SetHost(host)`, `Serve(ctx, node, ready)`
  (writes `rpc.addr`, creates the token, shuts down cleanly),
  `ServeHost(ctx, node, host, ready)`, `LoadOrCreateToken(dir)`,
  `LoadOrCreateViewToken(dir)` and `SetViewToken(tok)` for the read-only token.
- `Client`: `NewClient(addr, token)`, `Dial(dir)`, `DialView(dir)` (the
  view token), and one method per
  endpoint (`Tracking`, `TrackingOf`, `Chases`, `Peer` for the new ones).
  Errors from the node are `*rpc.Error`.
- `ServeWith(ctx, node, ServeConfig{Host, Hub, Reload, Grind}, ready)` is what
  `pkg/daemon` uses; it closes the hub before shutting down so watch
  streams end cleanly. `SetHub` and `SetReload` do the same on a handler.
- Client view methods: `Pools`, `History`, `Pending`, `Unspent`, `Tx`,
  `Address`, `Follows`, `Follow`, `Reload`, and `Watch(ctx, f, fn)`,
  which calls fn for each line until the stream ends.
- Grinding: `GrindDevices`, `GrindJobs`, `GrindJob`, `GrindStart`,
  `GrindStop`, `GrindStopAll`; `SetGrind(manager)` on a handler.
  `ErrNotRunning` wraps a `Dial` with no node.
- `manage.go` holds the tracking, chase and peer endpoints; `view.go`
  the views, watch, follow and reload; `grind.go` grinding.

## Notes

Submitted items are taken in as `Pushed` (a wallet is an unlisted node);
build and work are `Local`. A work request holds its connection while it
grinds, so it is capped at 2^24 nonces or 4 minutes; longer work is a
grind job. `/metrics` adds `poon_grind_tries_total{device,hash}` and
`poon_grind_jobs{state}` when the node runs jobs.

## Wallets

`NewCreditWalletNode(client, series, tidOf)` returns a `wallet.Node` over
a client. `Holdings` reads `GET /credit/holdings` and `Payment` reads `GET
/settlement`: a payment is selected only in a batch version on the
selected chain, and pending while the pending set, a pending credit entry
or a pool entry off the selected batch chain holds it (S8-14, D373). The
wallet takes no rival or margin from it; `GET /settlement`'s `margin` is
the node's to show (RED-230, D611). `Submit` posts a transaction. A
transaction the node already holds is not an error for a wallet: when
`POST /tx` refuses one with a conflict (seen or spent), `Submit` asks
`Payment` and succeeds if the node holds it pending or selected. See
[wallet.md](wallet.md).

## Types

Every exported type, with the first sentence of its doc comment (step 9, S9-18, D453). When a type is added, renamed or removed, change its row here.

| Type | What it is |
| --- | --- |
| `BatchChainReply` | BatchChainReply is a page of a series' selected batch chain (D383). |
| `BatchInfo` | BatchInfo is what a node knows of a series' batch chain, worked out by the node so a front end holds no rule of its own (GUI-GREEN-050). |
| `BatchLayerReply` | BatchLayerReply says what the node did with it: counted in the series' batch versions and kept in versions.json; switched when the versions now select another chain, written to node.json, and the node reloads. |
| `BatchLayerRequest` | BatchLayerRequest gives the running node a layer on a batch of an explicit series (D270). |
| `BatchVersion` | BatchVersion is one batch version as the batch reads show it (D383). |
| `BatchVersions` | BatchVersions is every held version of one batch: the selected one and its rivals. |
| `BatchVersionsReply` | BatchVersionsReply lists the held versions of batches batch to batch+count-1, by batch and then by id (D383, S8-13). |
| `BookCounts` | BookCounts is a peer book's size without its records, for a view that refreshes often: a full book of 16,384 addresses is about 12.8 MB of JSON (GUI ORANGE-017). |
| `BountyAskReply` | BountyAskReply says how many peers were asked. |
| `BountyAskRequest` | BountyAskRequest asks peers for their open offers. |
| `BountyIDRequest` | BountyIDRequest names one offer. |
| `BountyPaidReply` | BountyPaidReply says whether the grinder was told. |
| `BountyPaidRequest` | BountyPaidRequest records the payment of an accepted claim. |
| `BountyPostReply` | BountyPostReply is the posted offer and how many peers it went to. |
| `BountyPostRequest` | BountyPostRequest posts an offer: a layer at Level on Target (S8-09, D386), kind 2. The pool-wide offer's entry and find_pool went with CO-05b (D615) and are unknown fields. |
| `BountyReply` | BountyReply is the market as this node sees it. |
| `BountyStatus` | BountyStatus is the market's part of the status. |
| `BountyWorkReply` | BountyWorkReply is what came of a work call. |
| `BountyWorkRequest` | BountyWorkRequest takes a lease on a peer's offer, grinds the layer and claims it, paid to PayTo. |
| `BuildPolicyReply` | BuildPolicyReply is the building choices after the change, whether node.json changed, and whether the node is reloading to apply it. |
| `BuildPolicyRequest` | BuildPolicyRequest changes the node's building choices (D367) in node.json and applies them with a reload (poon policy build, D480). |
| `BuildRequest` | BuildRequest asks the node to build an entry from its pending transactions. |
| `BuiltReply` | BuiltReply reports a credit or pool entry the node built and took in. |
| `ChasesReply` | ChasesReply is the reply of GET /v1/chases. |
| `Client` | Client calls a node's interface. |
| `CreditAddressHolding` | CreditAddressHolding is one portion the address holds. |
| `CreditAddressPending` | CreditAddressPending is one pending transaction that pays the address (received units) or spends portions it holds (spends). |
| `CreditAddressQuery` | CreditAddressQuery is what the address read by credit asks. |
| `CreditAddressReply` | CreditAddressReply is the address read by credit. |
| `CreditBuildRequest` | CreditBuildRequest asks the node to build credit Serial's next credit entry from its pending transactions. |
| `CreditChainReply` | CreditChainReply is a page of the credit chain read: a credit's head in its pool's selected history and the credit entries from its credit root to it, oldest first, in hex. |
| `CreditHead` | CreditHead is a credit's head at the selected tip; Root says it is the credit's credit_root (no credit entry of it is selected). |
| `CreditPendingTx` | CreditPendingTx is one transaction the pending set per credit holds. |
| `CreditPendingOfCredit` | CreditPendingOfCredit is one credit's pending transactions in `GET /v1/credit/pool/pending` (S9-03, D500). |
| `CreditPoolPendingReply` | CreditPoolPendingReply is one pool's pending transactions per credit, by credit serial (`GET /v1/credit/pool/pending`, S9-03, D500). |
| `CreditPoolRow` | CreditPoolRow is one pool on the credit path: its first and last credit serial (CU-17), followed, tip, height, weight and pending (`GET /v1/credit/pools`, S9-03, D500). |
| `CreditPoolsReply` | CreditPoolsReply is a page of a series' pools on the credit path, with the pool count and the next page's first pool (`GET /v1/credit/pools`, S9-03, D500). |
| `CreditTxReply` | CreditTxReply is where a transaction stands on the credit path: the settlement read with its credit, whether the node holds it, and its bytes (`GET /v1/credit/tx`, S9-03, D500). |
| `CreditProof` | CreditProof is a credit proof as GET /v1/proof/credit serves it and poon proof credit writes it. |
| `CreditProofCheck` | CreditProofCheck is what CheckCreditProof learned. |
| `DevicesReply` | DevicesReply is the reply of /v1/grind/devices. |
| `Error` | Error is an error reply. |
| `FollowReply` | FollowReply lists what the node policy follows and the pools the running node follows. |
| `FollowRequest` | FollowRequest adds to or removes from the node policy's follow list (nodepolicy.AddFollow, RemoveFollow) or, with Replace, puts Pools, Batches and Credits in place of the series' rule (nodepolicy.ReplaceFollow) in one change, and, unless NoReload, applies it. |
| `ForgetImportedReply` | ForgetImportedReply says how many records are known only from imported files, and how many were forgotten. |
| `ForgetImportedRequest` | ForgetImportedRequest forgets the addresses known only from imported peer files (peers.Book.ForgetImported, RED-058). |
| `GrindOptions` | GrindOptions choose how a build or work request grinds. |
| `GrindStats` | GrindStats is how a build or work request ground. |
| `Handler` | Handler serves the interface for one node. |
| `HeadProof` | HeadProof is a head proof as poon proof head writes it and poon proof check reads it. |
| `HelloReply` | HelloReply proves the server holds the node's tokens: Full is the MAC with the full token, View the one with the view token ("" for none). |
| `HistoryCredit` | HistoryCredit is a credit entry a pool entry lists. |
| `Holding` | Holding is one unspent portion. |
| `LevelLayersReply` | LevelLayersReply is what the node counts on one target at one level (D385): its weight, how many layers, and a page of their nonces in the order counted, from position from. |
| `LeveledReply` | LeveledReply reports a leveled layer the node ground and counted. |
| `LeveledWorkRequest` | LeveledWorkRequest asks the node to grind a layer at Level ("pool-entry", "credit-entry" or "transaction") on Target, an item of pool Pool it holds (S8-08, S8-15); no target is the selected tip at the level (S9-27, D505). |
| `LimitsReply` | LimitsReply is every bounded setting after the change, whether node.json changed, and whether the node is reloading to apply it. |
| `LimitsRequest` | LimitsRequest sets bounded settings of node.json by name (D161): 0 puts one back to its default. |
| `MarginReply` | MarginReply is the margin against the heaviest known rival holding a spend that conflicts with the payment (PP 7.3, S8-06, D393, D394): RivalTip is that history's tip, Fork the last pool entry it shares with the selected history (the pool root when none), Spend the conflicting tid, Payment and RivalWeight each history's weight after the fork, and Margin how far the payment is ahead (Behind: how far behind, seen only between a layer and the reselect it calls for). |
| `NotProvedError` | NotProvedError is what Dial returns when the server at the address in rpc.addr did not prove it knows the node's token: nothing answers there (Err is the dial error), or something that is not this node does (Err wraps ErrNoProof). |
| `PendingBuildReply` | PendingBuildReply reports /v1/build's default on the credit path (S9-27, D503): the credit entries built, one per credit of the pool with pending transactions, and the pool entry naming them, if one was. |
| `PeerReply` | PeerReply says what an action did. |
| `PeerRequest` | PeerRequest is one action on a peer, by address. |
| `PeersImportReply` | PeersImportReply is the plan, and whether it was applied. |
| `PeersImportRequest` | PeersImportRequest imports a peer file into the running node's book and tracker (peerport.Import, D157). |
| `PeersReply` | PeersReply is the reply of /v1/peers. |
| `PolicyImportReply` | PolicyImportReply is the plan, and whether it was saved and is being applied. |
| `PolicyImportRequest` | PolicyImportRequest merges a node policy from a bundle into the running node's (nodepolicy.Merge, D149). |
| `PoolBuildRequest` | PoolBuildRequest asks the node to build pool Pool's next pool entry from the pending credit entries that extend its selected tip's heads. |
| `PoolHistoryEntry` | PoolHistoryEntry is one pool entry of a selected history: own(p), the layers it counts and the history's weight up to it. |
| `PoolHistoryQuery` | PoolHistoryQuery is what a pool history read asks for; zero fields take the defaults. |
| `PoolHistoryReply` | PoolHistoryReply is a page of one pool's selected history (D384). |
| `PoolRef` | PoolRef names a pool in a request. |
| `PoolRival` | PoolRival is an inactive history's tip and its weight. |
| `ReleaseReply` | ReleaseReply says what the node did with a release. |
| `ReleaseRequest` | ReleaseRequest gives the node a release of a batch of a series that grows (D166, D235). |
| `ScheduleReply` | ScheduleReply is the grind section of node.json and, after a change, the jobs it started and why any did not start. |
| `SeriesInfo` | SeriesInfo is one series in a series reply. |
| `SeriesStatus` | SeriesStatus is one followed series in a status reply: the pending transactions its sets per credit hold (CO-12d, D621). |
| `ServeConfig` | ServeConfig is what an interface reports on and controls beside the node. |
| `SettlementReply` | SettlementReply is what protects one transaction at each level (PP 7.2 and 7.4, G19.4, S8-06): Level is the highest it rests on (none, transaction, credit-entry or pool-entry), and each level's fields name the item it rests on. |
| `StatusReply` | StatusReply is the reply to GET /v1/status. |
| `TrackingReply` | TrackingReply is the reply of GET /v1/tracking without an address. |
| `TxReply` | TxReply reports a kept transaction. |
| `TxRequest` | TxRequest submits a transaction. |
| `WalletNode` | WalletNode is a wallet.Node over this interface: a wallet reading from and sending to a running node. |
| `WorkRequest` | WorkRequest asks the node to add a layer to an entry. |
