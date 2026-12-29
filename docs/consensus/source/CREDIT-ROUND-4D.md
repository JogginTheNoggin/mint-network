# Credit-series Round 4, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 4 as it stands for Part D:

- `main` at `01733ea`:
  - #483 (D240): Round 3 merged, ORANGE-059 decided, and the plan for
    step 4 in four parts (4a to 4d);
  - #484 (D241): step 4a, where a transaction names its credit as
    `credit_id = pool_id ∥ credit_serial_id`.
- Red's PR #485 (RED-158, routing by pool id under the engine lock).
- Blue's PR #488 (BLUE-055, D242: routing without the chain walk under
  the lock).
- Orange's PR #487 (ORANGE-060: a pool id cache and a pool-to-series
  index, prototyped).

**Result: 7 clear, 1 with a condition, 0 blocked. Nothing needs the
owner.**

- **Step 4a is TE 2.1 exactly.** The transaction body now starts with
  the pool id, then the serial, joined and not hashed. The pool id must
  be the pool that holds the serial. Black's step 3 tracking note
  ("`credit_id` before the tag") is met.
- **The vectors match by hand.** Black ran its independent Python
  script again on the regenerated `entries.json`:
  - every tid, credit entry hash, pool entry hash, head root, the
    proof, the leveled layers and the closed claim's tid match;
  - each transaction's `credit_id` names the same pool and serial as
    the credit entry that holds it.
- **Red, Blue and Orange add no rule.** They change how fast a node
  finds a transaction's series, never which transactions are valid.
- **#487 and #488 both change `seriesOf` and will conflict.** Both are
  clear. Grey picks how to merge them.
- **One condition, C4, for step 4d (batch versions).** It is not
  needed now. Today a pool id is worked out from the one version of
  each batch the node holds: in `CheckCredit`, in `entry.CheckShape`,
  and in Orange's new caches. Once versions exist, that must become the
  version of the history being judged. Otherwise a node holding version
  A would judge a transaction or entry of version B invalid, instead of
  part of a history it hasn't selected. It could then never switch to B
  when B is heavier. That would be a hard fork, since two nodes with
  the same information would disagree about which ledger is valid. Step
  4d lifts C1, so C4 goes with it.
- **Tests.** `go vet` and the full suite pass on both code PR branches.
  With `-race`: `tx`, `engine`, `node`, `p2p`, `series`, `mempool` and
  `credit` pass on #488, and `series`, `engine` and `tx` pass on #487.
  Black's step 2 id tests still pass, so the series, batch and pool ids
  are unchanged.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #483, D240: the plan for step 4 in parts, ORANGE-059 decided | clear | Plan and builder speed only. Each part is its own Black review, and D240 carries Black's two step 3 tracking notes into every part |
| 2 | #484, D241: `credit_id = pool_id ∥ serial` in the transaction body and tid | clear | TE 2.1 and SB 3.4: the two fields joined, not hashed, so a transaction is locked to one pool and so to one version of its batch. Every tid changes, before any release. `encoding.md` and the vectors are updated, and Black's Python matches them |
| 3 | #484: `CheckCredit` refuses a pool that isn't the serial's (`ErrWrongPool`), and `entry.CheckShape` refuses a transaction of another pool | clear, with C4 for step 4d | TE 3 check 1: the `credit_id` names a pool of a valid batch and a serial in that pool's range. A batch not held yet still waits (`ErrWaiting`), never refused. The pool id comes from the one held version of the batch, which is right while rival versions are refused (C1). See C4 |
| 4 | #484: the engine finds a transaction's series by its pool (`seriesOf`) | clear | A transaction that names a pool no followed series holds is "unknown series" and is dropped, with no offence. One whose batch could still arrive waits. Red checked that a transaction of a pool this node doesn't hold, including a rival version's pool, is dropped in `poolFor` with no offence. A transaction whose `credit_id` disagrees with the section's own pool is a fault in the message itself, the same at every node, so the offence is fair |
| 5 | #484: payment legs carry `pool_id`, the watch view shows it, and the RPC wallet node takes the series id | clear | Wallet and display records. `DecodeLeg` refuses a leg whose transaction names another pool, the check RED-104 made on the series |
| 6 | #485, RED-158 (finding only) | clear | Speed under the engine lock, not a rule. The far chain walk itself stays accepted (no depth limits) |
| 7 | #488, BLUE-055, D242: series are listed under the lock and asked outside it, and recent implied ids are cached | clear | Implied batch ids follow from the series id alone, so a cache of them can never give another answer, and implied batches have no rival versions. `KeyOf`'s answer is only a route: `HandleTx` checks the credit again under the lock through `tx.CheckForm`. Race tests pass |
| 8 | #487, ORANGE-060: `Series.PoolID` caches each pool id once its batch is held, and the engine remembers each pool's series | clear, with C4 for step 4d | Today a held batch never changes, so the cache gives the same answers as working the id out again. The engine's index is checked again with `CheckCredit` on each use, so a stale entry can only cost a lookup. But the pool id cache is keyed by pool index alone. When batch versions can switch, it must be cleared, or keyed by version, as Orange's own comment says |

## Condition C4: pool ids follow the version of the history being judged (step 4d)

**What happens now.** `Series.PoolID(k)` is worked out from the batch
the node holds for pool k. `CheckCredit` and `entry.CheckShape` compare a
transaction's pool id with it. Orange's #487 caches it by pool index.
While rival versions are refused (C1, a release blocker), each batch has
exactly one version at a node, so this is correct.

**Why it matters in step 4d.** SB 7 brings batch versions, selected by
the owner's from(batch k) rule (heaviest chain only, B2.1). Each version
has its own batch_id, so its pools have their own pool ids, and its
transactions name those. A node must still be able to:

- keep a version it hasn't selected as an inactive history;
- check that version's transactions and entries against that version;
- switch to it when it becomes heavier.

If the checks keep using the held version's pool ids, every transaction
of the other version looks like `ErrWrongPool`. The node would treat a
heavier, valid history as invalid. Two nodes holding the same versions
but having selected different ones would then disagree about validity,
not just about selection. That is a hard fork in the owner's sense.

**Condition.** In step 4d:

- every pool id check judges a transaction or entry against the batch
  version of the history it belongs to;
- a transaction of a version the node doesn't select is "another
  history", never invalid;
- any cache of pool ids (Orange's `poolIDs`, the engine's `byPool`) is
  keyed by batch version, or cleared when the selected version changes.

Black checks this in the 4d review.

## Notes

- **For Grey (merging #487 and #488).** Both change `seriesOf`.
  Blue's moves the work outside the lock, and Orange's makes the work
  rarely needed. They fit together: list the series under the lock, try
  the index, and ask the rest outside it. The engine's `byPool` holds
  one entry per pool routed, and only for pools a followed series
  holds, so junk pool ids add nothing. It still grows with the pools in
  use. Red may want a bound on it, which is speed, not a rule.
- **For step 4b and later.** The claim check's guarantee (C3) still has
  to hold at every level whose entry hashes weigh, as D240 records.

## How Black checked

- Read D240 and D241 and the step 4a diff (`pkg/series`, `pkg/tx`,
  `pkg/entry`, `pkg/engine`, `pkg/wallet`, `encoding.md`) on `main` at
  `01733ea`, against TE 2.1 and 3 and SB 3.4.
- Ran the independent Python script from Round 3 on the regenerated
  `entries.json`. Every value matches, and each transaction's
  `credit_id` matches its credit entry's pool and serial.
- Read RED-158 (#485), BLUE-055 and D242 (#488), and ORANGE-060 (#487).
- On #487 and #488: `go vet ./...` and `go test -count=1 ./...`, plus
  the race runs listed above. Black's step 2 tests again on #488.
