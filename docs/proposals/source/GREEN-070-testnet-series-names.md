# GREEN-070: the testnet guide with -quick and your own series

| Field | Value |
| --- | --- |
| Status | proposed (prototyped) |
| Based on | `main` @ `b8dc351` |
| Area | `pkg/cli` (`-series` values in `seriesarg.go`, the "name one with -series" errors, `init`'s output for a series from a file), docs (the testnet guide page, modules/poon) |
| Effort | small |
| Consensus | none. Series, ids and what a node accepts are unchanged. Only how the tool reads a `-series` value, and some messages, change |
| Decided by | Grey; nothing for Black or White (neither runs this round) |

## Summary

BASE.md asked Green to try the testnet as a new user from the guide
page, including `-quick` and "Try your own series". Green started from
an empty data folder.

What worked:

- `poon init -testnet -quick` and `poon node`.
- With the quick series: keygen, claim, build and work. Each took about
  a second.
- `poon series new -testnet` with `series info`. `info` shows
  `"test": true` and the key options.
- `init -testnet -series my.json -policy mytest` on new ports.
- `poon node -policy mytest`.
- A claim, then `build -work auto`, on the newcomer's own series.

What did not: **the guide tells the user to "give `-series ID`", and an
ID is 64 hex digits.** With `-quick`, or with your own series, the node
follows two series, so every key and pool command needs `-series`. A
newcomer hit this four ways:

1. **No `-series` gave no list of choices.** The first command in "Claim
   and pay" (`poon keygen -out test.key`) failed with "the node policy
   has 2 series ... name one with -series". The error named no series.
2. **The id the table prints did not work.** `poon series followed -o
   table` prints `f9f9fc46..ccbc`. Typing that, or `f9f9fc46`, as
   `-series` gave "the series is not known here, so it has no key
   options to pick from; give -alg as a name". That error is about a
   series the node does not follow, so it sent the user the wrong way.
   Only the full 64 digits worked.
3. **The built-in name did not work.** The table's `BUILTIN` column says
   `testnet-quick`, and the tool did not take it as `-series`.
4. **`init` did not print the user's own series' id.** "Try your own
   series" has `init -testnet -series my.json` print the testnet line
   only, so to name it on commands the user had to dig the id out of
   `series info` or `series followed`.

## The change

- **`-series` takes short forms.** Every command but `init` (whose
  `-series` is a file) now takes, for an id:
  - a built-in series' name: `default`, `testnet` or `testnet-quick`, in
    any case;
  - the tables' short form, such as `f9f9fc46..ccbc`;
  - the first 8 or more hex digits of an id, if they name one series
    that the node policy lists or one built-in series.

  How it works: the value is expanded to the full id before the command
  runs (`expandSeriesArgs`). So keygen, claim, pay, build, work, the
  views, the wallet and grind all take the same forms. Other rules:
  - A start of an id that names two series is refused, with both
    named.
  - A value that names none is passed on as given, so the command's
    own error stands.
  - Comma lists (the views' filters) expand each item.
- **The "name one with -series" errors list the choices.** For example:
  "the node follows 2 series; name one with -series testnet or -series
  testnet-quick". A series that is not built in is listed by the first 8
  digits of its id.
- **`init` prints any other series it follows,** with its id and, when
  the policy lists more than one series, the `-series` to give. For
  example: "following series b4a68c45..., a test series (give -series
  b4a68c45 on commands)".
- **Docs.**
  - The guide's `-quick` paragraph says which `-series` values work.
  - "Claim and pay" says to add `-series testnet-quick` with `-quick`.
  - "Try your own series" shows the `-series` to use with an example.
  - modules/poon.md has a paragraph on `-series` values.

## How it was tested

These tests in `pkg/cli` fail on main:

- **`TestSeriesShortNames`.** On a `-quick` node, keygen with no
  `-series` lists `-series testnet or -series testnet-quick`. Keygen
  with `testnet-quick`, `TESTNET-QUICK`, the first 8 digits, the short
  form and the full id all make the quick series' option 0 key, and
  `-series=testnet` makes an Ed25519 key. With the node running, build
  with no `-series` lists the choices, and claim, build and work take the
  short forms.
- **`TestInitPrintsOwnSeries`.** `init` with a `series new -testnet` file
  prints "a test series (give -series ...)". A start of an id naming two
  series is refused, and a 4-digit value is left as given.

By hand:

- the whole guide with `-quick`;
- "Try your own series", with a claim and an entry on the user's own
  series (balance 10^14);
- each short form on keygen, claim, build, work and ledger.

Checks: gofmt, go vet, staticcheck, `go test -race ./...` and GUI parity
(82 commands) passed.

## Not done (ideas for later)

- **`series info` prints every pool.** The guide's comment says `poon
  series info my.json` shows "its id, test: true, pools, key options".
  For a 1,024-mint series in pools of 16, that is 64 pool rows before
  `key_options`. A `-o table` summary, or putting the key options first,
  would read better.
- **Another policy becomes current.** `init -testnet -series my.json
  -policy mytest` makes `mytest` current, so later commands without
  `-policy` talk to that node, not the test node. The guide says to use
  `-policy mytest`, so nothing breaks, but `init` could say which policy
  is now current, as it does when it keeps a real node current.
- **"the series is not known here".** When `-series` names a series the
  node policy does not list, keygen still answers "give -alg as a name".
  That is right for a series on another machine, but it could name the
  series the policy does list.
