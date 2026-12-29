# pkg/watch

## Summary

Lets a node's owner follow what the node holds live. The **hub** turns
every item the node keeps into events and fans them out to subscribers,
each with its own filter (a [`filter.Filter`](filter.md), so the command
line, the RPC and the GUI select items the same way). The pool-wide
**views** went in CO-12a (D610): every read is on the credit path, in
`pkg/rpc` (creditviews.go, creditread.go). What is left here is `Pools`,
which the follow reply reads until CO-12c (`Export` went with the history
file, D613). Nothing here
changes the node. Decisions D90 (filter), D91 (stream), D610, D613.

## Views

| Call | Returns | Filter fields used |
| --- | --- | --- |
| `Pools(e, f)` | `[]Pool`: series, pool, `start_credit_serial_id` and `end_credit_serial_id` of each followed pool, for `poon follow`'s reply; the pool-wide tip, height, weight, entries, `inactive_histories`, pending and `stored_records` went in CO-12d (D621) | series, pool, serial |

A transaction appears as `Tx`: `tid`, `series`, `pool_id`, `serial`, `claim`,
`inputs` (`tid`, `index`, and `address` when the witness shows it),
`outputs` (`index`, `address`, `amount`), `addresses` (every address it
touches), `amount` (sum of outputs) and `size`. The address of a spent
input is the address its witness's policy makes under the series hash.

## The event stream

`NewHub(node)` observes the node. `hub.Subscribe(f, buffer)` returns a
`Sub` whose channel `C` carries the events `f` selects, in the order the
node kept the items. A subscriber more than `buffer` events behind
(default `DefaultBuffer` 1024) loses events instead of slowing the node;
`Missed()` says how many and resets the count. `Close` ends one
subscriber, `hub.Close` all of them. While nobody is subscribed the hub
costs almost nothing.

### Event JSON

One object per event. Hashes are hex, weights are decimal strings, times
are RFC 3339 UTC.

```json
{
  "seq": 42,
  "time": "2026-10-27T21:00:00Z",
  "kind": "tx",
  "series": "<hex>",
  "pool": 1,
  "origin": "pushed",
  "from": "203.0.113.5:7733",
  "tx": { "tid": "<hex>", "credit_serial_id": 5, "inputs": [], "outputs": [], "...": "as Tx above" },
  "tid": "<hex>",
  "missed": 0
}
```

Renamed fields (S8-16, D382): `serial` is `credit_serial_id`,
`first_serial` and `last_serial` are `start_credit_serial_id` and
`end_credit_serial_id`, `branches` is `inactive_histories`, a holding's
`input` is `portion`, an entry's `parent` is `previous`, and a switch's
`reverted` and `applied` are `out` and `in` (now on `history-switch`). The same holds for `poon
layers` (an entry's `parent` is `previous`) and `poon status` (a pool's
`branches` is `inactive_histories`, also in `-counts`), D406. Until S9-03
each old name was printed beside the new one (`watch.OldNames`, D382);
S9-03 dropped them once the GUI read the new names (D481), so only the
new names are printed.

`seq`, `time`, `kind`, `series` and `pool` are always printed. `weight`,
the pool-wide selected weight after the item, went in CO-12d (D621): no
event had set it since CO-12c (D619). `origin` is `pushed`, `requested`,
`local` or `stored`; `from` names the peer that sent the item. The other
fields depend on the kind:

| Kind | When | Fields |
| --- | --- | --- |
| `tx` | A transaction became pending | `tx`, `tid` |
| `dropped` | A pending transaction the set per credit let go of: a recheck at its credit's head found it no longer valid, its credit is no longer routed, or it waited past `credit.pending_age_seconds`. Since CO-12d (D621, shared list S18) the credit set sends it; one a selected or pending credit entry now holds was included and is not sent. The set no longer holds it, so no credit or pool is named (`pool` is 0) | `tid` |
| `grind` | A grind job started, chose a plan, made progress, found a layer or entry, waited or ended ([grind.md](grind.md)) | `grind`: `{job, kind (start, plan, progress, found, waiting, end), series, pool, state, reason, hint, spec, plan, tries, rate, layer, entry, strength, from}` |
| `credit-entry` | The node took in a credit entry on the credit path, its own or a peer's (S8-11, D374) | `credit_entry`: `{hash, credit_serial_id, previous, tids, pending}` (`serial` before D406); `pool_id`, `batch` |
| `pool-entry` | The node took in a pool entry on the credit path | `pool_entry`: `{hash, previous, credit_entries, head_root, outcome (extended, inactive, switched)}`; `pool_id`, `batch` |
| `history-switch` | A pool's selected history on the credit path switched, by a pool entry or a layer | `history`: `{fork, out (newest first), in (oldest first), displaced}`; `pool_id`, `batch` |
| `batch-switch` | The batch versions now select another chain | `series`; no pool, so a `-pool` filter leaves it out |
| `batch` | The node took in a batch release, on the chain it runs or as another version (D380) | `release`: the batch's fields as a batch file names them, and `rival`; `batch` (its batch id); a `-pool` or `-serial` filter matches when a value falls in the batch, and a filter on addresses, policies or tids leaves it out |
| `carried` | A transaction a credit-path history switch displaced still applies at its credit's new head and is pending again (D381) | `tx`, `tid`, `displaced_from` (the credit entry that held it); `pool_id`, `batch` |
| `void` | A transaction a credit-path history switch displaced can no longer apply (D381), or a pending transaction per credit of a batch a switch of batch versions moved out, let go of before the reload (D414) | as `carried`; for a batch switch no `displaced_from`, and `pool`, `pool_id` are its credit's |

A job-wide `grind` event (a job's start, waiting and end) has no series
or pool, here or in `grind`. It passes a filter on series or pools when
the job's spec can work on one of them (a spec with no series or pools
can work on any), and never a filter on serials, addresses, policies or
transactions (GREEN-017). `Hub.PublishGrind` sends
them; the daemon wires the grind manager to it.

A `history-switch` comes before its `carried` and `void` events and
lists their tids in `history.carried` and `history.void`. A displaced
transaction the new history holds too (unchanged) has no event. The
pool-wide kinds (`entry`, `layer`, `selected`, `reverted`, `switch`)
went with the node's pool-wide intake (CO-12c, D619; GUI's X3 dropped
them first): each is an unknown kind to `-kind`.

### Over the RPC

`GET /v1/watch` with filter query parameters streams the events as
newline-delimited JSON (`application/x-ndjson`). The stream adds notices,
whose kinds are not event kinds:

| Notice | Meaning |
| --- | --- |
| `hello` | First line: the stream is open |
| `ping` | Nothing else for `rpc.PingInterval` (15 s): the node is alive |
| `missed` | `missed` events were dropped since the last line because the reader was slow; written before the next event |
| `end` | Last line: the node is stopping or reloading |

Events while the node reloads are not replayed (D91): a client that sees
`end` connects again, reads the views for where things stand, and goes
on. `rpc.Client.Watch(ctx, f, fn)` reads the stream; `poon watch` does
the reconnecting.

## Tests

`watch_test.go`: `TestWatchAndViews` runs claims, payments, a rival
branch and a switch through a node and checks every view and every event
kind under several filters; `TestSlowWatcherMisses` checks the missed
count. `pkg/rpc`'s `TestViews` and `pkg/cli`'s `TestViewFollowAndWatch`
cover the same through the interface and the commands.

## Extending

A new view is a function over `*engine.Engine` and a `Filter` that
returns JSON-ready values, plus an endpoint in `pkg/rpc/view.go`, a
client method and a command. Keep it bounded: skip pools with
`MatchScope` and stop at the page limit. A new event kind needs a
`filter.Kind`, a case in `Hub.observe` and a row in the table above.

## Types

Every exported type, with the first sentence of its doc comment (step 9, S9-18, D453). When a type is added, renamed or removed, change its row here.

| Type | What it is |
| --- | --- |
| `Event` | Event is one line of the watch stream. |
| `EventBatch` | EventBatch describes a batch release taken in: the batch's fields as a batch file has them, and whether it is another version than the chain the node runs. |
| `EventCredit` | EventCredit describes a credit entry taken in on the credit path. |
| `EventHistorySwap` | EventHistorySwap describes a pool's selected history switching on the credit path: the pool entries no longer selected (newest first), those newly selected (oldest first), and the credit entries left out. |
| `EventPoolEntry` | EventPoolEntry describes a pool entry taken in on the credit path. |
| `Hub` | Hub fans a node's kept items out to subscribers as events. |
| `Input` | Input is a spent portion, with the address it was paid to when the witness shows it. |
| `Output` | Output is a created portion. |
| `Pool` | Pool is one followed pool, as the pool list shows it. |
| `Sub` | Sub is one subscriber. |
| `Tx` | Tx is a transaction as the views show it. |
