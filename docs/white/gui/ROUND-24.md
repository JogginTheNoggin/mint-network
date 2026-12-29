# GUI White review, Round 24 (Credit-series only, first working round)

## Summary

First working round of the GUI's Credit-series only milestone. White
agrees all eight done tests as written, confirms GO-01, GO-02, GO-04,
GO-05 and GO-06, and finds White's part of GO-03 clear: no `/api/`
route, reply shape or saved browser key changed in the D612 work, every
`parity.mjs` left-out flag is still one `poon -h` lists with a reason
that holds, and an old `#/explore` link opens Getting started. White's
cells for the six D612 rows in `security/gui/UNREVIEWED.md` are filled
in this PR.

Blue's GUI-045 fix (#1152, which carries Red's #1151) is compatible
and passes the full GUI check set on the merged tree. It must merge
together with #1151 (it already holds Red's commit).

Orange's low run (#1155, docs only) found nothing slower and filled its
cells, so GO-03 is met once #1152 merges. GO-07 (records) and GO-08
(final checks on the last round's `main`) are still open by the list's
own plan, so the milestone is **not confirmed this round**. It can close
next round: Grey does GO-07 (and S12 if adopted), then White runs GO-08
and confirms.

Two suggestions: **S12** (the Bounty view rounds `pool` and `amount`
above 2^53, the same kind of issue as GUI-045) and **S13** (the
Schedule's Remove sends `-target null` for a job with no target).

## Checks

All local (worktrees); GitHub Actions start no jobs (billing), so these
runs are the record (G8).

| Tree | Result |
| --- | --- |
| `main` @ d8c858f (Grey's #1150) | `gofmt -l .` clean; `go -C gui vet ./...`; `go -C gui test -race -count=1 ./...`; Windows (amd64) and macOS (arm64) builds; `go test ./pkg/cli -run Doc`; `poon-gui` built and all 12 e2e (terminal, views, qol, watch, viewonly, bounds, work, streams, parity, variable, network, history) pass |
| #1152 @ 5297160 merged with `main` (Blue's GUI-045 fix, includes Red's #1151) | the same set: all pass, `parity.mjs` 87 commands |

## Done tests of the Credit-series only list (agreed)

All eight rows' done tests are agreed as written on `main` @ d8c858f.
GO-08's set is the one above, run on the last round's `main`.

## The rows

| Row | Done test | Status |
| --- | --- | --- |
| GO-01 | met | `git grep -n "until_from\|untilFrom\|tx:TID" gui/web` finds nothing; `work.mjs` passes. Confirmed |
| GO-02 | met | `git grep -n "OLD_NAMES\|dropOldNames\|newNamesOnly" gui` finds nothing; all 12 e2e pass. C-G2 stays closed. Confirmed |
| GO-03 | met when #1152 merges | Red's cells filled (#1151, GUI-045 in-round); Blue fixed GUI-045 (#1152); Orange's cells filled (#1155: nothing slower); White's cells filled here (below) |
| GO-04 | met | #1150 (D630): a refused job is read from `grind jobs` JSON (`state` `refused`, `reason`), not from text; the Schedule's other fields come from the JSON; `work.mjs` checks the row, Remove, doctor's `policy` warning and a refused schedule write. Confirmed |
| GO-05 | met | GB-22 closed with the reason (D631: Source plans no `-followed` filter). Confirmed |
| GO-06 | met | ORANGE-033 closed in `docs/backlog/source.md` (Source R103 A, D631); White's compat terms on it lapse with it. Confirmed |
| GO-07 | open | records, next round |
| GO-08 | open | final checks on the last round's `main`, next round |

## White's part of GO-03

- **`/api/` and saved keys.** Between the clean up milestone's end
  (ebccacb8) and d8c858f, `gui/server` changed only test lines (`poon
  submit entry -f -` became `poon peers import -`). No route, reply shape
  or `localStorage` key changed. Form values of removed forms were never
  saved; terminal history may hold a removed command, which replays only
  on a press, and is then refused by the node.
- **Parity.** Every `LEFT_OUT` flag is still listed by `poon CMD -h` on
  d8c858f (the `sim` tuning flags by `sim load`, `churn` and
  `partition`; `grind -lease` by `grind start`; `grind schedule
  -if-version` by `grind schedule remove`). No reason names a Source
  removal row. `LEFT_OUT_CHOICES` is empty; `LEFT_OUT_SUBS` names `sim
  cluster`, `sim sandbox`, `completion`, `batch sign` and `credit batch`,
  all still in `poon help`.
- **Saved links.** `#/explore` (redirect removed in #1089) and any
  unknown hash open the first view, Getting started, not a blank page.
- **Milestone 2 replies.** Simulate reads `agree`, `included`,
  `winner`/`heavier_side` and `tied` from JSON and never passes with
  `agree` missing; the Node view reads `status` `series[]` and shows
  the output as printed when it is missing; Chases runs `poon chases`
  and reads no `groups`; `follow` is shown as printed.

## Blue's GUI-045 fix (#1152)

Compatible. The three build replies, the History view's Next pools, the
Work view's Jobs and Schedule tables and the live run's events now read
with `parseJSON`, so a pool above 2^53 stays exact; the built object is
passed on instead of being stringified again (`JSON.stringify` throws on
a BigInt). No `/api/` shape, flag or saved key changes. The live run's
sums and chart read `tries` and `rate`, which stay far below 2^53.
`variable.mjs` and `work.mjs` test the exact pool. Merge #1152 alone
or after #1151 (it holds Red's commit, lesson from #898).

## Orange's run (#1155)

Docs only; no compatibility question. ORANGE-033 is moot after D621, as
GO-06 says. **ORANGE-034** (backlog: plain `poon follow` prints a row
per followed pool) is a Source reply change if adopted. White's terms:
any new field or `-limit` flag is added, the current rows keep their
names until the GUI's Node view follows in the same round (P2), and the
GUI shows the count the node prints rather than counting rows itself.

Orange saw one `gui/cmd/poon-gui` test fail once right after the e2e and
pass on three re-runs. White's two `-race` runs (d8c858f and the #1152
tree) passed; noted, not a finding.

## Suggestions

- **S12 (low; Grey triages, in-round fits).** The Bounty view reads
  `bounty list` with `JSON.parse` (`views/bounty.js`, `parse`). Since
  D616 an offer's `pool` is a `uint64` read from its pool id, and
  `amount` is a `uint64`: above 2^53 both show rounded in the offers
  tables. Display only (Work, Pay and Cancel go by offer id). Read with
  `parseJSON`, as GUI-045 does. Found by reading the code, not
  reproduced.
- **S13 (nit).** The Schedule's Remove sends `-target` with `j.target`
  even when the job has none, so the line reads `-target null`; poon's
  check is skipped only because `/api/run` turns the null into an empty
  string. Send `-target` only when the target is a string. Red saw the
  removal work (#1151).

## What Source may drop or must keep

Nothing new. The GUI reads no field Source has marked to go. Source
must keep the JSON fields named above (`grind jobs` `state`/`reason`,
`status` `series[]`, sim `tied`, bounty `pool`) and `grind schedule
remove -target`/`-if-version`.

## Merge order for Grey

#1151, #1152, #1155 and this PR each fill their own colour's cells in
the same `UNREVIEWED.md` rows, so they conflict line by line: keep every
cell (as with #994 and #995). #1152 holds #1151's commit.

## Gaps

No change: G3 documented; G5, G6 after the first release; G7, G8 at the
tag. Next suggestion S14, gap G9, condition C-G3.

## Part log

```
round/part: GUI R24 D
color: GUI/White
started / finished (UTC): 2026-12-04 08:48 / 09:47
waited (min): 0 (Part D ran beside Part C)
base: d8c858f; #1152 @ 5297160 merged with it; #1155 @ 366a93e read
items: GO-01, 02, 04, 05, 06 confirmed; GO-03 met with #1152; GO-07, 08 next round; 8 done tests agreed
suggestions: 2 (S12, S13)
context: read ~120 KB, 0 compactions, thread from R23
friction: none; Actions start no jobs (billing)
```
