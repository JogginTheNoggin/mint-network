package p2p

import (
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// Batch scopes (S6-25, S6-26, D323). Inside a node a scope stays in the
// four-field form: a batch followed is each of its pools. On the wire,
// in a five-field list (a hello's scope list, D314, or a direct
// discovery reply, D319), the pools that make up a whole batch go as one
// batch scope, and a batch scope read from a peer is taken as each pool
// of that batch this node knows; one of a batch not known here is left
// out, as before. So a peer following one batch is ranked, slotted and
// listed for that batch's pools only.

// batchKey names one batch of one series.
type batchKey struct{ issuer, series, batch hash.Hash }

// joinBatches returns ss with the pool scopes that cover a whole batch
// replaced by that batch's scope, the first of them standing in its
// place; anything else is kept as it is, in order.
func (h *Host) joinBatches(ss []wire.Section5) []wire.Section5 {
	got := map[batchKey]map[hash.Hash]bool{}
	for _, s := range ss {
		if s.Depth == 4 {
			k := batchKey{s.Issuer, s.Series, s.Batch}
			if got[k] == nil {
				got[k] = map[hash.Hash]bool{}
			}
			got[k][s.Pool] = true
		}
	}
	// A batch is whole when this node follows as many of its pools as it
	// has: each pool scope here names its own batch, and each is named
	// once, so the counts alone tell, with no pool id worked out (C22,
	// D325).
	whole := map[batchKey]bool{}
	for k, pools := range got {
		hd, ok := h.n.Engine().Versions(k.series)
		if !ok {
			continue
		}
		n, ok := hd.PoolCount(k.batch)
		whole[k] = ok && n > 1 && uint64(len(pools)) == n
	}
	out := make([]wire.Section5, 0, len(ss))
	done := map[batchKey]bool{}
	for _, s := range ss {
		k := batchKey{s.Issuer, s.Series, s.Batch}
		if s.Depth == 4 && whole[k] {
			if !done[k] {
				done[k] = true
				out = append(out, wire.BatchSection5(k.issuer, k.series, k.batch))
			}
			continue
		}
		out = append(out, s)
	}
	return out
}

// splitBatches returns a five-field list read from a peer in the
// four-field form: each batch scope as the pool scopes of that batch
// known here (none for a batch not known), the rest as To4 gives them.
// Each scope returned is taken from *left, the scopes the request may
// still keep, shared by every list of one reply (RED-192, D324); once it
// is spent the rest are left out. A batch named more than once in the
// list is split once, and its pools are read once.
func (h *Host) splitBatches(ss []wire.Section5, left *int, stand bool) []wire.Section {
	var out []wire.Section
	split := map[batchKey]bool{}
	for _, s := range ss {
		if *left <= 0 {
			break
		}
		if s4, ok := s.To4(); ok {
			out = append(out, s4)
			*left--
			continue
		}
		k := batchKey{s.Issuer, s.Series, s.Batch}
		if split[k] {
			continue // split already: the same pools again add nothing
		}
		split[k] = true
		hd, ok := h.n.Engine().Versions(s.Series)
		var count uint64
		if ok {
			count, ok = hd.PoolCount(s.Batch)
		}
		if !ok {
			// A batch not known here yet, in the replier's own list
			// (stand): a part not yet known, kept so the peer is kept as
			// partial until the batch comes and a ping splits it (W-49,
			// D325). A listed peer's is left out, as before.
			if stand {
				out = append(out, pendingBatch(s))
				*left--
			}
			continue
		}
		// Paged within what is left, so a batch of any size costs only
		// the scopes kept (C22, D325).
		for from := uint64(0); from < count && *left > 0; {
			page := hd.PoolIDsAt(s.Batch, from, uint64(min(*left, splitPage)))
			if len(page) == 0 {
				break
			}
			for _, pid := range page {
				out = append(out, wire.Section{Depth: 3, Issuer: s.Issuer, Series: s.Series, Pool: pid})
			}
			*left -= len(page)
			from += uint64(len(page))
		}
	}
	return out
}

// splitPage is the most pool ids worked out at once when a batch scope
// is split.
const splitPage = 4096

// pendingBatch is the stand-in for a batch scope whose batch is not
// known here: a pool scope whose pool id is the batch id. No pool has a
// batch's id, so it covers none of the series' pools and only makes the
// peer partial for the series; it is never learned into the book or
// listed to others (W-49, D325).
func pendingBatch(s wire.Section5) wire.Section {
	return wire.Section{Depth: 3, Issuer: s.Issuer, Series: s.Series, Pool: s.Batch}
}

// pendingOf returns the batch ids whose stand-ins ss holds, of the batch
// scopes in s5, the list ss was split from; nil when there are none. The
// pool ids of ss are put in a set once, so the cost is linear in both
// lists, not their product (RED-193, D326).
func pendingOf(ss []wire.Section, s5 []wire.Section5) map[hash.Hash]bool {
	var batches map[hash.Hash]bool
	for _, b := range s5 {
		if b.Depth == 3 {
			if batches == nil {
				batches = map[hash.Hash]bool{}
			}
			batches[b.Batch] = true
		}
	}
	if batches == nil {
		return nil
	}
	var out map[hash.Hash]bool
	for _, s := range ss {
		if s.Depth == 3 && batches[s.Pool] {
			if out == nil {
				out = map[hash.Hash]bool{}
			}
			out[s.Pool] = true
		}
	}
	return out
}

// withoutPending returns ss without pendingBatch stand-ins (a pool id that is a
// batch id named in five, the list ss was split from), for the book.
func withoutPending(ss []wire.Section, s5 []wire.Section5) []wire.Section {
	pend := map[hash.Hash]bool{}
	for _, s := range s5 {
		if s.Depth == 3 {
			pend[s.Batch] = true
		}
	}
	if len(pend) == 0 {
		return ss
	}
	out := ss[:0:0]
	for _, s := range ss {
		if !(s.Depth == 3 && pend[s.Pool]) {
			out = append(out, s)
		}
	}
	return out
}

// askPending asks p, by id (kind 4, AskReleases), for each batch it
// follows that is not known here (pend, the stand-ins of its parts), so
// the release comes from the peer that named it and the next ping splits
// the batch into its pools (W-49, D325). An ask still open is not sent
// again; the answer is taken as asked for (answersAsk) and the ask is
// forgotten once the batch is held (walkChild) or after 4×askTTL,
// uncharged either way.
func (h *Host) askPending(p *peer, s wire.Section, pend map[hash.Hash]bool) {
	if len(pend) == 0 {
		return
	}
	now := time.Now()
	var hs []hash.Hash
	p.mu.Lock()
	if p.gone {
		p.mu.Unlock()
		return
	}
	for bid := range pend {
		k := askKey{wire.AskReleases, bid}
		if _, asked := p.asked[k]; asked || len(p.asked) >= maxAsked {
			continue
		}
		if p.asked == nil {
			p.asked = make(map[askKey]time.Time)
		}
		p.asked[k] = now
		p.askedN[k.kind]++
		hs = append(hs, bid)
	}
	if len(hs) > 0 {
		p.lastBatchAsk = now
		p.answerCredit = min(p.answerCredit+askReleases*len(hs), answerCap)
	}
	p.mu.Unlock()
	for len(hs) > 0 {
		n := min(len(hs), wire.MaxAskHashes)
		m := wire.Message{Body: wire.CreditAsk{Kind: wire.AskReleases, Hashes: hs[:n]}.Encode()}
		m.Type, m.Section = wire.TypeCreditAsk, wire.SeriesSection(s.Issuer, s.Series)
		p.send(m)
		hs = hs[n:]
	}
}
