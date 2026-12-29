package p2p

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
)

// Black's R35 D note (D312): only the first reply to an open batch or
// layers ask is free of the request budget; a second with the same
// request id, or a reply to no open ask, is charged as any request.
func TestOnlyTheFirstReplyClaimsAnAsk(t *testing.T) {
	rid := hash.Hash{1}
	p := &peer{
		batchAsks: map[hash.Hash]batchAsk{rid: {at: time.Now()}},
		layerAsks: map[hash.Hash]*layerAsk{rid: {at: time.Now()}},
	}
	if !p.claimBatchAsk(rid) || p.claimBatchAsk(rid) {
		t.Fatal("a batch ask claimed other than once")
	}
	if !p.claimLayerAsk(rid) || p.claimLayerAsk(rid) {
		t.Fatal("a layers ask claimed other than once")
	}
	if p.claimBatchAsk(hash.Hash{2}) || p.claimLayerAsk(hash.Hash{2}) {
		t.Fatal("a reply to no open ask claimed one")
	}
}
