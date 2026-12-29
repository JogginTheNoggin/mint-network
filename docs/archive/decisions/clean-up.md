# Decisions archive: D536 to D595 (clean-up milestone)

## Summary

This file holds the Source team's decisions D536 to D595, moved unchanged
from [`docs/decisions.md`](../../decisions.md) at the clean-up milestone
end, after Black confirmed it (CREDIT-ROUND-87D) and the owner set the
"Credit-series only" milestone (D596). It covers the clean-up rounds R84 to R87: the CI timing tests and
a lost release (D536 to D538), the local checks script and the GUI reads
(D539 to D541, D546, D547), the docs sweep and dead-code report (D544,
D545), the removals on Black's C48 (D573 to D575, D588), test and comment
work (D576, D577, D580, D587, D593, D595), White's before-the-tag
node-policy rows (D581 to D586, D589, D590), the local check times (D591),
test-only host settings (D592) and the rival cursor's room (D594). D542,
D543, D578 and D579 were reserved and not used.

The GUI team's entries in the range (D531 to D535 and D548 to D556) are
not here: they stay in full in `docs/decisions.md` until GUI Grey chooses
to archive them. Entries are moved whole: no entry is cut, reworded or
renumbered, in the order they had in `docs/decisions.md`. None had a
relative link. `docs/decisions.md` keeps one index line per entry here.
`scripts/check-decisions.sh` checks every number appears exactly once with
unchanged text and that every link to a moved entry resolves.

## Entries

### D536. Clean-up round 84: releases taken while a peer is verified are sent once it is verified (ci lane, CU-02)

A node sends a connecting peer its releases once on connect, then verifies the peer; `Announce` passes a new release only to verified peers. A release taken in between reached the peer by neither, and nothing sent it later while the link stayed up, so a pool follower could miss a batch until a reconnect or a later item naming it (the cause of CU-02's runner failure). Now, once verification ends, the node sends the releases and rival versions it holds that the connect's set did not include, by batch id (`sendReleasesSince`, pkg/p2p/release.go). It runs after the peer is verified, so a release taken from then on goes by `Announce`; one sent both ways is a repeat the peer drops with no hashing (D165). Same messages, paced as before; no wire, stored-format or consensus change. Test: `TestD536AReleaseTakenWhileAPeerIsVerifiedReachesIt` (deterministic: the raw peer holds its follow answer). `TestAPoolFollowerTakesTheSeriesReleases` waits for both sides verified. Black Part D item.

### D537. Clean-up round 84: Blue098's linear-time check is a ratio in the same run (ci lane, CU-12 part)

`TestBlue098ManySiblingRivalsReadInLinearTime` compared Settle and Prune with wall-clock bounds (50 ms and 400 ms, times 15 under race), which a loaded runner tripped (Prune 6.0 s against 6 s). Now each read over 16,000 siblings must take at most 24 times the same read over 2,000 built in the same run (linear about 8, quadratic about 64); reads under 1 ms count as 1 ms; Settle takes the fastest of five reads. The functional checks are unchanged. Also: the p2p test helper `verified` waits for the named raw peer, not any verified peer (cause of CU-01 and of S608A's failure on #970); `TestCreditAskIsAnswered` reads the answer (type 19), not the connect's push it had matched.

### D538. Clean-up round 84: dropping a pool entry from the target index is O(1), order kept (ci lane)

D537's ratio showed Prune quadratic in pool entries sharing a target: `Pool.release` removed each from `byTarget` by a linear scan and slice copy, and 16,000 siblings holding one credit entry made each drop scan 16,000 (21x for 8x the siblings; 33 to 46x under race). `byTarget` now holds a `targetList` (pkg/poolhist/targets.go): an insertion-ordered slice with dropped places left empty, a place index once longer than 8, compaction when half empty. Readers see the same pool entries in the same order (`Tx` and `selectedHolding` depend on order; `Holds` and `Touch` do not). Benchmarks: no slowdown; `Orange083RollStep` 18 to 66% faster. Perf only, no consensus, wire or stored-format change. Black Part D item.

### D539. Clean-up round 84: scripts/checks.sh, the local mirror of CI (code lane, CU-05)

`scripts/checks.sh [-skip-long] [-only-long] <logdir>` runs every run step of `.github/workflows/ci.yml`, both jobs, in order, each step's lines copied from ci.yml and run with `bash -e` from the repo root, as a run step is. The default runs every step including the long one (as CI does); `-skip-long` leaves it out, `-only-long` runs only it. It writes `<logdir>/summary` (name, ok/FAIL, seconds per step) and `<logdir>/<step>.log`, runs every step even after a failure, and exits non-zero if any failed. `$RUNNER_TEMP` is a fresh `mktemp -d`, removed at the end. The only local change is the browser step: an installed Playwright is linked in, and CI's install lines run when there is none. `TestDocsChecksScriptMirrorsCI` (pkg/cli) fails when ci.yml gains a run step, a line in one, or a different order that the script lacks, or when the long mark is on a step other than the one that sets `C43_BARE`/`S924_ALL`; so a ci.yml change carries the same change to the script. Tooling only.

### D540. Clean-up round 84: the credit range on pools -credit-path rows (code lane, CU-17)

Each row of `GET /v1/credit/pools` (`poon pools -credit-path`) adds `start_credit_serial_id` and `end_credit_serial_id`, the pool's first and last credit serial (inclusive) from `Series.PoolRange`, under the names plain `GET /v1/pools` uses, so the GUI's Pools screen needs only the credit-path read (GUI GB-15, GC-12). Every pool is full (SB 3.2), so the rule is the same for implied and explicit chain series. New reply fields only; no stored-format or wire change.

### D541. Clean-up round 84: an offer's level by name in bounty list (code lane, CU-18)

Each offer in `GET /v1/bounty` (`poon bounty list`: `mine`, `held`, `done`) adds `level_name` beside `kind` and `level`: `batch`, `pool-entry`, `credit-entry` or `transaction` for a kind 2 offer (the names `poon bounty post -level` takes) and `pool-wide` for a kind 1 offer; none for a kind or level the release does not know (GUI GB-11, GC-13). It is set on the reply's copies only (`bounty.Offer.Named`), never in the offer's bytes (its id is unchanged) nor in `bounties.json` or `bounties-done.jsonl`. The numeric `level` stays as before, D382's pattern, until the GUI moves; it is still left out at 0 (a batch), since changing its `omitempty` would change the stored JSON. New reply field only; no stored-format or wire change.

### D542. Unused (Source round 84 Part A)

Reserved for the records lane (CU-07, CU-08), which needed no decision.

### D543. Unused (Source round 84 Part A)

Reserved for the records lane (CU-07, CU-08), which needed no decision.

### D544. Clean-up round 84: the docs sweep reads living pages, not records (CU-14, docs lane)

The CU-14 sweep changes the living pages: `docs/modules`, `docs/guide`, the top-level docs and `docs/protocol`, outside their sections marked as records. It does not rewrite dated records: decisions, Black's and White's round reviews, milestone rows, handover notes, and sections marked "kept as written". A record says what was true when it was written. So CU-14's `git grep "until S9-"` done test counts living pages and GUI files only. This PR moves module pages, the headless guide and encoding.md to the present: S9-04's default and the D515 floors on p2p.md, D516 on wire.md, no variable-supply names, the vectors' real files, S9-03's dropped old names, and the C-G1 batch names still kept. Docs only.

### D545. Clean-up round 84: the CU-11 dead-code report and its tool (docs lane)

CU-11's report (`docs/milestones/source/cu-11-dead-code.md`) uses `golang.org/x/tools/cmd/deadcode@v0.53.0`, run with `GOTOOLCHAIN=go1.27.4`. v0.30.0 is built with Go 1.24 and refuses the module's `go 1.27`. A symbol counts as dead only when no program reaches it: neither `cmd/poon` nor the GUI module's commands (the GUI calls `cli.SecretFlags` and `cli.SecretOutput`). Symbols that only tests reach are listed separately and kept, each with a reason. A removal that changes a test needs a test inventory row. Among the gates, only the D515 always-true gates are candidates, on Black's terms (the hello floor still refuses without them, and our hello still lists them). The D419 finders and everything D524 keeps stay. Report only: nothing is removed.

### D546. Clean-up round 84: the batch rows' old range names dropped (code lane, CU-09)

GUI White confirmed C-G1 (GUI R19 D, #987), so `poon batch list` rows, `poon series info`'s batch rows and `poon batch check`'s reply drop `first_serial`, `last_serial`, `first_pool` and `last_pool` and print only `start_credit_serial_id`, `end_credit_serial_id`, `start_pool_serial_id` and `end_pool_serial_id`; this ends D382's pattern for batch rows (S9-03, D481). No RPC reply carried the old names. (`poon series info`'s pool rows follow in D547.) CLI output only; no wire or stored-format change.

### D547. Clean-up round 84: the last old names dropped; the table's old-name map removed (code lane, CU-09)

GUI Grey confirmed the GUI reads no `first_serial` or `last_serial` anywhere, so `poon series info`'s pool rows drop them and print only `start_credit_serial_id` and `end_credit_serial_id`. That leaves no field printed under an old name beside its new one, so pkg/cli's `oldBatchNames` map and `dropOldNames` (D382's table rule, S9-03) are removed. D382's pattern has no remaining use in `poon`. CLI output only; no wire or stored-format change.

### D573. Clean-up round 85: the nine unreachable functions removed (code lane, CU-11)

CU-11's report section 1 (#984): `layer.GrindSearch` and `GrindSearchKeep`, p2p `peer.askedOf`, sim `Node.WorkBatch`, `Node.Neighbours`, `Sim.Series`, `Sim.Now` and `Sim.Rand`, and `testutil.Must` are removed. Nothing called them, tests included (`deadcode -test`), and none touched a rule, the wire or a stored format (Black R84 D: clear). Section 2's test-only symbols stay.

### D574. Clean-up round 85: the D515 always-true gates removed, on C48 (code lane, CU-11)

`wire.Floors` refuses at the hello every peer missing `scope5`, `discovery5`, `scope-lists` or `layers-by-arrival` (D515), and our hello lists them under every setting (now pinned by `TestCU11OwnHelloListsEveryFloorUnderEverySetting`, which also pins `Floors`). So `peer.scope5`, `peer.disc5`, the scope-list feature tests and `topUpGaps`'s `layers-by-arrival` test were true on every kept peer; each keeps only its true branch: five-field framing on every frame, five-field direct discovery replies (relayed and broadcast follow replies stay four-field), the scope list sent and read whenever there is one, and layers asked by arrival. `wire.Floors`, the refusal, every message type taken or answered (11 to 13, 20 to 28; D516, D524), `p.scoped` and `wantsPool` are unchanged. The four-field codec forms (C48 term 4) wait for a round with White called. No consensus, wire or stored-format change; Black reads it in R85 D (C48).

### D575. Clean-up round 85: the -credit-path help after S8-19 (code lane)

The `-credit-path` flag help (pkg/cli/node.go, pkg/cli/wallet.go) said `-credit-path=false` reads the pool-wide ledger "until S8-19 retires it"; S8-19 is done, and D524 keeps the pool-wide path for older-style data until the tag's floor, so it now says so. Help text only.

### D576. Clean-up round 85: a walk that reached held history counts as ended for flushNoted (ci lane, CU-12, C33.1)

A credit ask for the Previous of a credit entry in a pool walk's answer is noted, not sent, and goes once the walk ends (C33, flushNoted). The walk counted as ended only when its own ask closed: when the pool entry it asked for was taken, or expired at 4×askTTL. In the pruned case (C7) with no other answer bringing the Previous, that entry can't be taken while its credit entries wait on the noted Previous, so the two waited on each other until the expiry: the noted ask went out about 150 s after the walk's last page (shown end to end by the walk-only case, which a node peer had hidden by answering the credit chain first). Now a pool entry of a walk's answer whose Previous is held marks that walk ended for flushNoted only (`peer.walkEnded`, `endWalk`, pkg/p2p), and its noted asks go at once. The walk's own ask keeps its expiry, dedupe and caps; each noted ask still goes once; only an open walk of that peer can be marked, and the mark goes with its ask; a peer repeating a last page makes the node send nothing more. No wire, stored-format or consensus change. Tests: `TestC331AWalkOnlyPeerBringsThePrunedPreviousAfterTheWalk` (fails without it), `TestD576AWalkThatReachedHeldHistorySendsItsNotedAsksOnce`. Black Part D item; Red to look at the flush trigger.

### D577. Clean-up round 85: the serving raw test peer (R27 test-kit row); C44 path 2's waits are the request pace (ci lane, CU-12)

`servePeer` (pkg/p2p tests) answers pool and credit asks as a node does, with per-ask answer filters, page ends, an ask log, and `resend` of what the node does not hold, so Red and Orange no longer model resends by hand (Rainbow R27). It gives C33.1's walk-only end-to-end case (closing the Grey R56 A backlog row) and `TestServePeerResendsWhatTheNodeDropped`. C44 path 2's minute-long waits were not reproduced in any run on main or at R76's commit (4 to 6 s per case, alone, on a slowed box, and in the full race package run); Black R76 D measured them as whole multiples of d's one-minute `RequestPaceWindow`, the request pace, unchanged here; the test has given d a 10 s window since #880. No test or node change for it.

### D578. Unused (Source round 85 Part A)

Reserved for the records lane (CU-08, CU-10), which needed no decision.

### D579. Unused (Source round 85 Part A)

Reserved for the records lane (CU-08, CU-10), which needed no decision.

### D580. Clean-up round 85: stale "until" code comments brought to the present (docs lane)

Comments only, in 16 Go files (11 package files, 5 tests). They no longer say "until S8-19", "until step 4", "until step 4d(-3b-2)" or "until steps 4 and 5/5 and 6" for work that is done. They say batch versions are weighed and the selected chain is run (step 4d, `node.switchVersions`), and the pool-wide path (entries, layers, pending pool, `Holdings`) is kept for older-style data until the tag's floor (D512, D524). No code token changes. Two user-visible flag help strings with the same staleness (`pkg/cli/node.go:1073`, `pkg/cli/wallet.go:265`) go to the code lane, since they are output, not comments.

### D581. Clean-up round 85: CU-15's groundwork (docs lane)

`docs/milestones/source/cu-15-white-rows.md` records, for W-62 to W-66, the code on `main` today, its tests and a proposed verdict. All five are open. The proposal for each is "do before the tag", with a named test: W-62 a hint for an unknown bundle key, plus the freeze-list line that bundles stay strict; W-63 the S707 round trip walks `nodepolicy.Bounds()`; W-64 an unknown grind job key refuses that job and logs it, the rest loading; W-65 `Build.validate` bounds the compact size to `MaxKeptBytes`; W-66 an unknown `rivals` loads as the default with a warning and `poon doctor` naming it, while the CLI still refuses to set one. White confirms or keeps each in R85 D. No code change.

### D582. Clean-up round 86: a bundle's unknown key says a newer release made it (code lane, CU-15, W-62)

The policy bundle stays format 1 and strict. A key this release does not know, anywhere in a bundle (or a bare node.json read as one), refuses it with an error that names the key and says a newer build made it (`NewerKeyHint`), in `retiredErr`'s other branch, so both `strictJSON` callers get it. A new bundle key needs no format bump, only this refusal. Inside grind jobs too (`strictJobs`).

### D583. Clean-up round 86: every bound round-trips through a bundle (code lane, CU-15, W-63)

Test only: each `nodepolicy.Bounds()` entry at its floor and its ceiling, set alone, comes back from an export and import unchanged.

### D584. Clean-up round 86: an unknown key or level refuses that grind job, which is kept byte for byte (code lane, CU-15, W-64, W-72)

A `grind.jobs` entry with a key this release does not know, or a `level` outside `grind.ParseLevel`'s names, is refused alone: it never runs (dropping the key would run a different job), the other jobs load and start, and the node logs it with the job's index and the key. Its raw entry is kept and written back in place, byte for byte, on every save, including a section a client reads and writes back whole. `poon grind jobs` lists it with ID 0, state `refused` and "refused: unknown key K (a newer poon?)"; `poon doctor` names it. A write never adds one; a shared export leaves it out; a bundle holding one is refused.

### D585. Clean-up round 86: the build section's size is checked where it is written (code lane, CU-15, W-65)

`poon policy build` and `POST /v1/policy/build` refuse a build section over `MaxKeptBytes` (64 KiB) compacted, since an older release would drop it whole. A hand-edited node.json with one still loads (the node never stops for it, RED-217's lesson): the node warns at start and `poon doctor` names it. The check is apart from `Build.validate`, which `Load` runs.

### D586. Clean-up round 86: a later rivals rule loads as the default (code lane, CU-15, W-66)

`build.rivals` takes a name this release does not know when it is well formed (lower-case letters, digits and dashes, at most 32 bytes); the node builds by `transactions`, logs the name, the rule in use and the default at start, and `poon doctor` names it. `poon policy build -rivals` and the RPC write only a rule this release knows. An older build's save keeps the string, so a roll forward gets the owner's rule back. Building order only (Black R66 D).

### D587. Clean-up round 86: TestS804ChooseAt10kPortions's bound is relative and in CPU time (ci lane, CU-12)

O12.1's check (planning over 10,000 portions is fast and linear, two credits) is kept. Linear is now checked against the same plan over 1,250 portions in the same run: at most 48 times as long for eight times the portions, where quadratic would be about 64. Fast keeps O12.1's 100 ms, now also under race at 500 ms. Both use the fastest of five plans in process CPU time, so the box's load and time slices don't count. A wall-clock ratio read 87 times once beside three busy processes. Measured CPU-time ratios: 20 to 28 under race, 12 to 26 on the slowed box. Tests only; production code unchanged. Passes `-race -count=20` on the slowed box.

### D588. Clean-up round 86: C48 term 4, the four-field pong and peer-list forms removed; follow replies and frames keep theirs (ci lane, CU-11)

A pong answers a direct ping and a peer list answers a direct peer-list request. Every kept peer lists `discovery5` (`wire.Floors`, D515), and a peer without it is refused at the hello before either. So no kept peer, of this build or of a pre-#1006 build at the floors, sends or reads their four-field form. `PongReply` and `PeerListChunk` keep only the five-field form: `Encode`, `DecodePongReply`, `DecodePeerListChunk`, `DecodePeerListChunkIn(b, bud)`. The node's bytes are unchanged (hex checked against main). Two four-field forms are live and stay. Relayed and broadcast follow replies are four-field (White R85 D), so `FollowReply.EncodeFor(false)` and its readers stay. The hello frame is written and read before features are known, so `Message.EncodeFor(false)`, `Decode`, `WriteFrame` and `ReadFrame` stay. Tests and fuzz seeds moved to the five-field form; none removed. No vector file changed. No consensus, wire or stored-format change. Black reads it (C48 term 4); White checks the bytes in R86 D.

### D589. Clean-up round 87: a later grind job target or hours form refuses that job (code lane, W-73)

A `grind.jobs` entry whose `target` is not `tip`, `pending`, `tx:TID` or an entry hash but is well formed as a later keyword (lower-case letters, digits and dashes, optionally `:` and a printable ASCII value, at most 64 bytes), or whose `hours` this release cannot read, is refused alone, as an unknown key or level is (D584): the node starts, the other jobs run, the entry is kept byte for byte on every save, logged, and listed by `poon grind jobs` ("refused: unknown target T" / "unknown hours H", "(a newer poon?)") and `poon doctor`. A malformed known form (a bad TID after `tx:`, `tx:` without `until_from`, an empty target) still refuses the whole file.

### D590. Clean-up round 87: a write typing a refused job is invalid (code lane, W-73)

`PUT /v1/grind/schedule` and schedule edits (`poon grind schedule add`) refuse a job this release would refuse (an unknown key, level, target keyword or hours form) with `nodepolicy.ErrInvalid`, answered 422 `invalid` through the RPC, as the section check answered such a write before W-73. Only a refused job the file already holds may be written back, with its held bytes (D584).

### D591. Clean-up round 87: check times on the local 4-core container; every timeout keeps a third of margin (CU-04, R87 A)

GitHub Actions stay off for the clean-up milestone, so CU-04 was timed on the local 4-core container class Grey and Black run `scripts/checks.sh` on. Two full runs on main at 8acc5e2, both all ok:
- race `pkg/p2p`: 491 and 478 s (20 min timeout)
- race `pkg/sim`: 397 and 371 s
- race `pkg/cli`: 195 and 204 s
- `C43_BARE=100000`: 974 and 912 s (30 min)
- `S924_ALL=1`: 135 and 190 s (40 min)
- heavier history set: about 30 s (20 min)
- test step 622 and 581 s; long step 1146 and 1134 s

Every timeout keeps at least a third of margin (tightest `C43_BARE` at 1.8x), so none changed. The times are in CONTRIBUTING.md, AGENTS.md's long-tests rule and the `ci.yml` comments. No hard-fork test moved. Re-time on the runner once Actions run again (backlog).

### D592. Clean-up round 87: maxTips, maxUnplaced, the release pace and a layers ask's wait as host settings only tests set (CU-13, R87 A)

`maxTips` (4,096), `maxUnplaced` (65,536) and `releasePace` (10 a second) were package variables lowered or raised by tests for the whole process, so those tests could not run in parallel (D426). They are now constants. A host uses unexported `Config.tipsMax`, `unplacedMax` and `releasesPace` when a test set them through `export_test.go`. A layers ask's stale wait (`askTTL`, 30 s) can be shortened per host the same way (`Config.layersAskTTL`, at the three places that judge a layers ask stale). A real node's values are unchanged and pinned by `TestD592HostBoundsKeepTheDefaults`. No node setting reaches them. No consensus, wire or stored-format change. Black Part D item.

### D593. Clean-up round 87: faster tests that check the same things (CU-13, R87 A)

These tests now run in parallel through D592's host settings:
- the C44 and C46 tests and the C44 whole-step joins
- `TestBlue053ExplicitChainCatchesUp`
- the two longest `pkg/sim` tests, which share no state

Other changes:
- The tricklers test stops as soon as its check holds, within the same 20 s.
- Blue085A and C47A shorten the layers ask's wait to 5 and 6 s. C47A's "not asked again too soon" bound scales with it (5/6 of the TTL, as 25 s was of 30 s).
- `TestBlue098…` stays alone: it is a timing ratio.

Result: `pkg/p2p` race 480 s to 339 s (29% faster), `pkg/sim` 379 s to 273 s. Every test still runs.

### D594. Clean-up round 87: the rival cursor picks no more than the peers have room for (S9-22 join timeout, R87 A). Black Part D item

The regular check's rival cursor (D345) moved past every pick, including picks whose weight ask `weigh()` refused because the peer had `maxWeightAsks` open or the request pace was spent. With a peer slower to answer than one round, a whole round of rival picks was refused and skipped, and a rival version's pool came up again only a lap later (about 40 s for 2,049 pools). That was the S9-22 join's rare 2-minute timeout under load: the heavier pool was never asked. The rival picks are now capped at `weighRoom`, taken after the followed asks go out, as D446 capped the sweep. With one peer, or peers with equal room, the asks sent and their order are as before. Only the cursor changes: it stays on the first pool not yet asked. With unequal room across peers, the room the rival picks leave goes to the sweep. Every ask still goes through `weigh()`, so the pace is unchanged. No consensus, wire or stored-format change. Regression test `TestD594ARivalPoolWithNoRoomIsAskedOnceThereIsRoom` fails 6 of 6 on main and passes with the fix. The S9-22 join on the slowed box: 52 of 52 pass. **Black Part D item**: node code (`pkg/p2p/creditcheck.go`).

### D595. Clean-up round 87: S9-04 tests wait for each link to be verified before pushing (R87 A, tests only)

`TestS904ARivalClaimReachesDefaultPeers` copied the same history into its three nodes, so `converged()` held before the links were verified. With no regular check, a push sent then was lost: 12 of 60 runs failed on the slowed box. The new `pushReady` helper waits for each node's verified peers before the push. With it, the test passed 100 of 100 runs. `TestS904DefaultPushes…` used the same pattern behind 200 ms sleeps; `pushReady` replaces them. It was not the late follow answer: b listed c in every failure. No node code changed.
