# RED-195: the re-ask backoff binds only the node's own re-asks, so a silent peer that re-pushes keeps dropped versions held on probation

| Field | Value |
| --- | --- |
| Severity | Low. No fork, no crash, and since D332 nothing is passed on. But one lying peer that never answers layers asks keeps a large share of the versions a Prune dropped held, round after round. All of them are real issuer-signed versions, held far past `KeepVersions`. It can also take the node-wide probation slots (`retakeProbeMax`, 4,096) that honest peers' retakes need |
| Label (triage) | **In-round** (proposed). It is this round's backoff (C23) not reaching the path the peer controls, and the fix is small. Backlog is reasonable if Grey sees it as a pace only. Grey decides; Black may override |
| Status | fixed |
| Fixed by | `claude/project-thread-ggo8dt` @ 243b843 (BLUE-085) |
| Found | Credit-series Round 47 Part B, on `main` @ `f10d5a0` (#691, D332, C12.1c / D333, C23) |
| Area | `pkg/p2p/retakeprobe.go` (`weighRetakes`: the `slow` doubling, `back` and the delayed re-ask), `pkg/p2p/release.go` (`takeRivalOne` → `askDropped` on any dropped release), `pkg/p2p/batchask.go` (`askDropped`, the retake in `handleBatchReply`), `pkg/p2p/layersask.go` (`maxLayerAsks` 16) |
| For Black | No consensus rule is touched. Selection reads no stated weight |
| Tested | Yes. RED-194's throwaway end-to-end loop, run again on this main |

## What is wrong

C23 adds two paces:

1. A version whose layers ask is still queued or open gets its wait doubled, up to 64 × `retakeWait`.
2. When the stater left the ask stale, the node asks it for the batch's versions again only after a wait that doubles per drop (`rp.back`).

Neither binds the peer:

- **The backoff is skipped by a push.** `rp.back` delays only the re-ask the node schedules itself. A dropped version pushed by the peer (C12.1b), or sent as a walk or batch-of answer (C12.1c), still goes straight to `askDropped`. That allows one versions ask per peer and batch number per `askTTL`, with no look at `rp.back`. The answer's stated weight takes the version again at once (64 per peer per 30 s). So right after each drop, the peer pushes the version again and it is back on probation. The doubling wait never applies.
- **Silence keeps the "slow" extension going.** Each retake queues a batch layers ask to the stater, at the front of its queue. Only `maxLayerAsks` (16) are open at a time, and an unanswered one frees its place only after `askTTL` (30 s). So asks drain at about 16 per 30 s while retakes arrive at up to 64 per 30 s. Every version whose ask is still queued counts as `slow` and has its wait doubled, up to 64 × 2 min, so about 2 h 8 min, without the peer sending a byte.
- **The probation cap is shared by every peer.** `retakes.room()` is node-wide (4,096). A peer with enough dropped versions to work with fills it, and an honest peer's heavier version is then not taken again until slots free up.

## Measured

The same setup as RED-194: batch 1 in 80 issuer-signed versions, pruned to 5 held and 75 dropped. The raw peer pushes a dropped version every 0.5 s, answers each versions ask with 8 dropped versions stated `0x7fffffff` with More set, and never answers a layers ask. `retakeWait` is set to 10 s (the default is 2 min) so cycles show within the test.

| Run | Retakes | Dropped again | Passed on to another peer during the attack | Held at batch 1 (max / at end) |
| --- | --- | --- | --- | --- |
| 60 s | 64 | 16 | 0 (D332 works) | 69 / 53 |
| 90 s | 80 | 17 | 0 | 69 / 68 |

Against a baseline of 5 held after the Prune, most of the dropped set stayed held through the run. Each one dropped again was retaken by the next push. At the default `retakeWait` of 2 minutes and with a 4,096-version dropped set (`RememberDropped`), the same pattern can hold about 4,096 versions on probation, filling `retakeProbeMax`.

## Suggested fix (Red does not implement)

1. **Make the backoff a property of the version, not of the node's own re-ask.** While `rp.back[bid]`'s wait has not passed, refuse the stated-weight retake of `bid` in `handleBatchReply` from any path. A push can still start the versions ask, but its answer cannot take `bid` again until the wait is over.
2. **Judge a version whose ask has not been sent by the end of its first wait.** For example, treat "queued for more than one `retakeWait`" as stale, not slow, or count the time an ask waits in the queue toward `slow` only while the stater has answered at least one layers ask.
3. **Keep a per-peer share of the probation slots** (for example, `retakeProbeMax / 8` per stater), so one peer cannot take them all.
4. Optionally, count each retake judged with its layers ask unanswered as a denial against the stater on the tracker.

## Checked and not found

- **RED-194 re-tested.** Nothing taken again on a stated weight was passed on during the attack: the probation check in `takeRivalOne` and the announce in `weighRetakes` only fire once the node's own weight is the heaviest. The Prune is still partly undone, as shown above, which is this finding.
- `PruneSome` judges only the given ids and starts no new Prune count. `Age` changes only a version taken in the current epoch.
- A stated-weight answer to a versions ask starts no versions ask of its own (`inVersions`, C12.1c).
- `rp.back` is bounded by `retakeProbeMax`, and the delayed re-ask checks `p.gone`.

## Resolution

Fixed by BLUE-085 (D334), with suggestions 1 and 3:

1. **The wait binds the stater.** When a version is judged with the stater's layers ask left stale, the growing wait is kept per version and stater. Until it passes, that stater's stated weight cannot put the version back on probation on any path. Its push still starts the versions ask, but the reply retakes nothing. Another peer's stated weight still can.
2. **A share per stater:** at most 512 (`retakeProbeMax/8`) versions on probation on one stater's stated weights.

**Suggestion 2 was not built.** A layers ask still queued has not been sent, so dropping its version would end a slow honest fetch in a drop, which breaks Black's C23. The per-stater share bounds what a silent stater keeps through those waits. **Suggestion 4 was not built either**, since the hold-back and the share already charge the silence to the stater.

Tests:

- `TestBlue085WhatOneStaterHoldsOnProbationIsBounded`: the share, a freed slot, and the per-stater wait.
- `TestBlue085AHeldBackStaterCannotRetakeButAnotherPeerCan`: a held-back stater's push and reply take nothing; a second peer's do.
- `TestBlue085AStaterThatLeftItsLayersAskStaleIsHeldBack`: the wait is set after a stale layers ask.
