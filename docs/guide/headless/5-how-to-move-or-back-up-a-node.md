# How to move or back up a node

## Summary

A node is made of its node policy (what it follows and its settings),
its peer book, its history data and, separately, your wallet. Each can be
exported to one file and imported elsewhere: `poon policy export`,
`poon settings export` and `poon peers export`. Every import shows a plan
first and changes nothing until you add `-apply`. The history never needs
a backup: peers send it again.

## Contents

- [What to carry](#what-to-carry)
- [Back up everything on this machine](#back-up-everything-on-this-machine)
- [Move to a new machine](#move-to-a-new-machine)
- [Share what you follow](#share-what-you-follow)
- [Copy settings only](#copy-settings-only)
- [Several node policies on one machine](#several-node-policies-on-one-machine)
- [What an import never does](#what-an-import-never-does)

## What to carry

| Part | How | Secret? |
| --- | --- | --- |
| Wallet | the seed (paper) and `wallet.json` | yes: see [back up your wallet](3-how-to-back-up-your-wallet.md) |
| What the node follows | `poon policy export` | no |
| Settings (peers, limits, grind jobs) | `poon settings export` | no, but holds your peer addresses |
| Peer book and blocks | `poon peers export` | no, but holds your labels |
| History | not needed: peers send it again | no |

`node.json` holds no key, seed, passphrase or token.

## Back up everything on this machine

```sh
poon policy export -all -full -out backup.json
```

holds every saved node policy with this machine's own settings. To
restore it here:

```sh
poon policy import backup.json -apply -full
```

## Move to a new machine

On the old machine:

```sh
poon policy export -out follow.json           # what it follows
poon settings export -out settings.json       # its settings
poon peers export -out peers.json             # its peer book
```

On the new one, after [Start here](1-start-here.md) steps 1 to 4:

```sh
poon policy import follow.json                # shows the plan
poon policy import follow.json -apply
poon settings import settings.json            # shows the plan and what "may not fit this machine"
poon settings import settings.json -apply
poon peers import peers.json -apply
poon wallet create -restore -                 # or copy wallet.json
```

`settings import` warns about what the new machine may lack: a grind
device, more threads than it has, a registry file that is not there
(`-map-path /home/old=/home/new` points it elsewhere), or a listen
address that is not its own. Machine-local settings (listen addresses,
the advertised address, the grind device and threads) are only carried
with `-full` on both the export and the import.

## Share what you follow

```sh
poon policy export -out shop.json                    # the current node policy
poon policy export -series SERIES_ID -out s.json     # one series and how it is followed
```

The receiver runs `poon policy import shop.json`, reads the plan, and
adds `-apply`. By default an import takes only what to follow. With
`-settings` it also takes peers, registries, grind jobs and limits, and
the plan lists first every line that turns off a defence or makes the
node reach out: read those before applying a file from someone else.

Where both sides set something, the node keeps its own value and the
plan lists the conflict; `-prefer-file` takes the file's instead, and
`-replace` takes the file's node policy whole.

## Copy settings only

```sh
poon settings export -out settings.json              # without this machine's own
poon settings export -full -out settings.json        # with listen addresses, grind device and threads
```

A settings import never changes what the node follows.

## Several node policies on one machine

```sh
poon init -policy shop -series shop-series.json      # a second policy, made current
poon policy list
poon policy use default                              # switch back; it picks up where it left off
poon policy archive shop                             # set aside, with its data
poon policy unarchive shop
poon policy delete shop                              # gone for good
```

Stop the node before archiving or deleting the policy it uses. Any
command takes `-policy NAME` to act on a policy other than the current
one.

## What an import never does

- It never changes anything without `-apply`.
- A peer import never removes, unblocks or shortens a block.
- A policy import never takes the node's `rpc` section, so it cannot open
  your node to remote control.
