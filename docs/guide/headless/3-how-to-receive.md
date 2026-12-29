# How to receive

## Summary

Give the payer a fresh address, or better a payment request file, then
watch the payment arrive and wait until it is settled at the threshold
you choose. Your wallet only counts credits it watches, so tell it which
credit the payment came from (the payer's transaction id is enough).

Needs: a running node and a wallet ([Start here](1-start-here.md)).

## Contents

- [The quick way: a payment request](#the-quick-way-a-payment-request)
- [Just an address](#just-an-address)
- [See the payment arrive](#see-the-payment-arrive)
- [When is it safe? Choosing a threshold](#when-is-it-safe-choosing-a-threshold)
- [Watching credits](#watching-credits)
- [Get notified live](#get-notified-live)

## The quick way: a payment request

A request is a small file holding a fresh address, the amount, a memo
and the policy behind the address, so the payer's wallet can check it
before paying.

```sh
poon wallet request -amount 3000 -memo "invoice 12" -out request.json
```

Send `request.json` to the payer (by email, chat, anything: it holds
nothing secret). They pay it with `poon wallet pay -request request.json`
([How to send](3-how-to-send.md)) and tell you the transaction id (tid)
and credit (serial) of each leg it prints. A request made by a release
before the address change of the credit series (D238) is refused; make
a new one.

## Just an address

```sh
poon wallet address -label "from Sam"
```

Give out the `address` it prints. Every call gives a new one, so a payer
cannot link your payments together. `-label` is a note for you;
`poon wallet addresses` lists every address with its label.

## See the payment arrive

Once the payer tells you the credit and tid of their payment:

```sh
poon wallet watch -tid TID                    # the node finds the credit; the wallet watches it
poon wallet receive -request request.json -serial SERIAL -tid TID -threshold 1000000
```

`receive` shows each leg's `state`:

- `pending`: the node has the transaction, not yet in an entry.
- `selected`: it is in the selected history. `from` is the weight on top
  of it.
- `unknown`: the node does not hold it (not arrived yet, or dropped).

and for the whole request:

- `received`: units that have arrived (pending or selected).
- `complete`: the whole amount has arrived.
- `settled`: complete, every leg selected, ahead of every rival, and
  `from` at or above `-threshold`.

Run it again to see it progress. With only an address, use
`-address ADDRESS` instead of `-request`.

Without the tid, `receive` still finds payments to the address in any
credit the wallet watches, once they are in an entry.

## When is it safe? Choosing a threshold

`from` is the weight a rival would have to out-grind to undo the
payment. The bigger the payment, the more you should wait for. A rough
guide: a weight of 2^N takes about 2^N hashes to beat. A machine that
grinds 10 million hashes a second (a typical CPU) makes about 2^33 in
15 minutes; a gaming GPU makes that in seconds. Pick a threshold that
would cost an attacker more than the payment is worth.

You can add weight to the pool entry that holds a payment yourself, with
`poon work -level pool-entry` or a `tip` job: see [How to grind](5-how-to-grind.md).
There is no job that grinds until a payment is safe: `poon grind start
tx:TID` is refused, because the weight it made stayed on your node only,
where no peer weighed it (RED-226).

## Watching credits

Your wallet's balance counts only the credits it watches. Add them by
serial, by pool or from a payment:

```sh
poon wallet watch -serial 5
poon wallet watch -pool 0            # every credit of pool 0
poon wallet watch -tid TID           # the credit that payment is in
```

To make the node follow only the pools your wallet watches (a lighter
node), run `poon wallet follow`. See
[How to choose what your node follows](4-how-to-follow-credits.md).

## Get notified live

`poon watch` prints one JSON line per event until you stop it (Ctrl-C):

```sh
poon watch -address ADDRESS -kind tx,carried,void
```

`tx` is printed when a payment to the address reaches the node, and
`carried` or `void` if a heavier history takes it out again (pending
again, or no longer able to apply). `poon settlement` says when it is
settled.
