package sim

import (
	"errors"
	"fmt"
	"sort"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolhist"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/state"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
)

// The scenarios (S9-05, G24.1, D429 to D431, CO-10): every payment is
// held per credit, built into credit entries and pool entries, and
// weighed by leveled layers.

// AllLevels are the three levels a builder's layers go to in turn on the
// credit path: the pool entry, a credit entry it names, and a
// transaction such a credit entry holds.
var AllLevels = []layer.Level{layer.LevelPoolEntry, layer.LevelCreditEntry, layer.LevelTx}

// CreditWallets are the simulated holders on the credit path: they claim
// and pay through Sim.SubmitCredit, in any batch version.
type CreditWallets struct {
	sim    *Sim
	keys   map[*series.Series]*testutil.Keys
	labels []string
	// Sent and Refused count payments the nodes held or refused; Claims
	// and ClaimsRefused the claims.
	Sent, Refused         int
	Claims, ClaimsRefused int
}

// NewCreditWallets makes n holders, labelled h0 to h(n-1).
func NewCreditWallets(s *Sim, n int) *CreditWallets {
	w := &CreditWallets{sim: s, keys: map[*series.Series]*testutil.Keys{}}
	for i := 0; i < n; i++ {
		w.labels = append(w.labels, fmt.Sprintf("h%d", i))
	}
	return w
}

// Keys returns the holders' keys under version v (the run's series when
// nil): a transaction names its credit's pool, which names the version.
func (w *CreditWallets) Keys(v *series.Series) *testutil.Keys {
	if v == nil {
		v = w.sim.s
	}
	k, ok := w.keys[v]
	if !ok {
		k = testutil.NewKeys(v)
		w.keys[v] = k
	}
	return k
}

func (w *CreditWallets) randomLabel() string { return w.labels[w.sim.rnd.Intn(len(w.labels))] }

// Claim claims credit serial of version v for a random holder through
// node i.
func (w *CreditWallets) Claim(i int, v *series.Series, serial uint64) (*tx.Tx, error) {
	t := w.Keys(v).Claim(serial, testutil.P(w.randomLabel(), w.sim.s.Supply()))
	if err := w.sim.SubmitCredit(i, t); err != nil {
		w.ClaimsRefused++
		return t, err
	}
	w.Claims++
	return t, nil
}

// ClaimPools claims every credit of pools [first, first+count) of version
// v, each through a random node.
func (w *CreditWallets) ClaimPools(v *series.Series, first, count uint64) error {
	if v == nil {
		v = w.sim.s
	}
	for k := first; k < first+count; k++ {
		lo, hi := v.PoolRange(k)
		for serial := lo; serial <= hi; serial++ {
			if _, err := w.Claim(w.sim.rnd.Intn(len(w.sim.nodes)), v, serial); err != nil {
				return err
			}
		}
	}
	return nil
}

// Pay makes a random payment in credit serial of version v through node
// i, from the holdings the node reads at the credit's head: one or two
// portions of one holder, split between a random receiver and change, or
// merged. It returns nil when the node shows nothing to spend.
func (w *CreditWallets) Pay(i int, v *series.Series, serial uint64) (*tx.Tx, error) {
	if v == nil {
		v = w.sim.s
	}
	keys := w.Keys(v)
	hs, err := w.sim.nodes[i].Eng.CreditHoldings(w.sim.id(), v.Credit(serial))
	if err != nil || len(hs) == 0 {
		return nil, err
	}
	owner := map[hash.Hash]string{}
	for _, l := range w.labels {
		owner[keys.Addr(l)] = l
	}
	byOwner := map[string][]state.Holding{}
	for _, h := range hs {
		if l, ok := owner[h.Portion.Address]; ok {
			byOwner[l] = append(byOwner[l], h)
		}
	}
	if len(byOwner) == 0 {
		return nil, nil
	}
	owners := make([]string, 0, len(byOwner))
	for l := range byOwner {
		owners = append(owners, l)
	}
	sort.Strings(owners)
	from := owners[w.sim.rnd.Intn(len(owners))]
	mine := byOwner[from]
	n := 1
	if len(mine) > 1 && w.sim.rnd.Intn(3) == 0 {
		n = 2 // a merge
	}
	var ins []testutil.In
	var total uint64
	for _, h := range mine[:n] {
		ins = append(ins, testutil.In{Input: h.Input, Owner: from})
		total += h.Portion.Amount
	}
	to := w.randomLabel()
	outs := []testutil.Pay{testutil.P(to, total)}
	if total > 1 && w.sim.rnd.Intn(2) == 0 && to != from {
		pay := 1 + uint64(w.sim.rnd.Int63n(int64(total-1)))
		outs = []testutil.Pay{testutil.P(to, pay), testutil.P(from, total-pay)}
	}
	t := keys.Spend(serial, ins, outs...)
	if err := w.sim.SubmitCredit(i, t); err != nil {
		w.Refused++
		return t, err
	}
	w.Sent++
	return t, nil
}

// creditBuilders starts the net's builders on pools [first,
// first+count) of version v, at every level in turn, skipping the nodes
// in skip.
func (n Net) creditBuilders(s *Sim, v *series.Series, first, count uint64, skip map[int]bool) []*CreditBuilder {
	var bs []*CreditBuilder
	if n.Builders == 0 {
		return nil
	}
	step := max(n.Nodes/n.Builders, 1)
	started := 0
	for i := 0; i < n.Nodes && started < n.Builders; i += step {
		if skip[i] {
			continue
		}
		started++
		for k := first; k < first+count; k++ {
			bs = append(bs, s.StartCreditBuilder(i, v, k, n.BuildEvery, n.WorkEvery, n.Tries, AllLevels...))
		}
	}
	return bs
}

func stopCredit(bs []*CreditBuilder) {
	for _, b := range bs {
		b.Stop()
	}
}

// sentPay is one payment a wallet handed to a node.
type sentPay struct {
	node int
	pool uint64
	tid  hash.Hash
	ins  []tx.Input
	tx   *tx.Tx
}

// contested returns the payments of ps that spend a portion another of
// them spends too, handed to another node, so at most one survives (a
// real double spend), and those that spend what such a payment made. ps
// is in the order made, so parents come first.
func contested(ps []sentPay) map[hash.Hash]bool {
	spends := map[tx.Input]int{}
	for _, p := range ps {
		for _, in := range p.ins {
			spends[in]++
		}
	}
	out := map[hash.Hash]bool{}
	for _, p := range ps {
		for _, in := range p.ins {
			if spends[in] > 1 || out[in.TID] {
				out[p.tid] = true
			}
		}
	}
	return out
}

// LoadReport is what a run on the credit path measured.
type LoadReport struct {
	Seed int64 `json:"seed"`
	// Agree: every pool's selected tip and weight is the same at every
	// node, or tied (Tied).
	Agree bool `json:"agree"`
	// Tied counts pools whose nodes hold different tips of exactly the
	// same weight: each keeps the one it holds until any later weight
	// decides it (TE 5.1, D248), so a tie is not a disagreement.
	Tied     int  `json:"tied"`
	Conserve bool `json:"conserve"`
	Sent     int  `json:"sent"`
	Refused  int  `json:"refused"`
	// Claims and ClaimsRefused count the claims every run starts with.
	Claims        int `json:"claims"`
	ClaimsRefused int `json:"claims_refused"`
	// Included counts held payments a credit entry of node 0's selected
	// history holds at the end.
	Included int `json:"included"`
	// Vacuous is set when nothing was included, so agree and conserve
	// held without testing anything (RED-143).
	Vacuous bool        `json:"vacuous,omitempty"`
	Credit  CreditStats `json:"credit"`
	Stats   Stats       `json:"stats"`
}

// Load runs a network on the credit path under random payments for
// d: builders build credit entries and pool entries and add layers at the
// pool entry, credit entry and transaction levels in turn. It stops, lets
// the network settle, and reports agreement on every pool's selected tip
// and weight, conservation read from the credit chains, and how many
// payments were included (S9-05).
func Load(seed int64, n Net, s *series.Series, payEvery, d Time) (LoadReport, error) {
	sm, err := n.sim(seed, s)
	if err != nil {
		return LoadReport{}, err
	}
	w := NewCreditWallets(sm, 2*n.Nodes)
	if err := w.ClaimPools(nil, 0, sm.pools); err != nil {
		return LoadReport{}, err
	}
	bs := n.creditBuilders(sm, nil, 0, sm.pools, nil)
	var all []sentPay
	stop := false
	sm.Every(payEvery, func() bool {
		if stop {
			return false
		}
		node := sm.rnd.Intn(n.Nodes)
		serial := uint64(sm.rnd.Int63n(int64(sm.credits)))
		if t, err := w.Pay(node, nil, serial); err == nil && t != nil {
			all = append(all, sentPay{node, s.PoolOf(serial), t.TID(s.Hash()), t.Inputs, t})
		}
		return true
	})
	sm.Run(d)
	stop = true
	stopCredit(bs)
	sm.Settle(60 * Second)
	r := LoadReport{Seed: seed, Agree: true, Conserve: true, Sent: w.Sent, Refused: w.Refused, Claims: w.Claims, ClaimsRefused: w.ClaimsRefused}
	for k := uint64(0); k < sm.pools; k++ {
		switch {
		case sm.PoolTied(nil, k):
			r.Tied++
		case !sm.PoolAgree(nil, k):
			r.Agree = false
		}
	}
	for i := range sm.nodes {
		if sm.CheckCreditConservation(i, nil, 0, sm.pools) != nil {
			r.Conserve = false
		}
	}
	for _, p := range all {
		if sm.Included(0, nil, p.pool, p.tid) {
			r.Included++
		}
	}
	r.Vacuous = r.Included == 0
	r.Credit, r.Stats = sm.CreditStats(), sm.stats
	return r, nil
}

// PartitionReport is what a partition and heal on the credit path
// measured.
type PartitionReport struct {
	Seed int64 `json:"seed"`
	// SidesDiffered: before the heal, the two sides selected different
	// tips of the pool both paid in.
	SidesDiffered bool `json:"sides_differed"`
	// HeavierSide is the side (0 or 1) whose tip of that pool weighs more
	// at node 0 once the heal has settled and every item is known, or -1
	// when node 0 does not hold both tips or they weigh the same. Winner
	// is the side whose tip every node's selected history holds after
	// the heal, or -1 when the nodes do not agree on one. The heavier
	// side must win (C51, D79). Weights holds both tips' weights at
	// node 0.
	HeavierSide int              `json:"heavier_side"`
	Winner      int              `json:"winner"`
	Weights     [2]weight.Weight `json:"weights"`
	Agree       bool             `json:"agree"`
	Conserve    bool             `json:"conserve"`
	// Switches, Carried and Void sum every node's switches of a pool's
	// selected history and the displaced transactions they carried back
	// to pending or made void.
	Switches int `json:"switches"`
	Carried  int `json:"carried"`
	Void     int `json:"void"`
	// Paid counts payments held on either side during the split.
	// Contested counts those that spent a portion another payment also
	// spent (handed to another node), or spent what such a payment made:
	// of a double spend at most one survives. Lost counts the others that
	// no credit entry of node 0's selected history holds at the end. The
	// sides pay in different credits, so none of those conflicts with the
	// winner and none should be lost.
	Paid      int `json:"paid"`
	Contested int `json:"contested"`
	Lost      int `json:"lost"`
	// Resent counts payments a wallet sent again after the heal: carried
	// back, but not held while a payment they spend from was pending.
	Resent  int         `json:"resent"`
	Credit  CreditStats `json:"credit"`
	Stats   Stats       `json:"stats"`
	Vacuous bool        `json:"vacuous,omitempty"`
}

// Partition splits the network in two for d while both sides build in
// every pool and pay in the last one, each side in its own credits. It
// stops the builders, heals the split, and reports which side's history
// every node selected and which weighs more: the heavier must win and
// every node must agree on it (C51, D79). It then builds again and
// reports the switch: the losing side's credit entries displaced by it
// must have their transactions carried back to pending and built again,
// so no payment is lost (S9-05: a switch with carried transactions; PP 7,
// S8-11).
func Partition(seed int64, n Net, s *series.Series, d Time) (PartitionReport, error) {
	sm, err := n.sim(seed, s)
	if err != nil {
		return PartitionReport{}, err
	}
	pool := sm.pools - 1
	lo, hi := s.PoolRange(pool)
	if hi == lo {
		return PartitionReport{}, errors.New("sim: the credit switch pays in two halves of a pool, so its pools need two credits")
	}
	w := NewCreditWallets(sm, 2*n.Nodes)
	if err := w.ClaimPools(nil, 0, sm.pools); err != nil {
		return PartitionReport{}, err
	}
	bs := n.creditBuilders(sm, nil, 0, sm.pools, nil)
	sm.Run(10 * Second)
	var a, b []int
	for i := 0; i < n.Nodes; i++ {
		if i < n.Nodes/2 {
			a = append(a, i)
		} else {
			b = append(b, i)
		}
	}
	sm.Partition(a, b)
	mid := lo + (hi-lo+1)/2
	var paid []sentPay
	stop := false
	pay := func(side []int, first, last uint64) {
		sm.Every(700, func() bool {
			if stop {
				return false
			}
			node := side[sm.rnd.Intn(len(side))]
			serial := first + uint64(sm.rnd.Int63n(int64(last-first+1)))
			if t, err := w.Pay(node, nil, serial); err == nil && t != nil {
				paid = append(paid, sentPay{node, pool, t.TID(s.Hash()), t.Inputs, t})
			}
			return true
		})
	}
	pay(a, lo, mid-1)
	pay(b, mid, hi)
	sm.Run(d)
	stop = true
	r := PartitionReport{Seed: seed, Paid: len(paid), HeavierSide: -1, Winner: -1}
	// The builders stop for the heal, so the two tips are what the sides
	// grew apart, and nothing built during the catch-up changes which
	// one weighs more (C51).
	stopCredit(bs)
	sm.Settle(5 * Second)
	ta, _ := sm.PoolTip(a[0], nil, pool)
	tb, _ := sm.PoolTip(b[0], nil, pool)
	r.SidesDiffered = ta != tb
	sm.Heal()
	sm.Settle(60 * Second)
	r.Weights, r.HeavierSide = sm.heavier(0, pool, ta, tb)
	r.Winner = sm.winner(pool, ta, tb)
	bs = n.creditBuilders(sm, nil, 0, sm.pools, nil)
	// Keep building, so what the switch carried back is built again. A
	// carried payment that spends what another carried one made is not
	// held while that one is pending (ErrDependsOnPending): the node's
	// choice of what to hold, and the payer sends it again (D357). So
	// each wallet sends again, every second, a payment of its own that is
	// neither pending nor included at its node.
	resend := true
	sm.Every(Second, func() bool {
		if !resend {
			return false
		}
		for _, p := range paid {
			if sm.pendingAt(p.node, p.tx) || sm.Included(p.node, nil, p.pool, p.tid) {
				continue
			}
			if sm.SubmitCredit(p.node, p.tx) == nil {
				r.Resent++
			}
		}
		return true
	})
	sm.Run(20 * Second)
	resend = false
	stopCredit(bs)
	sm.Settle(60 * Second)
	r.Agree, r.Conserve = true, true
	for k := uint64(0); k < sm.pools; k++ {
		r.Agree = r.Agree && sm.PoolAgree(nil, k)
	}
	for i := range sm.nodes {
		if sm.CheckCreditConservation(i, nil, 0, sm.pools) != nil {
			r.Conserve = false
		}
	}
	both := contested(paid)
	for _, p := range paid {
		switch {
		case both[p.tid]:
			r.Contested++
		case !sm.Included(0, nil, p.pool, p.tid):
			r.Lost++

		}
	}
	r.Credit, r.Stats = sm.CreditStats(), sm.stats
	r.Switches, r.Carried, r.Void = r.Credit.Switches, r.Credit.Carried, r.Credit.Void
	r.Vacuous = r.Paid == 0 || !r.SidesDiffered
	return r, nil
}

// RivalConfig sets up a rival-batch run.
type RivalConfig struct {
	Net Net
	// Before is how long the held chain runs before the rival release;
	// After how long both run after it.
	Before, After Time
	// Abandon stops the held batch's builders when the rival is
	// released: the builders move to the rival, which is then heavier.
	// Without it both versions are built at the same power per pool.
	Abandon bool
	// RivalTries is the rival builders' tries per WorkEvery (0: Net.Tries).
	RivalTries uint64
}

// RivalReport is what a rival-batch run measured.
type RivalReport struct {
	Seed int64 `json:"seed"`
	// Held and Rival are the ids of batch 1's two versions.
	Held  hash.Hash `json:"held"`
	Rival hash.Hash `json:"rival"`
	// Heavier is the version of batch 1 with the larger from(batch 1) at
	// node 0, with every item known (SB 7.2).
	Heavier hash.Hash `json:"heavier"`
	// OnHeavier counts the nodes whose selected batch 1 is Heavier; Agree
	// is set when every node selects the same batch chain.
	OnHeavier int  `json:"on_heavier"`
	Agree     bool `json:"agree"`
	// Conserve: the credits read from the selected version's credit chains
	// add up at every node.
	Conserve bool        `json:"conserve"`
	Claims   int         `json:"claims"`
	Sent     int         `json:"sent"`
	Credit   CreditStats `json:"credit"`
	Stats    Stats       `json:"stats"`
}

// RivalSeries returns the series a rival-batch run uses, an explicit
// chain of the issuer's (testutil.OpenChainParams) holding batch 0 and a
// batch 1 of one pool, and the issuer's rival release of batch 1 with
// two pools.
func RivalSeries() (*series.Series, series.Release, error) {
	p := testutil.OpenChainParams()
	held := testutil.ChainReleases(p, 2, func(uint64) uint64 { return 1 })
	rival := testutil.ChainReleases(p, 2, func(k uint64) uint64 { return 1 + k })
	s, err := series.New(p)
	if err != nil {
		return nil, series.Release{}, err
	}
	for _, r := range held {
		if _, err := s.AddRelease(r); err != nil {
			return nil, series.Release{}, err
		}
	}
	if rival[0].Batch.ID(s.Hash()) != held[0].Batch.ID(s.Hash()) {
		return nil, series.Release{}, errors.New("sim: the rival chain does not share batch 0")
	}
	return s, rival[1], nil
}

// RivalBatch runs the credit path on an explicit chain of two batches;
// after c.Before the issuer releases a rival version of batch 1 at node 0,
// holders claim its credits and builders build in its pools as well, for
// c.After. Every node must end on the same batch chain, the heavier
// version of batch 1 (S9-05: a rival-batch scenario; SB 7, Black's C9).
func RivalBatch(seed int64, c RivalConfig) (RivalReport, error) {
	s, rel, err := RivalSeries()
	if err != nil {
		return RivalReport{}, err
	}
	n := c.Net
	n.Credits = 0
	sm, err := n.sim(seed, s)
	if err != nil {
		return RivalReport{}, err
	}
	h := s.Hash()
	held, _ := s.BatchOfPool(1)
	r := RivalReport{Seed: seed, Held: held.ID(h), Rival: rel.Batch.ID(h)}
	rival, err := s.Version([]series.Release{s.Releases()[0], rel})
	if err != nil {
		return RivalReport{}, err
	}
	w := NewCreditWallets(sm, 2*n.Nodes)
	if err := w.ClaimPools(nil, 0, poolsIn(s)); err != nil {
		return RivalReport{}, err
	}
	base := n.creditBuilders(sm, nil, 0, 1, nil)
	heldB := n.creditBuilders(sm, nil, 1, 1, nil)
	sm.Run(c.Before)

	sm.Release(0, rel)
	sm.Run(Second) // the release floods before anything names its pools
	first, last := rel.Batch.StartPool, rel.Batch.EndPool
	if err := w.ClaimPools(rival, first, last-first+1); err != nil {
		return RivalReport{}, err
	}
	if c.Abandon {
		stopCredit(heldB)
	}
	rn := n
	if c.RivalTries > 0 {
		rn.Tries = c.RivalTries
	}
	rivalB := rn.creditBuilders(sm, rival, first, last-first+1, nil)
	sm.Run(c.After)
	stopCredit(base)
	stopCredit(heldB)
	stopCredit(rivalB)
	sm.Settle(60 * Second)

	hd := sm.Versions(0)
	if hd == nil {
		return RivalReport{}, errors.New("sim: node 0 holds no batch versions")
	}
	var best weightOf
	for _, v := range hd.Versions(1) {
		if best.id.IsZero() || v.From.Greater(best.w) {
			best = weightOf{v.ID, v.From}
		}
	}
	r.Heavier = best.id
	r.Agree = true
	tip0 := hd.Tip()
	sel := s
	if r.Heavier == r.Rival {
		sel = rival
	}
	r.Conserve = true
	for i := range sm.nodes {
		vi := sm.Versions(i)
		if vi.Tip() != tip0 {
			r.Agree = false
		}
		if vs, _ := vi.Chain(1, 1); len(vs) == 1 && vs[0].ID == r.Heavier {
			r.OnHeavier++
		}
		if sm.CheckCreditConservation(i, sel, 0, poolsIn(sel)) != nil {
			r.Conserve = false
		}
	}
	r.Claims, r.Sent = w.Claims, w.Sent
	r.Credit, r.Stats = sm.CreditStats(), sm.stats
	return r, nil
}

type weightOf struct {
	id hash.Hash
	w  weight.Weight
}

// poolsIn returns how many pools series s holds.
func poolsIn(s *series.Series) uint64 {
	size := s.Params().PoolSize
	return (s.Credits() + size - 1) / size
}

// pendingAt reports whether node i holds t pending per credit.
func (s *Sim) pendingAt(i int, t *tx.Tx) bool {
	tid := t.TID(s.s.Hash())
	for _, it := range s.nodes[i].Eng.CreditPending(s.id(), t.Credit) {
		if it.TID == tid {
			return true
		}
	}
	return false
}

// heavier returns, at node i, the weights of the histories of pool k
// ending at ta and tb, read from the selected tip and the inactive
// histories' tips, and which is heavier: 0, 1, or -1 when node i does not
// hold both as tips or they weigh the same.
func (s *Sim) heavier(i int, k uint64, ta, tb hash.Hash) ([2]weight.Weight, int) {
	var w [2]weight.Weight
	cp, ok := s.nodes[i].poolsOf(nil, k)
	if !ok {
		return w, -1
	}
	x, err := cp.History(k, hash.Hash{}, 0, 1<<16, 0, 0)
	if err != nil {
		return w, -1
	}
	held := [2]bool{}
	tips := append([]poolhist.Tip{{Hash: x.Tip, Weight: x.Weight}}, x.Rivals...)
	for _, t := range tips {
		for side, h := range [2]hash.Hash{ta, tb} {
			if t.Hash == h {
				w[side], held[side] = t.Weight, true
			}
		}
	}
	switch c := w[0].Cmp(w[1]); {
	case !held[0] || !held[1] || c == 0:
		return w, -1
	case c > 0:
		return w, 0
	default:
		return w, 1
	}
}

// onPath reports whether node i's selected history of pool k holds h.
func (s *Sim) onPath(i int, k uint64, h hash.Hash) bool {
	cp, ok := s.nodes[i].poolsOf(nil, k)
	if !ok {
		return false
	}
	x, err := cp.History(k, h, 0, 0, 0, 0)
	return err == nil && x.OnPath
}

// winner returns the side, 0 for ta or 1 for tb, whose tip every node's
// selected history of pool k holds, or -1 when the nodes differ.
func (s *Sim) winner(k uint64, ta, tb hash.Hash) int {
	side := -1
	for i := range s.nodes {
		got := -1
		switch {
		case s.onPath(i, k, ta) && !s.onPath(i, k, tb):
			got = 0
		case s.onPath(i, k, tb) && !s.onPath(i, k, ta):
			got = 1
		}
		if got < 0 || (side >= 0 && got != side) {
			return -1
		}
		side = got
	}
	return side
}
