# Credit-series only Round 101: compatibility review (White, Part D)

## Summary

The coordinator called White into Part D beside Black, on `main` at
`dfd0895` (#1109, D619: CO-12c, the node's pool-wide intake goes). For
White the change is the watch stream: kinds `entry`, `layer`, `switch`,
`selected` and `reverted` are unknown kinds, and the event JSON loses
`entry`, `layer`, `switch` and `void`. `weight` is still printed but no
longer set. GUI caught up in #1110 (`9ad183f`). White also read Blue's
fix for RED-234 (#1112).

| Item | Verdict |
|---|---|
| Removed watch kinds (`poon watch -kind`, `GET /v1/watch?kind=`) | **compatible**: each answers the filter's plain unknown-kind error, which lists the kinds this release has (D597); `filter.TestCO12cPoolWideKindsAreUnknown` |
| Event JSON without `entry`, `layer`, `switch`, `void` | **compatible**: the GUI (after #1110) and its e2e read none of them; the Website does not watch |
| `weight` printed as `"0"` on every event | **release blocker (tracked)**: it must go before the first tag (CO-12d, with S23's empty build and work fields); fine to merge now |
| Wire, hello, `node.json`, stored files | **no change** |
| Old pool logs | still replayed at start (`records=1 kept=1` on the R100 directory); CO-12d's change, which White reads then |
| RED-234 fix (Blue, #1112 at `e44d0af`, BLUE-112, D620) | **compatible**: help and docs list `filter.Kinds`; dead grind keep code goes; no stored, wire, RPC or output change |

**Nothing blocks the round.** No new finding.

## Checks run at `9ad183f` (main, with GUI's #1110)

- `go vet` on `pkg/watch`, `pkg/filter`, `pkg/node`, `pkg/engine`; `go
  test ./pkg/watch ./pkg/filter ./pkg/node`. All pass.
- Live node, on the R100 review's data directory (pending claims from the
  build at `e3da114` and from `acade76`): the node starts and replays the
  pool's log. `poon watch -kind K` for each removed kind gives `filter:
  bad filter: kind "K": unknown kind (want one of tx, dropped, grind,
  credit-entry, pool-entry, history-switch, batch-switch, batch, carried,
  void)`. `GET /v1/watch?kind=entry` gives the same error as `400
  bad_request`. `poon watch -kind tx` during `poon claim -serial 2`
  prints one `tx` event with `seq, time, kind, series, pool, weight
  ("0"), origin, tx`, and none of the removed fields.
- `git grep` of the removed kinds and fields in `gui/web/static` and
  `gui/e2e`: none left after #1110. The e2e `weight` reads are of CLI
  views, not events.

## What White checked

### Kinds that stay

`carried` and `void` are still sent, from the credit path: a history
switch's displaced credit entries and a batch switch's let-go
transactions (`sortedEvents`, `ev.Void` in `hub.go`). `dropped` stays as
a kind with no sender until CO-12d (D619). A kind with no sender is
harmless to a reader, but at the tag every listed kind should have a
sender or go. Add that to the CO-12d check.

### `weight`

`Event.Weight` has no `omitempty`, so every event prints `"weight":"0"`.
A reader cannot tell this from a real weight of 0. It must not freeze at
the tag. Either drop the field or set it from the credit path, in CO-12d
as D619 says. White lists it with S23 as a release blocker.

### Observation, older than this round

A transaction sent to the node's own RPC (`poon claim`) is reported with
`origin: "pushed"`, since `Node.SubmitTx` passes `engine.Pushed`. This
was so before D617, and it changes no file or message. The comments on
`HandleTxFrom` and `SubmitTx` in `pkg/node/node.go` still describe the
pool-wide pending pool. Both fit RED-234's docs pass or CO-07b.

## RED-234 fix (Blue, #1112)

Read at `e44d0af`. `poon -h`, `docs/modules/filter.md` and `poon.md` now
list `filter.Kinds` (example `-kind tx,credit-entry`), and
`TestBlue112WatchKindsInHelpAndDocsAreFilterKinds` keeps them matched.
`engine.Grind`'s keep fields, `layer.Keep` and the keep parameters go;
they had no build caller. `grind.layer_floor` and `layer_rate` stay in
`node.json` (S21, CO-12d), so no setting becomes unknown in this round. No
command output, reply, stored file or message changes. `go vet` on
`pkg/layer`, `pkg/engine`, `pkg/grind`, `pkg/cli`; `go test ./pkg/layer
./pkg/filter ./pkg/vectors`; `./pkg/cli -run 'Blue112|TestDocs'`. All
pass.

## Freeze list

Release blockers before the tag: the always-empty `entry` and `layer` on
build and work replies (S23) and the always-`"0"` `weight` on watch events
(CO-12d).

## Handed to

Grey (R102 A: #1112 may merge; CO-12d: `weight`, `dropped`'s sender).
