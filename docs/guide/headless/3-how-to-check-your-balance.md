# How to check your balance and a payment

## Summary

`poon wallet balance` shows what your wallet can spend in each watched
credit. `poon address` shows any address's balance and history,
`poon tx TID` shows where any transaction stands, and `poon unspent`
lists the portions of a credit.

Needs: a running node.

## Contents

- [Your wallet's balance](#your-wallets-balance)
- [Any address](#any-address)
- [One transaction](#one-transaction)
- [The portions of a credit](#the-portions-of-a-credit)
- [Why is my balance 0?](#why-is-my-balance-0)

## Your wallet's balance

```sh
poon wallet balance
```

```json
{
  "credits": { "5": 99999999997000 },
  "total": 99999999997000
}
```

`credits` is the spendable units in each credit the wallet watches, from the
selected history; `total` adds them up.

## Any address

```sh
poon address -o table ADDRESS
```

shows the address's `balance`, its `holdings` (unspent portions), the
amount it holds in each credit, and its `pending` transactions, read
credit by credit from each credit's chain at its head. `-serial N` reads
only the credits you name; otherwise it reads the credits the node holds
anything of, `-limit N` at a time, and `next` is the `-from` of the next
page.

## One transaction

```sh
poon tx -o table TID
```

shows where it stands on the credit path: `pending`, or the credit entry
and pool entry holding it and whether that pool entry is `selected`,
and the transaction itself. `-serial N` names its credit when the node
cannot tell. `poon settlement -serial N -tid TID` shows what protects it
at every level.

## The portions of a credit

```sh
poon unspent -serial 5 -o table
```

lists every unspent portion of credit 5 with its address and amount,
read from the credit's chain at its head.

## Why is my balance 0?

- **The wallet does not watch that credit.** `poon wallet watch -serial N`
  or `poon wallet watch -tid TID`.
- **The payment is still pending.** `poon wallet receive` or `poon tx
  TID` shows `pending`. It counts once it is in the selected history: see
  [Get it into the history](3-how-to-send.md#get-it-into-the-history).
- **The node does not follow that pool.** `poon follow` shows what it
  follows; see [How to choose what your node follows](4-how-to-follow-credits.md).
- **The node is still catching up** with its peers. `poon status` shows
  each pool's height; compare it with a peer's, or wait.
