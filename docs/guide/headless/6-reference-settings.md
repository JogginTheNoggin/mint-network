# Every setting (node.json)

## Summary

What each part of your node policy, `node.json`, does, in plain words.
Every setting may be left out, and then has its default. Change limits
with `poon policy limits -set NAME=VALUE`, follows with `poon follow`,
grinding with `poon grind schedule`, peers with `poon peer`; edit the
rest by hand and run `poon reload`. No setting changes which history is
valid: settings change what your node keeps and does, never what it
accepts as true.

## Contents

- [Where it is](#where-it-is)
- [Top level](#top-level)
- [rpc: your commands](#rpc-your-commands)
- [p2p: peers](#p2p-peers)
- [tracking: peer records](#tracking-peer-records)
- [grind: hash work](#grind-hash-work)
- [bounty: the bounty market](#bounty-market)
- [log](#log)
- [Limits you can set with poon policy limits](#limits-you-can-set-with-poon-policy-limits)

## Where it is

`~/.poon/policies/NAME/node.json` (on Windows,
`C:\Users\YOU\.poon\policies\NAME\node.json`), where `NAME` is the node
policy, `default` at first. `poon doctor` checks it. A mistake in a
hand edit is refused on `poon reload`, and the node keeps running on the
old file.

## Top level

| Setting | Default | What it does |
| --- | --- | --- |
| `series` | the built-in series | the series the node knows: each `{"params": ...}`, with `issuer_witness` for an issuer's signature |
| `follow` | the whole built-in series | what to keep histories for: `{"series": ID}`, with optional `"pools": [...]` and `"credits": [...]`, or `{"issuer": ADDRESS}`. See [follow](4-how-to-follow-credits.md) |
| `issuers` | `{"any": true}` | which issuers' series to accept: any, or only those in `accept` |
| `series_ceiling` | 0 (none) | refuse series whose witness ceiling is above this many bytes |
| `pool_ceiling` | 1048576 | do not follow series whose pools hold more credits than this; each followed pool needs about 64 bytes a credit |
| `max_pending` | 10000 | pending transactions the node holds in all |
| `seen_size` | 65536 | items remembered so they are not handled twice |
| `no_sync` | false | skip syncing writes to disk; faster, less safe on power loss |

## rpc: your commands

| Setting | Default | What it does |
| --- | --- | --- |
| `rpc.listen` | `127.0.0.1:7732` | where the node takes commands; `"off"` for none |
| `rpc.allow_remote` | false | allow a non-loopback listen address. Leave off: anyone with the token and network access controls the node |

## p2p: peers

| Setting | Default | What it does |
| --- | --- | --- |
| `p2p.listen` | `:7733` | where peers connect; `"off"` takes none (the node still dials out) |
| `p2p.advertise` | none | the address others should dial ([inbound](5-how-to-accept-inbound-peers.md)) |
| `p2p.port_map` | off | ask the router to forward the port: `auto`, `pcp`, `natpmp`, `upnp` |
| `p2p.port_map_gateway` | the default route (Linux) | the router's address |
| `p2p.peers` | none | peers always dialled |
| `p2p.registries` | none | registry URLs or files to find first peers from |
| `p2p.max_peers` | 32 | connections in all |
| `p2p.max_outbound`, `p2p.max_inbound` | 8, the rest | connections this node dials, and connections it takes |
| `p2p.priority_slots`, `p2p.backup_slots` | 4, 4 | relied-on and standby peers per scope |
| `p2p.allow_local_peers` | false | take loopback and private addresses learned from others (one machine or home network) |
| `p2p.no_relay` | false | do not pass on other nodes' discovery requests |
| `p2p.no_dial_imported` | false | leave imported addresses for you to dial by hand |
| `p2p.no_entry_weights` | false | when a peer has more layers on the same entries, walk back through every layer instead of asking first about the entries it says carry more weight; the node also leaves `entry-weights` out of its hello, so peers send no weights |
| `p2p.held_releases` | 4096 | the most batch releases held while the ones before them arrive, when a series' batches each name their own fields (a limit) |
| `p2p.check_seconds` | 60 | how often to compare weights with peers (at most an hour; cannot be turned off). The node does not confirm a peer's stated weight with a second peer: it checks and weighs every item itself |
| `p2p.ping_seconds` | 120 | ping interval; `-1` for none |
| `p2p.request_rate` | 120 | requests a minute taken from one peer |
| `p2p.announce_version` | `release` | name the running release to peers, or `none` |
| `p2p.max_book` and the rest | see [limits](#limits-you-can-set-with-poon-policy-limits) | the peer book's size and timing |

## tracking: peer records

| Setting | Default | What it does |
| --- | --- | --- |
| `tracking.template` | `basic` | what is recorded about each peer: `basic`, `standard`, `detailed` or a custom one |
| `tracking.groups`, `tracking.peers` | none | a template per peer category or per address |
| `tracking.timeout_limit`, `tracking.block_limit` | 10, 30 | offence totals that time out or block an address |
| `tracking.timeout_seconds`, `tracking.block_seconds` | 600, 86400 | how long a timeout and a block last |
| `tracking.weights` | see the module | how much each measure counts toward a peer's points |

## grind: hash work

| Setting | Default | What it does |
| --- | --- | --- |
| `grind.device` | `auto` | the device for grinding: `auto`, `cpu`, `gpu:0`, ... |
| `grind.threads` | 0 | CPU threads; 0 means every core but one |
| `grind.jobs` | none | up to 16 jobs the node runs by itself: `target` (`tip`, `pending`, or a hash with `level` and `pool_id`), with optional `series`, `pools`, `device`, `threads`, `hours`. A job with `tx:TID` or a hash with no level is refused, that job only (RED-226) |

Edit with `poon grind schedule` ([grind](5-how-to-grind.md#scheduled-jobs-always-on)).

<a id="bounty-market"></a>

## bounty: the bounty market

Off when absent. All are limits: set them with `poon policy limits -set`
([bounty market](5-how-to-use-the-bounty-market.md)).

| Setting | Default | What it does |
| --- | --- | --- |
| `bounty.post` | off | this node may post offers |
| `bounty.take` | off | this node holds and works peers' offers |
| `bounty.max_amount` | not set | the most one offer pays in all; posting is refused until set |
| `bounty.budget` | not set | what open offers and unpaid layers may owe together |
| `bounty.max_open` | 16 | this node's open offers |
| `bounty.max_leases_per_grinder` | 4 | leases one grinder holds at once |
| `bounty.lease_floor_seconds`, `bounty.lease_ceiling_seconds` | 60, 3600 | the shortest and longest lease |
| `bounty.held_offers` | 256 | peers' offers kept |
| `bounty.min_price` | 0 | skip peers' offers paying less per layer |
| `bounty.max_strength` | 0 (any) | the strongest offer this grinder lists and leases |

## log

| Setting | Default | What it does |
| --- | --- | --- |
| `log.level` | `info` | `debug`, `info`, `warn` or `error` |
| `log.format` | `plain` | `plain`, `text` or `json` |

## Limits you can set with poon policy limits

```sh
poon policy limits -o table                      # every limit: range, default, set, used
poon policy limits -set max_pending=20000        # change one (0 puts it back to its default)
poon policy limits -set bounty.take=on
```

Each value is checked against its range before anything is saved. A
running node applies some at once (`IN_PLACE` true) and reloads for the
others. The limits:

| Name | Default | Range |
| --- | --- | --- |
| `p2p.max_book` | 4096 | 256 to 65536 |
| `p2p.book_per_range` | 16 | 1 to 4096 |
| `p2p.verified_per_range` | 4 | 1 to 64 |
| `p2p.retry_seconds` | 60 | 1 to 86400 |
| `p2p.registry_seconds` | 3600 | 60 to 86400 |
| `p2p.candidate_seconds` | 86400 | 60 to 31536000 |
| `p2p.port_map_seconds` | 3600 | 120 to 86400 |
| `p2p.held_releases` | 4096 | 64 to 1048576 |
| `tracking.max_addresses` | 8192 | 1024 to 131072 |
| `tracking.flag_history_seconds` | 604800 | 3600 to 31536000 |
| `tracking.log_seconds` | 3600 | 60 to 86400 |
| `tracking.log_size` | 256 | 16 to 4096 |
| `seen_size` | 65536 | 1024 to 4194304 |
| `max_pending` | 10000 | 16 to 1048576 |
| `series_ceiling` | none | 1024 to 1073741824 |
| `pool_ceiling` | 1048576 | 1024 to 1073741824 |
| `bounty.*` | see [above](#bounty-market) | |

Raising a limit near its ceiling costs memory and disk; the defaults suit
an ordinary computer. For every detail, see
[the node policy module](../../modules/nodepolicy.md).
