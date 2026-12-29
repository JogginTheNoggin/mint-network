# RED-211: the builder names the rival with the most transactions, so a co-holder of a credit with two portions keeps others' payments out

| Field | Value |
| --- | --- |
| Severity | Low-medium. No fork and no refusal of a history. Anyone who holds two portions of a credit can stop this node's builder from including other holders' payments of that credit. It costs one credit-entry grind per pool entry, and it works whatever order the entries arrive in. The builder still has no RPC or CLI caller (S8-10, S8-15) |
| Label (triage) | **In-round** (proposed): RED-210's fix (D363) closes the empty-entry case but leaves the same steering through transaction count. RK6.3 (S8-03) says a peer cannot steer the choice. Grey decides; Black may override |
| Status | fixed |
| Fixed by | BLUE-096 (`a266b37`, D366) |
| Found | Credit-series Round 65 Part B, on `main` @ `1f96b8c` (#779, D363) |
| Area | `pkg/creditpool/creditpool.go` (`PlanPoolEntry`, `better`) |
| For Black | A building choice only (NP 10): which pending rival this node names in its own pool entry. It never changes what the node takes or selects, and a heavier peer history still wins (C9) |
| Tested | Yes. A throwaway `pkg/engine` test (not committed); the R64 RED-210 test now passes |

## What is wrong

D363 made `PlanPoolEntry` name, among rivals on one head, the credit entry with the **most transactions**, then the first seen. A credit is shared: its portions can belong to many addresses. A holder with N portions can put N valid transactions in a credit entry by moving each portion to an address of their own. That entry beats any rival with fewer transactions, so it beats the node's own entry built from its pending set. It wins even when it arrives last, because count comes before order.

The holder never broadcasts those transactions, so they never enter the node's pending set. The other holders' payments stay valid at the new head and stay pending, and the holder repeats on each new head with the portions they just made. A payer usually has one transaction pending per credit, so two portions are enough.

## Measured

`testutil.ExampleSeries()`, pool 0 followed. Credit 1 was claimed and built in with outputs Alice 50, Mallory 25 and Mallory 25 (second address). Alice's payment to Bob was held per credit. In each cycle the node built its own credit entry first (1 transaction). Then Mallory sent an entry on the same head moving her two portions to herself (2 transactions). Then the node built and took a pool entry:

| Cycle | Credit 1's head after the pool entry | Alice's payment still pending |
| --- | --- | --- |
| 0 to 4 | Mallory's entry, every time | yes, every time |

## Suggested fix (Red does not implement)

- Rank rivals by how many of the transactions this node holds pending (and valid at the head) for that credit each one includes. Use the transaction count, then first seen, only as tie-breaks. The node's set is the node's own view of what should be included, and it doesn't depend on who built the entry:
  - an entry that leaves out a held payment loses to one that includes it, whoever built either;
  - a holder who broadcasts their self-transfers gets them into the set, and then the node's own entry includes them and Alice's payment together, so it outranks the holder's.
- Owner-neutral, as Black R63 D amendment 3 asks: the node's own entry wins only because it includes more of the pending payments, never because it is the node's own.
- S8-03's RK6.3 test should include this case: a rival that includes more transactions but leaves out a held payment.

## Test to keep

The cycle above: with Mallory's 2-transaction self-transfer entry pending beside the node's entry holding Alice's payment, the pool entry names the entry with Alice's payment, which leaves the pending set after one cycle.

## Resolution

Fixed by [BLUE-096](../fixes/BLUE-096.md) (code `a266b37`, D366), with Black's C39 terms.

- `PlanPoolEntryHeld` ranks rivals on one head by how many of the node's held pending transactions for that pool's credits each includes (matched by tid), then by transaction count, then first seen, as suggested.
- `Engine.BuildPoolEntry` reads the held tids under `ctMu` and releases it before the credit pools' lock (D357's order).
- Owner-neutral, nothing stated is read, and only the building choice changes; a heavier history naming the self-transfer still wins (C9).
- The "Test to keep" is `TestBlue096ASelfTransferWithMoreTransactionsNeverKeepsAHeldPaymentOut` (three cycles).
