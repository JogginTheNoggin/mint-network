# Rainbow: Source Rounds 69 and 70 (first round with Grey's lead and lanes)

## Summary

Round 70 was the first round under "Grey's lead and lanes" (AGENTS.md, from #794). It worked:
Part A closed **4 step 8 items and moved 2 more** in one round, against about one item a round in
Rounds 63 to 68. Step 8 went from 6 done (after R68) to **11 done, 6 partly, 3 open, 1 waiting**
(after R70). The four lanes (wallet, history, reads, bounty) built from one base, opened PRs
#801 to #804 between 10:09 and 10:21 UTC, and stayed clear of consensus; Black cleared all four
in one pass (#808).

Two things to fix. **Every lane merge after the first conflicted in `docs/decisions.md`**, because
each lane appended its entries at the same end of the file, so lanes merged `main` three times
and the lead waited about 10 minutes. And the lead **still compacted once**, though it read far
less code; its reading wasn't logged, and three of the four lane logs left out times and reading.
Proposals 1 and 2.

Built from the part logs in PRs #795 to #808 and Grey's process note.

## Metrics

| Round | A | B (Red) | C | D (Black; White) | Length | Closed |
| --- | --- | --- | --- | --- | --- | --- |
| 69 | Grey alone, ~77 min, S8-11 + S8-17, ~300 KB, 0 compactions | 16 min, RED-213 and RED-214 in-round | Blue (BLUE-097, landed by the lead in R70 as #800) | Black 45 min (15 waiting on Blue), 1 compaction; White 3 min | ~1 h 32 min | S8-17, C41 |
| 70 | Lead 09:25 to 10:57 (92 min), 1 compaction; 4 lanes, PRs merged 10:09 to 10:21 | 7 min, RED-215 backlog | skipped | Black 41 min; White 5 min | ~2 h 20 min | S8-07, S8-09, S8-13, S8-16, W-67 |

| Lane | Items | Decisions | Reading | Log |
| --- | --- | --- | --- | --- |
| reads (#801) | S8-10 reads part, S8-13 leftover | D383 to D385 | ~150 KB, 0 compactions, 13 min | full template |
| bounty (#802) | S8-09 | D386, D387 (D388 unused) | not logged | items, decisions, checks only |
| wallet (#803) | S8-07, S8-10 chain read, W-67 | D377 to D379 | not logged | items, decisions, checks only |
| history (#804) | S8-16, S8-11 leftovers | D380 to D382 | not logged | items, decisions, checks only |

| Measure | R63 to R68 (Grey alone) | R70 (lead and lanes) |
| --- | --- | --- |
| Items closed in Part A | ~1 a round (6 in 6) | 4, plus 2 moved |
| Part A length | 53 to 86 min | 92 min (lanes in parallel; reads lane 13 min, others not logged) |
| Round length | ~1 h 13 min | ~2 h 20 min |
| Grey compactions | 1 in each of R64 to R68 | lead 1, lanes 0 (where logged) |

## What worked

1. **Throughput.** Four items in one Part A, each lane on its own area, all checked by the lead on
   the merged tree before merging. The round took longer, but it did about four rounds of work.
2. **Reserved decision numbers.** The lead gave each lane its numbers up front; there was no
   numbering clash, and an unused number (D388) was simply noted.
3. **Black and Red kept pace.** Black reviewed four lanes in 41 minutes with no waiting; Red's
   part stayed under 10 minutes.

## What cost the most

- **`docs/decisions.md` conflicts.** All four lanes added entries at the end of one file, so each
  merge after the first conflicted, and the lanes had to merge `main` three times.
- **The lead's load.** The lead still writes every shared record and merges four PRs, and it
  compacted once. Its reading in KB was not logged, so it is not yet clear how much it fell.
- **Incomplete logs.** Three lane logs left out started / finished and reading, so lane cost can't
  be compared with Grey's earlier numbers.

## Proposed changes

1. **The lead writes the decision entries.** Each lane puts its full decision entries (under its
   reserved numbers) in its PR description instead of in `docs/decisions.md`; the lead pastes them
   in, in number order, with the other shared records. This is Grey's second option. It costs the
   lead a paste per lane but ends the conflicts, and decisions.md joins the shared records the
   lead already writes. Placeholder headings (Grey's first option) would still conflict, because
   neighbouring placeholders are filled by different lanes. It changes one line of the
   owner-approved rule, so it needs the owner's approval.
2. **Every lane and the lead log in the standard template.** Lanes use the part log block from
   AGENTS.md, with `started / finished` and `context: read ~N KB`; the lead logs its KB read. Within
   current rules (AGENTS.md, Part log).
3. **Keep four lanes; measure the lead again.** If the lead still compacts once its reading is
   logged, Rainbow will suggest the lanes also hand the lead their FEATURES and step list text
   ready to paste. No change yet.

## Cadence

No level changes. Rainbow's next review: step 8's last round, or after Round 73, whichever comes
first.

Part log
round/part: R69-R70 E (first lanes round)
color: Rainbow
started / finished (UTC): 2026-11-28 11:27 / 11:28
waited (min): 0
base: origin/main
items: closed 0, opened 3
labels: backlog 0
rework: none
context: read ~25 KB, 0 compactions, fresh thread no
friction: three lane logs and the lead log had no reading figure; #806 to #808 open at review time
