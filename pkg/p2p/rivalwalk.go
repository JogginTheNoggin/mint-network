package p2p

import (
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// Walking a version back (C16, D280). A batch-of answer walks back at
// most askReleases releases, to the answerer's running chain. A version
// forked deeper than that below what this node holds comes with its
// oldest answered release waiting for a previous batch held in no version
// (node.ErrRivalWaiting), and the items of its pools would stay Unknown.
// So a rival release that waits while a batch-of ask to the peer is fresh
// is kept, and the peer is asked for its previous batch by id (kind 4,
// AskReleases), whose answer walks back askReleases more. The walk goes on
// until a release's previous batch is held; then each kept release is
// taken in after the one it names. While the walk is answered, the items
// that wait on the version are not charged; once the peer leaves a walk
// ask unanswered for askTTL they are, as any waiting item (C16.2).
//
// The releases kept are bounded per peer (walkMax, walkBytesMax) and
// dropped 4×askTTL after the last walk ask. A version deeper than walkMax
// still reaches the node by the releases every peer sends on connect,
// each after the one it builds on.

const (
	walkMax      = 4096
	walkBytesMax = 16 << 20
)

// walked is one release kept while a version is walked back.
type walked struct {
	r    series.Release
	id   hash.Hash
	size int
}

// walkingLocked reports whether a walk ask to p is fresh, with p.mu held.
// A walk this node stopped by its own bounds (walkMax, walkBytesMax,
// maxAsked) counts as fresh until the releases it kept expire, 4×askTTL
// after its last ask: the peer is not charged for a walk this node did
// not go on with (D282, Black's Round 18 note).
func (p *peer) walkingLocked(now time.Time) bool {
	if p.lastWalk.IsZero() {
		return false
	}
	age := now.Sub(p.lastWalk)
	return age < askTTL || (p.walkStopped && age < 4*askTTL)
}

// walkBack keeps r, a rival release from p whose previous batch is held in
// no version, and asks p for that batch unless a kept release is it or it
// was asked already. bid is r's batch id.
func (h *Host) walkBack(p *peer, r series.Release, bid hash.Hash, now time.Time) {
	size := len(r.Encode())
	prev := r.Batch.Previous
	k := askKey{wire.AskReleases, prev}
	p.mu.Lock()
	if p.gone {
		p.mu.Unlock()
		return // disconnected: nothing kept or asked (RED-178)
	}
	if !p.lastWalk.IsZero() && now.Sub(p.lastWalk) >= 4*askTTL {
		p.walk, p.walkIDs, p.walkBytes, p.walkStopped = nil, nil, 0, false
	}
	if p.walk == nil {
		p.walk, p.walkIDs = make(map[hash.Hash]walked), make(map[hash.Hash]struct{})
	}
	_, dup := p.walkIDs[bid]
	if !dup && (len(p.walk) >= walkMax || p.walkBytes+size > walkBytesMax) {
		p.walkStopped = true // not kept: this node's bound, not the peer's silence
	}
	if !dup && len(p.walk) < walkMax && p.walkBytes+size <= walkBytesMax {
		if _, taken := p.walk[prev]; !taken {
			p.walk[prev] = walked{r, bid, size}
			p.walkIDs[bid] = struct{}{}
			p.walkBytes += size
		}
	}
	_, prevKept := p.walkIDs[prev]
	_, asked := p.asked[k]
	ask := !prevKept && !asked && len(p.asked) < maxAsked
	if !prevKept && !asked && !ask {
		p.walkStopped = true // no room to ask: this node's bound
	}
	if ask {
		if p.asked == nil {
			p.asked = make(map[askKey]time.Time)
		}
		p.asked[k] = now
		p.askedN[k.kind]++
		p.lastWalk, p.lastBatchAsk = now, now
		p.answerCredit = min(p.answerCredit+askReleases, answerCap)
	}
	p.mu.Unlock()
	if ask {
		m := wire.Message{Body: wire.CreditAsk{Kind: wire.AskReleases, Hashes: []hash.Hash{prev}}.Encode()}
		m.Type, m.Section = wire.TypeCreditAsk, wire.SeriesSection(h.issuers[r.Batch.Series], r.Batch.Series)
		p.send(m)
	}
}

// walkChild returns, and forgets, the release kept from p that names
// batch bid as its previous, now that bid is held; and forgets the walk
// ask for bid.
func (p *peer) walkChild(bid hash.Hash) *series.Release {
	p.mu.Lock()
	defer p.mu.Unlock()
	if k := (askKey{wire.AskReleases, bid}); p.asked != nil {
		if _, ok := p.asked[k]; ok {
			p.unask(k)
		}
	}
	c, ok := p.walk[bid]
	if !ok {
		return nil
	}
	delete(p.walk, bid)
	delete(p.walkIDs, c.id)
	p.walkBytes -= c.size
	return &c.r
}
