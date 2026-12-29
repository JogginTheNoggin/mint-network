# GUI White review, Round 25 (milestone end: Credit-series only, GUI)

## Summary

**The GUI's Credit-series only milestone is confirmed**, with no carried
condition. All eight rows, GO-01 to GO-08, meet their done tests on
`main` @ 0314d2e (Grey's #1159). The milestone took the R23 warm-up and
two working rounds (R24, R25).

GO-08's full check set passes on 0314d2e, `-race` included. Grey's
#1159 closes White's S12 (the Bounty view keeps offer pools and amounts
above 2^53 exact) and S13 (Remove sends `-target` only for a string
target), both compatible. Red's end sweep (#1160) found nothing and
verified GUI-045, S12 and S13; it can merge now.

Nothing of the pre-Credit-series version is left in the GUI. Source may
drop nothing new because of the GUI.

## Checks (GO-08)

Local, in a worktree on `main` @ 0314d2e. GitHub Actions start no jobs
(billing), so these runs are the record (G8).

- `gofmt -l .` clean
- `go -C gui vet ./...` and `go -C gui test -race -count=1 ./...` pass
- Windows (amd64) and macOS (arm64) builds pass
- `go test ./pkg/cli -run Doc` passes
- `poon-gui` built, and all 12 e2e scripts pass (terminal, views, qol,
  watch, viewonly, bounds, work, streams, parity with 87 commands,
  variable, network, history)
- `scripts/check-decisions.sh` passes (D1 to D631, 645 links)

## The rows

| Row | Done test | Status |
| --- | --- | --- |
| GO-01, GO-02, GO-04, GO-05, GO-06 | met | Confirmed R24 D (ROUND-24); the greps still find nothing on 0314d2e |
| GO-03 | met | Red (#1151), Orange (#1155) and White (#1156) cells all filled, merged in #1159; GUI-045 fixed (#1152) and verified by Red (#1160) |
| GO-07 | met | #1159: GUI decisions D454 to D572, D630, D631 archived unchanged to `docs/archive/decisions/gui-up-to-credit-series-only.md` (D612 stays as a rule); 23 fully reviewed `UNREVIEWED.md` rows removed; `check-decisions.sh` passes. The one row left (GUI guide) has White's dated cell: White checks it at the tag, so it stays on purpose |
| GO-08 | met | the check set above, on the last round's `main` |

## S12 and S13 (#1159)

- **S12:** `views/bounty.js` reads `bounty list` and the pay reply with
  `parseJSON`; `payNote` takes a BigInt amount. The view does no
  arithmetic on pools or amounts (the unpaid count is a count of
  claims). `qol.mjs` checks pool 18446744073709551615 and amount
  9007199254740993 digit for digit. Compatible: no flag, `/api/` shape
  or saved key changes. Closed.
- **S13:** Remove sends `-target` only when the job's target is a
  string, so a target-less job's line no longer reads `-target null`.
  `-if-version` still guards the row. Closed.

## Red's end sweep (#1160)

No finding. Red's two display-only notes (the import plan's follow
count in `views/policies.js`, and the sim seed label in
`views/crypto.js`, both read with `JSON.parse`) send nothing back to
poon; White agrees they are backlog for the next GUI milestone, not a
condition.

## Milestone verdict

Confirmed. No condition is carried. GUI/Grey tells the coordinator, and
Source/Grey marks the matching Source rows in its next Part A.

**What Source may drop or must keep:** nothing new to drop. Source must
keep the JSON fields the GUI reads that this milestone touched: `grind
jobs` `state` and `reason`, `grind schedule` jobs as written,
`status` `series[]`, sim `agree`/`included`/`tied`, `bounty list`
`pool`, `amount` and `level_name`, and `grind schedule remove
-target`/`-if-version`. ORANGE-034 P1 (Source) carries White's R24 terms.

## Open for White after this milestone

Before the tag (release milestone): S6 / W-37, W-38, G7, G8 and the GUI
guide row. Backlog S10. Next suggestion S14, gap G9, condition C-G3.

## Part log

```
round/part: GUI R25 D
color: GUI/White
started / finished (UTC): 2026-12-04 10:05 / 10:13
waited (min): 0 (no Part C this round)
base: 0314d2e
items: milestone confirmed (GO-01 to GO-08), no condition; S12, S13 closed
suggestions: 0
context: read ~30 KB this part, 0 compactions, thread from R23
friction: none; Actions start no jobs (billing)
```
