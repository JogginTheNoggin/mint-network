# GUI White review, Round 19 (clean up milestone, first working round)

## Summary

Base reviewed: `main` @ `7ddd44f` (#972, GUI R19 A: GC-01, GC-02,
GC-05, GC-06, GC-08, GC-16; D531 to D535). Also read: GUI/Red's #986
(Part B, no finding, GB-18 verified, two backlog notes). No Part C
(Red left no in-round finding; Orange not due).

**GC-02 (C-G1) is confirmed, and the condition is closed.** GC-05,
GC-06 (with G8 restated here), GC-08 and GC-16 are confirmed. The clean
up list's done tests are agreed, with two wording changes (GC-02,
GC-05). Items: 6. Suggest change: 0. Release blockers: 0 new. Next
suggestion S11, next condition C-G2.

**For Source:**

- **The old `batch list` row names may now be dropped (CU-09).** No
  file under `gui/` reads `first_serial`, `last_serial`, `first_pool`
  or `last_pool` except `gui/e2e/lib.mjs` `OLD_NAMES`, which lists them
  as names to strip. `poon batch list` still prints them today
  (`pkg/cli/seriesbatches.go`, `pkg/cli/table.go`), so nothing breaks
  before or after the drop.
- **Keep for now:** the other `watch.OldNames` entries until GC-03
  lands its Go test tying `OLD_NAMES` to `watch.OldNames`; the GUI
  then follows whatever Source removes.

## Checks

On `7ddd44f`, local (worktree): `gofmt -l .` clean; `go -C gui vet
./...`; `go -C gui test -race -count=1 ./...`; Windows and macOS
builds; `go test ./pkg/cli -run Doc`; `poon-gui` built and every
gui-e2e script run with `node gui/e2e/<name>.mjs <binary>`:
all 12 pass (terminal, views, qol, watch, viewonly, bounds, work,
streams, parity, variable, network, history), and `watch.mjs` passed 5
further runs in a row.

GitHub Actions: #972's last head (`32c8049`) started no steps; both
jobs report a failure with zero steps (the account billing limit,
01:04 UTC). That is not a result. The run before it on the same branch
(`6a8a0e6`, run 46774835529) ran all steps and both jobs passed; the
`gui/` tree is the same in `6a8a0e6` and `7ddd44f` (later commits
touch only Source files and records), so it stands for GC-05's GitHub
proof.

## Items

| Item | Verdict | Notes |
| --- | --- | --- |
| GC-01 (merges #934, #937 to #939, R18 notes) | clear | Notes on `main` match the R18 versions; THREADS.md has the R18 and CLOSED R7-R17 rows |
| GC-02 / C-G1 (D531) | clear, **condition C-G1 closed** | `batchChain` reads `start_/end_credit_serial_id`, `start_/end_pool_serial_id`; `OLD_NAMES` holds `first_pool`, `last_pool`; `views.mjs` asserts each row's two ranges against `poon batch list`. Jobs skip the `lib.mjs` strip, so the proof is the grep above plus the row assertion, not the strip. Note: against a node that prints only the old names, a range cell would read "undefined to undefined" rather than empty; the GUI ships with its `poon`, and pre-tag compat paths go at the first tag (W-51), so no change asked |
| GC-05 (D532) | clear | Cause written (the click hit the tid's look up link on the runner's fonts, so Watch closed its stream as it should); the test clicks the number cell and asserts it stays on `#/watch`. The stream assertion is not weakened, only its message is longer. No skip, no longer timeout |
| GC-06 (D533) | clear | Checklist item 14 reworded; the grep finds only dated round logs and G8, which this review restates (BASELINE.md) |
| GC-08 (D535) | clear | Add a layer offers `batch`; it sends `-level batch -target ID` as flag values only; `poon` refuses other shapes with its reason; `LEFT_OUT_CHOICES` is empty and `parity.mjs` passes. Red's two backlog notes (Pool and serial stay shown at level batch; the Versions cell shows a cut id) are usability, not compatibility |
| GC-16 / GB-18 (D534) | clear | A failed `pending -credit-path -serial` read shows "Could not read what is pending in it." and poon's error, and no Claim it; `history.mjs` seeds the failure |

Checklist (`README.md`, 17 lines): no `/api/` shape, saved browser key
or settings file changed; every new read or flag is one `poon CMD -h`
lists; the GUI computes nothing `poon` doesn't print; no human-text
parsing added. Lines 1 to 17 hold or are n/a.

## Done tests of the clean up list (agreed)

All sixteen rows' done tests are agreed as written on `main`, with
these two changes (GUI/Grey edits the list in the next Part A):

1. **GC-02:** "`variable.mjs` asserts a filled Batches row" becomes
   "`views.mjs` asserts each Batches row's credit and pool ranges", which
   is where the assertion is.
2. **GC-05:** "passes on GitHub on the Part A PR" means a run whose
   jobs started their steps, on a head with the same `gui/` tree. While
   Actions are stopped, local runs are the record and the next run that
   starts its steps is checked.

Also noted: GC-12 and GC-13 no longer wait on Source (#982 built the
`pools -credit-path` credit range and `bounty list` level names), so
they should not move to the backlog for want of a Source read.

## Gaps

- **G8 restated** (BASELINE.md): Actions run on PRs but can stop; at
  the tag, record the local set and add the Actions result only from a
  run whose jobs ran their steps.

Part log
round/part: GUI R19 D
color: White
started / finished (UTC): 2026-12-02 01:11 / 2026-12-02 01:18
items: confirmed 6 (GC-01, GC-02, GC-05, GC-06, GC-08, GC-16); condition C-G1 closed; done tests agreed (2 wording changes)
suggestions: 0
context: read ~70 KB, 0 compactions, thread from R18
friction: Actions stopped (billing) so #972's last head has no CI result; used the earlier run on the same `gui/` tree
