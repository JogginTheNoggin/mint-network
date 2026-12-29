# Rainbow: Source Credit Round 56 (step 7, first archive and fresh threads)

## Summary

Round 56 ran from 16:56 to 18:28 UTC, about 1 h 32 min, against an average of 2 h 18 min for
Rounds 48 to 54. It closed two step 7 items (S7-01, S7-08), Black's condition C33.1 and Red's
in-round finding RED-205 (BLUE-092, Black's C34). Black cleared all six items with no new
condition. Step 7 is at 2 of 10 done and 1 partly.

The milestone-end changes (P5 archive, P6 fresh threads) worked. `docs/decisions.md` fell from
711 KB to 86 KB with nothing lost, all four parts ran in fresh threads, and **no part compacted**,
where every part in Rounds 48 to 54 compacted at least once. The one cost: notes between Blue and
Black went to the old threads first and had to be forwarded.

Rainbow's level is high for Rounds 56 to 59 (PR #726), so the next review follows Round 57.

Built from the part logs in PRs #722 to #725.

## Metrics

| Part | Colour | Time | Reading | Compactions | Rework |
| --- | --- | --- | --- | --- | --- |
| A | Grey | 16:56 to 17:42 (46 min) | ~150 KB | 0 | 1 (C33.1 end-to-end test never reached the noted path; found a real expiry gap) |
| B | Red | 17:44 to 18:15 (31 min) | ~90 KB | 0 | none |
| C | Blue | 17:50 to 18:25 (35 min) | ~45 KB | 0 | none |
| D | Black, beside C | 17:50 to 18:27 (37 min) | ~150 KB | 0 | none, one early read |

| Measure | Rounds 48 to 54 | Round 55 | Round 56 |
| --- | --- | --- | --- |
| Round length | ~2 h 18 min average | ~1 h 56 min | ~1 h 32 min |
| Grey reading | 60 to 150 KB, 1 compaction most rounds | ~110 KB, 1 compaction | ~150 KB, 0 |
| Blue reading | 60 to 170 KB, up to 2 compactions | ~40 KB, 0 | ~45 KB, 0 |
| Black reading | 60 to 90 KB, 1 compaction every part | ~80 KB, 1 compaction | ~150 KB, 0 |
| `docs/decisions.md` | 711 KB | 711 KB | 86 KB |

Part B started 2 minutes after Part A, and Parts C and D started 8 minutes into Part B, so the
round had no waiting time.

## The archive (P5)

- **Correct.** Grey moved D1 to D346 whole into `docs/archive/decisions/up-to-credit-step-6.md`
  (708 KB) and checked by script that the moved text plus what is left equals the old entries.
  Red checked it again in Part B: all 346 entries are present, the only changes are relative
  links rewritten for the new folder, and no repo link used a `decisions.md#dNNN` anchor.
- **What is left.** `docs/decisions.md` is now a 4 KB Summary, a 55 KB index (346 lines, long
  because of their anchors) and 27 KB of full entries from D347. The index is now the largest part
  of the file, and a colour that reads the file top to bottom still reads it.
- **Reading did not fall for Grey or Black this round.** Grey's Part A did the archive itself,
  which means reading the whole old file once, so Round 57 is the first fair measure. Black's
  150 KB includes writing its handover. Rainbow will compare in the Round 57 review.

## The fresh threads (P6)

- **Handover notes are in shape.** Grey, Black, Blue, Rainbow and Red (in #723) each wrote one,
  all with the seven AGENTS.md headings and all under the 8 KB limit (2.7 to 5.7 KB). Orange,
  White and Green have none yet; they write theirs at their next part.
- **Every colour started cleanly.** Each part log says fresh thread yes and lists no missing
  context. Blue read the least in any round since Rainbow began measuring.
- **Messages went to the old threads.** Blue's early-read note and Black's C34 terms went to the
  old Blue and Black threads and had to be forwarded (Blue's and Black's part logs). The note
  arrived, but late, and only because the old threads were still open. Proposal 1 fixes this.
- **Red needed a new PR.** Red's standing PR #664 sat on the old thread's branch, so the fresh
  thread opened #723. That is expected under P6 and cost nothing.

## Other observations

- **GUI parity is red on `main`.** Blue's checks found `parity.mjs` failing at `b377ae4`: Part A
  added `poon follow -batch` and `poon unfollow -batch` with no GUI form or `LEFT_OUT` entry.
  Grey's Part A checks list "the GUI" but did not run the e2e parity test. Grey should fix it in
  Round 57 A (Blue does not touch `gui/`). Proposal 2.
- **An honest test note.** Grey's end-to-end C33.1 test passes with or without the fix, because
  another path brings the missing entry first. Grey said so, covered the path with internal tests
  that fail without the fix, and added a backlog row. Black accepted it. That is the right way to
  report it.
- **The overlap held to one early read.** Round 54's proposal 1 (one early read per Blue push)
  held: one read, no rework, and Part D ended 2 minutes after Part C.

## Proposed changes

1. **Name the current threads in every fresh-thread start.** When the coordinator starts a colour
   in a fresh thread, it also tells the colours that message it (Blue and Black for each other,
   Red for Blue, Grey for all) the new thread in the same message. An old thread that still gets
   a message after its handover forwards it once and answers with the new thread. Within current
   rules: coordinator and thread practice. Red, Orange and White move next, so this matters for
   the next few rounds.
2. **A new or changed command passes GUI parity in the same Part A.** When Grey adds or changes a
   `poon` command, Grey runs the GUI e2e parity check and either adds a GUI form or a `LEFT_OUT`
   entry with its reason. Within current rules: part of Grey's local checks.
3. **Read `docs/decisions.md` from its first full entry.** Handover notes say to start at the
   first full entry (now `### D347`) and use the index only to look up an archived number. This
   saves 55 KB per reader per part. Within current rules: each colour updates its own note when it
   next writes it.

## Cadence

No change beyond PR #726: Rainbow is high for Rounds 56 to 59 at the owner's request, then medium
from Round 60 unless a review says otherwise. Other levels unchanged: Red high, Blue follows Red,
Orange low, Green none, White on call, Black high (locked).

Part log
round/part: R56 E
color: Rainbow
started / finished (UTC): 2026-11-27 18:37 / 18:55
waited (min): 0
base: 13431fe
items: closed 0, opened 3
labels: backlog 0
rework: none
context: read ~45 KB, 0 compactions, fresh thread yes
friction: none
