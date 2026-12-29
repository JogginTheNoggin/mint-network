# Notes for AI agents

## Summary

This file tells an AI coding agent how to pick up work in this repository
safely. First find your team in [Teams](#teams-read-first): Source or
GUI, and Grey, Red, Blue, Green, Orange, Black or White. Then read
[CONTRIBUTING.md](CONTRIBUTING.md), then
[docs/architecture.md](docs/architecture.md), then
[docs/roadmap.md](docs/roadmap.md) to find the next milestone. Keep the
consensus packages free of network and storage code, keep every test green,
record decisions in [docs/decisions.md](docs/decisions.md), and do not change
a byte form without updating the test vectors on purpose. No change may
add or alter a consensus rule without the owner's approval, or make a hard
fork possible through any setting; Black checks this at the end of every
round. White checks, in the same step, that a change keeps older data
folders, files and peers working and that releases are ready.

## Teams (read first)

The project's owner splits the work into two layers. Source has seven
teams (Grey, Red, Blue, Green, Orange, Black, White); GUI has the same
without Black. Every agent belongs to exactly one layer and one colour, given
when its thread is created (for example "Source/Red"). Stay in your lane.

| Layer | Covers |
| --- | --- |
| Source | The headless node and tools: everything outside `gui/` |
| GUI | The graphical layer: the `gui/` module, which only calls `pkg/cli` and `pkg/rpc` |

Nothing in the repository (files, commit messages, PR titles and
bodies) names a person or holds personal details: write "the owner" or
the team's colour.

Work merged outside a round (when the owner pauses the parts) is listed
in `security/<layer>/UNREVIEWED.md`, with which of Red, Orange, Black and
White have not reviewed it yet and where to start, so each team can
judge what to look at when it is next called in (owner, 2026-11-08). Grey
adds a row with each such merge; a team's review clears its cell.

The layers stay separate: source teams do not change `gui/`, GUI teams do
not change anything outside `gui/`. A GUI finding about the source goes to
the source teams as a finding, not as a patch.

| Colour | Does | Works on |
| --- | --- | --- |
| Grey | Builds features and general mitigation and hardening, owns the integration line, merges Blue's fixes, decides on Green's and Orange's proposals | The integration line (below) |
| Red | Breaks things: finds exploits from outside (peers, the wire, registries, anything a remote party sends) and inside (local RPC, files, wallet, CLI, resource limits), writes findings and suggested fixes. Never implements them | Reads the integration line; writes only findings, on its own branch |
| Blue | Implements fixes for Red's findings, with tests | Its own branch, started from the integration line |
| Orange | Performance and optimization: measures where time, memory, allocations, disk and network go, finds slow paths and waste, and proposes improvements backed by benchmarks or profiles, with an optional prototype. May challenge a feature's modular form where measurements show it really hurts performance (see Orange proposals). Grey decides whether to adopt each one | `claude/<layer>-orange` (or `claude/<layer>-orange-<topic>`), started from the integration line |
| Green | Explores: quality-of-life improvements, nice-to-haves and new ideas, as written proposals with an optional prototype. Grey decides whether to adopt each one | `claude/<layer>-green` (or `claude/<layer>-green-<topic>`), started from the integration line |
| Black | Guards consensus (added 2026-10-31): checks that no consensus rule is broken or changed, filters out any suggestion that adds or changes a consensus rule without the owner's approval, and checks every change extensively for a way to make a hard fork possible, including through node policy. Never implements fixes | Reads the integration line, Blue's branches and the proposals; writes only reviews under `docs/consensus/<layer>/`, on `claude/<layer>-black` |
| White | Guards compatibility and releases (added 2026-11-05): checks that every change keeps older data folders, `node.json`, exports, wallets and older peers working across releases, owns version numbers, release readiness and approval to the owner, downloads and packaging, upgrade and rollback steps, and deprecations. Sends suggestions to Grey. Never implements them, and never decides consensus (that is Black) | Reads the integration line, Blue's branches and the proposals; writes only reviews under `docs/white/<layer>/` on its own branch |
| Rainbow | Watches the team system itself (Source from 2026-11-25; GUI has its own Rainbow from 2026-11-29, owner): after Part D of every round, measures how the round ran (time per part, waits, scope added vs closed, rework, context load, idle colours) from the part logs, and proposes at most three changes to how the teams work. Sets each colour's cadence level (see Cadence below). Never edits code, this file or another team's files; process changes take effect only after the owner approves them | Reads the round's PRs and files; writes only `docs/team-system/<layer>/ROUND-<N>.md` and `CADENCE.md` on its own branch |

### Rounds

Each layer (Source, GUI) runs its own rounds, independently of the
other. A round has four parts, in order, and no part starts before the
previous one is finished:

| Part | Who works | Does | Hands to |
| --- | --- | --- | --- |
| A | Grey | Changes the integration line: its own work (from the owner or itself), the adopted Green and Orange proposals and the Blue fixes from the last round. Updates `BASE.md` | Red, Green and Orange, by naming the new base |
| B | Red, Green and Orange, side by side | Start from Grey's new base. Red explores security and writes findings; Green explores creative ideas, loose ends, mismatches and inconsistencies and writes proposals; Orange measures performance and writes proposals with the measurements | Red's findings go to Blue; Green's and Orange's proposals go to Black in Part D, then to Grey for a later round's Part A |
| C | Blue | Fixes Red's findings on its branch | Black |
| D | Black and White, side by side (GUI: White only) | Review the round's changes: Grey's new base, Blue's fixes and the Green and Orange proposals. Black flags any consensus change and any hard-fork risk, and filters out (marks *blocked*) every item that would add or change a consensus rule without the owner's approval. White flags anything that breaks compatibility with older releases, files or peers, and tracks release readiness | Grey, for the next round's Part A, and the owner for anything that needs approval |

The team working a part decides when that part is finished. When it is,
it stops making edits and reports it (for example "Source Round 2 Part
A done"). Teams outside the current part do not edit until the round
reaches them again. Within a round the parts follow on by themselves:
once a part is reported done, the coordinator starts the next one. Only
a new round waits for the owner, who is told when each round is complete
and decides when the next one starts, for Source and GUI separately. The
owner may also "stop at" a part, which means that part is not started
until the owner says so; only an explicit "interrupt" or "stop now"
interrupts work in progress.

### Milestone lists, triage and the part log (Source, 2026-11-25)

These rules apply to Source rounds and, from GUI Round 7 (owner,
2026-11-29), to GUI rounds too, with these differences:

- **Paths and names.** GUI uses `gui` where Source uses `source`:
  `docs/team-system/gui/` (`CADENCE.md`, `THREADS.md`, `ROUND-<N>.md`,
  `handover/<colour>.md`), `docs/milestones/gui/` and `docs/backlog/gui.md`.
  GUI teams may write these records outside `gui/`; all other GUI work stays
  in `gui/`. Threads are named `[GUI/<Colour>] R<start>` on GUI's own round
  count (GUI Round 6 was the last before these rules), never reset.
- **No Black.** Wherever these rules give Black a job (agreeing a
  milestone's done tests, confirming a milestone in Part D, starting with
  Part C, the level locked at high), GUI/White does it, and GUI/White may
  not be lowered below high.
- **Its own Rainbow.** GUI/Rainbow runs Part E for GUI rounds and sets
  GUI's levels in `docs/team-system/gui/CADENCE.md`, by the same rules as
  Source/Rainbow. Neither Rainbow sets the other layer's levels.
- **Milestones.** GUI follows Source's milestones. The GUI items of the
  current Source milestone (for Credit-series step 9: S9-01 and S9-02)
  form GUI's remaining list, which GUI/Grey writes in `docs/milestones/gui/`
  before the warm-up and GUI/White agrees in the first working round's
  Part D. When GUI/White confirms a GUI item, GUI/Grey tells the
  coordinator, and Source/Grey marks the Source row in its next Part A.
- **No lanes** in GUI's Part A unless the owner approves them for GUI.
- **First GUI round.** GUI Round 7 is a warm-up. Before it, each current
  GUI colour whose level is above none writes its handover note in its
  current thread, and the coordinator then starts fresh threads for those
  colours and GUI/Rainbow (in Round 7: Grey, Red, Blue, Orange, White and
  Rainbow; Green is at none, owner, and joins with a fresh thread when its
  level is raised). GUI/Rainbow is new: it writes its first note in the
  warm-up, with "none (new colour)" under Previous thread. The warm-up
  ends when every started colour has declared ready.
- **Colours at none.** In GUI, a colour at level none sits out warm-ups
  and the milestone-end move; it writes its note and gets a fresh thread
  only when its level is raised.

- **Remaining list.** At the start of a milestone (one numbered section of a
  larger update, for example "Credit-series step 7"), Grey writes the full list
  of its remaining items, each with "done" tests. Black agrees to the tests in
  the next Part D. Items join the list only through triage.
- **Who decides milestones.** The owner sets the goal (for example the
  Credit-series update) and may re-split or reorder milestones at any time.
  Grey splits the goal into milestones and writes each remaining list from the
  design documents. Other teams follow Grey's milestones rather than defining
  their own. Grey declares a milestone reached when every item's done tests
  pass; Black confirms it in that round's Part D by checking that no condition
  is still open, and the milestone stays open until Black confirms. Rainbow
  flags any milestone that runs past 10 rounds.
- **Triage.** Every Red finding and Orange proposal is labelled when written.
  *In-round*: a correctness bug, an exploit that works on the current code at a
  realistic cost, or a Black condition; Blue fixes it in Part C or Grey takes it
  in the next Part A. *Backlog*: a speed improvement, a hardening idea, or an
  abuse case with a high cost to the attacker; it goes to
  `docs/backlog/source.md` and is drained in a hardening round after the
  milestone, or earlier if the owner asks. The writer proposes the label, Grey
  decides, and Black may override any label that touches a condition.
- **Pairing.** Grey may take two small list items in one Part A when they do
  not touch the same files.
- **Grey's lead and lanes (owner, 2026-11-28, from Round 70; P9).** In Source
  rounds Grey's Part A is run by a lead and up to four lanes, so no one
  thread carries the whole step list, every item and every merge.
  **Lanes are paused (owner, 2026-12-02, D596):** the lead does all of
  Part A itself and starts no lane threads, until the owner turns lanes
  back on. The lane rules below stay for that time.
  - *Lead.* Grey's current thread. It picks the round's items (and any
    Blue fixes or adopted proposals), gives each lane one item or one small
    pair that touches no other lane's files, and asks the coordinator to
    wake the milestone's lanes. It reserves decision numbers for each lane up
    front, so lanes never collide. When the lanes are done it reviews each
    lane PR, merges them into `main` one by one, writes the shared records
    (`docs/decisions.md` entries, pasted from each lane PR in number order;
    step list rows, FEATURES, CHANGELOG, UNREVIEWED, the Part A summary),
    runs the full local checks and the benchmark check, and writes the Part
    A part log. Part A ends when the lead says so, as before. The lead may
    run fewer lanes, or none, in a round with little work.
  - *Lanes.* Each lane starts from the round's base on its own branch and
    reads this file, Grey's handover note and only the step list rows,
    decisions and code its item needs. It builds the item with its tests,
    writes its full decision entries, under the numbers it was given, in
    its PR description rather than in `docs/decisions.md` (owner,
    2026-11-28, so lane merges no longer conflict), runs the
    checks for the packages it changed, and opens a PR to `main` with its
    own part log (`color: Grey/<lane>`, in the standard block with
    `started / finished` and `context: read ~N KB`). It never merges and never edits the
    shared records; it hands the lead the text for them in its PR.
  - *Threads.* The lead's thread is renamed `[Source/Grey/Lead] R<start>`;
    each lane is `[Source/Grey/<lane>] R<start>` (owner, 2026-11-28; no
    part letter), where `<lane>` is a
    short name for its area (for example `wallet`). **Lanes are set once
    per milestone, not per round (owner, 2026-11-28):** the lead names up
    to four lanes in the milestone's first working round, the coordinator
    starts those threads once, and every later round wakes the same lane
    threads with that round's items; a lane with nothing to do sits the
    round out. A new lane thread mid-milestone only replaces one that is
    lost, never adds to the cap. Lane threads close at the milestone end
    with the others (closed title by the usual rule). Lanes write no
    handover note: the lead's note carries what they leave open. The
    coordinator lists lane threads in THREADS.md. Other colours stay one
    thread each; Black stays single. Owner caps: Grey up to four lanes
    (Red up to three, not in use).
- **Tooling habits (owner, 2026-11-25).** Before the final checks, run
  `go clean -cache` if the Go build cache (`go env GOCACHE`) is over 10 GB, so
  the container does not run out of disk mid-check. Send PR descriptions to
  GitHub as JSON (`gh api ... --input file.json`) rather than `-F body=@file`,
  which has returned server errors.
  *Long tests (owner, 2026-11-29).* Any test known to take over 5 minutes is
  gated by an environment variable (as `C43_BARE` is) and is started once,
  first and in the background, with `-timeout 30m`; quick checks use
  `-short`. Grey's merged-tree check, and a lane's check before its PR,
  runs every package without `-short`, except a package whose plain run
  takes over 5 minutes (today `pkg/p2p`), which runs `-short` plus its
  gated tests (owner, 2026-11-29, ROUND-80 proposal 1: a test that `-short`
  skips left `main` red for an hour in Round 80). Times (local 4-core
  container, 2026-12-02, R87 A, two full `scripts/checks.sh` runs on
  `main`; table in CONTRIBUTING.md): `C43_BARE=100000` 912 to 974 s
  (timeout 30 min), `S924_ALL=1` 135 to 190 s (40 min), the heavier
  history set about 30 s (20 min); race `pkg/p2p` 478 to 491 s (about
  340 s after D592), `pkg/sim` 371 to 397 s, `pkg/cli` 195 to 204 s
  (20 min each). *Branch merges (owner, 2026-11-29).*
  Start each part with `git checkout -B <branch> origin/main`, then merge
  the remote branch's old head with `-s ours` so the push is not refused.
  Use `-s ours` only for an old head whose content is already in `main`;
  never merge `main` into a branch with `-s ours`, which drops `main`'s
  newer files.
  *CI (2026-12-01; stopped 2026-12-02).* GitHub Actions
  (`.github/workflows/ci.yml`) are set to run on every push and pull
  request, but since 2026-12-02 the account's billing limit stops every job
  at 0 steps. Local checks are the only merge basis. On a PR, say once that
  the red CI is the account block, not the PR. If Actions run again, read
  the result before a merge and name any known baseline failure; local
  checks stay the merge basis until the owner decides otherwise.
  *Long checks and container restarts (owner, 2026-12-04, ROUND-106
  proposal 3).* A full or long `scripts/checks.sh` run writes each step's
  summary to the project files as that step finishes. After a container
  restart, rerun only the steps that have no summary yet, on the same
  commit, instead of starting the whole run again. Record in the part log
  which steps were rerun and why.
- **Orange in Part C (owner, 2026-11-25, from Round 30).** In Source rounds,
  Orange works in Part C beside Blue instead of in Part B. Part B is Red (and
  Green when its level has it run); Part C is Blue and Orange side by side, each
  starting from Grey's base for the round, and ends when both are done. Blue
  no longer waits on Orange's measurements. Orange's proposals still go to
  Black in Part D, then to Grey. GUI rounds do the same from GUI Round 7 (GUI/White in place of Black).
- **Part D overlaps Part C (owner, 2026-11-26, from Round 48).** In Source
  rounds, Black and White (when called) start Part D when Part C starts,
  instead of waiting for it to end. They review Grey's base for the round
  first, while Blue and Orange work. When Blue's fixes and Orange's
  proposals land, they add those to the same review before finishing. Part D
  still ends only after it has covered everything Part C produced. In a
  round with no Part C, Part D starts when Part B ends, as before.
- **Cadence.** Every colour except Grey (which always runs) has a cadence
  level. The current levels live in
  [docs/team-system/source/CADENCE.md](docs/team-system/source/CADENCE.md),
  which is the one place teams and the coordinator read them from.

  | Level | The colour runs |
  | --- | --- |
  | none | Not at all, until its level is raised |
  | on call | Only when a team calls it in (any colour, for example Black for a byte-form or compatibility question), with the reason, through the coordinator; it joins that round's matching part |
  | low | Once per milestone, in the last round before Black confirms it |
  | medium | Once mid-milestone, or every 5 rounds, whichever comes first |
  | high | Every round, in its usual part |

  Who sets it (owner, 2026-11-25): Rainbow sets every level, its own
  included, and records each change in CADENCE.md in its Part E PR with the
  reason. Rainbow tells the coordinator, who notifies the owner. The owner may
  modify or override any level at any time before a round starts, and the
  owner's choice wins. Levels change only between rounds, never during one: a
  change takes effect when the next round starts (Grey merges Rainbow's PR
  first in Part A, and the coordinator names the levels in its kickoffs).
  Black is locked at high and may not be lowered. Blue has no level: it runs
  whenever Red leaves in-round findings. While Orange is below high, Grey runs
  the existing benchmarks in each Part A and calls Orange in early if any
  regresses by more than 25%. Resource-exhaustion problems stay with Red,
  since they are attacks.
- **Milestone end: archive and fresh threads (owner, 2026-11-27, from
  step 7).** Two things happen when Black confirms a milestone.
  - *Archive (P5).* In the next Part A, Grey moves the finished milestone's
    entries out of `docs/decisions.md` into
    `docs/archive/decisions/<milestone>.md`, unchanged. In their place,
    `docs/decisions.md` keeps its Summary and one index line per moved
    entry: the number, the title, and a link to the archive file. Entries
    are moved whole, never cut or reworded, and numbers never change. New
    entries still go at the end of `docs/decisions.md`. The first time
    (Round 56 Part A), Grey moves D1 to D346, everything up to step 6's
    end, into `docs/archive/decisions/up-to-credit-step-6.md`. Other
    teams' long logs may follow the same pattern when their owner chooses.
  - *Fresh threads (P6).* At every milestone end, **every** Source colour
    moves to a fresh thread, whatever its cadence and whether or not it
    ran in the milestone's last round (Grey, Red, Blue, Orange, Green,
    Black, White and Rainbow). Each one writes a handover note,
    `docs/team-system/source/handover/<colour>.md`, of at most 8 KB. A
    colour that ran in the last round writes it at the end of its part. A
    colour that didn't run is woken by the coordinator only to write it.
    A colour with nothing open still writes a short note. The coordinator
    then starts each colour's fresh thread, named by the naming rule
    below, whose first message points to this file, the handover note and
    the milestone's remaining list, and closes the old thread. The
    milestone's move is finished only when all eight have a note and a
    fresh thread. THREADS.md shows the progress. Each note is overwritten
    at the next milestone (git keeps the old ones).
  - *Warm-up round (owner, 2026-11-27; from the next milestone).* The
    first round in the fresh threads is a warm-up round. It counts as a
    round and takes the next round number. All eight colours work in it
    at the same time, with no parts. Each colour reads this file, its
    handover note, the milestone's remaining list, `THREADS.md` and the
    latest Rainbow review, and checks the project's current state (main,
    open PRs, open conditions and backlog rows). At the start, the
    coordinator gives every colour the current thread of every other
    colour and its own old (closed) thread; the coordinator keeps every
    thread link, current and closed, in project memory. A handover note
    that has no Previous thread heading yet gets one in the warm-up.
    Only in a warm-up round, a colour may also ask questions, directly or
    through the coordinator, of three kinds of thread only: its own
    colour's old thread from the previous milestone (the one just before
    its current thread, never an older one or another colour's old
    thread), the current colours, and the owner. It may read every
    colour's handover note. It may read `docs/decisions.md` in full,
    including its index and the archive, as far as it needs. Anything it
    learns that it will need later (answers from its old thread, another
    colour or the owner, and anything from the decisions record) goes into
    its own handover note, which it may edit in the warm-up; that is the
    only file it changes, on its own branch, and Grey merges the notes at
    the start of the next Part A. In working rounds a colour reads
    `docs/decisions.md` from its first full entry and uses the index only
    to look up an archived number. No code, decisions or other merges
    happen in a warm-up round. Each colour ends
    by declaring ready to the coordinator, with any open question it is
    still carrying. A colour is ready when both are true: its handover
    note is updated (with what it learned in the warm-up and its Previous
    thread heading), committed on its own branch; and every question it
    asked is answered, except a question waiting on the owner that it can
    work its role without. The ready message, and the commit message of
    the colour's handover-note change, carry a short warm-up log of three
    lines (owner, 2026-11-27): `started / ready (UTC)`; `questions:` how
    many, to whom (old thread, which colours, the owner) and any still
    open; `context: read ~N KB`. Rainbow reviews the warm-up from these
    logs. The round ends only when all eight have declared ready. A question waiting on the owner doesn't hold the round, unless
    the colour says it can't work its role without the answer. The first
    working round (Part A) starts after that. Grey writes the milestone's
    remaining list before the warm-up, so the others can read it.
    Round 58 is also a warm-up round (owner, 2026-11-27, one time), in the
    colours' current threads, to test the round and the handover notes
    before the next milestone.
  - *Thread names (owner, 2026-11-27).* A thread is named
    `[Source/<Colour>] R<start>`, where `<start>` is the round it starts
    in, with nothing else added (for example `[Source/Grey] R56`). When it
    is closed, the coordinator renames it
    `CLOSED: [Source/<Colour>] R<start>-R<end>` (for example
    `CLOSED: [Source/Grey] R56-R63`). Round numbers are global and are
    never reset: new rounds continue the current count (Round 56, 57, and
    so on) across milestones and series. Threads from before this rule
    are named the same way when closed, using the current count for the
    last round; their start is R1, since the count restarted once at the
    Credit series (the earlier count is kept in their THREADS.md row).
    Each colour's handover note names its previous thread by its closed
    title, so the chain can be followed back.
    [docs/team-system/source/THREADS.md](docs/team-system/source/THREADS.md)
    lists every Source thread by title, colour, rounds and status (open or
    closed). The coordinator keeps it up to date, and keeps the thread
    links in project memory, not in the repo.
  - A handover note has these headings: Role in one line; Branch and
    where its files live; Open items it owns (conditions, findings,
    backlog rows, with ids); Next free numbers it uses (decision,
    finding, fix); Standing rules it must not forget (with the AGENTS.md
    section names, not copies); Lessons from the milestone (at most five); Previous thread (required:
    the closed title of the colour's thread just before this one);
    Links (the milestone list, the latest round review). No owner names
    or personal details.
- **Part E (Rainbow).** After Part D, Rainbow reviews the round and writes its
  report. Part E never holds up the next round: if it is not done, Part A starts
  anyway.
- **Part log.** Every team ends its part with this block at the bottom of its
  PR description (estimates are fine). Rainbow builds its report from it.

```
Part log
round/part: R27 B
color: Red
started / finished (UTC): 2026-11-26 14:05 / 15:40
waited (min): 10
base: <commit>
items: closed 1, opened 2
labels: in-round 1, backlog 1
rework: none
context: read ~120 KB, 0 compactions, fresh thread no
friction: one line, or none
```

### Black reviews (Part D)

Black is the last part of every round. It starts from the commits the
round produced: Grey's base in `BASE.md`, each Blue branch waiting to be
merged, and each Green and Orange proposal (with its prototype, if any).
It writes one review per round,
`docs/consensus/<layer>/ROUND-<N>.md`, following the checklist in
`docs/consensus/<layer>/README.md`, and puts each item in one of these
verdicts:

| Verdict | Meaning | What Grey does in Part A |
| --- | --- | --- |
| clear | Changes no validity, weight, selection or byte-form rule, and no setting can make a heavier valid history unacceptable | May adopt or merge as usual |
| clear with conditions | Clear only if the stated conditions hold (for example, "keep each entry's counted weight") | Adopts only with the conditions, and records them in the decision |
| blocked: consensus | Adds or changes a consensus rule that is not in the design documents or the owner's approvals | Must not adopt it. If Black pre-approved the suggestion it waits for the owner's decision; if Black filtered it out it is dropped |
| blocked: hard fork | Some rule, setting or input could make nodes that hold the same histories disagree on which is valid or heavier, so a node refuses for good a heavier valid history it has been given (a depth limit, a size limit every peer would hit, a permanent refusal). A lack of information or slowness is not a hard fork (definition below) | Must not adopt it as is. Black names the failing case and the rule it breaks |

**What a hard fork is** (the owner, 2026-11-03). A hard fork is when
nodes that have the same information cannot decide universally which
history is valid, or which is heavier. Any set of nodes, given any set of
histories, must pick the same one. A voluntary or involuntary lack of
information is not a hard fork, and neither is a node being slow. So a
setting that only leaves a node uninformed or slow (it never asks, it
waits, its peers stay quiet) is not *blocked: hard fork*, though it may
still be worth fixing as node policy. A rule, setting or input that makes
nodes holding the same histories disagree on validity or weight is.

**Consensus suggestions go to Black first** (the owner, 2026-10-31).
Any team that wants to add or change a consensus rule, in a finding, a
fix, a proposal or a decision, writes the suggestion and sends it to
Black, never straight to the owner. Black decides whether it is worth the
owner's time:

- **Pre-approved**: the change is needed (no node-policy way gets the
  same result), it keeps hard forks impossible, and it fits the design
  documents' core ideas. Black passes it to the owner in plain words,
  with the case for it and the alternatives it ruled out. Only the owner
  gives final approval.
- **Filtered out**: a node-policy shape would do, it risks a hard fork,
  it repeats something the owner already refused, or it is not worth it.
  Black records why in its review and tells the sending team; it does
  not reach the owner.

Black's pre-approval is never the owner's approval: nothing is built
until the owner says yes. Black runs this gate in Part D for the round's
suggestions; a suggestion made outside a round waits for the next Part D.

A blocked item stays blocked until the owner approves it or a later
change removes the problem and Black clears it. Black never edits code or
another team's files, and never decides for the owner: it only flags,
filters and explains. Its baseline is
[docs/consensus-audit.md](docs/consensus-audit.md) and the owner's
decisions recorded there. When a Blue fix itself would be blocked (a fix
for a Red finding that adds a limit, for example), Black says so and
suggests a node-policy shape that keeps the rule; Blue reworks it in the
next round's Part C, or Grey in Part A, as the owner directs.

### White reviews (Part D)

White works in Part D beside Black, from the same commits: Grey's base
in `BASE.md`, each Blue branch waiting to be merged, and each Green and
Orange proposal. Each layer has its own White (Source/White and
GUI/White); in the GUI, which has no Black, White's review is the last
part of the round. White writes one review per round,
`docs/white/<layer>/ROUND-<N>.md`, following the checklist in
`docs/white/<layer>/README.md`, which also holds the baseline of what is
versioned. It puts each item in one of these verdicts:

| Verdict | Meaning | What Grey does in Part A |
| --- | --- | --- |
| compatible | Older files, data folders and peers keep working, both ways across one release | May adopt or merge as usual |
| compatible with conditions | Compatible only if the stated conditions hold (a release note, a migration step, a test) | Adopts only with the conditions, and records them in the decision |
| breaking: needs a plan | Something an older release wrote or sends is refused or misread, with no format bump, no reader for the old form and no release note | Must not merge it as is. White names what breaks and the smallest plan that keeps it working |
| release blocker | Fine to merge, but no release may be tagged until it is resolved | Merges; White tracks it in the release checklist |

White's rules:

- Every file a node writes carries a format number, and a release reads
  what the previous release wrote. Fields are added, never repurposed.
- Upgrade needs no manual step; going back one release loses nothing that
  cannot be fetched again, or the release notes say what to do.
- A new `node.json` setting goes in an object, never as a new field of
  a list entry (a series, a follow, a grind job): an older release keeps
  unknown settings inside objects on a save, but not inside list entries
  (W-11, D187).
- A new hello feature or extension tag is registered in `pkg/wire`
  (`hello.go`) and never reused, and nothing a peer claims in it may
  change a verdict or a peer's standing (D186).
- A flag, setting, endpoint or command is deprecated (still works, warns)
  for a release before it is removed. A moved default is a release note.
- Releases: White signs off the release checklist in its README and hands
  it to the owner, who alone tags and publishes. `poon` and `poon-gui`
  carry one version from one tag.
- Source/White is the primary White (the owner, 2026-11-05). The two
  Whites talk and cooperate, but GUI/White consults Source/White on
  anything they share (release version, archives, changelog, release
  approval, compatibility of the headless code the GUI runs) and follows
  its lead; Source/White does not wait on GUI/White.
- White never edits code or another team's files, and never decides
  consensus: a compatibility fix that would need a new rule goes to Black
  like any consensus suggestion. The Credit-series byte form (format
  version 3, which replaced v1 before any release, D235) and wire
  version 1 are frozen from the first public tag (D76); the hello layout of D186 is frozen as wire version 1
  from the first public tag.

### The integration line

The owner calls it `main`. While the milestone pull requests wait for the
owner to merge them, `main` holds only the first commit, so the
integration line is the newest Grey branch. `security/<layer>/BASE.md`
names it with its commit. Red attacks that commit, and Blue branches from
it. Once the stack is merged, `main` is the integration line again.

### The loop

1. **Red** attacks the base and writes each finding to
   `security/<layer>/findings/` (format below) on a branch
   `claude/<layer>-red-<topic>`, adds it to the index there, and tells Blue
   and Grey which findings are new. Red reports, it does not patch. Red
   tests only against nodes it runs itself (loopback, temporary
   directories), never against anyone else's machine or network.
2. **Blue** picks findings, fixes them on `claude/<layer>-blue-<topic>`
   branched from the base, adds a regression test for each, writes a note
   to `security/<layer>/fixes/`, and tells Grey the branch and commit.
3. **Grey** reviews Blue's branch, merges it into the newest Grey branch,
   runs every check (`gofmt -l .`, `go vet ./...`,
   `go test -race -timeout 20m ./...` as `ci.yml` runs it,
   `staticcheck ./...`, `govulncheck ./...`, the fuzz targets), and checks
   that existing behaviour still works. Grey then updates `BASE.md` and
   the findings' status, and tells Blue and Red the new base. That commit
   is Blue's next starting point.

### Green proposals

Green runs beside the loop, not inside it. Green writes each idea to
`docs/proposals/<layer>/GREEN-<NNN>-<short-slug>.md` on its own branch,
optionally with a prototype on the same branch, and tells Grey the branch,
commit and proposal ids. A proposal starts with this table, then the
sections Summary, Problem, Idea, Cost and risk, and Prototype (what the
branch holds, if anything).

| Field | Value |
| --- | --- |
| Status | proposed, adopted, adopted in part, deferred, or declined |
| Based on | branch @ commit |
| Area | package, command or screen |
| Effort | small, medium or large |
| Decided by | Grey, with the merge commit or the reason |

Grey reads each proposal and decides. Grey may merge Green's prototype,
rewrite it, take part of it, defer it, or decline it, and records the
outcome in the proposal's Status and Decided by fields. Nothing reaches
the integration line except through Grey, and Green never changes
consensus rules or another team's files. A Green idea that is really a
security problem goes to Red as a note, not into a proposal.

### Orange proposals

Orange works in Part B like Green (Source: Part C beside Blue, see "Orange in
Part C"), and its proposals go to Grey the same
way, in the same format, as
`docs/proposals/<layer>/ORANGE-<NNN>-<short-slug>.md`, listed in the same
index. An Orange proposal adds a **Measurements** section after Problem:
what was measured, how (the `go test -bench` or `pprof` command, the
`poon sim` scenario, the machine), and the numbers before and, with a
prototype, after. A claim without a measurement is not a proposal yet.
Orange keeps every behaviour and every test result the same: a change
that would alter what the node accepts, selects or sends is a design
question for Grey, not an optimization. Orange benchmarks only against
nodes and simulations it runs itself, like Red.

Features are modular and extensible by default: each lives in its own
package behind a small API, with thin CLI, RPC and GUI layers over it
([docs/FEATURES.md](docs/FEATURES.md)). Where it applies, Orange may
challenge that for a specific piece or feature when measurements show it
really hurts performance (the owner's rule, 2026-11-02). Orange makes
the case in its Part B proposal, with the measurements, what the
modular form costs, and what a tighter form would save and give up.
Grey decides, as for any Orange proposal. This applies to both Orange
teams. It never covers consensus rules, nor the rule that the GUI runs
exactly the headless code.

Threads talk through these files and through thread messages that name
a branch, a commit and finding ids. Decisions still go in
`docs/decisions.md`: take the next free number, and check the newest
branches first so two teams do not take the same one.

### Finding format

One file per finding: `security/<layer>/findings/RED-<NNN>-<short-slug>.md`,
numbered in order, never renumbered. It starts with this table, then the
sections.

```markdown
# RED-007: Short title

| Field | Value |
| --- | --- |
| Severity | critical, high, medium, low or info |
| Status | open, fixing, fixed, won't fix, or not a bug |
| Found on | branch @ commit |
| Component | package or file, e.g. pkg/p2p/discovery.go |
| Surface | peer, wire, registry, local RPC, files, wallet, CLI, or build |
| Fixed by | Blue branch @ commit, then Grey merge commit (once fixed) |

## Summary
## Reproduction   (exact steps, or a test that fails today)
## Impact         (what an attacker gains, and what it costs them)
## Recommendation (the suggested fix and how to test it)
```

Severity: **critical** means remote theft or forging value, or a remote
crash of every node. **High** is a remote crash, eclipse or denial of
service at low cost, or a local secret leaking. **Medium** costs more or
needs a position (a peer slot, local access). **Low** is a hardening gap.
**Info** is an observation. `security/<layer>/findings/README.md` keeps
the index (id, title, severity, status).

A fix note is `security/<layer>/fixes/BLUE-<NNN>.md`: the findings it
fixes, what changed, the tests added, and how Grey can check it.

## Orientation

1. `go test ./...` must pass before you start. If it does not, fix that first
   or report it.
2. The roadmap lists milestones in order with their scope. Take the first one
   not marked done, and check open pull requests so you do not duplicate
   work.
3. The design documents are the source of truth for behavior. Where they are
   ambiguous or disagree with each other, `docs/decisions.md` records which
   reading the code follows. Add an entry for any new choice you make.

## Rules

- **No new consensus rules, and no hard forks through node policy**
  (the owner, 2026-10-31). Do not add a rule that decides whether a
  history, entry, layer or transaction is valid or selected unless it is in
  the design documents or the owner has approved it. Send any you
  propose to Black, who pre-approves it for the owner or filters it out
  ([Black reviews](#black-reviews-part-d)); do not ask the owner
  directly. Prefer node policy, but
  node policy must never make a heavier valid history unacceptable: if any
  reachable peer serves a valid history heavier than the selected one, the
  node takes it in and selects it in the end, whatever its settings. A
  setting may delay, pace, order, choose peers or ask for work first. It
  may never refuse such a history for good, and it may never be a depth
  limit or a size limit that every peer would hit. The `pkg/sim` scenario
  for this (consensus-audit P0) must keep passing. What counts as a hard
  fork is the owner's definition under
  [Black reviews](#black-reviews-part-d): nodes with the same information
  that cannot agree; a lack of information is not one.
- Do not import anything outside the Go standard library without recording
  the reason in `docs/decisions.md`.
- Do not add network, disk or clock access to `tx`, `entry`, `layer`,
  `state`, `history` or `engine`. Disk belongs to `store`, `node` and
  `peers` and `tracking` (their files); the network belongs to `wire`,
  `registry` and `p2p`. `tracking` and `chase` read no clock either.
  Consensus reads no clock; the history records first-seen times only
  through an injected clock that selection never reads.
- `go test ./pkg/vectors` failing means you changed an encoding or a hash.
  That changes every id in every series. The Credit-series form (format
  version 3) replaced byte form v1 before any release (D235). Until the
  first public tag a step that changes it records a decision and sets the
  digest in `TestByteFormDigest`; from the tag it is frozen as v1 was
  (D76), and `-update` does not get past that test.
- When you touch selection, switching or pruning, test it on the credit
  path (`pkg/poolhist`, `pkg/creditpool`) with rival histories, not only
  the straight case.
- Keep node policy in configuration with documented, provisional defaults.
  The design leaves most default values open until tests show what works.
- Use the design's terms. Do not rename concepts.
- `pkg/p2p` must never hold its own lock while calling the node, and
  node observers must never block: the lock order is node, engine, host.
  Start host goroutines with `Host.spawn`, never `wg.Add` directly, so
  none starts while `Run` waits for them.
- `pkg/sim` must stay deterministic: every random choice comes from the
  run's seed, never the clock or map order. When it finds a bug, fix the
  package at fault, add a unit test there, and keep the seed's scenario
  passing.
- `pkg/wallet` is a holder's habits, never a rule: it decides nothing
  about validity, talks to a node only through `wallet.Node`, and never
  writes the seed unsealed. Do not import it from the node packages
  (`rpc` imports it only to implement `wallet.Node`).
- Never make the repository public or change its visibility; that is the
  owner's decision.

## Where things are

| Task | Start in |
| --- | --- |
| A validity rule for transactions | `pkg/tx` |
| A validity rule for credit entries or pool entries | `pkg/credit`, `pkg/poolentry` |
| Weight, selection, switching | `pkg/poolhist`, `pkg/creditpool`, batch versions in `pkg/seriesver` |
| Pending transactions | `pkg/mempool` |
| What a full node does with an item | `pkg/engine` |
| How items are kept on disk | `pkg/store` (format), `pkg/node` (when and what) |
| A node policy setting | `pkg/nodepolicy` (an optional field with a documented default) |
| A local control endpoint | `pkg/rpc` (handler, client method, test) |
| A message between full nodes | `pkg/wire` (byte form, never reuse a type number), `docs/protocol/wire.md` |
| What a node sends, serves or asks peers | `pkg/p2p` (test it with nodes over loopback TCP) |
| What a node remembers about other nodes | `pkg/peers` (the book's rules and file, the ranking rules) |
| What a node records about a peer's behaviour, offences and points | `pkg/tracking` (a setting bit, a measure, an offence rule) |
| How a node asks for a heavier rival's items | `pkg/p2p` (`creditask.go`, `itemchase.go`) |
| A new policy type or key algorithm | `pkg/policy` (register it; never reuse a number) |
| How a holder chooses coins, derives keys, pays or follows a payment | `pkg/wallet` (a decision for each habit), `poon wallet` in `pkg/cli/wallet.go` |
| A network experiment, or one of the design's "tests to run" | `pkg/sim` (a scenario returning a report), `poon sim`, and its numbers in `docs/simulation.md` |
| A new series setting | `pkg/series` (changes the byte form and so the vectors) |
| Whether a change keeps older files, data folders and peers working, or a release is ready | `docs/white/<layer>/` (White's checklist, baseline and reviews), `docs/releasing.md` |
| A consensus review, or whether a change is consensus | `docs/consensus/<layer>/` (Black's checklist and reviews), `docs/consensus-audit.md` (the baseline) |
| The command-line tool | `pkg/cli` (every command; the GUI runs it too), `cmd/poon` (the process around it) |
