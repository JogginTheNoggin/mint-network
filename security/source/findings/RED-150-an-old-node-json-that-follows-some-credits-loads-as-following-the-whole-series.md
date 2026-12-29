# RED-150: An old node.json that follows some credits loads as following the whole series

| Field | Value |
| --- | --- |
| Severity | Low to medium (an upgraded node silently widens what it follows to a whole series: more disk and bandwidth, and a wider scope announced to peers; no consensus effect) |
| Status | fixed |
| Found | Credit-series Round 1 Part B, on `main` @ `a015f44` (D233, the renames) |
| Area | `pkg/nodepolicy` (`Follow`, `Load`, `unknown.go`) |
| Fixed by | `claude/project-thread-ggo8dt` @ ea2be13 (BLUE-052) |
| For Black | Not a rule. D233 says there is no migration; this finding is about failing closed rather than open when an old name is met. |

## What is wrong

D233 renamed the follow field `mints` to `credits` with no migration. `nodepolicy.Load` reads node.json with plain `json.Unmarshal`, so a follow entry written before D233, such as `{"series": X, "mints": [3, 4]}`, loads as `{"series": X}` with no pools and no credits. By the comment on `Follow`, that means **the whole series**.

The node starts as normal. The only sign is the warning for unknown keys inside list entries: "node.json holds settings this release does not know inside list entries ... the next save of node.json drops them". That warning reads as if a newer release wrote the key. The next save, for example any `poon follow` or a settings change, drops `mints` for good, so the wider scope becomes the file's real content.

An operator who followed two credits of a series with many pools now holds and serves every pool history of that series. On a large series, this can fill a disk that was sized for two credits. It also announces a far wider scope than the operator chose.

This affects a node.json with no `series` list, which is the usual case for the built-in series. A node.json that lists a series with old key names is refused outright, which fails closed (see RED-151).

## How I checked it

A throwaway test in `pkg/nodepolicy` (copy kept by Red) writes `Default()` plus `follow: [{"series": <reserve id>, "mints": [3, 4]}]` and calls `Load`:

```
err=<nil>
follow=[{Series:8c2862e3… Pools:[] Credits:[] Except:[]}] dropped=[follow[0].mints]
```

The RPC `/v1/follow` decoder refuses unknown fields, so an old client sending `mints` gets an error. Only the file path widens.

## Suggested fix (Blue's call)

- A follow entry (and any list entry that narrows a scope) with a key this release does not know is refused at `Load`, with a message naming the entry and the key, rather than read as the widest scope.
- Or, for this one rename, read `mints` inside a follow entry as `credits` and log one line saying it was renamed (D233). The next save writes `credits`. This is a migration of one key, so it needs Grey's say against D233's "no migration".
- Add a test: an unknown key inside a follow entry never makes the loaded follow wider than the entry's known keys plus the unknown one would allow.

## Not tested

A full daemon run with the widened follow on a large series (disk growth). The scope meaning comes from the `Follow` comment and `Validate`.

## Resolution

Fixed by BLUE-052 (D234), the first suggested fix. `nodepolicy.Load` refuses a follow entry that holds a key this release does not know (`followUnknown`), with a message naming the entry and the key, and for a retired name its new name: `follow[0]: "mints" is an old name from before the renames (D233); the key is now "credits"; refused rather than read as following more than the entry names`. The file is left as it was. `mints` is not read as `credits`, since that would be a migration against D233. Unknown keys outside follow entries are still kept or dropped with a warning (D184). Test: `TestBlue052FollowWithUnknownKeyRefused`.
