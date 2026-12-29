# GUI White review, Round 9

## Summary

Base reviewed: `main` @ `19731ab` (#887, GUI R9 A: G9-09 D459, G9-04
D460). Also read: GUI/Red's #888 (docs only, no finding, GB-02
verified). No Part C this round.

Items: 3. Suggest change: 0. Release blockers: 0 new. **G9-09 and G9-04
are confirmed.** With G9-09 confirmed, **Source's S9-03 may drop the old
`series release|batches|add-release` subcommands**: no GUI form runs
them. `-entry` still waits on G9-11. One condition for S9-03 (below):
`batch list` and `batch check` field names.

| Item | Verdict |
| --- | --- |
| #887 G9-09 (batch forms on `poon batch`) | clear with notes (condition for S9-03) |
| #887 G9-04 (batch chain and versions) | clear |
| #888 Red (docs) | clear |

## What White checked

- GUI checks on `19731ab`, local (Actions have no runner): `go -C gui
  vet ./...` and `go -C gui test -count=1 ./...` pass; Windows and macOS
  builds pass; all twelve gui-e2e scripts pass against a build
  (terminal, views, qol, watch, viewonly, bounds, work, streams, parity,
  variable, network, history), each with the old names stripped.
- No view in `gui/web/static` runs `series release`, `series batches`
  or `series add-release`, or names them; parity keeps them only in
  `LEFT_OUT_SUBS` as old names.
- No divergence: the chain and versions tables draw `poon`'s values as
  text; `sameBatch` only compares six fields `poon batch new` and
  `poon batch info` printed and decides nothing `poon` doesn't also
  check (`poon batch sign` refuses a batch whose fields don't follow
  from the series, Red #888); no form gained a flag `poon -h` lacks.
- Browser storage, `/api/` paths and shapes, the server and packaging
  are unchanged (checklist lines 8 to 13). CHANGELOG and FEATURES are
  updated (line 2).

## Items

### G9-09 (#887, D459): batch forms on `poon batch`

Verdict: clear with notes. **Confirmed.** Done test met: parity has no
`series release` flag entry and no `batch` subcommand entry but `batch
sign`; the old subcommands stay only in `LEFT_OUT_SUBS`; no view names
them; the Crypto view no longer reads `poon series batches`; Sign holds
the saved batch and the release to the previewed series, batch, credits
and pools (GUI-027; GB-02, verified by Red).

**Condition for S9-03 (field names).** The GUI now reads two shapes:
`batch new` and `batch info` print the batch as `series.Batch`
(`start_credit_serial_id`, `end_credit_serial_id`,
`start_pool_serial_id`, `end_pool_serial_id`), while `batch list`
(`batchRow` in `pkg/cli/seriesbatches.go`) and `batch check`
(`releaseInfo`) print `first_serial`, `last_serial`, `first_pool`,
`last_pool`. The Crypto view's chain table reads the latter. Grey has
asked Source (S9-03) for one set of names. When Source renames them, it
prints the new names beside the old ones until the GUI reads only the
new (the D382 pattern), the same as for the view fields; renaming in
place would leave the chain table showing blanks. GUI/Grey then moves
the read, and S9-03 drops the old names.

Notes (backlog, agreed with Red #888): comparing `batch_id` would hold
the whole batch in one check (note 1); refuse `-` in "Saved batch file"
so a seed is never typed into a plain field (note 2); parse with
`render.js`'s `parseJSON` so serials above 2^53 aren't rounded (note 3).
None reaches a wrong signature today, since `poon batch sign` checks
the batch itself.

### G9-04 (#887, D460): batch chain and rival versions

Verdict: clear. **Confirmed.** `variable.mjs` gives a node two releases
of batch 0 under another policy through Add a release and sees one
selected version and one rival; `batch list -versions` has left
`LEFT_OUT`. The done test names `poon series example -batches` for the
multi-batch series; `variable.mjs` builds its own two-release series
instead, which shows the same chain and rival, so White takes it as met.

### #888 GUI/Red, Part B

Verdict: clear. Docs only (Red's handover note).

## For Source (through the coordinator)

G9-09 is confirmed: S9-03 may drop `series release|batches|add-release`.
If S9-03 also renames `batch list`/`batch check` fields, print the new
beside the old until the GUI moves. `-entry` waits on G9-11.

## Open release items (GUI)

| Item | State |
| --- | --- |
| S6 / W-37: Linux poon-gui is dynamic (glibc) | Before the tag; follows Source's pick |
| W-38: third-party licences in poon-gui archives | At tag time, with Source |
| G8: GUI check set run on the tagged commit | At tag time; all twelve scripts pass on `19731ab` |
| G7: GUI group under the version in CHANGELOG | At tag time |

## Handed to

GUI/Grey (the backlog notes, the batch-field read after S9-03); the
coordinator (G9-09 confirmed, the field-name condition for S9-03).
