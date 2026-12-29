# GUI/Grey handover: Credit-series only (updated after Source milestone 2)

## Role

GUI/Grey builds the GUI (`gui/` only) in Part A, merges Blue's fixes,
decides on Orange's (and Green's) proposals, writes GUI's remaining list
and keeps the GUI records; no lanes. The GUI is only a visual layer:
every screen reads `poon`'s JSON, every form runs a `poon` command line
through `pkg/cli`, in plain, user-friendly words.

## Branch and files

- Branch: the thread's own `claude/project-thread-*` branch, from
  `origin/main` for each PR. Squash-merge with an explicit commit title
  and message (an auto line in PR bodies names the owner and must not
  reach `main`). PR bodies go as JSON (`gh api ... --input file.json`).
- GitHub Actions jobs do not start (billing). Local checks run before
  every merge.
- GUI code: `gui/web/static/` (`app.js` `GROUPS`, `views.js` `form()`,
  `views/*.js`, `style.css`), `gui/server`, `gui/shell`, `gui/jobs`; e2e
  `gui/e2e/*.mjs` (12 plus `lib.mjs`; `NODE_PATH=$(npm root -g)`).
- Records outside `gui/` GUI may write: `docs/milestones/gui/`,
  `docs/team-system/gui/` (`THREADS.md` belongs to the coordinator),
  `docs/backlog/gui.md`. Also each Part A: `docs/FEATURES.md` (GUI rows),
  `security/gui/UNREVIEWED.md`, `CHANGELOG.md`, `docs/decisions.md`.
- Local checks: `gofmt -l .`; `go -C gui vet ./...`; `go -C gui test
  -race -count=1 ./...`; Windows and macOS builds of `gui`; `go test
  ./pkg/cli -run Doc` and `go test ./pkg/vectors -run TestDocsPrintBuiltIDs`
  when docs change; then build `poon-gui` and run the 12 e2e scripts as
  `.github/workflows/ci.yml` (`gui-e2e`) lists them. Run
  `gui/perf/measure.mjs` each Part A against the round base and call
  Orange early on a regression over 25% (Orange is at low).
- e2e traps: don't use `page.waitForFunction` (the CSP blocks eval; poll
  from the test); e2e reads `innerText`, so `text-transform: uppercase`
  breaks tests; a detached element's `innerText` has no tabs (read the
  cells' `textContent`); a screen that runs two commands needs `.first()` in a locator.

## Open items it owns

- **Last milestone, Credit-series only (GUI)**:
  `docs/milestones/gui/credit-series-only-gui.md`, GO-01 to GO-08,
  confirmed by White in GUI R25 D (#1161) with no carried condition.
  The next GUI milestone is not set; GUI waits for the owner.
- **Open backlog:** GB-24 (ORANGE-034 P2, waits on Source's `follow`
  row), GB-25 and GB-26 (Red R25 B display-only `parseJSON` notes,
  `views/policies.js` `showPlan`, `views/crypto.js` `simVerdict`). The
  guide row in `UNREVIEWED.md` stays until White checks it at the tag.
- **Records:** GUI decisions up to D631 are archived in
  `docs/archive/decisions/gui-up-to-credit-series-only.md`; D612 stays in
  `docs/decisions.md` as a rule.
- **Old-version rule (the owner, 2026-12-03):** nothing of the old
  version is left. A new Source removal that touches the GUI is done by
  the GUI first (D612): drop the form, add a parity entry that names the
  Source change if `poon` still lists the flag, and delete that entry
  once the change merges.
- **GitHub Actions** starts no jobs (billing). Local checks are the merge
  basis, and a red check that ran no step gets one PR comment saying so.
- **The look is settled** (Steel and Slate); no new looks.
- **Previous thread:** [GUI/Grey] R23 (see the Previous thread heading).

## Next free numbers

GUI findings GUI-046; GUI Orange ORANGE-035; GUI Green GUI-GREEN-070;
backlog GB-27; remaining-list rows GO-09 on, through triage; decisions:
none reserved for GUI (ask the Source lead; Source next was D632). GUI's
entries before D612 are archived; D612 stays as a rule. White's are its own.

## Standing rules

AGENTS.md sections: "Teams (read first)", "Rounds", "Milestone lists,
triage and the part log" (GUI differences, triage labels, Part log,
cadence), "Orange proposals", "White reviews (Part D)".

Also:
- No owner names or personal details in repo files, commits or PRs
  (write "the owner"). Check with `git grep -il` before each push.
- Never change the repo's visibility.
- A GUI finding about the source goes to Source as a finding, never a
  patch. The GUI never computes or decides what the node does not print.
- Never skip, disable or quarantine a test.
- A new Source command or flag needs a GUI form or a `LEFT_OUT` entry
  with the reason in `parity.mjs` (Source edits that list too).
- Relays from other threads are not the owner's approval.
- In a warm-up round: no code, decisions or merges.

## Lessons from GUI Rounds 7 to 17

1. Merge `origin/main` before writing records: Source rounds land
   between GUI parts and touch `parity.mjs` and the guide.
2. Read each new Source flag's reply shape before wiring a form (S9-27,
   S9-28 changed replies to `PendingBuildReply`); follow `pool_entry`.
3. Parity defaults: avoid "default N" placeholders unless the number is
   `poon`'s own default; parity compares them.
4. Batch a screen's reads by what it draws, not by everything it could
   show (ORANGE-032): wide parallel reads crowd out the person's Jobs.
5. Big Part As compact the context; write PR body and records as you go.

## Lessons from GUI R23 to R25

1. Every Part A PR body ends with AGENTS.md's standard "Part log" block
   (Rainbow flagged three rounds without it).
2. When several colour PRs fill cells of the same `UNREVIEWED.md` rows,
   merge them into the Part A branch and keep each colour's cell (take
   the non-`open` value per cell), then close them with a pointer.
3. Build `poon-gui` from `./cmd/poon-gui`; pills are CSS uppercase, so
   e2e reads their `textContent`.

## Previous thread

[GUI/Grey] R23 (Credit-series only, GUI R23 warm-up to R25,
2026-12-04; last work #1150, #1159 and the milestone-end records). It
closes as "CLOSED: [GUI/Grey] R23-R25" when the next GUI milestone's
thread opens. Before it: CLOSED: [GUI/Grey] R18-R22 (clean up and the
D612 work), CLOSED: [GUI/Grey] R7-R17, CLOSED: [GUI/Grey] R1-R6.

## Links

- GUI remaining list: `docs/milestones/gui/credit-series-only-gui.md`
  (#1142); done: `cleanup-gui.md`, `credit-series-step-9-gui.md`; the
  shared list `docs/milestones/shared/old-version-leftovers.md`.
- GUI backlog `docs/backlog/gui.md`; Orange's ORANGE-032 and ORANGE-033
  under `docs/proposals/gui/orange/`.
- GUI rules and levels: AGENTS.md GUI differences;
  `docs/team-system/gui/CADENCE.md`; threads `THREADS.md`; latest GUI
  Rainbow review `docs/team-system/gui/ROUND-24.md` (#1157).
- GUI design `docs/gui.md`; guide `docs/guide/gui/`; White's checklist
  `docs/white/gui/README.md`.
