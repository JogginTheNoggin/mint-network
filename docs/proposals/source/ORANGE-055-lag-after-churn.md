# ORANGE-055: Why real nodes lag minutes after heavy churn, and three node-policy fixes

| Field | Value |
| --- | --- |
| Status | accepted: built as D227, with tests |
| Based on | `main` @ `5b9e3b0` (D225) |
| Area | `pkg/p2p` (weight check, sweeps, chase, learned pace) |
| Effort | three small changes, prototyped on this branch (`checkPools`, `checkWeights`, the wider shared top-up, `paceReprobe`) |
| Decided by | Grey |

Source Round 49, Part B. Reruns of the ORANGE-054 runs on `main` with
D225, and a trace of the slow agreement Grey saw after heavy churn (a
6-node cluster with 40 kills took 288 s to agree).

## Summary

**The simulator fixes all work.** Claims are counted apart, no payment
is reported lost in a partition, the heavier side is right in 30 of 30
runs, every run with 1 to 3 second links agrees, and `-threshold auto`
is now about 15 s of work instead of 3 s.

**The node fixes work where they apply, but the lag is still there.** In
14 harsh cluster runs on `main` (6 nodes, a kill every 3 s for 120 s,
default series rules at floors 12/16), 8 agreed within 82 s, 3 took 266
to 293 s, and 3 had not agreed after 8 minutes. Every lagging node held a
valid ledger. Traced, there are three causes. None is a consensus
problem: each only delays when a node learns of work.

1. **The weight check asks about every pool of the series.** The default
   series has 1,024 pools, and a node follows all of them. A sweep goes
   at half the request pace (240 a minute), so one round of the check
   takes about 4.5 minutes. A new round to a peer is not started while
   the last one runs, so the check every minute becomes one every 4 to 5
   minutes. The same flag is held by the whole sweep each new connection
   starts, so after the cluster restarts its nodes, no check runs for
   minutes. This is where the 266 to 293 s come from: a traced node got a
   peer's weight for the busy pool at 00:27:47 and next at 00:32:41.
2. **A chase can end "does not beat" when the sender really is heavier on
   shared entries.** D225 tops up the shared entries only when the two
   branches tie exactly. In the runs they rarely tie: the sender's branch
   after the common entry is lighter than this node's, but it holds more
   layers on the entries both hold. Neither side ever learns the other's
   part. 25 such chases ended Nowhere in the 14 runs, and in one run 4
   nodes stayed on a lighter tip for 8 minutes.
3. **A request pace learned during churn holds for 30 minutes.** A peer
   that is restarting or busy drops requests, and the node learns a pace
   from that (D133). Once a second drop confirms it, the pace holds for
   `paceLearn` (30) windows, even when the peer answers everything
   afterwards. A traced node held a pace of 6 requests a minute towards a
   peer whose budget is 600, and its chase yielded "requests to the
   sender paced" every 5 s for the whole settle. 179 such yields in the
   14 runs.

**Proposed (node policy only; no change to what a node accepts, selects
or relays):**

- **ORANGE-055a.** Each round of the weight check asks about the pools
  where this node holds work, and the next 64 pools that hold none, in
  rotation. A new connection still sweeps every pool.
- **ORANGE-055b.** The weight check sweeps under its own flag, so a whole
  sweep for a new connection does not hold it back.
- **ORANGE-055c.** When a chase's sender stated more than this node holds
  but its branch does not beat this node's, top up the layers on the
  shared entries from the sender, as D225 does for a tie. If that brings
  nothing, the chase still ends Nowhere with the usual backoff.
- **ORANGE-055d.** A held learned pace probes up again once the peer has
  answered for 2 windows (`paceReprobe`), instead of holding for 30.

With a, b and c, all 8 harsh runs agreed, 5 within 67 s, and the slowest
in 245 s. With d added, all 8 agreed, 7 within 61 s, and the slowest
in 210 s. Chases that yielded on the pace fell from 179 in 14 runs to 12
in 8.

## Measurements

Machine: the cloud container, 4 cores, Go 1.27.3. Every run uses
`-series default -min-entry-strength 12 -min-layer-strength 16`. Cluster
runs run one at a time (no other load), each with
`-nodes 6 -kill-every 3s -down 5s -for 120s -settle 8m`, and a poller
that read every node's pool 0 and chase queue every 5 s. Cluster runs use
real time, so a seed does not repeat a run exactly.

### The simulated runs on `main` (ORANGE-054 reruns)

| Run | Agree | Payments settled | Other |
| --- | --- | --- | --- |
| `load -runs 10` | 10/10 | 1,798 / 1,853 (97.0%), claims 64 apart | wait 1.70 s |
| `load -runs 5 -min-latency 1000 -max-latency 3000` | 5/5 (was 3/5) | 572 / 729 (78.5%) | no ties |
| `partition -runs 20` | 20/20 | carried 660, lost 0 (was 914 in 30) | heavier side won 20/20 |
| `partition -runs 10 -split 120000` | 10/10 | carried 1,366, lost 0 | heavier side won 10/10 |
| `churn -runs 20` | 20/20 | 3,448 / 3,715 (92.8%) | 379 leaves, 172 restarts |
| `churn -runs 10 -churn-every 1000 -down 8000` | 10/10 | 1,257 / 1,801 (69.8%) | 423 leaves, 204 restarts |
| `attack -runs 20 -share 0.1` | | 0.20 reversed (was 0.37) | auto threshold 7,864,320, released after 16.4 s |
| `attack -runs 20 -share 0.3` | | 0.65 reversed (was 0.97) | |

Findings 5 to 10 of ORANGE-054 are fixed as D225 says. Heavy churn
settles less than ORANGE-054 measured (69.8% against 83.5%). The likely
reason is finding 9's fix: a rejoining node no longer gets links to
neighbours that are still down, so a down node's payments wait longer.
We did not trace this further.

### Harsh cluster runs: `main`, then the prototypes

Seconds from the start of settling until every node selected the same
ledger (the cluster's `agree_after_s`); "no" means not within 8 minutes.
Four of the `main` runs used a build of `main` with extra log lines only
(the pace state, the weight check), marked *.

| Build | Runs | Agreed after (s) | Within 82 s | 266 s or more |
| --- | --- | --- | --- | --- |
| `main` | 14 | 1, 1*, 2, 6, 21, 31*, 55*, 82*, 266, 293, 293*, no, no*, no* | 8 | 6 (3 never) |
| a + c | 3 | 2, 296, 300 | 1 | 2 |
| a + b + c | 8 | 2, 5, 26, 43, 67, 123, 240, 245 | 5 | 0 |
| a + b + c + d | 8 | 2, 2, 6, 19, 27, 29, 60, 210 | 7 | 0 |

Chase results logged over those runs:

| Build | Runs | "requests to the sender paced" | "does not beat" | "request timed out" |
| --- | --- | --- | --- | --- |
| `main` | 14 | 179 | 25 (none an exact tie) | 23 |
| a + b + c | 8 | 61 | 2 | 15 |
| a + b + c + d | 8 | 12 | 3 | 8 |

Every node in every run flagged its peers "over budget": 20 to 39 flags a
run, mostly "request", on `main` and on the prototypes alike. They come
from nodes catching up after a restart every 3 s. We did not change that.

The one slow run with d (210 s): node n05 stayed 8 entries behind from
the end of the run until 241 s into the settle, its chase yielding on a
learned pace 12 times, then caught up in steps a minute apart. A pace
learned low still takes 2 windows to start rising and a few more to
double back up. A shorter `paceReprobe`, or starting the probe from a
quarter of `RequestPace` rather than the held pace, would shorten that.
We did not try either.

### Cause 1, traced

In a `main` run with the extra log lines (seed 9, agreed after 293 s),
each node received 7,000 to 10,300 weight replies in about 7 minutes, all
but 20 to 33 of them for pools where both sides held nothing. Every
check logged its peers' sweep as still running. Node n03 received peer
1d866f80's stated weight for pool 0 at 00:27:47, and the next at
00:32:41, when it was heavier, and agreed then. 1,024 pools at 240 a
minute is 4.3 minutes, plus the waits for room.

Prototype a alone did not help (2 of 3 runs near 300 s): after the
cluster restarts every node, each new connection's sweep of all 1,024
pools held the flag, and the check was skipped for those 4 to 5 minutes.
With b the check runs every minute, and the lagging nodes of the slow
runs catch up in steps one minute apart.

### Cause 2, traced

In a `main` run that did not agree (seed 7 with extra log lines), 4 nodes
held tip `0009108c` at weight 1,298,071,552 (338 entries) and 2 held tip
`0001498b` at 1,299,709,952 (334 entries) for the whole settle. A
lighter node's chase of a heavier one ended `provisional work 9502720
does not beat 12779520`, every 2 to 4 minutes. The lighter node's branch
after the common entry is heavier by 3.3 million, yet the sender's
whole ledger is heavier by 1.6 million, so the sender holds about 4.9
million more on the entries both hold. Once the lighter node takes those
layers, its own ledger is the heavier, about 1,303 million, and the
other two switch to it when they next check. Taking layers on entries
it already holds changes nothing about what is valid. It only gives the
node information it lacked.

### Cause 3, traced

In the same run, node n02's chase logged, every 5 s from 00:06:28 to the
end, `requests to the sender paced` with the learned pace
`limit=6 known=6 probing=false until=00:36:28` and 9 requests counted in
the window. The peer answered all of them (`misses=0`, last reply 00:13:28).
The pace was learned during the run's kills and held for 30 windows. The
weight sweep and the check took the 6 requests a minute, so the chase got
almost none.

## What changed (prototype on this branch)

- `pkg/p2p/host.go`: `checkPools` (the pools of one round: those with
  work, then `checkIdle` = 64 idle pools in rotation, `Host.checkRot`);
  `checkLoop` uses it and `checkWeights`.
- `pkg/p2p/sweep.go`, `pkg/p2p/peer.go`: `sweepWith` takes the flag;
  `checkWeights` uses the new `peer.checking`; `sweepWeights` keeps
  `peer.sweeping`.
- `pkg/p2p/chase.go`: step 4 calls `topUpShared` for any Nowhere from
  `checkWork` while the sender's stated weight is still above this
  node's. `topUpShared` takes the `checkWork` result and returns it when
  a non-tie brings nothing, so the sender's backoff is as before.
- `pkg/p2p/pace.go`: `answered` restarts the probe of a held pace after
  `paceReprobe` (2) windows with the peer answering.

The prototype has no new tests yet. The whole `pkg/p2p`, `pkg/chase`
and `pkg/tracking` test suites pass with it. Blue should add tests:
a series of many pools with one busy pool checked every round; a check
not skipped while a connect sweep runs; a non-tie "does not beat" that
tops up shared layers and switches the sender afterwards; a held pace
that rises again.

## Consensus impact

None. These change whom a node asks and when, how fast it asks, and
which layers it fetches on entries it already holds. What is valid,
which ledger is heaviest, and what a node accepts or relays are
unchanged. Nothing here can make a heavier ledger unacceptable; all
three causes delayed one, and the fixes shorten that delay.

For Red: d lets a node re-probe a peer that really has a low budget every
2 windows. The probe steps back as soon as drops come again (RED-034's
rule), and the peer flags at most once a window, so we expect no more
flags than today. That is worth an attack look. c fetches layers from a
sender that stated a heavier weight. It is bounded by the stated weight,
as `topUpLayers` already is for a tie.

## Limits

- 6 nodes, a kill every 3 s, all on 4 shared cores: far harsher than a
  real network. The rates are rates under that stress.
- Cluster runs are not repeatable, and 8 runs a build is a small sample.
  The `main` and prototype results differ clearly in the slow tail (6 of
  14 against 0 of 8 at 266 s or more), but the exact medians do not mean
  much.
- We did not measure the effect on a real series of many busy pools.
  There every busy pool is still asked every round, as today.

## How to reproduce

```
poon sim cluster -series default -min-entry-strength 12 -min-layer-strength 16 \
  -nodes 6 -kill-every 3s -down 5s -for 120s -settle 8m -seed N -dir DIR
```

To watch a run, poll each node with `poon pools -dir DIR/policies/nNN
-pool 0` and `poon chases -dir DIR/policies/nNN`. The polling and run
scripts and the log patch are kept with the project's test files
(`node-testing/orange-r49/`).
