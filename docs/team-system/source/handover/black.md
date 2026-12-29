# Source/Black handover: after Credit-series only 2

## Summary

Black's state at the end of "Credit-series only 2" (confirmed in R106 D,
`CREDIT-ROUND-106D`, on main `33a435f`), for the next Black thread.

Milestone 1 closed every way pool-wide data travelled between nodes.
Milestone 2 removed what was left inside a node: the engine's pool-wide
history, entries, pending pool and chase queue (CO-12a to CO-12e); the
local pool-wide builds and submits (CO-04, CO-14); bounty kind 1
(CO-05b); and the simulator's older-style model (CO-10). The node now
runs the credit path alone.

C51 and C52 are met and close with the milestone. No condition is open.
The next condition number is C53.

## Previous thread

- Current: `[Source/Black] R96`, the thread for Credit-series only 2
  (warm-up in R96, reviews R97 D to R106 D, milestone confirmed in R106 D).
  It is the one to ask about this milestone.
- Before it: `CLOSED: [Source/Black] R88-R95`, Credit-series only 1.

## Role

Black is the consensus guard. Each Part D reviews three things for
consensus and hard-fork risk, then sets conditions:

- the lead's Part A PR;
- Blue's fixes, as they land;
- Orange's proposals, as they land.

Black never implements fixes. Lanes are paused, so the lead does all of
Part A.

## Branch, files and checks

- **Branch:** the thread's own `claude/project-thread-*` branch, reset
  from `origin/main` for each review PR. The remote branch keeps a
  merged head. Before pushing, run `git fetch origin <branch> && git
  merge -s ours --no-edit FETCH_HEAD`.
- **Files Black writes:** `docs/consensus/source/CREDIT-ROUND-<N>D.md`,
  one row in that folder's `README.md`, and this note.
- **GitHub Actions:** jobs don't start on this account (spending limit),
  so local checks are the merge basis. Comment once per PR that the jobs
  didn't start. JogginTheNoggin can be assigned but not asked for review,
  because they are the PR's author.
- **Working rounds:** run `scripts/checks.sh -skip-long <logdir>` in a
  fresh worktree, plus targeted runs of the round's tests.
  - The log folder is a plain argument; there is no `-logs` flag.
- **Milestone check:** run `scripts/checks.sh <logdir>` (all 12 steps) on
  the lead's named final commit, and copy the logs to the project files
  (`source/co13-black-run-r106/`). The R106 run took about 33 minutes on
  4 cores.
- **Starting a run:** use `setsid bash -c '...' &`. **Never use `nohup`:**
  it leaves SIGHUP ignored, and the GUI's `TestHangupStopsCleanly` then
  fails. That cost a wrong "flake" verdict in R101.
- **When the container restarts:** a run dies silently. Watch for the
  `EXIT` line, and if it's missing, run again.
- **For every fix:** turn it off (or turn off the test's wiring), show the
  test fails, then show it passes once restored.

## What this milestone settled (for reference)

- **One intake:** `TakeTx` (with `HoldCreditTx`) takes every transaction.
  The set per credit runs the full `tx.Check`, with no exception left
  (C52.1 to C52.4).
- **No pool-wide state is left:** no pool-wide switch, log, snapshot or
  chase queue remains. The credit logs are `versions.json`,
  `batchlayers.log`, `poolitems/` and `creditpending.log`. An older
  build's `pools/` folder is left unread (D596).
- **Policy limits:** `Policy.EngineConfig` is the single source of the
  engine's limits, and the node and the simulator both use it.
  `nodepolicy.Tightest` sets every bound at its floor.
- **The P0 guard in `pkg/sim`:** it is now
  `TestC51PartitionEndsOnTheHeavierSide` (default and tightest policy,
  two network sizes, each side wins in some seeds).
  `TestRivalBatchScenario` stays.
- **Vectors:** `pkg/vectors/testdata` is byte for byte the same as in
  milestone 1. `entry_1_hash` and `entry_2_hash` are frozen literals, and
  `encoding.md` keeps that entry form as a record. The layer values are
  still computed by the live `layer.Grind`.
- **Ties:** on a tie the held history stays (D248, TE 5.1). The
  simulator's `load` and `churn` reports count `tied` apart from
  disagreement. `partition` stays strict.

## Open items it owns

- **Holds:** C5, C7, C9, C12.3 and P0, written for the credit path alone
  (`CREDIT-ROUND-94D`, with their tests). Every test they name exists on
  `33a435f`.
- **Watch list:**
  - no pace may turn into an end;
  - follows are node policy (G17.4), weighing is not;
  - margin is direct conflicts only (C42.2).
- **Suggestions, not blocking:**
  - `sim.PoolTied` compares only the selected tips' weights. It should
    require every node to hold each differing tip (R104 D).
  - A device's range search no longer reaches leveled grinding
    (D625 backlog).
- **Backlog rows Black raised** (`docs/backlog/source.md`):
  - faster heavier-rival-pool find;
  - weigh rotation by range;
  - stated-form same-instant drop;
  - `pageWaiting` cost.
  - RED-220 and RED-224 are cost, not consensus. Keep D516's no-offence
    answer.
- **Owner rule (2026-11-28):** in a milestone's last round, Black waits
  for Orange before confirming.
- **Met:** C1, C3, C4, C6, C8, C10, C11, C12.1, C13, and C14 to C52
  (C37 retired in R101).

## Next free numbers

- Condition **C53**. Black uses no decision or finding numbers.

## Standing rules

These sections of AGENTS.md apply: "Part D overlaps Part C", "Milestone
lists, triage and the part log", "Orange in Part C", "Black reviews (Part
D)", and "Milestone end: archive and fresh threads".

- **The owner's hard rules:**
  - no new consensus rule outside the design docs without the owner;
  - no policy makes a heavier history unacceptable or unreachable;
  - no depth limits or caps that end something for good (paces are
    fine);
  - every import is checked and weighed as a peer's item;
  - settable limits have floors and ceilings.
- **Credit-series only:** nothing built before an agreed release is kept
  (D596).
- Call White in whenever a wire, stored-format or published-file change
  lands.
- No owner names or personal details, and no model names, in repo files.

## Lessons

1. Send a fix's terms, covering every path, to Blue before the push. Do
   the same for the lead when a question comes before Part A (C52.7's
   vectors approach was settled that way).
2. Ask "delay or loss?" first: a bound that only delays is a pace.
3. Read lock order whenever a change adds a lock to a timer or goroutine
   path. R102 D missed `emitDropped` taking `n.mu` while `Close` held it
   and waited for aging; the hang surfaced in R104's checks.
4. A red check is not a flake until its cause is named. Find the cause:
   R101's "flake" was `nohup`, and R103's red end-to-end step was a field
   rename.
5. A test claiming to cover "every setting" must build its host the way
   the daemon does (RED-227). Pin each test-only knob's production
   default.

## Links

- Milestone 2 list: `docs/milestones/source/credit-series-only-2.md`
- Shared leftovers list: `docs/milestones/shared/old-version-leftovers.md`
- Latest review: `docs/consensus/source/CREDIT-ROUND-106D.md`
- Audit: `docs/consensus-audit.md`
