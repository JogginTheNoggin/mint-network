# GUI/White handover (written at the clean up milestone end, for Credit-series only)

Summary: GUI/White checks compatibility and releases for the GUI and
does Black's GUI jobs (agrees done tests, confirms rows and the
milestone, Part D from Part C), at level high, locked. The GUI clean
up milestone (GC-01 to GC-19) was confirmed in GUI R22 D (ROUND-22,
#1001) with one carried condition, C-G2, which #1089 then closed. The
next GUI milestone is **Credit-series only**
(`docs/milestones/gui/credit-series-only-gui.md`, GO-01 to GO-08):
review the D612 removal work merged outside rounds, two backlog items,
records. R23 was the warm-up (section below).

## Role

Checks that GUI changes keep settings, browser storage, `/api/` shapes
and the `poon` replies the screens read working, that the GUI never
diverges from the headless node, and release readiness. Suggests to
GUI/Grey; never edits code or merges. Under W-51 and D612 there is no
pre-Credit-series version left to stay compatible with: "older node"
now means an older Credit-series build only.

## Branch and files

- Branch: the thread's own `claude/project-thread-*`. For each review:
  `git checkout -B <branch> origin/main`, then `git fetch origin <branch>`
  and `git merge -s ours FETCH_HEAD` (old head only) so the push is a
  fast-forward; never force.
- Reviews: `docs/white/gui/ROUND-<N>.md` on GUI's count (ROUND-8 to
  ROUND-17 were step 9; ROUND-32 to 41 are the older count). Checklist
  and verdicts in `docs/white/gui/README.md`; gaps G1 to G8 in
  `BASELINE.md`. PR body ends with the Part log; finish time = when the
  PR opens.
- Checks: `go -C gui vet ./...`, `go -C gui test -count=1 ./...` (`-race`
  at milestone end), `GOOS=windows|darwin go -C gui build`, `go test
  ./pkg/cli -run Doc`, then build `poon-gui` and run every
  `gui/e2e/*.mjs` except `lib.mjs` with `node <script> <binary>` (the
  built-in Playwright). A Blue fix: test the
  merged tree in a worktree (`git worktree add --detach`, merge the SHA,
  not `FETCH_HEAD`).
- **CI:** since 2026-12-02 Actions start no jobs (billing); a 0-step job
  is no result, local checks are the record. If they run again, also read
  `gui-e2e` (`gh api repos/{owner}/{repo}/commits/{sha}/check-runs`): it
  runs under `bash -e`, so red says nothing about later scripts. `pkg/p2p`
  timing failures in `test` are Source's.
- The docs test refuses a nonexistent `poon` flag, even in a review.

## Since GUI R22 (2026-12-02 to 2026-12-04)

- **R22 D review (#1001)** confirmed the clean up milestone and carried
  C-G2 (GB-04/05); merged 2026-12-04 (43297a0).
- **D612 (GUI/Grey, 2026-12-03):** nothing of the old version is left;
  the GUI removed every old-version piece ahead of Source on the shared
  list (`docs/milestones/shared/old-version-leftovers.md`, G1 to G28 all
  done) in #1089, #1093, #1095, #1098, #1110, #1113, #1118, #1124, #1128,
  merged outside any round and unreviewed (one UNREVIEWED row each).
- **ORANGE-033** (Node view read every pool's status) is answered by
  Source CO-12d: `status` lost `pools[]` and `-counts` (D621). White's
  compat terms on it lapse with it (GO-06).
- **S11** became GB-22 (`-followed` filter); `pools -credit-path` is gone
  and plain `poon pools` is the credit path now (GO-05).
- Old-name items are all done (C-G1, CU-09, #1089); S7 closed.

## Warm-up R23 (2026-12-04, read-only checks on `main` @ 78a289a)

- GO-01 and GO-02 greps (`until_from|untilFrom|tx:TID` in `gui/web`;
  `OLD_NAMES|dropOldNames|newNamesOnly` in `gui`) find nothing. The 12
  e2e still need running in Part D.
- Milestone-2 replies: no GUI file reads chases `groups` (Chases panel
  runs `poon chases`, names `disk_wait_since`); Simulate reads `tied`
  (`views/crypto.js` simVerdict); Node view runs plain `status`
  (`series[]`, #1113). Still to check in Part D: each shows empty, not an
  error, when a field is missing; `follow` pool rows (D621 kept `pool`,
  `first_serial`, `last_serial`).
- UNREVIEWED rows for the nine PRs: lines 45 to 50; White cell open in all.
- Open Source PRs #1137 to #1141: none touches `gui/`.
  #1141 AGENTS.md: lanes-paused note, CI-stopped wording, long-check
  steps rerun after a container restart (owner, ROUND-106 proposal 3).
- GUI Rainbow ROUND-22 proposal 1 (White's Part D lists parts whose PR
  lacks the standard log block) waits on the owner; Rainbow asked.
  Until approved, White only notes missing logs in its own review.

## Credit-series only milestone: what White checks

- **First working round's Part D:** agree GO-01 to GO-08's done tests.
- **GO-01** (CO-08 gone from the Work view) and **GO-02** (C-G2: no
  `OLD_NAMES`, `dropOldNames` or `newNamesOnly` in `gui/`, nothing
  rewrites poon's answers): confirm with the greps in the done tests and
  all 12 e2e.
- **GO-03 (White's part):** every `parity.mjs` `LEFT_OUT`,
  `LEFT_OUT_CHOICES`, `LEFT_OUT_SUBS` and `TERMINAL_ONLY` entry names a
  reason that is still true (none names a Source removal row); no
  `/api/` shape or saved browser key changed without a note; saved
  links to removed screens (`#/explore`, Export/Import, Submit) land
  somewhere sensible, not a blank page. Fill White's nine cells.
- **Reply changes in milestone 2** the GUI reads: chases `groups`, sim
  `tied`, status `series[]`, follow pool rows. Check each view reads
  them and shows empty, not an error, when a field is missing.
- **GO-04:** refused grind jobs and doctor's `policy` warnings show
  poon's own reason text from JSON, never parsed from human output.
- **GO-08 / milestone end:** full set on the last round's commit,
  `-race` included; Orange (low) first; say what Source may drop or must
  keep.

## Open items White owns

- **Before the tag (release milestone):** S6 / W-37 (Linux `poon-gui`
  dynamic, follow Source's pick), W-38 (licence notices in `poon-gui`
  archives), G8 (full GUI check set on the tagged commit, plus an
  Actions run only if its jobs ran steps), G7 (GUI group in CHANGELOG),
  the GUI guide's download steps (dated cell in UNREVIEWED). G3
  documented; G5, G6 after the first release.
- **Backlog:** S10 (a form for `poon batch new -next`).

## Next free numbers

- S14, G9, C-G3. ROUND-24: GO-07, 08 left.

## Standing rules

- AGENTS.md "Milestone lists, triage and the part log" (GUI
  differences: White does Black's jobs, high, locked) and "White
  reviews (Part D)". Source/White is primary on shared release items.
- Say plainly in every Part D what Source may now drop (old names,
  subcommands, flags) and what it must keep; Source waits on it.
- Flag any GUI arithmetic or matching over `poon` output, or reading
  `poon`'s human text: ask Source for the JSON field instead.
- A Blue fix that carries Red's finding files conflicts after Red's
  squash merge (#898): tell Grey to merge it alone.
- No owner names, personal details or model names in repo files,
  commits or PRs.

## Lessons (R7 to R22)

1. A guard that rewrites `/api/run` misses jobs and streams: check
   every read path, not just the common one (C-G1).
2. Ask Source for the whole figure rather than accept GUI sums or
   lookups (S8, S9): both closed once Source printed the field.
3. Confirm a feature together with its in-round fix, and name the PR
   that must merge with it (GUI-042, 043, 044).
4. Before clearing Source to drop something, grep every caller in
   `gui/web/static`, including reads inside views, not just forms.
5. RPC-only reads wait for a CLI command; the GUI never gets a second
   path (G9-06, G9-07, G9-13).
6. A job with zero steps is no CI result: say so once per PR, check
   locally.
7. A review PR left open is lost: name it in the next note and ask Grey
   to merge it (#1001).

## Previous thread

`[GUI/White] R18` (GUI R18 to R22, the clean up milestone), closed as
`CLOSED: [GUI/White] R18-R22`. Current thread: `[GUI/White] R23` (from
the R23 warm-up). Older: `[GUI/White] R7` (R7 to R17), and R32 to R41
(older count).

## Links

- GUI list: `docs/milestones/gui/credit-series-only-gui.md`; shared
  list `docs/milestones/shared/old-version-leftovers.md`
- Latest review: `docs/white/gui/ROUND-22.md`
- Decisions: D612 (GUI first), D613 to D621 (Source milestone 2)
