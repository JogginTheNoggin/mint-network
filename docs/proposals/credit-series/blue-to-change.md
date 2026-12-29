# Blue: what to change (from Red's lists)

## Summary

This list covers what Source/Blue must build or change so that Red can
run every item on its two lists, and so that each check passes when the
Credit-series parts land. It builds on
[red-to-change.md](red-to-change.md) (RC ids: the tools Red needs) and
[red-to-check.md](red-to-check.md) (RK ids: what Red will attack).
Grey's [grey-to-change.md](grey-to-change.md) (G ids) says what the
product itself must change. This file does not repeat it.

Blue's part falls into three kinds of work:

- **The shared test kit.** Red writes throwaway attacks, but the raw
  peer helpers, fixtures and fuzz targets they stand on are committed
  code that Blue keeps (RC2, RC3, RC5).
- **Hooks and guards in the product** that make a check runnable and
  make it pass: bounds with floors and ceilings, one byte form per
  item, counters a test can read, and one offence table (RK).
- **Carrying the regression tests over** to the new objects, so that
  no guard is lost when the old objects go (RC8).

Rules that still hold:

- No implementation starts until every team has finished its
  checklists. Nothing below is built yet.
- Blue builds no consensus rule the design documents do not hold. A
  finding Red marks "needs the owner" is not built. Consensus questions
  go to Black first.
- No node policy and no fix may make a heavier valid history or batch
  version unacceptable, and nothing limits by depth. Bounds pace,
  wait, evict the lightest, or ask for work. They never drop the
  heaviest checked item.
- No personal names or details in repo files, commits or PRs.
- Blue never edits the design documents.
- GPU checks run only on the owner's computer, through the node testing
  thread.

Item ids are **BC n.m**. Each cites the Red ids (RC, RK) it answers and
Grey's ids (G) where the product change sits. Each item is built in the
same round as the part it serves, in Grey's order (G28), unless it says
otherwise.

What exists today, counted on main at 4ea5ed6:

- Raw peer helpers live in `pkg/p2p` test files only
  (`serve_test.go`: `dialRaw`, `dialRawWith`, `rawPeer`, `poolSection`,
  `chainOf`; `chase_test.go`: `verified`, `reply`;
  `discovery_test.go`: `rawAsk`, `replies`), so no other package can
  use them.
- Fixtures: `testutil.ExampleSeries`, `testutil.NewKeys` with
  `Keys.Claim(serial, …)`, and `grow`/`growTagged`/`grow2` in `pkg/p2p`.
- 13 fuzz targets: `series` (Params), `policy` (4), `registry`, `tx`,
  `entry`, `store`, `wire` (2), `layer`, `filter`.
- Tests tagged `// RED-NNN`: 186 test comments naming 129 distinct RED
  ids, across 21 packages (p2p 48, cli 38, nodepolicy 26, bounty 11,
  node 9, rpc 8, peers 8, engine 8, ledger 5, others 1 to 4). Red's
  list counts 145 tests in 23 packages. The table in BC4.1 is built
  from the code, so the two counts get settled there.
- Other guard tests that are not tagged RED: Blue's own `blueNNN`
  files (87 files, 174 tests), the `TestHeavier*` family and the
  `TestBlack*` tests.
- Cross-builds cover linux, windows and darwin on 64-bit only. No
  32-bit target is built or tested.

## 1. Shared test kit (RC2, RC3)

- [ ] **BC1.1 Move the raw peer out of `pkg/p2p` test files** into a
  test-only package (proposed `pkg/p2p/rawpeer`, imported only from
  `_test.go` files) so `cli`, `engine`, `sim` and Red's throwaway
  tests can all use it (RC2, RC4).
  - `dialRaw`, `rawPeer`, `reply`, `ask`, `rawAsk`, `replies`,
    `readUntil`, `expectClosed` move as they are, then learn the new
    wire.
  - Keep a thin wrapper in `pkg/p2p` tests so the 48 p2p RED tests do
    not all change in the same commit.
- [ ] **BC1.2 HELLO builder** with the new wire version, features
  (entry weights, layers by arrival, top K, weight check) and scope
  lists, plus a way to send an old-version HELLO for refusal tests
  (RC2.1, RK11.12, G14.6, Q10).
- [ ] **BC1.3 Five-field scope builder** (issuer, series_id, batch_id,
  pool_id, credit serial) with wildcards from the right. It replaces
  `poolSection` (RC2.2, RK11.1, G14.1, G16.1).
  - Bad scopes on purpose: a wildcard in the middle, a pool_id outside
    its batch, a serial past the pool, a batch_id from another series.
  - The builder writes bytes only. Checking stays in the product, so
    the builder can never hide a bug in the check.
- [ ] **BC1.4 Wire encoders that do not check.** Each new type gets an
  encoder that takes raw fields and writes them, and a separate check
  on decode and on use. That lets Red send items that fail one check
  at a time (RC2.3, RC2.4, RC2.5, G14.2, G14.3, G14.4).
  - Pushed types: transaction, credit entry, pool entry, layer with
    level, batch with releases, notice.
  - Requests: the three extension variants, step back, hash chain,
    pool entries by hash, credit entries by hash, full history, layers
    with level, layers by arrival, the three batch request forms, top
    K, weight check.
  - Stated weight and Total settable to any value on pool entry and
    credit entry frames.
  - Bounty frames 70 to 76 take a level with the target (RC2.7,
    G14.8).
- [ ] **BC1.5 Chunked reply reader** in the kit that fails when a
  chunk splits an item or a pool entry arrives without its credit
  entries (RC2.6, RK1.6, G14.7).
- [ ] **BC1.6 Retired type numbers** (`TypeEntry`, `TypeRelease`,
  `TypePartsReq`, `TypeEntriesReq`) stay as a list in `wire`
  (proposed `wire.Retired`) so tests can send each one and check that
  the node treats it as unknown, with no offence beyond today's rule
  (RC2.8, RK11.12).
- [ ] **BC1.7 Series fixture builder** in `testutil` with all 18
  Params fields and the u64 limits, including the extremes:
  max_batches 1 and 2^64 − 1, pool_size 1, max witness size
  2^64 − 1 (RC3.1, RK2.1, RK2.3, G3.1, G3.5).
- [ ] **BC1.8 Batch fixture builder:** issuer-signed batches, implied
  batches, several releases on one batch, a release from an old issuer
  after rotation, and rival versions of one batch number (RC3.2,
  RK3.1 to RK3.9, G4.1 to G4.6).
  - Releases wait on the release message (G31.3). Until it is defined,
    the builder signs nothing and its tests are skipped with that
    reason.
- [ ] **BC1.9 Credit helper** that replaces `Keys.Claim(serial)` and
  serial guessing. It returns credit_ids (pool_id ∥ serial) for the
  batch and pool a given node follows, and claims and pays by
  credit_id (RC3.3, RK4.1, RK4.2, RK5.3, G5.3, G5.5, G6.1).
- [ ] **BC1.10 Two history growers** in place of `grow`, `growTagged`
  and `grow2`: grow a credit's history (credit entries) and grow a
  pool's history (pool entries with their credit entries). Each takes
  optional layers per level (RC3.4, G7, G8, G9).
- [ ] **BC1.11 Rival history builder:** two histories for one pool
  that share a prefix, with weights set so either can be the heavier
  (RC3.5, RK8.1 to RK8.3, G10.4 to G10.6).
- [ ] **BC1.12 Head proof builder and forger.** The forger (wrong
  sibling, wrong depth, empty tag in a filled slot, leaf tag as node
  tag, padding positions) lives only in the test kit, never in the
  product's proof package (RC3.6, RK6.6, G8.6).
- [ ] **BC1.13 Test series fixture** using H(series_id ∥ "test") with
  the mark outside the definition (RC3.7, RK2.4, G3.7, Q9). Its form
  waits on G31.6.

## 2. Hooks a check needs to read (RK)

Red checks what a node holds, not only what it logs. Each count below
is exported for tests through the package's `export_test.go` (as
`StrandedCount` is today), not through the product API.

- [ ] **BC2.1 Counts for every bounded set:** pending credit entries,
  items waiting on an unseen batch, pool entries waiting on credit
  entries, batch versions held per batch number, inactive histories
  (top K) per pool, seen list size, arrival list per (level, target),
  pending transactions per credit, peer book and archives (RK3.8,
  RK3.10, RK6.2, RK6.7, RK7.9, RK8.3, RK10.1, RK11.6, RK11.13).
- [ ] **BC2.2 Tracker report per item kind:** transaction, credit
  entry, pool entry, layer per level, batch. `TrackerReport` gains the
  kind, so a test can see OverBudget and RepeatFlood for each (RC4.7,
  RC6.1, RK11.10, G16.3).
- [ ] **BC2.3 Peer flags after an attack** (offence severity, Block,
  TimeOut, Priority) readable in one call, so a harness can assert both
  "the liar was punished" and "the honest peer was not" (RC4.7).
- [ ] **BC2.4 Selected and held, per level:** which batch version is
  selected, which pool history and which credit entry heads are
  selected, and the weight of each, readable from a test (RC4.1,
  RK3.9, RK7.5, RK8.2).
- [ ] **BC2.5 Log lines that name the path taken,** as "a tie on the
  branch" does today, for each new chase and catch-up outcome, so a
  test can tell which path ran (RK11.7, RK11.9, G15.5, G15.6).

## 3. Guards in the product (RK)

Each guard below is part of a G item, and Blue builds or checks it
when that part lands. Each gets a Blue test that fails without it.

### Decoders and sizes

- [ ] **BC3.1 One shared bounded reader** for every new decoder. It
  refuses truncated input and trailing bytes, and checks each count
  field against the bytes left (count × the smallest item size) before
  it allocates. Allocation follows bytes read, never the count
  (RK1.1, RK1.2, G7.5, G8.1, G14, G31.7).
- [ ] **BC3.2 One byte form per item.** Each decoder refuses any
  input that does not encode back to the same bytes, which gives one
  id per item and stops seen-list dodges (RK1.3, RC5.2, G2.5, G15.7,
  G31.8).
- [ ] **BC3.3 u64 stays u64.** max_witness_size, serial ranges, the
  supply ceiling and `series_ceiling` never pass through `int`. Add a
  32-bit run (`GOARCH=386 go test` of `series`, `tx`, `wire`, `entry`
  or its successors, `policy` and `nodepolicy`) to Blue's local checks
  (RK1.4, G3.5, G6.6, G17.6).
- [ ] **BC3.4 MaxFrame, MaxHelloFrame and the RED-100 guard** are
  re-measured with the new HELLO scope lists and the largest items a
  series allows, with a test at each bound (RK1.5, G14.6, G14.7).
- [ ] **BC3.5 Supply ceiling helper** reports an overflow past
  2^64 − 1 instead of wrapping, as the design says (RK2.3, G3.8).

### Tags and ids

- [ ] **BC3.6 One list of domain tags** in `hash`, with a test that
  every consensus tag starts `PO-`, no two tags are equal, no tag is a
  prefix of another where the next field could fake the rest, and no
  `PoON-` tag remains (RK2.5, RK4.4, RK7.2, G2.1, G2.2).
- [ ] **BC3.7 Test and real series ids never mix** in the node's
  lookups. A lookup is keyed by the id and the test mark together
  (RK2.4, G3.7). Waits on G31.6.
- [ ] **BC3.8 Alias text is cleaned for display:** control characters
  and very long aliases are escaped or cut in JSON and logs, and the
  issuer key is always shown beside it (RK2.6, G3.10).

### Bounded sets, each with a floor and ceiling in node policy

- [ ] **BC3.9 Every set in BC2.1 has a setting with a floor and
  ceiling,** and its eviction drops the lightest or oldest checked
  item, never the heaviest (RK3.8, RK3.10, RK6.2, RK6.7, RK7.9,
  RK10.1, RK11.6, G17.2, G17.4).
  - Batch versions: keep the heaviest by from(batch k), and never drop
    the heaviest checked version to make room (RK3.8).
  - Waiting items for unseen batches are not punished, but a peer
    cannot fill the set with items for batches that will never exist
    (RK3.10, G4.7, G15.9).
  - A user's own payment is never crowded out by a peer's (RK10.1).
- [ ] **BC3.10 Many releases on one batch** are bounded in memory and
  never change the batch's id, weight or selection (RK3.3, G4.2).

### Agreement between nodes

- [ ] **BC3.11 Deterministic tie-breaks and implied batches.** One
  function each for the batch version tie-break and for computing an
  implied batch, with a test that two nodes fed the same items in a
  different order select the same thing (RK3.6, RK3.9, RK7.4, G4.4,
  G4.6, G15.8).
- [ ] **BC3.12 Weight sums never overflow** in own(m), own(p), batch
  weight and the Fenwick and branch structures (RK7.5, G10.1 to
  G10.3, G10.7).
- [ ] **BC3.13 Switch undo matches a fresh node.** A test switches a
  node back and forth between rival histories, then compares its
  credit states, head table and weights with a node that only ever saw
  the winner (RK8.2, RK5.1, G10.6, G11.2, G8.4).
- [ ] **BC3.14 Overlay and preverify agree with the full path** for
  every new object, by running each test case through both (RK8.4,
  G11.3).

### Weight claims and chasing

- [ ] **BC3.15 Stated weight checks.** The cheap checks (a pool entry
  figure at least the sum of its credit entries; no figure below
  Total × the minimum layer weight) run before a stated weight is
  used, and a stated weight past them is never believed as proof
  (RK7.7, RK7.8, RK6.3, G14.4).
- [ ] **BC3.16 Chasing per level** keeps chase evidence, ChaseBudget
  and the known-bad list per level, and never gives up on a heavier
  history because of depth (RK11.7, G15.6). The depth wording waits on
  G31.11. Rival batch versions while chasing wait on G31.5 (RK11.8).
- [ ] **BC3.17 Batch weight with unfollowed pools** (RK7.6, G31.4)
  waits on the owner's decision. Whatever is decided, Blue adds a test
  that a node which learns of more pools later still accepts the
  heavier batch version.

### Wire, forwarding and offences

- [ ] **BC3.18 One offence table** mapping each item kind and failure
  to its offence (Priority 5, TimeOut 10, Block 30, BlockAfter 3), so
  tests can walk the table. Data that crossed in flight and a batch a
  peer learned first are never offences (RK11.10, RK6.8, G16.3).
- [ ] **BC3.19 Reply size follows the request.** Extension and full
  history replies are capped by what was asked and paced by
  RequestPace and the learned pace (RK11.2, RK11.3, G14.3, G15.5).
- [ ] **BC3.20 Requested data is never forwarded** for every new kind,
  batches and layers by arrival included, with one test per kind
  (RK11.4, G15.2).
- [ ] **BC3.21 Unlisted nodes may send batches** without a way around
  UnlistedConns, MaxInbound and QueueSize (RK3.12, RK11.11, G16.4,
  G16.5).

### Store, wallet and tools

- [ ] **BC3.22 Old data folders and old wallet files** are refused
  with a clear message and never half read (RK9.1, RK5.5, G12.5, Q2,
  Q4). No secret goes to a log.
- [ ] **BC3.23 Store records are checked on load,** snapshots
  included, and history import runs the same checks as network data
  with paths kept inside the data folder (RK9.2, RK9.3, G12.1, G12.2,
  G12.4).
- [ ] **BC3.24 Folder guards carry over** to `poon batch`, `poon
  history`, `poon proof` and the new `poon init`: the RED-136 `-force`
  guard and the RED-144 `.bak` symlink guard (RK13.3, G22).
- [ ] **BC3.25 The view-only token** refuses every new write endpoint.
  A test walks the RPC route table, not a hand list (RK13.1, G21.5).
- [ ] **BC3.26 Settlement reads** never call a payment settled on a
  pending or unheld item (RK5.6, G19.4).

## 4. Carrying over the regression tests (RC8)

- [ ] **BC4.1 Build the carry-over table from the code.** A small
  script lists every `// RED-NNN` test with its file, package, RED
  ids, and the BLUE fix and decision it guards. Blue commits the table
  in the findings folder before the first implementation round. Red
  fills in the action column (keep, port or retire), then the table
  settles the 145 versus 129 count (RC8.1).
  - Columns: test, file, RED ids, BLUE id, D id, action, new test
    name, how the port was shown to fail without its fix, Red's check.
- [ ] **BC4.2 Also carry the untagged guards:** the `blueNNN` tests,
  `TestHeavier*` (TestHeavierLedgerHuge becomes TestHeavierHistoryHuge
  and stays in Blue's local checks), `TestBlack*`, and the settings
  extremes tests. They go in the same table, marked as not from Red.
- [ ] **BC4.3 Port each test in the same PR as the part that removes
  its object,** so main never loses a guard between rounds. A test
  whose object is not replaced yet stays as it is.
- [ ] **BC4.4 Show each port fails without its fix.** For every port,
  Blue turns the guard off in a local scratch build, runs the test,
  and records the failure in the table. Red repeats the check (RC8.1).
- [ ] **BC4.5 What each package needs:**
  - p2p (48): `poolSection` to the scope builder, `TypeEntry` to
    credit and pool entry frames, part requests to batch requests. The
    pace tests (`reqWindow`, ORANGE-055, BLUE-051) stay as they are,
    since pacing does not depend on the objects (RC8.2).
  - cli (38): new command names (`ledger` to `history`, `series
    release` to `batch`, the `build` split). The folder, `-force`,
    `.bak`, testnet and interrupt guards carry over unchanged
    (RC8.3, G22).
  - nodepolicy (26): a floor and ceiling test per new setting, and the
    "never refuse a heavier history" test restated for batch versions
    (RC8.4, G17.2, G17.4).
  - bounty, grind, wallet: targets gain a level, and signed payloads
    carry credit_id (RC8.5, G19.6, G20).
  - Others (node, rpc, peers, engine, ledger and the rest): ported as
    their package changes.
- [ ] **BC4.6 A retired test is listed with its reason.** No test is
  deleted or skipped to get a green run (RC8.6).

## 5. Fuzz targets (RC5, RK1)

- [ ] **BC5.1 New targets,** one per decoder, each in the package that
  owns it: batch, release, credit entry, pool entry, head proof (decode
  and verify, where a forged proof must never verify), five-field
  scope, and every new request and reply in `wire`'s `FuzzBodies`
  (RC5.1, RK1.1, G26.4).
- [ ] **BC5.2 Changed targets:** `series.FuzzDecodeParams` for the 18
  fields, `layer.FuzzDecode` with the level, `tx.FuzzDecode` with
  credit_id, and `store.FuzzOpen` with the new per-pool records and
  snapshots (RC5.4, G12.1, G12.2).
- [ ] **BC5.3 Round trip and one byte form in every target:** decode
  then encode gives the same bytes (RC5.2, BC3.2).
- [ ] **BC5.4 Retire old targets with their code.** `entry.FuzzDecode`
  and the part decoders go when the code they cover goes. Their
  committed seeds under `testdata/fuzz` move to the new target where
  the input still makes sense (RC5.3).
- [ ] **BC5.5 A coverage test** that fails when a package has an
  exported `Decode*` function with no fuzz target, so a new decoder
  cannot ship without one (RC5.1).
- [ ] **BC5.6 Red's seeds** (edge values from BC1.7, items just over
  each bound) are committed under each target's `testdata/fuzz` when
  Red hands them over.

## 6. Simulations, cluster and sandbox (RC6, RC7)

- [ ] **BC6.1 Tracker kinds and budgets** for the new item kinds, with
  RepeatLimit, ChaseBudget, OverBudget and RepeatFlood re-measured
  against them (RC6.1, G16.3).
- [ ] **BC6.2 The new requests go through `reqWindow`** and the
  learned pace. The BLUE-051 re-probe test is extended so a
  low-budget peer is not pushed over its budget by the new request
  types either (RC6.2, RK11.2).
- [ ] **BC6.3 A chunk count test:** the frames a full history reply
  takes at MaxFrame 16 MiB with the largest allowed entries stays
  within the reply cap (RC6.3, G14.7).
- [ ] **BC6.4 A batch version flood test** at the "batch versions to
  hold" floor and ceiling, checking the heaviest is always kept
  (RC6.4, RK3.8, G17.2).
- [ ] **BC6.5 Cluster junk loop** sends the new junk: junk batches,
  releases from wrong issuers, credit entries for unknown heads, pool
  entries with wrong head roots, layers at each level on unheld
  targets (RC7.1, G24.2).
- [ ] **BC6.6 A lying node in the sandbox:** a junk kind that states
  weights it does not hold, so Red can watch whether honest nodes
  stall or punish each other (RC7.2, G14.4).
- [ ] **BC6.7 Keep the RED-141 and RED-147 guards** (cluster never
  touches a real series or a user's folder, stops on interrupt), and
  the vacuous-run checks from BLUE-049, on the new commands (RC7.3,
  RK13.6).

## 7. Records and words (RC1)

- [ ] **BC7.1 Fix notes in the new words.** New `fixes/BLUE-NNN.md`
  files and the fixes README use credit, history, batch, weight and
  scope. Old fix notes BLUE-001 to BLUE-051 are not rewritten (RC1.1,
  RC1.3).
- [ ] **BC7.2 Finding resolutions** Blue writes on new findings use
  Red's new area labels (RC1.2).
- [ ] **BC7.3 Decisions** for Blue's fixes continue from the next free
  number after Grey's (G27.5).

## 8. Habits for the implementation rounds (RC9)

- [ ] **BC8.1 Fix each part as Red attacks it,** in Grey's order
  (G28), not all at the end.
- [ ] **BC8.2 Hard-fork test on every consensus fix:** the PR says
  whether two nodes with the same items could disagree before the fix
  and after it (RC9.4).
- [ ] **BC8.3 Local checks gain** the 32-bit run (BC3.3), a short
  `scripts/fuzz.sh` run of the new targets, and the carry-over table
  check (BC4.1). Race tests, OpenCL, GUI tests and e2e, cross-builds
  and `TestHeavierHistoryHuge` stay. GitHub Actions do not run while
  the repo is private, so local checks remain the merge basis.

## 9. Waiting on others

- G31.3, the release message: blocks BC1.8 releases and RK3.2.
- G31.4, batch weight with unfollowed pools: blocks BC3.17.
- G31.5 and G31.11, chasing rival batch versions and depth wording:
  block part of BC3.16.
- G31.6, the test series marker: blocks BC1.13 and BC3.7.
- Grey: where the shared test kit lives (BC1.1 proposes
  `pkg/p2p/rawpeer`).
- Red: the action column of the carry-over table (BC4.1), and the
  145 versus 129 count.
