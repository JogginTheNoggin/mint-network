# How to share a wallet (k-of-n)

## Summary

A shared policy needs k signatures out of n keys to spend, such as 2 of
3 for a family or a business. Each co-signer keeps their own wallet. One
wallet records the policy, prepares payments as a file, the others add
their signatures with `poon wallet cosign`, and anyone submits it.

Needs: a running node and one wallet per co-signer.

## Contents

- [1. Each co-signer shares a public key](#1-each-co-signer-shares-a-public-key)
- [2. Record the shared policy](#2-record-the-shared-policy)
- [3. Receive to the shared address](#3-receive-to-the-shared-address)
- [4. Pay from it](#4-pay-from-it)
- [Tips](#tips)

## 1. Each co-signer shares a public key

Each co-signer runs, in their own wallet:

```sh
poon wallet address
```

and sends the `public` value it prints to the others. A public key is not
secret.

## 2. Record the shared policy

Every co-signer records the same policy in their wallet (same `-k`, same
keys in the same order), with `self` for their own key:

```sh
poon wallet policy -name family -k 2 -key self -key PUBLIC_B -key PUBLIC_C
```

`-label TEXT` adds a note. `poon wallet addresses` shows the policy's
address; every co-signer should see the same one. Check that before
anyone sends money to it.

## 3. Receive to the shared address

Give out the shared address and follow [How to receive](3-how-to-receive.md)
as usual. Every co-signer's wallet sees the balance once it watches the
credits paid.

## 4. Pay from it

One co-signer prepares the payment as a file:

```sh
poon wallet pay -to ADDRESS -amount 500 -out pay.json
```

and sends `pay.json` to the others. Each one, until k have signed:

```sh
poon wallet cosign pay.json
```

Then anyone submits it:

```sh
poon wallet submit pay.json
```

From here it is an ordinary payment:
[Get it into the history](3-how-to-send.md#get-it-into-the-history).

## Tips

- Keys in a policy can be cold keys (`-key ed25519:PUBLIC_KEY`); sign
  those with `poon sign` on their machine
  ([cold keys](3-how-to-use-cold-keys.md)).
- `pay.json` holds no secrets, but whoever has it can see the payment.
- A shared address is only as available as k co-signers: with 2 of 2, one
  lost key loses the money. 2 of 3 survives one lost key.
