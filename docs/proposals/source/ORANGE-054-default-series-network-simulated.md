# ORANGE-054: The network simulated on the default series; it agrees and conserves, but real nodes can lag minutes after heavy churn

| Field | Value |
| --- | --- |
| Status | accepted: all ten findings fixed in D225 (Round 49) |
| Based on | `main` @ `3887505` with Blue's #429 (`dec4f69`) applied |
| Area | `pkg/sim` (all scenarios), `pkg/cli/cluster.go` (`poon sim cluster`), `pkg/p2p` (weight check, chase), `pkg/tracking` (flags, chase budget), `pkg/chase` (`Evidence`) |
| Effort | measurements and findings; four small fixes proposed, two design questions for Grey |
| Decided by | Grey |

Run outside a round, at the owner's request: a deep test of the network
with the Round 48 simulator (D223), on the default series, checking both
what the network does and whether the simulator and the node work as
intended.

## Summary

Every simulated scenario was run on the built-in default series (32,768
mints in pools of 32, SHA-512/256), on a test-marked copy with the
floors lowered from 20 and 24 bits to 12 and 16 bits
(`-min-entry-strength 12 -min-layer-strength 16`). Everything else is the
default series' own rules. At the real floors one 10-second load run took
3 minutes 42 seconds of hashing; at 12 and 16 bits a 60-second run takes
6 seconds. Runs at 8/12, 14/18 and 16/20 bits gave the same results, so
the lowered floors do not change what is measured. In all, about 700
simulated runs and 18 runs of real nodes over real sockets.

**What works.**

- **Agreement and conservation held in every simulated run** of load,
  partition and churn, from 16 to 128 nodes. The only exception is
  links of 1 to 3 seconds, where 2 runs in 5 ended on an exact tie (see
  finding 8), which the selection rule allows (D11).
- **About 97% of payments settle in a run**, waiting 1.6 to 1.7 seconds
  on average. The other 3% were handed in during the last build period,
  after the builders stopped. At 64 and 128 nodes it is 99.5%.
- **Partitions heal on the heavier ledger every time**, at 16, 32 and
  64 nodes, for splits of 30 and 120 seconds, and with K = 1.
- **Churn is survived.** With nodes leaving, rejoining and restarting
  with no data, every run agreed and conserved. 94% of payments settled
  (84% under heavy churn).
- **Real nodes agree and conserve.** In 18 cluster runs (6 to 16 real
  nodes, kills every 3 to 10 seconds, junk connections), every mint held
  its supply at every node, about 99% of payments settled, and 14 runs
  agreed within seconds.

**Problems found, most important first.** Findings 1 to 4 are in the
node. Findings 5 to 10 are in the simulator's scenarios and reports.
None is a consensus problem: every node that lagged held a valid ledger
and caught up, or would have, once its information arrived.

1. **Under heavy churn, a real node can stay on a lighter ledger for over
   six minutes, and possibly up to an hour.** Honest peers flag each
   other "over budget" while nodes restart and catch up. Once a peer's
   flags reach 5, it is no longer a priority peer, so the weight check
   stops asking it. Chases from it are refused once it passes 30 chases
   in 10 minutes. A node with one configured peer was left 58 entries
   behind for the whole six-minute settle. The flags last an hour.
   Restarting the nodes ended it within 20 seconds: a new connection
   catches up whatever the flags say.
2. **A gap of one layer on a shared entry can take five minutes or more
   to close.** A chase on such a gap ended "provisional work X does not
   beat X", with equal values. After that the sender's chase backoff
   grows from 30 seconds by doubling. Seen in 2 of 18 cluster runs: one
   took 297 s to agree, the other did not agree within 6 minutes.
3. **`poon chases` fails whenever the chase queue is not empty.**
   `chase.Evidence` has `MarshalText` but no `UnmarshalText`, so the
   client cannot read the reply. This is on `main`.
4. **The known gap, measured: a payment handed to a cut-off node is
   never sent on.** In churn runs, of the payments handed to a down node
   that does not build, 23% stayed pending at that node forever.
5. **The partition scenario reports lost payments that are not lost.**
   Its rebuild adds `Tries` nonces of work, which at a real floor is less
   than one layer, so the rebuilt entry is never selected. With work
   until a layer is found, "lost" drops from 914 in 30 runs to 0.
6. **The partition scenario's "heavier side" can be wrong.** It compares
   each side's view before the heal. Work one side added to a shared
   entry counts for the other side's ledger too, and only shows after
   the heal. The 2 runs in 30 where the "lighter" side won were heavier
   with full information.
7. **`sent` and `refused` count the claims**, 64 at the default series,
   so settled payments look like 72% of what was sent when they are 97%.
   This affects the load and churn reports and the "Settled of sent"
   column in `docs/simulation.md`.
8. **The simulator calls an exact tie a disagreement.** Credit comes in
   powers of two, so equal weights are common, and with the builders
   stopped nothing breaks the tie.
9. **The churn model lets a down node back online.** When a node
   rejoins, every link to its neighbours comes back up, including links
   to neighbours that are still down. This happened in 7% of checks.
10. **The default attack threshold is low for a floor series.** "8
    layers at the floor" is reached in about 3 seconds. An attacker with
    10% of the work then reverses 37% of payments, against 13% at 128
    layers (18 s).

**Proposed.** Fix 3, 5, 6, 7, 8 and 9: they are small and change no
node behaviour except the `poon chases` client. Findings 1, 2 and 4 are
design questions for Grey, with options under
[Proposals](#proposals). Black may want to confirm that none of these
options touches consensus. They only change when a node asks for
information, never what it accepts.

## Measurements

Machine: the cloud container, 4 cores, Go 1.27.3, the `poon` built from
`main` @ `3887505` with #429. Every simulated row adds
`-series default -min-entry-strength 12 -min-layer-strength 16` unless it
says otherwise. Seeds start at 1, so every simulated row can be
reproduced exactly. Payments are counted without the claims (finding 7).

### Floors do not change the result

`poon sim load -runs N` at each pair of floors (tries scale with the
layer floor):

| Floors (entry/layer) | Runs | Agree | Payments settled | Mean wait | Sibling share | Time for the runs |
| --- | --- | --- | --- | --- | --- | --- |
| 8/12 | 10 | 10 | 1,796 / 1,854 (96.9%) | 1.65 s | 0.0006 | 6 s |
| 12/16 | 30 | 30 | 5,407 / 5,558 (97.3%) | 1.69 s | 0.0007 | 3 min |
| 14/18 | 30 | 30 | 5,422 / 5,573 (97.3%) | 1.62 s | 0.0010 | 12 min |
| 16/20 | 10 | 10 | 1,800 / 1,859 (96.8%) | 1.68 s | 0.0009 | 15 min |
| 20/24 (real), 10 s run | 1 | 1 | 22 / 27 | 1.58 s | 0 | 3 min 42 s |

The unsettled 3% are all still pending at node 0. A diagnostic run of 5
seeds put each of them in the last build period, after the builders
stop.

### Load, rate, pools and size

| Run | Agree | Payments settled | Mean wait | Sibling share |
| --- | --- | --- | --- | --- |
| `load -runs 10 -pay-every 100` | 10/10 | 96.6% of 5,259 | 1.71 s | 0.0020 |
| `load -runs 5 -pay-every 50` | 5/5 | 96.0% of 5,006 | 1.64 s | 0.0016 |
| `load -runs 5 -pools 8` | 5/5 | 97.8% of 965 | 1.43 s | 0.0001 |
| `load -runs 5 -nodes 64 -builders 16 -duration 300000` | 5/5 | 99.5% of 4,853 | 1.65 s | 0.0038 |
| `load -runs 2 -nodes 128 -builders 32 -degree 3 -duration 300000` | 2/2 | 99.5% of 1,938 | 1.58 s | 0.0059 |

### Latency

`load -runs 5 -pay-every 100 -min-latency A -max-latency B`:

| Link delay | Agree | Payments settled | Mean wait | Sibling share |
| --- | --- | --- | --- | --- |
| 10–50 ms | 5/5 | 97.6% | 1.40 s | 0.0003 |
| 20–200 ms (default; 10 runs) | 10/10 | 96.6% | 1.71 s | 0.0020 |
| 200–1000 ms | 5/5 | 89.5% | 3.08 s | 0.088 |
| 1–3 s | 3/5 (2 exact ties) | 64.9% | 6.20 s | 0.237 |

The same shape as on the worked example's series: sibling work grows
quickly once link delays near the 2-second build period. Both runs that
did not agree ended with nodes on two tips of exactly the same weight.
Three more rounds of stated weights did not change that, which is
correct under D11 (finding 8).

### Partitions

| Run | Agree | Heavier side won (as reported) | Carried / lost (as reported) |
| --- | --- | --- | --- |
| `partition -runs 30` | 30/30 | 28/30 | 77 / 914 |
| `partition -runs 20 -split 120000` | 20/20 | 20/20 | 80 / 2,675 |
| `partition -runs 20 -k 1` | 20/20 | 18/20 | 62 / 598 |
| `partition -runs 10 -nodes 32 -builders 8 -split 120000` | 10/10 | 10/10 | 0 / 1,422 |
| `partition -runs 5 -nodes 64 -builders 16 -split 120000` | 5/5 | 5/5 | 0 / 679 |

Both bad-looking columns are the scenario, not the network:

- **Lost.** On seed 3 the rebuild found a layer on 2 of 4 tries
  (`Tries` = 16,384, and one layer at 16 bits takes about 65,536). The
  17 "lost" payments were pending at all 8 nodes of the losing side. With
  the rebuild working until it finds a layer, seeds 1, 3 and 4 carried
  36, 31 and 29 payments and lost none (finding 5).
- **Heavier side.** On seed 3, side 0 read 16,777,216 and side 1 read
  14,221,312 before the heal. After the heal, node 0 weighs side 0's
  tip at 16,777,216 and side 1's at 24,248,320. The difference is 4
  layers that side 0 added to the first entry of pool 1 before it
  switched to a sibling. Side 1's ledger includes that entry, side 0's
  does not, and side 1 never saw those layers until the heal. The node
  selected the heavier ledger, as it must (finding 6).

### Churn

| Run | Agree | Payments settled | Leaves / restarts |
| --- | --- | --- | --- |
| `churn -runs 30` | 30/30 | 94.4% of 5,547 | 565 / 271 |
| `churn -runs 20 -restart 0` | 20/20 | 95.0% | 377 / 0 |
| `churn -runs 20 -restart 1` | 20/20 | 93.8% | 378 / 378 |
| `churn -runs 20 -churn-every 1000 -down 8000` | 20/20 | 83.5% | 838 / 430 |
| `churn -runs 10 -nodes 32 -builders 8 -duration 120000` | 10/10 | 96.4% | 385 / 184 |

A diagnostic copy of the churn scenario (6 seeds) followed every payment
to the end:

| Where the payment ended | Handed to an up node | Handed to a down node that does not build |
| --- | --- | --- |
| settled | 1,041 | 12 |
| pending only at the node it was handed to | 2 | 12 |
| an input spent by another payment (stale view) | 10 | 24 |
| gone (the node restarted with no data) | 3 | 5 |

Of the 53 payments handed to a down node that does not build, 12 (23%)
stayed pending at that node with the network never hearing of them
(finding 4). The same copy checked, after each rejoin or restart, the
links of nodes still down: 33 of 448 were up (finding 9).

### Attacks

`attack -runs 30 -share Q -threshold T`, with a 2 s head start and 60 s
to keep trying. T is in layers at the 16-bit floor (8 layers = 524,288,
the default). Each cell is the share of released payments reversed:

| Threshold | 10% | 20% | 30% | 50% | Mean release |
| --- | --- | --- | --- | --- | --- |
| 4 layers | 0.47 | 0.83 | 0.97 | 1.00 | 2.2 s |
| 8 layers (auto) | 0.37 | 0.77 | 0.97 | 1.00 | 3.1 s |
| 32 layers | 0.23 | 0.53 | 0.80 | 0.93 | 6.9 s |
| 128 layers | 0.13 | 0.43 | 0.63 | 0.97 | 18 s |

- At 64 nodes, 8 layers: 0.25 at 10% and 0.95 at 30%.
- With a 10 s head start, 30% wins 1.00. With only 10 s to keep trying,
  it still wins 0.97, because the threshold is reached in about 3 s.

The trend matches the worked example's table in `docs/simulation.md`:
each fourfold rise in threshold takes about twice as long to reach and
cuts a weak attacker's chances, and against half the work no threshold
here is enough (finding 10).

### Sizing

`sizing -runs 20 -sizes 8,16,32,64` (64 mints, the same total power):

| Pool size | Pools | Settled | Mean wait | Sibling share | Attack won (30%, auto threshold) |
| --- | --- | --- | --- | --- | --- |
| 8 | 8 | 155 | 3.9 s | 0 | 1.00 |
| 16 | 4 | 168 | 2.3 s | 0.005 | 1.00 |
| 32 (the default series') | 2 | 177 | 1.6 s | 0.002 | 0.95 |
| 64 | 1 | 178 | 1.3 s | 0.003 | 0.70 |

With `-pay-every 50` the same order holds: 662, 861, 968 and 1,037
settled, waits of 4.4, 2.6, 1.5 and 1.2 s, and the attacker wins 1.00,
1.00, 1.00 and 0.60. Larger pools defend better and settle faster here,
because the builders' fixed power is spread over fewer pools.

### Real nodes (`poon sim cluster`)

Real time, so a run cannot be repeated exactly. Each run uses a
test-marked copy of the series (RED-141, #429), its own folder, and
`-settle 6m` unless noted:

| Runs | Shape | Agreed at once | Result |
| --- | --- | --- | --- |
| 9 | 6 nodes, defaults (kill every 10 s, 60 s) | 8 | 1 run (2 minute settle, CPU shared with 3 simulations) ended on one tip with three different weights |
| 2 | 12 nodes, 2 pools, kill every 5 s, 90 s | 2 | |
| 2 | 16 nodes, kill every 4 s, down 6 s, 90 s | 1 | 2 nodes stayed one layer (131,072) short for the whole 6 minutes |
| 2 | 6 nodes, kill every 3 s, down 5 s, 120 s | 0 | one node stayed on a lighter ledger, 58 entries behind, for 6 minutes; in the other run 2 nodes were one layer short and agreed after 297 s |
| 3 | 6 nodes, defaults | 3 | |

Conservation held in all 18. Every lagging node selected a valid ledger
it held. In both runs that never agreed, restarting every node from its
folder closed the gap within 20 seconds (n03 below, and n12 and n13).

**Finding 1, traced.** In the 6-node run with kills every 3 s, node n03
ended at height 224 with weight 781,778,944. The other five were at
height 282 with weight 928,579,584. n03's tracking file held six flags
on its one configured peer, all severity 1, "over-budget":

- four for "request";
- two for "stated weights", which is the chase budget (`StartChase`,
  30 chases per 10 minutes).

Six is past `Limits.Priority` (5), so that peer could no longer be a
priority peer. `checkLoop` asks only priority peers, and the chase
budget refused its chases. The flags last an hour (`OverBudget` expiry).
Every node of that run had flagged its peers the same way, with 2 to 9
flags each. No peer did anything wrong: they were catching up after
restarts every 3 seconds.

**Finding 2, traced.** In the 16-node run, n12 and n13 were missing one
layer on the entry 7 below the tip. A live repeat (6 nodes) polled every
node every 15 seconds:

- n00 and n03 were one layer short from 17:58:46 until about 18:03.
- Each had heavier priority peers and an empty chase queue.
- n00's log shows one chase that ended `result=nowhere why="provisional
  work 68157440 does not beat 68157440"`, with equal numbers.

A chase that leads nowhere sets the sender's backoff to 30 s, doubling
up to an hour (`chase.Config.Backoff`), and nothing new was being
stated. That fits a lag of minutes. Restarting every node closed both
gaps within 20 s.

**Finding 3.** `json.Unmarshal` of `{"E":"corroborated"}` into
`chase.Evidence` fails with "cannot unmarshal string into Go struct
field .E of type chase.Evidence". In the live run, `poon chases` failed
with exactly that on the two nodes whose queues held a group.

## Proposals

Fixes, small and with no change to what a node accepts, selects or
sends:

- **ORANGE-054a (finding 3).** Add `Evidence.UnmarshalText`, the inverse
  of `MarshalText`, and a round-trip test of `ChasesReply`.
- **ORANGE-054b (finding 5).** In `Partition`'s rebuild, work on the
  rebuilt entry until it holds a layer (bounded, as the tie rule needs
  one). Or add `2^floor` tries per round.
- **ORANGE-054c (finding 6).** Compute `heavier_side` after the heal,
  from `WeightTo` of both sides' tips at node 0. Keep the pre-heal reads
  as `stated_before` for information.
- **ORANGE-054d (finding 7).** Count claims apart (`claims`,
  `claims_refused`), so `sent` and `refused` are payments only. Note in
  `docs/simulation.md` that its "Settled of sent" column includes the 8
  claims of the worked example.
- **ORANGE-054e (finding 8).** Report `ties` beside `agree`: true when
  every node's tip has the same weight but the tips differ. Or end the
  load scenario with one more layer from one builder, as `poon sim
  cluster` does.
- **ORANGE-054f (finding 9).** In `Rejoin` and `Restart`, leave cut any
  link whose other end is still isolated. This needs a down set in
  `Sim`, which `Churn` already keeps.

Design questions for Grey (node policy only; none changes a consensus
rule, and none can make a heavier ledger unacceptable, but finding 1
delays one by up to an hour):

- **Finding 1, options.**
  - Do not count a chase toward the chase budget, or flag the sender,
    when the chase switched or caught up: a sender proven heavier is not
    abusing the budget.
  - Let `checkLoop` also ask backup peers in a pool where no priority
    peer is connected, or where the node has not moved for several
    checks.
  - Lower `OverBudget`'s expiry, or ask a peer for its weight again
    when its flags drop it out of priority, as a new connection
    effectively does.
- **Finding 2, options.**
  - When a chase ends "does not beat" with equal values, treat it as a
    tie, not a failure: no backoff.
  - Look at whether the provisional-work walk counts a missing layer on
    an entry both sides hold. Red may want to trace this.
  - Cap the chase backoff for priority peers at one check interval.
- **Finding 4 (known since #429).** Rebroadcast pending transactions to
  a peer when its link comes up, at most once per transaction per
  peer.
- **Finding 10.** Make `-threshold auto` a time-based amount, for
  example the expected credit of 60 s of the run's builders. Or say in
  `docs/simulation.md` that "8 layers at the floor" is a few seconds of
  work.

## Limits

- The simulator's network is still a model: flooding, fixed latencies,
  full catch-up on rejoin, no peer ranking, no tracker and no chase. It
  could not find findings 1 and 2. Only `poon sim cluster` could.
- Cluster runs share 4 cores with each other's grinding, and nodes
  restart every 3 to 10 seconds, which is far harsher than a real
  network. The rates of findings 1 and 2 (3 in 18 runs) are rates under
  that stress, not estimates for real use.
- At 12/16 bits, entries and layers are about 256 times cheaper than at
  20/24. Times in virtual seconds are comparable, because tries scale
  with the floor. Real grinding cost is not.
- The attack and sizing numbers depend on `-tries auto`, about one layer
  at the floor per work period across the builders.

## How to reproduce

```
poon sim load      -series default -min-entry-strength 12 -min-layer-strength 16 -runs 30
poon sim partition -series default -min-entry-strength 12 -min-layer-strength 16 -runs 30
poon sim churn     -series default -min-entry-strength 12 -min-layer-strength 16 -runs 30
poon sim attack    -series default -min-entry-strength 12 -min-layer-strength 16 -runs 30 -share 0.1
poon sim cluster   -series default -min-entry-strength 12 -min-layer-strength 16 \
                   -nodes 6 -kill-every 3s -down 5s -for 120s -settle 6m -dir /tmp/c1
```

After a cluster run with `-dir`, each node's `tracking.json` shows the
flags of finding 1. To see a lagging node, start one node at a time
(`poon node -root DIR -policy nNN`) and read `poon pools`. The
diagnostic tests behind the payment and link counts (copies of the
scenarios with counters, not for merging) are kept with the project's
test files.
