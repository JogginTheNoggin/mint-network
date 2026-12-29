# Rainbow: Source Rounds 83 to 87, the clean-up milestone

## Summary

The clean-up milestone is done. Black confirmed it in Round 87 Part D
(`CREDIT-ROUND-87D.md`, #1024): every item meets its done test, the full
`scripts/checks.sh` passed all 12 steps on the lead's tree, and no condition
is open. The milestone ran from the Round 83 warm-up (23:10 UTC, 2026-12-01)
to Black's confirmation (18:39 UTC, 2026-12-02): **one warm-up and four
working rounds, about 19.5 hours**. Step 9 took seven working rounds and
about 22.5 hours.

Most of that time was the lead waiting. The four Part A's ran about 16.5
hours, and the lead logged about 640 minutes of waits on lanes and full
local checks. Round 87 alone waited about 300 minutes, because two of its
45-minute full runs failed on timing gaps (D594, D595) and each fix needed
a whole new run. The owner set a 30-minute rule after that round.

GitHub Actions stopped at about 01:04 UTC on 2026-12-02 (account limit).
The CI done tests (CU-01 to CU-04, CU-13, CU-16) were rewritten to local
checks, and Black agreed them. A backlog row re-times on the runner once
Actions run again.

Built from the part logs in PRs #974 to #1024 and Black's Round 87 review.

## Metrics

| Round | A (lead) | Lead waited | B (Red) | D (Black; White) | Closed |
| --- | --- | --- | --- | --- | --- |
| 83 | warm-up, all eight notes merged at R84 A's start | | | | |
| 84 | 23:25 to 03:25 | ~150 min | 03:01 to 03:07, no finding | merged 03:49 | CU-01, 02, 05, 07, 09, 14, 17, 18 |
| 85 | 03:50 to 06:10 | ~100 min | no finding | merged 06:22 | CU-08, CU-10 |
| 86 | 06:25 to 08:30 | ~90 min | no finding | merged 10:38 | CU-11, CU-12, CU-15 |
| 87 | 10:38 to 17:55 | ~300 min | | 17:55 to 18:39, milestone confirmed; White 17:55 to 17:58 | CU-04, CU-13, W-73, CU-16 |

| Measure | Step 9 (R75 to R82) | Clean-up (R83 to R87) |
| --- | --- | --- |
| Working rounds | 7 | 4 |
| Hours | ~22.5 | ~19.5 |
| Items | 28 of 28 | 18 of 18, none carried |
| Average round | ~3 h 15 min | ~4 h 50 min |
| Lead reading | 60 to 140 KB | 40 to 90 KB, 1 compaction in 4 |
| Black conditions | C45 to C47 | none open; C48 met |

Orange ran once, in R87 Part C (ORANGE-090, no regression). Red found
nothing new in the milestone.

## What worked

1. **A short, fixed list.** Grey's list was written before the warm-up,
   Black agreed its done tests early, and nothing was carried. The list
   closed in four working rounds.
2. **Lanes by kind of work** (ci, code, docs, records) closed nine items in
   the first round and every item in four.
3. **Two layers side by side.** The GUI finished its own clean-up (GUI R19
   to R22) while Source worked, and C-G1 let CU-09 land in Round 84.
4. **Done tests that could change.** When Actions stopped, the lead
   rewrote the CI tests to local checks in the open and Black agreed them,
   so the milestone did not wait on the account.

## What cost the most

- **Full runs that fail late.** A full local check takes about 45 minutes.
  A flaky or load-sensitive test found by it costs a whole run per fix.
  D593 (more parallel tests) exposed timing gaps that were already there.
  The lead opened a backlog row for a fixed-sleep audit.
- **The lead's serial waits** stayed at 90 to 150 minutes a round even
  without failures.
- **The warm-up logs were lost on merge.** The squash commits for #974 to
  #981 replaced each colour's three-line log with one shared line, so this
  review could not read them from git. The ready messages hold them.
- **Handover notes at the limit.** Black 8,165 bytes, Orange 8,171, White
  8,163 and Blue 8,016 are within 30 bytes to 180 bytes of 8 KiB before the
  next move.

## Proposed changes

1. **Remove fixed sleeps first.** Grey takes the fixed-sleep audit backlog
   row into the next milestone's list through triage, as an early item, so
   timing gaps are found by one targeted run rather than by failed full
   runs. Within the rules (Grey's triage); no AGENTS.md change.
2. **Keep each colour's log in its squash commit.** When the lead squashes
   warm-up notes (or any PR), it uses the PR's own part log in the commit
   message, not a shared line. Within "Tooling habits"; the lead keeps it in
   its handover note.
3. **Trim the four notes at the move.** Black, Orange, White and Blue cut
   their notes to about 7 KB when they hand over, moving closed history to
   git. Within the handover rule (8 KiB).

The CI-as-gate idea stays parked, as the owner asked on 2026-12-01.

## Cadence

No level changes: Red high, Blue follows Red, Orange low, Green none, White
on call, Black high (locked), Rainbow medium. Next review: the next
milestone's warm-up, then mid-milestone or after five working rounds.

Part log
round/part: R83-R87 E (clean-up end)
color: Rainbow
started / finished (UTC): 2026-12-02 18:39 / 18:40
waited (min): 0
base: origin/main a2e1501
items: closed 0, opened 3
labels: backlog 0
rework: none
context: read ~30 KB, 0 compactions, fresh thread yes (R83)
friction: #1022 to #1024 open at review time, read from PR bodies; warm-up logs not in the squash commits
