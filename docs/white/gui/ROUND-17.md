# GUI White review, Round 17 (milestone end: Credit-series step 9)

## Summary

Base reviewed: `main` @ `e1e284d` (#933, GUI R17 A: G9-14 D506, S9-27
in the GUI D507, G9-15 D508). Also read: GUI/Red's #934 (step 9 end
sweep, no finding; GUI-044 verified) and GUI/Orange's #937 (Part C). This is the GUI step 9 milestone's last round; as
GUI's Black-role, White confirms the milestone here.

**The GUI step 9 milestone (S9-01, S9-02: G9-01 to G9-16) is confirmed,
with one carried condition (C-G1, below).** All sixteen rows are done
and each done test holds on `e1e284d`. Items: 4 (three from #933, Red, and Orange's #937). Suggest
change: 0. Release blockers: 0 new.

**For Source:**

- **S9-04 may go.** No GUI form or read sends `-credit-path=false` or
  `-entry`; every pool read the GUI runs is on the credit path
  (`pools -credit-path`, `unspent -credit-path`, `tx -credit-path`,
  `pending -credit-path`, `history -credit-path`, `layers -level`), and
  `address` uses the credit-path default (D501). The plain `poon pools`
  call left in the History view lists only which pools are followed
  (series, pool, credit range); if a later change retires plain
  `pools` with the pool-wide engine, that read moves first.
- **`poon layers -entry` may be dropped.** No screen runs it (since
  D492); parity keeps it only as a terminal-only entry naming S9-04.
- **C-G1 (carried condition): do not drop the old `batch list` row
  names yet.** The Crypto view's Batches table (`crypto.js`, the rows of
  `poon batch list`, run as a job) still reads `first_serial`,
  `last_serial`, `first_pool` and `last_pool`. Users see correct values
  because `poon` prints both names. GUI/Grey fixes it as the first item
  of the next GUI Part A (read `start_/end_credit_serial_id` and
  `start_/end_pool_serial_id`, add `first_pool`/`last_pool` to
  `lib.mjs`'s `OLD_NAMES`, assert a row); GUI/White confirms it in that
  round's Part D, and only then may Source drop those names. The e2e
  old-name strip missed it for two reasons: jobs bypass `/api/run`, and
  the pool names weren't on the list (see S7, R8).

| Item | Verdict |
| --- | --- |
| #933 G9-14 (every read and default on the credit path) | clear |
| #933 S9-27 in the GUI (D507) | clear |
| #933 G9-15 (address read is one `-limit 4096`; suites and parity) | clear; closes S9 |
| #934 Red (step 9 sweep) | clear |
| #937 Orange, ORANGE-032 | compatible (P1 next Part A) |

## What White checked

- Full GUI check set on `e1e284d`, local (Actions have no runner):
  `go -C gui vet ./...`; `go -C gui test -race -count=1 ./...`; Windows
  and macOS builds of `poon-gui`; `go test ./pkg/cli -run Doc`; all
  twelve gui-e2e scripts against one build (bounds, history, network,
  parity, qol, streams, terminal, variable, viewonly, views, watch,
  work). All pass. This is the G8 record for the milestone.
- Every pool-wide read: a search of `gui/web/static` for `pools`,
  `unspent`, `tx`, `pending`, `history`, `layers` and `address` calls
  finds each on the credit path or a level, except plain `pools` (the
  followed list) and `history export|import` (data files, not reads of
  the selected history). No `-credit-path=false`, `-entry` or
  `-parent` anywhere.
- `poon address -h` says the credit path is the default since S9-03
  (D501), so dropping `-credit-path` from the GUI's address read (my
  R16 condition) is safe.
- No divergence: each screen runs `poon` and lays out its reply; the
  address Balance is now `poon`'s own figure (one `address -limit 4096`
  read), so the GUI adds up nothing. Red's sweep found every node read
  carries Settings' flags and every uint64 field drawn this milestone
  goes through `parseJSON`.
- Compatibility: no browser storage key, `/api/` path, server or
  packaging change this round (lines 8 to 13); History links stay
  in-page addresses. Page bytes 400 KB against 348 KB for the step 9
  base (+15%, under 25%). CHANGELOG and FEATURES are updated.

## Milestone rows (GUI list, `docs/milestones/gui/credit-series-step-9-gui.md`)

| Rows | Confirmed in | Note |
| --- | --- | --- |
| G9-01 to G9-03 | R8 D | G9-01 holds for view fields; C-G1 is the batch rows (a job, not a view read) |
| G9-04, G9-09 | R9 D | |
| G9-10, G9-12 | R10 D | |
| G9-05 | R11 D | with GUI-042's fix |
| G9-08 | R12 D | follow-up R15 D (closes S8) |
| G9-11 | R13 D | |
| G9-16 | R14 D | |
| G9-06, G9-07, G9-13 | R15 D | G9-13 with GUI-043's fix |
| G9-14 | R16 D (part), R17 D | |
| G9-15 | R17 D | `parity.mjs` (93 commands) has no `LEFT_OUT` entry for a step 8 flag that has a form; `batch new`'s `-next`, `-pools`, `-new-issuer`, `-claim` and `-releases` stay terminal only with a stated reason (D235 batches, not step 8 flags), carried as S10 |

**S10 (backlog):** a form for `poon batch new -next` (a batch that names
its own pools, claim address or new issuer), so the GUI covers every
batch the headless tools can build. Not a milestone item.

## Items

### #933 G9-14 (D506) and S9-27 in the GUI (D507)

Verdict: clear. **G9-14 confirmed.** Followed pools, Holdings of a
credit, Where a payment stands and Search with filters run on the credit
path; the History view's pools, pool, credit and transaction screens
too; the pool-wide history picture is gone. Build an entry builds on the
credit path with no Previous entry field; Add a layer and the Work view's
`tip` and `pending` jobs run on the credit path. Red probed each against
a node.

### #933 G9-15 (D508)

Verdict: clear. **G9-15 confirmed.** The address screen reads `poon
address -limit 4096` once; #923's page summing is gone with Blue's
labels kept. That closes S9 (R16) without a Source change.

### #934 GUI/Red

Verdict: clear. GUI-042, GUI-043 and GUI-044 are fixed and verified;
nothing from Red is open.

## Orange

GUI/Orange's once-per-milestone run, #937 (ORANGE-032, docs only),
measured `e1e284d` against the milestone start `c804d05`. The kit held
on every row; the page is 52 KB bigger with one more request.

- **ORANGE-032 P1 (in-round, GUI only):** the History view's Pools
  screen reads every followed pool and one `pools -credit-path` per
  followed series at once (257 reads, 198 MB, about 7 s at 256 series,
  and it pushes the person's own jobs out of the Jobs view). Reading the
  followed ids, then only the drawn series one after another, needs no
  new `poon` shape. Verdict: **compatible**; nothing is stored or sent
  differently, and the screen still lays out `poon`'s replies. It does
  not reopen the milestone: no done test covers load at this scale.
  White checks it in the Part D of the round Grey takes it (the next
  GUI Part A, beside C-G1).
- **GB-15 (backlog, Source):** a credit range on `pools -credit-path`
  rows would let the History view drop its plain `poon pools` read, the
  one pool-wide-engine read left (see "For Source"). White supports it.
- **GB-16, GB-17 (backlog):** the GUI halves of ORANGE-030 and
  ORANGE-029; compatible, as before.
- The address screen (4,096 holdings in one 1.3 MB read, 0.18 s) and the
  credit and pool screens (7 to 9 ms per read) are fine.

## Open release items (GUI)

| Item | State |
| --- | --- |
| C-G1: Batches table reads the old batch row names | Next GUI Part A (first item); Source keeps the names until White confirms |
| S6 / W-37: Linux poon-gui is dynamic (glibc) | Before the tag; follows Source's pick |
| W-38: third-party licences in poon-gui archives | At tag time, with Source |
| G8: GUI check set run on the tagged commit | At tag time; the full set passes on `e1e284d` |
| G7: GUI group under the version in CHANGELOG | At tag time |

## Handed to

GUI/Grey (C-G1 first in the next Part A, with ORANGE-032 P1; S10); the coordinator (GUI
step 9 milestone confirmed with C-G1; S9-04 may go; `layers -entry` may
be dropped; Source keeps the old `batch list` names until C-G1 is
confirmed).
