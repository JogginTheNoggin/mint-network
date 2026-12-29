# How to grind (CPU and GPU)

## Summary

Grinding is the hashing that builds entries and adds layers (weight).
Do it once with `poon build` and `poon work`, start a job in the running
node with `poon grind start`, or schedule jobs that run whenever the node
runs. A GPU with an OpenCL driver grinds layers many times faster than a
CPU, and `poon` uses it by itself once the driver is there.

Needs: a running node.

## Contents

- [See your devices and their speed](#see-your-devices-and-their-speed)
- [Grind once](#grind-once)
- [Jobs: grind in the background](#jobs-grind-in-the-background)
- [Targets](#targets)
- [Scheduled jobs (always on)](#scheduled-jobs-always-on)
- [Grinding on a GPU](#grinding-on-a-gpu)
- [Choosing devices and threads](#choosing-devices-and-threads)
- [Keeping more of the layers you find](#keeping-more-of-the-layers-you-find)

## See your devices and their speed

```sh
poon grind devices -o table
poon grind bench -o table
```

`devices` lists the CPU and any GPUs, the hashes each one grinds, and
which device `auto` picks for each hash. A device listed with a note
cannot grind, and the note says why. `bench` measures each device for
each hash for a second; `-series ID` measures only that series' hash,
`-device gpu:0` only that device, `-seconds 5` for longer. Its
`minute_strength` is the strength this machine finds in about a minute.

## Grind once

```sh
poon build -serial 5                            # credit entries and a pool entry from pending transactions
poon work -serial 5 -target HASH -for 30s       # a layer on that pool entry
poon work -serial 5 -for 30s                    # a layer on the pool's selected pool entry
poon work -serial 5 -level credit-entry -for 30s   # a layer on credit 5's newest credit entry
poon build -serial 5 -work 50000000             # then a layer on the pool entry: tries up to 50 million nonces
poon work -level batch -target ID -for 30s      # a batch layer on batch version ID (poon batch list -versions)
```

`-pool K` works instead of `-serial N`. A batch layer names no pool, so
`-level batch` takes neither; it counts toward that batch version's
weight among its rivals, and is passed on to peers. `-for` grinds for that long (up
to 4 minutes); `-tries N` (on `work`) tries that many nonces. The command
keeps the strongest layer it found.

These build and grind on the credit path. A rival claim is on the credit path too (S9-28): add
weight to it with `poon work -level pool-entry -target POOL_ENTRY`, as
its `next` says ([5-how-to-claim-a-credit.md](5-how-to-claim-a-credit.md)).

## Jobs: grind in the background

A job runs inside the node and keeps going after the command returns:

```sh
poon grind start tip -for 2h                    # layers on every followed pool's selected pool entry, for 2 hours
poon grind jobs -o table                        # running and recently ended jobs
poon grind stop 3                               # stop job 3
poon grind stop -all
```

`poon grind run TARGET` does the same but stays in the foreground and
prints each event (found, waiting, progress) until it ends or you press
Ctrl-C.

Job flags: `-series ID`, `-pool K` or `-serial N` (default: every
followed pool), `-device D`, `-threads N`, `-for 30s`, `-hours 22-06`
(only between those local hours); with a hash target, `-level L
-pool-id ID`.

## Targets

| Target | What the job does |
| --- | --- |
| `tip` | layers on each pool's selected tip, all the time |
| `pending` | builds entries from pending transactions as they arrive |
| `HASH -level L -pool-id ID` | layers at level `pool-entry`, `credit-entry` or `transaction` on that hash |

```sh
poon grind start pending                          # get every pending transaction into an entry
```

A `tx:TID` target, or a hash with no `-level`, is refused (RED-226,
D603). No job measures a payment as safe.

The series of the target decides which hash to grind; no command names a
hash.

## Scheduled jobs (always on)

Scheduled jobs live in `node.json` and run whenever the node runs and
their hours allow:

```sh
poon grind schedule add pending
poon grind schedule add tip -hours 22-06          # overnight only
poon grind schedule -o table                      # the list, numbered from 1
poon grind schedule remove 2
poon grind schedule set -device auto -threads 6   # defaults for every job, build and work
```

A running node starts and stops them at once; no reload is needed. Up to
16 jobs.

## Grinding on a GPU

A GPU grinds layers of the built-in series (SHA-512/256) and of SHA-256
series. Entries are always ground on the CPU. You need:

- Linux, macOS or Windows (the FreeBSD build has no GPU grinder);
- your GPU vendor's normal driver, which includes OpenCL. On NVIDIA,
  the standard driver is enough. On Debian or Ubuntu, `clinfo` (package
  `clinfo`) shows whether the system sees OpenCL, and some systems also
  need the package `ocl-icd-libopencl1`.

Nothing else to install or turn on:

```sh
poon grind devices -o table             # the GPU shows sha256 and sha512-256 under HASHES
poon grind bench -device gpu:0          # its speed (use the ID devices shows)
poon grind start tip                    # auto picks the GPU for layers
```

On one test machine, an RTX 2070 SUPER ground about 1.55 billion
SHA-512/256 nonces a second, while the same machine's CPU ground about
13 million.

If the GPU shows a note instead of hashes, the note says why (no OpenCL
library, or no driver lists the card). If the driver fails during a job,
the job carries on on the CPU with the same result. To turn the GPU
grinder off, set `POON_OPENCL=off` in the node's environment.

## Choosing devices and threads

- `-device auto` (the default) picks the fastest device for each hash:
  the GPU for layers it can grind, the CPU for everything else.
- `-device cpu` or `-device gpu:0` forces one.
- `-threads N` sets CPU threads (default: every core but one, so the node
  stays responsive).

Set your defaults once with `poon grind schedule set -device D -threads
N`; any command's own flags win over them.

