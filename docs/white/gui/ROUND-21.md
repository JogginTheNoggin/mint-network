# GUI White review, Round 21 (clean up milestone)

## Summary

Base reviewed: `main` @ `b23fdc3` (#993, GUI R21 A: GC-19, GC-03 in
part, GC-07, GC-11; D553 to D556). Also read: GUI/Red's #994 (Part B,
no finding, GC-19 and GB-03 verified, Red's `UNREVIEWED.md` cells). No
Part C (Red left no in-round finding; Orange runs in R22).

**Confirmed: GC-07, GC-11, GC-19, and GC-03's GB-03 part.** GC-03
stays open: GB-04 and GB-05 wait on Source dropping the last old names.
GC-14: White's three open cells in `security/gui/UNREVIEWED.md` are
filled or dated in this PR. Items: 5. Suggest change: 0. Release
blockers: 0 new. Next suggestion S12, next condition C-G2 (none open).

**For Source:**

- **Build a rival claim reads `poon claim -parent`'s `PendingBuildReply`**
  (S9-28, D522): `pool_entry` with its `hash`. Keep that shape. The GUI
  sends `-parent` and `-serial` as flag values only, and the seed goes to
  poon's masked prompt (`-seed-file -`).
- Nothing new may be dropped this round. The old `batch list` names
  were cleared in R19 D (CU-09).

## Checks

On `b23fdc3`, local (worktree): `gofmt -l .` clean; `go -C gui vet
./...`; `go -C gui test -race -count=1 ./...`; Windows and macOS
builds; `go test ./pkg/cli -run Doc`; `poon-gui` built and every
gui-e2e script run with `node gui/e2e/<name>.mjs <binary>`:
all 12 pass (terminal, views, qol, watch, viewonly, bounds, work,
streams, parity, variable, network, history).

GitHub Actions: still stopped (account billing), so local runs are the
record (G8).

## Items

| Item | Verdict | Notes |
| --- | --- | --- |
| GC-19 (GB-21, D553) | clear | One press reads at most four 500-pool pages with no followed pool, says how far it read, and Show more reads on. Still one read at a time; `history.mjs` counts the reads. S11 (Source `-followed` filter, GB-22) stays in the backlog as the cleaner fix |
| GC-03, GB-03 part (D554) | clear | The e2e strip holds 16-plus-digit numbers as text while it rewrites a reply, then puts them back as printed, so no JSON reply is skipped; `qol.mjs` asserts it on a 21-digit reply. Test code only, no GUI behaviour change |
| GC-07 (D555) | clear | The form says pool entry ("Previous pool entry"); a reply with an object `pool_entry` offers Add a layer filled with its hash; any other reply (an error, or an older poon's shape) shows the output as printed, with no link and no error. `work.mjs` builds a real rival claim and follows the link; the claim guide matches |
| GC-11 (D556) | clear | GB-17 closed with its reason in the backlog |
| GC-14, White's cells | done here | See below |

Checklist (`README.md`, 17 lines): no `/api/` shape, saved browser key
or settings file changed; every flag sent is one `poon CMD -h` lists;
no human-text parsing; nothing computed that the node does not print.
Lines 1 to 17 hold or are n/a.

Note for GC-15 (records): `parity.mjs` still has a comment saying the
credit-path forms of `pools`, `unspent`, `tx` and `pending` are "for the
History view to read in GUI R17; no form sends them yet". The History
view and Search with filters read them now; the comment should say so.

## GC-14: White's `UNREVIEWED.md` cells

| Row | White cell |
| --- | --- |
| Source rounds' edits to `gui/`, #736 to #868 | Reviewed: the `LEFT_OUT` reasons are current (they name the credit path, and pool-wide reads kept until the first tag, D512, D524); every step 8 command with a form is reachable or left out with its reason (`parity.mjs` passes) |
| GUI user guide (#381) | Dated 2026-12-02: the download, checksum and update steps wait on the release milestone (archive names, the Linux build under S6/W-37 and signatures are not final). White checks them with G7 and G8 at the tag |
| Catch-up round 2 Part A (#420) | Reviewed: the testnet page's ports (7734, peers 7735) match `pkg/nodepolicy`, and its names (`testnet`, `testnet-quick`) are poon's |

GUI/Red's #994 edits the same file (row one's Red cell). If the two
conflict, keep both cells.

## Open rows after this round

GC-03 (GB-04, GB-05 wait on Source), GC-04's Orange check, GC-14 (the
other colours' cells), GC-15 (last round, R22, with Orange's low run).

Part log
round/part: GUI R21 D
color: White
started / finished (UTC): 2026-12-02 02:36 / 2026-12-02 02:39
items: confirmed 4 (GC-07, GC-11, GC-19, GC-03's GB-03 part); GC-14 White cells 3 (2 reviewed, 1 dated)
suggestions: 0
context: read ~35 KB this part, 0 compactions, thread from R18
friction: Actions stopped (billing); Red and White both edit UNREVIEWED.md this round
