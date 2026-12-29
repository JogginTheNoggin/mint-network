# Red: what to check (security and pen testing)

## Summary

This list covers what Source/Red will attack in each change on Grey's
list ([grey-to-change.md](grey-to-change.md)) once it is built. Each
item says what to try and what a pass looks like. Red files a finding
when a check fails, with suggested fixes, and never builds the fix.

Rules for every check:

- Test only against nodes Red starts itself, on loopback and in
  temporary folders.
- A pass never needs a new consensus rule. Where a check shows a gap
  the design documents do not cover, Red files it as "needs the owner".
- Node policy may never make a heavier valid history or batch version
  unacceptable, and nothing may limit by depth. A check that "passes"
  by refusing a heavier history is a fail.
- A hard fork means two nodes with the same items disagree on validity
  or weight. A node that is slow or missing an item is not a hard fork.

Item ids are **RK n.m**, and each cites Grey's ids (G*n.m*). The tools
these checks need are in [red-to-change.md](red-to-change.md).

## 1. Decoders, sizes and malleability

- [ ] **RK1.1 Every new decoder** (batch, release, credit entry, pool
  entry, layer, head proof, scope, every request and reply) refuses
  truncated, overlong and trailing-byte input without a panic or a large
  allocation (G7.5, G8.1, G14, G26.4).
- [ ] **RK1.2 Count fields** (credit entry hashes in a pool entry,
  releases on a batch, pool_ids in a batch reply, proof siblings) cannot
  claim more items than the frame holds. Allocation follows the bytes
  read, not the count (G31.7).
- [ ] **RK1.3 One item, one byte form.** Two byte strings never decode
  to the same item, so an attacker cannot make two ids for one item or
  dodge the seen list (G31.8, G15.7).
- [ ] **RK1.4 u64 limits read as u64** everywhere: max_witness_size,
  serial ranges, supply ceiling, `series_ceiling`. No int conversion
  truncates on 32-bit builds (G3.5, G6.6, G17.6).
- [ ] **RK1.5 MaxFrame, MaxHelloFrame and RED-100** still hold with the
  new HELLO scope lists and the largest items a series allows (G14.6,
  G14.7).
- [ ] **RK1.6 Chunking** cuts only between whole items. A reply that
  splits an item, or sends a pool entry without its credit entries, is
  handled without a stall or a wrong offence on an honest peer (G14.7).

## 2. Series definition and ids

- [ ] **RK2.1 Validity rules** (G3.4) refuse every bad combination:
  zero pool size, max_batches of zero, min above max, a strength floor
  above its ceiling.
- [ ] **RK2.2 Unknown numbers** make a series unreadable, never invalid,
  and never crash the node or the GUI (G3.9).
- [ ] **RK2.3 Supply ceiling** (max_batches × max_pools_per_batch ×
  pool_size) never overflows silently. A product over 2^64 − 1 is
  handled as the design says (G3.8).
- [ ] **RK2.4 Test series id** H(series_id ∥ "test"): a test series
  cannot be passed off as a real one, or a real one as a test one.
  Check that no real series id can equal another series' test id in
  the node's lookups, and that the mark outside the definition cannot
  be stripped or added by a peer (G3.7, Q9, G31.6).
- [ ] **RK2.5 Tag change PoON- to PO-:** no hash still uses an old tag,
  and no old-tag item is accepted as new (G2, G31.2).
- [ ] **RK2.6 Alias shown beside the issuer** in JSON and the GUI cannot
  be used to pass off one issuer as another (look-alike text, control
  characters, very long aliases) (G3.10).

## 3. Batches, releases and issuers

- [ ] **RK3.1 Release forgery:** a release signed by a key that is not
  the issuer in force is refused. A release from an earlier issuer after
  rotation is refused (G4.2, G4.3).
- [ ] **RK3.2 Release replay:** a release for batch_id A cannot be moved
  to batch_id B, or to the same batch in another series or in the test
  series. This depends on the release message, which is not defined yet
  (G31.3); Red checks it once Grey or the owner defines it.
- [ ] **RK3.3 Many releases on one batch** (G4.2) do not change the
  batch's id, weight or selection, and a flood of valid releases does
  not grow memory without a bound.
- [ ] **RK3.4 Issuer rules:** no rotation without allow_rotation, no
  issuer reused, issuer 0 closes the series and nothing after it is
  accepted (G4.3, G4.5).
- [ ] **RK3.5 Serial ranges:** the continuous serial rules hold, with no
  overflow past 2^64 − 1 and no two batches covering the same serial
  (G4.3, G5.5).
- [ ] **RK3.6 Implied batches:** a peer cannot make a node accept an
  implied batch whose fields do not follow, and a node that computes an
  implied batch agrees with every other node (G4.4, G15.8).
- [ ] **RK3.7 Implied batch with an issuer** is computed but not used
  until a release arrives (G4.4).
- [ ] **RK3.8 Rival batch versions:** a peer floods versions of one
  batch number. The node holds at most "batch versions to hold", keeps
  the heaviest by from(batch k), and never drops the heaviest checked
  version to make room (G4.6, G17.2, G17.4).
- [ ] **RK3.9 Tie between versions** is broken the same way on every
  node, so two nodes with the same versions select the same one (G4.6).
- [ ] **RK3.10 Waiting, not invalid:** items for an unseen batch wait
  and are not punished, but the waiting set has a bound and a peer
  cannot fill it with items for batches that will never exist (G4.7,
  G15.9).
- [ ] **RK3.11 Claim address rules** allow_open and allow_closed are
  checked on every batch, implied or signed (G4.3).
- [ ] **RK3.12 Unlisted nodes may send batches** (PC 4). Check that this
  does not open a flood path around the unlisted connection limits
  (UnlistedConns 8) (G16.4, G16.5).
- [ ] **RK3.13 Registry batches** are checked exactly as network
  batches; a registry cannot slip in an unchecked batch (G18.1).

## 4. Pools and credit_id

- [ ] **RK4.1 credit_id confusion:** a credit_id is pool_id ∥ serial
  (40 bytes). Check that a pool_id from one batch version cannot be
  paired with a serial from another, and that a credit_id is never
  shortened or hashed in one place and joined in another (G5.3).
- [ ] **RK4.2 Serial past the pool:** a credit serial that is outside
  the pool's range is refused at every entry point: tx, credit entry,
  scope, RPC, CLI (G5.4, G5.5).
- [ ] **RK4.3 Pool lookup by serial** (pool = s ÷ P) gives the same
  answer on every node and never divides by zero (G5.5).
- [ ] **RK4.4 pool_root** cannot be made to collide with another pool's
  pool_id or root (domain tags differ) (G5.2).

## 5. Transactions and the wallet

- [ ] **RK5.1 Double spend across rival credit entries:** two credit
  entries for one head spend the same portion differently. The
  double-spend proof still works, and switching undoes cleanly (G6.3,
  G10.6, G11.2).
- [ ] **RK5.2 Witness message** "PO-witness-v1" ∥ tid: a witness from
  the old message, or from another series, is refused (G6.5).
- [ ] **RK5.3 Open and closed claims:** a closed claim cannot pay more
  than one output to the claim address; an open claim cannot claim a
  credit someone already holds (G19.3).
- [ ] **RK5.4 Signed payload carries credit_id** (cold keys and
  `poon sign`): a payload signed for one credit cannot be used on
  another (G19.6).
- [ ] **RK5.5 Key derivation tag change (Q4):** old wallet files are
  refused or converted as the design says, with no key reuse across the
  old and new tags, and no secret written to logs.
- [ ] **RK5.6 Settlement reads** per level do not tell the user a
  payment is settled when only a pending or unheld item supports it
  (G19.4).

## 6. Credit entries and pool entries

- [ ] **RK6.1 Credit entry rules:** wrong previous, wrong pool_id, a tx
  that is not valid on the credit's state, or a credit entry that
  includes a tx twice are each refused (G7.2).
- [ ] **RK6.2 Pending credit entries:** a peer cannot fill the pending
  set (count and age limits at their floor and ceiling). Old entries age
  out. The heaviest pending entry for a head is never the one dropped
  (G7.4, G13.2, G17.2).
- [ ] **RK6.3 Rival credit entries for one head:** the building rule
  (NP 10) is the node's own choice, and a peer cannot steer it with
  stated weights it has not proven (G17.3, G14.4).
- [ ] **RK6.4 Pool entry rules:** credit entry hashes in order, each
  held, one per credit at most, and the head root matches (G8.2).
- [ ] **RK6.5 Head root forgery:** a pool entry whose head root does not
  match its credit entries is refused, and a peer cannot make a node
  store a wrong head table (G8.3, G8.4).
- [ ] **RK6.6 Head proof forgery** (RC3.6): wrong sibling, wrong depth,
  empty tag in a filled slot, leaf tag as a node tag, padding positions.
  Every forged proof fails, and a light verifier cannot be made to
  accept one (G8.6, G22.7).
- [ ] **RK6.7 Pool entry arrival:** a pool entry that arrives before its
  credit entries waits with a bound; its credit entries are fetched
  without a request flood (G15.4).
- [ ] **RK6.8 Previous before next:** a push out of order is held or
  dropped as the design says, and never punishes an honest peer whose
  pushes crossed in flight (G15.3).

## 7. Layers and weight

- [ ] **RK7.1 Layer counted once:** a layer is counted only when its
  target is held at its level. The same layer sent at two levels, or
  twice at one level, never counts twice (G9.1, G9.2).
- [ ] **RK7.2 Level confusion:** a layer hash H("PO-layer" ∥ level ∥
  target ∥ nonce) for level 1 cannot be reused at level 2 (G9.1).
- [ ] **RK7.3 Transaction layers follow the tid** after a switch to a
  rival credit entry that holds the same tid, and are dropped from
  weight when no held entry holds it (G9.3).
- [ ] **RK7.4 Batch layers** on an implied batch are counted the same
  on every node (G9.4).
- [ ] **RK7.5 own(m), own(p) and batch weight** are computed the same
  on every node, with no overflow in the sums (G10.1 to G10.3, G10.7).
- [ ] **RK7.6 Batch weight needs pools a node does not follow** (G31.4).
  A node that cannot see every pool must not select a lighter batch
  version and then refuse the heavier one when it learns more.
- [ ] **RK7.7 Stated entry weights:** a peer that states a weight it
  does not have is caught by the cheap checks (pool entry figure at
  least the sum of its credit entries, no figure below Total × the
  minimum layer weight) and is not believed past them (G14.4).
- [ ] **RK7.8 A lie about stated weight** cannot make a node switch to a
  lighter history, drop a heavier one, or stop chasing a heavier one
  (G10.4, G10.6, G15.6).
- [ ] **RK7.9 Arrival order per (level, target)** cannot be flooded, and
  layers by arrival respect the cap (G9.6, G17.2).
- [ ] **RK7.10 Grinders at each level** (CPU, lanes, GPU) give the same
  layers as the plain grinder for every level. GPU checks run only on
  the owner's computer (G9.5).

## 8. Selection, switching and state

- [ ] **RK8.1 Heavier history always wins** at every level, with no
  depth limit, including a 100,000-entry rival (carry over
  TestHeavierLedgerHuge and TestHeavierLedgerLongBareRun) (G10.4,
  G17.4).
- [ ] **RK8.2 Switch undo:** after a switch, the credit state, head
  table and weights match a node that only ever saw the winning history
  (G10.6, G11.2, G8.4).
- [ ] **RK8.3 Inactive histories (top K):** a peer cannot push the true
  heavier rival out of the top K with many light rivals (G10.5).
- [ ] **RK8.4 Overlay and preverify** paths agree with the full path on
  every new object (G11.3).

## 9. Store, snapshots and import

- [ ] **RK9.1 Old data folders are refused clearly** and never read as
  new data or half converted (G12.5, Q2).
- [ ] **RK9.2 Snapshot and log records:** a corrupt or tampered record
  is caught on load and never trusted as a head table or weight
  (G12.1, G12.2).
- [ ] **RK9.3 History export and import** are fully checked on import,
  like network data. A crafted export cannot plant an unchecked item, a
  wrong weight or a path outside the data folder (G12.4).
- [ ] **RK9.4 Cold and bodies caches** re-read data that is checked
  again or held under a hash, so a changed file on disk is caught
  (G12.3).

## 10. Pending pool and building

- [ ] **RK10.1 Pending transactions per credit** have a bound with a
  floor and ceiling, and a peer cannot crowd out a user's own payment
  (G13.1, G17.2).
- [ ] **RK10.2 Stranded payments** (RED-148) and resend repeats
  (RED-145) carry over: a payment is never swallowed by the first peer
  and never resent without a bound (G13.3).
- [ ] **RK10.3 Building** a credit entry or pool entry never includes an
  item the node has not checked (G13.4, G7.3, G8.5).

## 11. Wire and P2P

- [ ] **RK11.1 Scope matching:** a scope with a bad wildcard, a pool_id
  outside its batch, or a batch_id from another series is refused
  without a panic, and never matches more than it names (G14.1, G16.1,
  G16.2).
- [ ] **RK11.2 Requests for the new kinds** respect RequestPace, the
  learned pace (D133) and the tracker budgets. Carry over RED-149: the
  re-probe never pushes a low-budget peer over its budget (G14.3).
- [ ] **RK11.3 Extension and full history replies** cannot be used to
  make a node send far more than asked (amplification), and a requester
  cannot make a node build large replies for free (G14.3, G15.5).
- [ ] **RK11.4 Requested data is never forwarded** (G15.2), for every
  new kind, including batches and layers by arrival.
- [ ] **RK11.5 Forwarding per kind** (FW 4–8) does not let one pushed
  item cause a storm across a cluster (G15.1).
- [ ] **RK11.6 Seen list** keyed by tid, both entry hashes, layer and
  batch: a variant of an item cannot slip past the seen list, and the
  seen list has a bound (G15.7).
- [ ] **RK11.7 Chasing per level:** chase evidence, ChaseBudget and the
  known-bad list carry over to each level. A peer cannot make a node
  chase forever, and a node never gives up on a heavier history because
  of depth (G15.6, G31.11).
- [ ] **RK11.8 Rival batch versions while chasing** are open (CH 15,
  G31.5). Red checks the built behaviour once it is decided.
- [ ] **RK11.9 Catch-up** from a slow, partial or lying peer moves to
  another peer and never stalls the node (G15.5).
- [ ] **RK11.10 Offences and flags** for each new kind match today's
  rules (Priority 5, TimeOut 10, Block 30, BlockAfter 3, OverBudget and
  RepeatFlood). An honest peer is never blocked for data that crossed
  in flight or for a batch it learned first (G16.3).
- [ ] **RK11.11 Connection limits** (UnlistedConns 8, MaxInbound 24,
  QueueSize 4096) still hold with batch pushes from unlisted nodes
  (G16.4, G16.5).
- [ ] **RK11.12 Old HELLO and retired types** are refused cleanly, with
  no offence beyond today's rule for unknown types (G14.2, G14.6).
- [ ] **RK11.13 Discovery messages** with five-field scopes cannot grow
  the peer book or archives without a bound (G14.9, G16.1).

## 12. Node policy

- [ ] **RK12.1 Every new setting** (G17.2) has a floor and ceiling that
  hold on set, on import and in a bundle. Extreme values at the floor
  and ceiling do not crash the node or refuse a heavier history.
- [ ] **RK12.2 What policy may never do** (G17.4): Red tries each new
  setting at its most hostile value and checks that no heavier checked
  history or batch version is refused.
- [ ] **RK12.3 Follow scopes** at each level: following a credit holds
  its whole pool history and batch chain, and an outside batch source
  that is turned off never hides a heavier version from the network
  (G17.1, G17.2).

## 13. RPC, CLI, GUI and tools

- [ ] **RK13.1 View-only token** rules carry over to every new read and
  write endpoint. No new write is reachable with a view-only token
  (G21.2, G21.3, G21.5).
- [ ] **RK13.2 New RPC inputs** (scopes, credit_ids, levels, proof
  requests) are bounded and refuse bad input without a panic (G21.2).
- [ ] **RK13.3 CLI folder safety** carries over to `poon batch`,
  `poon history`, `poon proof` and the new `poon init`: no writes
  outside the data folder, `-force` keeps its RED-136 guard, `.bak`
  files keep the RED-144 symlink guard (G22).
- [ ] **RK13.4 `poon proof check`** never reports a forged proof as good
  (G22.7).
- [ ] **RK13.5 Bounty offers** with a level cannot be replayed at
  another level or target (G20.2, G14.8).
- [ ] **RK13.6 Simulator and sandbox** never touch the real series or a
  user's folder, and stop on SIGTERM (RED-141, RED-147) (G24.2).
- [ ] **RK13.7 GUI** shows only what the node says, never a figure the
  node did not check (G23). GUI/Red owns the GUI checks; Source/Red
  checks only the node side.

## 14. Built-in series and vectors

- [ ] **RK14.1 Pinned ids** (default series, testnet, quick testnet,
  examples) all change together, and a node never mixes an old pinned
  id with a new one (G25).
- [ ] **RK14.2 Test vectors** for every hash match an independent
  computation by Red from the documents alone (G26.1).
- [ ] **RK14.3 Worked examples** from the documents give the same result
  as the code (G26.5).

## 15. Open points Red will watch

These depend on decisions not yet made. Red does not ask the owner
directly; it checks the built behaviour once each is decided.

- G31.3 the release message (RK3.2).
- G31.4 batch weight with pools a node does not follow (RK7.6).
- G31.5 chasing rival batch versions (RK11.8).
- G31.6 the test series marker (RK2.4).
- G31.11 depth limit wording in chasing (RK11.7).
