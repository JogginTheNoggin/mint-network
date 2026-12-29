# Architecture

## Summary

This document maps the Credit-series design (*Credit-series: Proof of
Ownership* and its companions) onto the code. The code is a stack of small
Go packages. Each package depends only on packages below it, and the
design's three tiers of rules (consensus, series, node policy) each have a
fixed home. The consensus packages are pure: they read no clock, no disk
and no network, so the same inputs always give the same selected history.

A series' credits come in batches of pools ([batches.md](batches.md)).
Each credit keeps a chain of **credit entries** (`pkg/credit`,
`pkg/creditchain`); each pool keeps a history of **pool entries** that
order those credit entries and carry the head root (`pkg/poolentry`,
`pkg/poolhist`); **leveled layers** add work at four levels (batch, pool
entry, credit entry, transaction), counted by `pkg/tally`. Batch versions
are chosen by from(batch k) (`pkg/batchver`, `pkg/seriesver`).
`pkg/creditpool` holds a series' pools as the engine sees them.

`pkg/engine` is the boundary of the full node. It takes items from any
transport, says whether to forward them, and reports what changed.
`pkg/node` wraps it with a data directory: the node policy and the stores,
replayed through the engine on start-up so nothing on disk is trusted.
`pkg/p2p` connects nodes over the wire protocol of `pkg/wire`: it hands
what peers send to the node and forwards what the node keeps, and it never
decides validity. `pkg/rpc` gives the owner local control. Peer discovery
and management live in `pkg/p2p` too, with the peer book and ranking in
`pkg/peers`, bootstrap lists in `pkg/registry`, the record of what each
peer does in `pkg/tracking`. The wallet (`pkg/wallet`) sits beside the node and talks to it
only through reads and submissions.

The node runs the credit path alone. The model from before the Credit
series (one chain of entries per pool) is gone under the owner's
"Credit-series only" rule (D596): it stopped travelling between nodes in
CO-02 (D599), and the last of it inside a node went with CO-12e (D625).
A rival claim is built on the credit path: a credit entry on the
credit's head at an earlier pool entry, and a pool entry naming it (S9-28,
D522, D523). This page was rewritten for the Credit series in step 9
(S9-17, D482) and for the credit path alone in CO-07b (D627).

## Package layers

```mermaid
graph TD
  main[cmd/poon] --> cmd
  cmd[cli] --> daemon
  cmd --> watch
  daemon --> rpc
  daemon --> p2p
  daemon --> watch
  rpc --> watch
  rpc --> filter
  rpc --> grind
  daemon --> grind
  cmd --> grind
  grind --> node
  watch --> filter
  watch --> node
  filter --> policy
  cmd[cli] --> rpc
  cmd --> node
  cmd --> p2p
  rpc --> node
  rpc --> p2p
  p2p --> node
  p2p --> wire
  p2p --> engine
  p2p --> history
  p2p --> nodepolicy
  p2p --> peers
  p2p --> registry
  p2p --> tracking
  p2p --> chase
  chase --> peers
  tracking --> peers
  tracking --> weight
  nodepolicy --> tracking
  rpc --> tracking
  rpc --> chase
  peers --> wire
  registry --> wire
  rpc --> peers
  rpc --> wallet
  cmd --> wallet
  cmd --> sim
  sim --> engine
  wallet --> policy
  wallet --> tx
  wallet --> series
  wire --> entry
  wire --> layer
  wire --> tx
  node --> engine
  node --> store
  node --> nodepolicy
  nodepolicy --> history
  nodepolicy --> series
  cmd --> engine
  engine --> creditpool
  engine --> seriesver
  engine --> history
  engine --> mempool
  seriesver --> batchver
  seriesver --> creditpool
  batchver --> tally
  creditpool --> poolhist
  creditpool --> creditchain
  creditpool --> tally
  poolhist --> poolentry
  poolhist --> tally
  poolentry --> credit
  creditchain --> credit
  creditchain --> state
  credit --> tx
  tally --> layer
  history --> entry
  history --> layer
  history --> state
  mempool --> tx
  entry --> tx
  state --> tx
  tx --> series
  tx --> policy
  series --> policy
  layer --> weight
  history --> weight
  policy --> hash
  policy --> encoding
  layer --> hash
  layer --> encoding
```

Arrows show imports; `hash`, `weight` and `encoding` import nothing from the
project. Every package above `policy` also imports `hash`, and most import
`encoding`; those edges are left out for readability.

| Layer | Packages | Holds |
| --- | --- | --- |
| Primitives | `encoding`, `hash`, `weight` | Byte form, hashes, strength and weight |
| Series tier | `series`, `policy` | Published rules of a series, addresses, witnesses |
| Consensus tier | `tx`, `credit`, `creditchain`, `poolentry`, `layer`, `tally`, `poolhist`, `batchver`, `seriesver`, `state` | Validity, weight, selection and switching on the credit path |
| Node policy | `mempool`, `creditpool`, `engine` (and their `Config`), `nodepolicy` | What to keep, follow and forward |
| Node | `store`, `node`, `rpc`, `daemon`, `grind` | Disk, the data directory, local control, running and reloading a node, devices and grind jobs |
| Viewing | `filter`, `watch` | One filter for every front end; views of what the node holds and a live event stream |
| Network | `wire`, `peers`, `registry`, `tracking`, `chase`, `p2p` | Messages between full nodes, the peer book and ranking, bootstrap lists, peer tracking, the chase queue, discovery, forwarding, catch-up |
| Wallet | `wallet` | Keys from one seed, payments, requests, co-signing, following weight |
| Tools | `cmd/poon`, `cli`, `sim`, `vectors`, `testutil` | CLI, demo, network simulator, published vectors, test helpers |

## The three tiers

The design asks two questions of every rule. If two nodes following the same
series disagreed on it, could they select different histories? If so, is it the
same for every series?

- **Consensus** rules are the same everywhere: what makes a transaction, a
  credit entry, a pool entry or a release valid, how a layer's weight is
  computed, which pool history and which batch version is selected, and
  what happens to transactions when the selection switches.
- **Series** rules are fixed by the series definition and read through
  `*series.Series`: the hash, units per credit, pool size, the pool and
  batch limits, the minimum layer and entry strengths, the allowed policy
  types and key algorithms, the witness ceiling, and the issuer and what
  it may do (closed batches, rotation).
- **Node policy** may differ between nodes without anyone disagreeing about
  ownership: K (how many rival histories to keep), how many pending
  transactions to hold, which series, pools and credits to follow, and when a
  receiver considers a payment final. It lives in `history.Config`,
  `engine.Config` and the arguments of `mempool.New`, with provisional
  defaults recorded in [decisions.md](decisions.md).

## Data flow through a full node

```mermaid
sequenceDiagram
  participant T as Transport (p2p, rpc, store replay)
  participant E as engine.Engine
  participant C as creditpool.Pools
  participant H as poolhist.Pool
  T->>E: HandleTx(tx, origin)
  E->>E: seen list, follows?, tx.CheckStateless
  E->>C: pending set of its credit (checked at the credit's head)
  T->>E: credit entry (pushed or fetched)
  E->>C: AddCreditEntry (checked once on its credit chain)
  T->>E: pool entry
  E->>C: AddPoolEntry (credit entries it names, head root)
  C->>H: add to the pool's tree, reselect
  H-->>C: switch? (unchanged, carried, void)
  T->>E: leveled layer
  E->>C: AddLayer (tally at its level and target)
  C->>H: Touch, reselect
```

1. **Transactions** are checked without state first (credit id, amounts,
   addresses, witnesses for a claim). Then they wait in the pending set of
   their credit, checked against that credit's head. Pending transactions
   are first come, first served: a second spend of the same portion is
   refused, not swapped in.
2. **Credit entries** hold transactions of one credit after its previous
   entry (or its credit root). A credit entry's validity depends only on
   its credit's chain before it, so it is checked once, when it arrives,
   and is valid in any pool history where it extends its credit's head.
   A previous that is not held is fetched, never invalid.
3. **Pool entries** name at most one credit entry per credit, in serial
   order, each extending its credit's head, and carry the head root after
   them. A pool entry's own weight is its hash's plus its layers' plus
   own(m) of each credit entry it includes ([modules/tally.md](modules/tally.md)).
4. **Leveled layers** add work to a batch, a pool entry, a credit entry or
   a transaction, and so to every history that holds their target. A layer
   counts only if its strength reaches the series minimum.
5. **Selection** keeps the heaviest valid pool history. The node switches
   only to one strictly heavier after the fork; at equal weight it keeps
   the one it holds. Batch versions are chosen the same way, by
   from(batch k). There is no depth limit.
6. **Switching** rolls the head table back to the fork and forward along
   the new history, and sorts every transaction of the old segment into
   unchanged, carried (still valid, back to pending) or void (PP 6.2).
7. **Pruning** keeps the selected history, the top K rival histories by
   weight, and a bounded number tying the selected weight. Anything pruned
   is fetched again if it is shown heavier (C7).

## Pool histories and credit chains

`poolhist.Pool` keeps every held pool entry as a node in a tree rooted at
the pool root, with the head table at the selected tip and, for each
selected pool entry, what it changed in the table, so a switch rolls the
table back and forward instead of rebuilding it. Pool entries are kept in
runs of the tree (each run a stretch with no fork), each with a Fenwick tree over own(p), so a history's
weight, the weight after a fork and the fork itself take a few steps per
run, never one per pool entry. `creditchain.Chain` keeps the credit
entries of one credit as a tree from its credit root, with one state that
moves only when asked, so a run of entries is checked without going back
to the root. `pkg/tally` keeps one running sum per level and target, so
own(m) and own(p) never walk every layer.

A rival claim at the default is a credit entry and a pool entry, weighed by the pool
history above (S9-28, D522).

## Where later milestones attach

- **Storage (M2, done)** wraps the engine in `pkg/node`: it appends every
  kept item (credit entries, pool entries, layers, releases and pending
  transactions) to its log and feeds
  them back through the `Handle*` calls, as `Stored`, on start-up.
  Consensus packages stay in memory and unaware of disk.
- **Wire protocol and forwarding (M3, done)**: `pkg/p2p` turns bytes into
  items with `pkg/wire`, calls the node with `Pushed` or `Requested` and
  the sending peer, and forwards what the node reports through its
  observers when the engine says to forward. Serving history data reads the
  engine through `Engine.History`. See [modules/p2p.md](modules/p2p.md).
- **Peer discovery (M4, done)**: `pkg/p2p` verifies each peer's follows with
  follow requests, relays discovery requests, and keeps the peer book of
  `pkg/peers` (saved as `peers.json`) filled from peer lists, broadcasts and
  the registries of `pkg/registry`. See [modules/peers.md](modules/peers.md).
- **Peer management (M5, done)**: `pkg/p2p` sorts peers into priority,
  backup and candidate slots by points from `pkg/tracking`, handles their
  messages in that order, flags, times out and blocks misbehaving
  addresses, and asks for a heavier rival history's items on the credit
  path, checking the work behind it before fetching it. Like discovery,
  it decides who to talk to and what to fetch, and never changes
  validity: the engine still switches only on weight it computed. See
  [modules/tracking.md](modules/tracking.md).

- **Wallet (M6, done)**: `pkg/wallet` sits beside the node, never inside
  it: it reads holdings and payments and submits transactions through
  the `wallet.Node` interface (`rpc.WalletNode` for a running node), and
  everything it does is a holder's habit, not a rule. The node gained one
  read for it: the rivals of a transaction in rival histories, and on the
  credit path each credit's holdings and settlement read from its credit
  entries. Light mode is a node policy that follows only the
  wallet's pools. See [modules/wallet.md](modules/wallet.md).

- **Simulation, fuzzing, benchmarks (M7, done)**: `pkg/sim` runs real
  engines over a simulated network in virtual time, so the design's tests
  run on the real rules; fuzz targets cover every decoder and benchmarks
  the hot paths. See [modules/sim.md](modules/sim.md) and
  [simulation.md](simulation.md).

- **Viewing and watching (M10, done)**: `pkg/watch` reads the engine
  (through `Engine.History` and the pending pool) for its views and
  observes the node for its event stream; `pkg/filter` is the one way
  every view, the stream, the RPC and the command line select items.
  `pkg/daemon` runs the node and reloads it in place when its node policy
  changes, so following is set and forget. None of it changes validity.
  See [modules/watch.md](modules/watch.md),
  [modules/filter.md](modules/filter.md) and
  [modules/daemon.md](modules/daemon.md).
- **Grinders (M11, done)**: `pkg/grind` detects devices, keeps one
  grinder per hash and kind of device, chooses a plan (a device by name
  or auto) and runs jobs on targets (`tip`, `pending`, an entry, or a
  leveled target with `-level`), by hand,
  within hours or from the node policy. The search loops in `pkg/engine`
  (leveled layers) and `pkg/layer` take any hasher, so a new device or hash needs no change
  elsewhere, and every search finds what the plain one finds. See
  [modules/grind.md](modules/grind.md).

See [roadmap.md](roadmap.md) for the milestones and
[modules/README.md](modules/README.md) for one page per package.
