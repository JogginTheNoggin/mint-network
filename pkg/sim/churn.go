package sim

import (
	"errors"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
)

// ChurnConfig sets up a churn run: nodes leave and come back, or restart
// with no data, while payments and building go on (D223).
type ChurnConfig struct {
	Net Net
	// PayEvery and Duration are as for Load.
	PayEvery, Duration Time
	// Every is how often a node is taken down; Down how long it stays
	// down. Restart is the share (0 to 1) of downs that come back as a
	// node with no data, the rest rejoin with what they held.
	Every, Down Time
	Restart     float64
}

// ChurnReport is what a churn run measured.
type ChurnReport struct {
	Seed int64 `json:"seed"`
	// Agree: every pool's selected tip and weight is the same at every
	// node, or tied (Tied).
	Agree bool `json:"agree"`
	// Tied counts pools whose nodes hold different tips of exactly the
	// same weight: each keeps the one it holds until any later weight
	// decides it (TE 5.1, D248), so a tie is not a disagreement.
	Tied     int  `json:"tied"`
	Conserve bool `json:"conserve"`
	// Leaves counts nodes taken down; Rejoins those that came back with
	// their data; Restarts those that came back with none.
	Leaves   int `json:"leaves"`
	Rejoins  int `json:"rejoins"`
	Restarts int `json:"restarts"`
	Sent     int `json:"sent"`
	Refused  int `json:"refused"`
	// Claims and ClaimsRefused count the claims apart from the payments.
	Claims        int `json:"claims"`
	ClaimsRefused int `json:"claims_refused"`
	// Included counts payments a credit entry of node 0's selected
	// history holds at the end.
	Included int `json:"included"`
	// Vacuous is set when nothing was included, as for LoadReport
	// (RED-143).
	Vacuous bool        `json:"vacuous,omitempty"`
	Credit  CreditStats `json:"credit"`
	Stats   Stats       `json:"stats"`
}

// Churn runs a network under payments for d while, every c.Every, a
// random node that is up leaves for c.Down and then rejoins, or restarts
// with no data. At the end every node is back, the network settles, and
// it reports agreement on every pool's selected tip and weight, and
// conservation read from the credit chains, at every node: the "nodes
// join, leave and restart" test, on the credit path. Builders that go
// down keep building on their own, as a real node cut off would, so their
// work competes on return. A node that restarts with no data is caught
// up by its neighbours sending every item they took.
func Churn(seed int64, c ChurnConfig, s *series.Series) (ChurnReport, error) {
	if c.Restart < 0 || c.Restart > 1 {
		return ChurnReport{}, errors.New("sim: churn restart share must be between 0 and 1")
	}
	if c.Every <= 0 || c.Down <= 0 {
		return ChurnReport{}, errors.New("sim: churn needs a period and a down time above 0")
	}
	n := c.Net
	sm, err := n.sim(seed, s)
	if err != nil {
		return ChurnReport{}, err
	}
	if n.Nodes < 2 {
		return ChurnReport{}, errors.New("sim: churn needs at least 2 nodes")
	}
	w := NewCreditWallets(sm, 2*n.Nodes)
	if err := w.ClaimPools(nil, 0, sm.pools); err != nil {
		return ChurnReport{}, err
	}
	bs := n.creditBuilders(sm, nil, 0, sm.pools, nil)
	r := ChurnReport{Seed: seed}
	down := map[int]bool{}
	var restartErr error
	stop := false
	var tids []struct {
		tid  hash.Hash
		pool uint64
	}
	sm.Every(c.PayEvery, func() bool {
		if stop {
			return false
		}
		node := sm.rnd.Intn(n.Nodes)
		serial := uint64(sm.rnd.Int63n(int64(sm.credits)))
		if t, err := w.Pay(node, nil, serial); err == nil && t != nil {
			tids = append(tids, struct {
				tid  hash.Hash
				pool uint64
			}{t.TID(s.Hash()), s.PoolOf(serial)})
		}
		return true
	})
	sm.Every(c.Every, func() bool {
		if stop {
			return false
		}
		// Keep at least half the network up.
		if len(down) >= n.Nodes/2 {
			return true
		}
		i := sm.rnd.Intn(n.Nodes)
		if down[i] {
			return true
		}
		down[i] = true
		r.Leaves++
		sm.Isolate(i)
		restart := sm.rnd.Float64() < c.Restart
		sm.After(c.Down, func() {
			delete(down, i)
			if restart {
				r.Restarts++
				if err := sm.Restart(i); err != nil && restartErr == nil {
					restartErr = err
				}
				return
			}
			r.Rejoins++
			sm.Rejoin(i)
		})
		return true
	})
	sm.Run(c.Duration)
	stop = true
	// Bring every node still down back with its data.
	sm.Run(c.Down)
	for i := range down {
		sm.Rejoin(i)
		r.Rejoins++
	}
	if restartErr != nil {
		return r, restartErr
	}
	stopCredit(bs)
	sm.Settle(60 * Second)
	r.Agree, r.Conserve = true, true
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
	for _, p := range tids {
		if sm.Included(0, nil, p.pool, p.tid) {
			r.Included++
		}
	}
	r.Sent, r.Refused, r.Credit, r.Stats = w.Sent, w.Refused, sm.CreditStats(), sm.stats
	r.Claims, r.ClaimsRefused = w.Claims, w.ClaimsRefused
	r.Vacuous = r.Included == 0
	return r, nil
}
