# How to browse the history

## Summary

Look at any followed pool's history of pool entries, each with its head
root, and at pending transactions, addresses, transactions and unspent
portions, all read on the credit path. Every view prints JSON or a
table (`-o table`) and pages with `-limit` and the reply's next place.
`poon watch` shows events live.

Needs: a running node.

## Contents

- [The pools](#the-pools)
- [A pool's history](#a-pools-history)
- [The layers on one entry](#the-layers-on-one-entry)
- [Paging](#paging)
- [Pending transactions](#pending-transactions)
- [An address, a transaction, the portions of a credit](#an-address-a-transaction-the-portions-of-a-credit)
- [Live events](#live-events)
- [Heavier histories being checked](#heavier-histories-being-checked)

## The pools

```sh
poon pools -o table
```

lists a page of the series' pools, each with:

| Field | Meaning |
| --- | --- |
| `pool` | the pool's number |
| `start_credit_serial_id`, `end_credit_serial_id` | the credits it holds |
| `followed` | whether this node follows it |
| `tip` | the newest pool entry of the selected history |
| `height` | how many pool entries the selected history has |
| `weight` | the selected history's total work |
| `pending` | transactions waiting for a credit entry |

`-limit N` and `-from K` page through the pools; the reply's `next` is
the pool to pass as `-from`.

## A pool's history

```sh
poon history -pool 1 -o table
```

lists the pool's selected pool entries, oldest first, each with its
head root. `-rivals N` also lists up to N rival pool entries on each
one's head, and `-heads N` (with `-heads-from`) lists credit heads of
the tip's head table.

`-series ID` picks the series when the node follows more than one.

## The layers on one entry

```sh
poon layers -level pool-entry -target HASH -pool K
poon layers -level credit-entry -target HASH -pool K
```

lists the layers counted on that pool entry or credit entry: `weight`
is their total, `count` how many there are, and `nonces` their nonces in
the order counted, a page at a time (`-limit N`, `-from` a reply's
`from` plus its nonces while `more` is true). `-level transaction`
reads the layers on a transaction id and `-level batch` those on a
batch version (with no `-pool`). `HASH` is any pool entry hash from
`poon history` or `poon pools` (`tip`).

## Paging

`-limit N` shows N pool entries. To go on, pass the reply's last entry
while `more` is true:

```sh
poon history -pool 1 -limit 20                 # the first 20
poon history -pool 1 -limit 20 -after HASH     # the 20 after HASH
```

## Pending transactions

```sh
poon pending -pool 1 -o table       # pool 1's pending transactions, by credit
poon pending -serial 5              # credit 5's
```

## An address, a transaction, the portions of a credit

```sh
poon address -o table ADDRESS       # balance, holdings, pending, by credit
poon tx -o table TID                # pending, in a credit or pool entry, settled how
poon unspent -serial 5 -o table     # credit 5's unspent portions, from its chain
```

See [How to check your balance](3-how-to-check-your-balance.md).

## Live events

```sh
poon watch -serial 5 -kind tx,credit-entry,pool-entry
```

prints one JSON line per event until you press Ctrl-C. Kinds:

| Kind | When |
| --- | --- |
| `tx` | a transaction reached the node |
| `credit-entry` | a credit entry was taken in |
| `pool-entry` | a pool entry was taken in |
| `history-switch` | a pool switched to a heavier history |
| `carried`, `void` | a transaction a switch displaced is pending again, or can no longer apply |
| `batch`, `batch-switch` | a batch release was taken in, or the batch versions now select another chain |
| `grind` | a grinding job started, found work, waited or ended |

`watch` takes the filters `-series`, `-pool`, `-serial`, `-address`,
`-address-policy` and `-tid`; values can be comma lists, and different
flags combine with "and".

`-notices` adds the node's own notices (warnings, reloads). `-once`
prints what matches now and exits. If the node reloads, `watch`
reconnects by itself; events during the reload are not replayed, so
check the views for that moment.

## A large item waiting for disk space

```sh
poon chases
```

says whether the node is waiting for disk space to take in a large item
a peer sent in parts (`disk_wait_since`). The node never switches on a
peer's word: it checks the work of a heavier history first, on its
own.
