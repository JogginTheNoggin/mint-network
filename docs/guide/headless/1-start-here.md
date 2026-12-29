# Start here: install, first run and your first wallet

## Summary

Download `poon`, set up a node, start it, check it with `poon doctor`,
and make a wallet with a passphrase and a backed-up seed. It takes about
ten minutes. Then go on to [receive](3-how-to-receive.md) or
[send](3-how-to-send.md).

## Contents

- [1. Download](#1-download)
- [2. Install](#2-install)
- [3. Check the download (optional)](#3-check-the-download-optional)
- [4. Set up the node](#4-set-up-the-node)
- [5. Start the node](#5-start-the-node)
- [6. Check the setup](#6-check-the-setup)
- [7. Make a wallet](#7-make-a-wallet)
- [Where your files are](#where-your-files-are)
- [Building from source](#building-from-source)
- [Next steps](#next-steps)

## 1. Download

Downloads are on the project's GitHub Releases page. Pick the archive for
your system:

| System | Archive |
| --- | --- |
| Linux, Intel/AMD | `poon-VERSION-linux-amd64.tar.gz` |
| Linux, ARM (Raspberry Pi 4/5 64-bit and others) | `poon-VERSION-linux-arm64.tar.gz` |
| macOS, Intel | `poon-VERSION-darwin-amd64.tar.gz` |
| macOS, Apple silicon (M1 and later) | `poon-VERSION-darwin-arm64.tar.gz` |
| Windows, Intel/AMD | `poon-VERSION-windows-amd64.zip` |
| Windows, ARM | `poon-VERSION-windows-arm64.zip` |
| FreeBSD, Intel/AMD | `poon-VERSION-freebsd-amd64.tar.gz` |

The `poon-gui-...` archives hold the desktop app instead, which contains
`poon` as well. See the [GUI guide](../gui/index.md).

## 2. Install

**Linux, macOS and FreeBSD.** In a terminal, in the folder you downloaded
to:

```sh
tar -xzf poon-VERSION-OS-ARCH.tar.gz
mkdir -p ~/.local/bin && mv poon ~/.local/bin/
poon version
```

If `poon version` says "command not found", add `~/.local/bin` to your
`PATH` (for bash: `echo 'export PATH="$HOME/.local/bin:$PATH"' >>
~/.bashrc`, then open a new terminal), or run it as `./poon` from the
folder.

On macOS, a downloaded program is blocked until you allow it. Run
`xattr -d com.apple.quarantine ~/.local/bin/poon` once, or allow it in
System Settings, Privacy & Security.

**Windows.** Unzip the archive (right-click, Extract All). Open PowerShell
in that folder and run:

```powershell
.\poon.exe version
```

To run `poon` from any folder, move `poon.exe` to a folder of its own,
such as `C:\Users\YOU\bin`, and add that folder to your `Path` in
Settings, System, About, Advanced system settings, Environment Variables.

**Tab completion (optional).** `poon completion bash|zsh|fish` prints a
completion script for commands, flags and policy names:

```sh
source <(poon completion bash)                                # bash, this shell
poon completion zsh > "${fpath[1]}/_poon"                     # zsh
poon completion fish > ~/.config/fish/completions/poon.fish   # fish
```

## 3. Check the download (optional)

Each release has a `SHA256SUMS` file and its signature `SHA256SUMS.sig`.
With both in the download folder:

```sh
sha256sum -c SHA256SUMS --ignore-missing      # macOS: shasum -a 256 -c SHA256SUMS --ignore-missing
```

"OK" means your archive is the one published. To check that a maintainer
signed the list, see [Checking a release](../../releasing.md#checking-a-release).

## 4. Set up the node

```sh
poon init
```

This writes your node policy, `node.json`, and prints the series it
follows (the built-in one). It sets the node to:

- take local commands on `127.0.0.1:7732` (only this machine);
- talk to other nodes on port `7733`;
- follow every pool of the built-in series.

Useful extras, which you can also add later:

- `-peer HOST:PORT` (repeatable): a node to connect to at start.
- `-registry URL` (repeatable): a list of nodes to find first peers from.
- `-p2p off`: take no incoming connections (the node still dials out).

To try things out on a small test series instead, run `poon init
-example` (8 credits of 100 units, pools of 4). It is a separate network
from the real one.

## 5. Start the node

```sh
poon node
```

Leave it running in this terminal and open another one for everything
else. It prints what it follows and what it read back from disk. Stop it
with Ctrl-C: it saves and exits cleanly.

To keep it running in the background or start it with the computer, see
[How to run, stop and update the node](4-how-to-run-stop-and-update.md).

## 6. Check the setup

```sh
poon doctor -o table
```

Each line is `ok`, `warn` or `fail`, with a `FIX` column saying what to
do. On a new node, a `p2p` warning that "the node is alone" is normal
until you add a peer or registry. See [Troubleshooting](7-troubleshooting.md)
for the other lines.

`poon status` shows every pool the node follows; `poon pools -o table` is
the same as a table.

## 7. Make a wallet

A wallet keeps your keys behind one seed and a passphrase. The passphrase
is read from `POON_PASSPHRASE`, from a file (`-passphrase-file FILE`), or
typed on a line when asked.

```sh
poon wallet create
poon wallet seed
```

`create` writes `wallet.json` in your data folder. `seed` prints the seed:
**write it down on paper and keep it somewhere safe and offline.** It
restores every key the wallet will ever make. Anyone who has it can spend
your money. See [How to back up and restore your wallet](3-how-to-back-up-your-wallet.md).

Every wallet command works on `wallet.json` unless you name another file
with `-wallet FILE`, so you can keep several wallets.

## Where your files are

Everything lives in one data folder:

| System | Data folder |
| --- | --- |
| Linux, macOS, FreeBSD | `~/.poon` |
| Windows | `C:\Users\YOU\.poon` |

Set the `POON_HOME` environment variable, or pass `-root DIR`, to use
another folder. Inside it:

- `policies/NAME/` holds each node policy (`node.json`) and its data. The
  first one is called `default`.
- `wallet.json` is your wallet (sealed with your passphrase).
- `policies/NAME/rpc.token` is the secret that lets commands control the
  node. Anyone who can read it controls the node.

## Building from source

You need Go 1.27 or later (the `go` command fetches the exact toolchain
the project names).

```sh
git clone https://github.com/JogginTheNoggin/crypto-mint-net
cd crypto-mint-net
go build -o poon ./cmd/poon
```

## Next steps

- [How to receive](3-how-to-receive.md)
- [How to send](3-how-to-send.md)
- [How to grind](5-how-to-grind.md), to add work to your own payments
- [Concepts](../concepts.md), if a word on these pages is new to you
