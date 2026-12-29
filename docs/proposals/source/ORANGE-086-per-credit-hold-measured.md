# ORANGE-086: the per-credit pending hold (S8-01) costs little CPU but serializes every transaction behind three locks; check outside them

| Field | Value |
| --- | --- |
| Status | P1 to P4 prototyped on this branch; Grey decides |
| Based on | `main` @ `082e282` (#769, R63 A, D357), against `09b14ce` (#760, the step 8 start) |
| Area | `pkg/engine` (`credittx.go`, `HandleTx`), `pkg/creditpool` (`AtHead`), `pkg/mempool` (`Credits`), `pkg/node` (`HandleTxFrom`) |
| Effort | about 120 lines changed, two tests |
| Labels | P1 to P4 backlog (speed; no behaviour change). Grey may take them early, since the cadence rule called Orange for them |
| Decided by | Grey |

Source Round 63, Part C. Orange was called early: Grey's Part A
benchmark check (D357) found `BenchmarkHandleTxParallel` 1.32x slower in
`pkg/engine` and 1.60x in `pkg/node` without fsync, from S8-01's
per-credit hold. Blue fixes RED-209 in the same code in this Part C.

## Summary

- **The hold costs little CPU but much waiting.** On one core
  `BenchmarkHandleTxParallel` (engine) is 3% slower than at the step 8
  start (about 2 µs a transaction on 70 µs). On four cores it is 1.29x
  (27 µs to 35 µs). The extra time is lock waiting, not work.
- **Where it waits.** Each transaction's hold took `ctMu` (one per engine)
  and, inside it, the credit pools' lock (one per series), which in turn
  took the engine lock (`Follows`); `poolsOf` took the engine lock once
  more. The engine lock went from two takes per transaction to four. In the mutex
  profile `holdCreditTx` was 50% of all lock delay. In the node, all of
  `engine.HandleTx`, hold included, also runs under the node's own lock.
- **With P1 to P4** every `HandleTxParallel` case is under the 1.25 limit
  against the step 8 start (engine 1.11x, node without fsync 1.19x, with
  fsync 1.00x and 1.02x) and 0.87x to 0.99x of `main`. What is left is the
  real extra work of keeping every transaction in two sets until S8-19
  retires the pool-wide pool.
- No answer changes: `TxResult.Credit` gives the same error as before for
  the same head. No consensus rule is touched.

## Measurements

Machine: 4 vCPU Xeon (SHA-NI, AVX-512), Go as in `go.mod`'s toolchain.
`scripts/bench-ab.sh BASE ./pkg/engine ./pkg/node` with
`BENCH=HandleTxParallel ROUNDS=5 BENCHTIME=1s` (median ratio new/old of
binaries run in turn). Profiles from `-cpuprofile`, `-mutexprofile`
(fraction 1) on `pkg/engine`'s benchmark at `-cpu 4`.

| Benchmark | `main` vs step 8 start | prototype vs step 8 start | prototype vs `main` |
| --- | --- | --- | --- |
| engine `HandleTxParallel-4` | 1.29 | 1.11 | 0.88 |
| node `sync=false/peers=1x` | 1.37 | 1.19 | 0.87 |
| node `sync=true/peers=1x` | 1.03 | 1.00 | 0.99 |
| node `sync=true/peers=16x` | 1.08 | 1.02 | 0.91 |

Engine benchmark, ns per transaction (3 runs each, `-cpu 1,4`):

| | 1 core | 4 cores |
| --- | --- | --- |
| step 8 start (`09b14ce`) | 67,000 to 71,000 | 26,400 to 27,400 |
| `main` (`082e282`) | 71,600 to 73,600 | 33,200 to 36,200 |
| prototype, engine side only (P1 to P3) | 70,000 to 71,300 | 30,500 to 34,000 |

Allocations: 47 per transaction at the step 8 start, 70 on `main`, 67
with the prototype (`-benchmem`, 1 core). The root view (P2) drops the
chain, state and two root hashes that `AtHead` made for a pool holding
nothing.

Each step, in the mutex profile (`-cpu 4`, 2 s):

| Step | Biggest lock delay |
| --- | --- |
| `main` | `ctMu` held across `AtHead` (50% of delay; `route`'s engine lock 27%) |
| P1 (check before `ctMu`) | the credit pools' lock in `AtHead`, held while the root view was made and `Follows` took the engine lock (29%) |
| P1 + P2 | the engine lock only (`route`, `Follows`, `handleTx`) |
| P1 + P2 + P3 | the engine lock, two takes in `route` as at the step 8 start, plus `Follows` |

`mempool`, `creditpool` benchmarks against `main` (`ROUNDS=3`): all
within 0.98x to 1.05x (noise).

Not kept: skipping `Follows` in `AtHead` for a pool HandleTx has just
taken (an `AtHeadFollowed`) measured no gain beyond noise, so it is
left out.

## Proposals

### P1: check at the head before `ctMu` (backlog, prototyped)

`holdCreditTx` held `ctMu` while it made the head view and ran the
transaction's checks, so every transaction of every credit waited on
one mutex. The checks depend only on the series, the view and the
transaction, so they now run first (`mempool.Precheck`), and under `ctMu`
only the set's own rules run (`Credits.AddPrechecked`): known, conflict,
depends on pending, then the check's answer, then room. That is the same
order as `Add`, so the same error comes back.

A head may move between the check and `ctMu`. `ctGen` counts head moves
rechecked under `ctMu`: `RecheckCredits` and `afterPoolResults` (even
when nothing is held yet) bump it. If it changed, the check runs again
under `ctMu` as before. If it did not, a later move is rechecked after the
transaction is held, as on `main`. A move that no recheck follows is
stale on `main` too, so nothing is lost. `TestOrange086StaleCheckRunsAgain`
moves credit 1's head to claimed between the check and `ctMu` (a test
hook) and expects a second claim refused as invalid; it fails without
the counter.

### P2: a pool holding nothing gives an empty root view outside the credit pools' lock (backlog, prototyped)

`creditpool.Series.AtHead`, for a pool that holds nothing (D357), made a
credit chain, a state and the credit root (hashed twice) under the
series' lock, and asked `follows` (the engine lock) under it too, all to
give an empty state. It now looks up the pool under the lock, lets it go,
asks `follows`, and calls `fn` with `rootView{}` (nothing claimed,
nothing unspent; the same as the chain's view at its root). A pool that
holds something is read under the lock as before.

### P3: one engine lock fewer per transaction; the tid once (backlog, prototyped)

`HandleTx` already holds the engine lock in `handleTx`; it now reads
there what `poolsOf` would answer (`txHome`) and passes it to the hold
(`creditHomeIn`), and passes the tid it worked out when the batch version
is the same. Same precedence (versions first).

### P4: the node holds per credit after its own lock (backlog, prototyped)

`node.HandleTxFrom` ran `engine.HandleTx` under `n.mu`, hold included.
`engine.HandleTxHoldLater` returns the hold as a function; the node calls
it after letting `n.mu` go and sets `res.Credit` from it. `HandleTx` is
unchanged for every other caller. Order between transactions is safe:
one that spends a pending output never reaches the hold, since the
pool-wide pool refuses it first (`ErrDependsOnPending` there), and head
moves are covered by P1's counter. Until S8-19 nothing reads the answer.

## For Black

- No rule, no answer and no byte form changes. The per-credit set takes
  and refuses exactly what it did at a given head; only where its checks
  run (and under which lock) moves.
- The one new path is a check made before `ctMu`; a head move rechecked in
  between makes it run again (P1, with its test). This keeps G17.4 and
  C12.3: nothing is refused that was taken before.

## Overlap with RED-209 (Blue, same Part C)

RED-209's fix removes per-credit items when the pool-wide pool drops
them and adds an age bound; it touches `credittx.go` and
`mempool/credits.go` too. P1 changes `holdCreditTx` and splits
`Credits.add` into `addWith`; the merge is mechanical. Any new removal
path need not bump `ctGen` (a removal never makes a stale check wrong:
the set's rules run under `ctMu`). RED-209's third suggestion (check room
before the full check) fits in `addWith` after the merge.

## Tests

- `TestOrange086StaleCheckRunsAgain` (new): a head move between the check
  and `ctMu` makes the check run again.
- `TestOrange086ParallelHoldMatchesSerial` (new): 512 claims held from 8
  goroutines, all held once, each rival refused as a conflict (`-race`).
- `go vet ./...`, `go test -short ./...`, `-race` on `pkg/engine`,
  `pkg/node`, `pkg/mempool`, `pkg/creditpool` pass.

## Harness

`/mnt/project-files/node-testing/orange-cs-r63/`: `ab-*.txt` (bench-ab
outputs), `abc*-engine-*.txt` (three-way runs), profiles' commands in
this note.

Part log
round/part: R63 C
color: Orange
started / finished (UTC): 2026-11-28 01:09 / 01:40
waited (min): 0
base: origin/main 082e282
items: closed 0, opened 4 (ORANGE-086 P1 to P4)
labels: backlog 4
rework: none
context: read ~40 KB, 0 compactions, fresh thread no
friction: none
