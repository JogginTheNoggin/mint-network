#!/usr/bin/env bash
# bench-ab.sh compares benchmarks of the working tree against a base
# commit with prebuilt test binaries, run in turn (new, old, new, old, ...)
# so machine noise falls on both alike. It prints the median ratio
# new/old per benchmark, slowest first, and marks those over the limit.
#
#   scripts/bench-ab.sh BASE PKG [PKG...]
#
#   BASE    a commit, branch or tag to compare against (e.g. origin/main)
#   PKG     Go packages, e.g. ./pkg/tally ./pkg/p2p
#
# Settings by environment: BENCH (benchmark regexp, default "."), ROUNDS
# (default 4), BENCHTIME (default 200ms), LIMIT (ratio to flag, default
# 1.25, the threshold at which Grey calls Orange).
set -euo pipefail
if [ $# -lt 2 ]; then
	sed -n '2,15p' "$0" | sed 's/^# \{0,1\}//'
	exit 2
fi
base=$1
shift
bench=${BENCH:-.}
rounds=${ROUNDS:-4}
benchtime=${BENCHTIME:-200ms}
limit=${LIMIT:-1.25}
root=$(git rev-parse --show-toplevel)
work=$(mktemp -d)
trap 'git -C "$root" worktree remove --force "$work/base" >/dev/null 2>&1 || true; rm -rf "$work"' EXIT
git -C "$root" worktree add --detach "$work/base" "$base" >/dev/null 2>&1
names=()
for pkg in "$@"; do
	n=$(echo "$pkg" | tr -c 'A-Za-z0-9\n' '_')
	(cd "$root" && go test -c -o "$work/new-$n.test" "$pkg")
	(cd "$work/base" && go test -c -o "$work/old-$n.test" "$pkg")
	names+=("$n:$pkg")
done
out=$work/ab.txt
: >"$out"
for ((i = 0; i < rounds; i++)); do
	for v in new old; do
		for e in "${names[@]}"; do
			n=${e%%:*}
			pkg=${e#*:}
			[ -x "$work/$v-$n.test" ] || continue
			# Each binary runs from its package's directory, as go test does.
			dir=$root/${pkg#./}
			[ "$v" = old ] && dir=$work/base/${pkg#./}
			(cd "$dir" && "$work/$v-$n.test" -test.run '^$' -test.bench "$bench" -test.benchtime "$benchtime") |
				sed -n "s/^\(Benchmark[^ \t]*\)[ \t]\+[0-9]\+[ \t]\+\([0-9.]\+\) ns\/op.*/$v \1 \2/p" >>"$out"
		done
	done
done
awk -v limit="$limit" '
	{ v[$1 SUBSEP $2] = v[$1 SUBSEP $2] " " $3; names[$2] = 1 }
	function median(s,   a, n, i, j, t) {
		n = split(s, a, " ")
		for (i = 1; i <= n; i++) for (j = i + 1; j <= n; j++) if (a[j] < a[i]) { t = a[i]; a[i] = a[j]; a[j] = t }
		return n % 2 ? a[(n + 1) / 2] : (a[n / 2] + a[n / 2 + 1]) / 2
	}
	END {
		for (k in names) {
			if (!((("new") SUBSEP k) in v) || !((("old") SUBSEP k) in v)) continue
			r = median(v["new" SUBSEP k]) / median(v["old" SUBSEP k])
			printf "%5.2f %s%s\n", r, k, (r > limit ? "  <-- over " limit : "")
		}
	}' "$out" | sort -rn
