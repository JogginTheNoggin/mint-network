# RED-133: A node policy that fails to load silently gives the built-in default series' options, so `-alg` can make a key the real series refuses

| Field | Value |
| --- | --- |
| Severity | Low to medium (a key and address made for a series whose key list does not allow that key, with no sign anything was wrong; I did not try to spend from it, but the series would refuse that witness) |
| Status | fixed |
| Found | Source Round 45 Part B, on `main` @ `af7c93e` (D217: `keySeries` in `pkg/cli/keyalg.go`) |
| Area | `pkg/cli/keyalg.go` |
| Fixed by | `claude/project-thread-ggo8dt` @ 6a111a4 (BLUE-046) |
| For Black | Not a rule: a tool's choice of key. |

## What is wrong

`keySeries` loads the node policy and, on **any** error, carries on as if there were no policy:

```go
if p, err := nodepolicy.Load(...); err == nil { ... }
...
case 0: return def, nil   // the built-in default series
```

"No policy file" and "a policy that exists but is corrupt, unreadable or not JSON" are the same to it. With no `-series`, the key then comes from the built-in default series' options, even when the node actually follows another series that does not allow that algorithm. D217 says an algorithm the series does not allow is refused before any key is made; here the series in hand is the wrong one, so the check passes for a key the real series refuses.

## How I checked it

A policy made with `poon init -series FILE` for a series that allows only `ml-dsa-65` and `schnorr-secp256k1-bip340`, then its `node.json` truncated:

```
before:  keygen -alg list -> options ml-dsa-65, schnorr-secp256k1-bip340
after:   keygen -alg list -> the built-in default series (ed25519, ml-dsa-65, ...)
         keygen -out k.key  -> alg ed25519, an address, no warning
```

A `node.json` that is a symlink to `/etc/passwd` gives the same result (it is not read as policy and nothing is printed). `-alg list` writes no file and creates no directory (checked with an empty `POON_HOME`), and an unreadable policy was read as root, so I could not show a permission error.

## Suggested fix (Blue's call)

- Treat only "the file does not exist" as no policy. A file that exists and fails to load is an error that names the file, for `-alg list`, `-alg info` and for picking a key, unless `-series` names a series this build knows (the built-in default, or one the user gives).
- Say in the output which series the options were taken from (the JSON of `keygen` already has `alg`; add `series`), so a wrong series is visible.

## Not tested

A policy that loads but whose series fails to build (the same path, `Accepted` skipping it).

## Resolution

Fixed in BLUE-046 (D218). `keySeriesAll` treats only a missing `node.json` as no policy; one that exists and does not load is an error naming the file (for `-alg list`, `-alg info` and picking a key), unless `-series` names the built-in default series. `TestBlue046BrokenPolicyIsAnError` truncates the policy as the finding did.
