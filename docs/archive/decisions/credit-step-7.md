# Decisions archive: D347 to D355 (Credit-series step 7)

## Summary

This file holds decisions D347 to D355, moved unchanged from
[`docs/decisions.md`](../../decisions.md) at the step 7 milestone end,
after Black confirmed Credit-series step 7, node policy and registries
(CREDIT-ROUND-61D). It covers step 7's rounds, R55 to R61: its list and
C32 and C33 (D347), the batch-level follow (D349, D350), the batch
versions and pending bounds (D351, D352), the registry batch file and the
outside batch sources (D353, D354), and the bundle settings and the
whole-step test (D355). Entries are moved whole: no entry is cut,
reworded or renumbered, and their order is the order they had in
`docs/decisions.md`. The one change: relative link targets inside
entries now start with `../../`, so they still reach the same files from
this folder; no visible text changed. `docs/decisions.md` keeps one index
line per entry here, and new entries still go at its end. The rule is
AGENTS.md "Milestone end: archive and fresh threads" (P5).

## Entries

### D347. Credit series round 55 (step 7's first round): a page waits for its items however they come (C32), noted Previous asks are sent when their walk ends (C33), and step 7's list

- **Decision:**
  - **C32: a page waits for its items, whatever order they are taken
    in.** Black found S608's cause (R54 D): the reply decided whether to
    page on by `extraLast`, the last pool entry taken as the answer's,
    which the worker sets only as it takes each entry in chain order.
    An item can wait here (behind its batch, for its credit entries, or
    for the chase's steps) and be taken after the reply and out of
    order; it is then not taken as the answer's, so `extraLast` never
    reached `Last` and the paging stopped. Now:
    - a reply whose `Last` is not yet held, or not yet seen as brought,
      keeps its ask open (so the page's items are still taken as its
      answer, uncharged) and the next page waits on the peer's
      `extWait`, up to `extTTL`, at most `maxExtAsks`;
    - `pageWaiting` asks the next page once `Last` is held and reaches
      the ask's anchor by its Previous links within one page (the
      ask's limit): an entry that page could have brought, further on
      than the anchor. It runs as soon as any item from the peer is
      taken, and each second from `retryExtAsks`;
    - a `Last` never sent, or never held, or not on a chain from the
      anchor, stops the paging once the wait passes, and the chase asks
      again when due (C28, RED-199 kept);
    - a repeated anchor still stops at once (RED-200 kept); the wait
      list full or the peer gone stops as before, and the list is
      dropped on leave.
  - **C33: ORANGE-084 P1 is kept, with its missing path.** A credit
    entry's Previous asked for while a pool walk with the peer is open
    is noted, not sent (P1), now with its walk and section. Each second
    (`resumeAll`), `flushNoted` sends each noted ask whose walk is no
    longer open (answered in full, cut short, gone stale) while an item
    still waits on it, and lets go one nothing waits on; nothing goes to
    a peer gone, and nothing while its walk is open. So a walk that
    stops at a held pool entry and never brings the Previous (the
    pruned case, C7) no longer leaves the ask to expire with what waits
    on it. The other P1 paths (held up by this node's bounds; wanted by
    a pool entry that lists it) are as built. ORANGE-084 P2 is kept as
    merged (clear).
  - **Step 7's remaining list** is written in step 6's format, with done
    tests and a Needs column (`docs/milestones/source/credit-series-step-7.md`,
    Rainbow R54 proposal 2): 10 items (S7-01 to S7-10), the holds C5,
    C7, C9 and C12.3 carried with the items that touch them, and G17.4
    as the whole-step check. S7-06 (building choices) is proposed for
    step 8 with the builder. S6-21's status cell now reads "done"
    (Black's R54 D nit).
- **Why:** C32 and C33 are Black's R54 D conditions; C33 had to land
  before P1 stays on `main`, and #715 merged with P1 at the start of
  this part.
- **Not changed:** no wire change, no consensus change, no depth limit.
  The page asked after the wait is one C28 allows from a held `Last`.
- **Tests:**
  - `TestC32AReplyBeforeItsItemsWaitsForThem` (the peer sends the reply
    first, with none of the page taken, and with the first of two pool
    entries taken: the next page is asked from `Last`, and nothing
    stops; fails without the change)
  - `TestD346APageWaitsForTheLastPoolEntryItBrought`, unchanged
  - `TestC28AnAskerPagesOnlyFromALastPoolEntryItHolds`, with the ask's
    wait cut to 1 s (the paging stops once it passes, and no ask is made
    from the entry not held)
  - `TestC33ANotedAskIsSentWhenItsWalkEndsWithoutIt` (internal: noted,
    not sent while the walk is open; once it ends the ask an item waits
    on is sent in its section and the other let go; nothing to a peer
    gone)
  - `TestS608ANodeOnAnotherBranchStepsBackAndTakesTheHistory` under
    repeated runs (see the PR)

### D348. Credit series round 55 fixes: the stated-form cache is bounded in bytes and age, and a limit-0 page waits for a whole page (BLUE-091)

- **Decision:**
  - **Stated forms bounded (RED-203).** The cache of stated forms
    (ORANGE-084 P2, `statedCache`) never keeps an item above
    `statedItemMax` (64 KiB): its stat is worked out for each peer it is
    written to, a small cost beside writing it. The forms kept hold at
    most `statedBytes` (16 MiB, each form's original body and stated
    copy) and, as before, `statedMax` (4,096). Keys are kept in the order
    their forms were (`statedCache.q`). Every insert first drops, from
    the oldest, the forms past `statedFor` and those that leave no room
    under either bound, each key looked at once, so an insert costs O(1)
    amortized. `retryExtAsks` sweeps the stale forms each second, so an
    idle node holds none for long. Before, stale forms went only once
    4,096 were held, then all at once, so large bodies stayed pinned.
  - **A limit-0 page waits for a whole page (RED-204, C32).** The page
    wait (`pageWaiting`) looks for the page's `Last` on a chain from the
    anchor within `extLimit(limit)` steps: the limit, or `extMaxEntries`
    (64) for 0 or above it, as `handleExtensionAsk` answers it (now
    through the same `extLimit`). The regular check and weight replies
    ask with limit 0, so a page longer than one entry whose reply came
    before its items stopped the paging until the next check.
- **Not changed:** no wire change, no consensus change, no depth limit.
  A stat is never counted (B1.7). C32 and C29 hold: a page still waits
  for its items however they come, and a stopped paging is still asked
  again by the regular check.
- **Tests:**
  - `TestBlue091StatedFormsAreBoundedInBytesAndAge` (internal; fails
    with large items kept, no byte bound, or forms past `statedFor` not
    dropped)
  - `TestBlue091ALimitZeroPageWaitsForAWholePage` (fails with limit 0
    looking one step back)
  - `TestAStatedFormIsWorkedOutOncePerMessage`, `TestC32*`, `TestD346*`
    and `TestC28*` pass unchanged.

### D349. Credit series round 56: decisions D1 to D346 archived, a noted credit ask outlasts its walk's expiry (C33.1), batch-level follow (S7-01), and series_ceiling over u64 witness sizes (S7-08)

- **Decision:**
  - **Archive (P5).** D1 to D346, everything up to the end of step 6,
    moved whole and in order into
    `docs/archive/decisions/up-to-credit-step-6.md`, with one index line
    per entry here. The only edit inside the moved entries: relative link
    targets now start with `../../` so they reach the same files; no
    visible text changed. The glossary's links point to the archive.
  - **C33.1: a noted ask lasts as long as its walk.** Black asked for the
    pruned case end to end (CREDIT-ROUND-55D). Writing it showed a gap:
    `expireLocked` expired every ask 4×askTTL after it was made. A
    Previous noted while a walk is open is stamped just after the walk's
    own ask, so when the walk's ask ran out unanswered both expired in
    the same sweep, the noted ask with what waited on it, before
    `flushNoted` could send it. Now `expireLocked` skips a key still in
    `walkNoted`. The walk's own ask still expires; once it is gone (or
    answered, or the extension ask closes) `flushNoted` sends the noted
    ask while something waits on it, or lets it go, and from then it
    expires as any ask. Nothing is held longer than the walk: a walk's
    ask lasts at most 4×askTTL from its last stamp, an extension ask at
    most `extTTL`, and a peer that leaves takes its noted asks with it.
  - **C33.1 end to end.** A node holds pool entry E without E's credit
    entry (dropped with `creditpool.Series.DropCreditEntry`, a test aid:
    Prune keeps every credit entry a held pool entry names, so a real
    prune never leaves this state). A peer brings 160 pool entries past
    E, the first credit entry naming E's as Previous; the node takes the
    whole history and E's credit entry again, regular check off and no
    new push, in well under a second. In this run the credit's own chain
    answer brings E's credit entry before the walk ends, so the
    noted-ask paths are shown by internal tests (walk answered, walk
    expired, extension closed); a backlog row notes the end-to-end case
    where only the walk could bring it.
  - **S7-01: `follow` at the batch level.** `Follow.Batches` (on the
    wire as batch scopes since S6-25, D323) is now handled by every
    follow-list operation: `AddFollow` merges batches into the series'
    entry and a whole series takes them in; `RemoveFollow` takes them off
    the list, or, from a series followed whole, puts their pools on
    `except` (a batch not released yet cannot be excepted, and a whole
    follow takes it once it is); a pool or credit followed only through
    its batch is not removed alone; `FollowsPool`, the open-file count,
    the import plan's follow count and the `MaxSections` count read a
    batch as its pools; a batch number past a fixed series, or past
    `max_batches`, is refused. Before, a follow naming only batches was
    taken as the whole series by `AddFollow` and dropped the series by
    `RemoveFollow`. `poon follow -batch N` and `poon unfollow -batch N`
    (RPC `FollowRequest.Batches`) set it.
  - **S7-08.** `DeclinesSeries` already compares `max_witness_size` as a
    u64 against `series_ceiling` (since D170 and RED-155); the done test
    is added, and fails if the size is cut to 32 bits.
  - **Step 7 list.** Black agreed it with amendments (CREDIT-ROUND-55D);
    they are written into the done tests, S7-06 moves to step 8 on the
    S6-02 terms, C12.1 is added to S7-03's holds, and the whole-step
    test gains "at the floor and at the ceiling, a connected peer's
    heavier history is still fetched by the chase and selected".
- **Why:** C33.1 is Black's in-round condition; S7-01 and S7-08 are the
  named pair; the archive is the owner's P5 (R56 A).
- **Not changed:** no wire change, no consensus change, no depth limit.
  A batch follow changes only what a node follows: version choice still
  weighs every pool of every version, followed or not (C9.1, C13.2).
- **Tests:**
  - `TestC331APrunedPreviousIsFetchedOnceItsWalkEnds` (end to end, above)
  - `TestC331ANotedAskOutlastsItsWalksExpiry` (internal: the walk's ask
    expires, the noted ask stays with what waits on it, is sent, then
    expires 4×askTTL later; fails without the change)
  - `TestC331ANotedAskOfAnExtensionIsSentWhenItCloses` (internal)
  - `TestS701FollowAtTheBatchLevel` (add and remove at every level;
    batches merged, taken into and off a whole series, refused with an
    issuer or except; a pool or credit followed through its batch not
    removed alone; fails without the change)
  - `TestS701ABatchFollowerSelectsARivalHeavierThroughAPoolItDoesNotFollow`
    and `TestS701ABatchFollowerSelectsARivalHeavierThroughALaterBatch`
    (Black's S7-01 amendment)
  - `TestANodeFollowsOneBatch` (S6-25, unchanged: the batch's scope
    announced, its pools held, other batches' pools not)
  - `TestS708SeriesCeilingReadsU64WitnessSizes` (fails with the size cut
    to 32 bits)

### D350. Credit series round 56 fixes: a batch follow is counted from its range, never listed without a bound (BLUE-092)

- **Decision:**
  - **Batches counted by range (RED-205).** Wherever a follow's batch
    matters (`setFollowWith`'s `MaxSections` count, `FollowedPools`,
    the import plan, `joinFollow`), a released batch is read as its pool
    range: counted from `StartPool` and `EndPool`, and a pool matched
    against the ranges, never by listing its pools. Counts saturate.
  - **Count before listing.** Where pools must be listed (`RemoveFollow`
    putting a batch's pools on `Except`, node start following a batch's
    pools in the engine), the batch is counted first (`BatchSpan`) and
    listed by count; no loop ends by `k <= hi` alone, which wraps at the
    last pool id. `RemoveFollow` refuses a batch that would take more
    than `MaxSections` pools off a whole series at once, with the way
    out. Node start skips a batch that would take the pools followed
    through batches past `MaxSections`, logs it and shows it in the
    follow view (`skipped`), so a batch named before its release and
    released large never hangs the start or is dropped silently.
- **Why:** a batch's size is the issuer's, up to `NoLimit` pools; the
  S7-01 loops took seconds and hundreds of MiB at 2^23 pools and never
  ended for a batch ending at pool 2^64 − 1 (Red, R56 B).
- **Not changed:** no wire change, no consensus change, no depth limit.
  A refusal or skip limits only what a node follows; what it takes,
  weighs and selects is unchanged (C9.1, C13.2, Black C34).
- **Tests:**
  - `TestBlue092BigBatchFollowIsCountedNotListed` (fails without the
    count check in `RemoveFollow`, with `joinFollow` keeping a batch's
    pools excepted, or with `setFollowWith` not counting a released batch)
  - `TestBlue092FollowedPoolsSaturates` (fails with `CheckFileLimit`
    adding without saturating)
  - `TestBlue092ImportOfABigBatchIsQuick`
  - `TestBlue092StartSkipsABatchTooBigToList` (fails without the count
    check at start)
  - `TestS701*` and `TestANodeFollowsOneBatch` pass unchanged.

### D351. Credit series round 57: the batch versions to hold (S7-03) and the pending credit entry bounds (S7-04) are node policy settings, and pending entries have an age bound

- **Decision:**
  - **Four new bounded settings, in a `credit` section of node.json**
    (`nodepolicy.Credit`), listed by `poon policy limits` with their
    floors, ceilings and defaults, and read by the node at start into the
    batch versions (`seriesver.Config`) and their pools
    (`creditpool.Config`) through `Policy.VersionsConfig` and
    `Policy.CreditConfig`. Before, both used their package defaults only.
    - `credit.keep_versions` (S7-03): inactive batch chains kept at
      Prune besides the selected one. Default 4, floor **2** (Black,
      R55 D: a rival always held beside the selected version), ceiling
      256. Prune's other rules hold whatever it is: a chain heavier after
      its fork than the selected one is never dropped, a version taken
      since the last Prune is spared, and a dropped version stated
      heavier is fetched and taken again (C9, C12.1, C24).
    - `credit.max_pending` (S7-04): pending credit entries a pool keeps.
      Default 4096, floor 64, ceiling 2^20.
    - `credit.pending_per_credit` (S7-04): pending credit entries one
      credit keeps. Default 64, floor 4 (`PendingRivals`), ceiling 4096.
      In a credit series a transaction waits only inside a credit entry,
      so this is also the bound on a credit's pending transactions
      (G17.2c's "pending transactions per credit").
    - `credit.pending_age_seconds` (S7-04, new): how long a pending
      credit entry waits, unnamed by any held pool entry, before Prune
      lets it go. Default a day, floor 10 minutes, ceiling 30 days.
  - **The age bound** (`creditpool.Series.dropAged`, from `Prune`, in a
    quiet pool too): every pending entry past its age that no pending
    entry builds on is let go, newest first, so an aged chain goes from
    its tip back in one pass, and an aged entry under a younger child
    stays until the child goes. It changes only the pending set; Prune
    then drops from a credit chain only what no held pool entry or
    pending entry names, so a credit entry a held pool entry names is
    never let go (C7). An entry let go is new to the node when sent
    again: taken and kept pending, not a known item, so never charged as
    a repeat (C12.3). Nothing in it touches a chase (C29).
  - **The count bounds keep RED-163's rule** (D254): over a credit's
    share or the pool's, the fullest credit gives up its least-worth
    entry (an empty one before one that pays), the newest among equals,
    so a flood of new entries never pushes out a payment already
    waiting. The step 7 done test's "oldest of the fullest credit goes
    first" is met by the age bound; for the count bound the list now
    names RED-163's rule, for Black to agree.
- **Why:** S7-03 and S7-04 are the named pair (Black, R56 D). Each
  setting is a lack of information at worst: none can make a heavier
  history or version unacceptable, and none limits by depth (G17.4).
- **Not changed:** no wire change, no consensus change. The defaults of
  `keep_versions`, `max_pending` and `pending_per_credit` are the old
  package defaults; the age bound is new (a day by default).
- **Tests:**
  - `TestS703AtTheFloorTheHeaviestRivalsStayAndADroppedOneIsTakenAgain`
    (batchver, keep 2: the two heaviest of five lighter rivals kept, the
    three lightest dropped after the spare round, the selected chain
    untouched; the lightest, sent again and shown heavier, selected and
    kept)
  - `TestS703S704CreditSettingsReachTheVersions` (node: defaults, floors
    and ceilings reach `seriesver` and `creditpool`; one below a floor or
    above a ceiling refused)
  - `TestS704PendingEntriesPastTheirAgeGoAndComeBack` (creditpool, on a
    test clock: a chain past its age goes from the tip back, an aged
    entry under a younger child stays, one named by a held pool entry
    stays, one sent again is taken as new and kept pending; fails without
    the change)
  - `TestADroppedVersionStatedHeavierIsTakenAgain`, the C24 tests and
    `TestC9PrunedVersionShownHeavierIsFetchedAgain` pass unchanged; they
    prune with no inactive chain kept, below the new floor.
  - `TestLimitsBounds` covers the four new bounds.

### D352. Credit series round 57 fixes: the pending age bound runs on a timer, and a restart keeps each entry's age (BLUE-093)

- **Decision:**
  - **On a timer (RED-206).** Every minute a node runs the pending age
    drop on each held batch version's pools
    (`creditpool.Series.PruneAged` through
    `seriesver.Holder.PruneAgedPools`), then writes again the logs of
    the versions it changed. It is the age drop alone: `dropAged`,
    then the credit chain entries nothing pending and no held pool entry
    names. It prunes no pool history and no version, and leaves the
    pool entries taken since the last Prune their spare round, which
    only a real Prune uses (C9.3, C23, Black C35).
  - **Ages kept.** A credit entry is logged with its arrival time
    (store kind 8, `KindCreditEntryAt`: unix nanoseconds, then the
    entry), and taken in again at start with it
    (`creditpool.Sender.At`), so the start Prune lets go what is past
    its age. A record without a time (kind 5), with one that cannot be
    read, or with one ahead of the clock counts as arriving now, never
    as past its age.
- **Why:** the age bound (S7-04, D351) ran only inside a Prune, which a
  running node calls only when a pool turns away more than
  `credit.max_pending` entries or a rival arrives. And every start made
  each pending entry young again (Red, R57 B).
- **Not changed:** no wire change, no consensus change, no depth limit.
  A credit entry a held pool entry names is never let go (C7). One let go
  and sent again is taken as new (C12.3). No chase is touched (C29).
- **Stored format:** kind 8 is new in the pool items logs and holds
  every credit entry taken. An older node (a downgrade) leaves all those
  records out and writes the log again without them: it replays its pool
  entries without their credit entries and fetches them again (C7), and
  drops pending entries until sent again. Slower, never a fork; White
  judges the downgrade path.
- **Tests:**
  - `TestBlue093AgedPendingEntriesGoOnTheTimerAlone` (fails if
    `PruneAged` does not drop, or clears the fresh set)
  - `TestBlue093ArrivalTimeSetsThePendingAge` (fails if a zero or future
    time is not read as now)
  - `TestBlue093PendingAgeOnARunningNodeAndAcrossARestart` (fails if
    start drops the logged time)
  - `TestBlue093TheTimerLetsAgedEntriesGo` (fails without the timer)
  - `TestS704PendingEntriesPastTheirAgeGoAndComeBack` and `TestC7*`
    pass unchanged.

### D353. Credit series round 59: the registry batch file (S7-10) and the outside batch sources (S7-02)

- **Decision:**
  - **S7-10: the registry format stays open (G18.2, AR 8).** Today's
    address format (D44) is kept as it is, at `format` 1. A registry may
    name a separate, optional batch file in a new optional `batches` key:
    a location relative to the registry's own, or absolute
    (`registry.Resolve`). A reader that does not know the key, a node
    from before this decision, still reads every address. The batch file
    is `{"format": 1, "releases": [...]}`, each release in the JSON form
    `poon series release` prints, so an issuer publishes what it already
    makes. `registry.FetchRegistry`, `FetchBatches`, `ParseBatches`,
    `EncodeBatches` and `EncodeWithBatches` read and write it.
    - Batches are read **only** from that file, never from the registry
      document itself. A release that does not decode is skipped, as a
      bad address is. A batch file is at most 4 MiB (`MaxBatchSize`) and
      at most 4,096 releases are read from it (`MaxReleases`).
    - **A registry on the web never makes a node open a local file.** A
      registry read over http or https may name only an http or https
      batch file. A registry read from a file may also name a file
      path, which is taken relative to its own folder.
    - Everything read is unchecked. Taking it (checked in full, as from a
      peer, then held and passed on like one) is S7-09.
  - **S7-02: outside batch sources (G17.2a; NP "Outside batch sources",
    AR 6, 7).** A new `batch_sources` section of node.json
    (`nodepolicy.BatchSources`):
    - `no_import`: turns off manual import. `poon series add-release` is
      then refused, on a running node and on node.json alike, with
      `ErrSourceOff` naming the setting. node.json as it is now decides,
      so no reload is needed. On by default. The releases a node already
      keeps in node.json are its own store, not an import, and are read at
      start whatever it says.
    - `registry`: reads each registry's batch file (S7-10) and takes its
      batches. Off by default, as the network is the preferred way. What
      it governs is built in S7-09.
    - `issuer_sites`: batch file locations an issuer publishes, in the
      same format, read as a registry's batch file (S7-09). None by
      default; at most 256, none empty.
    - **The network is always on.** No setting stops a node taking a
      batch a peer sends or answering for one. A peer's release takes
      `node.AddReleaseContext` directly and never reads `batch_sources`.
    - **Working out implied batches is not a setting (for Black to
      agree).** An implied batch needs no release, and a release of one
      is refused (`series.AddRelease`, SB 4.2). Working it out from the
      series is the only way any node knows it; what G15.8 (D304) carries
      over the network is the newest *release*, which proves the batches
      before it. A node that did not work implied batches out could never
      take a history in them, which would make a heavier history
      unacceptable (G17.4). So that source stays on, and S7-02's
      "each on or off" holds for the three sources that can be off.
- **Why:** S7-10 and S7-02 are the named pair (R57 A). Every source is a
  lack of information at worst. None can make a heavier history or version
  unacceptable, and none limits by depth. A batch from any source is
  checked like one from a peer and is never preferred to a heavier
  version from peers (B3.27, RK3.13).
- **Not changed:** no wire change, no consensus change. The registry's
  address format and its `format` number are unchanged. `batch_sources`
  is not yet in the bundle, the text view or the GUI's Set limits; that
  is S7-07. A bundle import (`poon policy import`) that brings releases
  of a series is not yet held back by `no_import`; it joins S7-07 with
  the bundle (backlog row).
- **Tests:**
  - `TestS710TheBatchFileIsSeparateAndOptional` (registry: without a
    batch file read as before; with one, batches from that file only;
    inline releases in the registry ignored; `Parse` and `Fetch`, the
    reader from before, get every address; a file registry resolves
    against its folder)
  - `TestS710BatchFileLocationsAndBadEntries` (a web registry naming
    `file://` or another scheme is refused; a release that does not
    decode is skipped)
  - `TestS702OutsideBatchSources` (nodepolicy: defaults, round trip,
    bounds, no field turns the network off)
  - `TestS702ImportOffRefusesAddRelease` (cli: refused on node.json and
    on a running node, node.json keeps no release; turned on again, the
    same release is taken. Fails without either gate.)
  - `TestS702APeerReleaseIsTakenWithImportOff` (node: the peer path takes
    a release with import off)

### D354. Credit series round 60: outside batches are taken (S7-09), K and the arrival cap are bounded settings (S7-05), and a refused batch file costs no address (W-59)

- **Decision:**
  - **S7-09: a node takes batches from outside sources (G18.1).**
    `p2p.Host.LoadBatches` reads, with `batch_sources.registry` on, the
    batch file each registry on `p2p.registries` names
    (`registry.FetchRegistry`), and the files on
    `batch_sources.issuer_sites`. It runs from the connection manager on
    its own timer (`p2p.registry_seconds`, an hour by default), whether or
    not the node is short of peers.
    - **Checked in full as a peer's.** Each release goes to
      `node.AddReleaseContext`, the path a peer's release takes: witness,
      chain and fields, every one (owner rule: every import fully
      verified). A batch of a series the node does not follow is left; one
      held already is left with no hashing.
    - **Then held and passed on like a peer's.** A new batch of the
      running chain is indexed and announced (`Released`). A rival
      version goes to the batch versions and is announced, and is weighed
      there with no regard to where it came from. If the versions select
      it, the node reloads, as for a peer's. An outside source is never
      preferred to a heavier version from peers.
    - **Taken in batch order,** so a chain's batches meet the batch
      before them. One whose previous batch is held nowhere is left for
      peers to bring.
    - **Bad data is charged as a peer's is.** A release that doesn't check
      is refused and logged with its location. The file's other releases
      are still taken. After 8 bad releases the rest of that file is left
      until the next read. A registry or site that is offline or lies
      changes nothing the node takes from peers.
  - **RED-207 met:**
    - every batch file is read through `registryClient` built for its own
      location (`batchClient`), never the registry's, so the
      public-address dialer checks every connection, and no redirect is
      followed;
    - a file location must be a regular file. It is checked on the file,
      opened without blocking (`registry.openRegular`, `ErrNotRegular`),
      so a FIFO or device never holds the reader;
    - each registry and batch file read has a 30 s limit;
    - `batch_sources.issuer_sites` takes only http, https or `file://`
      URLs or plain paths.
  - **W-59 met:**
    - `registry.Fetch` no longer looks at `batches`, so a value this node
      won't open costs none of the registry's addresses.
    - `FetchRegistry` keeps the entries and reports the refusal in
      `Registry.BatchErr`.
  - **W-60 met.** The batch file has its own format number,
    `registry.BatchFormat` (1), which moves separately from `Format`.
  - **S7-05: K per pool and the layers-by-arrival cap (G17.2d) are
    done.** `p2p.top_k` (1 to 64, off by default, D340) and
    `p2p.arrival_max` (16 to 65,536, D211) were already bounded,
    listed by `poon policy limits`, and in node.json, so they already ride
    a settings bundle. The test now checks each at its floor and ceiling
    through limits and a bundle round trip, and one past either refused
    with the bound named. Black's floor test is
    `TestS609KOrdersWhatIsFetchedNeverWhatIsSelected` (top_k 1): a heavier
    rival history is still taken and selected.
- **Why:** S7-09 and S7-05 are the named pair (R59 A). RED-207 and Black's
  R59 D notes say what S7-09 must meet, and W-59 is White's in-round
  condition. Every source still only adds information: none can make a
  heavier history or version unacceptable, and none limits by depth.
- **Not changed:** no wire change, no consensus change. A batch from a
  registry is taken exactly as one from a peer.
- **Tests:**
  - `TestS709RegistryBatchesAreCheckedAndTaken`: two good releases are
    taken and a bad one refused; reading again checks nothing; with the
    source off nothing is read; an offline and a lying registry take
    nothing, and a peer's release is still taken.
  - `TestS709AnOutsideRivalIsWeighedAsAPeersIs`: a rival from a
    registry is held and the node selects what a twin selects from a
    peer.
  - `TestS709BatchFilesUseThePublicDialerAndNeverBlock`: a loopback batch
    URL gets no request; a redirect isn't followed (fails without the
    guard); a FIFO is refused at once and the next site is still read.
  - `TestW59ARefusedBatchFileKeepsTheAddresses`
  - `TestRED207AFileLocationMustBeARegularFile`
  - `TestS705KPerPoolAndTheArrivalCap`

### D355. Credit series round 61: the step 7 settings in the bundle and the text view (S7-07), and the whole-step test; step 7's list is final

- **Decision:**
  - **S7-07: every step 7 setting rides the bundle, `policy limits` and
    the text view (G17.5).** The seven bounded step 7 settings
    (`credit.keep_versions`, `credit.max_pending`,
    `credit.pending_per_credit`, `credit.pending_age_seconds`,
    `p2p.top_k`, `p2p.arrival_max`, `series_ceiling`) are listed by
    `poon policy limits` with floor, ceiling and default, shown by
    `-o table`, and drawn by the GUI's Set limits (it draws each limit the
    command lists). They and `batch_sources` are exported and imported in
    a settings bundle like every node setting: taken only with
    `-settings` (RED-043), named in the plan otherwise, and an import with
    a value out of bounds is refused with the setting named.
  - **`no_import` holds back a bundle's releases (Black R60 D).** With
    `batch_sources.no_import` set on the node, or set by the import
    itself, a policy or settings import brings no release: each series
    keeps the releases the node already had (none for a new one), and the
    plan names what was held back in `dropped_releases`
    (`withLocalReleases`). A peer can still send the batch.
  - **`issuer_sites` paths are handled as registry files are (RED-055).**
    A plain export leaves out an issuer site that is a local file or
    carries a user, password, query or fragment, and says so; an import
    takes a local issuer file only with `-full` or when `-map-path`
    points it at this machine, and lists it as skipped otherwise.
    `-map-path` now rewrites issuer files too, and a `file://` location
    keeps its scheme. The import preview names an issuer file that isn't
    here (`Fit`), and no longer reports a `file://` registry as missing
    when its file is there. A site with a scheme this node doesn't read
    (`ftp://`) is refused on import, not passed over.
  - **The whole-step test (G17.4, Black R59 D and R60 D).** With every
    step 7 setting at its floor (the seven bounded ones, every outside
    source off with manual import off, and a follow of batch 1 only),
    then at its ceiling (every source on with 256 issuer sites, and the
    whole series followed), a node connects to one peer that holds a
    heavier history: a rival version B of batch 1, heavier through a
    history in one of B's pools, and two rival histories in A's pool.
    Nothing is pushed to the node. It fetches B and the heavier histories
    from its peer with its regular check on (C29), selects B and B's pool
    tip, and in A's pool the heavier history, as its peer does. Neither
    end stops it, and no setting limits by depth. `p2p.top_k` at its
    floor of 1 still keeps and selects the heavier rival (C9.3).
  - **Order independence at the floors.** `TestStep6OrderIndependence`
    also runs with every step 7 setting at its floor on each of its three
    nodes, and they still end on the same versions, tips and weights.
  - **Step 7's list is final:** 9 of 10 items done and S7-06 in step 8.
    Black confirms the step in R61 D.
- **Why:** S7-07 and the whole-step test are the named pair (R60 A), and
  Black's R60 D notes say what they must meet. Every setting still only
  bounds what a node keeps or reads from outside; none makes a heavier
  history unacceptable.
- **Not changed:** no wire change, no stored-format change, no consensus
  change. The bundle format is node.json's, which already held every step
  7 setting.
- **Tests:**
  - `TestS707EveryStep7SettingInLimitsAndTheBundle`: every bounded step 7
    setting is listed; all at the floor, then all at the ceiling, survive
    an export, read back and import with `-settings`; without it none is
    taken and each is named; one past either end is refused by
    `SetLimits` and by an import.
  - `TestS707BatchSourcesInTheBundle`: `batch_sources` round trip; local
    issuer files left out of a plain export and skipped on import unless
    `-full` or mapped (also as `file://`); `Fit` names a missing one;
    `ftp://` and too many sites refused. Fails without the change.
  - `TestS707NoImportHoldsBackABundlesReleases`: with `no_import` a
    merge, replace, series-only and settings import bring no release; a
    held release stays; with import on the release is taken; a file that
    turns `no_import` on is held to it. Fails without the change.
  - `TestS707Step7SettingsThroughTheCommands` (`pkg/cli`): `policy limits
    -set` at the floor and the ceiling, shown by `-o table`, carried by
    `settings export` and `settings import -apply`, out of bounds refused.
    It passes without the change too: the commands already carried them.
  - `TestStep7WholeStepAtEveryFloorAndCeiling` and
    `TestStep6OrderIndependenceAtStep7Floors` (`pkg/p2p`): these cover
    paths built earlier and pass without this round's code.
