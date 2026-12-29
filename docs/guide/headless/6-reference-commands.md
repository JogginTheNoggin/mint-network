# Every command

## Summary

Every `poon` command in one place, grouped by what it is for, with a
line on what it does and the guide page that shows it in use.
`poon help COMMAND` and `poon COMMAND -h` give every flag; this page is
the map.

## Contents

- [Flags every command takes](#flags-every-command-takes)
- [Set up and run](#set-up-and-run)
- [Wallet](#wallet)
- [Pay and claim with a raw key](#pay-and-claim-with-a-raw-key)
- [Look at the history](#look-at-the-history)
- [Follow](#follow)
- [Grind](#grind)
- [Bounty market](#bounty-market)
- [Peers](#peers)
- [Node policies, settings and backups](#node-policies-settings-and-backups)
- [Series](#series)
- [Keys and signing](#keys-and-signing)
- [Other](#other)
- [Environment variables](#environment-variables)

## Flags every command takes

| Flag | Meaning |
| --- | --- |
| `-root DIR` | the data folder (default `$POON_HOME`, else `~/.poon`) |
| `-policy NAME` | the node policy to use (default: the current one) |
| `-dir DIR` | use this data folder directly, instead of `-root` and `-policy` |
| `-series ID` | which series, when the node follows more than one |
| `-o table` | columns instead of JSON (read commands); `-wide` for full hashes |
| `poon -view-only COMMAND` | allow only reading (before the command name) |

## Set up and run

| Command | What it does | Guide |
| --- | --- | --- |
| `poon init` | write a node policy and make it current. `-example`, `-series FILE`, `-peer ADDR`, `-registry URL`, `-p2p ADDR`, `-listen ADDR`, `-advertise ADDR`, `-port-map auto`, `-force`, `-testnet` (a test node: the testnet series, ports 7734 and 7735, policy `testnet`; `-quick` adds the quick testnet series) | [Start here](1-start-here.md#4-set-up-the-node) |
| `poon node` | run the node until Ctrl-C. `-log-level`, `-log-format` | [Run, stop and update](4-how-to-run-stop-and-update.md) |
| `poon doctor` | check the setup and say what to fix | [Troubleshooting](7-troubleshooting.md) |
| `poon status` | every followed pool, the release, cache and port mapping | [Start here](1-start-here.md#6-check-the-setup) |
| `poon reload` | make the running node apply `node.json` | [Run, stop and update](4-how-to-run-stop-and-update.md#apply-changes-without-a-restart) |
| `poon version` | the release; `-v` adds Go, platform and commit for a bug report | |

## Wallet

All take `-wallet FILE` (default `wallet.json` in the data folder) and
`-passphrase-file FILE`.

| Command | What it does | Guide |
| --- | --- | --- |
| `poon wallet create` | make a wallet. `-restore -` from a seed, `-watch-only` with no private key, `-gap N`, `-alg ID` (the series' key options: `-alg list`; default 0) | [Start here](1-start-here.md#7-make-a-wallet), [back up](3-how-to-back-up-your-wallet.md) |
| `poon wallet seed` | print the seed (keep it secret) | [back up](3-how-to-back-up-your-wallet.md) |
| `poon wallet passwd` | seal the seed under a new passphrase | [back up](3-how-to-back-up-your-wallet.md#change-the-passphrase) |
| `poon wallet address` | a fresh address to be paid at. `-label TEXT` | [receive](3-how-to-receive.md#just-an-address) |
| `poon wallet addresses` | every address, used or not, and shared ones | |
| `poon wallet request` | a payment request file. `-amount`, `-memo`, `-out` | [receive](3-how-to-receive.md) |
| `poon wallet receive` | what has arrived for a request or address. `-serial N -tid TID`, `-threshold W` | [receive](3-how-to-receive.md#see-the-payment-arrive) |
| `poon wallet watch` | credits to look for money in. `-serial`, `-pool`, `-tid` | [receive](3-how-to-receive.md#watching-credits) |
| `poon wallet balance` | spendable units per watched credit | [balance](3-how-to-check-your-balance.md) |
| `poon wallet pay` | pay an address (`-to`, `-amount`) or a request (`-request FILE`). `-credit N`, `-memo`, `-change`, `-out FILE` | [send](3-how-to-send.md) |
| `poon wallet status` | where every payment you sent stands. `-threshold W` | [send](3-how-to-send.md#follow-your-payments) |
| `poon wallet resend` | send dropped legs again | [send](3-how-to-send.md#if-a-payment-is-dropped) |
| `poon wallet claim` | claim a whole credit. `-serial N`, `-to-policy NAME -out FILE` | [claim](5-how-to-claim-a-credit.md) |
| `poon wallet policy` | record a shared k-of-n policy. `-name`, `-k`, `-key self\|ALG:HEX` | [share](5-how-to-share-a-wallet.md) |
| `poon wallet cosign FILE` | add this wallet's signatures | [share](5-how-to-share-a-wallet.md#4-pay-from-it) |
| `poon wallet submit FILE` | send a payment whose signatures are complete | [share](5-how-to-share-a-wallet.md#4-pay-from-it) |
| `poon wallet follow` | make the node follow only the watched credits' pools | [follow](4-how-to-follow-credits.md#follow-only-what-your-wallet-needs-light-mode) |

## Pay and claim with a raw key

Read the key from `POON_SEED` or `-seed-file FILE`, never the command
line. For scripts and tests; use the wallet for real money.

| Command | What it does |
| --- | --- |
| `poon claim -serial N` | claim a credit for the key's address. `-parent HASH\|root\|before-claim` (the pool entry to build on) builds a rival claim on the credit path to compete with an earlier claim |
| `poon pay -serial N -to ADDR -amount A` | pay from the key's address, change back to it |

## Look at the history

| Command | What it does | Guide |
| --- | --- | --- |
| `poon pools` | a page of the series' pools: credits, followed, tip, height, weight, pending. `-limit`, `-from` | [browse](4-how-to-browse-the-history.md#the-pools) |
| `poon history -pool K` | a pool's selected pool entries, oldest first, each with its head root. `-after`, `-limit`, `-rivals`, `-heads`, `-heads-from` | [browse](4-how-to-browse-the-history.md#a-pools-history) |
| `poon pending -pool K` | pending transactions, per credit. `-serial N` for one credit's | [browse](4-how-to-browse-the-history.md#pending-transactions) |
| `poon unspent -serial N` | one credit's unspent portions, from its credit chain | [balance](3-how-to-check-your-balance.md#the-portions-of-a-credit) |
| `poon tx TID` | one transaction: pending, or the credit and pool entries holding it, and the transaction. `-serial N` | [balance](3-how-to-check-your-balance.md#one-transaction) |
| `poon layers -level LEVEL -target HASH` | the layers counted at a level: batch, pool-entry, credit-entry or transaction. `-pool`, `-from`, `-limit` | [browse](4-how-to-browse-the-history.md#the-layers-on-one-entry) |
| `poon settlement -serial N -tid TID` | what protects a payment at every level: its bar and its margin against a known rival. `-at LEVEL -threshold W` adds whether it is settled there | [balance](3-how-to-check-your-balance.md#any-address) |
| `poon credit chain -serial N` | a credit's credit chain to its head. `-from`, `-limit` | [balance](3-how-to-check-your-balance.md#any-address) |
| `poon credit batch -serial N` | the batch holding a credit: open, or closed with its claim address | [balance](3-how-to-check-your-balance.md#any-address) |
| `poon address ADDR` | an address's balance, holdings and pending, read by credit. `-serial`, `-limit`, `-from`, `-holdings N` (print at most N holdings; `holdings_count` and the balance count all) | [balance](3-how-to-check-your-balance.md#any-address) |
| `poon watch` | live events, one JSON line each. `-kind`, `-notices`, `-once` | [browse](4-how-to-browse-the-history.md#live-events) |
| `poon chases` | whether a large item waits for disk space | [browse](4-how-to-browse-the-history.md#a-large-item-waiting-for-disk-space) |

Every read is on the credit path. `-series ID` picks the series when
the node follows more than one; `poon watch` also takes the filters
`-pool`, `-serial`, `-address`, `-address-policy` and `-tid`
([live events](4-how-to-browse-the-history.md#live-events)).

## Follow

| Command | What it does | Guide |
| --- | --- | --- |
| `poon follow` | follow more, or with no flags show what is followed. `-series ID [-pool K] [-credit N]`, `-issuer ID`, `-replace`, `-no-reload` | [follow](4-how-to-follow-credits.md) |
| `poon unfollow` | follow less, the same way | [follow](4-how-to-follow-credits.md#follow-less) |

## Grind

| Command | What it does | Guide |
| --- | --- | --- |
| `poon build -pool K` | build credit entries and a pool entry from pending transactions. `-work N` or `-work auto`, `-for`, `-device`, `-threads` | [grind](5-how-to-grind.md#grind-once) |
| `poon work -pool K` | add a layer (default: the pool's selected pool entry). `-target HASH\|tip`, `-level pool-entry\|credit-entry\|transaction\|batch` (batch: `-target ID`, a batch version, no `-pool`), `-serial N`, `-tries N`, `-for` | [grind](5-how-to-grind.md#grind-once) |
| `poon grind devices` | devices, their hashes, and what `auto` picks | [grind](5-how-to-grind.md#see-your-devices-and-their-speed) |
| `poon grind bench` | how fast each device grinds | [grind](5-how-to-grind.md#see-your-devices-and-their-speed) |
| `poon grind start TARGET` | start a job in the node | [grind](5-how-to-grind.md#jobs-grind-in-the-background) |
| `poon grind run TARGET` | start a job and follow its events | [grind](5-how-to-grind.md#jobs-grind-in-the-background) |
| `poon grind jobs` | running and recent jobs | |
| `poon grind stop ID\|-all` | stop jobs | |
| `poon grind schedule [add\|remove\|set]` | jobs that run whenever the node does, and defaults | [grind](5-how-to-grind.md#scheduled-jobs-always-on) |

## Bounty market

| Command | What it does | Guide |
| --- | --- | --- |
| `poon bounty post -target HASH -level LEVEL -strength S -amount A` | offer to pay for layers at a level on the credit path. `-pool`, `-serial`, `-count`, `-open` | [bounty](5-how-to-use-the-bounty-market.md#as-a-payer-post-an-offer) |
| `poon bounty list` | your offers and those peers sent. `-ask`, `-done N` | [bounty](5-how-to-use-the-bounty-market.md) |
| `poon bounty work ID -to ADDR` | lease a peer's offer, grind, claim | [bounty](5-how-to-use-the-bounty-market.md#as-a-grinder-find-and-work-an-offer) |
| `poon bounty pay ID` | pay an accepted claim from the wallet | [bounty](5-how-to-use-the-bounty-market.md#as-a-payer-pay-the-claims) |
| `poon bounty cancel ID` | close one of your offers | |

## Peers

| Command | What it does | Guide |
| --- | --- | --- |
| `poon peers` | connected peers and the peer book. `-category`, `-label`, `-addr`, `-counts` | [peers](4-how-to-manage-peers.md#see-your-peers) |
| `poon peer add\|remove\|label\|connect ADDR` | manage one peer by hand. `-label`, `-keep` | [peers](4-how-to-manage-peers.md#add-label-remove-and-dial-a-peer) |
| `poon peer timeout\|block\|unblock\|clear\|template\|delete ADDR` | act on one peer. `-seconds`, `-range`, `-what`, `-template` | [peers](4-how-to-manage-peers.md#block-or-time-out-a-peer) |
| `poon tracking [ADDR]` | what the node recorded about addresses. `-blocked`, `-timed-out` | [peers](4-how-to-manage-peers.md#what-the-node-recorded-about-an-address) |
| `poon peers export`, `poon peers import FILE` | share peer lists and block lists | [peers](4-how-to-manage-peers.md#sharing-peer-lists-and-block-lists) |

## Node policies, settings and backups

| Command | What it does | Guide |
| --- | --- | --- |
| `poon policy list\|use\|archive\|unarchive\|delete [NAME]` | manage saved node policies | [move](5-how-to-move-or-back-up-a-node.md#several-node-policies-on-one-machine) |
| `poon policy limits [-set NAME=VALUE]` | the settable limits: range, default, value | [settings](6-reference-settings.md#limits-you-can-set-with-poon-policy-limits) |
| `poon policy build` | what the node builds: every choice spelled out. `-off`, `-credit-entries`, `-pool-entries` (on or off), `-rivals RULE`, `-for SPEC` change them | [settings](6-reference-settings.md#limits-you-can-set-with-poon-policy-limits) |
| `poon policy export`, `poon policy import FILE` | node policies to and from one file. `-all`, `-full`, `-settings`, `-apply`; `export -network` prints only which network the policy is on (`test`, `real` or `none`) | [move](5-how-to-move-or-back-up-a-node.md) |
| `poon settings export`, `poon settings import FILE` | settings only, for another machine. `-full`, `-map-path`, `-apply` | [move](5-how-to-move-or-back-up-a-node.md#copy-settings-only) |

## Series

| Command | What it does |
| --- | --- |
| `poon series info FILE` | a series file's id, supply, pools and first batches |
| `poon series example` | the test series as JSON |
| `poon series new` | print a new series' rules, checked (`-hash`, `-algs`, `-pool-size`, `-max-batches`, ...; `-testnet` for a test series) |
| `poon series sign FILE` | sign a series as its issuer |
| `poon series followed` | the series the node follows |
| `poon batch list FILE` | a series' batch chain: serials, pools and batch ids (`-releases F`, `-versions`) |
| `poon batch new`, `sign`, `check`, `info` | for a series that grows: the unsigned next batch, the issuer's signed release, its full check, and its fields (`poon batch sign FILE -batch K` builds and signs batch K in one step) |
| `poon batch add RELEASE` | give the node a release |

## Keys and signing

| Command | What it does | Guide |
| --- | --- | --- |
| `poon keygen` | make a key and its address. `-out FILE` writes it to a file only; `-raw -seed-file` shows a key made elsewhere; `-alg ID` or a name picks the algorithm from the series' key options (`-alg list`) | [cold keys](3-how-to-use-cold-keys.md) |
| `poon sign FILE -key-file F` | sign a prepared payment or claim with a key kept off the node. `-show` to read it first; needs no node | [cold keys](3-how-to-use-cold-keys.md#4-pay) |
| `poon crypto` | the hashes, key algorithms and policy types a series can choose from | |

## Other

| Command | What it does |
| --- | --- |
| `poon demo` | in-process nodes run a payment, a double spend and its resolution |
| `poon sim` | the network simulator, on the default series unless `-series` says otherwise (`poon sim help`); `poon sim cluster` runs real nodes on this machine as a stress test |
| `poon completion bash\|zsh\|fish` | a shell completion script |
| `poon help [COMMAND]` | help |

## Environment variables

| Variable | Meaning |
| --- | --- |
| `POON_HOME` | the data folder (default `~/.poon`) |
| `POON_PASSPHRASE` | the wallet passphrase |
| `POON_SEED` | a raw key's seed for `poon claim` and `poon pay` |
| `POON_VIEW_ONLY` | any value but empty, `0`, `false`, `no` or `off` allows only reading |
| `POON_OPENCL` | `off` turns the GPU grinder off |
