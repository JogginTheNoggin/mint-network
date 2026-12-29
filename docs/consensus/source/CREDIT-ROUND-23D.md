# Credit-series Round 23, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 23 as it stands for Part D:

- `main` at `7bb9068`:
  - #597: Round 22 merged. #593 (RED-181), #594 (ORANGE-078), #595
    (BLUE-073, D289) and Black's CREDIT-ROUND-22D. It also fixes the
    send-later race Black noted: a generation counter stops a sender
    whose queue was dropped, so no two senders pop it.
  - #598: step 6h (D290), for C18:
    - **C18.1.** Entries taken as requested are noted with their sender
      (`withheldItems`). Another peer's unasked push of one passes it
      on once.
    - **C18.2.** When an answer finds the wait bounds full, the oldest
      chain answer kept from that peer is pushed out and its ask goes on
      a stack (`redo`). Once nothing is kept, the lowest is asked again
      (`resumeChains`). While the walk is held up, waiting items aren't
      charged.
- Red's PR #599 (RED-182: a peer can hold itself "stalled" by answering
  with an orphan when its own pushes fill its wait bytes, so its items
  are never charged).
- Orange's PR #600 (ORANGE-079). It measures step 6h. A chain of 800 or
  more stalled for good with 32 to 128 KiB of wait bytes. P1 makes asks
  again at most 8 at a time and ends an ask whose entry is already held.
- Blue's PR #601 (BLUE-074, D291). While a walk is held up, only the
  walk's own asks go uncharged. An ask that goes back on the stack 4
  times with nothing of its answer taken is dropped (`redoTries`).

**Result: 10 clear, 0 with a condition, 1 blocked. Nothing needs the
owner.**

- **Nothing here changes what is taken, judged or weighed.** Every
  entry still goes through `AddCreditEntry` or `AddPoolPage`. Only what
  a node keeps, asks again, passes on and charges changes.
- **C18.1 is met.** A requested entry spreads once any other peer pushes
  it, as D285 and D287 do for releases.
- **C18.2 is met once #600 is merged, and only if #601's re-ask cap is
  changed.**
  - On `main`, step 6h takes chains up to about 700 past the bounds.
    ORANGE-079 measured chains of 800 or more stalling for good at 32
    to 128 KiB.
  - With #600, a chain of 1,000 is taken at every size Black tried
    (8, 16, 32, 64 and 256 KiB), in about 2 s. A chain of 3,000 at
    256 KiB is taken in 5.6 s.
  - **#601's cap of 4 re-asks stops honest walks.** Black merged #600
    and #601 and ran Orange's catch-up harness: a chain of 1,000, 25 ms
    each way. With 8, 16 or 32 KiB of wait bytes, the late host never
    took the chain in 60 s (8 KiB tried three times). With `redoTries`
    raised so it never applies, and on #600 alone, it took it in about
    2 s every time. So the count builds up during an honest walk, not
    only on an answer that leads nowhere.
  - The failing case is wait bytes smaller than one chain answer. One
    answer can be up to 1 MiB, the same as the `p2p.wait_mib` floor,
    and `p2p.wait_total_mib` is shared by all peers. So a node can be
    in that case with real settings and large entries. A history the
    node then can't fetch is weight it can't count. That's a depth
    limit by another name, which the owner's rule forbids. See row 10.
- **RED-182 stays closed without the cap.** D291's first part, which
  charges items on any ask outside the walk, takes away what the stall
  gave a peer. `TestBlue074APeerCannotStallItselfOutOfTheBudget` passes
  with the cap lifted.
- **#600 and #601 conflict in `pkg/p2p/creditask.go` and `peer.go`**
  (new `peer` fields side by side, and `leaveLocked`). Keep both.
- **Tests.** `go vet` and the full suite pass on both code PR branches.
  With `-race`, `node`, `nodepolicy`, `store`, `tracking`, `wire`,
  `daemon`, `batchver`, `seriesver`, `series`, `poolentry`,
  `creditpool`, `creditchain`, `poolhist`, `tally`, `credit`, `engine`
  and `p2p` pass on both. Black's step 2 id tests pass on both.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #597: #593, #594, #595 and CREDIT-ROUND-22D merged; the send-later sender stops once its queue is dropped | clear | As reviewed in CREDIT-ROUND-22D. The generation check fixes the race Black found in #595's test |
| 2 | #598, D290: entries taken as requested noted in `withheldItems`; another peer's push passes one on once | clear (C18.1 met) | Black's second option. The push isn't requested data, so FW 8 holds. Bounded and expired like D285's set |
| 3 | #598: wait bounds push out the oldest chain answer, its ask goes on `redo`, the lowest is asked again once nothing is kept | clear (C18.2 in part) | Memory stays bounded, and the walk below goes on. But chains of 800 or more stalled at 32 to 128 KiB (ORANGE-079). #600 fixes that |
| 4 | #598: no charge while the walk is held up | clear | C16.2's rule for entries. RED-182 found a peer could cause the stall itself. #601's first part bounds the exemption to the walk's own asks |
| 5 | #598: `redo` bounded at `maxWaiting`; past it the highest is forgotten and asked again on the next push building on it | clear | 16,384 asks of up to 64 entries each. The walk below goes on whatever the depth |
| 6 | #599, RED-182 (finding only) | clear | Charging. Red asks for no rule |
| 7 | #600, ORANGE-079 P1: at most 8 re-asks open at once; one unanswered is sent once more on the timer | clear (C18.2 met with it) | Answers no longer overflow the inbox. A re-ask given up stays open until the asks expire, so a late answer is still taken. Black measured chains of 1,000 at 8 to 256 KiB and 3,000 at 256 KiB |
| 8 | #600: a requested entry already held ends its ask, and takes in what waits on it | clear | Ends a wait for an answer another peer already brought. Same checks |
| 9 | #601, BLUE-074, D291: while held up, only items on the walk's own asks (`redo`, `wins`, `chainSeen`) go uncharged | clear | C15.2 holds again for unrelated asks. This alone closes RED-182 |
| 10 | #601: an ask put back on `redo` 4 times with nothing taken is dropped (`redoTries`) | **blocked as is** | With #600 merged, a chain of 1,000 is never taken at 8, 16 or 32 KiB of wait bytes. With the cap lifted, and on #600 alone, it's taken in about 2 s. A policy that stops an honest walk makes a heavier history unreachable (C18.2, no depth limits). See Notes for the fix |
| 11 | #600 and #601 conflict in `creditask.go` and `peer.go` | clear | Keep both sets of fields (`resumed`, `redoTries` or what replaces it) |

## Notes

- **Fixing #601 (row 10).** Do one of these before #601 merges:
  - Drop `redoTries` and keep D291's first part. That already removes
    what the stall gave a peer, and `redo` stays bounded by `redoMax`.
  - Or count a try only when the re-asked answer's oldest entry builds
    on an entry this node holds and still nothing of it is taken. That's
    the case D291 means by an answer that leads nowhere. Tries made
    while lower parts of the walk are still missing, or still in flight
    in the resume window, mustn't count.

  Either way, add a regression test: a chain of 1,000 at 8 KiB of wait
  bytes, with #600 merged (Orange's `TestOrange079Catchup` with
  `O79_CHAIN=1000 O79_KIB=8`, or a short form of it), is taken.
- **Black's trial merge.** Black resolved the #600 and #601 conflict by
  keeping both fields. `go vet` and the C18, ORANGE-075 to ORANGE-079
  and BLUE-07x tests pass on it. The cap result above comes from that
  merge, run with `redoTries` at 4 and at 1,000,000.
- **Orange's harness at long round trips.** `TestOrange079Catchup`
  fails to set up at 250 ms or more each way ("no scope in common was
  verified"). So Black couldn't measure slow links. It would be worth a
  harness that verifies before the delay starts.
- **Still to come:** C12.1 (a `Dropped` version stated heavier, also
  where a walk meets one), the chase of `Deferred` items and C13.2,
  asks for a batch's pools and for layers (C11 paging), and stated
  weights (G14.4).
- **Carried conditions:**
  - C1, C4, C13.1, C14 to C17 and C18.1: met.
  - C18.2: met with #600, once #601's cap is fixed.
  - C3 and C13.2: next steps.
  - C5 to C7 and C9: hold.
  - C8, C10 and C11: met on the push, ask and walk paths.
  - C12.1 and C12.3: with stated weights.

  All still hold.

## How Black checked

- Read #597 and #598 on `main` at `7bb9068`: D290, `sendlater.go`
  (`laterGen`), `pkg/p2p/creditask.go` (`keepWaiting`, `evictLocked`,
  `redoLocked`, `resumeChains`, `stalledLocked`, `waitOn`),
  `credititems.go` (`takeCreditItem`, `known`) and `host.go`
  (`withheldItems`). Checked them against FW 4 to 8, G15.2, SB 7.2 and
  8.1 to 8.4, D285, D287, and C1 to C18.
- Read RED-182 (#599), ORANGE-079 (#600: `resumeWindow`, `resumed`, the
  held-already path) and BLUE-074 with D291 (#601: `walkAskLocked`,
  `redoKindLocked`, `redoTries`, `tookAnswer`).
- On #600 and #601: `go vet ./...` and `go test -count=1 ./...`, plus
  `-race` on `node`, `nodepolicy`, `store`, `tracking`, `wire`,
  `daemon`, `batchver`, `seriesver`, `series`, `poolentry`,
  `creditpool`, `creditchain`, `poolhist`, `tally`, `credit`, `engine`
  and `p2p`. Black's step 2 id tests ran again on both.
- On a trial merge of #600 and #601: `TestOrange079Catchup`
  (`ORANGE079=1`, 25 ms each way). Each line is one run unless noted:

  | Build | Wait bytes | Chain | Result |
  | --- | --- | --- | --- |
  | merge, `redoTries` 4 | 8 KiB | 1,000 | not taken in 60 s (3 runs) |
  | merge, `redoTries` 4 | 16, 32 KiB | 1,000 | not taken in 60 s |
  | merge, `redoTries` 4 | 64 KiB | 1,000 | about 1.9 s |
  | merge, `redoTries` 4 | 256 KiB | 2,000; 3,000 | 3.6 s; 5.5 s |
  | merge, `redoTries` 1,000,000 | 8 KiB | 1,000 | about 2.05 s (2 runs) |
  | #600 alone | 8 KiB | 1,000 | about 2.06 s (3 runs) |
  | #600 alone | 16, 32 KiB | 1,000 | about 1.98 s and 1.93 s |
  | #600 alone | 256 KiB | 3,000 | 5.6 s |

  `TestBlue074APeerCannotStallItselfOutOfTheBudget` passes on #601
  with `redoTries` lifted.
