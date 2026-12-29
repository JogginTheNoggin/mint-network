# How to claim a credit

## Summary

A credit starts unowned, and its first transaction, the claim, gives the
whole credit to one address. Claim with `poon wallet claim -serial N`, then
build an entry and add a layer so the claim is in the selected history. If
someone else claimed the credit first, you can still compete by building
your claim in a rival history from before theirs and out-weighing it.

Needs: a running node that follows the credit's pool, and a wallet.

## Contents

- [1. Pick an unclaimed credit](#1-pick-an-unclaimed-credit)
- [2. Claim it](#2-claim-it)
- [3. Get the claim into the history](#3-get-the-claim-into-the-history)
- [4. Check you own it](#4-check-you-own-it)
- [Competing with an earlier claim](#competing-with-an-earlier-claim)
- [Claiming with a raw key](#claiming-with-a-raw-key)

## 1. Pick an unclaimed credit

```sh
poon unspent -serial 5
poon pending -serial 5
```

If both are empty, credit 5 has no claim the node knows of. Make sure the
node has caught up with its peers first (`poon status`), or you may
claim a credit someone already holds.

## 2. Claim it

```sh
poon wallet claim -serial 5
```

The wallet makes a claim to a fresh address of its own, sends it to the
node and starts watching credit 5. It prints the claim with its `tid` and
`state: pending`.

## 3. Get the claim into the history

The claim needs an entry and a layer on it. The built-in series asks for
some work on each entry and a layer of at least strength 24, which a
typical CPU finds in a few seconds.

```sh
poon build -serial 5                            # build a credit entry and a pool entry; note the pool entry's "hash"
poon work -serial 5 -target HASH -for 30s       # add a layer to it
```

or let the node keep building and adding weight on each followed pool's
tip:

```sh
poon grind start pending
poon grind start tip
```

On a GPU this is many times faster: see [How to grind](5-how-to-grind.md).

## 4. Check you own it

```sh
poon wallet balance
poon tx TID
```

The balance shows the whole credit's units once the claim is selected.
Like any payment, a claim is only as safe as the weight on top of it
(`from` in `poon tx`), so keep adding work if the credit matters to you.

## Competing with an earlier claim

Which claim of a credit counts is decided by history weight, like a double
spend. Your node refuses a second claim of a credit its selected history
already gives away, so to compete you build your claim in a rival history
that starts before that claim, and add more weight to it than the other
history has after the split:

```sh
poon claim -seed-file my.seed -serial 5 -parent before-claim -work auto
# builds your claim in that rival history; prints it and the command that adds weight
poon work -pool 1 -level pool-entry -target POOL_ENTRY -tries 1000000   # as next says; or poon grind start POOL_ENTRY -level pool-entry -pool-id POOL_ID -for 2h
poon unspent -serial 5                          # yours once your history is heavier
```

`-parent` names the pool entry to build on: `before-claim` (just
before the selected claim), `root` (the pool's very start) or a pool
entry hash. Everything that was built on the other claim and depends on it
is not in your history. Every node that sees both histories selects the
heavier one.

The rival claim is built on the credit path, like everything else your
node builds: a credit entry holding your claim, and a pool entry naming
it. Your node sends both to its peers, which pass them on, and a node
that connects later asks for them once your history is the heavier
(S9-28).

## Claiming with a raw key

`poon claim -seed-file key.hex -serial 5` claims for a single key made by
`poon keygen`, without a wallet. To claim with a key kept on another
machine, see [cold keys](3-how-to-use-cold-keys.md#claiming-a-credit-with-a-cold-key).
