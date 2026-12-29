# Source fixes

## Summary

Blue team fix notes for the headless node, one per fix branch:
`BLUE-<NNN>.md`, naming the findings it fixes, what changed, the tests
added and how Grey checks it. See [AGENTS.md](../../../AGENTS.md#teams-read-first).

| Id | Fixes | Branch | Merged by Grey in |
| --- | --- | --- | --- |
| [BLUE-001](BLUE-001.md) | docs/security.md open item "Key derivation" (Argon2id wallets, D95) | `claude/project-thread-ggo8dt` @ b6d2e75 | a9469fe |
| [BLUE-002](BLUE-002.md) | RED-001, RED-002, RED-004, RED-005 (D96 to D98) | `claude/project-thread-ggo8dt` @ fb9999e | 12ab084 |
| [BLUE-003](BLUE-003.md) | RED-006 (D99) | `claude/project-thread-ggo8dt` | |
| [BLUE-004](BLUE-004.md) | RED-007, RED-008 (D102, D103) | `claude/project-thread-ggo8dt` | |
| [BLUE-005](BLUE-005.md) | RED-009, RED-010 (D107, D108) | `claude/project-thread-ggo8dt` | |
| [BLUE-006](BLUE-006.md) | RED-011 (D111) | `claude/project-thread-ggo8dt` | |
| [BLUE-007](BLUE-007.md) | RED-012, RED-013, RED-014 (D114) | `claude/project-thread-ggo8dt` | |
| [BLUE-008](BLUE-008.md) | RED-015 to RED-019 (D120) | `claude/project-thread-ggo8dt` | |
| [BLUE-009](BLUE-009.md) | RED-020, RED-021, RED-022 (D123) | `claude/project-thread-ggo8dt` | |
| [BLUE-010](BLUE-010.md) | RED-023, RED-024, RED-025 (D128) | `claude/project-thread-ggo8dt` | |
| [BLUE-011](BLUE-011.md) | RED-026, RED-027 (D131) | `claude/project-thread-ggo8dt` | |
| [BLUE-012](BLUE-012.md) | RED-028, RED-029, RED-030 (D136) | `claude/project-thread-ggo8dt` | |
| [BLUE-013](BLUE-013.md) | RED-031, RED-032, RED-033, RED-034, GUI-018 (D139) | `claude/project-thread-ggo8dt` | |
| [BLUE-014](BLUE-014.md) | RED-035, RED-036, RED-037 (D142) | `claude/project-thread-ggo8dt` | |
| [BLUE-015](BLUE-015.md) | RED-038 (D144) | `claude/project-thread-ggo8dt` | |
| [BLUE-016](BLUE-016.md) | RED-039 (D146) | `claude/project-thread-ggo8dt` | |
| [BLUE-017](BLUE-017.md) | RED-040, RED-041, RED-042 (D148) | `claude/project-thread-ggo8dt` | |
| [BLUE-018](BLUE-018.md) | RED-043, RED-044, RED-045 (D150) | `claude/project-thread-ggo8dt` | |
| [BLUE-019](BLUE-019.md) | RED-046 (in part), RED-047, RED-048 (D152) | `claude/project-thread-ggo8dt` | |
| [BLUE-020](BLUE-020.md) | RED-049, RED-050, RED-051 (D154) | `claude/project-thread-ggo8dt` | |
| [BLUE-021](BLUE-021.md) | RED-052, RED-053, RED-054, RED-055, RED-056, RED-057 (D156) | `claude/project-thread-ggo8dt` | |
| [BLUE-022](BLUE-022.md) | RED-058, RED-059, RED-060, RED-061, RED-062 (D158) | `claude/project-thread-ggo8dt` | |
| [BLUE-023](BLUE-023.md) | RED-063, RED-064, RED-065 (D160) | `claude/project-thread-ggo8dt` | |
| [BLUE-024](BLUE-024.md) | RED-066, RED-067, RED-068, RED-069 (D162) | `claude/project-thread-ggo8dt` | |
| [BLUE-025](BLUE-025.md) | RED-070, RED-071 (D165) | `claude/project-thread-ggo8dt` | |
| [BLUE-026](BLUE-026.md) | RED-072, RED-073, RED-074, RED-075, RED-076 (D167) | `claude/project-thread-ggo8dt` | |
| [BLUE-027](BLUE-027.md) | RED-077, RED-078, RED-079, RED-080, RED-081 (D169) | `claude/project-thread-ggo8dt` | |
| [BLUE-028](BLUE-028.md) | RED-082, RED-083 (D171) | `claude/project-thread-ggo8dt` | |
| [BLUE-029](BLUE-029.md) | RED-084 (D173) | `claude/project-thread-ggo8dt` | |
| [BLUE-030](BLUE-030.md) | RED-085, RED-086 (D177) | `claude/project-thread-ggo8dt` | |
| [BLUE-031](BLUE-031.md) | RED-087, RED-088, RED-089 (D181) | `claude/project-thread-ggo8dt` | |
| [BLUE-032](BLUE-032.md) | RED-090, RED-091, RED-092 (D183) | `claude/project-thread-ggo8dt` | |
| [BLUE-033](BLUE-033.md) | RED-093, RED-094, RED-095, RED-096 (D185) | `claude/project-thread-ggo8dt` | |
| [BLUE-034](BLUE-034.md) | RED-097, RED-098, RED-099, GUI-031 (D189) | `claude/project-thread-ggo8dt` | |
| [BLUE-035](BLUE-035.md) | RED-100, RED-101, RED-102, RED-103 (D191) | `claude/project-thread-ggo8dt` | |
| [BLUE-036](BLUE-036.md) | RED-104, RED-105, RED-106, RED-107, RED-108, GUI-032, GUI-GREEN-061 (D194) | `claude/project-thread-ggo8dt` | |
| [BLUE-037](BLUE-037.md) | RED-109, RED-110, RED-111, RED-112, RED-113, RED-114 (D197) | `claude/project-thread-ggo8dt` | |
| [BLUE-038](BLUE-038.md) | RED-115, RED-116, RED-117 (D199) | `claude/project-thread-ggo8dt` | |
| [BLUE-039](BLUE-039.md) | RED-118, RED-119 (D201) | `claude/project-thread-ggo8dt` | |
| [BLUE-040](BLUE-040.md) | RED-120, RED-121 (D203) | `claude/project-thread-ggo8dt` | |
| [BLUE-041](BLUE-041.md) | RED-122, RED-123 (D207) | `claude/project-thread-ggo8dt` | |
| [BLUE-042](BLUE-042.md) | RED-124, RED-125, RED-126, RED-127 (D209) | `claude/project-thread-ggo8dt` | |
| [BLUE-043](BLUE-043.md) | RED-128, RED-129 (D212) | `claude/project-thread-ggo8dt` | |
| [BLUE-044](BLUE-044.md) | RED-130 (D214) | `claude/project-thread-ggo8dt` | |
| [BLUE-045](BLUE-045.md) | RED-131 (D216) | `claude/project-thread-ggo8dt` | |
| [BLUE-046](BLUE-046.md) | RED-132, RED-133, RED-134 (D218) | `claude/project-thread-ggo8dt` | |
| [BLUE-047](BLUE-047.md) | RED-135, RED-136 (D220) | `claude/project-thread-ggo8dt` | |
| [BLUE-048](BLUE-048.md) | RED-138, RED-139, RED-140 (D222) | `claude/project-thread-ggo8dt` | |
| [BLUE-049](BLUE-049.md) | RED-141, RED-142, RED-143, RED-144 (D224) | `claude/project-thread-ggo8dt` | |
| [BLUE-050](BLUE-050.md) | RED-145, RED-146, RED-147 (D226) | `claude/project-thread-ggo8dt` | |
| [BLUE-051](BLUE-051.md) | RED-148, RED-149 (D231) | `claude/project-thread-ggo8dt` | |
| [BLUE-052](BLUE-052.md) | RED-150, RED-151 (D234) | `claude/project-thread-ggo8dt` | |
| [BLUE-053](BLUE-053.md) | RED-152, RED-153, RED-154, RED-155 (D236) | `claude/project-thread-ggo8dt` | |
| [BLUE-054](BLUE-054.md) | RED-156, RED-157 (D239) | `claude/project-thread-ggo8dt` | |
| [BLUE-055](BLUE-055.md) | RED-158 (D242) | `claude/project-thread-ggo8dt` | |
| [BLUE-056](BLUE-056.md) | RED-159 (D246) | `claude/project-thread-ggo8dt` | |
| [BLUE-057](BLUE-057.md) | RED-160 (D249) | `claude/project-thread-ggo8dt` | |
| [BLUE-058](BLUE-058.md) | RED-161 (D252) | `claude/project-thread-ggo8dt` | |
| [BLUE-059](BLUE-059.md) | RED-162, RED-163 (D255) | `claude/project-thread-ggo8dt` | |
| [BLUE-060](BLUE-060.md) | RED-164 (D258) | `claude/project-thread-ggo8dt` | |
| [BLUE-061](BLUE-061.md) | RED-165 (D261) | `claude/project-thread-ggo8dt` | |
| [BLUE-062](BLUE-062.md) | RED-166, RED-167, RED-168 (D264) | `claude/project-thread-ggo8dt` | |
| [BLUE-063](BLUE-063.md) | RED-169 (D268) | `claude/project-thread-ggo8dt` | |
| [BLUE-064](BLUE-064.md) | RED-170 (D271) | `claude/project-thread-ggo8dt` | |
| [BLUE-065](BLUE-065.md) | RED-171, RED-172 (D273) | `claude/project-thread-ggo8dt` | |
| [BLUE-066](BLUE-066.md) | RED-173 (D275) | `claude/project-thread-ggo8dt` | |
| [BLUE-067](BLUE-067.md) | RED-174, RED-175 (D277) | `claude/project-thread-ggo8dt` | |
| [BLUE-068](BLUE-068.md) | RED-176 (D279) | `claude/project-thread-ggo8dt` | |
| [BLUE-069](BLUE-069.md) | RED-177 (D281) | `claude/project-thread-ggo8dt` | |
| [BLUE-070](BLUE-070.md) | RED-178 (D283) | `claude/project-thread-ggo8dt` | |
| [BLUE-071](BLUE-071.md) | RED-179 (D285) | `claude/project-thread-ggo8dt` | |
| [BLUE-072](BLUE-072.md) | RED-180 (D287) | `claude/project-thread-ggo8dt` | |
| [BLUE-073](BLUE-073.md) | RED-181 (D289) | `claude/project-thread-ggo8dt` | |
| [BLUE-074](BLUE-074.md) | RED-182 (D291) | `claude/project-thread-ggo8dt` | |
| [BLUE-075](BLUE-075.md) | RED-183 (D293) | `claude/project-thread-ggo8dt` | |
| [BLUE-076](BLUE-076.md) | RED-184 (D295) | `claude/project-thread-ggo8dt` | |
| [BLUE-077](BLUE-077.md) | RED-185 (D297) | `claude/project-thread-ggo8dt` | |
| [BLUE-078](BLUE-078.md) | RED-186 (D298) | `claude/project-thread-ggo8dt` | |
| [BLUE-079](BLUE-079.md) | RED-187 (D300) | `claude/project-thread-ggo8dt` | |
| [BLUE-080](BLUE-080.md) | RED-190 (D317) | `claude/project-thread-ggo8dt` | |
| [BLUE-081](BLUE-081.md) | RED-191 (D321) | `claude/project-thread-ggo8dt` | |
| [BLUE-082](BLUE-082.md) | RED-192 (D324) | `claude/project-thread-ggo8dt` | |
| [BLUE-083](BLUE-083.md) | RED-193 (D326) | `claude/project-thread-ggo8dt` | |
| [BLUE-084](BLUE-084.md) | RED-194 (D332) | `claude/project-thread-ggo8dt` | |
| [BLUE-085](BLUE-085.md) | RED-195 (D334) | `claude/project-thread-ggo8dt` | |
| [BLUE-086](BLUE-086.md) | RED-196 (D336) | `claude/project-thread-ggo8dt` | |
| [BLUE-087](BLUE-087.md) | RED-197 (D338) | `claude/project-thread-ggo8dt` | |
| [BLUE-088](BLUE-088.md) | RED-198 (D341) | `claude/project-thread-ggo8dt` | |
| [BLUE-089](BLUE-089.md) | RED-200, RED-201 (D343) | `claude/project-thread-ggo8dt` | |
| [BLUE-090](BLUE-090.md) | RED-202 (D345) | `claude/project-thread-ggo8dt` | |
| [BLUE-091](BLUE-091.md) | RED-203, RED-204 (D348) | `claude/project-thread-ggo8dt` | |
| [BLUE-092](BLUE-092.md) | RED-205 (D350) | `claude/project-thread-q8wxy9` | |
| [BLUE-093](BLUE-093.md) | RED-206 (D352) | `claude/project-thread-q8wxy9` | |
| [BLUE-094](BLUE-094.md) | RED-209 (D359) | `claude/project-thread-h0luti` | |
| [BLUE-095](BLUE-095.md) | RED-210 (D363) | `claude/project-thread-h0luti` | |
| [BLUE-096](BLUE-096.md) | RED-211 (D366) | `claude/project-thread-h0luti` | |
| [BLUE-097](BLUE-097.md) | RED-213, RED-214 (D376) | `claude/project-thread-h0luti` | |
| [BLUE-098](BLUE-098.md) | RED-216 (D398) | `claude/project-thread-h0luti` | |
| [BLUE-099](BLUE-099.md) | RED-218 (D435) | `claude/project-thread-fn4qce` | |
| [BLUE-100](BLUE-100.md) | RED-221 (D511) | `claude/project-thread-fn4qce` | |
| [BLUE-101](BLUE-101.md) | RED-222 (D521) | `claude/project-thread-fn4qce` | |
| [BLUE-102](BLUE-102.md) | RED-223 (D598) | `claude/project-thread-cvebc8` | |
| [BLUE-103](BLUE-103.md) | RED-225 (D601) | `claude/project-thread-cvebc8` | |
| [BLUE-104](BLUE-104.md) | RED-226 (D603) | `claude/project-thread-cvebc8` | |
| [BLUE-105](BLUE-105.md) | RED-227 (D606) | `claude/project-thread-cvebc8` | |
| [BLUE-106](BLUE-106.md) | RED-228 (D608) | `claude/project-thread-cvebc8` | |
| [BLUE-107](BLUE-107.md) | RED-229 (D611) | `claude/project-thread-lvcoq8` | |
| [BLUE-108](BLUE-108.md) | RED-230 (D611) | `claude/project-thread-lvcoq8` | |
| [BLUE-109](BLUE-109.md) | RED-231 (D614) | `claude/project-thread-lvcoq8` | |
| [BLUE-110](BLUE-110.md) | RED-232 (D616) | `claude/project-thread-lvcoq8` | |
| [BLUE-111](BLUE-111.md) | RED-233 (D618) | `claude/project-thread-lvcoq8` | |
| [BLUE-112](BLUE-112.md) | RED-234 (D620) | `claude/project-thread-lvcoq8` | |
| [BLUE-113](BLUE-113.md) | RED-235, W-79 (D622) | `claude/project-thread-lvcoq8` | |
| [BLUE-114](BLUE-114.md) | RED-236 (D624) | `claude/project-thread-lvcoq8` | |
| [BLUE-115](BLUE-115.md) | RED-237 (D626) | `claude/project-thread-lvcoq8` | |
| [BLUE-116](BLUE-116.md) | RED-238 (D629) | `claude/project-thread-lvcoq8` | |
