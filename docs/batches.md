# Batches: how a series' credits come into being

## Summary

A series' credits come in **batches** of pools (*Credit-series: Series and
Batches*, D235). Batches count from 0 and form one chain: each batch id
names the series and the batch before it. A series with no issuer is
fixed: every batch follows from its definition and exists as soon as the
series does. A series with an issuer can grow: batch 0 may be implied,
and every later batch exists once the issuer's **release** of it is held.
This page explains batches for people running or issuing a series, and
keeps, as records at the end, the two pages it replaces: the variable
supply plan (phases 1 to 3, D163, D166, D168) and the GUI's plan for
variable supply (step 9, S9-17, D482).

## What a batch is

- A batch holds from `min_pools_per_batch` to `max_pools_per_batch` pools
  of `pool_size` credits, and a series has at most `max_batches` batches
  (`none` for no limit). Batch k's pools and credits follow on from batch
  k − 1's, so every credit serial sits in exactly one pool of one batch.
- `batch_id = H("PO-batch" ∥ series_id ∥ fields)`: the batch's serial, the
  previous batch id, its pool count, its pool and credit ranges, the
  issuer that signs the next batch, and its claim address.
  `pool_id = H("PO-pool" ∥ batch_id ∥ k ∥ k·P ∥ (k+1)·P − 1)`. The byte
  forms are in [protocol/encoding.md](protocol/encoding.md).
- A credit is named `credit_id = pool_id ∥ credit_serial_id` (D241), so a
  transaction names the batch's pool that holds it.

## Fixed and growing series

- **Implied batches.** When a batch's fields follow from the definition
  (equal pool limits, open claims only, no rotation), the node works the
  batch out from the chain alone. With no issuer and a finite
  `max_batches`, every batch is implied: the series is **fixed**. The
  built-in default, testnet and quick testnet series are fixed: 32
  batches of 32 pools of 32 credits.
- **Releases.** With an issuer, batch 0 is implied when its fields follow,
  and every later batch needs the issuer's release: the batch with one
  witness by the issuer in force over `"PO-batch" ∥ batch_id`. A release
  is never valid as a transaction witness. Nothing withdraws a batch.
- **Explicit batches.** When the fields do not follow, each release names
  its own pool count, the next issuer (**rotation**, where the series
  allows it) and a claim address (a **closed** batch, whose claims pay the
  whole supply to that address, D238). The node keeps every release in
  order.
- **Waiting, never invalid.** A credit in a batch the node does not hold
  yet waits (`ErrWaiting`), and a release whose previous batch is not held
  waits for it. Missing information is never a hard fork.
- **Rival versions.** An issuer can sign two different releases of the
  same batch. Both are held and passed on, and the node selects the batch
  version with the heaviest history from that batch on (SB 7.3, D257 to
  D266). A rival release is never an offence.

## Tools

- An issuer makes a series with `poon series new` (`-issuer`,
  `-min-pools`, `-max-pools`, `-max-batches`, `-closed`, `-rotation`) and
  signs it with `poon series sign`.
- `poon batch new` builds the next batch, `poon batch sign` signs it as
  the issuer in force, `poon batch check` and `poon batch info` read a
  batch or a release, `poon batch list` lists a series' batches (with the
  versions a running node holds), and `poon batch add` gives a node a
  release.
- `poon series followed` shows, for each followed series, the batches
  that exist, whether it grows, the next batch and the credits and units
  so far. The GUI's Series and batches forms run the same commands
  ([FEATURES](FEATURES.md)).
- `poon series example -batches` prints a worked example with three
  batches, rotation and closed claims (SB 9), and `-releases` its
  releases (D433).

## Record: the variable supply plan, phases 1 to 3 (a record)

This was `docs/variable-supply.md` until step 9 (S9-17, D482), kept as
written apart from its links to the byte form, which now point to the
record folded into encoding.md.

> Superseded by Credit-series batches (D235): a series that grows is one
> with an issuer whose later batches need its release, and parts are
> batches counted from 0 ([modules/series.md](modules/series.md)). Kept
> as written, as the record of phases 1 to 3.

This page says how the node builds variable supply series, phase by phase.
The source documents are *Credit Series: Fixed and Variable Supply* and
*Proof of Ownership* section 16.8 (with the notes in sections 5, 16.3 and
16.4). The owner approved this consensus change for Round 24 onward. It is
built only as those documents specify. Anything else needs his permission.

### What the documents specify

- **Supply type.** A series is fixed, which is today's series, or variable.
- **What a variable series adds.** It adds a part size M and an optional
  largest number of parts. Both are inside the series_id. It must also name
  an issuer.
- **Pool size.** N and M must both be whole multiples of the pool size P.
- **Part 1.** Part 1 is the N credits of the definition. The issuer witness on
  the series releases it.
- **Later parts.** Part k, from 2 on, holds serials N + (k − 2)·M to
  N + (k − 1)·M − 1. Its id is
  `part_id(k) = H("PoON-part" ∥ series_id ∥ k ∥ part_id(k − 1))`, where
  part 1 names the series_id as its previous part.
- **Releases.** The issuer releases part k with the same issuer witness, over
  the part id. The release sits beside the part, outside its id. A release
  proves every part before it. Nothing withdraws a part.
- **Naming a variable credit.** A credit of a variable series is named
  (series, part, serial). The part must be the one whose range holds the
  serial. Claims, transactions and pools work as for a fixed series. The
  tid covers the part.
- **Waiting.** A transaction past the releases a node knows waits. It is
  never invalid. Missing information is not a hard fork.
- **Fixed series.** A fixed series keeps its exact byte form and
  series_id.

### Phases

| Phase | Round | What | State |
| --- | --- | --- | --- |
| 1 | 24 | The definition, parts and releases: params, byte form v2, validation, part ranges and ids, release records and checks, issuer tools (`poon series new -variable`, `sign`, `release`, `parts`), vectors. A node refuses to follow a variable series: it is unreadable at this node, never invalid. | Built (D163) |
| 2 | 25 | Credits and transactions: a credit names its part, the tid covers it, claims and spends on released parts, a node keeps the newest release it knows for each series, and a transaction past it waits instead of failing. Pools past part 1. A node follows variable series. | Built (D166) |
| 3 | 26 | Passing releases on: nodes hand releases to their peers and through the RPC, the GUI shows parts and releases, and Red and Black test the whole path. | Built (D168); the GUI and the Red and Black passes follow in Round 26 |

Fixed series stay exactly as they are in every phase. Each phase adds
regression tests for this: `TestFixedSeriesUnchanged` and
`TestFixedSeriesIDPinned` in `pkg/series`, the frozen v1 vectors
(`TestByteFormV1Frozen`), and the existing history and node tests, which
run on fixed series only.

### Phase 1, as built

- **Params.** `series.Params` gains `SupplyType` (`fixed`, which is left out,
  or `variable`), `PartSize` (M) and `MaxParts` (0 means no limit). For a
  fixed series all three stay zero, and its JSON gains no key.
- **JSON form** (RED-071, D165). A variable series' JSON names its hash
  under `variable_hash` and leaves `hash` out. A node built before D163
  ignores keys it does not know, so with `hash` it would read the JSON as a
  fixed series with the same credits and another id. Without it, that node
  finds hash 0, which names no hash, and says the series is unreadable:
  `poon series info` fails, and a node lists it as not accepted. A fixed
  series' JSON is unchanged. This node also reads D163's first form (with
  `hash`), and refuses any key it does not know (`series.ErrUnknownKey`),
  so a later extension is unreadable here instead of misread. Compare the
  `series_id` that `poon series info` prints with the one you were given: a
  series with another id is not the series.
- **Byte form.** A fixed series is written in format version 1, unchanged.
  A variable series is written in format version 2: version 1's fields,
  then `U8 supply type (1)`, `U64 part size` and `U64 max parts`. This
  follows the stability rule in
  [protocol/encoding.md](protocol/encoding.md#stability): an extension is
  a new format version that a series opts into. A node built before
  phase 1 reads version 2 as unreadable, never as invalid. Version 2
  carrying a fixed supply type is refused, so each series has one byte
  form. The forms are in
  [protocol/encoding.md](protocol/encoding.md#record-format-version-2-a-variable-supply-series-a-record).
- **Validation.** A variable series must:
  - name an issuer;
  - have M ≥ 1;
  - have N and M be whole multiples of P;
  - have a largest number of parts whose serials fit in 64 bits.

  A fixed series may not set M or a largest number of parts.
- **Parts.** These are in `pkg/series/parts.go`:
  - `PartRange`, `PartOf` and `CreditsThrough`;
  - `PartID`, which computes the chain. It keeps a mark every so many
    parts (1,024 at first, doubled whenever there would be more than
    65,536 marks), the newest id and the last answer, so its memory stays
    under 2 MiB however far out a part is, and part k up to the newest
    costs at most one stride of hashes. It works far out in chunks of
    16,384 hashes under its lock, so other calls go on meanwhile. Part k
    costs k hashes once: time, never memory, and never a refusal, since
    refusing a valid release for being far out would make nodes with the
    same release disagree (RED-070, ORANGE-034, D165);
  - `ReleaseMessage`, which is `H("PoON-part-v1" ∥ part_id)`. A release
    witness is checked against this message, the same way the issuer
    witness on the series is checked against `H("PoON-issuer-v1" ∥
    series_id)`. The two tags differ, so a release is never valid as a
    transaction witness or as the series' issuer witness, and neither is
    valid as a release.
- **Releases.** `Release{Series, Part, Previous, Witness}` has a byte form
  (series ∥ part ∥ previous ∥ witness) and a JSON form with the witness in
  hex. `Series.CheckRelease` checks these in order:
  1. part ≥ 2, and within the cap;
  2. the issuer's witness over the release's own part id. This comes first,
     so only the issuer can make a node compute a long chain of ids;
  3. that `Previous` is `part_id(k − 1)`.
- **Not followed yet.** `nodepolicy.Policy.Accepted` refuses a variable
  series with `ErrVariableNotFollowed`, which wraps `series.ErrUnreadable`.
  This is the "unknown means unreadable" rule (PoON 16.7). Until phase 2 the
  node never decides anything about a variable credit.
- **Tools.**
  - `poon series new -variable -part-size M [-max-parts K] -issuer ADDR`.
  - `poon series sign FILE` prints the `issuer_witness` for node.json.
  - `poon series release FILE -part K` signs a release as the issuer, and
    refuses a key that is not the issuer's.
  - `poon series release FILE -check RELEASE` checks one.
  - `poon series parts FILE` lists the parts' serials, pools and ids.
- **Vectors.** `pkg/vectors/testdata/variable.json` holds the document's
  example series (N = 50,000, M = 10,000, S = 1, P = 1,000), its part ids
  and a release of part 2. It sits beside the frozen v1 file.

### Phase 2, as built (D166)

- **Naming a credit.** `series.CreditID` has a `Part`, set for a variable series
  only. A variable transaction's body is `series ∥ U64 part ∥ U64 serial ∥ …`,
  so the tid covers the part. A fixed transaction is unchanged, byte for
  byte. The decoder reads the part when the series id is one of the
  variable series this process has built (`series.IsVariableID`): every
  entry belongs to a pool of a followed series, so the series is known
  before its transactions are read. The form is in
  [protocol/encoding.md](protocol/encoding.md#record-format-version-2-a-variable-supply-series-a-record).
- **One name.** The part must be `PartOf(serial)`. A fixed credit may not name
  a part (`series.ErrWrongPart`).
- **Released parts.** A series counts its released parts. Part 1 is
  released by the issuer witness: a variable series in node.json without
  one is kept and not followed (`nodepolicy.ErrNoPartOne`). `Credits()` and
  `PoolCount()` count released parts only.
- **Waiting.** A credit on a part past the newest release returns
  `series.ErrWaiting`, decided before any hashing. It is never invalid and
  never cached, so the same transaction is taken once the release arrives.
  Pools of unreleased parts are not followed yet, so p2p ignores their
  entries with no penalty. The RPC answers 409 `waiting`.
- **Releases.** A node keeps only the newest release of each series
  (`series[].release` in node.json), which proves every part before it.
  `Series.AddRelease` answers a known part at once, checks a newer one
  (witness first) and moves the count up. The count never goes down.
  Every command that reads a listed series builds it with its kept release
  (`SeriesInfo.Build`, D167), so `follow`, `unfollow` and policy import
  see the same parts as the node. A kept release that does not check is
  left out, never the series. `poon series add-release` checks every
  release, also one of a known part. A node keeps its own record of the
  releases it checked (`releases-checked.json`), so the next process
  checks only the witness, not the chain.
- **Tools.** `poon series add-release RELEASE` (and `POST
  /v1/series/release`) checks a release, saves it and reloads the node
  (since D168, takes it in place).
  `poon series followed` (and `GET /v1/series`) shows `variable{released,
  next_part, credits, units, release}`. `poon series sign` prints a signed
  series file that `poon init -series` and `poon series info` read.
- **Tests.** `TestFixedTxUnchanged` (2,000 random fixed transactions against
  a frozen v1 body), `TestVariableCredits`, `TestVariableSeriesWaitsForRelease`,
  `TestVariableFollowed`, `TestVariableSeriesOnANode`, and a part 2 claim in
  `pkg/vectors/testdata/variable.json`.

### Phase 3, as built (D168)

- **Passing releases on.** A new wire v1 message, `release` (type 14),
  carries a release's byte form in its series' section. A node that does
  not know the type ignores it, so no protocol version changes. A node
  sends a peer the newest release of each variable series it follows
  when they connect, and passes a release it has just taken to its
  connected peers that follow the series.
- **Taking one.** A release of a series the node does not follow, or of a
  part it already knows, is dropped with no hashing (D165's point 4), and
  counted as a repeat. A later one is checked in full, witness first, so
  only the issuer can make a node work out a long chain. It is then kept
  in node.json under the same lock as every other edit of it, and added
  to the series the node runs (`node.AddRelease`). A release that does not
  check is an offence: its validity depends only on the series, so no
  honest node passes one on.
- **Bursts are coalesced** (RED-078, D169). A release from a peer has its
  witness checked at once (one signature). The first of a series is taken
  at once; any that arrive in the next 2 seconds wait, and only the
  highest of them is taken when the window ends, because it proves every
  part before it. A peer that replays releases oldest first therefore costs
  a node one save, relay, reload and reward per window, not one per
  release. A copy of the part the node holds is neither taken nor counted
  as a repeat, since honest links cross.
- **Off the read loop, and stoppable** (RED-082, D171). The full check of
  a release runs in one worker per series, never in the peer's read loop,
  so that peer's later messages (claims, blocks) are still read while a
  far part is worked out. The walk uses the host's context, so stopping
  the node cancels it, and a cancelled check is not counted against the
  peer. A part above 2^20 is logged when its check starts. There is still
  no cap on parts (D165).
- **In place, as a reload would.** The p2p host indexes the new part's
  pools as it does on start (`Host.AddPools`). Where that cannot give what
  a start gives, the node reloads onto the saved node.json instead: a
  series followed by a list of pools (its coverage can change), or one
  followed whole that the release makes large enough to be indexed by the
  pools in use (D154). `poon series add-release` takes the same path and
  replies `in_place`, or `reloading` when it cannot.
- **A series is built before its transactions are read** (Black, Round 25).
  A release names a series the node already built at start; a release of
  any other series is dropped. Nothing about a release changes how a
  transaction is decoded: the variable form follows from the series id,
  registered when the series was built.
- **Tests.** `TestReleasesPassBetweenPeers` (on connect, onward, a list
  follow reloads, a bad release is refused) and
  `TestReleaseInPlaceMatchesReopen` (released parts, followed and listed
  pools, the host's index and coverage, against a node opened on the same
  node.json) in `pkg/p2p`; `TestVariableSeriesOnANode` in `pkg/cli`.

### Phase 1's open questions, answered

These were the implementation questions phase 2 had to settle.


These are implementation questions. The documents settle what is valid, but
not how this code carries it. D166 answers each one.

- **Where the part goes in a transaction's bytes.** A transaction is
  decoded today without knowing its series. A part in the body changes the
  transaction byte form, which needs a format version of its own under the
  stability rule. One choice is to decode with the series known, since
  every entry belongs to one pool of one series. The other is a marker
  that a fixed transaction never has. Grey picks one in Round 25, and
  Black reviews it. Either way, fixed transactions keep their bytes and
  tids.
- **Keeping releases.** A node stores the newest valid release of each
  variable series in its node.json, next to the series and its issuer
  witness. It needs only the newest, because a release proves every part
  before it.
- **Very high part numbers.** Checking a release of part k takes k hashes
  the first time. Only the issuer can make a node do this, because the
  witness is checked first. A node policy may limit how far a node works
  out part ids, as a limit on what it follows. It may never limit what is
  valid. None is built: D165 keeps the memory bounded, so only time is
  spent.

## Record: the GUI plan for variable supply series (a record)

This was `docs/gui-variable-supply-plan.md` (GUI/Grey, Round 24) until
step 9 (S9-17, D482), kept as written. The GUI's current batch forms are
listed in [FEATURES](FEATURES.md).

GUI/Grey, Round 24. This plan covers how the GUI will show variable supply
series, as set out in the owner's "Credit Series: Fixed and Variable Supply"
(Nov 3, 2026). The GUI builds each part only after Source merges the
headless command it runs. Every form runs that command through
`cli.Main`, so the GUI keeps no rule of its own: ranges, part ids and
validity always come from the headless output (D84). Command names below
are placeholders until Source names them; parity.mjs will list any flag
Source adds that no form sends.

### Fixed series stay as they are

A fixed series is shown exactly as it is today. A field or column for
parts appears only when the series is variable, so nothing changes for the
series that exist now.

### Planned views

| Where | What the GUI will show or run | Waits on |
| --- | --- | --- |
| Series and keys: New series | Supply type (fixed or variable). For a variable series, also part size M, an optional max parts, and the issuer, who must sign. The issuer's seed goes in the masked field. The form says that N and M must both be whole multiples of the pool size, and the headless command checks it | The series command's new flags |
| Series and keys: Series info | Supply type, M, max parts, the highest released part, the total supply so far, and a table of parts (part, serials, pools, units). The table is drawn from the headless output | The series info output |
| Series and keys: Release a part | The next part number by default and the issuer's seed in the masked field. A preview shows the part id, serials and pools the headless command prints, then a confirmed Release. Save as file, so the issuer can publish the release | The release command |
| Series and keys: Import a release | A path or a file picked in the browser, sent as `-`. A preview, then Apply, the same way the other imports work | The release import command |
| Node | Follow a variable series as today. If Source adds node policy for how many parts a node follows or stores, it is a settable limit (D159 style), never a validity rule | Source's node policy, if any |
| Explore, Pools and payments, Wallet | A credit named (series, part, serial) wherever a credit is shown or asked for. A part field only where the headless command takes one, otherwise worked out by poon. Claim forms are unchanged apart from that | The credit name in the JSON outputs |
| Explore: pending and tx | A transaction past the highest known release shown as "waiting for a release", never as invalid | The pending and tx output |
| Watch | A "release" event kind, if Source adds one; the kind boxes come from `-kind`'s list (GUI-GREEN-048) | The watch event kind |

### Tests

- views.mjs: make a variable series, release part 2 and check the parts
  table. Claim a credit of part 2. Import a release on a second home.
- parity.mjs already fails on any new flag or subcommand that no form
  covers, and on a new event kind that the boxes lack.
- FEATURES.md gets one GUI row per feature as each one lands.

### Round 27: key algorithms and series limits (Source #176 and after)

Source is adding `-alg` to the commands that take a seed (GREEN-051), plus
per-series size limits, a default reserve series and SLH-DSA-SHA2-128s
(D168; the larger SLH-DSA sets do not fit `MaxSigSize`). Each
of these is built once it reaches main:

| Where | What the GUI will show or run | Waits on |
| --- | --- | --- |
| Sign a series, Release a part, Build a rival claim | A Key algorithm field, with suggestions from the list `poon crypto` prints (the same list Make a key uses). Release a part keeps the algorithm in what it previewed, so Sign signs with the key previewed | `-alg` on `series sign`, `series release`, `claim` |
| Settable limits | Per-series size limits show up as fields in Set limits by themselves, since the fields come from `poon policy limits` (GUI-GREEN-049). If Source puts them on each series instead, they go on a per-series form, with the floors and ceilings the headless output gives | Source's per-series limits |
| Node, Series and keys | The default reserve series, shown as the headless output gives it, with no rule of its own in the GUI | Source's reserve series |
| Make a key | SLH-DSA-SHA2-128s (`slh-dsa-sha2-128s`) appears in the algorithm suggestions by itself, because they come from `poon crypto` | Already covered |
