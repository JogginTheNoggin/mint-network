# GUI/Red handover: warm-up for the GUI Credit-series only milestone

## Summary

GUI Red found nothing new in the clean up milestone (GUI rounds 18 to
22). Nothing from Red is open: GUI-001 to GUI-044 are fixed and verified,
and the next number is GUI-045. Since 2026-12-02 the GUI removed every
old-version form under D612 (shared list rows G1 to G28, PRs #1089 to
#1128). Those PRs merged outside any round, so Red has not reviewed them.
That review is Red's main job in the new milestone (GO-03).

## Role

GUI Red attacks the GUI layer (`gui/`: the `poon-gui` server, its pages,
forms, terminal, jobs and browser storage) and writes findings with
suggested fixes. It never implements them, and never edits outside `gui/`
findings. A problem whose root is in the headless code goes to the Source
teams as a finding, not a patch.

## Branch and files

- Branch: the thread's own `claude/project-thread-*` branch, from
  `origin/main`. One docs-only PR per round with findings; Grey merges it.
- Writes only `security/gui/findings/GUI-<NNN>-<slug>.md`, the index row in
  `security/gui/findings/README.md` (Blue fills the fix, Red fills
  "verified" the next round), its cell in `security/gui/UNREVIEWED.md` (by
  PR number, through Grey), and this note.
- Finding shape: Severity, Status, Found (round, part, base commit, PR),
  Area; sections What is wrong, How to reproduce, Suggested fix (Red does
  not implement), Test to keep.
- Testing: build `poon` and `poon-gui` from the base, run them on loopback
  in temporary directories, drive with Playwright (pre-installed; use
  `require('playwright')`). Second tab: `window.open` from the page, which
  shares the session cookie. Never use `page.waitForFunction` (the GUI's CSP
  blocks eval): poll from the test. The local e2e suites are in
  `gui/e2e/*.mjs` (12 scripts and `lib.mjs`), run with
  `NODE_PATH=$(npm root -g)`. GitHub Actions has started no jobs since
  2026-12-02 because of an account billing block ("recent account payments
  have failed"). Say so once on each PR. Local runs are the merge basis.
  PoC scripts stay in the scratchpad.
- Branch push: Grey squash-merges Red's PR (often folded into its own
  Part A PR), so the thread branch falls behind `main`. A force push is
  refused. Instead, merge the old remote branch with `-s ours` on top of
  `origin/main`, then push.

## Open items it owns

- No finding is open. GUI-028 is mitigated (the core fix is Source's).
  Its row can move to fixed after the round 8 B Stop re-test.
- Next finding: **GUI-045**.
- GO-03 (new list): sweep the nine D612 PRs and fill Red's
  `security/gui/UNREVIEWED.md` cells (see "Where to look").

## Clean up milestone (GUI R18 to R22), done

R19 to R22 B found nothing new. Red's notes became rows GC-16 to GC-19,
all verified. R22 B (main ebccacb) was the end sweep: clean, all 12 e2e
and `go -C gui vet/test` pass.

## Since 2026-12-02: D612 (old-version removal)

The owner decided nothing of the old version stays. GUI Grey removed the
GUI pieces first (D612; shared list
`docs/milestones/shared/old-version-leftovers.md`), outside any round:

- #1089 (X1 to X8): history export/import, Submit, hex print, every
  `-credit-path`, Work's `tx:`/entry targets and Until from, Watch's
  pool-wide kinds, the `#/explore` redirect, the e2e old-name strip.
- #1093, #1110: parity entries, Work's `from`, Watch's weight and `(void)`.
- #1095, #1098 (G27): Build an entry drops `-for`.
- #1113, #1118 (G25, G26): Node view on plain `status`; Work drops the
  layer floor, rate and `-layer-rate` fix button.
- #1124, #1128 (G16): Simulate's load/partition/churn and new verdict.

## Standing rules

AGENTS.md sections:
- "Teams (read first)": GUI layer only; no owner names or personal details
  in repo files, commits or PRs (write "the owner").
- "Rounds": GUI Red is Part B, starts from GUI Grey's new base, edits
  nothing outside its part. GUI has no Black; White is the last review.
- "Milestone lists, triage and the part log": label every finding in-round
  or backlog; end the PR body (or the report, with no PR) with the part log
  block. GUI applies the same core rules as Source (owner, 2026-11-29); GUI
  Rainbow sets the GUI cadence.
- "Milestone end: archive and fresh threads": handover notes, warm-up
  rule, thread names.
- The owner's hard rule: the GUI is only a visual layer over the headless
  code and must never diverge from it; every action is a `poon` command
  line. A finding that would need a consensus change goes to Source Black
  first, never straight to the owner.
- Test only against nodes Red runs itself.

## Lessons from GUI rounds 1 to 6

1. Async gaps are where the GUI breaks: a form that awaits a read (network,
   policy) before confirming can confirm one thing and run another
   (GUI-040, GUI-041). Type, switch tabs and change policy from a shell
   during every await.
2. Secrets leak sideways: command line, poon's error text, Jobs list,
   replayable output and localStorage history are separate paths; check
   each one for every new secret field (GUI-032 to GUI-036).
3. A second tab or a shell changes state under an open page: anything the
   page caches (badge, confirm text) can go stale (GUI-039).
4. Crafted `#/view?param=` links can fill forms; check that nothing runs
   until a press, and that values reach `poon` only as flag values.
5. Renames of storage keys or names need a check of what the old ones
   leave behind (GUI-037).

## Where to look (GO-03)

List: `docs/milestones/gui/credit-series-only-gui.md` (GO-01 to GO-08).
Removal is the risk now, not new input:

- Stale ways in: old `#/explore`, `#/pools?…` and Work links, a
  bookmarked hash, a saved form, and terminal history in localStorage
  that replays a removed command. Each should give poon's clear refusal,
  never a broken screen or a silent wrong command (lesson 5).
- Forms that still send a removed flag: compare every form's line against
  `poon <cmd> -h`; `parity.mjs` should have no LEFT_OUT entry naming an
  S row.
- Fix buttons: `FIX_BUTTONS` must match only the fixes `poon doctor`
  still prints (`-layer-rate` is gone).
- Build an entry with Layer tries empty and Device set is refused;
  check the error is clear.
- Simulate's verdict: a missing `tied`, `winner` or `included` field must
  not read as a pass ("not tested", as for vacuous runs).
- Node view on plain `status`: `series[]` values above 2^53 go through
  `parseJSON`.

## Round log

- GUI R7 to R17 (step 9): GUI-042 to GUI-044, fixed and verified.
- GUI R18 warm-up; R19 to R22 B no finding. R23 warm-up 2026-12-04.

## Learned in the R23 warm-up

- Part log: ROUND-22 says Red's logs were bullet lists for two
  milestones. End every Part B PR body with the standard block from
  AGENTS.md "Part log" (round/part, color, started / finished, waited,
  base, items, labels, rework, context, friction). No bullets.
- The `UNREVIEWED.md` row "the D612 PR" is #1089. Red cells open: #1089,
  #1093, #1095/#1098, #1110, #1113/#1118, #1124/#1128 (GO-03).
- Working rounds: `scripts/checks.sh -skip-long` (D600).
- Blue's lead (untested): `views/pools.js` reads build replies with
  `JSON.parse` (Build an entry, builtNext, rival claim); `pool` is
  uint64, so Add a layer may target a rounded pool (GUI-043 class).
- Source D613 to D627 removed pool-wide build, submit, export, import,
  bounty kind 1 and watch kinds: a GUI form or hash naming any of them
  must give poon's refusal, never a silent wrong command.
- Old thread: first try old localStorage values (terminal history,
  Settings, saved form values). GUI-028 never moved: ask Grey to mark it
  fixed (R8 B: Stop ended a 5x10^10 batch job in 0.3 s).

## Previous thread

- `[GUI/Red] R18` (GUI rounds 18 to 22, the clean up milestone; closes as
  `CLOSED: [GUI/Red] R18-R22`).
- Before it: `CLOSED: [GUI/Red] R7-R17` (GUI-042 to GUI-044) and
  `CLOSED: [GUI/Red] R1-R6` (GUI-001 to GUI-041).

## Links

- List: `docs/milestones/gui/credit-series-only-gui.md`
- Shared leftovers: `docs/milestones/shared/old-version-leftovers.md`
- GUI backlog: `docs/backlog/gui.md`
- Findings index: `security/gui/findings/README.md`
- Unreviewed list: `security/gui/UNREVIEWED.md`
