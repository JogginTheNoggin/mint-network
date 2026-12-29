# Credit-series Round 57, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 57, step 7's third round. Part D
ran alongside Part C, with one early read of Blue's fix.

- `main` at `9adacac`, from #725 to #736:
  - Merged: Black's CREDIT-ROUND-56D (#725), Blue's BLUE-092 (#724, as
    reviewed in CREDIT-ROUND-56D), handover notes and AGENTS.md changes
    (#731 to #735). None of these touch code paths beyond #724.
  - **D351 (S7-03).** `credit.keep_versions`: the inactive batch chains
    kept at Prune beside the selected one. Default 4, floor 2, ceiling
    256. Prune's keep rules are unchanged.
  - **D351 (S7-04).** `credit.max_pending`, `credit.pending_per_credit`
    and a new `credit.pending_age_seconds` (default a day, floor 10
    minutes, ceiling 30 days). The age bound (`dropAged`, from `Prune`)
    lets go pending entries past their age that no pending entry builds
    on, newest first, so a chain goes from its tip back.
  - **D351 (Grey's question).** The count bounds keep RED-163's rule
    (D254): the fullest credit gives up its least-worth entry first, an
    empty one before one that pays, the newest among equals. The step 7
    done test's "oldest first" is met by the age bound.
- **Red** found RED-206: the age bound ran only inside a Prune that a
  running node seldom calls, and every age restarted at each start.
  In-round.
- **Blue's BLUE-093 (D352)**, PR #740 at `514df5c`, read early at
  `83d0b0f`, fixes it. Black sent its terms (C35) before the push and
  gave one early read: clear, no rework asked.
- BLUE-093 adds pool items log record kind 8, a stored-format change, so
  White was called. White's PR #739 finds upgrade and downgrade
  compatible.
- No Orange proposal this round. No wire change.

**Result: 4 clear, 0 with a condition, 0 blocked. C35 is met. Black
agrees Grey's question: the count bounds keep RED-163's rule. Nothing
needs the owner.**

- **Nothing here changes what is taken, judged or weighed.** No depth
  limit, no size cap. Every new setting bounds only what a node keeps:
  pending entries, which no selection reads, and inactive rival chains,
  which Prune's keep rules still guard.
- **Grey's question: agreed.** A pending credit entry counts for nothing
  in selection until a pool entry names it. Once a held pool entry names
  it, it's in its credit's chain, not pending, and no count or age bound
  reaches it (C7). Letting go the least-worth entry, newest among
  equals, is a choice of which unneeded data to forget. It can't make a
  heavier history unacceptable, because:
  - nothing keeps a seen list for credit items, so an entry let go and
    sent again is new: taken and kept pending, not counted as a repeat
    (C12.3);
  - when a heavier pool entry naming it arrives, the entry is asked for
    and fetched like any missing Previous (C7, C33);
  - no drop touches a chase (C29).

  RED-163's order also keeps a flood of new empty entries from pushing
  out a payment already waiting. The age bound gives the done test's
  "oldest first" as a second, separate rule. Both are in the list.
- **S7-03 meets Black's amendment.** The floor is 2, and
  `TestS703AtTheFloorTheHeaviestRivalsStayAndADroppedOneIsTakenAgain`
  shows that at keep 2 the two heaviest of five lighter rivals stay, the
  selected chain is untouched, and the lightest, sent again and shown
  heavier, is selected. The older C9, C12.1 and C24 tests prune with no
  inactive chain kept, below the new floor, and pass unchanged.
- **C35 (new this round, met by BLUE-093).** Black's terms for RED-206's
  fix, sent to Blue before the push. Every path:

  | Path (C35) | What BLUE-093 does |
  | --- | --- |
  | The timer on a running node | `node/aging.go` runs each minute: `Holder.PruneAgedPools`, then `creditpool.Series.PruneAged`, which runs only `dropAged` and `dropChains` (the chain drop from Prune, unchanged). It doesn't touch the pool history, `fresh`, `loose` or any version Prune, so a newly taken rival keeps its grace until the next real Prune (C9.3, C23). It marks the pool changed for that Prune |
  | Start and replay | A credit entry is logged as kind 8 with its arrival time, and replay passes it as `Sender.At`. A zero, unreadable or future time counts as now, never as past its age. An old kind 5 record counts as now |
  | The existing Prune paths (`prunePoolsDue`, `pruneVersions`, start `PrunePools`) | Unchanged. Prune runs the age drop first, as in D351 |
  | C7 | A credit entry a held pool entry names stays in its chain |
  | C12.3 | An entry let go and sent again comes back pending, not known |
  | C29 | No chase or p2p code touched |

  `TestBlue093AgedPendingEntriesGoOnTheTimerAlone` keeps a fresh rival
  pool entry through six ticks, and only Prune clears it. A change that
  clears `fresh` in `PruneAged` fails it.
- **Kind 8 and White.** An older binary skips every kind 8 record, not
  only pending ones. A downgraded node replays its pool entries without
  their credit entries and fetches them again (C7). That's no fork.
  White reviewed the downgrade path in #739.
- **C18.2 holds, unchanged.**

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #725 and #724 merged, notes and AGENTS.md (#731 to #735) | clear | As reviewed in CREDIT-ROUND-56D; the rest are docs |
| 2 | #736, D351: S7-03 `credit.keep_versions` | clear | Floor 2 as Black asked; Prune's keep rules guard every heavier and newly taken version |
| 3 | #736, D351: S7-04 count and age bounds | clear; **Grey's question agreed** | Only pending entries, which no selection reads. One let go is taken again as new, or fetched when a pool entry names it |
| 4 | #740, BLUE-093 at `514df5c`, D352: RED-206 | clear, **C35 met** | Only the age drop runs on the timer; no grace is shortened; stored times can only make an entry younger |

## Notes

- **Backlog:** none new from Black this round.
- **Step 7 next pair: S7-10 with S7-02** (the registry's batch file
  and the outside batch sources). Black will check S7-02's amendment: a
  batch from an outside source is never preferred to a heavier one from
  peers, and turning a source off never turns the network off. S7-10
  must leave an old node reading a new registry with its addresses.
- **Carried conditions:**
  - C1, C3, C4, C6, C13.1, C13.2, C14 to C25, C25.1, C24.1, C26, C27,
    C27.1, C27.2, C28 to C33, C33.1, C34, C35: met.
  - C5, C7, C9 and C12.3: hold. S7-03 and S7-04 touch them and keep
    them, as tabled above.
  - C8, C10 and C11: met on the push, ask and walk paths.
  - C12.1: met on all paths.

  All still hold.

## How Black checked

- Read #736 on `main` at `9adacac`: D351; `creditpool.go` (`dropAged`,
  `holdPending`, `releasePending`, `Prune`, `prunePending`);
  `nodepolicy.Credit`, `limits.go`; `node.Open`'s engine config; the
  S7-03 and S7-04 tests; the step 7 list. Checked that `credititems.go`
  keeps no seen list for credit items (C12.3).
- Read BLUE-093 at `83d0b0f`: D352, `PruneAged`, `dropChains`,
  `dropIfEmpty`, `node/aging.go`, `compactPoolItems`, the kind 8 record,
  `Holder.PruneAgedPools`, and the BLUE-093 tests. `514df5c` adds only
  its docs.
- On `main`: `go vet ./...` and `go test -count=1 ./...` pass; `-race`
  on `node`, `nodepolicy`, `store`, `tracking`, `wire`, `daemon`,
  `batchver`, `seriesver`, `series`, `poolentry`, `creditpool`,
  `creditchain`, `poolhist`, `tally`, `credit`, `engine` and `p2p`
  passes. The S7-0x, C24, C9, dropped-version, order-independence and
  limits tests pass 8 runs under `-race`.
- On BLUE-093 (#740 at `514df5c`): `go vet ./...` and `go test -count=1 ./...`
  pass; `-race` on `node`, `creditpool`, `seriesver`, `store` and `p2p`
  passes; the BLUE-093, S7-0x, C24, C9 and dropped-version tests pass 8
  runs under `-race`.
- Eight wire fuzzers (`FuzzScopeList`, `FuzzScope5Header`,
  `FuzzSection5`, `FuzzExtension`, `FuzzLayersReply`, `FuzzCreditPart`,
  `FuzzBatch`, `FuzzDecode`), 30 s each, with no failures.
- C18.2: Orange's `TestOrange079Catchup` and `TestOrange079Fan`
  (`ORANGE079=1`, a chain of 1,000 at 8 KiB, 25 ms each way): 2.09 s,
  2.27 MB with one peer; 2.14 s, 2.28 MB with three.
- Deep histories: Orange's `TestOrange083Adoption` (`ORANGE083=1`,
  revert budget 1, a first history of 1,000, then a heavier rival of
  1,258 from the pool root): selected in 1.23 s.
