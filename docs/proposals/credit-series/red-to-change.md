# Red: what to change (tests and tools)

## Summary

This list covers what Source/Red must change in its own tests, tools and
habits before the Credit-series implementation rounds begin. Red attacks
each part as it lands, so its harnesses must speak the new objects
(batches, credit entries, pool entries, head proofs, layers at four
levels, the five-field scope) from the first round.

The companion list, [red-to-check.md](red-to-check.md), says what Red
will attack. This file says what Red needs in order to attack it.

Rules that still hold:

- Red never implements fixes. Everything below is test code, throwaway
  harnesses or finding templates.
- Red tests only against nodes it starts itself, on loopback and in
  temporary folders.
- GPU work runs only on the owner's computer, through the node testing
  thread.
- Item ids are **RC n.m**. Each cites Grey's ids (G*n.m*) where it
  builds on one. Blue builds its list from this file and
  red-to-check.md.

Today Red's tools are:

- Throwaway tests under `pkg/p2p`, `pkg/cli`, `pkg/engine` and others,
  kept in Red's scratch space between rounds.
- 145 RED regression tests that Blue committed, spread over 23 packages
  (most in `p2p` 46, `cli` 45, `nodepolicy` 20, `rpc` 11, `bounty` 11).
- The fuzz targets run by `scripts/fuzz.sh`.
- The `poon sim cluster` junk loop, and `reqWindow` and tracker
  simulations.

## 1. Words and templates

- [ ] **RC1.1 Finding template and README columns** use the new terms:
  credit (not mint), history (not ledger), batch (not part), weight (the
  old layer "credit"), scope (five fields), PO- tags (not PoON-) (G1,
  G2).
- [ ] **RC1.2 Area labels** for the findings table gain `batch`,
  `credit entry`, `pool entry`, `head proof` and `layer level`. Old
  labels stay on old findings.
- [ ] **RC1.3 Old findings are not rewritten.** RED-001 to RED-149 keep
  their old words. A new finding that reopens an old one cites it by
  number and says what changed.
- [ ] **RC1.4 A short "terms map" note** at the top of the findings
  README, so a reader of an old finding can map ledger to history and
  mint to credit.

## 2. Raw peer helpers (`pkg/p2p` test helpers)

Red's attacks talk to a real node over a raw socket. These helpers must
learn the new wire before the first wire round lands (G14).

- [ ] **RC2.1 `dialRaw` and `rawPeer`** send a HELLO with the new wire
  version, the new features (entry weights, layers by arrival, top K,
  weight check) and scope lists (G14.6, Q10).
  - Keep a way to send an old-version HELLO, to test refusal.
- [ ] **RC2.2 Five-field scope builder** (issuer, series_id, batch_id,
  pool_id, credit serial) with wildcards from the right, replacing the
  four-field `poolSection` (G14.1, G16.1).
  - It must also build bad scopes on purpose: a wildcard in the middle,
    a pool_id that does not belong to the batch_id, a serial past the
    pool, a batch_id from another series.
- [ ] **RC2.3 Frame builders for every pushed type:** transaction,
  credit entry, pool entry, layer with level, batch with releases,
  notice (G14.2).
  - Each builder takes raw fields, so Red can send items that fail one
    check at a time.
- [ ] **RC2.4 Frame builders for every request:** the three extension
  variants, step back, hash chain, pool entries by hash, credit entries
  by hash, full history, layers with level, layers by arrival, the three
  batch request forms, top K, weight check (G14.3).
- [ ] **RC2.5 Stated weight and Total fields** on pool entry and credit
  entry frames, settable to any value, including lies (G14.4).
- [ ] **RC2.6 Chunked reply reader** that checks chunks cut only between
  whole items and that a pool entry is followed by its credit entries
  (G14.7).
- [ ] **RC2.7 Bounty frames (70–76)** take a level with the target
  (G14.8).
- [ ] **RC2.8 Retired types** (`TypeEntry`, `TypeRelease`,
  `TypePartsReq`, `TypeEntriesReq`) stay in the helpers as raw numbers,
  so Red can check that a new node refuses them as unknown without an
  offence beyond today's rule (G14.2, G14.3).

## 3. Test fixtures (series, batches, pools, keys)

- [ ] **RC3.1 Series fixture builder** with all 18 Params fields and the
  u64 limits, including the extreme values: max_batches = 1 and
  2^64 − 1, pool_size = 1, max witness size = 2^64 − 1 (G3.1, G3.5).
- [ ] **RC3.2 Batch fixture builder:** issuer-signed batches, implied
  batches, several releases on one batch, a batch with a release from an
  old issuer, rival versions of one batch number (G4.1 to G4.6).
- [ ] **RC3.3 Replace `exKeys.Claim` and pool serial guesses** with a
  helper that returns credit_ids (pool_id ∥ serial) for the batch and
  pool the node follows. Red lost time in Round 46 picking serials in a
  pool the node did not follow (G5.3, G5.5).
- [ ] **RC3.4 `grow` becomes two helpers:** grow a credit's history
  (credit entries) and grow a pool's history (pool entries with credit
  entries), each with optional layers at each level (G7, G8, G9).
- [ ] **RC3.5 Rival history builder:** two histories for one pool that
  share a prefix, with the weights set so either can be heavier. Used
  for switching, chasing and "heavier history refused" tests (G10.4 to
  G10.6).
- [ ] **RC3.6 Head proof builder and forger:** a correct proof, plus
  forged ones (wrong sibling, wrong depth, empty tag in a filled slot,
  leaf tag used as node tag) (G8.3, G8.6).
- [ ] **RC3.7 Test series fixture** using H(series_id ∥ "test") with the
  mark outside the definition (G3.7, Q9).

## 4. Throwaway attack harnesses, per level

Red keeps one harness per level so each round's attacks start from a
working base rather than from scratch.

- [ ] **RC4.1 Batch harness:** push batches, releases and rival versions
  at a node; read back which version it selects and holds (G4, G10.3,
  G15.8).
- [ ] **RC4.2 Credit entry harness:** push credit entries for a head,
  including pending ones, rivals for one head, and entries for a batch
  the node has not seen (G7, G13.2, G4.7).
- [ ] **RC4.3 Pool entry harness:** push pool entries with and without
  their credit entries, out of order, and with a head root that does not
  match (G8, G15.3, G15.4).
- [ ] **RC4.4 Layer harness:** push layers at all four levels, on held
  and unheld targets, and on a tid before and after a switch (G9.2,
  G9.3, G9.6).
- [ ] **RC4.5 Transaction harness:** pay and claim with credit_ids,
  including double spends across rival credit entries (G6, G19.2,
  G19.3).
- [ ] **RC4.6 Catch-up harness:** a raw peer that serves a long history
  slowly, partly, or with lies, to test catch-up and chasing per level
  (G15.5, G15.6).
- [ ] **RC4.7 Each harness checks peer flags** after an attack (offence
  severity, Block, TimeOut, Priority) so that "the node did not punish
  an honest peer" and "the node punished a liar" are both visible.

## 5. Fuzz targets

`scripts/fuzz.sh` runs the targets Blue and Grey keep. Red adds seeds
and checks the coverage list, and asks Blue for any missing target
(G26.4).

- [ ] **RC5.1 Seed corpora** for every new decoder: batch, release,
  credit entry, pool entry, layer with level, head proof, five-field
  scope, every new request and reply.
  - Seeds include the edge values from RC3.1 and items just over each
    size bound.
- [ ] **RC5.2 Round-trip property** for each decoder: decode then encode
  gives the same bytes, and two different byte strings never decode to
  the same item (malleability) (G26.3).
- [ ] **RC5.3 Retire or rename** the old targets (`pkg/entry`
  `TypeEntry`, part decoders) once the code they cover is gone, so
  `fuzz.sh` does not report a pass on dead code.
- [ ] **RC5.4 Store record fuzzing** for the new per-pool log records
  and snapshots (G12.1, G12.2).

## 6. Pace, tracking and flood simulations

- [ ] **RC6.1 Tracker simulation** with the new item kinds: transaction,
  credit entry, pool entry, layer per level, batch (G16.3).
  - Re-measure RepeatLimit (600 a minute), ChaseBudget (30 per 10
    minutes) and the OverBudget and RepeatFlood flags against the new
    kinds.
- [ ] **RC6.2 `reqWindow` simulation** for the new requests, with the
  learned pace (D133) and RequestPace (480 a minute). Carry over the
  RED-149 test: the re-probe must not push a low-budget peer over its
  budget (G14.3).
- [ ] **RC6.3 Chunk count simulation:** how many frames a full history
  reply takes at MaxFrame 16 MiB with the largest allowed credit entries
  and pool entries (G14.7).
- [ ] **RC6.4 Batch version flood simulation:** how many rival versions
  a peer can make a node hold under "batch versions to hold" at its
  floor and ceiling (G17.2).

## 7. Cluster and sandbox junk

- [ ] **RC7.1 `poon sim cluster` junk loop** sends the new types: junk
  batches, releases from wrong issuers, credit entries for unknown
  heads, pool entries with wrong head roots, layers at each level on
  unheld targets (G24.2).
- [ ] **RC7.2 Sandbox runs** with a Red node that lies about stated
  weights, to watch whether honest nodes stall or punish each other
  (G24.2, G14.4).
- [ ] **RC7.3 Keep the RED-141 and RED-147 checks:** the cluster must
  never touch the real series or a user's folder, and must stop on
  SIGTERM.

## 8. Carrying over the 145 RED regression tests

The design replaces the objects many of these tests build. Each one
either moves to the new objects or is retired with a reason.

- [ ] **RC8.1 A carry-over table** in the findings folder listing each
  RED regression test, the package it is in, and one of: keep as is,
  port to the new objects, or retire (the attack no longer exists).
  Blue does the porting; Red fills the table and checks each port still
  fails without its fix (G26).
- [ ] **RC8.2 p2p tests (46):** every test that builds a `poolSection`,
  a `TypeEntry` or a part request needs a new frame. The attack each one
  guards (floods, stranded resend, known-bad list, chase evidence,
  unlisted slots) still exists.
- [ ] **RC8.3 cli tests (45):** command names change (`ledger` to
  `history`, `series release` to `batch`, `build` split). The guarded
  behaviour (folder safety, `-force`, `.bak` symlinks, testnet
  redirects, Ctrl-C) still exists (G22).
- [ ] **RC8.4 nodepolicy tests (20):** the new settings each need a
  floor and ceiling test, and the "never refuse a heavier history" test
  is restated for batch versions (G17.2, G17.4).
- [ ] **RC8.5 bounty, grind and wallet tests:** targets gain a level;
  signed payloads carry credit_id (G19.6, G20).
- [ ] **RC8.6 A test retired is listed with its reason** in the table.
  No test is deleted to get a green run.

## 9. Habits for the implementation rounds

- [ ] **RC9.1 Attack each part as it lands,** in Grey's order (G28), not
  only at the end. A finding against an early part is cheaper to fix.
- [ ] **RC9.2 Check consensus findings against the design documents**
  before filing. A finding that asks for a rule the documents do not
  hold is marked "needs the owner" and never framed as a fix to build.
- [ ] **RC9.3 Mark each finding "tested" or "read only".** A finding Red
  could not run says so.
- [ ] **RC9.4 Hard-fork test:** for every consensus finding, say whether
  two nodes with the same items would disagree. Slowness or a missing
  item is not a hard fork.
