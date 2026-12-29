# ORANGE-056: The sandbox measured; -nice misses most threads, the default rate is uncapped, and 64 nodes sometimes fail to start

| Field | Value |
| --- | --- |
| Status | accepted (all five, D232) |
| Based on | `main` @ `e209e8b` (D232, with D231) |
| Area | `pkg/cli` (`poon sim sandbox`, `lowerPriority`, the cluster's port choice), `pkg/p2p` (the reply buffer of a request) |
| Effort | two small fixes prototyped on this branch; three small proposals not built |
| Decided by | Grey |

Source Round 51, Part B. Measures `poon sim sandbox` (D232): its CPU
share under `-rate` and `-nice`, how it scales to 64 nodes, and a node
of one's own joined to it for hours. Then reruns the harsh churn
clusters on `main` to see whether D231's slower re-probe brought back
the lag after churn.

## Summary

**Joining works, and D231 did not bring the lag back.**

- A joined node caught up within a minute and received the `-pay-to`
  payments. Over a 113-minute run beside a default sandbox it was level
  with the sandbox at every one of 114 one-minute samples, used 0.5% of
  a core, and grew from 85 to about 130 MB.
- In 8 harsh cluster runs on `main` (6 nodes, a kill every 3 s for 120 s,
  floors 12/16), every run agreed: 5 within 63 s, the slowest in 122 s.
  That matches the ORANGE-055 prototype (7 of 8 within 61 s, the slowest
  210 s). Chases that yielded on the request pace: 31 in 8 runs, against
  12 with the prototype and 179 in 14 runs before D227.

**Problems found, most important first.** None touches consensus.

1. **`-nice` lowers only one thread.** On Linux a nice value belongs to a
   thread. `setpriority(PRIO_PROCESS, 0, n)` changes only the calling
   thread, and threads created afterwards inherit it only when they are
   cloned from that thread. A 6-node sandbox at `-nice 10` had 7 threads
   at 10 and 10 at 0, the main thread among them. Go runs goroutines on
   any thread, so the sandbox kept nearly normal priority. A 4-thread
   program beside it ran as fast with `-nice 10` as with `-nice 0` (83%
   of its speed alone with 6 nodes, 57% and 54% with 64 nodes).
   Prototyped fix: set every thread in `/proc/self/task`. All 17 threads
   are then at 10, and new ones inherit it. The program then keeps 93%
   of its speed beside 6 nodes and 87% beside 64.
2. **The default `-rate` is 0, uncapped.** Each builder hashes as fast as
   one thread goes. A default 6-node sandbox takes about 0.9 of a core.
   At 16 nodes it takes 2.5 cores, and at 32 or 64 nodes the whole
   4-core machine, since half the nodes build. At `-rate 100000` the
   same 6 nodes take 0.11 of a core and the chain grows about as fast
   (height 41 after 105 s against 37 after 75 s uncapped). Only the
   number of layers falls. Proposed: a default of `-rate 100000`.
3. **Every request clears a 200 KiB reply buffer.** `ask` makes a channel
   of `callBuffer` (1,024) messages of 200 bytes each for every request.
   A weight request has one reply chunk. A node follows all 1,024 pools
   of the default series, and every new connection sweeps them all, so
   in a 64-node profile 19% of the CPU went to `ask`, nearly all of it
   clearing those channels (`makechan`, `memclrNoHeapPointers`). It also
   accounted for 88% of all bytes allocated. Prototyped fix: a weight
   request gets a buffer of 4. At `-rate 100000`, CPU and memory then
   fell as follows:

   | Nodes | CPU before | CPU after | Memory before | Memory after |
   | --- | --- | --- | --- | --- |
   | 64 | 1.55 cores | 1.29 cores | 1,415 MB | 929 MB |
   | 32 | 0.69 cores | 0.63 cores | 666 MB | 485 MB |
   | 16 | 0.32 cores | 0.30 cores | 313 MB | 254 MB |
   | 6 | 0.12 cores | 0.11 cores | 188 MB | 137 MB |

   This is node code, so every node gains, not only the sandbox.
4. **64 nodes sometimes fail to start.** "node N did not start: listen
   tcp 127.0.0.1:P: bind: address already in use", in 9 of 20 starts at
   64 nodes, and in none at 32 or fewer. The sandbox then exits. The
   set-up (`clusterRun`, shared with `poon sim cluster`) picks each
   node's port by listening on port 0 and closing it, then starts the
   nodes one at a time. Ports from port 0 come from the same range
   (32768–60999 here) as the outgoing connections the nodes already
   running make, so a later node's port can be taken in between.
   Failures came mostly from starts right after another large run.
   Proposed, not built: pick the ports below the ephemeral range, or
   retry a node whose port was taken on a new port.
5. **A joined node has one peer.** The printed `join` command gives one
   `-peer`, and the node never found another: it had 1 peer at each of
   the 114 samples. Discovery does not hand out the sandbox nodes'
   127.0.0.1 addresses, as it should not on a real network. With
   `-kill-every`, the joined node is cut off whenever that one node is
   down. Proposed, not built: put three sandbox nodes' addresses in the
   `join` command (`-peer` takes several).

**Proposed:** take the two prototyped fixes (1 and 3), set the default
`-rate` to 100,000 (2), and pick the ports outside the ephemeral range
or retry a taken port (4), and list three peers in the `join` command
(5).

## Measurements

Machine: the cloud container, 4 cores, Go 1.27.4, `poon` built from
`main` @ `e209e8b`. The sandbox runs on its defaults (6 nodes, half
building, the default series' test copy at floors 12/16, a payment
every 2 s) unless a row says otherwise. CPU is the sandbox process's
user and system time over 60 or 90 s, measured 20 s after its nodes are
up, in cores (1.0 is one core busy). Memory is its resident size at the
end of that window.

### CPU and `-rate`

6 nodes, 60 s:

| `-rate` | CPU | Memory | Chain after 75 s |
| --- | --- | --- | --- |
| default (0, uncapped) | 0.90 cores | 202 MB | height 37, 780 layers |
| 0 | 0.92 cores | 168 MB | height 36, 774 layers |
| 1,000,000 | 0.91 cores | 170 MB | height 38, 776 layers |
| 100,000 | 0.11 cores | 199 MB | height 29, 87 layers (height 41 after 105 s) |
| 10,000 | 0.03 cores | 189 MB | height 3, 9 layers, 7 payments refused |

At 1,000,000 a second the cap is above what one thread does here, so it
is the same as uncapped. At 10,000 a layer at the 16-bit floor takes a
builder about 6.5 s, and the sandbox barely builds.

### `-nice`

A 4-thread SHA-256 program ran for 60 s beside the sandbox (all 4 cores
busy). Its rate alone was 28.1 to 28.2 million hashes a second.

| Sandbox | Its CPU | The program's rate | Share of its rate alone |
| --- | --- | --- | --- |
| 6 nodes, `-rate 0`, `-nice 10` (`main`) | 0.67 cores | 23.5 M/s | 83% |
| 6 nodes, `-rate 0`, `-nice 0` | 0.71 cores | 23.4 M/s | 83% |
| 6 nodes, `-rate 0`, `-nice 10`, every thread set | 0.27 cores | 26.3 M/s | 93% |
| 64 nodes, `-nice 10` (`main`) | 1.63 cores | 16.1 M/s | 57% |
| 64 nodes, `-nice 0` | 1.76 cores | 15.1 M/s | 54% |
| 64 nodes, `-nice 10`, every thread set | 0.42 cores | 24.5 M/s | 87% |

Threads and their nice values (`ps -L -o ni`), 6 nodes, `-nice 10`:
on `main`, 10 threads at 0 and 7 at 10; with every thread set, 17 of 17
at 10 after 8 s, and 18 of 18 after 28 s.

With every thread set, a 64-node sandbox gives way as it should: its
chain grew to height 14 in 78 s under the program, against 33 at
`-nice 0`.

### Scaling to 64 nodes

60 s, defaults (`-rate 0`):

| Nodes | Up after | CPU | Memory | Threads |
| --- | --- | --- | --- | --- |
| 6 | 1 s | 0.90 cores | 202 MB | 18 |
| 16 | 3 s | 2.45–2.51 cores | 320–329 MB | 29 |
| 32 | 3 s | 3.56 cores | 586 MB | 35 |
| 64 | 3–5 s | 3.41–3.43 cores | 1,780–1,900 MB | 66–75 |

Memory grows faster than the node count: about 28 to 30 MB a node at 64,
against 20 at 16. Every node keeps state for all 1,024 pools. At 64
nodes the whole machine is busy, and the chain still grows at the
payment rate (height 37 to 38 after 75 s).

A 30 s CPU profile of 64 nodes (uncapped):

| Where | Share of CPU |
| --- | --- |
| Grinding (`layer.GrindWithKeep`, SHA-512) | 68% |
| `ask` (weight sweeps), nearly all `makechan` and clearing | 19% |
| Handling pushed items (`handlePushed`) | 4% |
| GC and the rest | 9% |

Allocations over the same run: 22.5 GB from `ask`, 88% of all bytes.

### The harsh churn clusters on `main` (D231)

`poon sim cluster -series default -min-entry-strength 12
-min-layer-strength 16 -nodes 6 -kill-every 3s -down 5s -for 120s
-settle 8m -seed N`, one at a time.

| Build | Runs | Agreed after (s) |
| --- | --- | --- |
| `main` @ `e209e8b` (D227 + D231) | 8 | 2, 8, 42, 61, 63, 63, 122, 122 |
| ORANGE-055 prototype (Round 49) | 8 | 2, 2, 6, 19, 27, 29, 60, 210 |
| `main` @ `5b9e3b0` (before D227) | 14 | 1 to 82 in 8 runs, 266 to 293 in 3, never in 3 |

Chase results logged: 31 "requests to the sender paced" and 10
"request timed out", with no "does not beat". The agreement times
gather near 60 and 120 s, one weight check apart. Note that the default
series itself changed since Round 49 (D228, threshold addresses only).
That does not touch building or the chase.

### A joined node over hours

A default sandbox (6 nodes, `-pay-to` an address of our own) and a node
set up with the printed `join` command (plus `-listen 127.0.0.1:0 -p2p
127.0.0.1:0`, as the D232 test does, since the machine runs other nodes)
ran for 113 minutes, sampled once a minute. Our cloud machine restarts
when it sits idle, which stopped two longer tries after 6 and 7
minutes, so two hours was the longest run we could keep going. Nothing
else ran during it except one test run of 4 minutes near the start.

| Minutes | Joined height | Sandbox height | Joined CPU (total) | Joined memory | Sandbox memory | Joined disk | Sandbox disk | Balance received |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | 31 | 31 | 0.4 s | 85 MB | 172 MB | 0.1 MB | 0.7 MB | 4.3 × 10⁹ |
| 24 | 531 | 531 | 7.9 s | 95 MB | 272 MB | 1.1 MB | 6.8 MB | 14.7 × 10⁹ |
| 48 | 1,007 | 1,007 | 14.9 s | 108 MB | 375 MB | 2.1 MB | 12.9 MB | 21.1 × 10⁹ |
| 72 | 1,475 | 1,475 | 21.7 s | 119 MB | 505 MB | 3.2 MB | 18.9 MB | 24.3 × 10⁹ |
| 96 | 1,940 | 1,940 | 28.3 s | 127 MB | 571 MB | 6.4 MB | 38.1 MB | 29.4 × 10⁹ |
| 113 | 2,252 | 2,252 | 33.1 s | 128 MB | 540 MB | 7.1 MB | 42.4 MB | 30.8 × 10⁹ |

- **Following.** The joined node's height equalled the sandbox's at all
  114 samples. Over the run the sandbox made 2,411 entries and 71,123
  layers and sent 2,290 payments, none refused.
- **Cost.** The joined node used 0.48% of a core on average, and the
  sandbox 0.90 of a core.
- **Memory.** The joined node grew by about 25 MB an hour. The sandbox
  rose to 470–570 MB in the first hour and then moved up and down
  without a trend.
- **Disk.** The joined node grew by about 3.7 MB an hour. Both folders
  jumped between minutes 72 and 84 (3.2 to 5.8 MB, and 18.9 to 35.1 MB),
  most likely snapshots. We did not check.
- **Peers.** The joined node had 1 peer and 12 open files at every
  sample (finding 5).
- **Payments.** The `-pay-to` payments kept arriving all run.

A two-hour run says nothing about a day. The joined node's memory
growth, at 25 MB an hour, would be about 600 MB a day if it kept that
up. That is worth a longer run on a computer that stays on.

## What changed (prototype on this branch)

- `pkg/cli/priority_linux.go` (new): `lowerPriority` sets every thread
  listed in `/proc/self/task`, falling back to the calling thread.
  `pkg/cli/priority_unix.go` is now for the other Unix systems, where a
  nice value belongs to the process.
- `pkg/p2p/peer.go`: `callBufferFor` gives a weight request a reply
  buffer of `callBufferOne` (4) and everything else `callBuffer` (1,024),
  as before. A peer that sends more chunks than that to a weight request
  is disconnected, as one that outruns `callBuffer` is now. An honest
  reply is one chunk.

`go test ./pkg/p2p ./pkg/cli` passes with both. Tests for Blue to add:
every thread of the sandbox at the nice value asked for (Linux); a
weight request answered with more than 4 chunks disconnects, and one
answered with one does not.

## Consensus impact

None. Scheduling priority, a reply buffer's size, the sandbox's default
hash rate and how test nodes pick ports change nothing about what is
valid, which ledger is heaviest, or what a node accepts or relays.

## Limits

- One 4-core machine, shared by every node of a run. A person's computer
  with more cores gives each node more room.
- The `-nice` test uses a CPU-bound program as the person's own work. A
  GUI is mostly idle and needs the processor in short bursts, where
  priority matters even more.
- The joined-node run is one run of 113 minutes, not several hours:
  our cloud machine restarts when idle.
- Cluster runs use real time and do not repeat exactly; 8 runs a build is
  a small sample.

## How to reproduce

```
poon sim sandbox -nodes N -rate R -nice K -dir DIR
ps -L -o ni -p PID | sort | uniq -c            # nice value of each thread
poon sim cluster -series default -min-entry-strength 12 -min-layer-strength 16 \
  -nodes 6 -kill-every 3s -down 5s -for 120s -settle 8m -seed N -dir DIR
```

The measuring scripts (CPU share, the competing program, the hour-long
sampler) are kept with the project's test files
(`node-testing/orange-r51/`).
