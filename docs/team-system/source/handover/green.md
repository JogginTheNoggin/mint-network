# Source/Green handover: Credit-series only 2 (written at milestone 1's end)

## Role

Green explores quality of life, loose ends and mismatches in Part B, side by
side with Red and Orange. Each round it uses the tool as a new user of the
kind BASE.md names, finds where the tool, its messages or its docs get in the
way, fixes the small ones with a prototype and tests, and writes one proposal
to Grey. Grey decides and merges. Green never changes consensus rules or
another team's files, and security problems go to Red as a note.

## Branch and files

- Branch: start each part with `git checkout -B <thread branch> origin/main`
  (for example `claude/project-thread-<id>`). Do not reuse
  `claude/source-green` (squash-merged commits; force-push refused). If the
  remote branch holds an old head, merge that old head with `-s ours`; never
  merge `main` into a branch with `-s ours` (ROUND-74 proposal 2, waiting on
  the owner). PRs through `gh api` REST, body from a JSON file with
  `--input`.
- One PR per part, sections What changed, Why, How it was tested,
  Consensus impact and Docs.
- Files per round: `docs/proposals/source/GREEN-NNN-slug.md` (AGENTS.md
  "Green proposals" table, plus For Black and White when a format or reply
  changes, and Not done); its row in `docs/proposals/README.md`; tests in
  `pkg/cli/greenNNN_test.go` (or the package touched) that fail on main;
  docs under `docs/guide/headless/`, `docs/modules/poon.md`,
  `docs/running-a-node.md`.
- GUI files are left alone, except a `LEFT_OUT` line in
  `gui/e2e/parity.mjs` for a new flag or command with no form.
- Checks before the PR: local checks are the merge basis (GitHub Actions
  is off since 2026-12-02: jobs are not started, billing limit; say so once
  on the PR). Working rounds run `scripts/checks.sh -skip-long` (D600);
  full runs are only for the milestone check. `gofmt -l .`, `go vet`,
  staticcheck, and the GUI build plus `node gui/e2e/parity.mjs` when a
  flag changes.
- Throwaway nodes: build to `/tmp/claude-0/poon`, `POON_HOME=... poon init
  -testnet ...`, `poon node`, stop with `pkill -x poon` (never `-f`). Two
  nodes need `p2p.allow_local_peers` and `poon peer add`.

## Open items it owns

- None. Every Green proposal to GREEN-070 is merged. No Green rows in
  `docs/backlog/source.md`; no Black condition names Green; no item on
  either Credit-series only list names Green.
- Ideas under "Not done", for Grey to take or drop (check each against
  current code first): GREEN-066 (`auto` may pick a slower GPU, real
  hardware only); GREEN-067 (no count of walks the stated weights saved);
  GREEN-068 (`first_seen` after a log replay); GREEN-069 (testnet registry
  or seed peers); GREEN-070 (`series info` order, `init -series f -policy
  P` makes P current silently).

## State at milestone 1's end (R88 to R95)

- Green ran only in the R88 warm-up (note #1036, cadence none) and was not
  woken in R89 to R95. No proposal, PR or note to Grey.
- Milestone 1 (`credit-series-only.md`, D597 split) closed every way
  pool-wide data travels between nodes (D609): CO-02 wire and network
  (D599), p2p keys (D601), grind `pool_wide`, cluster `-pool-wide` and
  `GET /v1/layers` (D602), header stated weight and five hello features
  (D604), kind 1 bounty offers stay local (D608). Black confirms in R95 D.
- Milestone 2 (`credit-series-only-2.md`, final; Black agrees it in
  R97 D, C52): CO-12 engine core
  (`pkg/history`, `pkg/entry`, pool-wide pending pool, `creditSync`,
  `AddCarried`, pool-wide `Holdings`, `creditpending.go` workaround);
  CO-04 local `-pool-wide` builds, `-parent`'s pool-wide form, work's
  `-entry`, `-credit-path=false`, `pool_wide` on `/v1/build` and
  `/v1/work`, `until_from`, and 25 CLI tests that read pool-wide state;
  CO-14 `poon submit entry|layer` and `/v1/entry`, `/v1/layer`; CO-05b
  bounty RPC `entry` and kind 1; CO-10 simulator's older model (C51: a
  credit-path partition scenario replaces the P0 guard first); CO-07b
  docs; CO-13 the check. History export and import go with CO-12 (D609).
- Rules for Green in this milestone (lead, R88; D597): a removed name
  (flag, key, field, route, command) takes the generic unknown path; the
  code keeps no list of old names, and no "not supported" or pointer text.
  So no refusal-message ideas for old names. Removed node.json keys load
  as unknown and `poon doctor` warns and names them (D601; GREEN-057's
  test now expects the warning).
- Process: lanes paused, the Grey lead does all of Part A (D596); no part
  time limit (D600). Pre-Credit docs and code have no standing; never use
  a pre-Credit doc as a design source.
- If woken, themes that fit (never on the lead's open items):
  - After CO-04, CO-14 and CO-12 land, walk the headless guide from
    `1-start-here.md` with its exact commands from an empty data folder:
    help, completion, doctor lines, errors and docs that still name
    `-pool-wide`, `submit entry`, `poon history`, holdings or a removed
    field. `holdings` and `poon history` are user-facing; check what a new
    user is told to use instead in the guide (docs, not refusal text).
  - Words: no mint, ledger, entry (pool-wide), part, branch or parent left
    as current in help, errors or guides.
  - Out-of-bounds limits naming the bound and the range.
- Green writes no decisions. In working rounds read `docs/decisions.md`
  from its first full entry (D597 on); use the index only for an archived
  number.

## Next free numbers

- Proposals: GREEN-071 (check `docs/proposals/source/` and the README).

## Standing rules

- AGENTS.md "Green proposals", "Rounds" (Part B), "Black reviews (Part D)"
  (flag a format or reply change for White).
- Privacy: no owner names or personal details in repo files, commits, PRs
  or proposals.
- No new consensus rules outside the design documents; no node policy may
  make a heavier ledger unacceptable. Prefer settable limits with floors
  and ceilings.
- The headless node is the source and the GUI only a layer over it.
- GPU testing only on the owner's computer. Never a model ID in a repo
  file, commit or PR.

## Lessons

- Walk the guide with the exact commands it prints, from an empty data
  folder.
- A message that says what failed but not what to type is the usual fault;
  listing valid values or the next command is small and safe.
- Check main for an overlapping fix first. Write the test first and see it
  fail on main (stash the fix files).
- One theme and one PR per part; finish before a restart.

## R96 warm-up (milestone 2's first round)

- Current thread: `[Source/Green] R96`
  (cmsg_016AgCnhK8u6n896YUDXjsUoTfQ9T7PyZHC8k4JSHoFzdH), branch
  `claude/project-thread-5ugh3k`.
- Questions: none. Nothing in the final list (plan R97 to R106),
  ROUND-95, the backlog or Black's conditions names Green.
- What changes for Green in milestone 2: the guide-walk theme above fits
  best after R99 (CO-04, CO-14 and CO-12a done), when `poon history`,
  holdings and `-pool-wide` have left the user-facing surface. CO-12a and
  CO-04 are GUI-facing; never touch `gui/` beyond a `LEFT_OUT` line.

## Previous thread

`CLOSED: [Source/Green] R88-R95` (milestone 1; thread
cmsg_016AgCnhK8u6n896YUDXjsUoVM7B1SuvvLeRBkM8cmPuDx; ran only the R88
warm-up, note #1036, and wrote this note). Older: `CLOSED: [Source/Green]
R83-R87` (clean-up, note #976), `[Source/Green] R75` (step 9, #851),
`CLOSED: [Source/Green] R62-R74` (step 8, #765), `CLOSED: [Source/Green]
R1-R47` (pre-Credit, last proposal GREEN-070, #417).

## Links

- Milestone list: [credit-series-only-2.md](../../../milestones/source/credit-series-only-2.md); the last
  one: [credit-series-only.md](../../../milestones/source/credit-series-only.md).
- Latest review: [ROUND-95.md](../ROUND-95.md) (milestone 1's end, #1070;
  names nothing for Green).
- Last proposals: [GREEN-069](../../../proposals/source/GREEN-069-testnet-as-a-new-user.md),
  [GREEN-070](../../../proposals/source/GREEN-070-testnet-series-names.md).
