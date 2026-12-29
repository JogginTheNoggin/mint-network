# RED-210: the builder takes the first seen credit entry on a head, so a stranger's empty entry keeps a payment out of every pool entry

| Field | Value |
| --- | --- |
| Severity | Low-medium. No fork and no refusal of a history. Anyone, with no key, can stop this node's builder from including a chosen credit's payments, for one credit-entry grind per credit per pool entry. The builder has no RPC or CLI caller yet (S8-10, S8-15), so this is not reachable on a running node today |
| Label (triage) | **In-round** (proposed): it breaks S8-02's purpose (a payment made on one node is included) and S8-03's RK6.3 (a peer cannot steer the choice). The fix is a few lines in `PlanPoolEntry`, or it lands with S8-03's rule. Grey decides; Black may override |
| Status | fixed |
| Fixed by | BLUE-095 (`e570ba6`, D363) |
| Found | Credit-series Round 64 Part B, on `main` @ `561bd89` (#775, S8-02 / D360) |
| Area | `pkg/creditpool/creditpool.go` (`PlanPoolEntry`), `pkg/engine/builder.go` (`BuildPoolEntry`) |
| For Black | What a node builds is node policy (NP 10). The suggested fix changes only which pending credit entry this node names in its own pool entry, never what it takes or selects. A heavier peer history still wins (C9) |
| Tested | Yes. Two throwaway `pkg/engine` tests (not committed) |

## What is wrong

`PlanPoolEntry` names, for each credit, the pending credit entry that extends the credit's head and has the lowest `pendSeq`: the first seen. It does not look at what the entry carries.

A credit entry needs no key, only a nonce at the series' minimum entry strength (`credit.Entry` has no witness). An empty credit entry (no transactions) on any credit's head is valid, and the pending set keeps it (RED-163 made the set prefer a paying entry only when it must let one go, through `worth`). So:

1. Alice's payment is pending at credit 1's head.
2. A stranger sends an empty credit entry on that head. It is pending first.
3. The node builds its paying credit entry (`BuildCreditEntry`), also pending.
4. `BuildPoolEntry` names the stranger's empty entry. The node's own paying entry is now a rival on an old head.
5. The payment is still valid at the new head, so it stays pending. The stranger sends another empty entry on the new head as soon as the pool entry is selected, and the loop repeats.

The stranger only has to be faster than the node's own credit entry after each head move. That is easy, because the node also has to build its entry, and an empty one needs no transactions. Every node that runs the same builder makes the same choice.

## Measured

`testutil.ExampleSeries()`, pool 0 followed. Alice's claim was built and selected (`buildBoth`), then her payment to Bob held per credit. In each cycle the stranger's empty entry arrived first, then the node built its paying entry, then the node built and took a pool entry:

| Cycle | Credit 1's head after the pool entry | Payment still pending |
| --- | --- | --- |
| 0 to 4 | the stranger's empty entry, every time | yes, every time |

The node's paying credit entry (1 transaction) was never named.

## Suggested fix (Red does not implement)

- In `PlanPoolEntry`, among the pending entries that extend a credit's head, prefer one that carries transactions over an empty one (`worth`, the rule `makeRoom` already uses), and use first seen only as the tie-break. Better still, prefer the one with the most transactions this node holds valid at the head. This is a choice about what the node builds, not a rule.
- Whoever owns the entry plays no part (Black R63 D amendment 3): a peer's paying entry beats an empty one, the node's own included.
- S8-03's choosing rule should keep this property, and its RK6.3 test should include an empty rival that arrived first.

## Test to keep

The cycle above: with a stranger's empty entry pending first on the head, the pool entry the node builds names the paying entry. The payment leaves the pending set after one cycle.

## Resolution

Fixed by [BLUE-095](../fixes/BLUE-095.md) (code `e570ba6`, D363), with Black's C38 terms.

- `PlanPoolEntry` names, on each head, the pending credit entry with the most transactions, then the first seen (an explicit `pendSeq` tie-break, so the plan never follows map order). This goes one step past `worth`: of two paying entries, the one including more payments wins.
- Whose entry it is plays no part, and no stated weight is read.
- Only the building choice changes: an empty entry is still kept pending, taken from a peer and selected when a heavier history names it (C9).
- The "Test to keep" is `TestBlue095AStrangersEmptyEntryNeverKeepsAPaymentOut` (three cycles).
