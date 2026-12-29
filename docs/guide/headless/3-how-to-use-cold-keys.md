# How to keep keys off the node (cold keys)

## Summary

Keep your private key on a machine that never runs the node, ideally one
that is offline. The node holds a watch-only wallet with only the public
key. It prepares claims and payments as files; you carry each file to the
key's machine, sign it with `poon sign`, and carry it back to submit.

## Contents

- [What you need](#what-you-need)
- [1. Make the key on the offline machine](#1-make-the-key-on-the-offline-machine)
- [2. Set up a watch-only wallet on the node](#2-set-up-a-watch-only-wallet-on-the-node)
- [3. Receive](#3-receive)
- [4. Pay](#4-pay)
- [Claiming a credit with a cold key](#claiming-a-credit-with-a-cold-key)
- [Using a key made by another tool](#using-a-key-made-by-another-tool)

## What you need

- The node's machine, with `poon` and a running node.
- A second machine for the key, with `poon` copied onto it. It needs no
  node and no network.
- A USB stick (or any way to move small files).

## 1. Make the key on the offline machine

```sh
poon keygen -out key.hex
```

This writes a new key to `key.hex`, readable only by you, and prints only
its `public_key`. The private key is never shown on screen. Copy
`key.hex` to a second backup drive: it is the only copy. Note the
`public_key` (you can copy it as text; it is not secret).

## 2. Set up a watch-only wallet on the node

On the node's machine:

```sh
poon wallet create -wallet cold.wallet -watch-only
poon wallet policy -wallet cold.wallet -name cold -k 1 -key ed25519:PUBLIC_KEY
```

The wallet now knows the key's address under the series' hash. A
watch-only wallet holds no private key: a thief who takes the node's
machine cannot spend.

## 3. Receive

```sh
poon wallet addresses -wallet cold.wallet
```

shows the `cold` policy's address. Give it out, then follow
[How to receive](3-how-to-receive.md) with `-wallet cold.wallet` on each
command.

## 4. Pay

On the node's machine, prepare the payment as a file:

```sh
poon wallet pay -wallet cold.wallet -to ADDRESS -amount 30 -out pay.json
```

Carry `pay.json` to the key's machine. Read what it pays, then sign:

```sh
poon sign pay.json -key-file key.hex -show    # check the receiver and amounts
poon sign pay.json -key-file key.hex
```

Carry `pay.json` back and submit it:

```sh
poon wallet submit -wallet cold.wallet pay.json
```

From here it is an ordinary payment: see
[Get it into the history](3-how-to-send.md#get-it-into-the-history).

Always read the `-show` output on the key's machine. It is the one screen
you can trust if the node's machine was ever taken over.

## Claiming a credit with a cold key

```sh
poon wallet claim -wallet cold.wallet -serial 5 -to-policy cold -out claim.json
# carry to the key's machine
poon sign claim.json -key-file key.hex -show
poon sign claim.json -key-file key.hex
# carry back
poon wallet submit -wallet cold.wallet claim.json
```

See [How to claim a credit](5-how-to-claim-a-credit.md) for getting the claim
into the history.

## Using a key made by another tool

If you already have an Ed25519 (or other supported) private key in its
usual form, `poon keygen -raw -seed-file key.hex` prints its public key
without showing the key, and `poon sign -raw` signs with it. `poon
crypto` lists the key algorithms a series may allow; the built-in series
takes Ed25519, ML-DSA-65, ML-DSA-87, SLH-DSA-SHA2-128s and
SLH-DSA-SHA2-256s.

## Choosing the key's algorithm

Every command that makes or reads a key takes `-alg`. A series' key
options are the algorithms it allows, in alphabetical order, numbered
from 0; `-alg list` shows them and `-alg info 1` shows one, and neither
makes a key. On the built-in series:

| Id | Algorithm | Quantum-safe |
| --- | --- | --- |
| 0 | ed25519 (the default) | no |
| 1 | ml-dsa-65 | yes |
| 2 | ml-dsa-87 | yes |
| 3 | slh-dsa-sha2-128s | yes |
| 4 | slh-dsa-sha2-256s | yes |

`-alg 1` and `-alg ml-dsa-65` pick the same key. With no `-alg` you get
option 0. Give the same `-alg` each time you use a key: the same seed
makes a different key under each algorithm. An id or name the series
does not allow is refused before any key is made. A seed you give
(`-seed-file`, `wallet create -restore`, a key file for `poon sign`)
needs `-alg` when the series' option 0 is not ed25519, since with none
the same seed would give another key and address there. A `node.json`
that exists but does not load is an error, not the default series, and
with several series and no `-series` a name must be one some series
allows. `poon sign` reads the
payment's series; for a series this machine does not know, give `-alg`
as a name.
