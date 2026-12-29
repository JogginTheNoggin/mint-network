# Credit-series Round 3, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 3 as it stands for Part D:

- `main` at `47add8c`:
  - #477, with Black's C3 fix (D237): the claim check asks again until
    the work beats or no claim is left;
  - #478, step 3 (D238): the `PO-` tags for addresses, tids and
    witnesses, the closed-claim rule, credit entries, pool entries, the
    head root and leveled layers.
- Blue's PR #481 (BLUE-054, D239, fixing RED-156 and RED-157).
- Orange's PR #480 (ORANGE-059: measurements, midstate grinding in the
  two new entry builders, and proposals not built).

**Result: 13 clear, 0 with conditions, 0 blocked.**

**Two items need the owner's decision. Neither blocks a merge, and
neither is a consensus rule:**

1. **Should the design documents count the head table's cost?** This
   means Pools and Portions section 8 ("Cost to follow it") and the
   sizing sweep of G24.3. The head root addendum makes every node
   compute one hash per credit for a pool's first head root, and hold
   about 64 bytes per credit for each pool it follows. Those documents
   leave this out today. Changing them is a design document change, so
   it is the owner's call. **Black recommends yes,** so that issuers
   choose `pool_size` knowing its cost. No rule changes, and no cap on
   `pool_size` is needed: a node that can't hold a pool declines to
   follow the series, which is a lack of information, never a split.
2. **Should typed address strings carry a label version** (G2.4, Q4,
   RED-157's last suggestion)? An address copied from before D238 can't
   be told from a new one, so paying it would burn the units. This is a
   wallet and display format question, not consensus: inside a
   transaction an address is 32 bytes either way. **Black recommends
   no.** The labels freeze with byte form v1 at the tag, so after it
   there is no later label change for a version to guard against.
   Before the tag only testnet units exist, and Blue's fix already
   refuses old request files.

Everything else is clear:

- **C3 is met.** The claim check now keeps every claim it hasn't
  verified and asks again, heaviest first (16, then twice as many each
  time, up to the entry limit), until the work beats or no claim is
  left. Large claimed entries come in parts. A chase stops early only
  when even every remaining claim, counted as true, could not beat. So
  a history that is heavier only by its claims is reached (Grey's
  `TestHeavierOnlyByClaimsIsReached`,
  `TestHeavierOnlyByLargeClaimsIsReached`).
- **Every new byte form matches the design.** Black rebuilt every
  step 3 vector by hand in Python from Transactions and Entries (TE) 2.2
  and 2.6 to 2.8 and the head root addendum, without the code:
  - the pool root and credit 1's root;
  - the initial head root;
  - each credit entry's tid and hash (C1, C2 and D1);
  - the head roots after P1, P2 and P3;
  - the three pool entry hashes;
  - the head proof of credit 1 after P2;
  - a leveled layer at each of the four levels;
  - the closed claim's tid.

  All of them equal `entries.json`. Black also built the addendum's own
  example, a pool of 6 credits with 2 padding leaves, in Python and in
  Go (on PR #481's leafless table). The initial root, the root after
  one change, and a 3-sibling proof are identical.
- **The rules match TE 4.1, 4.2 and section 3, and the addendum.** Each
  rule is mapped to its code below.
- **Blue's PR #481 adds no rule.** It refuses pools too large to hold
  instead of panicking, holds the table in a third less memory with
  identical roots, and adds `pool_ceiling`, which only declines to
  follow a series.
- **Orange's PR #480 is builder speed only.** The midstate builders
  hash the same bytes, and every hash is still checked in full.
- **Tests.** `go vet` and the full suite pass on both PR branches.
  `go test -race ./pkg/...` passes on PR #481. Black's step 2 id tests
  still pass, so the default, testnet, batch and pool ids are unchanged.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | D237: the C3 fix in `verifyClaims` and `checkWork` | clear (C3 met) | Unverified claims stay in progress and are asked for again, heaviest first, until the work beats or none is left. Large entries go through `fetchPartsOf`, with the whole item hashed to the claim. The only early stop is "the listing is complete and every claim true still would not beat", which can't hide a heavier history. A reply that verifies nothing ends only that peer's chase, and a false entry still shows the listing false. Time slices, pacing and yields only delay, and progress holds at most a page of claims |
| 2 | D238: the `PO-` tags for addresses, tids and witnesses (G2.1) | clear | As written in RT and TE 2.2. Every address and tid changes. The built-in series have no issuer, so their ids don't (Black's step 2 tests pass). No release had the old tags, and the bytes freeze at the tag. The new tags can't collide with each other: where one tag is the start of another (`PO-credit` and `PO-credit-entry`; `PO-pool`, `PO-pool-root` and `PO-pool-entry`), their preimages always have different lengths (49 against at least 99 bytes, and 63, 44 and at least 121) |
| 3 | D238: the closed-claim rule (`tx.ErrClosedClaim`) | clear | TE 2.5 and section 3 check 6: on a closed batch (claim address not zero), a claim has exactly one output, to the claim address, for the whole supply. Its one witness must satisfy the claim address's policy, as for any claim. A batch not held yet gives `ErrWaiting`, not invalid |
| 4 | D238: C2 lifted (`nodepolicy.ErrClosedBatches` removed) | clear | The rule C2 waited for now exists, so nodes can check closed claims and follow such series again |
| 5 | D238: credit roots and credit entries (`pkg/credit`) | clear | The hashes match the vectors. The checks map to TE 4.1 as follows. Pool of the credit: `ErrWrongPool`. One credit: `ErrOtherCredit`. Strictly ascending tids: `ErrOrder`. No dependence inside: `ErrDependent`. No two spends of one portion: `ErrConflict`. The first entry holds exactly one claim: `ErrFirst`. No later claim: `ErrLateClaim`. Strength: `ErrWeak`. Each transaction is checked against the credit's state after previous (`tx.Check`). "The claim and nothing else" is the same as TE's "the claim and nothing that spends it", since no other transaction can be valid there. Whether previous is a valid entry of the credit's history is the caller's head check (row 6) |
| 6 | D238: pool roots, pool entries and the head tree (`pkg/poolentry`) | clear | The hashes match the vectors. The checks map to TE 4.2. Previous: `ErrPrevious`. Each credit entry is of a credit of this pool (`ErrNotInPool`), at most one per credit in ascending serial order (`ErrOrder`), and extends that credit's head (`ErrNotHead`), so a forked or already included entry never fits. The head root after them: `ErrHeadRoot`. Strength: `ErrWeak`. On any error the table is left as it was, and the undo record sets it back on a switch. The leaf, padding and node tags, depth, initial root, the empty pool entry repeating its root, and proofs of exactly d siblings, refused for padding by position, are the addendum's |
| 7 | D238: leveled layers (`layer.Leveled`) | clear | `H("PO-layer" ∥ level ∥ target ∥ nonce)`, 41 bytes, levels 0 to 3 (TE 2.8), and any other level is unreadable. The level is inside the hash, so work never counts at two levels. The node doesn't count them until step 4 |
| 8 | D238: `count` is a u32 in both entry hashes | clear | As Black's G31.7 asked: a byte form, the width of every other list count, written in `encoding.md` |
| 9 | D238: what waits (`credit_id` in transactions, the engine's move to the new entries, hashlock removal, the non-consensus tags) | clear, tracked | Transactions still name their credit by series and serial until step 4 builds batch versions, and then every tid changes again. This is recorded in D238. Like C1, it must land before the tag. Black checks it in step 4 |
| 10 | PR #481: `NewHeads` and `HeadsOf` return `ErrTooLarge` (RED-156) | clear | A pool of 0, more than 2^40, or too large for `int` is refused instead of crashing the node. No valid history can be checked with a pool that size anyway, since its first head root alone needs one hash per credit. The refusal is the same on every node with this build, so it is a lack of means, not a disagreement |
| 11 | PR #481: the head table without stored leaves | clear | Leaves are worked out from heads when needed. Roots and proofs are byte for byte the addendum's: the vectors pass, Blue's `TestBlue054HeadsMatchTheAddendum` compares against a full tree, and Black's 6-credit check matches Python |
| 12 | PR #481: `pool_ceiling` (1,024 to 2^30, default 1,048,576) and request file kind and format (RED-157) | clear | `pool_ceiling` has a floor and a ceiling, like `series_ceiling`. It only declines to follow a series, as unreadable here. It never refuses a heavier history of a series the node follows. Request files are a wallet's own format. The owner question on address strings is item 2 in the summary |
| 13 | PR #480: midstate grinding in `credit.Build` and `poolentry.Build` | clear | The grinder hashes the same tag, prefix and nonce bytes. Builders only propose nonces, and `CheckForm` and `Check` hash every entry in full before it counts. The vectors and tests pass |

## The owner's answers (2026-11-18)

The owner answered both questions after this review was written. These
answers are for Grey to pick up in the next Part A.

1. **The head table's cost in the design documents: Grey decides.** The
   owner left it to Grey whether to count it in Pools and Portions
   section 8 ("Cost to follow it") and in the G24.3 sizing sweep. Black's
   recommendation (yes, with the measured numbers in the notes below)
   stands as advice only. Either way no rule changes.
2. **Typed address strings carry a label version: yes.** The owner's
   reason: better to have it and not need it than need it and not have
   it. This overrides Black's recommendation of no. Notes for whoever
   builds it (with G2.4 and Q4, before step 8):
   - It is a wallet and display format only. Inside a transaction an
     address stays 32 bytes, `H("PO-address" ∥ policy)`, so the version
     never enters a tid, an entry or any hash, and adds no consensus
     rule.
   - A wallet should refuse, with a clear message, an address string
     whose label version it does not know, or one made under an older
     label, rather than pay it. That closes RED-157's last case (`poon
     wallet pay -to` with an address from before D238).
   - The version and its encoding should be written in `encoding.md`
     beside the address, with vectors, so every wallet reads it the
     same way.

## Notes

- **For step 4 (Orange's numbers).** The lane and GPU grinders must be
  ported to leveled layers (G9.5, O1.1 to O1.3), or layer grinding gets
  about 10 times slower. That is speed, not a rule.
- **For step 4 and the chase.** When the node moves to credit and pool
  entries, the claim check's guarantee must carry over to every level
  where entry hashes weigh: a listed hash counts at the floor until
  shown, and no chase ends as not heavier while unchecked claims could
  beat (C3).
- **For the owner's item 1.** If the owner agrees, the numbers to add
  are already measured. Each followed pool holds about 64 bytes per
  credit (Blue). A pool's first head root takes about 1 ms at 1,024
  credits and 65 ms at 65,536 (Orange). All 1,024 pools of the default
  series take about 35 ms in total.
- **ORANGE-058 P2** (keep the entries the claim check fetched) is put
  off to step 6 by Grey. It changes only what a node asks for, so it is
  clear whenever it lands.

## How Black checked

- Read D237 (`pkg/p2p/chase.go`: `checkWork`, `verifyClaims`,
  `fetchPartsOf`) and D238 (`pkg/hash`, `pkg/tx`, `pkg/credit`,
  `pkg/poolentry`, `pkg/layer/level.go`, `pkg/nodepolicy`,
  `encoding.md`) on `main` at `47add8c`. Checked them against TE 2 to 4
  and the head root addendum.
- Rebuilt every value in `pkg/vectors/testdata/entries.json` with an
  independent Python script (`hashlib`, SHA-256, the example series'
  hash): ids, tids, entry hashes, head roots, the proof, the layers and
  the closed claim's tid. All match.
- Built the addendum's 6-credit pool (positions 600 to 605, 2 padding
  leaves) with SHA-512/256, in Python and with PR #481's `NewHeads`.
  The initial root, the root after setting credit 603, and credit 605's
  proof are identical, and a proof for 606 (padding) is refused.
- Read PR #481 (`pkg/poolentry/heads.go`, `pkg/nodepolicy`,
  `pkg/wallet/request.go`, RED-156, RED-157, D239) and PR #480
  (`credit.Build`, `poolentry.Build`, ORANGE-059).
- On each PR branch: `go vet ./...` and `go test -count=1 ./...`.
  `go test -race ./pkg/...` on PR #481. Black's step 2 tests again on
  PR #481.
