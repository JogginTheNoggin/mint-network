# RED-159: The tally never forgets a layer, so layers on targets the node later drops stay counted and held for good

| Field | Value |
| --- | --- |
| Severity | Low now, medium once step 4c wires it in (memory grows with every layer ever taken, about 180 bytes each, with no bound) |
| Status | fixed |
| Found | Credit-series Round 5 Part B, on `main` @ `838fd0f` (D245, step 4b) |
| Area | `pkg/tally/tally.go` |
| Fixed by | `claude/project-thread-ggo8dt` @ 996d52a (BLUE-056) |
| For Black | Not a rule. D245 leaves G9.2 ("a layer counts only while its target is held") to the caller. The caller can only do that with a way to forget. |

## What is wrong

`Tally` has `Add`, `Layers`, `OwnCredit`, `OwnPool` and `History`, and nothing that removes a layer. Its `seen` set (every layer hash ever counted) and its `sums` map (one per level and target) only grow.

G9.2 says a layer counts only while its target is held at that level. That covers the selected history, an inactive one, a pending credit entry, a pending transaction or a held batch version. Targets stop being held all the time:

- a pending transaction expires;
- a pending credit entry ages out (G7.4, G13.2);
- an inactive history falls out of the top K (G10.5);
- a batch version loses.

When that happens, its layers should stop counting and be freed. With this API, they stay in `sums` (counted again if the target comes back by another route) and in `seen` for good.

The cost to an attacker is one layer at the minimum strength each time. That is 2^16 hashes on the testnet, or 2^12 on the sim floors used in the R49 runs. A peer can keep the node taking layers on pending transactions it sends and lets expire. Each layer then holds memory for the life of the process. For comparison, pool-wide layers today are pruned with their entries (the top-K pruning in `pkg/history`).

A side note: `OwnPool` adds p's layers under the lock, then each credit entry's under the lock again. A layer added between those steps lands in one part and not the other. All sums only grow, so this never makes a history look lighter than it was. It only means two calls at the same moment can disagree slightly.

## How I checked it

A throwaway test (copy not needed, it is three lines) adds 200,000 layers on 200,000 targets to a `Tally` and measures the heap: **181 bytes held per layer**. Ten million layers hold about 1.8 GB. Code read: no method removes from `seen` or `sums`.

## Suggested fix (Blue's call)

- Add `Forget(level, target)` to drop a target's sum, and keep `seen` per target (a set of layer hashes under each key) so forgetting a target frees its layers' hashes too. Step 4c calls it whenever a target stops being held: pending expiry, top-K pruning, a pending credit entry dropped, a batch version that loses.
- Or key `seen` by (level, target, layer hash) and drop the whole key on `Forget`.
- Add a test: after `Forget`, the target's layers neither count nor take memory, and adding one of them again counts it as new.

## Not tested

The engine's use of it, which comes in step 4c.

## Resolution

Fixed by BLUE-056 (D246):

- `Tally.Forget(level, target)` drops the target's sum and its layers' hashes; a layer on it added again counts as new. `Targets()` counts what is held.
- The seen set is kept per target (a layer's hash covers its level and target, so each still counts once).
- `OwnPool` reads p and its credit entries under one hold of the lock (the side note).
- Step 4c calls `Forget` on pending expiry, a pending credit entry aged out, top-K pruning and a losing batch version (noted in D246 for Grey).
- Test: `pkg/tally` `TestBlue056Forget` (counts, re-adds, other targets untouched; 100,000 layers forgotten free their memory). It fails with `Forget` not dropping the target.
