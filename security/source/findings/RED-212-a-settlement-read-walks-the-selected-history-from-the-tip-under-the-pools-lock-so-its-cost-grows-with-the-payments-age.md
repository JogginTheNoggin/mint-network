# RED-212: a settlement read walks the selected history from the tip under the pools' lock, so its cost grows with the payment's age

| Field | Value |
| --- | --- |
| Severity | Low. No fork and no wrong answer. Each read of an old payment's settlement holds the series' credit pools lock for time linear in how far below the tip its pool entry is. While it is held, peers' credit entries, pool entries and layers for that version wait. There is no RPC or CLI caller yet (S8-10). Once `GET` reads expose it, the view token, and any wallet polling its payments, can repeat it at will |
| Label (triage) | **Backlog** (proposed), to settle before S8-10 exposes the read: no caller today, and the cost per read is milliseconds at realistic depths. Grey decides; Black may override |
| Status | fixed (R68 A, D372) |
| Fixed by | |
| Found | Credit-series Round 67 Part B, on `main` @ `19634f9` (#789, S8-06 / D371) |
| Area | `pkg/poolhist/settle.go` (`Pool.Settle`), `pkg/creditpool/settle.go` (`Series.Settlement`, under `c.mu`) |
| For Black | A local read only. Any fix (a cache or a running sum) must give the same `From` and `Bar` |
| Tested | Yes. A throwaway `pkg/engine` test (not committed) |

## What is wrong

`Pool.Settle` finds the pool entry p that includes the tid through the target index (cheap), then walks `x = p.tip … p` along `parent`. At each step it adds `OwnPool(x)`, the entry's hash strength, its pool-entry layers and own(m') of each credit X entry. `creditpool.Series.Settlement` holds `c.mu` for the whole walk. A payment's settlement is read most often when it is young, but a wallet keeps reading it, and an old payment's pool entry only gets deeper. G19.4 / S8-10 plan per-payment reads with bar and margin, and O12.2 asks for reads under 10 ms at the tip.

## Measured

Example series, pool 0, one credit claimed, then pool entries built on top (each with an empty credit entry on credit 1), reading the claim's settlement 100 times at each depth:

| Depth of the claim's pool entry below the tip | One `Engine.Settlement` read |
| --- | --- |
| 1,000 | 0.31 ms |
| 5,000 | 1.35 ms |
| 20,000 | 5.73 ms |

That is about 0.29 µs per pool entry, all of it under the credit pools lock, so about 29 ms at 100,000 and about 0.3 s at 1,000,000. In this test each pool entry names only one credit; entries that name many credits cost more per step, because `OwnPool` and the per-credit loop grow with them.

## Suggested fix (Red does not implement)

- Keep running sums on the selected history: from(x) and, per credit, the bar part, updated as entries are selected or switched. A read is then the difference between the tip's sum and p's parent's sum, O(1) or O(credits of p). `Extended` adds one step and a switch redoes only the changed path.
- Or, simpler: stop the walk early once `From` and `Bar` both pass the threshold the caller asks about. A receiver's threshold is usually far below a deep entry's sums. Do the walk without `c.mu` if the history can be read safely (it cannot today).
- Whichever fix: before S8-10 adds the `GET` read, bound how often one token can ask, or cache by (tid, tip).

## Test to keep

At depth 20,000 one settlement read stays under 1 ms (or under O12.2's 10 ms at 1,000,000), and the `From` and `Bar` it returns equal today's walk.

## Fix (R68 A, D372)

`Pool.Settle` reads from(p) from the branch sums of own(p) it already
kept, and bar_X(p) from two new sums per branch: one over each pool
entry's pool part (the weight of its hash and the layers on it), and one
per credit over own(m) of that credit's credit entries on the branch.
Each is a Fenwick tree that `Touch` keeps current as layers come in, so a
read costs the forks on the selected history times log n, with no walk
over pool entries or credit entries and no stop at any depth.
`TestRed212SettleEqualsTheWalkWithoutWalking` checks the numbers equal
the old walk (kept as the test's reference) after layers below and above
p and a switch, and that one read at depth 20,000 stays under 1 ms.
