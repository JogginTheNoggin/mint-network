# BLUE-102: the CO-01 map keeps what the credit path runs on (types 14 and 19, chase and serve helpers)

| Field | Value |
| --- | --- |
| Fixes | RED-223 |
| Branch | `claude/project-thread-cvebc8` (PR against `main`) |
| Base | `main` @ `646cd55` (Source round 89 Part A, CO-01) |
| Code | `0276e68` (docs only: `docs/milestones/source/co-01-map.md`) |
| Decisions | D598 |
| Review | Docs only: no code, wire, byte-form, stored-format, setting or consensus change. Black's terms 1 to 4 (R89 D) met as below |

## Summary

RED-223 found that the CO-01 map, which is CO-02's work order, would remove code the credit path needs. This fix corrects the map before CO-02 starts. Nothing on `main` changes behaviour.

- **Types 14 and 19 (Black term 1).** The wire table and the CO-02 verdict now say: no longer wire types (D516, a raw 14 or 19 is ignored as unknown), but kept, or renamed to internal batch kinds, as 84's in-memory forms. `IsRelease`, `takeAnswerCredit`, `takeMark` (`release.go`), `dispatch`/`budgetKind` (`peer.go`), `batchask.go:273` and `sendlater.go:66` keep telling an answer from a push (C15, D278; C17, D284). When `nopoolwide.go` goes, its 14/19 case must not fall into the unknown-type path. The codecs CO-02 removes are 11 to 13, 20 to 28 and 40 to 54.
- **Keep list (Black term 2).** A new "Keep list" section names, per file, the symbols that stay and the rule each serves: `partsDir`, `diskSpace`, `partsRoom`, `errPartsSpace`, `WaitDisk` and the parts directory (parts reserve, RED-022/D124, RED-197); `peerByID`; `maxWhole`, `frameRoom`, `chunkRoom`, `capTo`; `partsCache` (kept while any credit item is served in parts). They move into a credit-path file in CO-02's PR before the rest of the file goes.
- **Compiler-driven list (Black term 3).** CO-02's PR lists every symbol in a removed file or part that a kept file calls, one row each, found by deleting, building and reading the errors (also for `forward.go`, `sweep.go`, `hints.go`, `host.go`). The rows here came from reading and `grep -w`, which is noisy for short names, so the build is the check.
- **Tests to keep (Black term 4).** The map names Red's three tests as run unchanged before and after CO-02: unasked releases as 84 mark 0 charged and dropped over the entry budget; asked answers as 84 mark 1 not charged and noted as answers; a parts write below the disk reserve refused with `WaitDisk`. Any test calling `takeAnswerCredit` stays, with an inventory row.

## Tests

None added: docs only. The map's done test (CO-01) is unchanged. `scripts/check-decisions.sh` passes.
