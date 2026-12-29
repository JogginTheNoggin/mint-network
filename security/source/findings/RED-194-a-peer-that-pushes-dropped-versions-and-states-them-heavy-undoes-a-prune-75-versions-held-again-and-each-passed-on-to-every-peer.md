# RED-194: a peer that pushes dropped versions and states them heavy undoes a Prune: 75 versions held again, and each passed on to every peer

| Field | Value |
| --- | --- |
| Severity | Low to medium. No crash and no fork: selection still reads no stated weight. But one peer that lies about weights brings back every version a Prune dropped. The node holds them again, far past `KeepVersions`, and passes each on to all its peers, which is what RED-169's fix stopped. It needs real issuer-signed rival versions to have been dropped, so how much it matters depends on how many rivals a series has |
| Label (triage) | **In-round** (proposed). This round's trigger (D331) is what lets a peer start it: before D331 nothing sent a versions ask, so D330's retake could not be reached. It goes against D330's own assumption that "a later Prune drops the version again". Grey decides; Black may override |
| Status | fixed |
| Fixed by | `claude/project-thread-ggo8dt` @ 3b0604e (BLUE-084) |
| Found | Credit-series Round 46 Part B, on `main` @ `cd85491` (#688, D331 / C12.1b, with D330) |
| Area | `pkg/p2p/release.go` (`takeRivalOne` → `askDropped`), `pkg/p2p/batchask.go` (`handleBatchReply` retake, `retakeRoom`), `pkg/seriesver/seriesver.go` (`Undrop`, `Prune`, `PruneDue`) |
| For Black | No consensus rule is touched. Selection reads no stated weight. This is about holding, passing on and pruning |
| Tested | Yes. A throwaway end-to-end test against a running node |

## What happens

1. The peer pushes a release of a version the node dropped (charged as an entry). D331 then asks that peer for the versions of that batch number.
2. The peer answers with up to 8 dropped versions a page, sets More, and states each one far heavier than the heaviest version held. D330 undrops each one (`Undrop` before `handleRelease`) and takes it again. That is up to 64 per peer every 30 s (`retakeMax`). A retake that came in new means the next page is asked for too.
3. Each version taken again is passed on to every peer, as a new rival.
4. The "later Prune" D330 counts on does not drop them. A Prune spares versions taken since the last Prune (C9.3), and `PruneDue` only turns true after `PruneAfter` (64) more loose versions arrive. So once the peer has brought back the whole dropped set, the node keeps holding all of it. It drops it again only when other rivals push the count past 64, and then the peer can repeat the whole thing.

The peer never needs to send the batch layers it implied. The node asks for them (`wantBatchLayers`), the peer stays silent, and nothing reverses the retake.

## Measured

The node holds batch 1 in 80 issuer-signed versions (the test's `versionsOfOne`). Two Prunes bring it down to 5 held and 75 dropped. A raw peer at credit-items 8 then pushes one dropped version each second. It answers every versions ask with 8 dropped versions, each stated as `0x7fffffff`, with More set, and never answers the layers asks. A second raw peer just watches what the node passes on.

| After | Versions asks | Retakes | Releases passed on to the other peer | Held at batch 1 | Dropped | `PruneDue` |
| --- | --- | --- | --- | --- | --- | --- |
| 70 s | 14 | 72 | 78 | 77 | 3 | — |
| 150 s | 16 | 75 | 78 | **80** | **0** | **false** |

So the whole Prune was undone in about a minute and stayed undone, with every brought-back version sent on to the watching peer. With `RememberDropped` at its default of 4,096, the same peer brings back 64 versions every 30 s, so about 32 minutes for a full dropped set, and several peers go faster. `versions.json` writes per retake were not measured.

## Suggested fix (Red does not implement)

Any of these would close it:

1. **Put a retake on probation.** Keep a version taken again on a stated weight apart, and drop it again (back in `dropped`) if its own weight here has not passed the heaviest held within a window (for example, a few `askTTL` after its layers ask), whether or not a Prune runs.
2. **Don't pass on a version taken again on a stated weight** until the node's own weight confirms it (RED-169's rule: a resent dropped rival is not new).
3. **Undrop only after the release is taken**, and count retakes toward `PruneDue`, so the next Prune is not put off by the retakes themselves.
4. **Charge the stated weight's sender.** Count, per peer, the retakes whose weight never showed up, and stop taking that peer's stated weights after a few, as a denial on the tracker.

A regression test could run the loop above and expect the held count to come back to `KeepVersions` after a window, with no retaken version passed on to other peers.

## Checked and not found

- `versionsWant` allows one ask per peer and batch number. Stale keys are removed, and the asks share the per-peer ask pace and `maxBatchAsks`, so pushes cannot make the node send more asks than the pace allows. The retry timers are one per waiting batch number per peer (bounded by the batch numbers among `RememberDropped`), each firing every `askRetry`.
- Only pushes start the ask (`!requested && !marked`). Answers do not.
- A made-up version cannot be retaken: `Dropped` needs a version this node held, and its release is checked with the issuer's signature.

## Resolution

Fixed by BLUE-084 (D332), with suggestions 1 and 2:

1. **Probation.** A version taken again on a stated weight is weighed `retakeWait` (two minutes) later. If its weight here grew, it gets another wait, so layers still arriving are never cut short. If not, it is aged so the Prune no longer spares it as just taken, and the versions are pruned at once. It stays only if the weight the node holds keeps it, as for any version.
2. **Not passed on** while on probation: not when taken, and not when another peer pushes it. It is passed on once it stays and is the heaviest held of its batch.

C12.1 still holds: the retake itself is unchanged, and a version whose layers come is heavier, so no Prune drops it. One dropped again is taken again on a later stated weight.

Suggestion 3 is covered by the probation's own Prune, which does not wait for `PruneDue`. Suggestion 4 was not built (see D332).

Tests: `TestBlue084AStatedRetakeWithNoWeightIsDroppedAgainAndNotPassedOn` (stated heavy, no layers, a second peer pushes it: dropped again, never passed on), `TestBlue084AStatedRetakeWhoseWeightComesStaysAndIsPassedOn` (layers come: selected, kept and passed on after probation).
