# Plan: retiring types 11 and 14 from the credit-series path (S6-02)

Status: agreed by Black (R44 D, with two notes, folded in below) and
checked by White (R44 D, W-52, folded in below). Nothing here is built
yet. D328 built the first part: a batch travels as type 84 between
nodes that list `credit-items` 7 or higher.

## The rule this plan keeps (Black, R43 D)

Until a public tag sets a floor, a node must still be able to take every
release and every entry it could take before, by some path. No step below
removes a path before another path carries the same data, and none
changes what is valid (no consensus change, no depth limit).

## What still uses each type

| Type | Sent today | Taken today | Why it is still there |
| --- | --- | --- | --- |
| 14 release | to a peer below `credit-items` 7 | from anyone | builds before R43 list 6 or lower; none was released |
| 19 answer release | to a peer at 3 to 6 | from anyone | as 14 |
| 11 entry | the pool-wide path's entries, to every follower of the pool | from anyone | the pool-wide path (`pkg/engine` pools, with 12 layer, 13 notice and requests 20 to 28) still runs beside the credit path for every series |

## Steps

1. **Done (D328, R43):** 84 in place of 14 and 19 between nodes at 7 or
   higher. Every path that takes 14 or 19 still runs, since 84 is turned
   back into them at dispatch.

2. **14 and 19 (waits on the owner's W-51 answer).**
   - If the first tag sets the `credit-items` floor at its own version:
     in the round before the tag, a node stops sending 14 and 19, and
     refuses a peer below the floor at the hello: it closes the
     connection with a clear reason in its log ("peer below credit-items
     N: upgrade"), and does not mark the address bad or add a flag
     (Black R44 D note 1, White W-52). A peer below the floor is never
     kept and half served, which would look healthy while it got no
     releases. Every peer at the floor or higher takes 84, so every
     release still reaches it. White checks it in that round's Part D,
     and the floor goes into WHITE-001.
   - If the tag keeps pre-tag paths: 14 and 19 stay as they are (sent
     only below 7), and this step is dropped. Taking them stays forever.

3. **11 (and with it 12, 13 and 20 to 28): after the credit path covers
   what the pool-wide path does.** *R53 (D344): this now waits on the
   credit-path builder, not on step 6.* S6-08, S6-09, S6-10 and S6-21 are
   built, so the credit path can carry a pool's history between nodes.
   But nothing in the node makes credit or pool entries yet: `poon
   build`, the bounty market, the wallet and RPC all build and read
   pool-wide entries (`node.Build`, `entry.Entry`, type 11), and
   `credit.Build` and `poolentry.Build` are called only from tests and
   vectors. So every entry a node makes travels only as 11. Stopping 11
   now would remove the one path that carries it, which the rule above
   forbids. Step 3 therefore runs in the round that moves building, the
   wallet and RPC onto credit and pool entries (design step 8, G19 to
   G22; Grey's G28 order), with the test inventory and Black and White
   in that Part D. Until then 11 is sent and taken as now. Retiring 11 alone would cut a path, so
   it goes with the pool-wide path, once the credit path has a
   replacement for each thing that path still does:

   | Pool-wide path | Credit-path replacement | Item |
   | --- | --- | --- |
   | catch-up of a pool's history | tips on connect and chain answers | S6-20, done |
   | extension and step back (20, 21) | extension in 3 forms, step back | S6-08, open |
   | full history, top K, weight check (23, 25) | top K and weight check | S6-09, open |
   | stated entry weights (`entry-weights`) | stated weight and Total on pool and credit entries | S6-10, open |
   | chasing a heavier pool history | chasing per level | S6-21, partly |

   Then, in one round with Black and White in Part D:
   - a test inventory first (BC4.6, RC8.6): each test of the pool-wide
     path is ported to the credit path or listed as retired with its
     reason. No test is skipped or deleted without a row.
   - the node stops sending 11, 12, 13 and 20 to 28 for a credit series,
     and keeps taking them until the floor allows otherwise (step 2's
     rule applies to them too).

4. **The done test (S6-02).** A test-only setting (`p2p.Config`, not a
   node.json setting) makes a node neither send nor take 11 and 14. Two
   such nodes sync a series end to end: releases, pools and layers. A
   third node without the setting, beside them, takes everything as
   before. Two such nodes also adopt a heavier rival history from the
   pool root using the credit path only (as `TestOrange083Adoption`),
   and C18.2 is still met with the setting on (Black R44 D note 2). That
   test is written in step 3's round. It checks Black's rule from the
   other side: nothing the credit path needs comes only by 11 or 14.

## Order

Step 2 is set by the owner's W-51 answer. Step 3 follows S6-08, S6-09,
S6-10 and S6-21 (all built by R53) and the credit-path builder (step 8),
so it lands in step 8 (D344). Black agreed in R53 D (#713): the step 8
item keeps S6-02's done test unchanged, type 11 is sent and taken as
now until then, Black and White are in that Part D, and 14 and 19 wait
on W-51 (D346). Black sees this plan before
any of it is built, and confirms each step's round.
