# pkg/nodepolicy

## Summary

The node policy: every choice a full node makes for itself, as a
`node.json` file. It lists the known series (series information comes from
outside the network), which issuers are accepted, what the node follows (an
issuer, a series, some pools or some credits), K and the other limits, write
durability, the RPC address, the p2p settings (including peer slots and
chasing) and how peers are tracked. A `Manager` keeps several node policies side
by side with the design's save, archive and delete operations (decision
D25). Nothing here changes what is valid.

## node.json

```json
{
  "format": 1,
  "series": [{"params": {"hash": 1, "credits": 8, "...": "..."}, "issuer_witness": "hex, optional"}],
  "issuers": {"any": true, "accept": ["issuer address hex"]},
  "series_ceiling": 0,
  "pool_ceiling": 1048576,
  "follow": [
    {"series": "series id hex"},
    {"series": "series id hex", "pools": [1], "credits": [9]},
    {"series": "series id hex", "batches": [2]},
    {"issuer": "issuer address hex"}
  ],
  "switch_settle_seconds": 10,
  "max_pending": 10000,
  "seen_size": 65536,
  "no_sync": false,
  "rpc": {"listen": "127.0.0.1:7732", "allow_remote": false},
  "p2p": {
    "listen": ":7733",
    "advertise": "node.example.org:7733",
    "peers": ["203.0.113.5:7733"],
    "max_peers": 32,
    "chunk_size": 1048576,
    "no_entry_weights": false,
    "held_releases": 4096,
    "wait_mib": 4,
    "wait_total_mib": 64,
    "chase_items_mib": 16,
    "chase_items_per_second": 1024,
    "chase_steps_per_second": 200000,
    "discovery_sections": 65536,
    "asks_per_minute": 300,
    "parts_pushed_mib": 1024,
    "parts_memory_mib": 256,
    "parts_min_rate_kib": 16,
    "top_k": 0,
    "check_seconds": 60,
    "registries": ["https://registry.example/poon.json"],
    "max_outbound": 8,
    "max_inbound": 24,
    "allow_local_peers": false,
    "no_dial_imported": false,
    "no_relay": false,
    "hop_limit": 8,
    "request_rate": 120,
    "ping_seconds": 120,
    "priority_slots": 4, "backup_slots": 4, "margin": 1,
    "review_seconds": 600,
    "unlisted_conns": 8,
    "strict_return": false,
    "max_book": 4096, "book_per_range": 16, "verified_per_range": 4,
    "retry_seconds": 60, "registry_seconds": 3600, "candidate_seconds": 86400
  },
  "tracking": {
    "template": "basic",
    "custom": {"lean": {"from": "basic", "off": ["rtt"]}},
    "groups": {"priority": "standard", "unlisted": "lean"},
    "peers": {"203.0.113.5": "detailed"},
    "escalate_at": 5,
    "priority_limit": 5, "timeout_limit": 10, "block_limit": 30,
    "timeout_seconds": 600, "block_seconds": 86400,
    "weights": {"pings": 2, "rtt": 1, "first_deliveries": 1, "requests": 2, "reply_timing": 1, "chases": 2, "denials": 2, "cost": 0.1, "large": 0.5},
    "starting_points": 0,
    "no_timeout_misses": false,
    "max_addresses": 8192, "flag_history_seconds": 604800,
    "log_seconds": 3600, "log_size": 256
  },
  "log": {"level": "info", "format": "plain"},
  "grind": {
    "device": "auto", "threads": 0,
    "jobs": [
      {"target": "pending"},
      {"target": "tip", "series": "…", "pools": [1], "hours": "22-06"}
    ]
  }
}
```

`build` (S8-03, D367, absent by default: build everything followed,
rivals by transactions) holds the building choices of NP 10:
`{"off": false, "no_credit_entries": false, "no_pool_entries": false,
"for": [{"series": "hex", "pools": [1], "credits": [9]}], "rivals":
"transactions|weight|first-seen"}`. `for` limits builds to the series
listed, each whole or to `pools` (their credit and pool entries) and
`credits` (their credit entries only); at most `MaxBuildScopes` (256)
series and `MaxBuildList` (4096) pools or credits each, no series twice.
`Build.BuildsCredit` and `BuildsPool` answer `ErrNotBuilding` for a
build left out, and `Rule` gives the `creditpool.Rule`. Every rule ranks
held pending transactions first (D366). Nothing here changes what the
node takes, keeps or selects (G17.4). `Policy.ChangeBuild` applies a
`BuildChange` (each choice set replaces it; `for` replaces the list) and
checks the result whole; `Policy.BuildView` spells out every choice with
its default and bounds, for `poon policy build` (S9-03, D480).

A load takes two things a write refuses (D585, D586). A `build` section
over `MaxKeptBytes` (64 KiB) compacted (`Build.Size`) is one an older
release would drop whole, so `ChangeBuild` (behind `poon policy build`
and `POST /v1/policy/build`) refuses it (W-65); a hand-written one loads.
A `rivals` name this release does not know loads when it is well formed
(lower-case letters, digits and dashes, at most 32 bytes): `Rule` falls
back to `transactions` and `Build.UnknownRivals` says so, while
`ChangeBuild` writes only a rule this release knows (W-66).
`Policy.BuildNotes` names both, for the node's start warning (with the
rule in use and the default) and `poon doctor`.

`batch_sources` (S7-02, D353, absent by default) chooses the outside
sources of batches besides the network, which is always on:
`{"no_import": true, "registry": true, "issuer_sites": ["https://…/batches.json"]}`.
`no_import` makes `poon batch add` refuse a release, on a
running node and on node.json alike (`CheckImport`, `ErrSourceOff`);
releases already kept in node.json are the node's own store and are
read at start. `registry` reads each registry's batch file
(`registry.FetchRegistry`) and `issuer_sites` lists batch files an issuer
publishes (at most 256, none empty; only http, https or `file://` URLs or
plain paths, RED-207). The node reads them about once an hour
(`p2p.LoadBatches`, S7-09, D354) and takes each batch as from a peer.
In a bundle (S7-07, D355) `batch_sources` is a node setting like the
rest. With `no_import` set an import brings no release: each series keeps
the node's own (`withLocalReleases`), and the plan lists what was held
back in `dropped_releases`. Local `issuer_sites` files are left out of a
plain export and taken on import only with `-full` or `-map-path`, as
registry files are (`mapPaths`, `Fit`).
Working out implied batches is not a setting: an implied batch needs no
release and a release of one is refused (SB 4.2), so working it out is
the only way a node knows it. A
batch from any source is checked in full as from a peer.

`bounty` (D196, off when absent) sets this node's part in the bounty
market: `post` and `take`, `max_open`, `max_amount` and `budget`,
`max_leases_per_grinder`, `lease_floor_seconds` and
`lease_ceiling_seconds`, `held_offers` and `min_price`. `Validate`
checks each against its range, and `BountyConfig` gives the
`bounty.Config` the daemon opens the book with. See
[bounty.md](bounty.md). It changes only what this node offers, takes
and pays, never what any node accepts into a history.

Since CO-12d (D621) the node policy has no pool-wide keys: `k`, `ties`,
`entry_cache_mib`, `recent_window`, `snapshot_every` and `no_snapshots`
(the pool logs, their snapshots and body cache) and `grind.layer_floor`
and `grind.layer_rate` (read only by the removed pool-wide runner, shared
list S21) went, with `HistoryConfig`, `EntryCacheBytes` and the grind
limits' `max_layer_floor`, `max_layer_rate` and `default_layer_rate`.
Each loads as a setting this release does not know (W-1, D184), with no
list of removed keys (D597). No credit-path bound went (C52.6).
`max_pending` stays: it bounds the pending transactions the sets per
credit hold in all.

A node.json written while a bound was higher still opens: `Load` brings
the value down to the bound and notes it in `Policy.Lowered` (a `Lowered`
each: the field, the value written and the value used), which the node
logs as a warning and `poon doctor` shows (GREEN-035, D135). A bound may
only be lowered this way, so an older file never stops a node from
starting (RED-025, D128). `p2p.check_seconds` is the one such field
now. `p2p.fast_catch_up` and `p2p.depth_limit`, unused since D116, went
in CO-12d (D621) and load as unknown settings.

Every field but `format` may be left out; the defaults are the provisional
ones in [decisions.md](../decisions.md) (D12, D22, D24, D26). `k: -1` keeps
every branch. `rpc.listen: "off"` disables the interface. `p2p.listen:
"off"` accepts no connections (listed peers are still dialled);
`ping_seconds: -1` turns off pings. The weight check cannot be turned off:
`check_seconds: -1`, or a value over 3600 (`MaxCheckSeconds`), is read as
one hour and noted as lowered, so a node whose peers send no notices still
finds a heavier history they hold (D153).
Without `advertise` the node is never offered to others as a contact,
unless `port_map` (off by default, D182) asks the router for a mapping:
`auto`, `pcp`, `natpmp` or `upnp`. The router's address is then offered
only after a dial to it reaches this node, and `advertise` always wins.
`port_map_gateway` is the router's IP address, found from the default
route on Linux when empty. `port_map` and `port_map_gateway` are
machine-local, like `listen` and `advertise`. `announce_version`
(machine-local too) is `release` (the default, also when empty) to name
the running release in the hello, or `none` to send an empty release
(D186). The default ports are `127.0.0.1:7732` for `rpc.listen` and
`:7733` for `p2p.listen`, and `poon init` writes them into a new file
(D187). The p2p defaults are in
`p2p.DefaultConfig` (decisions D37, D47, D62). `unlisted_conns: -1` keeps
no unlisted connections; `review_seconds: -1` never reviews.
`max_inbound` defaults to `max_peers` less `max_outbound`, so inbound
connections cannot take the outbound slots (D75); `-1` caps inbound only
by `max_peers`. `allow_local_peers` (off by default, D96) lets addresses
learned from peers and registries be loopback, private, link-local or
otherwise not public; turn it on only for a network on one machine or LAN.
Addresses in `peers` are always dialled. `no_dial_imported` (off by
default, D157) keeps the unlisted addresses an imported peer file gave
out of the connection manager, so only `poon peer connect -imported`
tries them.

The peer book, tracker and discovery limits, and the engine's memory
limits, are the user's to set (D159, D160). Left out or 0, each is its default; any other value must lie in
its range, or `Validate` refuses the policy and names the setting
(`nodepolicy.Bounds`):

`poon policy limits` lists each one with `zero`, what 0 (or leaving it
out) means for it: its default, or for the limits in the bounty rows and
`series_ceiling`, a word of its own such as off or not set
(GUI-GREEN-065, D204).

| Setting | Default | Range | What it bounds |
| --- | --- | --- | --- |
| `p2p.max_book` | 4096 | 256 to 65536 | addresses in the peer book; a quarter of it is for imported ones (D158) |
| `p2p.book_per_range` | 16 | 1 to 4096, at most `max_book` | addresses from one network range |
| `p2p.verified_per_range` | 4 | 1 to 64 | priority and backup peers from one range, per scope |
| `p2p.retry_seconds` | 60 | 1 to 86400 | the first wait before trying a failed candidate again, doubled each failure |
| `p2p.registry_seconds` | 3600 | 60 to 86400 | the least time between two loads of the registries |
| `p2p.candidate_seconds` | 86400 | 60 to 31536000 | how long an address learned from the network and never reached keeps its place against a newer one when the book or its range is full (D160) |
| `p2p.port_map_seconds` | 3600 | 120 to 86400 | the lease a port mapping asks the router for, renewed at half what it grants (D182) |
| `p2p.held_releases` | 4096 | 64 to 1048576 | releases of one explicit batch chain held ahead of the next batch until the ones before them arrive (RED-153, D236) |
| `p2p.wait_mib` | 4 | 1 to 64 | MiB of pushed pool items one peer may have kept while they wait on an ask to it (BLUE-069, D281, D282) |
| `p2p.wait_total_mib` | 64 | 1 to 1024 | MiB of such items kept for all peers together (D281, D282) |
| `p2p.chase_items_mib` | 16 | 1 to 256 | MiB of credit and pool entries kept for the chase because their roll cost was over their sender's budget, for all peers together; one peer keeps at most a quarter (C6, D296) |
| `p2p.chase_items_per_second` | 1024 | 1 to 100000 | How many of those entries a second are taken in again, uncharged (C6, D296) |
| `p2p.chase_steps_per_second` | 200000 | 1 to 10000000 | How many roll steps (selected entries reverted and applied) a second those re-takes may cost the node, for all peers together; one roll over it passes in a second with nothing else spent, so it only delays (RED-185, D297) |
| `p2p.discovery_sections` | 65536 | 8192 to 1048576 | How many scopes of listed peers one discovery request keeps from its reply, across its chunks (a five-field scope counts twice); a listed peer past it is left out, not refused (RED-191, D321) |
| `p2p.asks_per_minute` | 300 | 1 to 6000 | How many batch and layers asks a minute the node sends one peer, at most, never more than half the chase's pace to that peer (240 by default, D316), and only while the chase's request window to that peer has room; an ask with no room waits and goes out later, so it only slows a fetch (W-43, D313) |
| `p2p.parts_pushed_mib` | 1024 | 64 to 1048576 | MiB that credit items coming in parts unasked may hold, in memory and on disk, for all peers together; an address range holds at most an eighth, and one larger item per range goes past it, so it bounds how many large items come at once, never an item's size (RED-197, D338, D339) |
| `p2p.parts_memory_mib` | 256 | 16 to 65536 | MiB of those parts held in memory; past it a verified peer's parts go to disk (RED-197, D338, D339) |
| `p2p.parts_min_rate_kib` | 16 | 1 to 1024 | The slowest, in KiB a second on average after a 30 s grace, an item in parts may come; a slower one ends its connection with no offence and its next try needs half (C27, D338, D339). Lower it on a slow link |
| `p2p.top_k` | 0 (off) | 1 to 64 | How many of its inactive histories of a pool this node lists in answer to a top K request (type 89). Off by default; the weight is answered either way. It orders what a peer fetches, never what is selected (S6-09, D340) |
| `switch_settle_seconds` | 10 | 1 to 600 | seconds a running node waits, once its batch versions select another chain, before switching to the chain selected then; only a delay (D277, D280) |
| `credit.keep_versions` | 4 | 2 to 256 | inactive batch chains of a credit series kept at Prune besides the selected chain; a chain heavier after its fork than the selected one, or taken since the last Prune, is kept whatever this is, and a dropped version stated heavier is taken again (S7-03, D351) |
| `credit.max_pending` | 4096 | 64 to 1048576 | pending credit entries each pool keeps; over it RED-163's eviction rule applies (S7-04, D351) |
| `credit.pending_per_credit` | 64 | 4 to 4096 | pending credit entries one credit keeps (S7-04, D351) |
| `credit.pending_tx_per_credit` | 64 | 4 to 4096 | pending transactions one credit keeps, each valid at the credit's head; a full credit still takes the node's own payment, letting a peer's newest go; the series' total is `max_pending` (S8-01, D357) |
| `credit.proof_window` | 64 | 1 to 1024 | how far below the selected tip the view token may ask a head proof as of, in pool entries of the selected history; older or rival pool entries are refused (403 `forbidden`), while the full token is served as of any held pool entry; it limits what the node serves, never what it takes or selects (RED-214, D376) |
| `credit.pending_age_seconds` | 86400 | 600 to 2592000 | how long a pending credit entry waits, unnamed by a held pool entry, before Prune, or the node's one-minute timer (D352), lets it go; the same age, on the same timer, lets a pending transaction per credit go (RED-209, D359); one let go is taken again when sent again, and one a held pool entry names is never let go (S7-04, D351) |
| `tracking.max_addresses` | 8192 | 1024 to 131072 | addresses the tracker keeps records for |
| `tracking.flag_history_seconds` | 604800 | 3600 to 31536000 | how long an expired flag is remembered |
| `tracking.log_seconds` | 3600 | 60 to 86400 | how long each address's detailed log keeps events |
| `tracking.log_size` | 256 | 16 to 4096 | events in each address's detailed log |
| `seen_size` | 65536 | 1024 to 4194304 | items on the seen list; it grows as items arrive (D160) |
| `max_pending` | 10000 | 16 to 1048576 | pending transactions the sets per credit hold in all (D160, S8-01) |
| `pool_ceiling` | 1048576 | 1024 to 1073741824 | the largest `pool_size` of a series this node follows; a larger series is "not followed here" (`ErrPoolCeiling`), never invalid: each followed pool holds a head table of about 64 bytes a credit (RED-156, D239); on reload |
| `bounty.post`, `bounty.take` | 0 (off) | 0 or 1 (`off` or `on`) | whether this node posts bounty offers, and holds and works peers' (D196, D198); on reload; listed with `"switch": true` (D200) |
| `bounty.max_open` | 16 | 1 to 256 | this node's open offers |
| `bounty.max_amount`, `bounty.budget` | 0 (posting refused) | 0 (not set) to 9007199254740991 | what one offer pays in all; what open offers and unpaid layers owe together |
| `bounty.max_leases_per_grinder` | 4 | 1 to 64 | leases one grinder (or one network address) holds at once |
| `bounty.lease_floor_seconds`, `bounty.lease_ceiling_seconds` | 60, 3600 | 10 to 86400 | the shortest and longest lease |
| `bounty.held_offers` | 256 | 1 to 4096 | peers' offers kept |
| `bounty.min_price` | 0 | 0 to 9007199254740991 | peers' offers paying less per layer are not kept |
| `bounty.max_strength` | 0 (any: 255 is sent) | 0 to 255 | the strongest peer offer this grinder lists, keeps and leases; sent in every bounty list request and take, and a payer lists and leases only offers at or under it (D202) |

`Policy.Limits` lists them with the value node.json sets and the value used,
from the one list `Validate` checks; `poon policy limits` prints it
(GREEN-047). Each limit's `in_place` says whether a running node applies a
change of it without a reload, from the `InPlace` list below
(GUI-GREEN-053, D170).
`poon policy limits -set NAME=VALUE` (`Policy.SetLimits`,
`POST /v1/policy/limits`) changes them, checked whole first (D161).
A running node applies the ones `InPlace` names without a reload (D168):
`p2p.max_book`, `p2p.book_per_range`, `p2p.retry_seconds`,
`p2p.candidate_seconds`, the four `tracking.*` limits, `seen_size` and
`series_ceiling` (read only by a policy import).
Each part ends as a reload onto the same node.json would leave it: the
book takes its limits and runs the same `Fit` as on start, the tracker
its retention, and the engine a new, empty seen list. `ChangedLimits`
lists what changed and `SameButInPlace` says whether node.json holds
anything else the node does not run yet, in which case the reload is
used. `verified_per_range`, `registry_seconds` and `max_pending` stay on
the reload.

What the ceilings cost, as Orange measured them (ORANGE-032): a tracker
at `tracking.max_addresses` 131072 takes about 420 MiB (3.3 KB an
address), a 171 MiB `tracking.json`, and 6.9 s to save, holding the
tracker meanwhile (at shutdown, and on a peer import with `-blocks`); a
book at `p2p.max_book` 65536 takes 0.7 to 0.9 s for each save of the
manager's pass. The defaults cost a small part of that. Raise a limit
toward its ceiling only on a machine that has the memory and disk.

None of them changes which history a node selects: a smaller book or a
shorter memory only means the node knows fewer peers, which is a lack of
information (AGENTS.md). In
`tracking`, `escalate_at: -1` never escalates; every template name must
be known, custom templates may not form a cycle, and groups must be
priority, backup, candidate, unlisted, inbound or outbound (see
[tracking.md](tracking.md)). `peers_per_policy`, from milestone 4, is ignored:
the slots replace it. `log.level` is `debug`, `info` (default), `warn` or
`error`, and `log.format` is `plain` (default), `text` or `json`
([logging.md](logging.md)); `poon node -log-level` and `-log-format` override
them for one run. `grind` ([grind.md](grind.md), D109) sets the device
(`auto`, `cpu`, `gpu:0`, ...) and threads (0: every core but one) that
grinding uses unless told otherwise, and up to 16 jobs the node runs by
itself from start to stop: `target` is `tip`, `pending`, or a hash with
`level` and `pool_id`, with optional `series`, `pools`, `device`,
`threads` and `hours` (local, such as `22-06`). A job whose target is
`tx:TID`, or a hash with no level, is refused, that job only, with the
reason "no level for target T" (RED-226, D603; a bundle holding one is
refused). A job with `level` (`pool-entry`, `credit-entry` or
`transaction`) and `pool_id` grinds leveled layers on `target`, a hash at
that level (S8-08, D365); without them only `tip` and `pending` run
(on the credit path). `Validate` checks the section, so a reload onto a bad one
is refused (D106). `poon grind schedule` edits it, and a running node
applies the change at once without a reload (D113).

## API

- `Policy`, `Default`, `Validate`, `Load`, `Save` (atomic: its own
  temporary file per call, synced, renamed, then the directory synced, so
  concurrent writers never tear the file; RED-013; through `fsutil.WriteFile` since D148),
  `TrackingConfig`, `ListenAddr`, `P2PListenAddr`
  (`p2p.FromPolicy` turns the p2p section into host settings).
- `SeriesInfo.Build()` builds a listed series with the release it keeps,
  and reports a kept release that does not check (left out, never the
  series; RED-072, RED-073, D167). Every reader of a listed series uses it.
- `CheckRelease(r)` checks a release in full without changing anything.
  `AddRelease(r)` checks every release in full, also one of a known part,
  and replaces a kept one that does not check (RED-074). `Load` and `Save`
  read and write the node's own cache of checked releases,
  `releases-checked.json` (`CheckedFileName`), beside node.json, so a
  later process checks only a kept release's witness. It is never exported,
  and a cache that does not match is ignored (RED-075).
- `Accepted()` builds each listed series and applies the issuer rule,
  returning accepted series (with the verified issuer) and refused ones with
  reasons. One bad series never stops a node.
- `AddFollow(f)` / `RemoveFollow(f)` edit the follow list with merge
  rules (decision D93). Adding merges: an issuer appears once, a whole
  series replaces any parts of it, and pools and credits of one series join
  one entry (`joinFollow`: what either follows). Removing an issuer or
  whole series takes it off entirely. Removing pools from a series
  followed whole puts them on the follow's `except` list, so "all but
  these" stays one entry for a series of any size. When fewer pools are
  left than are taken off, the pools left are listed instead (RED-050,
  D154). Adding a pool, or a credit, of an excepted pool takes it off the
  list. Removing credits takes them off the listed credits, and a credit
  followed only through its pool cannot be removed alone, since a credit is
  checked with its whole pool. Batches (S7-01, D349) are kept as batch
  numbers: added and removed like pools, taken into a whole series, and,
  removed from a series followed whole, their pools go on `except` (a
  batch not released yet cannot be excepted). A pool or credit followed
  only through its batch is not removed alone. A batch counts as its
  pools against `MaxSections`, counted from its range (`BatchSpan`, `partsPools`), never listed; from a whole series a batch that would take more than `MaxSections` pools off at once is refused with the reason, and node start skips (logs, and shows as `skipped` in the follow view) a batch released too big to list (RED-205, D350). Both refuse a series not listed in
  `series`. `poon follow`, `poon unfollow`, `poon wallet follow` and
  `POST /v1/follow` all use them, so the file and the running node always
  agree. A change after which the follow list would need more than
  `MaxSections` (4096) separate sections, the wire's limit on what a node
  announces, is refused with the way out, when it is made. A whole series,
  with or without `except`, is one section (RED-050, D154).
- `ReplaceFollow(f)` puts f's pools and credits (or the whole series, when
  f names none) in place of the series' rule in one change, leaving other
  rules alone; `poon wallet follow` uses it through `POST /follow` with
  `replace` (GUI-018, D139).
- `GrindEdit{Remove, RemoveAll, Add, Set, Version}.Apply(g)` changes a
  grind section where it is kept, so two changes made at once both apply.
  A removal names the whole job at its number (`SameJob`), so a stale
  number is refused with `ErrGrindChanged` rather than removing another
  job. `Grind.Version()` names a section's content, for `If-Match` and
  `GrindEdit.Version` (GUI-014, D125). The node applies edits under its
  lock (`POST /v1/grind/schedule/edit`); `poon grind schedule` applies the
  same edit to node.json when no node runs, under `Lock(dir)`, so it is
  refused while a node or another command holds the directory (GUI-017,
  D134).
- `EncodeWitness` / `DecodeWitness`: the hex form of an issuer witness.
- `Manager{Root}`: `Save`, `Load`, `List`, `Current`, `Use`, `Archive`,
  `Unarchive(name, fresh)`, `Delete`, `Dir`.
- `Lock(dir)`: an exclusive lock on a data directory, released by the
  operating system if the process dies, refused at once if another process
  holds it: flock on Unix, LockFileEx on Windows (D147), and only a
  directory check on other systems.

## Settings from a newer release (W-1, D184)

`Load` keeps every setting in node.json that this release has no field
for, at the top level and inside objects (not inside list entries), and
`Save` writes them back. Going back a release and changing a setting
therefore keeps what the newer release set. `UnknownSettings` lists them
by dotted path, and the node warns at start. Exports and bundles carry
only known settings, and a bundle with an unknown field is still refused:
the bundle stays format 1 and strict, and its error names the key and
says a newer build made it (`NewerKeyHint`, W-62, D582).
An unknown setting inside a list entry or a map value cannot be kept:
`UnknownDropped` names those (such as `series[0].x`), the node warns at
start that the next save drops them, and `poon doctor` warns too
(GREEN-057). Doctor also notes the kept ones, since a misspelt key is
kept in the same way.

A grind job is an exception too (W-64, W-72, D584): one with a key this release
does not know, or a `level` outside `GrindLevels`, is refused, that job
only. It never runs (dropping the key would run a different job), and
the other jobs load and start. Its entry is kept as node.json held it
and written back in place, byte for byte, on every save (`Save` puts
the raw bytes where the job sits; `clone` keeps them). `GrindJob.Refused`
and `RefusedNote` say why, `Policy.RefusedJobs` lists them for the
node's start warning and `poon doctor`, and `poon grind jobs` lists each
as `refused`. A write never adds one (`CheckReplaced`, `GrindEdit`), and
a shared export (`Strip`) leaves them out; a bundle holding one is
refused whole, as any bundle with an unknown key (`strictJobs`).
Since W-73 (D589) a later `target` keyword and a later `hours` form are
refused the same way: a target that is not `tip`, `pending`, `tx:TID` or
a hash but is well formed as a keyword (lower-case letters,
digits and dashes, optionally `:` and a printable ASCII value, at most
`MaxLaterTarget`, 64 bytes) is "unknown target T", and an `hours` value
`ParseHours` cannot read is "unknown hours H". An empty target still
refuses the whole file (any `tx:` target is refused per job since
RED-226). A write typing either is refused with
`ErrInvalid` (422 through the RPC).

A follow entry is the exception (RED-150, D234): an unknown key in one
is refused at `Load` (`followUnknown`), naming the entry and the key.
Dropping it would leave the entry naming more than it did (an entry
with only its series follows the whole series), and the next save
would make that permanent. A key the renames retired is named as old,
with its new name, everywhere: `Retired` splits the unknown settings
for the node's and doctor's warnings, and a bundle's unknown-field
error names it too (RED-151, `retired.go`).

Since D185:

- **A key that is a setting's name in another letter case or Unicode
  folding is that setting.** Examples are `ALLOW_REMOTE`, or `liſten`
  with U+017F. `encoding/json` reads such a key as the setting, so
  "unknown" is decided by the same folding (`fieldFor`). `Load` applies
  the key, and `Save` writes the setting under its own name instead.
  `FoldedSettings` names these keys, and the node and `poon doctor` warn.
  A kept setting is never written beside a key that folds to its own.
- **What is kept has limits.** At most `MaxKeptSettings` (256) settings
  are kept, each at most `MaxKeptBytes` (64 KiB) compacted and
  `MaxKeptDepth` (64) levels deep. A setting over a limit is named in
  `UnknownDropped` with the limit it passed.
- **Kept values are written compacted, on one line.** Indenting a deeply
  nested value would multiply its size by its depth.
- **Warnings stay short.** Start warnings name the first ten settings and
  a count (`NameSome`).
- **An import keeps them.** `Merge` keeps the local node's kept
  settings.

## Sharing node policies: bundles

One file, a *bundle*, carries node policies between nodes: a series to
follow, one node policy, or every saved node policy of a node (decision
D149). It is JSON:

```json
{
  "kind": "poon-node-policies",
  "format": 1,
  "scope": "series | policy | node | settings",
  "exported": "2026-11-02T21:00:00Z",
  "full": false,
  "policies": [{"name": "default", "current": true, "policy": {"format": 1, "...": "node.json"}}]
}
```

A `settings` bundle holds one node policy's settings and nothing it
follows (see "Settings" below). The `settings` field is reserved for
settings kept outside node.json in a later format; this version writes
none and only notes that a file has them.

- **Export** (`ExportPolicy`, `ExportSeries`, `NewBundle`, `Bundle.Write`)
  leaves out the machine-local settings, `MachineLocal`: the `rpc`
  section, `no_sync`, `p2p.listen`, `p2p.advertise`, `p2p.port_map`, `p2p.port_map_gateway`, `p2p.announce_version` and the grind device
  and threads (the section's and each job's). A shared file then never
  opens someone's control interface or picks their GPU. `full` keeps them,
  for a backup or a clone of the same machine. No
  token, key or seed is ever in a bundle: they are not in node.json.
- **Reading** (`ReadBundle`) takes at most 16 MiB and 256 node policies.
  It refuses a field it does not know rather than dropping it, refuses a
  newer format, and checks every node policy as `Load` does, every series'
  parameters, and the names. A plain node.json is read as a bundle of one.
- **Merging** (`Merge(local, file, MergeOptions)`) returns the result and
  a `Plan`. By default it takes only what to follow (`Followed`, D150):
  - series new to local (a witness local lacks is added; two different
    witnesses are a conflict), except those `series_ceiling` declines;
  - followed issuers, series, pools and credits, merged as `AddFollow` does
    (in time linear in the entries, RED-044);
  - accepted issuers, as a set.

  Every other setting of the file is a node setting. The plan lists them
  in `SkippedSettings` and leaves them alone, so a file from someone else
  never turns off a defence of the node, points it at an address or
  starts work on it (RED-043). A setting added to node.json later is a
  node setting unless it is put in `Followed`. `Settings` takes them too:
  - peers, registries and grind jobs, as sets. A registry that is a local
    file is still skipped unless `Full`;
  - every single setting local leaves unset. A custom tracking template
    and the tracking weights count as one setting each.

  With `Settings`, the plan's `Defences` names first every node setting
  line it changes, except the ones in `Cosmetic` (`log.format`). A
  setting added later is named until someone shows it changes only how
  the node reports (RED-048, D152).

  The plan's `Follows` gives, for each series whose follow it adds to or
  changes, the series' pool count and how many pools the result follows.
  A whole-series follow of `LargeFollow` (65,536) pools or more is named
  first in `Defences`, even in a default import. This limits nothing; it
  tells the reader what the line costs (RED-046, D152).

  Where both set a value and they differ, local's is kept and the plan
  lists the conflict; `PreferFile` takes the file's. `Replace` takes the
  file's node policy whole, keeping local's machine-local settings, or
  without `Settings` only what it follows. `Full` takes the file's
  machine-local settings and node settings too. `SeriesOnly` (how a
  series bundle imports) takes only series, follows and accepted issuers.
  The plan lists what is added, changed and removed, the conflicts, the
  machine-local settings and node settings skipped, the defence lines, how
  many of the file's settings were already the same, and any series the
  result lists but would not accept (`Accepted`). A result that does not
  validate is refused, and the inputs are never changed.
- **Names.** A node policy made here or read from a bundle may not be a
  Windows device name (`con`, `nul`, `com1`, ...) or end in `.`, so it can
  be kept on any system (`checkNewName`). One already saved under such a
  name still loads.

## Settings: export, import and fit

A node's *settings* are everything in its node policy but what it follows
(`Followed`): peers, registries, limits, the p2p switches, tracking, logs,
the grind defaults and jobs, and `issuers.any` (decision D155). They are
there to be carried to another machine, kept as a backup, or shared.
node.json has no key, seed, passphrase or token. What else in it is
personal stays out of a plain export (`Personal`, RED-052, D156): a
registry that is a local file, a registry URL with a user name,
password, query or fragment, and a grind job on one payment or entry.
`-full` keeps them. Peers and `tracking.peers` are exported, as a setup
is made of them, and `ExportNotes` says what the file holds and left
out, so the person sharing it sees that first.

- **Export** (`ExportSettings(p, full)`) is `ExportPolicy` without the
  series, follows and accepted issuers. It goes in a bundle of scope
  `settings` (`ScopeSettings`). `ReadBundle` refuses a settings bundle
  that holds any of those.
- **Import** is `Merge` with `MergeOptions.SettingsOnly`. It drops what
  to follow from the file, even a whole node.json, and takes the
  settings as `Settings` does: the same conflicts, `Defences`, skipped
  machine-local settings and digest. With `Replace`, the file's settings
  replace local's, and local keeps what it follows and, unless `Full`,
  its machine-local settings. `SettingsOnly` with `SeriesOnly` is
  refused.
- **Paths** (`MapPaths`, `ParsePathMap`). The only local paths in
  node.json are registry files. Each `PathMap{From, To}` rewrites one
  that starts with `From` at a path boundary (`/data` never rewrites
  `/database`), before the merge. URLs are never rewritten. The rest of
  the path is joined to `To` with one separator, `To`'s own, and a
  `From` written the Windows way (a drive letter or a backslash) matches
  in any case and with either separator. A registry file a map rewrote
  is taken without `-full`; one it did not is skipped, as before
  (RED-055, D156).
- **Text** (`checkText`, in `Validate`). No text in a node policy may
  hold a control character, a bidirectional override or bytes that are
  not UTF-8: none is valid there, and a file's text reaches a terminal
  in the preview and the log. The error quotes the value escaped. The
  CLI also prints every value from a file through `termSafe` (RED-053,
  D156).
- **Series now used** (`Plan.NowUsed`). A series local lists but refuses
  (`Accepted`) that the result uses, because a setting such as
  `issuers.any` changed, is named in `NowUsed` and under the lines to
  read first (RED-056, D156).
- **Empty** (`Plan.Empty`). A conflict where the file's value was taken
  is a change, so a plan made of such conflicts alone is saved (RED-054,
  D156).
- **Fit** (`Fit(before, after, Machine)`) lists what the import brings
  in that may not fit the machine:
  - a grind device it lacks, or more threads than it runs;
  - a registry file that is not there (a network or device path, such
    as `\\host\share`, is named but never opened: a preview reaches
    nothing, RED-053);
  - an RPC or p2p listen address that is none of its interfaces';
  - an advertised address from another machine;
  - a grind job for a series the node policy does not list.

  Lines that `before` already had are not listed. The caller describes
  the machine (`grind.ThisMachine`) and puts the lines in `Plan.Fit`.
  Fit refuses nothing.

Nothing in a bundle changes what is valid, and nothing in a merge can make
a node refuse a heavier history: it writes only node.json, through the same
checks as any other change, and node.json has no depth limit.

## Extending

A new setting is a new optional field with a documented default. Bump
`Format` only for a change that old nodes would misread.

## Open file limit (ORANGE-037, D172)

`CheckFileLimit(logs)` compares the process's soft `RLIMIT_NOFILE`
(as Go raised it at start; unknown off Unix) with the pool item logs, one
per batch version held, plus `FileRoom` (256). The node counts the logs
it opened; `poon doctor` counts those the data directory holds
(`node.PoolItemLogs`, RED-235, D622). A node logs a warning at `Open` and
`poon doctor` adds an `open-files` check when the limit is low.

## Series witness ceilings (D170)

`series_ceiling` (0, the default, is off) lets a node decline series whose
witness ceiling it finds too large to check. When it is set, a policy
import leaves out any series it would add whose `max_witness` is 0 (not
set) or above it, with that series' follow rules, and lists each in the
plan's `declined` with the reason (`Policy.DeclinesSeries`). It never
drops a series the policy already lists. Declining a series is a lack of
information, not a verdict on any history, so it cannot split nodes that
have the same information. It is a node setting, so an import takes it
only with `-settings`. `poon init` and `poon series new` refuse such a
series on their own, unless `-any-ceiling` forces it.

Since D171 (RED-083) it is a bounded setting like the others (0, or 1,024
bytes to 1 GiB): `poon policy limits -set series_ceiling=N`. It stays 0 for
a new node, because the documents' example series sets no ceiling. An
import plan also lists in `unbounded` each series it adds, or whose
follow it changes, that sets no ceiling or one above 4 MiB
(`CeilingWarning`), and the text plan prints both lists, with the number
of follow rules a declined series took with it. `poon series info`,
`poon series followed` and `poon doctor` (check `ceiling`) show the same
warning for series the node already follows. A warning changes nothing
a node accepts.

`pool_ceiling` (D239, RED-156) does the same for pool sizes, and is on by
default (1,048,576 credits a pool, 1,024 to 2^30): `Accepted` refuses, and
an import declines, a series whose `pool_size` is above it, with
`ErrPoolCeiling` ("not followed here"), because each followed pool holds a
head table of about 64 bytes a credit. It is a lack of information, not a
verdict on the series, and it refuses no heavier history of a series the
node follows.

## Types

Every exported type, with the first sentence of its doc comment (step 9, S9-18, D453). When a type is added, renamed or removed, change its row here.

| Type | What it is |
| --- | --- |
| `Accepted` | Accepted is a known series the node accepts. |
| `BatchSources` | BatchSources are the outside sources of batches a node may use besides the network (S7-02, G17.2a, D353; NP "Outside batch sources", AR 6). |
| `Bound` | Bound is the range a node policy setting may take. |
| `Bounty` | Bounty is the node's part in the bounty market (D196). |
| `Build` | Build holds the building choices (S8-03, G17.3, NP 10, D367). |
| `BuildChange` | BuildChange changes the building choices (D367) by poon policy build, through a running node or in node.json (S9-03, D480). |
| `BuildFor` | BuildFor is one series the node builds for. |
| `BuildView` | BuildView is the building choices with every one spelled out, its default included, and the bounds each takes, so a front end shows them on a node whose node.json has no build section and offers only what a change takes (G9-13). |
| `Bundle` | Bundle is one shareable file of node policies. |
| `BundlePolicy` | BundlePolicy is one node policy in a bundle. |
| `Change` | Change is one line of a plan. |
| `Credit` | Credit holds the bounded settings of a credit series' batch versions and pending credit entries (S7-03, S7-04, D351). |
| `Entry` | Entry is one row of List. |
| `FileLimit` | FileLimit compares the open file limit with what a node may need: one store per followed pool that holds an item, and FileRoom more (ORANGE-037, D172). |
| `Follow` | Follow is one scope: an issuer, a series, some pools of a series or some credits of a series. |
| `FollowCount` | FollowCount says how much of a series the result of an import follows. |
| `Grind` | Grind configures the node's grinding (package grind, decision D109). |
| `GrindEdit` | GrindEdit is one change to a grind section, applied where the section is kept: by the node under the lock that orders its changes, or to node.json by a command run without a node. |
| `GrindJob` | GrindJob is a job the node runs by itself (grind.Spec). |
| `GrindLimits` | GrindLimits are the bounds a grind section is checked against, so a front end can offer exactly what validates (GUI/Blue's ask, D130). |
| `GrindRemove` | GrindRemove names one job to remove. |
| `GrindSet` | GrindSet changes a grind section's own settings. |
| `Issuers` | Issuers is the rule for which series a node accepts. |
| `Limit` | Limit is one bounded setting of a node policy: its bound, the value node.json gives (0: left out) and the value the node uses. |
| `Log` | Log configures the node's log (package logging). |
| `Lowered` | Lowered is one value Load brought down to a bound lowered since the file was written: the field, as named in node.json, the value written and the value used. |
| `Machine` | Machine describes the machine an import lands on, for Fit. |
| `Manager` | Manager keeps several node policies under one root directory: |
| `MergeOptions` | MergeOptions choose how an imported node policy meets the one a node has. |
| `P2P` | P2P configures connections to other full nodes. |
| `PathMap` | PathMap rewrites a local path that starts with From to start with To instead (MergeOptions.MapPaths). |
| `Plan` | Plan says what an import does to one node policy. |
| `Policy` | Policy is one node policy. |
| `RPC` | RPC configures the local control interface. |
| `Refused` | Refused is a listed series the node does not accept, and why. |
| `ReleaseAdded` | ReleaseAdded is what AddRelease did with a release. |
| `SeriesInfo` | SeriesInfo is one known series, with the issuer's witness when the series names an issuer. |
| `Tracking` | Tracking is what a node records about its peers and how offences are treated. |
