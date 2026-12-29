# How to back up and restore your wallet

## Summary

Your wallet's seed restores every key it ever makes. Write it down with
`poon wallet seed` and keep it offline. Restore with `poon wallet create
-restore -`. Change the passphrase with `poon wallet passwd`. Back up the
node's settings separately if you want them too.

## Contents

- [Back up the seed](#back-up-the-seed)
- [Back up the wallet file](#back-up-the-wallet-file)
- [Restore from the seed](#restore-from-the-seed)
- [Change the passphrase](#change-the-passphrase)
- [Where the passphrase comes from](#where-the-passphrase-comes-from)
- [What is not in the wallet](#what-is-not-in-the-wallet)

## Back up the seed

```sh
poon wallet seed
```

prints 64 hexadecimal digits. Write them on paper (check each group
twice) or store them in a password manager you trust, and keep the copy
away from the computer. Never paste it into a chat, email or website.
Anyone with the seed can spend everything in the wallet; without it and
the wallet file, nobody can, including you.

The seed never changes, so you only back it up once.

## Back up the wallet file

The wallet file (`wallet.json` in your data folder) also holds your
labels, shared policies, payment history and the credits you watch, sealed
with your passphrase. Copy it to a backup drive from time to time. A
stolen copy is only as safe as your passphrase, so use a long one.

## Restore from the seed

On a new machine, after [Start here](1-start-here.md) steps 1 to 5:

```sh
poon wallet create -restore -
```

then type the seed when asked (it is not shown). Then tell it which
credits to look in again:

```sh
poon wallet watch -serial 5          # or -pool K, or -tid TID
poon wallet balance
```

The wallet finds payments to the first addresses it would have handed
out, and keeps 20 unused addresses ahead of the last one it found (the
gap limit). If you handed out many addresses that were never paid,
restore with a larger gap: `poon wallet create -restore - -gap 100`.

Restoring brings back your keys and money, not your labels, memos or
shared policies. Those are in the wallet file.

## Change the passphrase

```sh
poon wallet passwd
```

seals the same seed under a new passphrase. The seed and addresses stay
the same. Old copies of the wallet file still open with the old
passphrase, so replace your backups.

## Where the passphrase comes from

In this order:

1. `-passphrase-file FILE`: the first line of a file (keep it readable
   only by you).
2. The `POON_PASSPHRASE` environment variable. Set it only in a private
   shell, not in a shared profile.
3. A line typed on standard input when asked. It is shown as you type, so
   check that no one is watching.

## What is not in the wallet

The node's settings (`node.json`), peers and history data are separate.
To back those up or move them, see
[How to move or back up a node](5-how-to-move-or-back-up-a-node.md). The
history itself never needs a backup: the node gets it again from peers.
