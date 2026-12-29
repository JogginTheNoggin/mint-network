package poolhist

// targetList is the pool entries that are, or include, one target, in the
// order they were held (Pool.byTarget). A dropped pool entry is taken out
// in O(1), its place left empty and the list compacted once half of it is
// empty, so dropping many pool entries that share a target (16,000
// siblings holding one credit entry, RED-216) is linear, not quadratic,
// and every reader still sees the pool entries in the order held (CU-12,
// D538). Readers skip the empty places (nil). Kept in the map by value,
// so holding a target allocates no more than the slice did.
type targetList struct {
	ns   []*node
	live int
	// at is each held pool entry's first place in ns, built once ns is
	// longer than targetIndexAt; shorter lists are searched.
	at map[*node]int
	// dups counts holds of a pool entry already in the list (one target
	// twice in one pool entry), so a drop looks for its next place.
	dups int
}

// targetIndexAt is the length past which a targetList keeps at.
const targetIndexAt = 8

// nodes returns the list in the order held, with nil for each dropped
// place.
func (l targetList) nodes() []*node { return l.ns }

// len returns the pool entries in the list.
func (l targetList) len() int { return l.live }

// add appends n.
func (l *targetList) add(n *node) {
	l.ns = append(l.ns, n)
	l.live++
	if l.at == nil {
		if len(l.ns) > targetIndexAt {
			l.index()
		}
		return
	}
	if _, ok := l.at[n]; ok {
		l.dups++
		return
	}
	l.at[n] = len(l.ns) - 1
}

// index builds at, and dups, from ns.
func (l *targetList) index() {
	l.at = make(map[*node]int, l.live)
	l.dups = 0
	for i, x := range l.ns {
		if x == nil {
			continue
		}
		if _, ok := l.at[x]; ok {
			l.dups++
			continue
		}
		l.at[x] = i
	}
}

// remove takes out n's first place, as the search it replaces did, and
// reports whether n was in the list.
func (l *targetList) remove(n *node) bool {
	i := -1
	if l.at != nil {
		j, ok := l.at[n]
		if !ok {
			return false
		}
		i = j
		delete(l.at, n)
		if l.dups > 0 {
			for k := i + 1; k < len(l.ns); k++ {
				if l.ns[k] == n {
					l.at[n] = k
					l.dups--
					break
				}
			}
		}
	} else {
		for k, x := range l.ns {
			if x == n {
				i = k
				break
			}
		}
		if i < 0 {
			return false
		}
	}
	l.ns[i] = nil
	l.live--
	for len(l.ns) > 0 && l.ns[len(l.ns)-1] == nil {
		l.ns = l.ns[:len(l.ns)-1]
	}
	if len(l.ns) > 2*l.live && len(l.ns) > targetIndexAt {
		l.compact()
	}
	return true
}

// compact drops the empty places, keeping the order.
func (l *targetList) compact() {
	ns := make([]*node, 0, l.live)
	for _, x := range l.ns {
		if x != nil {
			ns = append(ns, x)
		}
	}
	l.ns = ns
	if len(ns) > targetIndexAt {
		l.index()
	} else {
		l.at, l.dups = nil, 0
	}
}
