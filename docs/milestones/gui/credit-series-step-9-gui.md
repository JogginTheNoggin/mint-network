# GUI remaining list: Credit-series step 9 (S9-01, S9-02)

## Summary

This is the GUI team's remaining list for Credit-series step 9, written
by GUI/Grey before the GUI Round 7 warm-up. GUI follows Source's
milestones: step 9's GUI items are S9-01 (G23.1 to G23.3: words, screens
and forms on the credit path) and S9-02 (G23.4: the e2e suites and the
parity list), in
[../source/credit-series-step-9.md](../source/credit-series-step-9.md).
Source's S9-03 (drop the old names), S9-04 (stop the pool-wide pushes)
and S9-19 (the GUI guide) wait on them. This list splits the two items
into rows a Part A can take one or two at a time, each with a "done"
test. GUI/White agrees the tests in the first working round's Part D
(the GUI has no Black, so White takes that job), and confirms the
milestone at its end. Items join only through triage.

The GUI stays a visual layer: every screen reads `poon`'s JSON through
`pkg/cli` and the RPC, every form previews and runs a `poon` command
line, and nothing is computed or decided in the GUI that the headless
node does not print. The Steel and Slate look stays as it is (no look
changes this milestone). Plain words come first: a screen says what a
thing is for before its id.

## What the GUI starts from (checked on `main` @ c804d05)

- The last GUI round was Round 6 (#446, then #450 with no round, on
  2026-11-12). Since then Source rounds have renamed the CLI and RPC
  (step 8) and touched the GUI only to keep it building and passing:
  `parity.mjs`, `qol.mjs` and small view edits (for example #856, #868).
- Views (`gui/web/static/views/`): node, wallet, history, pools, work,
  watch, bounty, crypto, policies, peers, jobs, settings.
- The views still read the old JSON names that `watch.OldNames`
  (`pkg/watch/query.go`) keeps beside the new ones: `first_serial`,
  `last_serial`, `branches`, `parent`, `serial`, `input`, `reverted`,
  `applied` (most in `history.js`, `pools.js`, `wallet.js`, `watch.js`,
  `node.js`, `crypto.js`).
- The batch forms in the Crypto and Node views run the old `poon series
  release|batches|add-release`; Watch and History offer `-entry`.
- `parity.mjs` has `LEFT_OUT` entries waiting on "a later GUI round":
  `grind start|run|schedule add` `-level` and `-pool-id`; `work`
  `-level` and `-target`; `bounty post` `-target` and `-level`; `batch
  list -versions`; `follow|unfollow -batch`; `series release`'s batch
  flags; `series new` `-min-entry-strength` and `-min-layer-strength`;
  the wallet commands' `-credit-path`; `address -holdings` and `policy
  export -network` (GUI ORANGE-029, ORANGE-030).
- e2e scripts (`gui/e2e/`): bounds, history, network, parity, qol,
  streams, terminal, variable, viewonly, views, watch, work (with
  `lib.mjs`).

Ids are G9-NN. Each row names the Source item it is part of.

## Status key

- **done**: built and reviewed; its test is named.
- **partly**: the named part is left.
- **open**: not started.
- **waits**: waits on the owner or another team.

## Reads and words (S9-01, G23.1; unlocks S9-03)

| Id | Item | Source | Status | Needs | "Done" test |
| --- | --- | --- | --- | --- | --- |
| G9-01 | Every view reads only the renamed JSON fields and RPC routes; none reads a `watch.OldNames` key, `branches` or `parent` | S9-01 | done (R8 A, D454: views read the new names; every e2e script runs with the old names stripped in `lib.mjs`; GUI/White confirms in R8 D) | none | A check in `gui/` (Go test or e2e) fails if a view reads any `watch.OldNames` key; `views.mjs` and `history.mjs` pass against a build |
| G9-02 | Watch shows the step 8 kinds (`credit-entry`, `pool-entry`, `batch`, `batch-switch`, `history-switch`, carried and void) in its kind boxes and rows | S9-01 | done (R8 A, D456: all 15 kinds with tooltips, `eventWhat`; `watch.mjs` builds a credit and a pool entry; GUI/White confirms in R8 D) | G9-01 | `watch.mjs` sees each kind from a node it runs; `viewonly.mjs` still passes |
| G9-03 | Words (G23.1): screens, help lines and hints say credit, history, batch, scope and weight; no current object is called mint, ledger, part, branch or parent | S9-01 | done (R8 A, D455: `history.mjs` reads every view's words on a running node; GUI/White confirms in R8 D) | none | An e2e pass over each view's text finds none of the retired words for a current object; the menu and titles name the new words |

## Screens (S9-01, G23.2)

| Id | Item | Source | Status | Needs | "Done" test |
| --- | --- | --- | --- | --- | --- |
| G9-04 | Series and batches: the batch chain, versions (with rival versions from `poon batch list -versions`), releases and implied batches | S9-01 | done (R9 A, D460: Batches of a series draws the chain and, with Versions, the selected version and its rivals; `variable.mjs` gives a node two releases of batch 0 and sees the rival; GUI/White confirms in R9 D) | G9-01 | `variable.mjs` (or its successor) shows a multi-batch series (`poon series example -batches`) with its chain and a rival version; `batch list`'s `-versions` leaves `LEFT_OUT` |
| G9-05 | Credit view: the credit chain, its head and a proof (`poon proof credit`, `proof head`, `proof check`) | S9-01 | done (R11 A, D465: a Credits view; `watch.mjs` makes, checks and fails a changed proof; GUI/White confirms in R11 D) | G9-01 | An e2e opens a credit, shows its chain and head, makes a proof and checks it (and a changed proof fails the check) |
| G9-06 | Pool view: pool entries and the head root, from the pool history read | S9-01 | done (R15 A, D489: A pool's history on the credit path in the Credits view, from `poon history -credit-path`; GUI/White confirms in R15 D) | G9-01, Source CLI read | An e2e shows a pool's entries and head root on a node that built them |
| G9-07 | Layers per level (transaction, credit entry, pool entry, batch) and settlement per level with bar and margin | S9-01 | done (R15 A, D489: A credit's chain, Layers at a level and What protects a payment in the Credits view; GUI/White confirms in R15 D) | G9-01, Source CLI reads | An e2e reads layers at each level and a payment's settlement with its margin, from `poon layers` and the settlement read |
| G9-08 | Claims on open and closed batches: the Wallet claim says which kind it is and, for a closed batch, that only the claim address can claim | S9-01 | done (R12 A, D468: a line under Claim a credit from `series followed`'s releases; `variable.mjs` claims on an open batch and shows the closed refusal; GUI/White confirms in R12 D; R15 A, D490: the line reads `poon credit batch`) | G9-04 | An e2e claims on an open batch and shows the closed-batch refusal `poon` prints |

## Forms (S9-01, G23.3; unlocks S9-03 and S9-04)

| Id | Item | Source | Status | Needs | "Done" test |
| --- | --- | --- | --- | --- | --- |
| G9-09 | Batch forms move to `poon batch new|sign|info|check|list|add`; no form runs `series release|batches|add-release` | S9-01 | done (R9 A, D459: every batch form runs `poon batch`; Sign holds the saved batch and the release to the previewed series, batch, credits and pools; GUI/White confirms in R9 D) | G9-04 | `parity.mjs` has no `series release` flag entry left and no `batch` subcommand entry but `batch sign` (run only by Sign, under the preview); `series release|batches|add-release` stay in `LEFT_OUT_SUBS` only as old names no form runs, until S9-03; no view names the old subcommands; the Crypto view no longer reads `poon series batches` output, and the signed release is held to the previewed range and pools as well as series and batch (GUI-027, Red #883 note 2; White R8 D) |
| G9-10 | New series with every field (`series new`, including `-min-entry-strength`, `-min-layer-strength` and `-open`) | S9-01 | done (R10 A, D462: both floors added; a field hides with its parent (GB-01); GUI/White confirms in R10 D) | none | `series new` has no `LEFT_OUT` entry in `parity.mjs` |
| G9-11 | Build, grind, work and bounty at a level: `build credit -serial`, `build pool -pool`; `-level` and `-pool-id` on grind start, run and schedule add; `work -level -target`; `bounty post -target -level` in place of `-entry` | S9-01 | done (R13 A, D471: Build a credit entry and Build a pool entry; Add a layer, the job forms and Post an offer at a level; `work -entry` and `bounty post -entry` terminal only; GUI/White confirms in R13 D) | G9-01 | Those commands have no `-level`, `-pool-id`, `-target` entries in `LEFT_OUT`; no form sends `-entry`; `work.mjs` grinds at a level |
| G9-12 | Follow by scope: `follow` and `unfollow` with `-batch` (and any other scope the command takes) | S9-01 | done (R10 A, D463: a Batches field on Follow more and Follow less; `variable.mjs` follows a batch on a node; GUI/White confirms in R10 D) | none | `follow` and `unfollow` have no `LEFT_OUT` entry |
| G9-13 | The step 8 node policy settings in Settings and the Node view (building choices, D367; the batch follow budget, D427; any other step 8 setting `poon` prints), each showing the floor and ceiling `poon` states | S9-01 | done (R15 A, D490: Building choices and Set building choices in Node policies, from `poon policy build`; the numeric limits in Set limits, D472; GUI/White confirms in R15 D) | none | Each setting is shown and changed through `poon`; the form refuses nothing `poon` takes and offers nothing it refuses |
| G9-14 | Off the pool-wide path: no form or read sends `-credit-path=false` or `-entry`, or reads a pool-wide-only field | S9-01, unlocks S9-04 | done (R16 A, D492; R17 A, D506, D507: every read on the credit path, the defaults on it too) | G9-09, G9-11 | The `-credit-path` and `-entry` entries leave `LEFT_OUT` because `poon` no longer has them (after S9-03), or stay only as "terminal only" with no form; Source/Grey confirms S9-04 can go |

## Tests and guide (S9-02, S9-19)

| Id | Item | Source | Status | Needs | "Done" test |
| --- | --- | --- | --- | --- | --- |
| G9-15 | The e2e suites and parity list cover every new screen and form (G23.4) | S9-02 | done (R14 A, D485; R17 A, D508) | G9-01 to G9-14 | Each `gui/e2e/*.mjs` script passes against a build of `poon-gui`; `parity.mjs` has no `LEFT_OUT` entry for a step 8 command that has a form |
| G9-16 | The GUI guide (`docs/guide/gui/`) in the new words, with the screens reference updated | S9-19 (GUI part) | done (R14 A, D484: screens, settings and task pages in the step 9 words, with the Credits view and work at a level; GUI/White confirms in R14 D) | G9-03 to G9-13 | No guide page says mint, ledger or part for a current object; `TestDocsNameRealCommands` passes |

## Order

1. G9-01 and G9-03 first (reads and words), with G9-02: every later row
   builds on the new names, and S9-03 waits on them.
2. G9-04, G9-09 and G9-10 (series, batches and their forms).
3. G9-05 to G9-08 (credit, pool, layers, claims).
4. G9-11 to G9-14 (levels, follows, node policy, off the pool-wide path).
5. G9-15 grows with each round; it closes last, with G9-16.

At most two rows a Part A when they touch different views (pairing).
When GUI/White confirms a row that closes a Source condition, GUI/Grey
tells the coordinator so Source/Grey can mark S9-01 to S9-04 and S9-19.

## Open questions

- G9-16 (settled 2026-11-29): the owner says GUI/Grey writes the GUI
  guide (`docs/guide/gui/`) in a GUI Part A.
- Decision numbers: GUI decisions go in `docs/decisions.md` beside
  Source's; GUI/Grey asks the Source lead (through the coordinator) to
  reserve numbers before each GUI Part A, so the two never collide.

## Backlog to take early

- GUI ORANGE-029 (`poon address -holdings` for the History view) and
  ORANGE-030 (`poon policy export -network` for the network badge): the
  Source flags exist (D229, D230); they leave `LEFT_OUT` when taken.
- GUI-GREEN-063's finished-offers table (`bounty list -done`) and
  `wallet watch -tid`: terminal only today.

## Next items

**R8 A** closed G9-01, G9-02 and G9-03 (D454 to D456). The GUI no longer
reads an old JSON name, so S9-03's "no screen reads `watch.OldNames`"
holds. **R9 A** closed G9-04 and G9-09 (D459, D460): no form runs `series
release`, `series batches` or `series add-release`, so once GUI/White
confirms G9-09 S9-03 may drop them; `-entry` still waits on G9-11. Small
fixes and test gaps from R8 B and D are in
[../../backlog/gui.md](../../backlog/gui.md) (GB-01 goes with G9-10).
**R10 A** closed G9-10 and G9-12 (D462, D463) with GB-01, and took Red's three R9 notes (D464). **R11 A** closed G9-05 (D465); G9-06 waits on a Source CLI read of the pool history (D466). **R12 A** closed G9-08 (D468); G9-07 waits on Source CLI reads too (D469). **R13 A** closed G9-11 (D471); G9-13 waits on a Source read and set of the building choices (D472); GB-10 done (D473). **R14 A** closed G9-16 (D484), tightened parity for G9-15 (D485) and took Red's R13 note 2 (D486). **R15 A** closed G9-06, G9-07 and G9-13 on Source R79's reads (D489, D490), moved Claim a credit to `poon credit batch` (D490) and took Red's R14 guide notes (D491). **R16 A** moved the History view to the credit path (G9-14 in part, D492): Source can flip `poon address`'s default and retire `layers -entry` once GUI/White confirms it. G9-15 stays open (D493), and the Credits view takes `?serial=` (D494). **R17 A**, the milestone's last GUI round, closed G9-14 on Source R80 A's credit-path reads (D506) and moved the Work and Pools defaults onto the credit path (S9-27, D507). It closed G9-15 and left the address screen's adding up to poon (GUI-044, D508). Every item is done; GUI/White confirms the milestone in R17 Part D, after GUI/Orange (low) in Part C.

## Count

16 items: 16 done (G9-01 to G9-16), waiting on GUI/White's confirmation in R17 Part D.
