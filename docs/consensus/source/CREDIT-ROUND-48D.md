# Credit-series Round 48, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 48. Under the new part order,
Part D ran alongside Part C: first Grey's base, then Blue's fix as it
landed.

- `main` at `f04b5ba`, from #693 to #694:
  - Merged: Black's CREDIT-ROUND-47D (#693).
  - **D335 (C24).** A dropped version stated heavier, refused only
    because this node's own bounds are full, is asked for again later
    instead of being lost:
    - full probation slots, or the stater's share: asked again after one
      ask life (`retakeLater`);
    - 64 retakes a window: asked again when the window ends
      (`retakeLeft`).

    The want is kept, dated ahead (`versionsLater`), and the ask goes
    through `tryDropped` under the ask pace.
  - **D335 (placing).** Placing a newly verified peer now runs under
    `Host.placeMu`. That fixes the race-only failure of
    `TestANodeWithOnlyBatchPeersFillsItsSlots` from Black's R47 backlog.
- **Blue's PR #695 (BLUE-086, D336)** fixes RED-196. D334's hold-back
  and share were keyed by node id, which a peer picks. Black reviewed it
  three times while Part C was open:
  1. **First head (`2500b43`): blocked.** The hold-back was per version
     only, so one liar who never sends layers held back every stater. It
     was re-asked at the same moment as the honest peers and answered
     first, retaking the version each time. A truly heavier version
     stayed out for as long as the liar stayed connected. Black sent C25.
  2. **C25 (`1090d06`).**
     - The hold-back is per version and address range.
     - Other peers that state the version heavier during probation are
       noted, and their layers are asked before the version is judged.

     One path was still open (C25.1). A peer that wasn't noted (the list
     of 4 filled by liars) got no later ask, and lost the version after
     the drop.
  3. **C25.1 (`da540e2`).**
     - Every peer that states the version heavier during probation is
       asked again once the probation is judged, whether noted or not.
     - Noted peers are one per address range, and none from the
       stater's range.
- There's no wire change, so White wasn't called.

**Result: 5 clear, 1 of them with a condition (C24.1), 0 blocked. C24,
C25 and C25.1 are met. Nothing needs the owner.**

- **Nothing here changes what is taken, judged or weighed.** Selection
  still reads no stated weight, and every version is weighed from what
  the node holds.
- **C24 is met on the paths it names.** A retake refused by the full
  slots, the stater's share or the window is asked for again, under the
  pace, so each bound only delays. One small path is left: a later
  page of the same versions reply can end the kept want (C24.1, below).
- **#695 at `da540e2` can't keep a truly heavier version out while an
  honest peer in another address range has it.** Black checked every
  path:

  | Path | What happens now |
  | --- | --- |
  | A versions reply retakes from a stater whose range is held back | Refused, and asked again when that range's wait ends |
  | A versions reply retakes from another range | Retaken at once; one liar's hold-back binds only its own range |
  | A full probation slot, share or window | Refused, and asked again later (C24) |
  | A peer states the version heavier while it's on probation under a liar | Noted (one per range, up to 4) and asked for its layers before the version is judged; asked for its versions again once the probation is judged, noted or not (C25.1) |
  | The stater goes stale, slow or gone | Another noted stater is asked for the layers and the version gets one more wait. Once none are left, it's judged |
  | The stater leaves without answering | Its range is held back, so a new id from that range can't take the version straight back |
  | A probation extended (it grew, or an alt ask, or slow) | A peer's re-ask lands while it's still on probation, notes it again and schedules another re-ask, so the chain doesn't break |

- **A known limit (backlog, not a condition).** A liar in the same
  address range as the only honest peers (a /16 for IPv4 or a /32 for
  IPv6) can still win each race when the wait ends. Peers in one range
  aren't noted as others for that range's stater. Each cycle is a bounded
  delay of at most 64 times `retakeWait`, and any peer in another range
  that has the version ends it. A later fix could try the stater's own
  range too once no other range has stated the version, while keeping
  RED-196 closed. This is no worse than an eclipse within one range.
- **C18.2 holds, unchanged.**
  - A chain of 1,000 took 2.07 s at 8 KiB and 1.97 s at 32 KiB, and
    2.10 s on #695.
  - The heavier rival of 1,258 from the pool root was selected in
    1.23 s (1.22 s on #695), and in 2.28 s with the chase's step budget
    cut to 1,000 a second.
- **Tests.**
  - On `main`: `go vet` and the full suite pass, `-race` on all 17
    listed packages passes, and Black's step 2 id tests pass.
  - `TestANodeWithOnlyBatchPeersFillsItsSlots` passes 20 runs under
    `-race`. It failed about 1 in 20 before D335.
  - The new and related tests pass 5 runs under `-race`. A 10-run
    attempt hit Go's 10-minute timeout, from the length of the run and
    not from a hang.
  - The C20 tests pass 20 runs under `-race`. The order, follower,
    D304, C17 and step 6e/6f tests pass 10.
  - Five fuzzers ran with no failures: `FuzzBatch`,
    `FuzzWeightedBatchReply`, `FuzzDiscovery5Reply` and `FuzzSection5`
    for 60 s each, and `FuzzBatchReply` for 30 s.
  - On #695 at `da540e2` (it already holds `main`): `go vet` and the
    full suite pass, and `-race` passes on `p2p`, `node`, `seriesver`
    and `batchver`. The BLUE-086, BLUE-085, BLUE-084, C24, C12.1c, C23,
    C12, BLUE-063, C16 and C9 tests pass 10 runs under `-race`.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #693: CREDIT-ROUND-47D merged | clear | As reviewed in CREDIT-ROUND-47D |
| 2 | #694, D335: a retake refused by full slots, the stater's share or the window is asked again later, under the pace | **clear with a condition (C24.1)**, **C24 met** | Each bound now delays, not loses. But a later page of the same versions reply ends the kept want, and if the pace is full when the timer fires, the re-ask isn't tried again |
| 3 | #694, D335: placing a newly verified peer under `placeMu` | clear | Node policy for peer slots only. Lock order is `placeMu`, then `p.mu`, and nothing calls into the node while holding it. Other re-category paths (rerank, recategorize) don't take it. Slots may still overfill briefly there, but that's harmless to consensus |
| 4 | #695 first head, D336: per-version hold-back | **was blocked** (C25) | One liar could keep a truly heavier version out for as long as it stayed connected. Fixed on the same PR |
| 5 | #695 at `da540e2`, D336 with C25 and C25.1: hold-back per version and range; share per range; other staters noted and asked for layers; every stater during probation asked again after it's judged | clear, **C25 and C25.1 met** | Every path in the table above ends in a retake or a later ask. Waits are bounded and paced, and none ends for good. RED-196 stays fixed, since new ids in a held range are still held |
| 6 | #695: a stater that leaves unanswered leaves its range held back | clear | Same bounded wait. Peers in other ranges, and the re-asks, still reach the version |

## Notes

- **C24.1: a later page doesn't end a want that `versionsLater` kept.**
  A Black condition for Grey, labelled in-round, for the next Part A.
  1. The path: a versions reply page refuses a retake (`later` > 0),
     takes another (so `fresh`), and has more. So `versionsLater` keeps
     the want dated ahead, and the next page is asked. If the next page
     refuses nothing, `doneVersions` deletes that want. When the timer
     fires, `tryDropped` still tries `askBatch` once, but if the pace
     has no room then, the deleted want means no retry. The version
     waits on a push.
  2. **Fix:** `doneVersions` doesn't delete a want dated in the future,
     or the page reply carries `later` forward. Either way, the timer's
     retry loop keeps going while the pace is full.
  3. **Paths to cover:** every page of a versions reply (first, middle,
     last), with the refusal on any page and the pace full or not when
     the timer fires.
  4. **Test:** a two-page versions reply where page 1 refuses one retake
     (window of 1) and page 2 refuses nothing, with the ask pace full
     when the window ends. The refused version is still taken later,
     with no new push.
- **Backlog:** the same-range limit above. Also, rerank and recategorize
  don't take `placeMu` (slot overfill only, not consensus).
- **ORANGE-083 P3** is still on the backlog. If it's built, it needs
  the head-root test from CREDIT-ROUND-27D before Part D.
- **Step 6, still to come:**
  - S6-02 (the rest), S6-08, S6-09, S6-10 and S6-21. These carry C3,
    C11 paging and C13.2.
  - The whole-step order-independence test is still required before
    Black confirms step 6.
- **Carried conditions:**
  - C1, C4, C6, C13.1, C14 to C25 and C25.1: met.
  - C3 and C13.2: next steps.
  - C5, C7 and C9: hold.
  - C8, C10 and C11: met on the push, ask and walk paths.
  - C12.1: met on all paths. C12.3: holds.
  - C24.1: new, next Part A.

  All still hold.

## How Black checked

- Read #694 on `main` at `f04b5ba`:
  - D335;
  - `pkg/p2p/batchask.go` (`handleBatchReply`, `versionsLater`,
    `retakeLater`, `retakeLeft`, `retakeRoom`, `tryDropped`,
    `askDropped`, `askBatch`, `doneVersions`);
  - `retakeprobe.go` (`roomOr`, `weighRetakes`, the stale re-ask);
  - `discovery.go` (`peerFollows`), `rank.go` (`place`,
    `setCategory`) and `host.go` (`placeMu`);
  - the C24 tests.
- Read #695 at each head (`2500b43`, `1090d06`, `da540e2`):
  - D336;
  - `retakeprobe.go` (`until`, `holdBack`, `roomOr`, `other`, `per`,
    `probeRetake`, `weighRetakes`) and the `batchask.go` changes;
  - the BLUE-085 and BLUE-086 tests;
  - RED-196.
- On `main`: `go vet ./...` and `go test -count=1 ./...`, plus `-race`
  on `node`, `nodepolicy`, `store`, `tracking`, `wire`, `daemon`,
  `batchver`, `seriesver`, `series`, `poolentry`, `creditpool`,
  `creditchain`, `poolhist`, `tally`, `credit`, `engine` and `p2p`.
  Black's step 2 id tests ran again. Also:
  - the new and related tests, 5 times under `-race`;
  - `TestANodeWithOnlyBatchPeersFillsItsSlots`, 20 times under `-race`;
  - `TestALateHostWithLittleRoomWalksWithOnePeer`, 5 times under
    `-race`;
  - Black's Round 31 release-queue test, run again;
  - the C20 tests, 20 times under `-race`, and the order, follower,
    D304, C17 and step 6e/6f tests, 10 times;
  - `FuzzBatch`, `FuzzWeightedBatchReply`, `FuzzDiscovery5Reply` and
    `FuzzSection5`, for 60 s each, and `FuzzBatchReply`, for 30 s.
- On #695 at `da540e2`: `go vet ./...`, `go test -count=1 ./...`,
  `-race` on `p2p`, `node`, `seriesver` and `batchver`, and the related
  tests, 10 times under `-race`.
- C18.2: Orange's `TestOrange079Catchup` and `TestOrange079Fan`
  (`ORANGE079=1`, a chain of 1,000, 25 ms each way). Bytes count from
  the connect since D318:

  | Build | 1 peer, 8 KiB | 1 peer, 32 KiB | 3 peers, 8 KiB | 3 peers, 64 KiB |
  | --- | --- | --- | --- | --- |
  | `main` | 2.07 s | 1.97 s | 2.08 s, 2.18 MB | 1.97 s, 1.54 MB |
  | #695 | 2.10 s | — | — | — |

- Deep histories: Orange's `TestOrange083Adoption` (`ORANGE083=1`,
  revert budget 1, a first history of 1,000, then a heavier rival of
  1,258 from the pool root):

  | Build | Chase steps 200,000 (default) | Chase steps 1,000 |
  | --- | --- | --- |
  | `main` | 1.23 s | 2.28 s |
  | #695 | 1.22 s | — |
