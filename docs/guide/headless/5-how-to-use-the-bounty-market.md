# How to use the bounty market

## Summary

Connected nodes can trade grinding: a **payer** offers units for layers
of a given strength on an entry it wants weight on, and a **grinder**
takes the offer, grinds the layer, claims it and is paid. Both sides turn
it on in their node policy first. The payer pays by hand from its wallet.
Nothing about it changes what any node accepts into a history.

Needs: two connected nodes, each with a wallet.

## Contents

- [Turn it on](#turn-it-on)
- [As a payer: post an offer](#as-a-payer-post-an-offer)
- [As a grinder: find and work an offer](#as-a-grinder-find-and-work-an-offer)
- [As a payer: pay the claims](#as-a-payer-pay-the-claims)
- [As a grinder: see the payment](#as-a-grinder-see-the-payment)
- [Choosing the strongest offer you work](#choosing-the-strongest-offer-you-work)
- [Leases: who grinds what](#leases-who-grinds-what)
- [What this first version does not do yet](#what-this-first-version-does-not-do-yet)

## Turn it on

It is off until you turn it on. On the payer, set what it may spend: at
most `max_amount` per offer and `budget` in all:

```sh
poon policy limits -set bounty.post=on -set bounty.max_amount=5000 -set bounty.budget=20000
```

On the grinder:

```sh
poon policy limits -set bounty.take=on
```

`poon status` shows `bounty` on or off, and the reply's `notes` say when
a setting cannot work yet (such as posting with no budget set).

## As a payer: post an offer

Pick what you want weight on and its level: a pool entry (the `hash`
that `poon build pool` printed, or a pool's `tip` from
`poon history -pool K`), a credit entry (from
`poon build credit`), a transaction's tid, or a batch id.

```sh
poon bounty post -target POOL_ENTRY -level pool-entry -pool 1 -strength 28 -amount 1000 -count 2
```

offers 1,000 units for each of 2 layers of strength 28 or more on that
pool entry. A credit entry works the same way:

```sh
poon bounty post -target CREDIT_ENTRY -level credit-entry -pool 1 -strength 28 -amount 1000
```

The level is `batch`, `pool-entry`, `credit-entry` or `transaction`, and
the target is the batch id, pool entry hash, credit entry hash or tid
(`poon build credit` and `poon build pool` print their hashes). Below the
batch, name the pool with `-pool` or `-serial`. A grinder's layer must be
at that level on that target to be paid. `-open
SECONDS` closes it after that long. `poon bounty list` shows your offers
and their claims; `poon bounty cancel ID` closes one early.

## As a grinder: find and work an offer

```sh
poon wallet address                        # a fresh address to be paid at
poon bounty list -ask                      # ask peers for their offers
poon bounty work OFFER_ID -to ADDRESS
```

`work` takes a lease on the offer, grinds until it finds a layer strong
enough (or the lease runs out), and sends the claim to the payer. The
payout address is fixed when the lease is taken.

## As a payer: pay the claims

```sh
poon bounty list                           # accepted claims waiting to be paid
poon bounty pay OFFER_ID                   # pays them from your wallet
poon bounty list -done 20                  # the last 20 finished offers
```

Payment is an ordinary payment from whichever credit your wallet holds.

## As a grinder: see the payment

```sh
poon bounty list                           # held[].acks[]: "paid", with the payment's "tids"
poon wallet watch -tid TID                 # the wallet watches the credit it was paid from
poon wallet balance
```

Note the tid before your node restarts: peers' offers and their acks are
kept in memory only.

## Choosing the strongest offer you work

Each bit of strength doubles the expected time. Find what your machine
does in a minute:

```sh
poon grind bench
```

and read `minute_strength` for the series' hash. Two above it takes about
four minutes on average. To skip offers too strong for your machine:

```sh
poon policy limits -set bounty.max_strength=30
```

Offers above it are not kept or leased (0 means any strength).

## Leases: who grinds what

One grinder works an offer at a time, for its lease: about three times
the expected time at the speed the grinder states, within the payer's
`bounty.lease_floor_seconds` and `bounty.lease_ceiling_seconds`. A payer
also limits how many leases one grinder holds at once
(`bounty.max_leases_per_grinder`). All bounty settings are in
[the settings reference](6-reference-settings.md#bounty-market).

## What this first version does not do yet

- The payer pays by hand (`poon bounty pay`); there is no automatic
  payment.
- A watch-only wallet cannot pay a bounty.
- Offers reach direct peers only; they are not passed on.
- Offers held from peers are lost when the node restarts.
- Payment is on trust: the grinder relies on the payer to pay. Pick
  payers you know, and small amounts at first.
