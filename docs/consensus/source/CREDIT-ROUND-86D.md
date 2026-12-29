# Clean-up Round 86, Part D: consensus review (Black)

## Summary

This review covers Source Round 86 of the clean-up milestone. There was
no Part C: Red found nothing on `main` at `a1aec54`. White reviews this
round in parallel (the D588 bytes and CU-15's compatibility rows).

- `main` at `a1aec54`, from the lead's lanes:
  - **#1012 (ci lane, D587, D588):** S804's bound relative in CPU time,
    and C48 term 4: the four-field pong and peer-list forms removed.
  - **#1013 (code lane, D582 to D586):** CU-15, White's W-62 to W-66 and
    W-72.
  - **#1011, #1014:** backlog and records.

**Result: 5 clear, 0 blocked. C48 is met in full. Nothing in this round
changes what is valid, weighed or selected, and no node policy here can
make a heavier ledger unacceptable. Nothing needs the owner.**

- **D588 removes readers no kept peer can reach.** A pong and a peer list
  are direct replies, and every kept peer lists `discovery5` at the
  floor, so both sides already used the five-field form. The node's
  bytes are the same. Follow replies (relayed and broadcast stay
  four-field) and the hello frame keep their four-field forms.
- **CU-15 is node settings and files.** The grind jobs, the build
  section's size and the `rivals` rule decide what this node grinds and
  how it orders its own builds. None of them decides what the node takes
  from a peer or which history it selects.

## C48 term 4 and D588 (#1012): met, clear

| Question | Round 86 |
| --- | --- |
| Is any kept peer's message read differently? | No. `handlePing`, `ping`, `handlePeerList` and `askPeerList` used `true` since D574 (R85 D). D588 drops the `five` parameter of `PongReply` and `PeerListChunk` and keeps the five-field path. A pre-#1006 build at the floors also had `disc5` true on every kept link, so it too wrote and read the five-field form |
| What four-field forms stay? | `FollowReply.EncodeFor(false)` and its readers, for relayed and broadcast follow replies (D574, White R85 D); `Message.EncodeFor(false)`, `Decode`, `WriteFrame`, `ReadFrame` for the hello frame, written before features are known. Both are live and correctly kept |
| Wire or byte form? | The node's bytes are unchanged (the PR checks the hex against `main`; White confirms in R86 D). No vector file changed |
| Tests | Tests and fuzz seeds moved to the five-field form; none removed |

Discovery replies carry addresses and scope lists, not ledger items, so
this could never touch selection. With term 4, **C48 is met in full**.

## D587 (#1012): clear

Tests only. O12.1's check stays (fast and linear over 10,000 portions),
now relative to 1,250 portions in the same run and read in process CPU
time. Production code unchanged.

## CU-15, D582 to D586 (#1013): clear

| Decision | What it touches | Consensus |
| --- | --- | --- |
| D582 (W-62) | A bundle with an unknown key is refused, naming the key | Node settings file. A refused bundle changes nothing on the node |
| D583 (W-63) | Test: every bound round-trips at its floor and ceiling | Test only. Floors and ceilings are kept through export and import, as the owner's settable-limits rule asks |
| D584 (W-64, W-72) | A grind job with an unknown key or level is refused alone and kept byte for byte | What this node grinds. A layer a node grinds is taken by others with the full checks, whoever ground it; not grinding is a lack of work, never a fork |
| D585 (W-65) | A build section over 64 KiB is refused where it is written; a hand-edited one still loads with a warning | Which pools this node builds (S8-03). The node never refuses to start (RED-217's lesson); what peers build is not limited |
| D586 (W-66) | An unknown well-formed `rivals` rule loads as `transactions`, logged and named by `poon doctor` | Building order only (Black R66 D): `BuildPoolEntryBy` ranks this node's own rival candidates by `b.Rule()`. Selection weighs histories by layers whatever rule built them (`poolhist`), and a peer's pool entry is taken with the full checks whatever rule it used |

Each one fails safe for the node's own work and keeps the rest running.
None reads or limits a peer's ledger, so none can make a heavier history
unacceptable or unreachable.

## #1011, #1014: clear

Backlog rows (the RED-220 row, W-72, W-62 to W-66 confirmed) and records.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #1012, D588 (C48 term 4) | clear; **C48 met** | Readers no kept peer reaches; bytes unchanged |
| 2 | #1012, D587 | clear | Tests only |
| 3 | #1013, D582, D583 | clear | Settings file; test |
| 4 | #1013, D584 to D586 | clear | Own grinding and building only |
| 5 | #1011, #1014 | clear | Records |

## Notes

- **For Grey:** C48 is met; CU-11 is done from Black's side. CU-16 still
  waits on GitHub Actions starting again (account limit).
- **Open conditions:** none. Holds C5, C7, C9, C12.3 carry.
- **Next ids:** C49.

## How Black checked

All on `main` at `a1aec54`, with `scripts/checks.sh` (every step, the
long one included) in a fresh worktree on a 4-core container, started
without `nohup`.

- **Code read:** the #1012 diff of `pkg/wire/discovery.go` and its
  callers in `pkg/p2p/discovery.go`; the #1013 diff of
  `pkg/nodepolicy` (`buildset.go`, `grindjob.go`, `bundle.go`),
  `pkg/grind/jobs.go`, `pkg/node/node.go`, and `BuildPoolEntry`'s use of
  `b.Rule()` in `pkg/node/builder.go`.
- `gofmt`, `go vet ./...`, `go build ./...` and both cross-builds pass.
- `go test -race -count=1 -timeout 20m ./...` passes in 544 s
  (`pkg/p2p` 457 s, `pkg/sim` 333 s, `pkg/cli` 174 s, `pkg/nodepolicy`
  30 s, `pkg/wire` 2 s).
- The GUI step passes (14 s), including `TestHangupStopsCleanly`, as
  expected without `nohup` (R85 D's correction).
- **The long step** passes in 1,135 s: the heavier history set 28 s;
  `C43_BARE=100000` 970 s (back to R84 D's time, so R85 D's 1,210 s was
  the container); `S924_ALL=1`, the whole matrix, 131 s.
- The demo and the fuzz step pass (the wire fuzzers on their moved
  five-field seeds).
- **CI:** GitHub Actions still starts no job (account limit).
