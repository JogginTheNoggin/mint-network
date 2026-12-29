# RED-134: With more than one series and no `-series`, an algorithm name that no series allows is taken, so a key is made that none accepts

| Field | Value |
| --- | --- |
| Severity | Low (a name is a deliberate choice; the cost is a key that will not spend, which `-alg list -series ID` would have shown) |
| Status | fixed |
| Found | Source Round 45 Part B, on `main` @ `af7c93e` (D217: `keySeriesFor` in `pkg/cli/keyalg.go`) |
| Area | `pkg/cli/keyalg.go` |
| Fixed by | `claude/project-thread-ggo8dt` @ 6a111a4 (BLUE-046) |
| For Black | Not a rule. |

## What is wrong

D217 refuses "a name the series does not allow ... before any key is made". With more than one series in the node policy and no `-series`, `keySeriesFor` swallows the "name one with `-series`" error for a name and returns no series, and `pickAlg` then takes any known name with no check against anything. So a name that **none** of the policy's series allows still makes a key. With one series, the same name is refused.

## How I checked it

A policy with two series (s1 allows `ecdsa-p256-sha256` and `ed25519`; s2 allows `ml-dsa-65` and `schnorr-secp256k1-bip340`):

```
keygen                                  -> refused: the policy has 2 series, name one with -series
keygen -alg 1                           -> refused, same
keygen -alg ed25519                     -> key made (s1 allows it)
keygen -alg slh-dsa-sha2-256s           -> key made   (neither series allows it)
keygen -alg slh-dsa-sha2-256s -series s2 -> refused: series ae9d7098 does not allow slh-dsa-sha2-256s
```

## Suggested fix (Blue's call)

- With no `-series`, accept a name only if at least one of the policy's series allows it, and refuse one that none does (say which series do, if any). Optionally print which series allow it.

## Not tested

`poon sign`, which finds its series from the payment file and reads the default root's policy (`keySeries(nil, ...)`), not `-root`.

## Resolution

Fixed in BLUE-046 (D218). `keySeriesFor`, with several series and no `-series`, takes a name only if at least one series allows it, and otherwise refuses before any key is made. `TestBlue046NameNoSeriesAllows` replays the finding's two series.
