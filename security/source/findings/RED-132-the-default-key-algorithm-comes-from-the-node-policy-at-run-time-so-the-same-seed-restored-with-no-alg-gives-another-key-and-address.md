# RED-132: The default key algorithm comes from the node policy at run time, so one seed restored with no `-alg` gives another key and address

| Field | Value |
| --- | --- |
| Severity | Low (nothing is lost: the seed is intact and `-alg` fixes it; the risk is a wallet that looks empty, or an address made for the wrong key) |
| Status | fixed |
| Found | Source Round 45 Part B, on `main` @ `af7c93e` (D217: `pickAlg`, `keySeries` in `pkg/cli/keyalg.go`, `walletCreate` in `pkg/cli/wallet.go`) |
| Area | `pkg/cli/keyalg.go`, `pkg/cli/wallet.go`, `pkg/cli/node.go` (`seedFlags.signer`) |
| Fixed by | `claude/project-thread-ggo8dt` @ 6a111a4 (BLUE-046) |
| For Black | Not a rule: tool defaults only, the bytes are unchanged. |
| For White | Nothing is released, so no old wallet is affected yet. |

## What is wrong

With no `-alg`, a key is option 0 of the series the command is for, and the options are in alphabetical order of their names. On the built-in default series option 0 is `ed25519`, so nothing changes there. On a series that allows an ECDSA curve, `ecdsa-p256-sha256` sorts before `ed25519`, so **option 0 is ECDSA**. Which series a command is "for" is read from the node policy on disk when it runs. So the algorithm that a seed becomes depends on the policy, not on the seed or the command line:

- `poon wallet create -restore SEED` (no `-alg`) writes a wallet of the policy's option 0. The notice that says so ("restored with ecdsa-p256-sha256 keys, the series' option 0 ...") comes after `wallet.json` is already written.
- `poon keygen -seed-file`, `poon claim`, `poon pay`, `poon sign` with a seed and no `-alg` make the same choice, with no notice at all.
- The same command line gives a different key after the policy changes (a series added or removed, another `-policy` or `-root`).

## How I checked it

Built `main` and ran against a node policy whose only series allows `ecdsa-p256-sha256` and `ed25519`:

```
poon keygen -alg list              -> options 0 ecdsa-p256-sha256, 1 ed25519
wallet create -alg ed25519 -restore SEED   -> keys: ed25519,           address ad9be49b...
wallet create -restore SEED                -> keys: ecdsa-p256-sha256, address 7d95833e...
keygen -seed-file SEED (no -alg)           -> alg ecdsa-p256-sha256,   address 09ad73f1...
keygen -seed-file SEED -alg ed25519        -> alg ed25519,             address 79629fdc...
```

The notice is printed for `wallet create`; `keygen`, `claim`, `pay` and `sign` print only the algorithm in their JSON (or nothing).

## Suggested fix (Blue's call)

- When a seed is **given** (`-restore`, `-seed-file`, `POON_SEED`, `-raw`) and `-alg` is not, refuse unless the series' option 0 is Ed25519, or print the algorithm and series used *before* anything is written and ask for it to be given (`-alg` is cheap to add). A new random seed can keep option 0 as its default.
- `wallet create` should print the notice before writing the file, not after.
- Optionally, make Ed25519 the default when the series allows it, whatever its position, and use option 0 only when it does not; the owner chose position 0, so this is only a suggestion.

## Not tested

The same with `poon pay` against a running node. A GUI run (the Create or restore form shows "default: the series' option 0" and the command's output).

## Resolution

Fixed in BLUE-046 (D218). `pickSeedAlg` is used for every seed or key the user gives (`keygen -seed`/`-seed-file`, `wallet create -restore`, the seed of `claim`, `pay`, `series sign`, `release`, the key file of `poon sign`): with no `-alg` it takes option 0 only when that is Ed25519, and otherwise refuses before anything is read or written. A new random key still takes option 0 (D217). `wallet create -restore` prints the algorithm before it writes. `TestBlue046GivenSeedNeedsAlg` replays the finding's series (ECDSA first).
