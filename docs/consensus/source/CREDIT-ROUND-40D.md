# Credit-series Round 40, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 40 as it stands for Part D:

- `main` at `661474b`, from #665 to #668:
  - Merged: Blue's BLUE-080 (#665), Black's CREDIT-ROUND-39D (#667),
    and White's Round 39 review.
  - **D318 (S6-20): history catch-up from each pool's tip.**
    - A second after a peer is verified for a series, a node sends it
      the selected tip of every pool it holds, in every version it
      holds, as an ordinary pushed pool entry (at most 4,096 per
      connection).
    - The peer fetches the history behind each tip with the asks it
      already makes.
    - A pushed pool entry dropped for want of room is asked for again
      by its own hash.
  - **D319 (S6-15): five-field discovery replies.** Direct discovery
    replies take a form byte and may be five-field, behind the
    `discovery5` v1 feature. A relayed reply stays four-field.
  - **D320:** documentation rules.
- **Blue's PR #669 (BLUE-081, D321)** fixes RED-191.
  - The peers a discovery reply may list are capped by the number this
    node asked for.
  - The scopes it may keep are capped by a new setting,
    `p2p.discovery_sections`: a default of 65,536, a floor of 4,096 and
    a ceiling of 1,048,576.
- White is reviewing the `discovery5` byte form alongside this review.

**Result: 6 clear, 0 with a condition, 0 blocked. Nothing needs the
owner.**

- **Nothing here changes what is taken, judged or weighed.**
  - **The tips (D318)** are ordinary pushed pool entries. Each goes
    through the same checks as any push, and so does the history the
    peer fetches behind it. A peer that already holds a tip counts it
    as a repeat, which the item budget allows.
  - **Discovery (D319, D321)** is about finding peers, not about the
    history.
- **D318 widens reach to heavier histories.** Before, a node that
  joined late learned a pool's history only when someone pushed a new
  item in that pool. Now it's sent every held pool's selected tip, in
  every held version, including rivals.
  - `TestAnEmptyNodeCatchesUpFourBatches` shows an empty node ending on
    the peer's selected version.
  - The 4,096-tip cap only limits these hints. A pool past it is
    learned from its next push, or from another peer, as before. It's
    a delay, not a depth limit.
- **Re-asking a dropped entry stops a loss, not a check.** A pool
  entry pushed while the peer's wait bytes were full was dropped and
  then forgotten until the next push in its pool. Now it's asked for
  again by its own hash once the walk leaves room. That uses the same
  ask path and the same checks (C8).
- **Discovery is bounded and doesn't narrow history.**
  - A reply now lists no more peers than were asked for, and keeps at
    most `p2p.discovery_sections` scopes.
  - A listed peer whose list doesn't fit is left out, not refused, and
    the floor always keeps one whole list.
  - None of this changes which releases or items a node takes.
- **C18.2 still holds, about 14% slower, with no depth limit.**
  - A chain of 1,000 took about 2.3 to 2.4 s, against about 2 to 2.1 s
    before. That's 2.35 s, then 2.40 s and 2.37 s on re-runs, at 8 KiB.
  - The likely cause is that the late host now also starts walking from
    the tips its hosts send a second after connecting, while it's
    fetching the pushed entry's chain.
  - The fan test now counts bytes from the connect (D318), so its byte
    counts aren't comparable with earlier rounds.
  - The heavier rival of 1,258 from the pool root was selected in
    1.23 s, and in 2.26 s with the chase's step budget cut to 1,000 a
    second. That's unchanged.
- **Tests.**
  - On `main`: `go vet` and the full suite pass, `-race` on all 17
    listed packages passes, and Black's step 2 id tests pass.
  - Under `-race`, 10 runs each pass for the new discovery and catch-up
    tests, the scope-list, order and BLUE-080 tests, and the layers-ask
    and batch-ask tests.
  - The C20 tests pass 20 runs under `-race`. The D304, C17 and step
    6e/6f tests pass 10.
  - `FuzzDiscovery5Reply` and `FuzzSection5` ran 60 s each, and
    `FuzzBatchReply` 30 s, with no failures.
  - On #669: `go vet` and the full suite pass, `-race` passes on `p2p`,
    `nodepolicy` and `wire`, and the BLUE-081, discovery and catch-up
    tests pass 10 runs under `-race`.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #665, #667: BLUE-080, CREDIT-ROUND-39D and White's Round 39 review merged | clear | As reviewed in CREDIT-ROUND-39D |
| 2 | #668, D318: each held pool's selected tip, in every held version, sent to a verified peer a second after connecting (at most 4,096) | clear | Ordinary pushed pool entries, through the same checks. Widens reach to a late node, rivals included. The cap limits hints only |
| 3 | #668, D318: a pushed pool entry dropped for room asked for again by its own hash | clear | Same ask path and checks. Ends a loss until the next push in the pool (C8) |
| 4 | #668, D319: five-field direct discovery replies behind `discovery5` v1; relayed replies four-field | clear | Peer discovery only. Behind a feature both peers state. White reviewing bytes |
| 5 | #668, D320: documentation rules | clear | Docs |
| 6 | #669, BLUE-081, D321: discovery replies capped at the peers asked for, and the scopes kept capped by `p2p.discovery_sections` (4,096 to 1,048,576, default 65,536) | clear | Settable, with a floor and a ceiling. A peer that doesn't fit is left out, not refused. Doesn't touch what's taken. RED-191 fixed |

## Notes

- **Catch-up is about 14% slower** in Orange's chain-of-1,000 test
  (C18.2). That's under the 25% that calls Orange, and there's no depth
  limit. Grey may want to look at whether the tips and the pushed
  entry's walk should share one walk per pool.
- **The fan test's bytes now count from the connect**, so they can't
  be compared with earlier rounds.
- **ORANGE-083 P3** is still on the backlog. If it's built, it needs
  the head-root test from CREDIT-ROUND-27D before Part D.
- **Step 6, still to come:**
  - S6-10, S6-11, S6-21 and S6-25. These carry C3, C11 paging, C12.1,
    C12.3 and C13.2.
  - The whole-step order-independence test is still required before
    Black confirms step 6.
- **Carried conditions:**
  - C1, C4, C6, C13.1 and C14 to C21: met.
  - C3 and C13.2: next steps.
  - C5, C7 and C9: hold.
  - C8, C10 and C11: met on the push, ask and walk paths.
  - C12.1 and C12.3: with stated weights.

  All still hold.

## How Black checked

- Read #668 on `main` at `661474b`:
  - D318 to D320;
  - `pkg/p2p/catchup.go`, `creditask.go` (`keepWaiting`),
    `discovery.go` and `peer.go`;
  - `pkg/creditpool` (`Series.Tips`);
  - `pkg/wire/discovery.go`, `scope5.go` and `hello.go`;
  - the changes to Orange's fan test, and the new tests.
- Read #669 (D321, `pkg/wire/discovery.go`, `pkg/p2p/discovery.go`,
  `nodepolicy`) and RED-191.
- On `main`: `go vet ./...` and `go test -count=1 ./...`, plus `-race`
  on `node`, `nodepolicy`, `store`, `tracking`, `wire`, `daemon`,
  `batchver`, `seriesver`, `series`, `poolentry`, `creditpool`,
  `creditchain`, `poolhist`, `tally`, `credit`, `engine` and `p2p`.
  Black's step 2 id tests ran again. Also:
  - the new and related tests, 10 times under `-race`;
  - Black's Round 31 release-queue test, run again;
  - the C20 tests, 20 times under `-race`, and the D304, C17 and step
    6e/6f tests, 10 times;
  - `FuzzDiscovery5Reply` and `FuzzSection5`, for 60 s each, and
    `FuzzBatchReply`, for 30 s.
- On #669: `go vet ./...`, `go test -count=1 ./...`, `-race` on `p2p`,
  `nodepolicy` and `wire`, and the new tests, 10 times under `-race`.
- C18.2: Orange's `TestOrange079Catchup` and `TestOrange079Fan`
  (`ORANGE079=1`, a chain of 1,000, 25 ms each way). Bytes count from
  the connect since D318:

  | Build | 1 peer, 8 KiB | 1 peer, 32 KiB | 3 peers, 8 KiB | 3 peers, 64 KiB |
  | --- | --- | --- | --- | --- |
  | `main` | 2.35 s (re-runs 2.40, 2.37) | 2.31 s | 2.36 s, 3.32 MB | 2.18 s, 1.95 MB |
  | #669 | 2.36 s | — | 2.37 s, 3.32 MB | 2.10 s, 1.99 MB |

- Deep histories: Orange's `TestOrange083Adoption` (`ORANGE083=1`,
  revert budget 1, a first history of 1,000, then a heavier rival of
  1,258 from the pool root):

  | Build | Chase steps 200,000 (default) | Chase steps 1,000 |
  | --- | --- | --- |
  | `main` | 1.23 s | 2.26 s |
  | #669 | 1.23 s | — |
