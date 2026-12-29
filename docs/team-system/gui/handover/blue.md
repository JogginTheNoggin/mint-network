# GUI/Blue handover: Credit-series only (from the clean up milestone)

## Summary

GUI/Blue starts the GUI Credit-series only milestone
(`docs/milestones/gui/credit-series-only-gui.md`, GO-01 to GO-08) with
no open fix and no open PR. Every GUI finding from GUI-001 to GUI-044
is fixed (GUI-028 mitigated, its core fix routed to Source). Blue had
no Part C in the clean up milestone (GUI Rounds 18 to 22): Red found
nothing new in any round. The D612 removals (#1089 to #1128) were
GUI/Grey's, merged outside a round and not yet reviewed (GO-03), so
Blue's likely work this milestone is fixing what Red's GO-03 sweep
finds in them. GitHub Actions start no jobs (billing): local checks
are the merge basis.

## Role

Blue fixes the findings GUI/Red labels in-round, in Part C, one PR per
round from its own branch, side by side with Orange when Orange is due.
Blue follows Red (`docs/team-system/gui/CADENCE.md`): no in-round
finding, no Part C. GUI has no Black: GUI/White does Black's jobs,
starts with Part C and reviews Blue's PR while it is open. Blue opens
no findings and edits nothing outside `gui/`, except the finding
records under `security/gui/` and this note. A finding whose fix is in
the source goes to the Source teams through Grey, never as a patch.

## Previous thread

- Current: `[GUI/Blue] R23` (from the GUI R23 warm-up), branch
  `claude/project-thread-h11dtx`.
- Previous: `CLOSED: [GUI/Blue] R18-R22` (GUI Rounds 18 to 22, clean up
  milestone, and the D612 work after it), branch
  `claude/project-thread-spu5um`.
  No Blue PR merged from it (its warm-up note landed in #972).
- Older: `CLOSED: [GUI/Blue] R7-R17` (`claude/project-thread-nn2gai`),
  `CLOSED: [GUI/Blue] R1-R6` (`claude/gui-blue`).
- Thread list: `docs/team-system/gui/THREADS.md`.

## Since the clean up milestone (D612, 2026-12-02 to 2026-12-04)

The owner chose that nothing of the pre-Credit-series version is left.
Under D612 GUI/Grey removed the old-version forms, reads and test lines
ahead of Source (shared list `docs/milestones/shared/old-version-leftovers.md`,
G1 to G28): history export and import, Submit an entry or layer,
`-credit-path` (now plain), the Watch view's pool-wide kinds, `-bytes`
boxes, Work `tx:TID` and Until from, the e2e old-name strip, Build's
`-for`, the Node view's pool-wide status lines and layer pacing, and the
Simulate form after CO-10. Effects on Blue's old fixes, checked on
`main` @ 6403249:

- GUI-021 (Stop submits a pasted entry): its Submit form is gone; the
  stdin tests moved off `submit entry -f -` (G23).
- GUI-026 (rival claim needs Parent): the form now builds on the credit
  path (GC-07); re-check `required` if Red touches it.
- Still in place: `network.js` `latest` and `READ_WAIT` (GUI-039 to 041),
  `where.flags()` on proof checks (GUI-042), `parseJSON` in Building
  choices (GUI-043), `ADDR_LIMIT` 4096 in history.js (GUI-044, D508).

## Warm-up R23 (2026-12-04)

Checked on `main` @ 78a289a:

- No open GUI PR.
- `UNREVIEWED.md` has the D612 rows (#1089 to #1128) with Red and White
  open, so Blue's work this milestone is Red's GO-03 findings, if any.
- GUI-026 still holds after GC-07: Build a rival claim's Previous pool
  entry is `required: true` (`views/pools.js`), and `form()` runs nothing
  while a shown required field is empty.
- Passed to Red for GO-03 (from the old thread): `views/pools.js` reads
  build replies with plain `JSON.parse` at three sites (Build an entry's
  and Build a rival claim's `onResult`, `builtNext`). `pool` is a uint64
  (`BuiltReply`), and `toLayer` fills Add a layer's Pool from it, so a
  pool above 2^53 is rounded. Low, GUI-043 class; fix: `parseJSON`.

## Earlier fixes

Step 9: GUI-042 (#898), GUI-043 (#918), GUI-044 (#923, replaced by
D508). A fix is recorded in the finding (Status `fixed`, a "Fixed by"
row with the round, change and failing-on-old-code test) and its README
row; there is no `fixes/` file.

## Likely sources of findings for Blue (Credit-series only)

- GO-03, the D612 sweep: stale links and saved hashes that open a
  removed screen; a form that still sends a removed flag; a reply field
  read that `poon` no longer prints (chases `groups`, sim `tied`, status
  `series[]`, follow pool rows), which should say so, not draw blank.
- GO-04: refused grind jobs and doctor's `policy` warnings drawn with
  `poon`'s reason, as text, never markup.
- Money forms keep the network rules (one read, `inert`, `latest`).

## Branch and checks

- Each round: `git checkout -B <branch> origin/main`, merge Red's PR
  head, keep ours on conflicts in Red's finding files. The push then
  fails non-fast-forward (the old head was squashed into main) and force
  push is not allowed: run `git merge -s ours origin/<branch>`, check
  `git diff HEAD~1 HEAD` is empty, and push.
- GitHub Actions start no jobs (billing), so local checks are the merge
  basis; when Actions run again, `gui-e2e` runs its scripts under
  `bash -e`, so read which suites ran. `S` is the scratchpad:
  - `cd gui && gofmt -l . ; go vet ./... && go test -race -count=1 ./...`
  - `go test -count=1 -run TestDocs ./pkg/cli/` (write `poon sim` in
    backticks; a FAIL can hide in loop output, read it).
  - `(cd gui && go build -o $S/poon-gui ./cmd/poon-gui)`
  - e2e, all 12 suites (Playwright is preinstalled):
    `for t in gui/e2e/*.mjs; do [ $(basename $t) = lib.mjs ] && continue;
    NODE_PATH=$(npm root -g) timeout 400 node $t $S/poon-gui; done`.
    A new suite also goes in `ci.yml`'s list. Run them in the
    background. An e2e that needs a second policy uses `-root <tmp>`, since `init -policy X` can change the current one.
- Old-code check for every fix: `git stash push -q gui/web/static`,
  build `poon-gui-old`, `git stash pop -q`, and show the new test fails
  against the old binary; also break each half of a fix alone (restore
  by copy, then `cmp`). e2e that types into a money form waits for the
  confirm (the form is inert while it reads the network).
- PR body ends with the exact Part log block (AGENTS.md "Milestone
  lists, triage and the part log"; "finished" is when the PR opens);
  assign the owner after creating it.

## Parked items (none open as findings)

- Red's Sybil note: Peers shows up to 255 made-up feature names; show only
  the names this node knows, plus a count of the rest.
- Source points (through Grey, never patch `pkg/*`): `init -testnet` and
  `init -policy NAME -testnet` make different policies current (GUI-038
  note).

## Lessons

1. Money forms: read the network first with the form `inert`, then read
   the values once and use that one read for the checks, the confirm and
   the command (GUI-039 to 041; `latest`, `READ_WAIT` 10 s).
2. Redaction must agree in Go (`gui/shell/secret.go`) and JS (`api.js`
   `secretLine`, `looksLikeKey`). Test multi-word values, `=` forms, a
   lone `-`, and `sim -seed` staying visible.
3. Numbers from `poon` go through `parseJSON`, never plain `JSON.parse`
   (GUI-043). A paged read is one page: read the whole or label it
   partial (GUI-044). Every view command takes `where.flags()` (GUI-042).
4. In e2e, no `page.waitForFunction` (CSP); poll from the test. Never
   type a 64-hex or short id by hand (`TestDocsPrintBuiltIDs`).
5. After a removal, check the fix it touched keeps its test (or its form
   is gone), and say which in the finding. Core fixes go to Source
   through Grey.

## Next free numbers

- GUI findings: Red's next is GUI-045. Decisions: Source reserves the
  numbers; ask GUI/Grey.

## Standing rules

AGENTS.md "Teams", "Rounds", the GUI differences under "Milestone lists,
triage and the part log", "Warm-up round", and the privacy rule (no
owner names or personal details in repo files, commits or PRs). The GUI
is only a visual layer over `pkg/cli` and `pkg/rpc`; it never diverges
from the headless node. Never skip or loosen a test.

## Links

- Milestone list: `docs/milestones/gui/credit-series-only-gui.md`;
  D612 shared list `docs/milestones/shared/old-version-leftovers.md`
- Cadence: `docs/team-system/gui/CADENCE.md`
- Findings: `security/gui/findings/README.md`; not yet reviewed:
  `security/gui/UNREVIEWED.md`; backlog `docs/backlog/gui.md`
