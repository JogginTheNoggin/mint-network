package p2p

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// ORANGE-076 P2 (D286) matched an unmarked release to the batch-of asks
// open by its pools. Since the retire plan's step 3 (D516) every kept
// peer marks its answers, so an unmarked release holding a pool asked of
// the peer is a push (D284): only a batch a walk asked for by id, or one
// the peer marked, is an answer, and the mark is read once.
func TestAnswersAskOnlyWalkedOrMarked(t *testing.T) {
	now := time.Now()
	p := &peer{asked: make(map[askKey]time.Time), answers: make(map[hash.Hash]time.Time)}
	for i := 0; i < 4; i++ {
		p.asked[askKey{wire.AskBatchOf, hash.Hash{byte(i), 1}}] = now
		p.askedN[wire.AskBatchOf]++
	}
	pushed, walked, marked, stale := hash.Hash{9}, hash.Hash{8}, hash.Hash{7}, hash.Hash{6}
	p.asked[askKey{wire.AskReleases, walked}] = now
	p.answers[marked] = now
	p.answers[stale] = now.Add(-5 * askTTL)
	if p.answersAsk(pushed, now) {
		t.Fatal("an unmarked release with batch-of asks open was an answer")
	}
	if !p.answersAsk(walked, now) {
		t.Fatal("the batch a walk asked for was not an answer")
	}
	if !p.answersAsk(marked, now) {
		t.Fatal("a marked release was not an answer")
	}
	if p.answersAsk(marked, now) {
		t.Fatal("a mark was read twice")
	}
	if p.answersAsk(stale, now) {
		t.Fatal("a mark older than 4×askTTL counted")
	}
}
