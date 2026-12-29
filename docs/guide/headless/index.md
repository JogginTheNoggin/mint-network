# Using poon (the headless node)

## Summary

The user guide to `poon`, the command-line node. It starts with installing
and a first payment and goes on to grinding, peers, backups and every
command and setting. Each page is short and answers one question ("How to
send", "How to grind on a GPU"). The GUI has its own guide with the same
sections ([GUI guide](../gui/index.md)), and both share one
[Concepts](../concepts.md) page.

Everything `poon` does, `poon-gui` can do too: `poon-gui poon ARGS` runs
`poon ARGS`.

## 1. Start here

- [Start here: install, first run and your first wallet](1-start-here.md)

## 2. Concepts

- [Concepts: credits, pools, histories, layers and weight](../concepts.md)

## 3. How to (basics)

- [How to receive](3-how-to-receive.md)
- [How to send](3-how-to-send.md)
- [How to check your balance and a payment](3-how-to-check-your-balance.md)
- [How to back up and restore your wallet](3-how-to-back-up-your-wallet.md)
- [How to keep keys off the node (cold keys)](3-how-to-use-cold-keys.md)

## 4. How to (everyday)

- [How to choose what your node follows](4-how-to-follow-credits.md)
- [How to browse the history](4-how-to-browse-the-history.md)
- [How to manage peers](4-how-to-manage-peers.md)
- [How to run, stop and update the node](4-how-to-run-stop-and-update.md)
- [How to use the testnet](4-how-to-use-the-testnet.md)

## 5. How to (advanced)

- [How to claim a credit](5-how-to-claim-a-credit.md)
- [How to grind (CPU and GPU)](5-how-to-grind.md)
- [How to use the bounty market](5-how-to-use-the-bounty-market.md)
- [How to share a wallet (k-of-n)](5-how-to-share-a-wallet.md)
- [How to accept inbound peers (router and NAT)](5-how-to-accept-inbound-peers.md)
- [How to move or back up a node](5-how-to-move-or-back-up-a-node.md)
- [How to run several nodes](5-how-to-run-several-nodes.md)

## 6. Reference

- [Every command](6-reference-commands.md)
- [Every setting (node.json)](6-reference-settings.md)

## 7. Help

- [Troubleshooting and FAQ](7-troubleshooting.md)

## Conventions on these pages

- Commands are shown as `poon ...`. If you run it from the folder you
  unpacked it in without installing it, type `./poon ...` (on Windows,
  `.\poon.exe ...`).
- Words in CAPITALS, such as `ADDRESS` or `TID`, are values you fill in.
- Most commands print JSON. Add `-o table` for columns that are easier to
  read, and `-wide` with it for full-length hashes.
- `poon help COMMAND` or `poon COMMAND -h` shows every flag of a command.
- Commands that talk to the node need it running (`poon node` in another
  terminal). The page says when one does not.
