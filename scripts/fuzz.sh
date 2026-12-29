#!/bin/sh
# Runs every fuzz target for a while each (default 10s; FUZZTIME=1m for
# longer). A failing input is saved under the package's testdata/fuzz,
# where it becomes a regression test: commit it with the fix.
#
# G26.4 (S9-14, D442): a target for every Credit-series decoder.
#   series (params)        pkg/series FuzzDecodeParams
#   batch and release      pkg/series FuzzDecodeRelease (also the body of
#                          wire types 14 and 19)
#   credit entry           pkg/credit FuzzDecode
#   pool entry             pkg/poolentry FuzzDecode
#   leveled layer          pkg/layer FuzzDecodeLeveled
#   head proof             pkg/poolentry FuzzCheckProof,
#                          pkg/rpc FuzzDecodeProof (proof files)
#   wire messages          pkg/wire FuzzDecode, FuzzBodies, FuzzCreditAsk,
#                          FuzzLeveled, FuzzBatch, FuzzBatchReply,
#                          FuzzWeightedBatchReply, FuzzCreditPart,
#                          FuzzLayersReply, FuzzWeightAsk, FuzzExtension,
#                          FuzzScopeList, FuzzSection5, FuzzScope5Header,
#                          FuzzDiscovery5Reply
set -eu
t=${FUZZTIME:-10s}
for pkg in $(go list ./...); do
	for f in $(go test -list '^Fuzz' "$pkg" | grep '^Fuzz' || true); do
		echo "== $pkg $f"
		go test "$pkg" -run '^$' -fuzz "^$f\$" -fuzztime "$t"
	done
done
