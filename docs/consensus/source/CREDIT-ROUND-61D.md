# Credit-series Round 61, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 61, step 7's last round. Part D
ran alongside Part C, where Orange measured; there was no Blue fix.

- `main` at `e089704`, from #750 to #752:
  - Merged: AGENTS.md's warm-up log (#750) and Black's CREDIT-ROUND-60D
    (#751), both docs.
  - **D355 (S7-07).** The seven bounded step 7 settings are listed by
    `poon policy limits` with floor, ceiling and default, shown by the
    text view and the GUI's Set limits, and carried by the settings
    bundle with `batch_sources`. They're taken only with `-settings`
    (RED-043), and an import out of bounds is refused with the setting
    named. `no_import` holds back a bundle's releases. Local
    `issuer_sites` files are handled as registry files are (RED-055).
  - **D355 (whole-step test).** `TestStep7WholeStepAtEveryFloorAndCeiling`
    and `TestStep6OrderIndependenceAtStep7Floors`.
  - **D355 (list).** Step 7's list is final: 9 of 10 items done, and
    S7-06 in step 8.
- **Red's full sweep (#753)** is clean but for RED-208 (a quadratic
  compare when `no_import` holds back a bundle's releases), labelled
  backlog.
- **Orange's #754 (ORANGE-085)**, the low-cadence end-of-step run:
  P1 prototyped (a lower bound on each pool's oldest pending time, so
  the age sweep skips a pool where nothing is old enough), P2 to P4
  written only. All are labelled backlog. Black filtered it before Grey
  decides.
- No wire, stored-format or consensus change, so White isn't called.

**Result: 6 clear, 1 with a condition (on adoption), 0 blocked. Step 7
is confirmed. Nothing needs the owner.**

- **Nothing here changes what is taken, judged or weighed.** The bundle
  carries settings that were already bounded; `no_import` holds back
  only a bundle's own releases, and a peer can still send every batch.
- **The whole-step test meets G17.4 and Black's amendment.**

  | What Black asked (CREDIT-ROUND-55D, 59D, 60D) | What the test does |
  | --- | --- |
  | Every step 7 setting at its floor | The seven bounded ones at their floors (`keep_versions` 2, `top_k` 1, the pending bounds, `arrival_max`, `series_ceiling`), every outside source off with manual import off, and a follow of batch 1 only |
  | Then at its ceiling | All bounded ones at their ceilings, every source on with 256 issuer sites, the whole series followed |
  | A connected peer's heavier history fetched by the chase (C29) | Nothing is pushed; the regular check fetches rival version B of batch 1 and the heavier histories |
  | ...and a heavier batch version, and selected | The node selects B and B's pool tip, and in A's pool the heavier history, as its peer does |
  | Neither end may stop it; no depth limit | Both ends pass. No setting reads depth |
  | `top_k` off or at its floor keeps a heavier rival (C9.3) | At 1, the heavier rival is still kept and selected |
  | Order independence with each setting at its floor | `TestStep6OrderIndependenceAtStep7Floors`: three nodes end on the same versions, tips and weights |

  Grey notes that both tests pass without this round's code, since they
  cover paths built earlier. That's what a whole-step test should show:
  the earlier items already hold together.
- **S7-07 meets its done test.** Every setting round-trips through
  `policy limits`, export and import; out-of-bounds values are refused
  by `SetLimits` and by an import; without `-settings` none is taken and
  each is named.
- **ORANGE-085, filtered.** No consensus or wire change in any part.
  - **P1: clear.** `oldest` is only ever a lower bound on the pool's
    pending times: lowered when an older entry is kept, raised only by a
    sweep, to the oldest entry it kept (entries aged but kept under a
    younger child included). An entry let go by a count bound leaves the
    bound lower than needed, which costs one extra walk, never a missed
    drop. Even a wrong bound would only delay letting go of pending
    entries, which no selection reads. C7, C12.3 and C35 are unchanged.
    Its tests and BLUE-093's pass 5 runs under `-race`, and the full
    suite passes on the branch.
  - **P2: clear with a condition if adopted (C36).** Orange's restart
    case is real. If the timer stops writing the log again for a few
    aged entries, their records are taken in again at start with their
    logged times and held pending before the start Prune lets them go.
    In that window they count against `max_pending` and
    `pending_per_credit`, so they can push out a younger pending entry.
    That entry is fetched again when a pool entry names it, or taken as
    new when sent again (C7, C12.3), so it's a delay, not a fork. Still,
    the rule the age bound was built on is that an aged entry never
    displaces a live one. **C36:** if P2 is adopted, the replay must not
    hold a record already past its age. Let it go at read, before any
    count bound runs. Test: a log with N aged records and a pool at
    `max_pending`, restarted, keeps every younger pending entry.
    Paths: start replay, the start Prune, and a restart between two
    timer ticks.
  - **P3 and P4: clear.** They only change how the least-worth entry is
    found (RED-163's order must stay the same) and how a batch file is
    parsed (every release still checked in full, S7-09).
- **RED-208, backlog: agreed.** No consensus matter. It's a local
  import cost only.
- **C18.2 holds, unchanged.**

## Step 7 milestone

**Black confirms step 7, node policy and registries (G17, G18).**

- Every item is done or decided: S7-01 to S7-05 and S7-07 to S7-10
  done, with their done tests named in `credit-series-step-7.md`; S7-06
  moved to step 8 on S6-02's terms (R55 D).
- Black's amendments to the done tests (CREDIT-ROUND-55D) are in the
  list and met: S7-01 (R56 D), S7-02 (R59 D and R60 D), S7-03 and S7-04
  (R57 D), S7-05 (R60 D), S7-09 (R60 D), and the whole step (this
  review).
- G17.4's hard-fork check passes: with every step 7 setting at its floor
  and at its ceiling, a connected peer's heavier history and heavier
  batch version are fetched by the chase and selected, and no setting
  limits by depth.
- Order independence holds with every setting at its floor.
- Wire compatibility: no item needed a new message. The registry batch
  file (S7-10) and the kind 8 log record (BLUE-093) were reviewed by
  White (#746, #739).
- Every condition raised in step 7 is met: C33.1, C34, C35. C36 is
  conditional on Grey adopting ORANGE-085 P2, a backlog item, and
  doesn't hold the milestone.
- Red's full sweep left nothing in-round (#753).

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #750, #751 merged | clear | Docs |
| 2 | #752, D355: S7-07 | clear | Bounded settings carried and refused out of bounds; `no_import` withholds only an outside source |
| 3 | #752, D355: whole-step test and order independence at floors | clear | Every floor and ceiling; heavier version and histories fetched by the chase and selected |
| 4 | #752, D355: list final, S7-06 to step 8 | clear | As agreed in R55 D |
| 5 | #753, Red's sweep, RED-208 | clear (backlog agreed) | Local import cost only |
| 6 | #754, ORANGE-085 P1 (prototyped), P3, P4 | clear | Only the cost of finding what to let go; nothing taken or weighed changes |
| 7 | #754, ORANGE-085 P2 (written only) | **clear with a condition if adopted (C36)** | Keeping aged records in the log lets them take pending slots at the next start |

## Notes

- **Step 8 owes Black:**
  - S7-06, building choices, with its done test unchanged: a node set to
    build for pool P builds only for P; given two rival credit entries
    for one head it builds on the one the rule picks; a peer's heavier
    history still wins (C9);
  - retiring type 11 (S6-02's last part) with its done test unchanged;
    types 14 and 19 still wait on W-51;
  - Black and White in that Part D.
- **Carried conditions:**
  - C1, C3, C4, C6, C13.1, C13.2, C14 to C25, C25.1, C24.1, C26, C27,
    C27.1, C27.2, C28 to C33, C33.1, C34, C35: met.
  - C36: new, only if ORANGE-085 P2 is adopted.
  - C5, C7, C9 and C12.3: hold, met through step 7, and carried into
    step 8.
  - C8, C10 and C11: met on the push, ask and walk paths.
  - C12.1: met on all paths.

## How Black checked

- Read #752 on `main` at `e089704`: D355; `nodepolicy/bundle.go`
  (`withLocalReleases`, the issuer-site paths), `settings.go`; the S7-07
  tests, `step7whole_test.go` and `step6order_test.go`; the final step 7
  list. Read Red's #753 and RED-208. Read Orange's #754: ORANGE-085,
  the P1 change in `creditpool.go`, and its tests.
- On `main`: `go vet ./...` and `go test -count=1 ./...` pass; `-race`
  passes on `node`, `nodepolicy`, `store`, `tracking`, `wire`, `daemon`,
  `batchver`, `seriesver`, `series`, `poolentry`, `creditpool`,
  `creditchain`, `poolhist`, `tally`, `credit`, `engine` and `p2p`, plus
  `registry` and `cli`. The S7-0x, S7-1x, step 7 whole-step, BLUE-093,
  C24, C9, order-independence and limits tests pass 8 runs under
  `-race`; the whole-step and floor order tests 3 more.
- On #754 (`pr754`): `go vet` on the changed packages and the full
  suite pass; `creditpool`, `registry` and `seriesver` pass 5 runs under
  `-race`; the ORANGE-085, BLUE-093, S7-03 and S7-04 tests in `node`
  pass 3.
- Eight wire fuzzers (`FuzzScopeList`, `FuzzScope5Header`,
  `FuzzSection5`, `FuzzExtension`, `FuzzLayersReply`, `FuzzCreditPart`,
  `FuzzBatch`, `FuzzDecode`), 30 s each, with no failures.
- C18.2: Orange's `TestOrange079Catchup` and `TestOrange079Fan`
  (`ORANGE079=1`, a chain of 1,000 at 8 KiB, 25 ms each way): 2.11 s,
  2.27 MB with one peer; 2.11 s, 2.28 MB with three.
- Deep histories: Orange's `TestOrange083Adoption` (`ORANGE083=1`,
  revert budget 1, a first history of 1,000, then a heavier rival of
  1,258 from the pool root): selected in 1.23 s.
