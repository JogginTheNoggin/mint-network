# RED-206: the pending age bound runs only inside a Prune that a running node seldom calls, and ages restart at each start

| Field | Value |
| --- | --- |
| Severity | Low. No fork and no attacker gain: the count bounds (`credit.max_pending`, `credit.pending_per_credit`) still hold memory. But `credit.pending_age_seconds` (S7-04) does nothing on a running node in normal traffic, so a setting `poon policy limits` lists and the done test names has no effect. Pending entries stay offered to builders long past their age |
| Label (triage) | **In-round** (proposed). This round's S7-04 item; its done test ("over either bound ... goes first") is met only by a direct `Prune()` call in the unit test. Grey decides; Black may override |
| Status | fixed |
| Fixed by | BLUE-093 (`83d0b0f`, D352) |
| Found | Credit-series Round 57 Part B, on `main` @ `9adacac` (#736, S7-04 / D351) |
| Area | `pkg/creditpool/creditpool.go` (`dropAged` from `Prune`; `PruneDue = p.loose > maxPending`; `pendAt` set in `holdPending`), `pkg/node/poolitems.go` (`prunePoolsDue`, start), `pkg/node/versions.go` (`pruneVersions` on a rival) |
| For Black | No consensus rule is touched. Running the age drop more often only lets pending entries go sooner; C7 and C12.3 hold as D351 states |
| Tested | Yes. A throwaway `pkg/creditpool` test (not committed) |

## What is wrong

`dropAged` runs only from `creditpool.Series.Prune`. A running node calls that in three places:

1. `prunePoolsDue`, when a result says `PruneDue`, which is `p.loose > maxPending`: more than 4096 credit entries (the default) turned away or evicted in one pool since its last Prune.
2. `pruneVersions`, when a rival batch version arrives and `hd.PruneDue()` holds.
3. Node start, `PrunePools` once per version after its pool items are read back.

On a node with normal traffic, none of these fires, so no pending entry ever ages out while the node runs. The D351 text ("in a quiet pool too") holds only once a Prune happens.

At start, the pool items log is replayed through `AddCreditEntry`, so `holdPending` sets `pendAt` to the start time for every pending entry. The start Prune then sees them all as young. A node restarted more often than the age (a day by default) never lets any of them go by age.

## Measured

`creditpool` with `PendingAge` 10 minutes on a test clock: C1 kept pending; the clock moves on 48 hours; C2 taken: `Pending=true`, `PruneDue=false`. C1 is still held two days past its age, and nothing the pool returned asks for a Prune.

## Suggested fix (Red does not implement)

- Run the age drop on a timer, for example from the node's existing once-a-minute work, per series under the same lock: `dropAged` for each pool (or only pools with a pending entry whose `pendAt` is past the age, kept in a min-heap or by `pendSeq` order, so the sweep isn't a full scan), then the usual chain drop.
- Or set `PruneDue` when the oldest pending entry of the pool is past its age.
- Keep each pending entry's time in the pool items log (or its first-kept time), so a restart doesn't make every entry young again.

## Test to keep

A node-level test: a pending entry, the clock past `pending_age_seconds`, then ordinary traffic below `max_pending`: the entry is let go without a direct `Prune()` call; and after a restart, an entry already past its age is let go at the start Prune.

## Resolution

Fixed by [BLUE-093](../fixes/BLUE-093.md) (D352):
- **On a timer:** a running node lets pending entries past their age go every minute. `creditpool.Series.PruneAged` is the age drop alone: it runs `dropAged`, then the credit chain drop, and prunes no pool history or version (Black C35).
- **Across a restart:** a credit entry is logged with its arrival time (`store.KindCreditEntryAt`), and start takes it in again with that time. A missing, unreadable or future time counts as now.
- **Tests:** `TestBlue093*` cover the running-node case and the restart case.
