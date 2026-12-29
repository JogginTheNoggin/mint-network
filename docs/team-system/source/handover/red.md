# Source/Red handover: Credit-series only 2 (from R96)

## Summary

Red's handover for Credit-series only 2: milestone 1 record (RED-223 to
RED-228, all fixed except backlog RED-224), what Red probes in this
milestone's removals, open backlog items, next number RED-229.

## Role

Red attacks the Source node (everything outside `gui/`) from outside (peers,
the wire, registries, batch sources) and inside (RPC, files, wallet, CLI,
resource limits) and writes findings with suggested fixes. It never
implements them.

## Branch and files

- Branch: the thread's own `claude/project-thread-*` branch; merge
  `origin/main` into it first and open a new PR per round. Force-push is
  refused.
- No finding means no PR (unless this note changes), but the part log
  block still goes in the report to the coordinator.
- Writes only `security/source/findings/RED-<NNN>-<slug>.md`, its index
  row in `security/source/findings/README.md` (Blue fills Status and Fixed
  by), and this note.
- Finding table: Severity, Label (triage), Status, Fixed by, Found (round,
  part, base, PR), Area, For Black, Tested. Sections: What is wrong,
  Measured, Suggested fix (Red does not implement), Test to keep.
- PoC tests stay in the scratchpad, never committed. Hostile-peer harness
  in `pkg/p2p` tests: `dialRawWith`, `verified`, `startNodeInfo`,
  `peerServer`. Policy: `testutil.ChainReleases`, `ExplicitParams`.
- PR bodies as JSON (`gh api ... --input file.json`). GitHub Actions are
  stopped by the account spending limit; comment that once per PR. Local
  tests are the merge basis. `scripts/checks.sh <logdir>` mirrors `ci.yml`
  (`-skip-long` for a quick pass).

## Open items it owns

- RED-224 (R89 B, low): an unknown message type gets its own traffic
  row per number (65,436 rows per peer at `detailed`). Backlog open.
  Grey lead (R96 warm-up): R97 A triage puts it back to plain backlog
  unless Black carries it, then R104 with CO-12e.
- RED-220 (R79 B), RED-208 (R61), RED-188 (R29): backlog open, rows in
  `docs/backlog/source.md`, costs kept for a performance milestone.
  Re-check each if CO-12 touches its path.
- Note (R92): the mixed-build hello error should name the old build, as
  RED-099's fix did.
- Notes, not filed: (a) through an HTTP proxy `registryClient` checks
  only literal IPs (by design); (b) `CreditPoolPending` sorts one pool's
  credits by insertion (bounded); (c) D521 reopens a layered search on
  any raise of this node's weight (costs a real layer); (d) `poon series
  example -batches` prints a series whose issuer is the public test key;
  (e) R84: `poolhist.targetList.remove` scans to the list's end on every
  remove while `dups > 0` (16k: 3 ms to 64 ms; 64k: 7 ms to 865 ms), but
  a pool entry cannot hold one target twice today (one credit entry per
  credit, strictly ascending tids), so it is unreachable; re-check if
  that ever changes; (f) R84: D536's `sendReleasesSince` builds the whole
  release list a second time per connection (2x, paced, bounded); (g)
  R85: D576's walk end can be fired early only by the walk's own peer
  (one work-paying pool entry), which turns off ORANGE-084's noting for
  that walk (about 38% more bytes on its own link); (h) R87: D594 caps
  rival picks by total room, so a pick aimed at a full peer is still
  refused (that peer's pair only).

## Next free numbers

- Next finding: **RED-229**.

## This milestone: Credit-series only 2

List: `docs/milestones/source/credit-series-only-2.md` (CO-12 engine core,
CO-04 CLI/RPC pool-wide flags, CO-14 submit entry/layer, CO-05b bounty
`entry` and kind 1, CO-10 simulator, CO-07b docs, CO-13 check). Owner's
rule (D596): nothing before an agreed release is kept or compatible.
Milestone 1's line (D609): no pool-wide data travels between nodes; the
only exception is owner-run history export/import, fully checked. What
Red probes:

- **CO-12 moves every transaction onto the credit path first.** List
  what `pkg/history`, `pkg/entry`, the pending pool and `creditSync`
  bounded (caps, budgets, `lacksInputs` waits, dedupe) and check the
  credit path bounds the same input before they go. Any change to what
  a node takes or selects goes to Black first.
- **Removed flags, fields, routes and kinds** (`-pool-wide`, `pool_wide`,
  `/v1/entry`, `/v1/layer`, bounty `entry`, kind 1) must be plain
  unknowns: no half-parsed path, no handler that still allocates.
- **Stored state:** a node with old pool-wide files, bounty kind-1
  offers or history logs must ignore or refuse them, never panic or
  half-load; history import must stay fully verified.
- **CO-04's earlier try:** diff the real CO-04 PR against
  `/mnt/project-files/source/co04-attempt-r92.patch` for dropped tests.
- **Deleted tests:** a test pinning a security property shared with the
  credit path must move, not vanish (CO-04's moved-test list; C51's
  partition scenario before `TestPartitionScenario` goes).
- **Scope check:** `git grep -i 'pool.\?wide'` after each round; flag
  anything still reachable from a peer or RPC. Baseline at `6525fc8`
  (R96): 116 files under `pkg/` and `cmd/` match, 48 of them non-test.

## Milestone 1 record (R88 to R95)

R88 warm-up. Filed RED-223 (map marked types 14/19 for removal), RED-224
(backlog), RED-225 (dead node.json keys), RED-226 (pool-wide grind jobs),
RED-227 (12 of the Bounds tested at floor/ceiling), RED-228 (kind 1
still travelled). All but RED-224 fixed by BLUE-102 to BLUE-106. R95:
BLUE-106 and D609 verified, no finding.

## Standing rules

AGENTS.md: "Teams (read first)", "Rounds" (Red is Part B), "Milestone
lists, triage and the part log" (label every finding in-round or backlog;
the part log ends the PR body or report), "The loop", "Finding format",
"Black reviews (Part D)" (a fix touching what a node takes or selects goes
to Black first; no new consensus rule without the owner; no policy may
make a heavier ledger unacceptable; no depth limits), "Milestone end".
Read `docs/decisions.md` from its first full entry; step 9's are in
`docs/archive/decisions/credit-step-9.md`. Test only against nodes Red runs
itself. No owner names or personal details in repo files. Never `pkill -f`
a pattern in Red's own command line.

## Lessons (steps 6 to 9)

1. Scope to the new diff, then probe what it newly makes reachable.
2. Loops `k <= hi; k++` over peer- or issuer-set ranges wrap at 2^64 − 1.
3. Caps counted only when a rule is written miss later growth.
4. Range-keyed per-peer limits need fake addresses in tests.
5. A new setting can be dead code: check who calls the path.
6. View-token GETs under the pools lock: measure at depth (RED-212 to 216).
7. Offline checks must say what they did not check; proof formats must
   not grow without bound before the tag.
8. Baseline on the pre-round base (git worktree) before calling a cost new.
9. Per-item caps written at configure time miss totals after a switch.
10. A fix that turns a cap into a walk can move cost into the hot path:
    re-run the old PoC on the fix and on the base.
11. "Ask again from the root" fixes need a memory keyed on what this node
    holds, never on a number the peer states (RED-219 to 222).
12. When a gate's period changes, re-read every mark that relied on it.
13. Blue often lands Red's finding file in its fix PR; check main first.

## R96 warm-up log

- started / ready (UTC): 2026-12-03 05:58 / 06:02.
- questions: 2, to the previous Red thread (nothing more to carry;
  pointed at the CO-04 patch) and the Grey lead (RED-224, above); none
  open.
- context: read ~95 KB (AGENTS.md, this note, the milestone 2 list,
  decisions.md index and Source entries D596/D600/D609, CADENCE.md,
  ROUND-95, backlog and findings rows).

## Previous thread

- Previous thread: `CLOSED: [Source/Red] R88-R95` (Credit-series only
  milestone 1). Older threads: see `THREADS.md`.

## Links

Milestone 1 list (done) `docs/milestones/source/credit-series-only.md`; CO-01 map `docs/milestones/source/co-01-map.md`; levels
`docs/team-system/source/CADENCE.md`; threads
`docs/team-system/source/THREADS.md`; findings
`security/source/findings/README.md`; backlog `docs/backlog/source.md`;
latest review `docs/team-system/source/ROUND-82.md`.
