# Credit-series Round 1: consensus review (Black, Part D)

## Summary

This round is step 1 of the Credit-series order of work: the renames
only (D233, PR #465). Blue's D234 (PR #468) fixes RED-150 and RED-151,
both about old names. Orange's ORANGE-057 (PR #467) measures the renames
and proposes benchmarks for the later steps.

**Result: 10 clear, 0 with conditions, 0 blocked.**

- **The renames changed names only.** Black checked this on the code:
  - Black's Round 24 and Round 25 cross-version outputs (series byte
    forms, ids, transactions, entries) are byte for byte the same on the
    base before the renames (`566a442`), on `main` (`2d2a33d`) and on
    #468. The base is itself identical to Round 41's output.
  - The only difference anywhere in those outputs is in the series'
    JSON for people: the keys `mints` and `entry_hash_credit` are now
    `credits` and `entry_hash_weight`. With those two key names mapped,
    the files are identical. JSON is not the byte form, and the byte form
    and every id are unchanged.
  - `TestByteFormV1Frozen`, the vectors, the policy known answers and
    the pinned series ids pass on all three, with no testdata
    regenerated. `reserve.json` changed only its two JSON key names. Its
    encoded params and id are the same.
  - No hash tag, wire byte, store byte, hello feature name or message
    type number changed. In the consensus packages, every changed string
    literal is an error message, a JSON key or a display name for a
    message type (`full-history-request`).
- **Nothing new decides anything.** RED-150 and RED-151 are about a
  node's own `node.json` and series files. Old names fail closed with a
  message, and old files are never misread.
- **The Credit-series rules aren't built yet.** Black's checklist
  (`docs/proposals/credit-series/black-to-check.md`) applies from step 2
  on. Its B2.1 reading is now answered by the owner: from(batch k) counts
  only the heaviest chain of later versions.

| Field | Value |
| --- | --- |
| Round | Credit-series Round 1 (step 1, renames) |
| Consensus | None (D233, D234) |
| Other consensus suggestions | None |
| Base reviewed | `main` @ `2d2a33d` (PR #465: D233, `a015f44`; Orange #467 on top) |
| Previous base | `main` @ `566a442` (all checklists merged, #464) |
| Blue branches | PR #468 @ `00c1530` (BLUE-052, D234: RED-150, RED-151) |
| Red | RED-150, RED-151 (findings carried in #468) |
| Proposals | ORANGE-057 (PR #467, merged as a document: three proposals, none built) |
| Result | 10 clear, 0 with conditions, 0 blocked |

## The renames (D233)

- **Layer credit becomes weight.** `weight.OfStrength`, `Layer.Weight`,
  `entry_hash_weight`. A peer's reputation credit becomes a reward, so
  the words don't collide. Both are names. The weight sums are the same
  code.
- **Mint becomes credit, mint policy becomes scope.** These cover
  identifiers, JSON keys, flags, RPC fields and text. The scope still
  has its four fields: the five-field scope is step 6 (G14.1).
- **Ledger becomes history.** `pkg/ledger` is `pkg/history`, and
  `FullLedgerReq` is `FullHistoryReq`. The type number and body of every
  message are unchanged. Only Go names, comments and the display name
  changed.
- **Part stays part until step 2.** That keeps behaviour unchanged
  here, since batches count from 0.
- **Old files.** There is no migration, as for the earlier poo-to-poon rename.
  A series file with `mints` is refused as an unknown key (RED-071): it
  is unreadable, never read as another series.

## Blue's fixes (D234)

- **RED-150: a follow entry with an unknown key fails closed.** Before
  the fix, `{"series": X, "mints": [3, 4]}` loaded as a follow of the
  whole series. Now `nodepolicy.Load` refuses it and names the entry and
  the key.
  - Following decides what a node holds, never what is valid.
  - A node that refuses to start on its own file only lacks information.
    It never disagrees with another node about a history.
  - Unknown keys outside follow entries are still kept, as W-1 says.
- **RED-151: retired names are named.** `series.RetiredKey` gives the
  new name in errors, warnings and `poon doctor`. The messages changed.
  What is refused or kept did not.

## Orange (ORANGE-057)

- **P1, a benchmark with each later step.** These are tests only.
- **P2, quick floors in the simulation docs.** The floors
  `-min-entry-strength 12 -min-layer-strength 16` are simulator flags for
  a test run. They must stay out of the default series and the testnet,
  whose floors are inside their ids. The docs should say so where they
  list the quick lines.
- **P3, a 64-node quick simulation as each step's baseline.** It
  measures and decides nothing. A seeded run giving the same counts
  before and after a step is useful supporting evidence. Black's
  cross-version and vector checks stay the proof for byte forms.

## Clear

| Item | Why it is clear |
| --- | --- |
| D233: layer credit renamed weight; peer credit renamed reward | Names only. Weight code and outputs unchanged |
| D233: mint renamed credit everywhere | Names and JSON keys. Byte forms, ids and vectors identical (Black's cross-version outputs) |
| D233: mint policy renamed scope | Names. The four-field section on the wire is unchanged |
| D233: ledger renamed history (package, command, request names) | Names. Type numbers and bodies unchanged |
| D233: no migration; old series JSON refused | Unreadable, never misread (RED-071) |
| D234 (RED-150): unknown key in a follow entry refused at load | Node policy file. Fails closed and decides no validity |
| D234 (RED-151): retired keys named with their new names | Messages only |
| Red: RED-150, RED-151 | Findings, fixed in #468. Neither touches a rule |
| ORANGE-057 P1, P3 | Benchmarks and a measuring baseline |
| ORANGE-057 P2 | Docs for simulator flags. The built-in series' floors are unchanged |

## Items for the owner

- **Nothing needs your approval this round.**
- **The renames changed names only.** Every id, byte form and test value
  is the same as before. The only visible difference is the words in
  files and commands, and old node.json and series files have to be
  written again with the new names.
- **Your answer on batch weight is recorded.** Only the heaviest chain
  counts. Black will check that when step 4 is built.

How this was checked:
- Read D233 and D234, the diffs of PRs #465, #467 and #468,
  `pkg/series/retired.go`, `pkg/nodepolicy/retired.go`, `pkg/series/json.go`
  and `pkg/node/node.go`.
- Listed every changed string literal in the consensus, wire, p2p and
  store packages between `566a442` and `a015f44`: errors, JSON keys and
  display names only, with no hash tag or feature name.
- The Round 24 and Round 25 cross-version tests, with field names
  updated, on `566a442`, `2d2a33d` and `00c1530`. Transactions and
  entries were identical. Series output was identical after mapping the
  two JSON key names, and the encodings and ids were identical as
  written. The base equals Round 41's output.
- `go test ./pkg/vectors ./pkg/policy ./pkg/series` on all three;
  `go test ./...` on `main` and #468; `-race` on `series`,
  `nodepolicy`, `node` and `cli` on #468. Everything passed except
  `TestPartIDFarOutInBoundedMemory`, a heap-growth bound, which failed
  once on `main` during the full parallel run (heap grew 18 MB). It
  passed alone on `main` and in the full run on #468. It is a memory
  test of old part code that step 2 replaces, and it is not consensus.
