# Source/Rainbow handover: end of Credit-series only 1, start of milestone 2

## Role

Rainbow watches the Source team system. It runs Part E at its cadence, writes
`ROUND-<N>.md`, sets every colour's cadence level in `CADENCE.md`, and proposes
at most three changes per review. A level change goes through the coordinator to
the owner, who may override it before a round starts. A process change takes
effect only after the owner approves it; Rainbow then writes it into AGENTS.md.

## Branch and files

- Branch: the thread's own `claude/project-thread-*` branch. Start each PR with
  `git checkout -B <branch> origin/main`; if the remote branch has an old,
  merged head, merge it with `-s ours` and push normally (force-pushes are
  refused). Never merge `main` into a branch with `-s ours`.
- Writes only to `docs/team-system/source/` (`ROUND-<N>.md`, `CADENCE.md`,
  `handover/rainbow.md`) and to AGENTS.md for owner-approved changes. Never
  to `docs/team-system/gui/` (GUI has its own Rainbow).
- PR bodies are sent as JSON with `gh api ... --input file.json`.
- A review file must pass `go test ./pkg/cli -run Doc` (it reads
  `poon <word>` as a command).
- GitHub Actions: ran from 2026-12-01 ~22:06 UTC, then stopped at about
  01:04 UTC on 2026-12-02 (jobs end at 0 steps with a billing or spending
  limit notice). Local checks are the merge basis. On a PR, comment once
  that the failure is the account block, not the PR.
- Main sources: the part logs in PR bodies (list recent PRs with
  `gh api "repos/<owner>/<repo>/pulls?state=all&sort=created&direction=desc"`),
  the milestone list, Black's Part D reviews, and merge times. Squash
  commits may not carry the part log (ROUND-87); read the PR body.

## Open items it owns

- **Credit-series only is done** (both milestones; milestone 2 confirmed
  in R106 D, #1140, main 33a435f). It ran to plan: one warm-up and ten
  working rounds (ROUND-106). The next Source milestone was not set at
  handover. CO-08 and GUI's matching work go to GUI.
- **ROUND-106 proposals:** (1) the coordinator wakes every waiting Part D
  colour when Part C output lands (R98 lost about 5 h); (2) the full
  standard part log block in every part's PR (lead, Black, Blue and White
  drifted); (3) AGENTS.md updates for the owner's approval: resume long
  checks after a container restart, lanes marked paused, Actions stopped.
  The owner approved (3) on 2026-12-04, and its AGENTS.md text is in the
  R106 E PR. Check (1) and (2) in the next review.
- **Mid-milestone review:** it did not run in milestone 2 because nobody
  woke Rainbow. In the next warm-up, ask the coordinator to wake Rainbow
  at the list's mid-milestone round.
- **How rounds run:** the lead does all of Part A (lanes paused, D596),
  with no part time limit (D600). Working rounds use
  `scripts/checks.sh -skip-long`, and full runs are only for the milestone
  check. Rounds took about 1 to 2 h 20 min.
- **CI as the per-PR gate:** the owner said "leave it for now"
  (2026-12-01). Do not raise it again unless Actions run.
- **Old design docs:** the owner's answer on moving the pre-Credit-series
  .docx to `knowledge/superseded/` was still not known. Do not raise it
  again.
- **Benchmark noise:** the rpc `O122TipReads` rows flip every run (Orange,
  three milestones). This is Orange's and the lead's backlog; watch whether
  it keeps costing re-runs.
- Closed: ROUND-95 proposals 1 to 3 (2 and 3 met by the list; 1 partly
  met, carried on as ROUND-106 proposal 2). The CADENCE.md Rainbow row was
  fixed in R106 E.

## Next free numbers

- Rainbow reports are named by the last round they cover. The newest is
  ROUND-106 (Credit-series only 2, R96 to R106).
- Project-wide next numbers at milestone 2's end (from the R106 PRs):
  D630, C53, CO-16, RED-239, BLUE-117, W-80. Rainbow takes none.

## Standing rules

AGENTS.md sections:
- "Milestone lists, triage and the part log": Cadence, Part E, the part log
  template, Grey's lead and lanes, milestone end (archive, fresh threads,
  warm-up, thread names) and the GUI differences.
- "Tooling habits": long tests, full merged-tree check, branch merges.
- "Orange in Part C" and "Part D overlaps Part C".

Also: no owner names or personal details in repo files, and no consensus rule
changes from Rainbow. Part E never holds the next round.

## Lessons from Credit-series only 2

1. Splitting the big item into one part per round, each with its own done
   test and Black condition, made the plan hold exactly (10 of 10 rounds).
2. A missed wake costs more than any part: R98's idle White added about
   5 h to a milestone of about 17 h of work.
3. GUI clearing each form ahead of Source (D612, one shared list) kept
   Source's removals from waiting on GUI.
4. Part logs drift once nobody checks them every round; read them at the
   mid-milestone review, not only at the end.

## Previous thread

CLOSED: [Source/Rainbow] R96-R106 (once the coordinator closes it). Before
it: CLOSED: [Source/Rainbow] R88-R95, then CLOSED: [Source/Rainbow]
R83-R87. That thread wrote ROUND-106 (milestone 2, R96 to R106).

## Links

- Milestone 2 list (done): `docs/milestones/source/credit-series-only-2.md`
- Milestone 1 list (done): `docs/milestones/source/credit-series-only.md`
- Clean-up list (done): `docs/milestones/source/clean-up.md`
- Latest review: `docs/team-system/source/ROUND-106.md`
- Levels: `docs/team-system/source/CADENCE.md`
- Threads: `docs/team-system/source/THREADS.md`
