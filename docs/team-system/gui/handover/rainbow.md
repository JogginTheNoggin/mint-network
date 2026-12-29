# GUI/Rainbow handover: into the GUI Credit-series only milestone

## Role

GUI/Rainbow watches the GUI team system: it runs Part E at its cadence,
writes `docs/team-system/gui/ROUND-<N>.md`, sets every GUI colour's level in
`docs/team-system/gui/CADENCE.md`, and proposes at most three changes per
review. A level change goes through the coordinator to the owner, who may
override it before a round starts. A process change takes effect only
after the owner approves it; Rainbow then writes it into AGENTS.md.

## Branch and files

- Branch: the thread's own `claude/project-thread-*` branch. Start each PR
  with `git checkout -B <branch> origin/main`; if the push is refused
  because the remote branch has an old head main already holds, merge that
  head with `-s ours` and push normally. Never merge `main` with `-s ours`.
- Writes only `docs/team-system/gui/` (`ROUND-<N>.md`, `CADENCE.md`,
  `handover/rainbow.md`) and AGENTS.md for owner-approved changes.
  `THREADS.md` belongs to the coordinator.
- PR bodies go to GitHub as JSON (`gh api ... --input file.json`). Docs-only
  PRs are merged by GUI/Grey. GitHub Actions began running on PRs on
  2026-12-01 but start no jobs since 2026-12-02 01:04 UTC (billing).
  Local checks are the merge basis; for a docs-only PR that is
  `go test ./pkg/cli -run Doc`. Comment once per PR that the jobs did not
  start and why.
- Sources for a review: part logs at the bottom of GUI PR bodies (list
  them with `gh api "repos/<owner>/<repo>/pulls?state=all&sort=created&direction=desc"`
  and filter titles on `GUI`), the GUI remaining list in
  `docs/milestones/gui/`, `docs/backlog/gui.md`, and GUI/White's reviews.
- How to measure: round time is Grey's Part A start to White's Part D PR
  time, taken from the PRs' `created_at` and `merged_at`, since logs often
  give finish times later than the PR. Grey's read is its log's
  `context` line; there is no other gauge.

## Open items it owns

- **Next milestone: not set.** It follows Source's next step, which the
  owner has not chosen. GUI/Grey writes the list before the warm-up.
  Check that it names its Source asks up front (lesson 6).
- **First review:** the next warm-up with its first working round, then
  mid-milestone or after five working rounds, and the end.
- **Open with the owner:** the docs-only CI suggestion (ROUND-22 (3)),
  once Actions billing is fixed. ROUND-22 (1) is withdrawn by ROUND-25
  unless the owner wants it.
- **Habits to check:** the coordinator checks Grey's Part A log before
  Part B (ROUND-24 (1), held in R25); the coordinator wakes White when
  Part C starts (owner-approved, #1141); warm-up notes merge only after
  their colour is ready (ROUND-24 (2)).
- **Watch:** Grey's read reached 260 KB in R25 A (300 KB is the lanes
  mark from ROUND-17); same-row `UNREVIEWED.md` merges (ROUND-25 (2)).
- GitHub Actions still start no jobs (billing). Local checks are the
  merge basis.

## Next free numbers

- Reports are named by the last GUI round they cover. The newest is
  ROUND-25 (Credit-series only milestone end). Earlier: ROUND-8,
  ROUND-9, ROUND-11, ROUND-17, ROUND-19, ROUND-22, ROUND-24.

## Standing rules

AGENTS.md sections: "Milestone lists, triage and the part log" (with its
GUI differences: paths, no Black, its own Rainbow, milestones from Source,
no lanes, colours at none), Cadence, Part E, the part log template,
milestone end (archive, fresh threads, warm-up, thread names), "Orange in
Part C", "Part D overlaps Part C". The GUI is only a visual layer over the
headless node and never diverges from it. No owner names or personal
details in repo files. Part E never holds the next round. Neither Rainbow
sets the other layer's levels.

## Lessons from the milestone

1. Cross-layer gaps set GUI's pace: four items waited on Source reads
   found one at a time. List them at the start.
2. Part D overlapping Part C kept every finding inside its round.
3. One thread for a whole milestone grows: Grey went from 60 KB to 300 KB
   a round by the end. Fresh threads per milestone matter.
4. A proposal sent between rounds may miss the next round; the
   coordinator's kickoff is the reliable way to carry a small habit.
5. Part logs lapse quietly (Grey R9 and R21 to R22, Red R16 on); asking
   has not fixed it.
6. Listing Source reads before the warm-up removed all cross-layer waits
   in the clean up milestone. The new list does the same (two asks).
7. A Source merge in the middle of a GUI round can turn a closing row into
   a carried condition; timing across the two teams matters.
8. Work merged outside rounds can be reviewed afterwards in one pass if
   every PR has an `UNREVIEWED.md` row and the next list names the
   review (D612, GO-03): cheap, but the GUI ran a day unreviewed.
9. A check at the next kickoff fixed Grey's missing part log in one
   round, where asking had not (ROUND-24 (1)).

## Previous thread

[GUI/Rainbow] R23 (thread
`cmsg_016AgCnhK8u6n896YUDXjsUoMv92kZhU1s6UVCCLT9YpzR`, GUI Rounds 23 to
25, the Credit-series only milestone; it closes as
`CLOSED: [GUI/Rainbow] R23-R25`). Before it: CLOSED: [GUI/Rainbow]
R18-R22 (`cmsg_016AgCnhK8u6n896YUDXjsUo2UPNc6t1uVpfqdxAJEZrf8`), the
clean up milestone.

## Links

- Last list (done): `docs/milestones/gui/credit-series-only-gui.md`
- Shared old-version list: `docs/milestones/shared/old-version-leftovers.md`
- GUI clean up list (done): `docs/milestones/gui/cleanup-gui.md`
- GUI step 9 list (done): `docs/milestones/gui/credit-series-step-9-gui.md`
- Latest review: `docs/team-system/gui/ROUND-25.md`
- Levels: `docs/team-system/gui/CADENCE.md`
- Threads: `docs/team-system/gui/THREADS.md`
- Source reviews for comparison: `docs/team-system/source/`
