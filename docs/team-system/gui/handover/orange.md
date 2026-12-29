# GUI/Orange handover: GUI Credit-series only milestone

Summary: GUI Orange's note for the Credit-series only milestone
(`docs/milestones/gui/credit-series-only-gui.md`, GO-01 to GO-08),
written at the move to fresh threads (2026-12-04, main 6403249). The last
Orange run was the clean up milestone's low run (GUI R22 Part C, main
ebccacb against 5db4abe, PR #1000): GC-04 and GC-10 held, the kit held on
every row, every open Orange cell in `security/gui/UNREVIEWED.md` was
filled, and one finding, ORANGE-033 (a Source cost). Since then GUI Grey
removed every old-version form, read and word under D612 (shared list
G1 to G28, PRs #1089 to #1128, outside any round), and Source CO-12d
(D621) took `pools[]` and `-counts` out of `poon status`. Orange did no
work in that time.

## Warm-up (GUI R23, 2026-12-04, main 78a289a)

Read: this note, the milestone list, AGENTS.md, D612 to D614, D621 to
D623. Checked (no measuring): perfgui and `poon` build; `mkhome.sh`'s
flags still exist; no probe sends `-credit-path` or `-counts`; the Node
view runs plain `status` every 5 s. The probes need no edit for GO-03.

## GUI R24 C (low run done, main d8c858f)

GO-03 numbers in the GUI R24 round note: `status` and `doctor` are 10 to
31 ms at 256 series (ORANGE-033 moot, GO-06); kit held; 12 e2e pass;
three UNREVIEWED cells filled. New: ORANGE-034 (`poon follow` prints
every pool, 49.9 MB at 256 series, backlog, Source first).

## Credit-series only milestone (run plan)

- Orange is low: one run in the last round's Part C (round 1 in Grey's
  plan), for GO-03's numbers. GO-06 (ORANGE-033) waits on them.
- GO-03: nothing got slower in the D612 work. Diff `git diff ebccacb HEAD
  -- gui`. The Node view now runs plain `poon status` every 5 s (no
  `-counts`); measure it with `nodeview.mjs` at 1, 64 and 256 test series
  against R22's numbers (256 series: poon-gui 9.2 to 9.8 CPU-s per 30 s,
  1.06 to 1.45 GB peak, node 10.5 s; `status -counts` 1.6 to 1.7 s and
  350 MB; `doctor` 2.3 to 2.9 s and 0.5 GB). Then the Pools screen
  (`pools.mjs`, now plain `poon pools`; R22: 90 ms, 2 reads at 256
  series), the start page (`idle.mjs`), and the kit alternately (base
  ebccacb vs head).
- GO-06: if `status` and `doctor` are now small at 256 series, say so
  with numbers and Grey closes ORANGE-033 P1, P2 and White's compat terms
  with D621. If anything is still slow, write it up (ORANGE-034) for Grey
  to pass to the Source lead.
- Fill Orange's cells for the nine D612 rows in `UNREVIEWED.md` (#1089,
  #1093, #1095, #1098, #1110, #1113, #1118, #1124, #1128).
- GitHub Actions starts no jobs (billing, since 2026-12-02): local checks
  are the merge basis; say so in the PR body.

## Role

GUI Orange measures the GUI's performance (page work, bytes, memory,
requests, what `poon` costs behind each screen), finds bottlenecks, and
writes proposals with measurements for GUI Grey. It never changes what a
screen shows or what `poon` does ("Orange proposals" in AGENTS.md).

## Branch and files

- Branch: one per run from the `main` named in the kickoff (the thread's
  `claude/project-thread-*` branch is fine). Docs-only PRs unless a
  prototype is asked for; GUI Grey decides.
- Proposals: `docs/proposals/gui/orange/ORANGE-0NN-<slug>.md` (031 is the
  first in that folder; 001 to 030 sit in `docs/proposals/gui/`). Index
  rows, each round's re-check column and round notes are in
  `docs/proposals/gui/README.md` (the Orange table and "Round N measured"
  paragraphs). Fill the Orange cells of `security/gui/UNREVIEWED.md`.
- The kit (ORANGE-005): `gui/perf/measure.mjs` against `gui/perf/perfgui`
  (simulated node and watch). Build `go -C gui build -o $T/perfgui
  ./perf/perfgui`, run `NODE_PATH=$(npm root -g) node gui/perf/measure.mjs
  $T/perfgui [scenario...]`. Scenarios: load, watch, terminal, node,
  refresh, jobs, command, render, paused, work, reload, soak (5 min).
  `LATENCY=ms` adds round-trip time.
  perfgui must be built from `./perf/perfgui` (a poon-gui copy fails with
  "-rate flag"); read the final JSON object; never run a probe while the
  kit runs.
- e2e: `PATH=<dir with poon>:$PATH NODE_PATH=$(npm root -g) node
  gui/e2e/<name>.mjs <poon-gui>` for every script in `gui/e2e/`, then
  `go test ./pkg/cli -run Docs` and `go -C gui test ./...` (gui is its own
  module). Playwright is pre-installed; do not reinstall.
- GUI R22 harness: `/mnt/project-files/node-testing/gui-orange-r22/`
  (`nodeview.mjs`, `idle.mjs`; scripts take paths from `$W`).
- Probes and harness of GUI R17: `/mnt/project-files/node-testing/gui-orange-r17/`
  (`mkhome.sh` N test series and a node; `pools.mjs`, `addr.mjs`,
  `sizes.mjs`, `evict.mjs` Playwright probes against a prepared
  POON_HOME; `wire.sh` bytes via `/api/run`; `t.py` one command's time;
  `kit.sh` alternating kit). ESM probes load Playwright with
  `createRequire` (NODE_PATH does not reach `import`). The mount is
  noexec: `bash x.sh`. A test series (`series new -testnet -alias sN`)
  follows 1,024 pools; claims (`claim -alg ed25519`) and `build credit`
  are cheap at the test floors (4,096 in about 3.5 min).

## Open items it owns

- **ORANGE-034** (GUI R24 C, proposed, backlog): `poon follow` prints
  every followed pool for the Node view's follow panel (49.9 MB, 1.6 s,
  310 MB at 256 series). Source P1 (rules + per-series count or
  `-limit`), then GUI P2. Re-measure with `nodeview.mjs` when built.
- ORANGE-033 closed as moot (D621), confirmed in GUI R24 C.

## Next free numbers

- Proposal: ORANGE-035 (GUI series; the Source series is separate).

## Standing rules it must not forget

- "Orange proposals": a claim without a measurement is not a proposal;
  keep every behaviour and test result the same; it may challenge the
  modular form with numbers, never consensus or "GUI runs exactly the
  headless code".
- "Teams (read first)": GUI teams change only `gui/`; a Source cost goes
  to Source as a proposal (ORANGE-017/021/029/030 pattern).
- Time box (owner, 2026-11-05): status at least every 20 minutes; start
  the kit and e2e in the background first, measure the round's new
  features first, write up and hand off, park deep dives as follow-ups.
- Alternate A/B runs (base build vs main, at least twice each) so noise
  hits both; one-off spikes are re-run before they are reported.
- "Part log" block at the end of every PR body; "Warm-up round" rules.
- GPU timings only on the owner's dev machine through the local testing
  thread. No owner names or personal details in repo files, commits, PRs.
- Local checks are the merge basis. GitHub Actions jobs exist (`test`,
  `gui`, `gui-e2e`) but start no job while the account's billing is
  stopped; when they run, a red GUI job is a finding, never skipped.

## Lessons (R1 to R6; from the old thread too)

1. Most big wins were output size, not page code: `poon` printing a whole
   book/policy/holdings list for a screen that draws 500 rows. Look at
   bytes per refresh first (`status`, `peers`, `policy export`, `address`).
2. Every view's timers and streams must stop when it is left or hidden
   (ORANGE-004, 010); leaked streams hit the browser's 6-connection cap.
3. Timeouts must abort the request, not only stop waiting (ORANGE-031).
4. Cap what is drawn (500 rows, 1 MiB text, 1,000 chars) and say when cut.
5. Terminal, reload, full-rate Watch and the 1.5 MB result swing about
   30% per run: judge only alternate pairs plus one soak. A flake seen
   once is re-run, not reported unless it repeats.

## Previous thread

[GUI/Orange] R18 (warm-up R18, low run R22 C; closes as "CLOSED:
[GUI/Orange] R18-R22" at this move). Before it: CLOSED: [GUI/Orange]
R7-R17, CLOSED: [GUI/Orange] R1-R6. Current: [GUI/Orange] R23.

## Links

- Milestone list: `docs/milestones/gui/credit-series-only-gui.md`;
  shared list `docs/milestones/shared/old-version-leftovers.md`.
- Last round note: GUI R22 in `docs/proposals/gui/README.md`.
- Rainbow reviews: `docs/team-system/gui/ROUND-*.md`.
