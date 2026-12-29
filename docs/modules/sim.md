# pkg/sim

## Summary

A deterministic simulator of many full nodes on the credit path. Every
node is a real `engine.Engine`, so every rule is the real one. Only the
network is simulated: links with latency, partitions and heals, flooding
of the credit series' items, and asks for an item a node is missing.
Time is virtual, in milliseconds, and every random choice comes from one
seed: the topology, latencies, payments and the nonces builders try. A
run therefore repeats to the last hash, and a failure can be replayed by
its seed. Each node runs with the default node policy's limits unless a
scenario is given others (`Net.Engine`), such as the tightest a node can
run with (`nodepolicy.Tightest`).

`poon sim` runs its scenarios from the command line, and
[../simulation.md](../simulation.md) records what they measured. The
older model of one entry history per pool, with its `attack` and
`sizing` scenarios, went with CO-10 (D623): the credit path has no
payment measure for a threshold to wait on (D603).

## The network

- `New(Config{Seed, Nodes, Degree, MinLatency, MaxLatency, Series, Engine, Credits, Ctx})`
  makes the nodes, each following the whole series. The links form a ring
  plus `Degree` random links per node, each with a fixed latency drawn from
  the range. `Engine` nil is the default node policy's engine config
  (`nodepolicy.Policy.EngineConfig`).
- `At`, `After`, `Every`, `Run`, `RunUntil`, `Settle` drive the event queue.
  Events at the same time run in the order they were scheduled. The
  credit pools date what they take by the virtual clock.
- `Partition(groups...)` cuts every link between groups. A message over a
  cut link is lost. `Heal()` restores the links, and the two ends of each
  one send each other every credit-path item they took, in the order taken,
  as reconnecting nodes catch up. `Isolate`, `Rejoin` and `Restart` (a new,
  empty engine) do the same for one node; a node does not reconnect to a
  neighbour still cut off (`Down`, `Linked`).
- Messages: a transaction held per credit (`Engine.HoldCreditTx`), a credit
  entry (`AddCreditEntry`), a pool entry (`AddPoolPage`), a leveled layer
  (`AddLayer`), a batch release (`seriesver.Holder.AddRelease`), an ask for
  an item, and an ask for the layers on a target.
- An item that reaches a node before what it rests on waits, and the
  missing item is asked of the sender (again after 2 seconds); an item of
  a pool no held batch version has waits for the release.

This models what reaches each node and when. It does not model the byte
form, peer categories, ranking or chasing. Those are `pkg/p2p`'s, tested
over real connections (decision D71).

## Workloads

- `CreditWallets`: holders with keys from labels. `ClaimPools` claims every
  credit of some pools through random nodes. `Pay(node, version, serial)`
  spends one or two portions the credit chain shows a holder owning, split
  or merged.
- `StartCreditBuilder(node, version, pool, buildEvery, workEvery, tries, levels...)`:
  every `buildEvery` the node builds a credit entry for each credit with
  pending payments and a pool entry naming them; every `workEvery` it adds
  a leveled layer at the next of `levels` (`AllLevels`: pool entry, credit
  entry, transaction).

## Scenarios

| Scenario | Design test | What it reports |
| --- | --- | --- |
| `Load` | order and agreement, conservation | Agreement on every pool's selected tip and weight, conservation read from the credit chains at every node, payments included at node 0 |
| `Partition` | switch correctness, displaced transactions, the P0 scenario (C51, D79) | Which side's history every node selected (`winner`) and which weighs more at node 0 after the heal (`heavier_side`, `weights`); then the switch's carried and void transactions, and the split's payments: lost, contested, sent again |
| `Churn` | nodes join, leave and restart (D223) | Agreement and conservation after nodes were cut off and rejoined with their data or restarted with none, payments included |
| `RivalBatch` | an issuer's rival batch (S9-05) | Whether every node ends on the heavier batch version |

`Load` and `Churn` count a pool whose nodes hold different tips of
exactly the same weight under `tied`, not as a disagreement: each node
keeps the tip it holds until any later weight decides it (TE 5.1, D248;
Black's R103 D note, D625). `PoolTied` reads it.

Each counts payments (`sent`, `refused`) apart from claims (`claims`,
`claims_refused`) and is `vacuous` when nothing was tested: no payment
included, or the sides of a partition never differed (RED-143).

`Config.Credits` (and `Net.Credits`) limits a run to the first pools of a
series: every node still follows the whole series, but only those pools
are claimed, paid in and built on, so the default series' 1,024 pools
can be simulated on two (`Sim.Pools`, `Sim.Credits`; D223).

In `Partition` the builders stop at the end of the split, so the two tips
are what the sides grew apart and nothing built during the catch-up
changes which weighs more. After the heal settles, `heavier_side` reads
both tips' weights at node 0 from its selected tip and inactive
histories' tips, and `winner` is the side whose tip every node's selected
history holds. Then the builders start again and the wallets send again
what was carried back but not held (D357).

## Measures

- `PoolTip(node, version, pool)` and `PoolAgree(version, pool)`: the
  selected tip and weight, at one node and at all.
- `CheckCreditConservation(node, version, first, count)`: every claimed
  credit's unspent portions, read from its credit chain, add up to the
  supply.
- `Included(node, version, pool, tid)`: a credit entry the selected
  history names holds the transaction.
- `CreditStats()`: items taken, layers by level, switches, carried and
  void transactions, parked items; `Stats()`: messages sent, delivered,
  lost to cuts, and asks.

## Tests

- `c51_test.go`: `TestC51PartitionEndsOnTheHeavierSide`, the P0 scenario
  (C51): every node ends on the heavier side, at the default settings and
  at the tightest, on the default network (3 seeds) and on a 24-node one
  split for 60 s. At the default settings no uncontested payment is lost.
- `credit_test.go`: load (repeatable), the partition's switch with carried
  transactions, and the rival batch.
- `churn_test.go`: churn (repeatable) and a few pools of a large series.
- `orange054_test.go`: a rejoin leaves a down neighbour cut; claims counted
  apart; a partition on a series with floors.
- `credit_internal_test.go`: an item waits for what it rests on, and for
  its release.

`pkg/cli/sim_test.go` drives `poon sim`.

## Extending

- **A new scenario** is a function building a `Sim`, a workload and its
  measures, returning a JSON-friendly report. Add it to `poon sim` and to
  [../simulation.md](../simulation.md) with its numbers.
- **Another network behaviour** belongs in `credit.go`. Keep each
  message's handling in `receiveCredit`.
- **A different series**: every scenario takes a `*series.Series`. `poon
  sim -series` picks the default series (the default), the testnet,
  the quick testnet, the worked example's or a file; other floors run on
  a test-marked copy (D223).
- **Other limits**: `Net.Engine` runs every node with another engine
  config, such as `nodepolicy.Tightest().EngineConfig(seriesver.Config{})`.
- **Stopping a run**: `Config.Ctx` (and `Net.Ctx`), when set, stops a
  run once done: events stop being handled while time still passes, so
  every loop over time ends, and builds and layer searches use it, so a
  search at a floor out of reach stops too. `poon sim` passes the
  command's context and marks the partial result `"interrupted": true`
  (RED-147, D226).

## poon sim cluster

`poon sim cluster` (in `pkg/cli/cluster.go`, D223) is not this package:
it runs real `poon` nodes in one process over real loopback sockets,
each with its own node policy and store in a folder, and drives them
through their RPC in real time: claims, payments, building and layers,
nodes stopped and started again from their data, and strangers sending
junk to their peer ports. It ends when every node selects the same
history in every pool used (or `-settle` passes) and checks conservation
at every node. It exercises what this package leaves out (pkg/p2p, the
store, restarts from disk); it is not deterministic.

Since D224 it always runs on a copy of the series marked as a test
series, so the claims it makes to keys anyone can derive are never valid
on a real series (RED-141). `-dir` must not hold node policies, and no
cluster node is left current there. It waits for the nodes' ring to link
before it claims, keeps building at the end while a taken claim is not
yet held at node 0, and counts a taken claim that never lands as a
conservation failure. A pool used that never moved past its root makes
the run `"vacuous": true` and exits 1 (RED-143). An interrupt stops it
with the partial result and `"interrupted": true`, and removes its
temporary folder (RED-142).

Its builders build the credit path through the step 8 RPC (D439): a
credit entry for each credit used with pending payments, a pool entry
naming them and a pool-entry layer, in every pool used. Payments spend
the credit chains' holdings, and agreement, conservation and `vacuous`
read the credit path, also reported apart as `credit_agree` and
`credit_conserve`. A node restarted from its data keeps an implied
series' pool items (D448) and catches up on the credit path (S9-25).
Each stop waits at most `-stop-limit` (30 s, 1 s to 10 min); a node that
does not stop is listed in `not_stopped`, never started again, and fails
the run (ORANGE-061 P5). `poon sim sandbox` shares the builder and both
flags.

## Types

Every exported type, with the first sentence of its doc comment (step 9, S9-18, D453). When a type is added, renamed or removed, change its row here.

| Type | What it is |
| --- | --- |
| `ChurnConfig` | ChurnConfig sets up a churn run: nodes leave and come back, or restart with no data, while payments and building go on (D223). |
| `ChurnReport` | ChurnReport is what a churn run measured. |
| `Config` | Config sets up a simulation. |
| `CreditBuilder` | CreditBuilder is one node building credit entries and pool entries and adding leveled layers in one pool at fixed periods. |
| `CreditStats` | CreditStats counts what one node's credit path did. |
| `CreditWallets` | CreditWallets are the simulated holders on the credit path: they claim and pay through Sim.SubmitCredit, in any batch version. |
| `LoadReport` | LoadReport is what a run on the credit path measured. |
| `Net` | Net is the shape of a network for a scenario. |
| `Node` | Node is one simulated full node. |
| `PartitionReport` | PartitionReport is what a partition and heal on the credit path measured. |
| `RivalConfig` | RivalConfig sets up a rival-batch run. |
| `RivalReport` | RivalReport is what a rival-batch run measured. |
| `Sim` | Sim is one simulated network. |
| `Stats` | Stats counts what the network carried. |
| `Time` | Time is virtual time in milliseconds since the start of a run. |
