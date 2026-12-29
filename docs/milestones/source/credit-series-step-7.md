# Credit-series step 7: node policy and registries (remaining list)

Step 7 of the Credit-series update is "Node policy and registries (G17,
G18)" in [grey-to-change.md](../../proposals/credit-series/grey-to-change.md),
sections 17 and 18. This is its remaining list, written at the start of
Round 55 under AGENTS.md "Milestone lists, triage and the part log", in
the format of [step 6's](credit-series-step-6.md) (Rainbow R54). Black
agreed the list and its "done" tests in R55 D (CREDIT-ROUND-55D), with
amendments now written into the tests below. Items join only through
triage.
The step ends when every item's tests pass and Black's open conditions
are met.

What step 7 starts from: node policy (`pkg/nodepolicy`) already follows
an issuer, a series, pools of a series and credits of a series
(`Follow`), and holds the step 6 settings with floors and ceilings
(`p2p.top_k`, `p2p.arrival_max`, `p2p.held_releases`, the parts and
wait limits; `limits.go`). The registry (`pkg/registry`) lists peer
addresses only. The table says what is done and what is left.

## Status key

- **done**: built and reviewed; its test is named.
- **partly**: the named part is left.
- **open**: not started.
- **decided**: settled another way in an earlier decision; nothing to
  build unless Black disagrees.

Every condition an item meets lists all the paths it covers (Rainbow
R54 proposal 2).

## Node policy (G17)

| Id | Item | Status | Needs | "Done" test |
| --- | --- | --- | --- | --- |
| S7-01 | G17.1 `follow` at the batch level: a follow names an issuer, a series, a batch, pools or credits; following a credit or pool holds the whole pool history and the batch chain | **done** (R56, D349): `Follow.Batches` merged, removed, taken into and off a whole series, counted as its pools; `poon follow`/`unfollow -batch`; announced as batch scopes since S6-25 (D323) | none | `TestS701FollowAtTheBatchLevel` (`AddFollow`/`RemoveFollow` round trips at every level); `TestANodeFollowsOneBatch` (the batch's scope announced, its pools held, other batches' pools not); Black's amendment (C13.2, C31): `TestS701ABatchFollowerSelectsARivalHeavierThroughAPoolItDoesNotFollow` and `...ThroughALaterBatch` (a batch follower still weighs every pool of a rival version and of later batches, and selects the heavier version) |
| S7-02 | G17.2a Outside batch sources: settings for the registry, the issuer site, import and computing implied batches, each on or off; the network is always on | **done** (R59, D353): node.json `batch_sources` with `no_import` (enforced: `poon series add-release` refused on a running node and on node.json), `registry` and `issuer_sites` (they govern S7-09); no setting turns the network off; working out implied batches stays on, for Black to agree: an implied batch needs no release and a release of one is refused (SB 4.2), so a node that did not work it out could never take a history in it (G17.4) | none (S7-09 builds what the registry and issuer-site switches read) | Each source off: no batch is read from it, and the same batches still arrive from peers; each on: a batch from it is checked and taken as one from a peer; no setting turns the network off; Black: a batch from an outside source is never preferred to a heavier one from peers (the registry or issuer site serves a lighter rival, and the node still selects the heavier one from peers); `TestS702OutsideBatchSources`, `TestS702ImportOffRefusesAddRelease`, `TestS702APeerReleaseIsTakenWithImportOff` |
| S7-03 | G17.2b Batch versions to hold: a setting with floor and ceiling for how many rival versions of a batch number are held | **done** (R57, D351): `credit.keep_versions`, default 4, floor 2, ceiling 256, read into `seriesver.Config`; Prune's keep rules unchanged | none | At the floor a node still holds the heaviest version and every version heavier than its selected one (C9); a lighter version over the setting is dropped only while nothing held includes it (C5) and can be fetched again (C7); Black: the floor is at least 2, so a rival is always held beside the selected version, and at the floor a version dropped over the setting and later stated heavier is taken again (C12.1, C24); `TestS703AtTheFloorTheHeaviestRivalsStayAndADroppedOneIsTakenAgain`, `TestS703S704CreditSettingsReachTheVersions`; the retake tests (`TestADroppedVersionStatedHeavierIsTakenAgain`, C24) prune with none kept, below the floor |
| S7-04 | G17.2c Pending credit entries (count and age) and pending transactions per credit: settings with floors and ceilings | **done** (R57, D351): `credit.max_pending`, `credit.pending_per_credit` (which bounds a credit's pending transactions too, as they wait only inside credit entries) and the new `credit.pending_age_seconds`, read into `creditpool.Config`; the age bound lets go the oldest unnamed pending entries at Prune | none | Over either bound the oldest pending entry (or transaction) of the fullest credit goes first; one dropped can be sent again and is taken; a pending entry a held pool entry names is never dropped (C7); Black: a pending entry dropped over a bound and sent again is not charged as a repeat (C12.3), and dropping never ends a chase (C29); the count bounds keep RED-163's rule (the fullest credit gives up its least-worth entry, newest among equals, so a flood never pushes out a waiting payment), for Black to agree; `TestS704PendingEntriesPastTheirAgeGoAndComeBack`, `TestS703S704CreditSettingsReachTheVersions` |
| S7-05 | G17.2d K per pool and the layers-by-arrival cap | **done** (R60, D354): `p2p.top_k` (1 to 64, off by default) and `p2p.arrival_max` (16 to 65,536) are bounded, listed by `policy limits` and carried in node.json, so in a settings bundle; checked at floor and ceiling through limits and a bundle round trip | none | Both settings round-trip through `policy limits`, the bundle and import; a value below the floor or above the ceiling is refused with the bound named; Black: at `p2p.top_k`'s floor a heavier rival history is still kept and selected (the `Prune` keep rules, C9.3); `TestS705KPerPoolAndTheArrivalCap`; Black's floor test: `TestS609KOrdersWhatIsFetchedNeverWhatIsSelected` (top_k 1) |
| S7-06 | G17.3 Building choices: which credits and pools to build for, when, and the rule for choosing among rival credit entries for one head (NP 10) | **moved to step 8** (Black agreed, R55 D, on S6-02's terms: done test unchanged, Black in that Part D): no node code builds credit or pool entries yet (D344) | step 8 credit-path builder | In step 8, unchanged: a node set to build for pool P builds only for P; given two rival credit entries for one head it builds on the one the rule picks, and a peer's heavier history still wins (C9) |
| S7-07 | G17.5 Bundle, export and import, and `policy limits`: add the new settings; the text views and the GUI's Set limits follow | **done** (R61, D355): the seven bounded step 7 settings listed, shown by `-o table` and drawn by the GUI's Set limits; they and `batch_sources` ride the bundle (taken only with `-settings`, out of bounds refused); `no_import` holds back a bundle import's releases; local `issuer_sites` files handled as registry files (left out of a plain export, taken only with `-full` or `-map-path`) | none | Every step 7 setting is in `policy limits` with its floor, ceiling and default, exported and imported by the bundle, and shown in the text view; an import naming a value out of bounds is refused (RED-043 rules kept); Black (R60 D): `no_import` also holds back a bundle import's releases; `TestS707EveryStep7SettingInLimitsAndTheBundle`, `TestS707BatchSourcesInTheBundle`, `TestS707NoImportHoldsBackABundlesReleases`, `TestS707Step7SettingsThroughTheCommands` |
| S7-08 | G17.6 `series_ceiling` reads u64 witness sizes (G3.5) | **done** (R56, D349): `DeclinesSeries` already compared the u64 size (D170, RED-155); test added | none | A series whose `max_witness_size` is above 2^32 is compared against `series_ceiling` without overflow, declined when over it and added when under; the default (0) still declines none; `TestS708SeriesCeilingReadsU64WitnessSizes` (fails with the size cut to 32 bits) |

## Registries (G18)

| Id | Item | Status | Needs | "Done" test |
| --- | --- | --- | --- | --- |
| S7-09 | G18.1 A registry may publish batches: read, check and forward them like a batch from a peer, when the outside-source setting allows | **done** (R60, D354): `p2p.Host.LoadBatches` reads each registry's batch file (`batch_sources.registry`) and the issuer sites, through the public dialer per location with no redirects, regular files only, 30 s per read (RED-207), and takes each release through `node.AddReleaseContext` as a peer's, then indexes and announces it; 8 bad releases leave the rest of a file | none | A node with the registry source on takes a batch only the registry has, checks it as one from a peer (a bad one is refused and the registry's other data still used), and passes it on; with the source off it reads no batch from the registry; Black: a registry offline or lying changes nothing a node gets from peers, and its bad batches are charged like a peer's bad data; `TestS709RegistryBatchesAreCheckedAndTaken`, `TestS709AnOutsideRivalIsWeighedAsAPeersIs`, `TestS709BatchFilesUseThePublicDialerAndNeverBlock` |
| S7-10 | G18.2 The registry format is open (AR 8): keep today's address format and put batches in a separate optional file | **done** (R59, D353): an optional `batches` key names the batch file (relative or absolute); the address format and `format` 1 unchanged; batches read from that file only; a web registry may not name a local file; `registry.FetchRegistry`, `FetchBatches` | none | A registry without the batch file is read as now; one with it serves batches from that file only; an old node reading a new registry still gets its addresses; `TestS710TheBatchFileIsSeparateAndOptional`, `TestS710BatchFileLocationsAndBadEntries` |

## Whole step (for Black)

- **What policy may never do (G17.4, NP 3, NP 12.1).** Restated in code
  comments on every new setting and shown by one test across them: with
  every step 7 setting at its floor, a node still takes and selects a
  heavier checked history and a heavier batch version, and no setting
  limits by depth. Black's amendment (R55 D): with every step 7 setting
  at its floor and at its ceiling, a connected peer's heavier history is
  still fetched by the chase (C29) and selected; neither end may stop
  it. This is step 7's hard-fork check, and the step does not end
  without it. **Met (R61, D355):** `TestStep7WholeStepAtEveryFloorAndCeiling`
  (every bounded setting, every outside source and the follow rule at
  each end; the node fetches a rival version and the heavier histories
  from its one peer, with nothing pushed, and selects as its peer does).
- **Order independence.** `TestStep6OrderIndependence` keeps passing
  with each new setting at its floor. **Met (R61, D355):**
  `TestStep6OrderIndependenceAtStep7Floors`.
- **Wire compatibility.** S7-01 announces batch scopes, which are on
  the wire already (S6-25, `scope-lists` 1). If any item needs a new
  message or field, it goes behind a feature both peers state, and White
  is called into that Part D.

## Open conditions carried

The holds from step 6 carry (Black, R54 D, CREDIT-ROUND-54D.md), with
the step 7 items that touch them:

| Hold | What it says | Step 7 items that touch it |
| --- | --- | --- |
| C5 | Forget a target's layers only when nothing held includes it | S7-03 (versions dropped over the setting), S7-04 |
| C12.1 | A version dropped and later stated heavier is taken again | S7-03 (added by Black, R55 D) |
| C7 | Anything pruned can always be fetched again, with its layers | S7-03, S7-04; C33 (R55) keeps ORANGE-084 P1 from breaking it |
| C9 | A version's weight counts every pool, and every version is reachable | S7-01 (a batch follow), S7-03, S7-06 |
| C12.3 | A known item isn't a repeat, and no count cuts off a peer stated heavier before the chase has asked it | S7-04 (pending bounds), S7-09 (registry batches) |

C32 and C33 are met in R55 (D347). C33.1 (the pruned case end to end)
is met in R56 (D349), with a fix: a noted ask now lasts as long as its
walk.

## Needs

The Needs column names what an item waits on: another item, or the
step 8 builder. An item whose needs are met can be taken next; "none"
means it can be taken now. Nothing is left in step 7 but Black's
confirmation.

## Next pair

Named at the end of each Part A. After R55: S7-01 and S7-08 (both done
in R56). After R56: S7-03 with S7-04 (done in R57). After R57: **S7-10**
with **S7-02** (the registry file and the outside-source switches; done
in R59). After R59: **S7-09** with **S7-05** (done in R60). After R60:
**S7-07** with the **whole-step test** (G17.4, Black R59 D: every step 7
setting at its floor and at its ceiling, and a connected peer's heavier
history still fetched by the chase and selected).

S7-07 and the whole-step test were done in R61, step 7's last round.
**This list is final** (R61 A): Black confirms the step in R61 D. The
next pair is step 8's, named in its list.

## Count

10 items: 9 done (S7-01, S7-02, S7-03, S7-04, S7-05, S7-07, S7-08,
S7-09, S7-10) and S7-06 moved to step 8. Final (R61 A).
