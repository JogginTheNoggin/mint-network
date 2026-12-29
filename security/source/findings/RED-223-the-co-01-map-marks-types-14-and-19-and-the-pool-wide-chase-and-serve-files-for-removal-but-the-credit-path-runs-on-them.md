# RED-223: the CO-01 map marks types 14 and 19 and the pool-wide chase and serve files for removal, but the credit path runs on them

| Field | Value |
| --- | --- |
| Severity | Low. Nothing is wrong on `main` today, and no consensus rule changes. The risk is in CO-02: the map is the work order, and two of its rows would remove code the credit path needs. A naive removal either fails to build (and then gets patched in a hurry) or quietly loses an anti-spam rule (C15/C17 answer accounting) |
| Label (triage) | **In-round** (proposed): it corrects the CO-01 map before CO-02 starts. Grey decides |
| Status | fixed |
| Fixed by | [BLUE-102](../fixes/BLUE-102.md) (D598) |
| Found | Source Round 89 Part B, on `main` 646cd55 (#1038, CO-01, D597) |
| Area | `docs/milestones/source/co-01-map.md` ("Wire types", "Symbols and settings"); `pkg/wire/batch.go` (`AsBatch`, `FromBatch`), `pkg/wire/credititems.go` (`TypeAnswerRelease`, `IsRelease`), `pkg/p2p/peer.go` (`dispatch`, `budgetKind`, line 1078), `pkg/p2p/creditask.go` (`takeAnswerCredit`), `pkg/p2p/release.go` (`answerMsg`, `takeMark`), `pkg/p2p/batchask.go` line 273, `pkg/p2p/sendlater.go`; `pkg/p2p/chase.go` (`partsDir`, `diskSpace`, `WaitDisk`) with `pkg/p2p/creditpart.go` lines 422 and 513 |
| For Black | Node policy only. The suggested fix keeps what a node takes and how it charges a peer exactly as today |
| Tested | By reading, with `git grep` of every user of each type constant outside tests |

## What is wrong

The map lists the hits of `git grep -i 'pool.\?wide'` and gives the wire types a verdict by number. Two places where that is not enough:

1. **Types 14 and 19 are already off the wire, but they are the node's in-memory forms of a batch (84).** Since D516 `dispatch` ignores a raw 14 or 19 as an unknown type. What stays is internal: `wire.FromBatch` turns every incoming 84 into a 14 (pushed) or 19 (answer), and `wire.AsBatch` turns them back into 84 on the way out (`peer.go:647`). `batchask.go:273` builds a 19 for each version a batch answer carries. The answer accounting keys on these values: `dispatch` charges a release to `KindEntry` unless `takeAnswerCredit(now, m.Type == wire.TypeAnswerRelease)` lets it through (C15, D278), and the mark that makes an answer "taken as requested" (C17, D284) is `m.Type == wire.TypeAnswerRelease` in `release.go:176` and `takeAnswerCredit`. The map says "14 release (pushed): remove" and "19: remove, with 14". If CO-02 deletes the constants or the codecs, the C15/C17 logic has nothing to key on. Rewritten in a hurry, either answers get charged as pushes (an honest walk back is dropped once over budget) or pushes get treated as answers (a peer's unasked releases go uncharged).
2. **`chase.go` and `serve.go` (3,358 lines) appear in the map only as the 2 lines that say "pool-wide".** Nearly all of both files serve requests 20 to 28 and replies 40 to 54, which go. But the credit path uses helpers in `chase.go`: `creditpart.go` writes its parts with `os.CreateTemp(h.partsDir(), …)` and checks free space with `diskSpace(h.partsDir())`. `WaitDisk` (Black's RED-022 condition, D124) and the parts directory itself (`daemon.PartsDirName`, `Config.PartsDir`) belong to both paths. The map gives no keep list for those files, so the bound that stops a peer filling the disk with parts (RED-022, RED-197) could go out with the old chase.

## Suggested fix (Red does not implement)

1. Change the map's 14 and 19 rows to: "wire forms already ignored (D516). Keep them, or rename them to internal batch kinds, as 84's in-memory forms; `takeAnswerCredit`, `takeMark` and `budgetKind` keep telling an answer from a push." Keep the tests that pin C15 and C17 (any test calling `takeAnswerCredit` or checking that an unasked release is charged) as they are, with an inventory row saying they stay.
2. Add a keep list for `chase.go` and `serve.go`: the helpers the credit path calls (`partsDir`, `diskSpace`, `WaitDisk`, the parts reserve), moved into a credit-path file in CO-02's PR before the rest of the file goes.
3. To find every such case, list every symbol in a file the map removes that is called from a file it keeps, using the compiler (delete, build, read the errors) before writing the PR. Give each one a row.

## Test to keep

- A peer pushes 2,000 unasked releases as 84 mark 0: they are charged to the entry budget and dropped over it (as today).
- After a batch-of ask, the answers as 84 mark 1 are not charged and are noted as answers (as today).
- A peer pushes a large credit item in parts when the parts directory's disk is below the reserve: the node refuses to write it and shows `WaitDisk` (as today).
- All three run unchanged before and after CO-02.

## Resolution

Fixed in R89 Part C by BLUE-102 (D598), docs only. The CO-01 map now keeps 14 and 19 as 84's in-memory forms (CO-02 may rename them, keeping answer and push apart), adds a keep list for `chase.go`, `serve.go` and the release accounting, makes CO-02's PR list every symbol a kept file calls in a removed part (compiler-driven), and names the three tests to keep unchanged. Black's terms 1 to 4 (R89 D) are met.
