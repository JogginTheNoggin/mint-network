# ORANGE-084: step 6 measured at its end; catch-up still about 2.08 s, but 38% of a catch-up's bytes are credit entries sent twice, and each peer works out a stated item's form again

| Field | Value |
| --- | --- |
| Status | P1 and P2 prototyped on this branch; Grey decides |
| Based on | `main` @ `e3798b4` (#714, R54 A), against `64943c1` (main at the end of R27, with ORANGE-083 merged) |
| Area | `pkg/p2p` |
| Effort | two changes prototyped here, two tests, one benchmark, a per-type tally in the catch-up proxy |
| Labels | P1 backlog, P2 backlog; no in-round finding |
| Decided by | Grey |

Credit-series Round 54, Part C: Orange's low-cadence run for the end of
step 6 (wire and P2P). It covers what step 6 added since R27: the chain
answers (D288), type 85 parts, type 90 stated items, the extension asks,
the weigh and chase checks, and the ask pacing.

## Summary

- **C18.2 holds.** A late host catches up on a chain of 1,000 behind
  25 ms each way in 2.09 s at an 8 KiB peer bound (base 2.08 s), and
  1.71 s at the 4 MiB default (base 1.71 s). A first history of 1,000
  and a heavier rival of 1,258 come in as before (0.91 s and 1.23 s).
  No benchmark across ten packages is 25% slower than at the end of R27.
- **Step 6 adds about 10 to 15% to a catch-up's bytes** (920 KB against
  805 KB at 4 MiB; 2.27 MB against 2.09 MB at 8 KiB). Most of it is the
  stated item (type 90, about 11 bytes of stat per item) and the layers
  asks (types 82 and 83, 75 KB, 8%).
- **38% of a catch-up's bytes are credit entries sent twice (P1,
  backlog, prototyped).** A late host that walks a peer's pool entries
  is sent each pool entry's credit entries as a chain (D288), but it
  also asks for each new credit entry's Previous while that chain is
  still on its way. The answer to that ask is the credit's chain back,
  which the walk sends anyway. At 4 MiB, 1,679 of 4,641 frames (354 KB)
  were credit entries the host had already been sent. At an 8 KiB peer
  bound, where the host drops and asks again, it is 74% (1.69 MB of
  2.27 MB). P1 notes such an ask instead of sending it while a pool walk
  is open, and sends it later if the walk does not bring the entry.
  Bytes at 4 MiB fall 38% (566 KB), with 1 to 2% more time (1.74 s
  against 1.72 s). At 8 to 64 KiB it changes nothing: there the walk
  stalls early and the asks are needed.
- **Each peer works out a stated item's form again (P2, backlog,
  prototyped).** A type 90 frame is built in each peer's write loop:
  it decodes the credit entry, hashes it and computes its stat, which
  hashes each transaction again. At 256 transactions that is 232 µs per
  peer per item; with 8 peers, about 1.9 ms of CPU for each credit entry
  relayed. P2 keeps the form for 250 ms, keyed by the frame's body, so
  the peers share one.
- **Nothing else found grows with history.** The regular weigh check,
  the weight asks (TopK), extension serving, and type 85 parts were read
  and measured; each costs what it returns, within its per-round bound.

## Measurements

Machine: 4 vCPU Intel Xeon 2.10 GHz, Go 1.27.4. Times are the median of
three runs unless noted; bytes are exact and repeat run to run.

### Catch-up and fan (`TestOrange079Catchup`, `TestOrange079Fan`, `ORANGE079=1`)

A chain of 1,000 behind a proxy with 25 ms each way. `O79_KIB` is the
late host's peer bound (0 is the 4 MiB default).

| Run | R27 end (`64943c1`) | `main` (`e3798b4`) | P1 + P2 |
| --- | --- | --- | --- |
| Catch-up, 4 MiB | 1.714 s, 804,601 B | 1.720 s, 920,213 B | 1.740 s, 565,887 B |
| Catch-up, 8 KiB (C18.2) | 2.078 s, 2.09 MB | 2.085 s, 2,265,278 B | 2.084 s, 2,265,278 B |
| Catch-up, 32 KiB | 1.974 s, 1.57 MB | 1.973 s, 1.73 MB | 1.973 s, 1.72 MB |
| Catch-up, 64 KiB | 1.972 s, 1.45 MB | 1.972 s, 1,593,789 B | 1.967 s, 1,583,707 B |
| Fan, 3 peers, 4 MiB | | 1.724 s, 930,173 B | 1.741 s, 575,581 B |
| Fan, 3 peers, 8 KiB | 2.083 s, 2.08 MB | 2.093 s, 2.28 MB | 2.092 s |
| Fan, 3 peers, 64 KiB | 1.970 s, 1.44 MB | 1.975 s, 1,603,749 B | 1.979 s, 1,593,667 B |
| Adoption: 1,000, then rival 1,258 (`TestOrange083Adoption`) | 0.89 s, 1.229 s | 0.91 s, 1.226 s | |
| Line of 4 hops, chain of 120 (`TestOrange075LateLine`) | 0.964 s | 0.966 s | |

The 32 KiB catch-up and 8 KiB fan rows in the last column are single runs on P1 alone (before P2 was added).

### What a catch-up sends, by type (4 MiB, `main`)

The proxy now tallies frames by type and counts a credit or pool entry
it has already passed as "sent again".

| Type | Frames | Bytes |
| --- | --- | --- |
| 90 stated item | 3,683 | 832,065 |
| 82 layers ask | 240 | 46,320 |
| 83 layers reply | 240 | 28,320 |
| 18 credit ask | 60 | 9,060 |
| others (hello, batch, weight, follow) | 18 | 4,448 |

Of the type 90 frames, 1,679 (354 KB) were entries sent again; about
1,001 credit entries were needed. On P1 the sent-again count falls to
251 frames (53 KB) and the credit asks to 36. At 8 KiB it stays at 7,439
frames (1.69 MB) on both: the host drops entries over its bound and
must ask for them again.

### What a stated form costs (`BenchmarkOrange084StatedWork`)

Decode, hash and stat of a credit entry, as `statedItem` does once per
peer per written item.

| Transactions | Stated work | `CreditEntryHash` alone |
| --- | --- | --- |
| 1 | 1.46 µs | 0.79 µs |
| 16 | 15.3 µs | 6.9 µs |
| 256 | 232 µs | 102 µs |

### Benchmarks across the board

`scripts/bench-ab.sh 64943c1` over ten packages (`ROUNDS=4`, 200 ms).
None is 25% slower. The highest ratios: `TallyAdd` 1.16,
`From/batches=32/rivals=256` 1.11, `Selected/batches=1024` 1.10,
`InboxDeep/queued=1024/cat=3` 1.09, `New` 1.08. Faster: `ChaseAdd`
0.52 to 0.76, `From/batches=1024/rivals=16` 0.83.

### Read, not slow

- **Regular weigh check** (`creditcheck.go`): walks the held batches'
  tips, at most `ccPerRound` (64) a round. It rebuilds its pool list
  each round (not timed alone; a possible small saving, not entered).
- **Weight asks** (`handleWeightAsk`, `TopK`): walks leaves up to the
  asked count.
- **Extension serving** (`poolhist.After`): costs the branches it
  passes plus what it returns.
- **Type 85 parts** (`joinPart`, `keepPart`, `SplitCreditItem`): all
  parts of an item are encoded up front in the write loop; bounded by
  `MaxFrame` per item, nothing that grows with history.

## Proposals

### P1. While a pool walk is open, note a credit entry's Previous instead of asking for it (backlog, prototyped here)

In `pkg/p2p/creditask.go`, `waitAskFor` takes whether the waiting item
is a credit entry waiting on its Previous. When it is, and the peer has
an open pool-entries ask or extension answer on that range
(`poolWalkLocked`), and the host is not stalled, the ask is noted
(`walkNoted`) and timed like a sent one but not sent. The walk's chain
answer brings the entry; when it comes, it is marked seen like a chain
entry. A noted ask is sent for real:

- when another item waits on it without a walk (a pool entry that
  wants it), unless the chain already sent it;
- when the walk's wait bound resumes chains (`resumeChains`), for the
  noted asks that still have waiters.

`unask` clears it. Node policy; not consensus; no wire change.

Cost: 1 to 2% more time at 4 MiB (an entry waits on the walk rather
than on its own ask), 38% fewer bytes. Backlog: bandwidth, and C18.2
holds without it. Test: `TestALateHostTakesEachCreditEntryOnce` (a chain
of 300, 1 ms each way: on P1 76 of 680 credit-entry frames are sent
again; on `main` 454 of 1,058, so the test fails there).

### P2. Work out a written item's stated form once per message (backlog, prototyped here)

`pkg/p2p/statedcache.go` keeps `statedItem`'s result for 250 ms, keyed
by the message type and body (pointer and length), at most 4,096
entries. Each peer's write loop calls `statedItemOnce`, which returns a
copy with that peer's header. When full it drops expired entries, or
starts over. Speed only; the frame each peer is sent is unchanged.
Test: `TestAStatedFormIsWorkedOutOncePerMessage`.

## Tests

`go vet ./...` is clean, `go test -short ./...` passes, and the full
`go test ./pkg/p2p/` passes on this branch. The two new tests and the
catch-up test (a chain of 300) pass under `-race`.

## Harness

`/mnt/project-files/node-testing/orange-cs-r54/` holds the job scripts,
the proxy patch and every result file. The per-type tally is in
`pkg/p2p/orange075_test.go` (`tallyFrames`, `resetProxyTypes`).
