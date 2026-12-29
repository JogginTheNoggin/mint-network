#!/usr/bin/env bash
# check-decisions.sh checks the decisions record after an archive move
# (AGENTS.md "Milestone end: archive and fresh threads", P5):
#
#   1. every number D1 to D<max> is the heading of exactly one entry
#      ("### Dn. ...") across docs/decisions.md and docs/archive/decisions/;
#   2. every Markdown link in the repo to docs/decisions.md#... or
#      docs/archive/decisions/<file>.md#... names a heading that exists
#      in that file (GitHub's anchor rules, ASCII headings);
#   3. with -base <ref>, every entry's text (heading to the line before the
#      next heading, trailing blank lines dropped) is the same as at <ref>,
#      wherever it lived then. Entries added after <ref> are not compared.
#
# Usage: scripts/check-decisions.sh [-max N] [-base REF]
# -max defaults to the highest number in the archive files. Run it from
# anywhere in the repo. It exits non-zero on any failure.
set -euo pipefail
export LC_ALL=C

max=""
base=""
while [ $# -gt 0 ]; do
	case "$1" in
	-max) max="$2"; shift 2 ;;
	-base) base="$2"; shift 2 ;;
	*) echo "usage: $0 [-max N] [-base REF]" >&2; exit 2 ;;
	esac
done

cd "$(git rev-parse --show-toplevel)"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
fail=0

# split <outdir>: reads Markdown on stdin and writes each entry to
# <outdir>/<n>; an entry ends at the next "## " or "### " heading.
split() {
	awk -v out="$1" '
	function flush() {
		if (n != "") {
			while (k > 0 && buf[k] == "") k--
			f = out "/" n
			if ((f in seen)) { print n > (out "/dup") }
			seen[f] = 1
			for (i = 1; i <= k; i++) print buf[i] > f
			close(f)
		}
		n = ""; k = 0
	}
	/^##+ / { flush() }
	/^### D[0-9]+\. / { n = substr($2, 2); sub(/\.$/, "", n) }
	n != "" { buf[++k] = $0 }
	END { flush() }'
}

files=(docs/decisions.md docs/archive/decisions/*.md)

# 1. Each number once.
mkdir "$tmp/now"
for f in "${files[@]}"; do
	grep -o '^### D[0-9]*\.' "$f" | sed 's/^### D//; s/\.$//'
done | sort -n > "$tmp/nums"
if [ -z "$max" ]; then
	max=$(cat docs/archive/decisions/*.md | grep -o '^### D[0-9]*\.' | sed 's/^### D//; s/\.$//' | sort -n | tail -1)
fi
dups=$(uniq -d "$tmp/nums" | tr '\n' ' ')
if [ -n "$dups" ]; then echo "FAIL: numbers found more than once: $dups"; fail=1; fi
missing=$(seq 1 "$max" | grep -vxF -f "$tmp/nums" | head -20 | tr '\n' ' ' || true)
if [ -n "$missing" ]; then echo "FAIL: numbers missing: $missing"; fail=1; fi
echo "numbers: D1 to D$max checked, $(wc -l < "$tmp/nums") entries in ${#files[@]} files"

# 2. Links resolve.
slugs() { grep '^#' "$1" | sed 's/^#* *//' | tr 'A-Z' 'a-z' | sed 's/[^a-z0-9 _-]//g; s/ /-/g'; }
links=0
while IFS=: read -r src line; do
	dir=$(dirname "$src")
	for l in $(grep -o '([^ ()]*\(decisions\.md\|archive/decisions/[a-z0-9-]*\.md\)#[^ ()]*)' <<<"$line"); do
		l=${l#(}; l=${l%)}
		target=${l%%#*}; anchor=${l#*#}
		case "$target" in /*) path=".$target" ;; *) path="$dir/$target" ;; esac
		path=$(realpath -m --relative-to=. "$path")
		links=$((links + 1))
		if [ ! -f "$path" ]; then echo "FAIL: $src: $l: no file $path"; fail=1; continue; fi
		cache="$tmp/slugs-$(tr '/' '_' <<<"$path")"
		[ -f "$cache" ] || slugs "$path" > "$cache"
		if ! grep -qxF -- "$anchor" "$cache"; then echo "FAIL: $src: $l: no heading"; fail=1; fi
	done
done < <(git grep -I --no-color -e 'decisions\.md#' -e 'archive/decisions/[a-z0-9-]*\.md#' -- '*.md')
echo "links: $links checked"

# 3. Text unchanged since <ref>.
if [ -n "$base" ]; then
	mkdir "$tmp/old"
	for f in $(git ls-tree --name-only "$base" docs/decisions.md docs/archive/decisions/); do
		git show "$base:$f" | split "$tmp/old"
	done
	for f in "${files[@]}"; do split "$tmp/now" < "$f"; done
	for o in "$tmp/old"/[0-9]*; do
		n=$(basename "$o")
		if [ ! -f "$tmp/now/$n" ]; then echo "FAIL: D$n was at $base and is gone"; fail=1; continue; fi
		if ! cmp -s "$o" "$tmp/now/$n"; then echo "FAIL: D$n's text changed since $base"; diff "$o" "$tmp/now/$n" | head -5; fail=1; fi
	done
	echo "text: $(ls "$tmp/old" | grep -c '^[0-9]') entries at $base compared"
fi

if [ "$fail" -ne 0 ]; then echo "check-decisions: FAIL"; exit 1; fi
echo "check-decisions: ok"
