# Simulation results

## Summary

What the simulator ([modules/sim.md](modules/sim.md)) measures on the
credit path: payments held per credit at their credit's head, credit
entries, pool entries, and leveled layers at the pool entry, credit entry
and transaction levels, plus batch releases. Every node is a real engine
with the default node policy's limits. The numbers below were measured
in Source Round 103 (CO-10, D623) on the worked example's series (8
credits of 100 units in 2 pools of 4, minimum layer strength 0), on 16
nodes, 4 of them builders, each trying 64 nonces per pool every 500 ms
and building every 2 s, with link delays of 20 to 200 ms. Each number can
be reproduced with the command beside it. The findings:

- Agreement and conservation held in every run of load and churn: every
  node selected the same tip and weight of every pool, and every claimed
  credit's portions, read from its credit chain, summed to its supply.
- After a partition, every node ended on the heavier side in every run,
  at 16 nodes and at 32 (C51). No payment made during a 30 s split was
  lost.
- With nodes leaving, rejoining and restarting with no data, every node
  still came back to the same histories.

These are measurements of this model, not of a real network: see
[Limits](#limits).

`poon sim` runs on the built-in default series unless told otherwise
(D223), so to reproduce the numbers below add `-series example` to each
command. The older model of one entry history per pool, with its
`attack` and `sizing` scenarios and the figures measured on it, went
with CO-10 (D623): the credit path has no payment measure for a
receiver's threshold to wait on (D603), and weight decides between
histories by the same rule, which `partition` measures.

## Load

`poon sim load -series example -runs 10`, 60 s of payments: builders
build a credit entry for each credit with pending payments and a pool
entry naming them, and add layers at the three levels in turn. In all 10
runs every node agreed and conserved, with no pool tied. 1,852 of the 1,877 payments sent
were included; the rest were still pending when the builders stopped.

At 64 nodes and 16 builders (`poon sim load -series example -nodes 64
-builders 16 -runs 3`) all 3 runs agreed and conserved, and 562 of 569
payments were included.

A pool whose nodes end on different tips of exactly the same weight is
reported under `tied` and does not make `agree` false: each node keeps
the tip it holds until any later weight decides it (TE 5.1, D248). Seed
1 of the quick test series (`poon sim load -series testnet-quick -seed
1`) ends so in pool 1 (`tied: 1`).

## Partitions (C51)

`poon sim partition -series example -runs 10`, a 30 s split: each side
pays in its own half of the last pool's credits and builds its own
history. The builders stop at the end of the split, so the two tips are
what the sides grew apart. After the heal settles, `heavier_side` is the
side whose tip weighs more at node 0 (`weights`, read from its selected
tip and its inactive histories' tips), and `winner` is the side whose tip
every node's selected history holds. In all 10 runs the winner was the
heavier side. The switches carried 2,798 displaced transactions back to
pending and made none void, and none of the 723 payments made during the
split was lost. A carried payment that spends what another carried
payment made is not held while that one is pending (D357: the node's
choice, and the payer sends it again), so the wallets send such payments
again after the heal; 322 sends were needed.

At 32 nodes and 8 builders, split for 60 s (`poon sim partition -series
example -nodes 32 -builders 8 -split 60000 -runs 5`), every node ended on
the heavier side in all 5 runs, with 6,790 transactions carried. 38 of
804 payments were lost: they were still being sent again when the 20 s
after the heal ended, not refused.

`TestC51PartitionEndsOnTheHeavierSide` (`pkg/sim`) holds this as the P0
scenario of the consensus audit: on the default network (3 seeds) and on
a 24-node one split for 60 s, at the default node policy and at the
tightest (`nodepolicy.Tightest`, every bounded setting at its floor),
every node ends on the heavier side. At the tightest settings the
`max_pending` floor of 16 caps what a node holds pending, so payments can
be lost there; the heavier side still wins.

## Churn

`poon sim churn -series example -runs 10`: a node goes down every 3 s for
4 s, and half of the downs restart with no data. In all 10 runs, after
187 leaves (90 of them restarts), every node agreed and conserved, and
1,702 of 1,850 payments were included.

## A rival batch (S9-05)

`sim.RivalBatch` has no `poon sim` command (`go test -run Rival -v
./pkg/sim` prints its reports): an explicit chain of two batches, then
the issuer releases a rival batch 1 of two pools; holders claim its
credits and builders build in its pools. With the held batch's builders
moved to the rival, and with both versions built at once, every node
ended on the same batch chain, the version of batch 1 with the larger
from(batch 1), in all 20 runs of Source Round 76 (the rival was the
heavier one in 14 of them). `TestRivalBatchScenario` keeps it.

## The cluster and sandbox on the credit path (S9-06)

Since Source Round 77 (D439, D440) `poon sim cluster` and `poon sim
sandbox` build the credit path on real nodes, through the same RPC as
`poon build credit`, `poon build pool` and `poon work leveled`. In every
pool used, each builder builds a credit entry for each credit with
pending payments, then a pool entry naming them, then a pool-entry layer.
Payments spend the credit chains' holdings, and agreement and
conservation are read from the credit path, also reported apart as
`credit_agree` and `credit_conserve`, so a failure names its path. A
node restarted from its data keeps an implied series' pool items (D448)
and catches up on the credit path (S9-25), so a run with kills holds the
credit path to the same verdict. The result also adds `credit_entries`, `pool_entries`,
`leveled_layers`, `credit_settled` and `credit_tips`.

A node that does not stop within `-stop-limit` (30 s by default, 1 s to
10 min) is listed under `not_stopped` and the run exits 1, so a hang
becomes a finding instead of a stuck run (ORANGE-061 P5). The nodes stop
together, so the whole stop takes at most one limit.

A three-node cluster on the credit path alone
(`poon sim cluster -nodes 3 -for 8s -kill-every 0 -junk 0 -series testnet-quick -min-entry-strength 2 -min-layer-strength 6`)
took 22 s on this container: 58 credit entries, 27 pool entries and 38
layers, and all 26 payments sent were settled, with every node on one
history and every credit's supply in place.

## A sandbox to join

`poon sim sandbox` (D232) is not a measurement. It keeps real test
nodes running on this computer, paying and building, so a node of your
own can join them. See
[How to use the testnet](guide/headless/4-how-to-use-the-testnet.md#7-practice-against-a-sandbox).

## Limits

- **The network is a model.** It has fixed latencies and flooding, and
  catch-up is simplified. There is no bandwidth limit, no peer ranking and
  no chasing (`pkg/p2p` has those and tests them over real connections).
- **Builders are uniform.** Each has fixed tries per period. Real power is
  uneven.
- **Runs are short.** They cover minutes of virtual time, on networks of
  at most 64 nodes, on one small series. Numbers for a real series need
  its own parameters: `pkg/sim` takes any series.

The peer management defaults (D62) are not exercised here, since the
simulator does not model peer ranking.
