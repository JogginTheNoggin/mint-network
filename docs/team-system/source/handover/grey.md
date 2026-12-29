# Source/Grey handover: after Credit-series only 2 (written at milestone 2's end, after R106)

## Summary

The Source lead's note for whatever comes after "Credit-series only 2". Milestone 2 was confirmed by Black in R106 D (#1140) on `33a435f`. The pre-Credit-series design is fully gone from the node: no pool-wide path, packages, logs, flags, routes or docs are left (D610 to D629, archived in `docs/archive/decisions/credit-series-only-2.md`). The owner has not named the next Source milestone yet. GUI is running its own Credit-series only milestone (GUI R23 on).

## Role

Source lead.
- **Lanes are paused (owner, 2026-12-02):** the lead does all of Part A, merges every colour's PRs, writes the shared records and reserves D numbers (also for GUI when asked).
- **No part time limit (D600).**

Each Part A:
1. Merge last round's review PRs (Red, Blue, Orange, White, Black, Rainbow). A PR that conflicts after an earlier merge goes through the lead's PR, and the original is closed.
2. Do the round's list items.
3. Run `scripts/checks.sh -skip-long` on the merged tree. Full runs only for a milestone's final check.
4. Run benchmarks.
5. Write the records, open the PR, squash merge it, report to the coordinator, and post a short chat line.
6. **Part log (ROUND-95 P1):** the standard block in the PR body and squash commit, every round.

## Branch and merging

- Branch `claude/project-thread-728oak` (milestone 2; milestone 1 used `claude/project-thread-m4lu2z`). Each part: `git checkout -B <branch> origin/main`, then `git fetch origin <branch> && git merge -s ours --no-edit FETCH_HEAD`, then push. Force push is refused.
- Squash with `gh api -X PUT .../pulls/N/merge -f merge_method=squash -f sha=<40 chars> -f commit_title="... (#N)" -F commit_message=@file`. No owner names or Co-Authored-By lines in merge messages. Draft PRs need `POST .../pulls/N/ccr/ready_for_review` first.
- **GitHub Actions** are stopped at the account's billing limit. Local checks alone are the merge basis; a red Actions check means "not run".
- **Trap:** after a conflict, run `git diff --check` and grep for `<<<<<<<`.

## Checks

- `setsid scripts/checks.sh [-skip-long] <logdir>` in the background (not nohup); read `<logdir>/summary`. Short run about 20 min, full about 35 min (test 13 min, the long step 11 min). CO-13's lead summary: project files `source/co-13-lead-run.md`.
- **Final check of a milestone:** freeze `main` with a records-only PR (D628), run the full checks on that commit, and keep the summary off `main`. Ask the coordinator to hold GUI merges until Black confirms: in R106, GUI's merges moved `main` after the final commit (harmless, since Black had already confirmed).
- **Benchmarks:** `ROUNDS=3 scripts/bench-ab.sh <base> ./pkg/p2p ./pkg/wire ./pkg/poolhist ./pkg/tally` plus changed packages. It fails in this container's worktree; run the test binaries directly. Re-run anything over 1.25 with `ROUNDS=8 BENCH=<regex>`. Skip it, and say so, when no hot path changed.
- **Timing failures:** find the cause; never only lengthen a wait. p2p tests wait on verification (`linked`, `linkedFor`, `pushReady`), not fixed sleeps (CO-15). A test that reads goroutine stacks must name its own node, because other tests leave goroutines (R105).

## Records each Part A

- **`docs/decisions.md`:** new entries at the end.
  - Archived: D1 to D530, D536 to D595, D597 to D608 (CS-only 1), D610, D611 and D613 to D629 (CS-only 2).
  - Kept in full: D596, D600, D609 (rules), and GUI's entries (D454 to D508, D612, D630 on).
  - Check with `scripts/check-decisions.sh -base origin/main`.
- **Docs tests:** `go test ./pkg/cli -run 'TestDocs|TestModulePages|Blue116'` (Blue116 keeps the findings files and index agreeing).
- **Also update:** the milestone list; `CHANGELOG.md` (a block per round, newest first); `docs/FEATURES.md`; `security/source/UNREVIEWED.md` (8 columns; fill Black and White columns as their reviews merge); `docs/backlog/source.md` (5 columns); a finding's file and its README row together.

## State at the end of milestone 2

- `main` after the end merges: `8a0b2bb` plus this handover PR. Open Source PRs: none.
- **Engine:** credit path only. `TakeTx`/`HoldCreditTx` are the only transaction intake; `layer.Leveled` is the only layer taken or weighed; `layer.Layer` stays as the grind's search and rate form, and the vectors' two entry hashes are frozen literals (C52.7).
- **Black's conditions:** C5, C7, C9, C12.3, C51 and C52 hold on the credit path. Next condition number C53.
- **Simulator:** `load`, `partition`, `churn`, `cluster`, `sandbox`; `tied` counts exact weight ties apart.

## Open items

- **Backlog for the next Red (GUI Red, GUI-045, PR #1151):** on a series with `max_pools` none and a pool numbered 9007199254740993 (two batches via `batch new -next -pools`), `poon build pool` and `poon work` on that pool grow the node's memory to 3 to 11 GB until the kernel kills it. Row added at milestone 2's end.
- **Orange backlog:** GPU and SIMD grinding on the leveled form (ORANGE-092, D625, D626: a device's range search no longer reaches leveled grinding).
- **Older backlog rows:** re-time on the runner once Actions run; the late follow answer; RED-224 (hardening round, plain backlog, keep D516).
- **Old docs archive** (all colours recommended `knowledge/superseded/`): still waiting on the owner.
- **Stray branches** (deletes refused): `claude/project-thread-kinf0u-r74`, `claude/r74-pending-set-tests`.

## Next free numbers

- Decision **D632** (D629 Blue, D630 and D631 GUI R24).
- Black **C53**. List id **CO-16**.
- Red **RED-239**, Blue **BLUE-117**, White **W-80**, Orange **ORANGE-093**, Green **GREEN-071**.

## Standing rules

- **AGENTS.md:** "Milestone lists, triage and the part log", "Part D overlaps Part C", "Orange in Part C", "Tooling habits", "Milestone end: archive and fresh threads".
- **Names:** no owner names or personal details in repo files, commits or PRs.
- **Consensus:** no change outside the design docs without the owner; no policy makes a heavier ledger unacceptable; no depth limits; new settings get a floor and a ceiling.
- **Removed names** answer as plain unknowns (D597). Nothing from before the Credit series is kept for compatibility (owner, 2026-12-02).
- Never skip, disable or quarantine a test; never change the repo's visibility; Source never edits `gui/`.
- **White:** called into Part D for any wire, byte-form, stored-format, `node.json` or RPC change.

## Lessons from milestone 2

1. **The per-use map first** (Black's R96 ask) made CO-12 fit its rounds: ten working rounds as planned.
2. **Leave a test helper behind a removal** (`BuildPoolWide`, `HandlePoolWideTx`) and delete it with the next part.
3. **A removal leaves dead fields** that `go vet` does not see: grep for the removed concept's name in code and comments at each part's end.
4. **Shutdown order:** never wait for a goroutine under a lock it takes (D627).

## Previous thread

- **Previous thread:** `CLOSED: [Source/Grey/Lead] R96-R106` (milestone 2, R96 warm-up to R106, thread id ending `PQUBsvkTbsZChsD5bCLd4i`).
- **Before it:** `CLOSED: [Source/Grey/Lead] R88-R95` (milestone 1, id ending `Y2kSuPgpLZg7d2xG7ASDh1`), and older ones in THREADS.md.
- **THREADS.md:** the next milestone's first Part A closes the eight R96 rows as `CLOSED: [Source/<Colour>] R96-R106` and adds the new ones.
