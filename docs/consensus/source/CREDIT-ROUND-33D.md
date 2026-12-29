# Credit-series Round 33, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 33 as it stands for Part D:

- `main` at `ca043bc`, from #644 and #645:
  - Black's CREDIT-ROUND-32D merged.
  - D307 finishes S6-01. This build now states `scope5`. On a link
    where both peers state it, each header section starts with a form
    byte (4 or 5). A release carries the five-field section of its own
    batch. Old peers get the same bytes as before.
  - D308 is S6-24. When one peer delivers a batch, items that other
    peers left waiting on it are taken in again at once. Before, they
    waited until their senders sent them again.
- Red found nothing, so it opened no PR. It fuzzed `DecodeFor` for 2
  million runs. Its note: `relay` and `routeReply` forward `Batch`
  unchanged on messages other than releases. Part C didn't run.
- White hasn't joined yet. Its review of the wire items is still owed
  (see the Notes).

**Result: 5 clear, 0 with a condition, 0 blocked. Nothing needs the
owner.**

- **Nothing here changes what is taken, judged or weighed.**
  - D307 changes how a header is written on the wire. It also refuses
    one new kind of malformed message: a release sent under a batch
    that isn't its own.
  - D308 changes when waiting items are taken in again. They go through
    the same `retake` and the same checks.
- **Old peers see nothing new.** Black checked this in the code and
  the tests:
  - `peer.scope5` is set only when both hellos state `scope5`, and it's
    fixed before the read and write loops start.
  - Hellos still use the plain frame (`WriteFrame`, `ReadFrame`), so
    the form byte never meets a peer that hasn't stated the feature.
  - Without `scope5`, `EncodeFor` writes exactly what `Encode` wrote,
    and `DecodeFor` reads exactly what `Decode` read.
- **Black's four points from Round 32 are met:**
  1. **Only a known batch.** `releaseMsg` sets the batch to
     `r.Batch.ID(s.Hash())`, worked out from the release itself. A
     series this host doesn't hold leaves it unset, and the release
     goes in the four-field form. A zero batch can't be sent, and one
     received is malformed.
  2. **`To4` widening.** A peer without `scope5` gets the series
     section, which is what every peer got before. Nothing is dropped.
  3. **Bytes.** Each scope has one byte form. Form 5 is used only at
     depth 3 or more, and unset fields are zero. `DecodeFor` refuses a
     form 5 section below depth 3, or with a zero batch.
  4. **Done test.** `TestScope5PeersGetBatchSections` gives a peer that
     states `scope5` the five-field form and an old peer the four-field
     form. Matching stays at the series level, so no peer that follows
     the series misses a message.
- **The new refusal can't split nodes.** It refuses the message, not
  the release.
  - `inBatch` runs before any signature check and before anything is
    cached, so a correct copy of the same release from any peer is
    taken as before.
  - An honest peer always sends the release's own batch, so only a
    peer that lies gets the malformed charge.
  - A release this node already holds is still dropped without hashing
    (D165), even if its batch is wrong. If it's withheld and passed on
    as pushed, `Announce` rebuilds the header with the right batch, so
    the wrong batch is never passed on.
- **D308 is reach, not acceptance.** `takeKnownBatchWaits` takes only
  items that already wait under a peer's batch-of asks, so the existing
  wait bounds (`maxWaiting`, ORANGE-073) cover it.
  - `HoldsPoolID` is a lookup in the held versions or the pool index.
  - An item whose pool still isn't indexed keeps waiting (C8).
  - An invalid item is still an offence, charged to the peer that sent
    it.
- **Red's note is harmless today, but it has a rule for later.**
  - `Batch` is read in only one place, `handleRelease`. There it is
    checked against the release body.
  - On other messages a forwarded `Batch` changes only how the header
    is written to `scope5` peers. Routing uses the four-field `Section`,
    which is the same as before.
  - **For later:** any new check that reads `Batch` on another message
    type must first check it against the body, as `inBatch` does, or
    the forwarder must clear it.
- **C18.2 holds, and there is still no depth limit, measured.**
  - A chain of 1,000 took about 2 to 2.1 s, at every wait size and peer
    count tried. With 3 peers at 8 KiB, the traffic went from 2.08 MB
    to 2.09 MB, about one batch id per release per `scope5` link.
  - A heavier rival of 1,258 from the pool root was selected in 1.23 s,
    and in 2.27 s with the chase's step budget cut to 1,000 a second.
- **Tests.**
  - `go vet` and the full suite pass on `main`.
  - With `-race`, all 17 listed packages pass.
  - Black's step 2 id tests pass.
  - The new tests pass 10 runs under `-race`: `TestScope5*` and
    `TestWaitingItemOfAnUnseenBatchIsNotForwarded`.
  - The C20 tests pass 20 runs under `-race`. The D304, C17 and step
    6e/6f tests pass 10.
  - `FuzzScope5Header` and `FuzzSection5` ran 60 s each, with no
    failures.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #644: CREDIT-ROUND-32D merged | clear | Docs |
| 2 | #645, D307: `scope5` stated; on a link where both peers state it, a form byte before each header section and `Header.Batch` (`EncodeFor`, `DecodeFor`, `WriteFrameFor`, `ReadFrameFor`) | clear | The header's form only. Hellos and every link without `scope5` keep the same bytes. `DecodeFor` fills `Section` with the four-field form, so routing and every check read what they read before. One byte form for each scope. Fuzzed |
| 3 | #645, D307: a release carries its own batch id; a release sent under another batch is malformed | clear | The id is worked out from the release, never guessed. The refusal is of the message, before any check or cache, so a correct copy is taken from any peer. A held release is still dropped without hashing (D165) |
| 4 | #645, D308: S6-24, items other peers left waiting on a batch are taken in again once one peer delivers it (`retakeOthers`, `takeKnownBatchWaits`, `HoldsPoolID`) | clear | Same `retake` and checks. Only items already waiting, so the wait bounds still apply. An invalid item is still an offence. Ends a wait that lasted until the item was sent again (C8) |
| 5 | #645: the step 6 list marks S6-01 and S6-24 done | clear | As reviewed above. White's review of S6-01 is still owed before Black confirms step 6 (see the Notes) |

## Notes

- **White's review of S6-01 is still owed.** The rule for wire items
  says White joins that Part D, and White hasn't joined yet. Black
  clears D307 on consensus grounds only. Black won't confirm step 6
  until White has reviewed S6-01 (compatibility and the wire form).
  If White asks for changes, they come back through Part D.
- **For any later use of `Header.Batch`** (Red's note): check it
  against the body before relying on it, or clear it when forwarding.
- **ORANGE-083 P3** is still on the backlog. If it's built, it needs
  the head-root test from CREDIT-ROUND-27D before Part D.
- **Step 6, still to come:**
  - S6-06, S6-10, S6-11 and S6-21. These carry C3, C11 paging, C12.1,
    C12.3 and C13.2.
  - The whole-step order-independence test is still required before
    Black confirms step 6.
- **Carried conditions:**
  - C1, C4, C6, C13.1 and C14 to C20: met.
  - C3 and C13.2: next steps.
  - C5, C7 and C9: hold.
  - C8, C10 and C11: met on the push, ask and walk paths.
  - C12.1 and C12.3: with stated weights.

  All still hold.

## How Black checked

- Read #645 on `main` at `ca043bc`:
  - D307, `pkg/wire/wire.go` (`Header.Batch`, `Scope5`, `EncodeFor`,
    `DecodeFor`, the frame functions), `pkg/wire/scope5.go` and
    `pkg/wire/hello.go`;
  - `pkg/p2p/peer.go` (`scope5`, the handshake and both loops), and
    every place a frame is read or written;
  - `pkg/p2p/release.go` (`releaseMsg`, `answerMsg`, `handleRelease`'s
    `inBatch`), and every place `Batch` is set or read;
  - D308, `pkg/p2p/creditask.go` (`takeKnownBatchWaits`,
    `retakeOthers`) and `pkg/engine/pools.go` (`HoldsPoolID`);
  - the new tests and the step 6 list changes.
- Checked D307 against Black's four points from CREDIT-ROUND-32D and
  the wire v2 rule. Checked D308 against C8 and the wait bounds.
- On `main`: `go vet ./...` and `go test -count=1 ./...`, plus `-race`
  on `node`, `nodepolicy`, `store`, `tracking`, `wire`, `daemon`,
  `batchver`, `seriesver`, `series`, `poolentry`, `creditpool`,
  `creditchain`, `poolhist`, `tally`, `credit`, `engine` and `p2p`.
  Black's step 2 id tests ran again. Also:
  - the new tests, 10 times under `-race`;
  - Black's Round 31 release-queue test, run again;
  - the C20 tests, 20 times under `-race`, and the D304, C17 and step
    6e/6f tests, 10 times;
  - `FuzzScope5Header` and `FuzzSection5`, for 60 s each.
- C18.2: Orange's `TestOrange079Catchup` and `TestOrange079Fan`
  (`ORANGE079=1`, a chain of 1,000, 25 ms each way):

  | Build | 1 peer, 8 KiB | 1 peer, 32 KiB | 3 peers, 8 KiB | 3 peers, 64 KiB |
  | --- | --- | --- | --- | --- |
  | `main` | 2.08 s | 1.97 s | 2.08 s, 2.09 MB | 1.97 s, 1.45 MB |

- Deep histories: Orange's `TestOrange083Adoption` (`ORANGE083=1`,
  revert budget 1, a first history of 1,000, then a heavier rival of
  1,258 from the pool root): 1.23 s at the default chase steps, and
  2.27 s at 1,000 steps a second.
