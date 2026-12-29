# How to send

## Summary

Pay a request file or an address with `poon wallet pay`, then get the
payment into the history by grinding (or wait for others to), and follow
it with `poon wallet status`. Tell the receiver the tid and serial of each
leg so they can find it.

Needs: a running node and a wallet with a balance
([How to check your balance](3-how-to-check-your-balance.md)).

## Contents

- [Pay a request](#pay-a-request)
- [Pay an address](#pay-an-address)
- [Get it into the history](#get-it-into-the-history)
- [Follow your payments](#follow-your-payments)
- [If a payment is dropped](#if-a-payment-is-dropped)
- [Paying from a raw key (no wallet)](#paying-from-a-raw-key-no-wallet)

## Pay a request

```sh
poon wallet pay -request request.json
```

The wallet checks that the address in the request matches the policy it
carries, then pays. It prints the payment with one **leg** per credit it
pays from. Each leg shows the credit (`serial`), the transaction id
(`tid`), the `amount`, the `change` coming back to you, and `state:
pending`. Send the receiver each leg's `serial` and `tid`.

## Pay an address

```sh
poon wallet pay -to ADDRESS -amount 3000 -memo "rent"
```

- `-memo` is a note kept in your wallet only; it is not sent.
- `-credit N` (repeatable) pays only from those credits.
- Change goes to a fresh address of yours (`-change ADDRESS` to choose).

Amounts are whole units. A payment larger than one portion uses several
portions, and one larger than one credit's balance uses several credits (one
leg each).

## Get it into the history

A payment starts as **pending**. It moves into the history when someone
builds an entry holding it and adds a layer. Other nodes' grinding jobs
do this, but you can do it yourself right away:

```sh
poon build -serial SERIAL               # credit entries and a pool entry from the pending transactions
poon work -serial SERIAL -target HASH -for 30s  # a layer on it: HASH is the pool entry's "hash" build printed
```

Or let the node keep building and adding weight on each followed pool's
tip:

```sh
poon grind start pending   # build pending transactions into entries as they arrive
poon grind start tip       # layers on each pool's selected pool entry
```

(A `tx:TID` target is refused: its weight stayed on this node, where no
peer weighed it.) See [How to grind](5-how-to-grind.md) for running this on a GPU or on a
schedule.

## Follow your payments

```sh
poon wallet status -o table
```

lists every payment you sent with each leg's `state`, its `from` (the
weight on top of it) and whether it is `ahead` of any rival.
`-threshold W` adds whether each payment is `settled` at W.

Leg states:

| State | Meaning |
| --- | --- |
| `unsigned` | waiting for co-signers or a cold key ([How to share a wallet](5-how-to-share-a-wallet.md)) |
| `pending` | the node holds it; not in the history yet |
| `selected` | in the selected history |
| `dropped` | the node no longer holds it, but its inputs are unspent: send it again |
| `void` | another transaction spent the same input and won |

## If a payment is dropped

A node can drop a pending transaction (for example after a restart or
when its pending pool is full). Send every dropped leg again:

```sh
poon wallet resend
```

## Paying from a raw key (no wallet)

`poon pay` pays from a single key made by `poon keygen`, for scripts and
tests. The seed is read from `POON_SEED` or `-seed-file FILE`, never from
the command line:

```sh
poon pay -seed-file key.hex -serial 5 -to ADDRESS -amount 30
```

Use the wallet for real money: it seals the seed with your passphrase and
uses fresh addresses.
