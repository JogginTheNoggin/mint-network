# Credit-series only Round 89, Part D: the CO-01 map and the list (Black)

## Summary

This review covers Source Round 89, the first working round of the
"Credit-series only" milestone (D596). It reads the lead's CO-01 map and
the milestone split (D597), agrees the list and its done tests, reads
Red's findings and covers Blue's in-round fix.

- `main` at `646cd55`, from the lead's Part A:
  - **#1038 (D597):** `co-01-map.md` (CO-01), the split into "Credit-series
    only 1" (`credit-series-only.md`) and a draft "Credit-series only 2"
    (`credit-series-only-2.md`), and triage (CO-02 widened to types 11 to
    14, 19, 20 to 28 and 40 to 54; CO-03 narrowed to the grind job's
    `pool_wide`; CO-11 added; Black's four R88 asks in CO-02 and CO-06).
- Red's #1039: RED-223 (in-round), RED-224 (backlog).
- Blue's RED-223 fix: see "Blue's fix" below.

**Result: 5 clear (with #1040), 0 blocked. Records and lists only; no code changed in
this round, so nothing changes what is valid, weighed or selected. Black
agrees the milestone 1 list and its done tests, with C49 on CO-02. The
map is agreed for CO-02 with Blue's RED-223 fix (#1040), under C49. The milestone 2 draft is read only; Black agrees it in that
milestone's first working round.**

## Items

| # | Item | Verdict |
| --- | --- | --- |
| 1 | D597, the split into two milestones | Clear. A split moves work, not rules. Milestone 1 closes the ways pool-wide data enters or leaves a node; milestone 2 removes the engine core. Between them the node takes nothing new into the pool-wide stores, and the credit path keeps what it leans on there until CO-12 moves it. Every Credit-series rule is untouched in both |
| 2 | CO-01 map (`co-01-map.md`) | Clear with C49. The verdicts by type number hold for the wire: `wire.Floors` puts credit-items at 11 (`CreditItemsFloor = WeightAskVersion`), above `BatchVersion` 7, so every kept peer already takes a release only as 84 (D328), and 11 to 14, 19, 20 to 28 and 40 to 54 carry nothing the credit path lacks on the wire. The map's "what still carries each item" section meets Black's R88 ask 3. RED-223's two gaps are real (checked on `646cd55`, below): they are code the credit path uses, not pool-wide items |
| 3 | The list and done tests (milestone 1) | Clear, agreed. CO-02 carries asks 1 and 2 (no reused number; vectors byte for byte; S9-12 verdicts; C9 credit-only in the same PR). CO-06 carries ask 4 (whole-step credit half at every floor and ceiling, S9-28, C18.2, `TestOrange083Adoption`). CO-03 (a held `pool_wide` takes the generic unknown-key path, that job refused) and CO-04/CO-05/CO-11 (removed names are plain unknowns) change only this node's own inputs: no item, weight or selection depends on them. White reads every wire, hello-floor, stored-format and published-file change (CO-02, CO-03, CO-05) |
| 4 | RED-224 (backlog) | Clear. An unknown type's traffic row is node bookkeeping. Any bound on it must keep the D516 answer: an unknown type is ignored, with no offence and the link kept. CO-02 sends more numbers down that path, so Black would like it fixed in milestone 1 if the lead has room |

## RED-223, checked on 646cd55

1. **14 and 19 are the in-memory forms of 84.** `wire.FromBatch`
   (`batch.go:110-128`) turns each 84 into a 14 (mark 0, pushed) or 19
   (mark 1, answer); `release.go:36,49` and `batchask.go:273` build them;
   `peer.go:1078` charges a release to the entry budget unless
   `takeAnswerCredit(now, m.Type == wire.TypeAnswerRelease)` lets it
   through (C15, D278); `release.go:176` keys the "taken as requested"
   mark on 19 (C17, D284); `sendlater.go:66` and `nopoolwide.go:34` name
   both. 18 non-test uses. Deleting them as "pool-wide types" would break
   the answer accounting, which is anti-spam policy that keeps an honest
   walk back from being dropped. Not a consensus rule, but losing it could
   starve the walk that fetches a heavier history, which is Black's
   concern (C5, C9).
2. **chase.go holds credit-path helpers.** `creditpart.go` calls
   `partsDir` (chase.go:128), `diskSpace` (chase.go:1909, with the test
   hook `diskFn`) and `partsRoom` (chase.go:1919); `recheckParts` reads
   the reserve. These are the disk bounds of RED-022 (D123, D124) and
   RED-197. `WaitDisk` (chase.go:125) is the pool-wide chase's own
   waiting string; the credit path's disk wait must stay visible to the
   operator (Black's R8 D note on RED-022).

Baseline on `646cd55`: `go test ./pkg/p2p -run 'C17|Blue087|TakeAnswer|CreditAsk'`
ok (8.5 s), covering the C17 announce test and RED-197's eight disk and
share tests on the credit path.

## Condition C49 (on CO-02's PR)

1. The map and the PR keep 14 and 19, or rename them to internal batch
   kinds, as 84's in-memory forms. `IsRelease`, `takeAnswerCredit`,
   `takeMark`, `budgetKind`, `batchask.go:273` and `sendlater.go:66` still
   tell an answer from a push. When `nopoolwide.go` goes, a raw 14 or 19
   from a peer stays an unknown type (D516) while an 84 still becomes one
   internally.
2. A keep list for `chase.go` and `serve.go`: `partsDir`, `diskSpace`,
   `diskFn`, `partsRoom`, the parts reserve and `recheckParts`' reads move
   into a credit-path file before the rest of the files go. The credit
   path's disk wait stays visible to the operator.
3. The PR lists every symbol in a removed file that a kept file calls
   (found with the compiler), one row each, with its verdict.
4. These run unchanged before and after the removal, named in the PR:
   an unasked 84 mark 0 flood is charged and dropped over budget; an asked
   84 mark 1 is not charged and is noted as an answer; the C17 tests; the
   RED-197 `TestBlue087*` tests (disk reserve and share).
5. The R88 asks as CO-02 and CO-06 now state them, and C48's lesson: no
   kept type stops being taken or answered.
6. **The disk wait stays visible on the credit path (D124).** Today
   `WaitDisk` is set only by the pool-wide chase (`chase.go:444`), and
   `poon doctor` (`doctor.go:630`, which warns) and the
   `chases_waiting_disk` metric (`metrics.go:132`) read it from the chase
   queue's groups. The credit path's own disk wait (`creditpart.go`: a
   part refused by `partsRoom`, `letPartGo`, the lost pushes waiting in
   `recheckParts`) only logs a warning. Keeping the `WaitDisk` constant
   is not enough: once the chase goes, nothing sets it, and the RED-022
   warning goes dead without a test failing. CO-02 makes doctor and the
   metric read the credit path's wait (lost pushes waiting for room, or a
   credit item refused below the reserve), with a test that drives
   `diskFn` below the reserve and sees doctor warn.

## Blue's fix

**#1040 (BLUE-102, D598, docs only; map commit `0276e68`).** Read in
full. It meets C49 terms 1 to 4 as the map's work order: the 14 and 19
rows now say "keep as 84's in-memory forms, distinct from each other",
with the `nopoolwide.go` 14/19 case kept out of the unknown path; a keep
list for `chase.go`, `serve.go` and the release path (it adds `peerByID`,
`maxWhole`, `frameRoom`, `chunkRoom`, `capTo` and `partsCache`, which
Black had not listed); the compile-driven row per called symbol; Red's
three tests named as run unchanged. Clear. `diskFn` (the test hook behind
`diskSpace`) is not named but comes with `diskSpace` and with term 3's
build. Term 6 (above) is new from this read: the keep list keeps
`WaitDisk` "read by metrics and doctor", but the only writer is the chase
that goes. It goes to the lead for CO-02, not to Blue: the map is right
that the symbol stays; the gap is in what sets it.

## Holds and watch list

- Holds C5, C7, C9, C12.3 carry; CO-09 rewrites them for the credit path.
- Watch list unchanged: no pace may turn into an end; follows are node
  policy (G17.4), weighing is not; margin is direct conflicts only.

## Next

Next condition C50. Review: CREDIT-ROUND-90D (CO-02, CO-03; White in).
