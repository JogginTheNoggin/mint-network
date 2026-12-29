# Concepts

## Summary

The ideas behind the network, in plain words, for people who use it. You
only need this page to make sense of what `poon` and `poon-gui` show you:
credits, pools, histories, entries, layers, weight and settling. Both guides,
[headless](headless/index.md) and [GUI](gui/index.md), link here. For the
exact terms used in the code, see the [glossary](../glossary.md).

## Contents

- [The network in one minute](#the-network-in-one-minute)
- [Series, credits and units](#series-credits-and-units)
- [Addresses, keys and wallets](#addresses-keys-and-wallets)
- [Transactions and portions](#transactions-and-portions)
- [Pools and histories](#pools-and-histories)
- [Entries and layers](#entries-and-layers)
- [Weight: how the network agrees](#weight-how-the-network-agrees)
- [When is a payment safe? (settling)](#when-is-a-payment-safe-settling)
- [Claiming a credit](#claiming-a-credit)
- [Grinding](#grinding)
- [Your node and its node policy](#your-node-and-its-node-policy)
- [Peers](#peers)

## The network in one minute

Proof of Ownership (PoON) is a way to keep track of who owns what without
a central record keeper, without votes and without block rewards.

- Money comes in **credits**. Each credit holds a fixed number of **units**.
- Every credit has a history of who paid whom. Histories are kept in
  **histories**, one per **pool** of credits.
- Anyone can add **work** (hashing) to a history. Work is never lost and
  never needs to be redone.
- When two histories disagree, every node picks the one with the most
  work behind it: the **heaviest** history. Everyone with the same
  information picks the same one.
- A payment is safe once enough work sits on top of it that undoing it
  would cost more than it is worth to you. You choose how much is enough.

## Series, credits and units

A **series** is a published set of rules that a group of credits follows.
It fixes, forever:

- how many **credits** there are and how many **units** each one holds;
- how many credits share one history (the **pool size**);
- which **hash** function measures work;
- the least work an entry and a layer must carry;
- which kinds of keys can own money.

The tool comes with one built-in series, which a new node follows unless
you tell it otherwise. It has 32,768 credits of 100,000,000,000,000 units,
in pools of 32 credits (1,024 pools), and uses the SHA-512/256 hash.

Each credit has a number, its **serial** (0, 1, 2, ...). Amounts are always
whole units of one credit: a payment from credit 5 moves units of credit 5.

A series is named by its **series id**, a long hexadecimal string that is
the hash of its rules. Two series with the same rules have the same id.

## Addresses, keys and wallets

- A **key** is a secret number that can sign.
- A **policy** says who may spend: "this one key", or "any 2 of these 3
  keys".
- An **address** is the hash of a policy. You give out addresses to be
  paid.
- A **wallet** holds many keys made from one **seed**, sealed with your
  passphrase. It gives a fresh address for every payment you receive.
  Back up the seed: it restores every key.

Nobody can spend from your address without your key. Nobody can take your
key from your address.

## Transactions and portions

Money at an address is held as **portions**: "this many units of credit 5 at
this address".

A **transaction** spends whole portions and makes new ones that add up to
the same amount. To pay 30 from a portion of 100, the transaction makes a
portion of 30 for the receiver and a portion of 70 back to you (the
**change**). Each transaction belongs to one credit. A payment from several
credits is several transactions, one per credit; the wallet calls each one a
**leg**.

Every transaction has an id, its **tid**, used to look it up.

## Pools and histories

The credits of a series are grouped, in order, into **pools**. With a pool
size of 32, pool 0 holds credits 0 to 31, pool 1 holds credits 32 to 63, and
so on. All credits of a pool share one **history**. Pools never affect each
other, so the network handles many pools at once.

You can follow every pool, or only the pools of the credits you care about.
Following fewer pools uses less disk, memory and network.

## Entries and layers

A history is a chain of **entries**. Each entry holds a bundle of
transactions and points to the entry before it, so an entry stands for
the whole history behind it. Change one old transaction and every entry
after it changes too.

A **layer** is a piece of work attached to an entry: a number found by
hashing that makes the entry's hash, combined with it, start with many
zero bits. The number of zero bits is the layer's **strength**. Each
extra bit is twice as hard to find and counts twice as much: a layer of
strength 30 counts as much as 1,024 layers of strength 20.

Anyone can add layers to any entry at any time, without signing anything.
A new entry counts for nothing until a layer lands on it.

## Weight: how the network agrees

A history's **weight** is the total of all the layers on all its entries.
Each node selects, for each pool, the valid history with the most weight.
This is the **selected** history, and its last entry is the **tip**.

If someone tries to spend the same portion twice, the two transactions
end up on different branches. Whichever branch is heavier wins, and the
other transaction becomes **void**. To undo a payment, an attacker would
have to out-weigh everything built on top of it.

Work on the losing branch is not wasted when the branches share history:
layers on shared entries count for both.

## When is a payment safe? (settling)

For each payment, the node shows **from**: the weight on top of the
payment, which a rival would have to beat to undo it. It only grows as
more work arrives.

You decide how much is enough. That is your **threshold**. A small
payment may need very little; a large one should wait for more. A payment
is **settled** when it is selected, ahead of every known rival, and its
`from` is at or above your threshold.

## Claiming a credit

A credit starts unowned. The first transaction of a credit is its **claim**:
it gives the whole credit to one address. Whoever's claim ends up on the
heaviest history owns the credit.

A claim made later on a branch from before another claim can still win,
if more work goes on its branch. Ownership is decided by weight, like any
other payment.

## Grinding

**Grinding** is doing the hashing that makes entries and layers. Your
node can grind on its CPU, or on a GPU that has an OpenCL driver, which is
many times faster for layers. Grinding is how you add weight to your own
payments, and how claims and payments get into the history at all.

Nodes can also pay each other to grind (the **bounty market**): one node
offers units for layers on an entry, another grinds them and is paid.

## Your node and its node policy

Your **node** is the program that keeps the histories, checks everything it
receives, and talks to other nodes. It checks every entry, layer and
signature itself, and trusts no one's word.

Your **node policy** (`node.json`) is your node's own settings: which
series and pools it follows, its peers, its limits, and its grinding
jobs. Node policies differ from node to node, and that is fine: they
change what a node keeps and does, never which history is valid. Two nodes
with the same information always agree.

You can keep several node policies on one machine and switch between
them.

## Peers

Nodes find each other and pass on what they keep. Your node:

- dials peers you list, and peers it learns about;
- ranks peers by how useful they are, and keeps the best ones close;
- times out or blocks peers that send bad data or flood it;
- never believes a peer that says it has a heavier history until it has
  checked the work itself.

A node behind a home router works fine: it dials out. Taking connections
in is optional.
