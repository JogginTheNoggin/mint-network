# Credit-series Round 56, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 56, step 7's second round. Part D
ran alongside Part C, with one early read of Blue's fix.

- `main` at `b377ae4`, from #721 to #722:
  - Merged: Black's CREDIT-ROUND-55D and handover note (#721).
  - **Archive (P5).** D1 to D346 moved whole into
    `docs/archive/decisions/up-to-credit-step-6.md`, one index line each
    left in `decisions.md`. Only relative link targets changed.
  - **D349 (C33.1).** `expireLocked` no longer expires a credit ask that
    is still noted for an open pool walk. Writing the end-to-end test
    showed that a noted ask was stamped just after its walk's ask, so
    both expired in the same sweep, before `flushNoted` could send it.
    The walk's own ask still expires, and from then the noted ask is
    sent, or let go, and expires as any ask.
  - **D349 (S7-01).** `Follow.Batches` is handled by every follow-list
    operation: add, remove, join into and off a whole series,
    `FollowsPool`, the open-file count, the import plan and the
    `MaxSections` count. `poon follow -batch` and `unfollow -batch`.
  - **D349 (S7-08).** `DeclinesSeries` already compared the u64 witness
    size; the done test is added.
  - **D349 (step 7 list).** Black's R55 amendments are written into the
    done tests, S7-06 is in step 8, and C12.1 is on S7-03.
- **Red** found RED-205 (a batch follow listed pool by pool, with no
  bound and a wrap at the last pool id). In-round.
- **Blue's BLUE-092 (D350)**, PR #724 (`claude/project-thread-q8wxy9`), read
  early at `66a5629`; `ea2bfc5` adds only its docs, fixes it. Black sent its terms (C34) before the push and
  gave one early read: clear, no rework asked.
- No Orange proposal this round (Orange is at low cadence).
- No wire change, so White wasn't called.

**Result: 6 clear, 0 with a condition, 0 blocked. C33.1 and C34 are
met. Nothing needs the owner.**

- **Nothing here changes what is taken, judged or weighed.** No depth
  limit, no size cap. A follow only changes what a node holds; version
  choice still weighs every pool of every version (C9.1, C13.2, C31).
- **C33.1 is met on every path Black listed.**

  | Path (C33.1) | What D349 does | Shown by |
  | --- | --- | --- |
  | The walk's ask answered while older pages still come | The noted ask isn't sent early; `flushNoted` sends it after the walk if still waited on | `TestC33ANotedAskIsSentWhenItsWalkEndsWithoutIt` |
  | The walk's ask left open until it expires | The noted ask is skipped by `expireLocked` while noted, then sent by `flushNoted` | `TestC331ANotedAskOutlastsItsWalksExpiry` (fails without the fix) |
  | An extension paging, closed at its reply | Sent once the extension ask closes | `TestC331ANotedAskOfAnExtensionIsSentWhenItCloses` |
  | End to end: E held, its credit entry gone | Whole history and E's credit entry taken, no push, regular check off, well under 4 × `askTTL` | `TestC331APrunedPreviousIsFetchedOnceItsWalkEnds` |

  In the end-to-end run, the credit's own chain answer brings E's entry
  before the walk ends. Grey put the case where only the walk can bring
  it on the backlog. Black agrees: the three internal tests cover that
  path's parts, and at worst it's a delay the regular check (C29) ends.
  The skip holds nothing longer than its walk: a walk's ask lasts at
  most 4 × `askTTL` from its last stamp, an extension at most `extTTL`,
  and a peer that leaves takes its noted asks with it.
- **S7-01 meets Black's amendment.**
  `TestS701ABatchFollowerSelectsARivalHeavierThroughAPoolItDoesNotFollow`
  and `TestS701ABatchFollowerSelectsARivalHeavierThroughALaterBatch` show
  a node following only batch 1 selecting the heavier rival of batch 1
  when the weight is only in a pool it doesn't follow, or only in batch 2.
- **C34 (new this round, met by BLUE-092).** Black's terms for RED-205's
  fix, sent to Blue before the push. Every path:

  | Path (C34) | What BLUE-092 does |
  | --- | --- |
  | `RemoveFollow` from a whole series | Counts each batch with `BatchSpan` first, refuses one past `MaxSections` with the reason, lists by count |
  | `joinFollow` (follow a batch of a series followed whole) | Takes the batch's pools off `Except` by range (`batchRanges.has`), lists none |
  | `Merge` (import plan) | Counts the joined parts by range (`partsPools`) |
  | `setFollowWith` on each edit | Counts a released batch's real size from its range, saturating; over `MaxSections` refused |
  | `node.configure` at start | Counts each released batch across all rules first; one that would pass `MaxSections` is skipped, logged, kept in `SkippedBatches` and shown as "skipped" in the follow view |
  | `FollowedPools` and `CheckFileLimit` | Saturate, so a batch spanning every pool id isn't counted as none |

  No loop ends by `k <= hi` alone. A refusal or skip limits only what a
  node follows; the S701 rival tests pass unchanged on the branch.
- **C18.2 holds, unchanged.**

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #721 merged, archive P5 | clear | Decisions moved whole; only link targets changed |
| 2 | #722, D349: C33.1, a noted ask outlasts its walk's expiry | clear, **C33.1 met** | Holds a noted ask no longer than its walk; every listed path tested |
| 3 | #722, D349: S7-01, batch-level follow | clear | Only what is followed. A batch follower still weighs and selects a heavier rival through unfollowed pools and later batches |
| 4 | #722, D349: S7-08 | clear | Test only; the u64 compare was already there |
| 5 | #722, D349: step 7 list | clear | R55 D amendments written in as agreed |
| 6 | #724, BLUE-092 at `ea2bfc5`, D350: RED-205 | clear, **C34 met** | Counts by range before any list; refusals and skips are visible and touch only the follow |

## Notes

- **Backlog (agreed):**
  - C33.1's end-to-end case where only the walk can bring the Previous
    (Grey's row). A delay at most.
  - Resolve a batch follow against the batch's selected version when it
    is read. Today `node.configure` fixes the pools from `ReleaseOf` at
    start, so a heavier rival version of a followed batch with other
    pools is followed only after a restart. Its weight is still counted
    and it is still selected (S701 tests); only holding its pools waits.
  - `seriesver.PoolsOf` loops `k <= b.EndPool`, with the same wrap at
    the last pool id. It has no caller outside tests, so it's no fork
    risk now. Make it loop by count before anything calls it.
- **Step 7 next pair: S7-03 with S7-04.** They touch C5, C7 and C12.1.
  Black will check each path in the done tests: the floor at least 2, a
  dropped version stated heavier taken again, a dropped pending entry
  sent again not charged as a repeat (C12.3), no drop ends a chase
  (C29), and nothing a held pool entry names is dropped.
- **Carried conditions:**
  - C1, C3, C4, C6, C13.1, C13.2, C14 to C25, C25.1, C24.1, C26, C27,
    C27.1, C27.2, C28 to C33, C33.1, C34: met.
  - C5, C7, C9 and C12.3: hold.
  - C8, C10 and C11: met on the push, ask and walk paths.
  - C12.1: met on all paths.

  All still hold.

## How Black checked

- Read #722 on `main` at `b377ae4`: D349; `creditask.go`
  (`expireLocked`, `flushNoted`, `walkNoted`); `creditpool.DropCreditEntry`
  (test aid only); `nodepolicy/follow.go`, `bundle.go`, `filelimit.go`;
  `node.configure`; the C33, C33.1, S7-01 and S7-08 tests; the step 7
  list against CREDIT-ROUND-55D's amendments.
- Read BLUE-092 at `66a5629`: D350, `BatchSpan`, `addSat`,
  `batchRanges`, `partsPools`, `node.configure`, the follow view, and
  the BLUE-092 tests. Checked `seriesver.PoolsOf`'s callers.
- On `main`: `go vet ./...` and `go test -count=1 ./...` pass; `-race`
  on `node`, `nodepolicy`, `store`, `tracking`, `wire`, `daemon`,
  `batchver`, `seriesver`, `series`, `poolentry`, `creditpool`,
  `creditchain`, `poolhist`, `tally`, `credit`, `engine` and `p2p`
  passes. The S7-01, S7-08, C32, C33, C33.1, S608 and order-independence
  tests pass 8 runs under `-race`.
- On BLUE-092 (#724 at `ea2bfc5`; `ea2bfc5` adds only docs over `66a5629`): `go vet ./...` and
  `go test -count=1 ./...` pass; `-race` on `p2p` and `node` passes; the
  S7-01, BLUE-092 and order-independence tests pass 5 runs under
  `-race`; `nodepolicy`, `rpc` and `node` pass 3 runs under `-race`.
- Eight wire fuzzers (`FuzzScopeList`, `FuzzScope5Header`,
  `FuzzSection5`, `FuzzExtension`, `FuzzLayersReply`, `FuzzCreditPart`,
  `FuzzBatch`, `FuzzDecode`), 30 s each, with no failures.
- C18.2: Orange's `TestOrange079Catchup` and `TestOrange079Fan`
  (`ORANGE079=1`, a chain of 1,000, 25 ms each way):

  | Build | 1 peer, 8 KiB | 1 peer, 32 KiB | 3 peers, 8 KiB | 3 peers, 64 KiB |
  | --- | --- | --- | --- | --- |
  | `main` | 2.10 s | 2.00 s | 2.11 s, 2.28 MB | 1.98 s, 1.59 MB |

- Deep histories: Orange's `TestOrange083Adoption` (`ORANGE083=1`,
  revert budget 1, a first history of 1,000, then a heavier rival of
  1,258 from the pool root):

  | Build | Chase steps 200,000 (default) | Chase steps 1,000 |
  | --- | --- | --- |
  | `main` | 1.23 s | 2.26 s |
