# GREEN-067: entry weights and peer features as a node operator

| Field | Value |
| --- | --- |
| Status | proposed (prototyped) |
| Based on | `main` @ `480eba0` |
| Area | `pkg/p2p` (`features`, `Features`), `pkg/rpc` (`features` in `/v1/peers`, `counts.features`), `pkg/cli` (`poon peers`, `-o table` feature lists, `poon work -start`), docs (running-a-node, the peers and settings guides, wire.md, modules/p2p and poon) |
| Effort | small |
| Consensus | none. What is valid, the weights, the chase's outcome and every message's bytes are unchanged. A node with `p2p.no_entry_weights` set lists one feature less in its hello, which only stops peers sending stats it already ignored |
| Decided by | Grey; nothing for Black (no Black this round); White may note the reply fields and the hello change below |

## Summary

BASE.md asked Green to read the D211 docs (wire.md, the settings guide)
and the features in `poon peers` as a node operator. Green ran two nodes
on the worked example: it claimed a mint and built an entry on one node,
added layers there while the other node was stopped, then started the
other node again.

The targeted top-up works as the docs say. The node caught up with one
hash chain request and one layers by arrival request (debug log), where
before D211 it would have walked the layers. With
`p2p.no_entry_weights: true` it fell back to a layers request and reached
the same weight. `poon policy limits -set p2p.arrival_max=8` is refused
with the range (16 to 65536), and 1024 is taken.

Four things got in the way:

1. **`poon peers -o table` printed `[6]` for `claimed_features`.** The
   table counts any list of objects, so an operator could not see
   whether a peer lists `entry-weights` without reading the JSON.
2. **The node's own features were shown nowhere.** `poon peers` listed
   each peer's claims but not what this node tells them. With
   `p2p.no_entry_weights` or the bounty market on, the operator had no
   way to check what the hello says.
3. **`p2p.no_entry_weights` still listed `entry-weights`.** So every
   peer kept adding an entry stat per hash to its hash chain replies (up
   to 64 + 4 bytes per hash), and the chase threw them away.
4. **A second `poon work` on the same entry failed with "engine: already
   seen".** `-start` defaulted to 0, so every run found the same first
   layer. Green hit this when adding layers for the walk above. A user
   who runs `poon work` again to add weight, which is the natural thing
   to try, gets a bare error, and so does the GUI's Work view, which
   runs the same command.

## The change

- **`poon peers` shows `features`.** This is what this node lists in its
  hello (`Host.Features`), beside each peer's `claimed_features`.
  `poon peers -counts` gains `counts.features`, the connected peers per
  feature, next to `releases`. For example, `features.entry-weights 3`.
- **Feature lists are printed by name in `-o table`.** Any list of
  `{name, ver}` objects becomes
  `entry-weights,layers-by-arrival,layers-from,...`, with `@N` when the
  version is not 1 (for example `bounty@2`). At the top of a reply the
  list is one line, not a sub-table. Other lists of objects are still
  counted.
- **`p2p.no_entry_weights` leaves `entry-weights` out of the hello.**
  `layers-by-arrival` stays, because the node still serves it. Nothing
  else changes: the chase already skipped the stats when the setting was
  on.
- **`poon work` starts at a random nonce when `-start` is not given.**
  It takes half the range, as `bounty work` does, so start plus tries
  cannot wrap. A `-start` that finds a layer the node holds says so:
  "the node holds the layer this -start finds; leave -start out for a
  random one, or pick another".
- **Docs.**
  - running-a-node.md: a paragraph on `features`, `claimed_features`,
    what `entry-weights` and `layers-by-arrival` do for an operator, and
    the two settings.
  - The peers guide.
  - The settings guide row for `p2p.no_entry_weights`.
  - wire.md: the feature line.
  - modules/p2p.md and modules/poon.md.

## How it was tested

These three tests in `pkg/cli` fail on main:

- **`TestWorkTwiceOnOneEntry`.** Two default runs on one entry find two
  layers. On main the second fails with "engine: already seen". The same
  `-start` twice gets the hint.
- **`TestPeersShowOwnFeatures`.** `features` lists `entry-weights` and
  `layers-by-arrival` in JSON, in the table and in the `-counts` table.
  After `p2p.no_entry_weights` is set and the node restarts,
  `entry-weights` is gone and `layers-by-arrival` stays. On main,
  `features` is empty.
- **`TestTableFeatureNames`.** Lists print as `bounty@2,parts` at the top
  and `entry-weights,release` in a row, while another list of objects is
  still `[2]`.

By hand, with the two nodes above:

- the table views;
- `counts.features` on the other node, which shows the first node
  without `entry-weights` once `no_entry_weights` is set;
- the fallback walk;
- two `poon work` runs in a row, each adding a layer.

The usual checks passed: gofmt, go vet, staticcheck and
`go test -race ./...`.

## For White

These are additions only. No file format or message bytes change.

- `/v1/peers` and `poon peers` gain an optional `features` list, in the
  same form as `claimed_features`.
- `counts` gains an optional `features` map.
- A node with `p2p.no_entry_weights` lists one feature fewer. Peers
  already treat a missing feature as "do not send", which is the D211
  rule.

## Not done (ideas for later)

- **No count of what the hints saved.** An operator cannot see whether a
  chase used the stated weights or walked. A counter per peer, such as
  the number of entries topped up by arrival, could go in `poon peers`
  later, if Orange's measurements show it matters.
- **Categories and policies are still `{1}` and `[1]` in the table.**
  These are nested objects keyed by policy. A short form could be
  `priority` when there is one policy. That is a larger table change.
- **`p2p.no_entry_weights` and `p2p.arrival_max` need a restart.**
  `IN_PLACE` is false for `arrival_max` in `poon policy limits`, as for
  the other p2p limits, so this matches. The settings guide could say
  "restart to apply" beside each p2p row.
