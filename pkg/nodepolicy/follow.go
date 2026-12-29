package nodepolicy

import (
	"fmt"
	"math"
	"slices"
	"sort"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
)

// MaxSections is the number of separate sections a node may announce as
// what it follows (a whole series is one, each pool of a series followed
// by pools is one): the wire's limit on a follow request. A change to the
// follow list that would need more is refused when it is made, not at the
// next start (RED-050, D154). It limits how a follow list is written, not
// what a node can follow: a whole series is one section, and Except takes
// pools off it. Batches followed by number share what the other sections
// leave of it inside the node, whatever versions it selects (RED-217,
// D427).
const MaxSections = engine.MaxSections

// AddFollow adds what f names to the follow list, merging it with what is
// already there into one entry per series (joinFollow): an issuer once, a
// whole series in place of any parts of it, pools, batches and credits of
// a series together. The series must be listed in Series.
func (p *Policy) AddFollow(f Follow) error {
	if err := p.checkFollow(f); err != nil {
		return err
	}
	if f.Issuer != nil {
		for _, g := range p.Follow {
			if g.Issuer != nil && *g.Issuer == *f.Issuer {
				return nil
			}
		}
		p.Follow = append(p.Follow, Follow{Issuer: f.Issuer})
		return nil
	}
	s, _ := p.series(*f.Series)
	merged := normalFollow(f)
	for _, g := range p.Follow {
		if g.Series != nil && *g.Series == *f.Series {
			merged = joinFollow(g, merged, s)
		}
	}
	return p.setFollow(append(p.without(*f.Series), merged))
}

// RemoveFollow takes what f names off the follow list. An issuer or whole
// series comes off entirely. Pools come off a series: off its list, or,
// when it is followed whole, onto its Except list, so all but a few pools
// of a large series stays one entry (RED-050, D154); when fewer pools are
// left than are taken off, the pools left are listed instead, but never
// for a series that grows (RED-072). Batches come off the batches listed,
// or, from a series followed whole, their pools go onto Except (S7-01). Credits come off the
// credits listed; a credit followed only through its pool cannot be taken off
// alone, since a credit is checked with its whole pool, nor a pool followed
// only through its batch.
func (p *Policy) RemoveFollow(f Follow) error {
	if err := p.checkFollow(f); err != nil {
		return err
	}
	if len(f.Except) > 0 {
		return fmt.Errorf("%w: a removal names pools, batches or credits, not except", ErrInvalid)
	}
	switch {
	case f.Issuer != nil:
		var keep []Follow
		for _, g := range p.Follow {
			if g.Issuer == nil || *g.Issuer != *f.Issuer {
				keep = append(keep, g)
			}
		}
		p.Follow = keep
		return nil
	case len(f.Pools) == 0 && len(f.Batches) == 0 && len(f.Credits) == 0:
		p.Follow = p.without(*f.Series)
		return nil
	}
	s, err := p.series(*f.Series)
	if err != nil {
		return err
	}
	var cur Follow
	found := false
	for _, g := range p.Follow {
		if g.Series != nil && *g.Series == *f.Series {
			if !found {
				cur, found = normalFollow(g), true
			} else {
				cur = joinFollow(cur, g, s)
			}
		}
	}
	if !found {
		return nil
	}
	if wholeFollow(cur) {
		except := map[uint64]bool{}
		for _, k := range cur.Except {
			except[k] = true
		}
		for _, m := range f.Credits {
			if k := s.PoolOf(m); !except[k] {
				return fmt.Errorf("%w: credit %d is followed through pool %d; unfollow the pool", ErrInvalid, m, k)
			}
		}
		off := append([]uint64(nil), f.Pools...)
		// A batch's pools go onto Except, at most MaxSections of them in
		// one removal, counted before any is listed and listed by count,
		// so a batch of millions of pools, or one ending at the last pool
		// id, is refused at once instead of listed (RED-205).
		var listed uint64
		for _, b := range union(nil, f.Batches) {
			lo, n, ok := BatchSpan(s, b)
			if !ok {
				return fmt.Errorf("%w: batch %d is not known at this node yet, and a whole series follows it once it is; unfollow its pools when it is released", ErrInvalid, b)
			}
			if n > MaxSections-listed {
				return fmt.Errorf("%w: batch %d holds %d pools, and at most %d can be taken off a whole series at once: unfollow the series and follow the batches or pools you want, or keep following it whole", ErrInvalid, b, n, MaxSections)
			}
			listed += n
			for i := uint64(0); i < n; i++ {
				off = append(off, lo+i)
			}
		}
		cur.Except = union(cur.Except, off)
		rest := p.without(*f.Series)
		left := s.PoolCount() - uint64(len(cur.Except))
		switch {
		case s.Grows():
			// A series that grows: a whole follow takes the pools of
			// every later batch too, and a list of the pools left would
			// not, so it stays whole with its exceptions (RED-072).
			rest = append(rest, cur)
		case left == 0:
		case left <= uint64(len(cur.Except)):
			// The shorter form: the pools left, listed.
			out := Follow{Series: cur.Series}
			ex := map[uint64]bool{}
			for _, k := range cur.Except {
				ex[k] = true
			}
			for k := uint64(0); k < s.PoolCount(); k++ {
				if !ex[k] {
					out.Pools = append(out.Pools, k)
				}
			}
			rest = append(rest, out)
		default:
			rest = append(rest, cur)
		}
		return p.setFollow(rest)
	}
	cur.Pools = minus(cur.Pools, f.Pools)
	cur.Batches = minus(cur.Batches, f.Batches)
	cur.Credits = minus(cur.Credits, f.Credits)
	for _, k := range f.Pools {
		if b, ok := s.BatchOfPool(k); ok && slices.Contains(cur.Batches, b.Serial) {
			return fmt.Errorf("%w: pool %d is followed through batch %d; unfollow the batch", ErrInvalid, k, b.Serial)
		}
	}
	for _, m := range f.Credits {
		k := s.PoolOf(m)
		for _, q := range cur.Pools {
			if q == k {
				return fmt.Errorf("%w: credit %d is followed through pool %d; unfollow the pool", ErrInvalid, m, k)
			}
		}
		if b, ok := s.BatchOfPool(k); ok && slices.Contains(cur.Batches, b.Serial) {
			return fmt.Errorf("%w: credit %d is followed through batch %d; unfollow the batch", ErrInvalid, m, b.Serial)
		}
	}
	rest := p.without(*f.Series)
	if len(cur.Pools) > 0 || len(cur.Batches) > 0 || len(cur.Credits) > 0 {
		rest = append(rest, cur)
	}
	return p.setFollow(rest)
}

// ReplaceFollow puts f in place of whatever the follow list holds for
// f's series: its pools and credits, the whole series when f names none, or
// the whole series but Except. It is one change, so a node that applies
// it never has the series off its list in between (GUI-018, D139).
func (p *Policy) ReplaceFollow(f Follow) error {
	if f.Series == nil || f.Issuer != nil {
		return fmt.Errorf("%w: a replace names a series and no issuer", ErrInvalid)
	}
	if err := p.checkFollow(f); err != nil {
		return err
	}
	return p.setFollow(append(p.without(*f.Series), normalFollow(f)))
}

// addFollows adds every entry of fs as AddFollow does, in time linear in
// the entries: look finds a listed series by id without building every
// series again, and the follow list is indexed once (RED-044, D150). The
// result follows what AddFollow one by one would, except that an entry it
// changes keeps its place instead of moving to the end. On an error p is
// unchanged.
func (p *Policy) addFollows(fs []Follow, look func(hash.Hash) (*series.Series, error)) error {
	for _, f := range fs {
		if err := checkFollowIn(f, look); err != nil {
			return err
		}
	}
	out := make([]Follow, 0, len(p.Follow)+len(fs))
	issuers := map[hash.Hash]bool{}
	at := map[hash.Hash]int{}
	add := func(f Follow) {
		if f.Issuer != nil {
			if !issuers[*f.Issuer] {
				issuers[*f.Issuer] = true
				out = append(out, Follow{Issuer: f.Issuer})
			}
			return
		}
		i, ok := at[*f.Series]
		if !ok {
			at[*f.Series] = len(out)
			out = append(out, normalFollow(f))
			return
		}
		s, _ := look(*f.Series)
		out[i] = joinFollow(out[i], f, s)
	}
	for _, f := range p.Follow {
		add(f)
	}
	for _, f := range fs {
		add(f)
	}
	return p.setFollowWith(out, look)
}

// wholeFollow reports whether f follows its series whole, but for Except.
func wholeFollow(f Follow) bool {
	return f.Series != nil && len(f.Pools) == 0 && len(f.Batches) == 0 && len(f.Credits) == 0
}

// batchPools returns the first and last pool of batch b of s, when s
// knows the batch (S7-01).
func batchPools(s *series.Series, b uint64) (lo, hi uint64, ok bool) {
	if s == nil {
		return 0, 0, false
	}
	r, ok := s.ReleaseOf(b)
	if !ok {
		return 0, 0, false
	}
	return r.Batch.StartPool, r.Batch.EndPool, true
}

// BatchSpan returns the first pool of batch b of s and how many pools
// the batch holds, when s knows the batch (S7-01). The count saturates at
// the largest uint64 for a batch spanning every pool id. A loop over a
// batch's pools runs by this count, checked first, never by k <= last,
// which never ends for a batch ending at the last pool id (RED-205).
func BatchSpan(s *series.Series, b uint64) (first, n uint64, ok bool) {
	lo, hi, ok := batchPools(s, b)
	if !ok {
		return 0, 0, false
	}
	n = hi - lo + 1
	if n == 0 {
		n = math.MaxUint64
	}
	return lo, n, true
}

// addSat adds a and b, saturating at the largest uint64.
func addSat(a, b uint64) uint64 {
	if a > math.MaxUint64-b {
		return math.MaxUint64
	}
	return a + b
}

// batchRanges holds the pool ranges of the released batches a follow
// names, sorted, so a pool is matched to them without listing their
// pools (RED-205). Batches of a series never overlap.
type batchRanges []struct{ lo, hi uint64 }

func rangesOf(s *series.Series, batches []uint64) (r batchRanges, waiting uint64) {
	for _, b := range union(nil, batches) {
		lo, hi, ok := batchPools(s, b)
		if !ok {
			waiting++
			continue
		}
		r = append(r, struct{ lo, hi uint64 }{lo, hi})
	}
	sort.Slice(r, func(i, j int) bool { return r[i].lo < r[j].lo })
	return r, waiting
}

func (r batchRanges) has(k uint64) bool {
	i := sort.Search(len(r), func(i int) bool { return r[i].hi >= k })
	return i < len(r) && r[i].lo <= k
}

// size is the pools r covers, saturated.
func (r batchRanges) size() uint64 {
	var n uint64
	for _, x := range r {
		c := x.hi - x.lo + 1
		if c == 0 {
			c = math.MaxUint64
		}
		n = addSat(n, c)
	}
	return n
}

// partsPools counts the separate pools a follow by parts names, as the
// node follows them: each pool listed, the pool of each credit, and every
// pool of each released batch, counted from the batch's range, not
// listed (RED-205). waiting is the batches named and not released yet.
// With s nil (a series not listed) only the pools listed count.
func partsPools(f Follow, s *series.Series) (n, waiting uint64) {
	pools := map[uint64]bool{}
	for _, k := range f.Pools {
		pools[k] = true
	}
	if s == nil {
		return uint64(len(pools)), 0
	}
	for _, m := range f.Credits {
		pools[s.PoolOf(m)] = true
	}
	r, waiting := rangesOf(s, f.Batches)
	n = r.size()
	for k := range pools {
		if !r.has(k) {
			n = addSat(n, 1)
		}
	}
	return n, waiting
}

// normalFollow returns f with its lists sorted and without repeats.
func normalFollow(f Follow) Follow {
	if f.Issuer != nil {
		return Follow{Issuer: f.Issuer}
	}
	return Follow{Series: f.Series, Pools: union(nil, f.Pools), Batches: union(nil, f.Batches), Credits: union(nil, f.Credits), Except: union(nil, f.Except)}
}

// joinFollow returns the follow of series s that follows every pool,
// batch and credit that a or b follows. A credit or batch of a pool taken
// off a whole series puts the pool back, as the engine follows a credit
// with its whole pool, and a batch as each of its pools (S7-01).
func joinFollow(a, b Follow, s *series.Series) Follow {
	a, b = normalFollow(a), normalFollow(b)
	out := Follow{Series: a.Series}
	switch {
	case wholeFollow(a) && wholeFollow(b):
		out.Except = intersect(a.Except, b.Except)
	case wholeFollow(a) || wholeFollow(b):
		w, parts := a, b
		if wholeFollow(b) {
			w, parts = b, a
		}
		back := append([]uint64(nil), parts.Pools...)
		for _, m := range parts.Credits {
			back = append(back, s.PoolOf(m))
		}
		// A batch's pools come off Except by its range, not listed
		// pool by pool (RED-205).
		r, _ := rangesOf(s, parts.Batches)
		for _, k := range minus(w.Except, back) {
			if !r.has(k) {
				out.Except = append(out.Except, k)
			}
		}
	default:
		out.Pools, out.Batches, out.Credits = union(a.Pools, b.Pools), union(a.Batches, b.Batches), union(a.Credits, b.Credits)
	}
	return normalFollow(out)
}

// setFollow sets the follow list if it needs no more than MaxSections
// sections, and leaves p unchanged otherwise.
func (p *Policy) setFollow(fs []Follow) error { return p.setFollowWith(fs, p.series) }

func (p *Policy) setFollowWith(fs []Follow, look func(hash.Hash) (*series.Series, error)) error {
	var n uint64
	for _, f := range fs {
		switch {
		case f.Issuer != nil:
			for _, si := range p.Series {
				if si.Params.AllowIssuer && si.Params.Issuer == *f.Issuer {
					n++
				}
			}
		case wholeFollow(f):
			n++
		default:
			var s *series.Series
			if len(f.Credits) > 0 || len(f.Batches) > 0 {
				s, _ = look(*f.Series)
			}
			// A batch is its pools inside the node (D323), counted from
			// its range (RED-205); one not released yet counts as one
			// until it is.
			c, waiting := partsPools(f, s)
			n = addSat(n, addSat(c, waiting))
		}
	}
	if n > MaxSections {
		return fmt.Errorf("%w: the follow list would need %d separate sections, and a node announces at most %d: follow the whole series and take the pools you do not want off it (poon unfollow -pool)", ErrInvalid, n, MaxSections)
	}
	p.Follow = fs
	return nil
}

func (p *Policy) checkFollow(f Follow) error { return checkFollowIn(f, p.series) }

func checkFollowIn(f Follow, look func(hash.Hash) (*series.Series, error)) error {
	if (f.Issuer == nil) == (f.Series == nil) {
		return fmt.Errorf("%w: name exactly one of an issuer and a series", ErrInvalid)
	}
	if f.Issuer != nil {
		if len(f.Pools) > 0 || len(f.Batches) > 0 || len(f.Credits) > 0 || len(f.Except) > 0 {
			return fmt.Errorf("%w: an issuer has no pools, batches, credits or except", ErrInvalid)
		}
		return nil
	}
	if len(f.Except) > 0 && (len(f.Pools) > 0 || len(f.Batches) > 0 || len(f.Credits) > 0) {
		return fmt.Errorf("%w: except goes with a whole series, not with pools, batches or credits", ErrInvalid)
	}
	s, err := look(*f.Series)
	if err != nil {
		return err
	}
	for _, k := range append(append([]uint64(nil), f.Pools...), f.Except...) {
		if k >= s.PoolCount() {
			return fmt.Errorf("%w: pool %d out of range%s", ErrInvalid, k, poolWaitingNote(s, k))
		}
	}
	for _, m := range f.Credits {
		if m >= s.Credits() {
			return fmt.Errorf("%w: credit %d out of range%s", ErrInvalid, m, waitingNote(s, m))
		}
	}
	// A batch not released yet may be named in a series that grows: it is
	// followed from the start after its release (D323).
	for _, b := range f.Batches {
		switch {
		case b < s.Batches():
		case !s.Grows() || b >= s.Params().MaxBatches:
			return fmt.Errorf("%w: batch %d out of range (the series has %d)", ErrInvalid, b, s.Batches())
		}
	}
	return nil
}

// poolWaitingNote is waitingNote for pool k.
func poolWaitingNote(s *series.Series, k uint64) string {
	if k > math.MaxUint64/s.PoolSize() {
		return ""
	}
	return waitingNote(s, k*s.PoolSize())
}

// waitingNote says when serial is in a batch this node does not know yet,
// which a release would change.
func waitingNote(s *series.Series, serial uint64) string {
	if serial < s.Credits() || !s.CanHold(serial) {
		return ""
	}
	return ": its batch is not known at this node yet (waiting for a release; give it one with poon batch add)"
}

// series returns a listed series by id, with the batches its kept
// releases prove (RED-072).
func (p *Policy) series(id hash.Hash) (*series.Series, error) {
	for _, si := range p.Series {
		s, _, err := si.Build()
		if err == nil && s.ID() == id {
			return s, nil
		}
	}
	return nil, fmt.Errorf("%w: series %s is not listed in the node policy", ErrInvalid, id.Short())
}

func (p *Policy) without(id hash.Hash) []Follow {
	var keep []Follow
	for _, g := range p.Follow {
		if g.Series == nil || *g.Series != id {
			keep = append(keep, g)
		}
	}
	return keep
}

func union(a, b []uint64) []uint64 {
	set := map[uint64]bool{}
	for _, n := range append(append([]uint64(nil), a...), b...) {
		set[n] = true
	}
	out := make([]uint64, 0, len(set))
	for n := range set {
		out = append(out, n)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	if len(out) == 0 {
		return nil
	}
	return out
}

func minus(a, b []uint64) []uint64 {
	drop := map[uint64]bool{}
	for _, n := range b {
		drop[n] = true
	}
	var out []uint64
	for _, n := range a {
		if !drop[n] {
			out = append(out, n)
		}
	}
	return out
}

func intersect(a, b []uint64) []uint64 {
	in := map[uint64]bool{}
	for _, n := range b {
		in[n] = true
	}
	var out []uint64
	for _, n := range a {
		if in[n] {
			out = append(out, n)
		}
	}
	return union(nil, out)
}

// FollowsPool says whether p's follow rules follow pool k of series id
// among the accepted series, as the node applies them at start: a rule
// for its issuer or for the whole series, one that lists the pool or a
// credit in it, or a whole-series rule that does not except it. A command
// that runs without the node, such as poon history import -dry-run, uses
// it to say whether an import would be taken (GREEN-059).
func (p Policy) FollowsPool(accepted []Accepted, id hash.Hash, k uint64) bool {
	var s *series.Series
	var issuer *hash.Hash
	for _, a := range accepted {
		if a.Series.ID() == id {
			s, issuer = a.Series, a.Issuer
		}
	}
	if s == nil || k >= s.PoolCount() {
		return false
	}
	for _, f := range p.Follow {
		switch {
		case f.Issuer != nil:
			if issuer != nil && *f.Issuer == *issuer {
				return true
			}
		case f.Series == nil || *f.Series != id:
		case len(f.Pools) == 0 && len(f.Batches) == 0 && len(f.Credits) == 0:
			if !slices.Contains(f.Except, k) {
				return true
			}
		default:
			if slices.Contains(f.Pools, k) {
				return true
			}
			if b, ok := s.BatchOfPool(k); ok && slices.Contains(f.Batches, b.Serial) {
				return true
			}
			for _, m := range f.Credits {
				if m < s.Credits() && s.PoolOf(m) == k {
					return true
				}
			}
		}
	}
	return false
}
