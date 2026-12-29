// Package sim is a deterministic simulator of many full nodes on the
// credit path. Each node is a real engine; the network between them is
// simulated: links with latency, partitions, flooding of the credit
// series' items (transactions held per credit, credit entries, pool
// entries, leveled layers and batch releases), and asks for an item one
// rests on. Time is virtual and every random choice comes from one seed,
// so a run is repeatable to the last hash.
//
// The simulator runs the design's network tests: agreement under load, a
// partition healed onto the heavier side (C51), nodes leaving, rejoining
// and restarting, and an issuer's rival batch. It sits on the engine, not
// on pkg/p2p: it models what reaches each node and when, not the byte
// form, peer ranking or chasing, which pkg/p2p tests over real
// connections (decision D71). The older model of one entry history per
// pool went with CO-10 (D623).
//
// A Sim is not safe for concurrent use.
package sim

import (
	"container/heap"
	"context"
	"errors"
	"math/rand"
	"sort"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/seriesver"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// Time is virtual time in milliseconds since the start of a run.
type Time int64

// Second is one second of virtual time.
const Second Time = 1000

// Config sets up a simulation.
type Config struct {
	// Seed makes the run: the topology, latencies and every random choice.
	Seed int64
	// Nodes is the number of full nodes.
	Nodes int
	// Degree is how many random links each node starts (so the average
	// degree is about twice this). The nodes always form a ring as well,
	// so the network is connected.
	Degree int
	// MinLatency and MaxLatency bound each link's one-way delay, drawn
	// uniformly when the link is made.
	MinLatency, MaxLatency Time
	// Series is followed in full by every node.
	Series *series.Series
	// Engine is every node's engine config; nil means the default node
	// policy's (nodepolicy.Policy.EngineConfig), as a node runs.
	Engine *engine.Config
	// Credits limits the run to the series' first Credits credits, rounded up
	// to whole pools (0: every credit). Every node still follows the whole
	// series; only those pools are claimed, paid in and built on, so a
	// series of a thousand pools can be simulated on a few (D223).
	Credits uint64
	// Ctx, when set, stops the run once it is done: events stop being
	// handled (time still passes, so every loop over time ends) and a
	// search for a nonce stops where it is (RED-147). The partial result
	// is then the caller's to mark.
	Ctx context.Context
}

// Sim is one simulated network.
type Sim struct {
	cfg   Config
	s     *series.Series
	now   Time
	seq   uint64
	q     events
	rnd   *rand.Rand
	nodes []*Node
	links map[[2]int]*link
	stats Stats
	// pools and credits are the pools and credits the run uses (Config.Credits).
	pools, credits uint64
	engineCfg      engine.Config
	// down holds the nodes cut off by Isolate and not yet back.
	down map[int]bool
}

// Stats counts what the network carried.
type Stats struct {
	Messages  int
	Delivered int
	Dropped   int // sent over a cut link
	Fetches   int // items asked for because one they rest on was missing
}

type link struct {
	a, b    int
	latency Time
	cut     bool
}

func key(a, b int) [2]int {
	if a > b {
		a, b = b, a
	}
	return [2]int{a, b}
}

// New builds the network: every node follows the whole series, and links
// form a ring plus Degree random links per node.
func New(cfg Config) (*Sim, error) {
	if cfg.Nodes < 1 || cfg.Series == nil {
		return nil, errors.New("sim: need at least one node and a series")
	}
	if cfg.MaxLatency < cfg.MinLatency {
		return nil, errors.New("sim: MaxLatency below MinLatency")
	}
	// A node's defaults: the default node policy's (C51).
	ec := nodepolicy.Default().EngineConfig(seriesver.Config{})
	if cfg.Engine != nil {
		ec = *cfg.Engine
	}
	s := &Sim{cfg: cfg, s: cfg.Series, rnd: rand.New(rand.NewSource(cfg.Seed)), links: map[[2]int]*link{}}
	s.credits = cfg.Series.Credits()
	if cfg.Credits > 0 && cfg.Credits < s.credits {
		s.credits = cfg.Credits
	}
	size := cfg.Series.Params().PoolSize
	s.pools = (s.credits + size - 1) / size
	s.credits = min(s.pools*size, cfg.Series.Credits())
	s.engineCfg = ec
	for i := 0; i < cfg.Nodes; i++ {
		e, err := s.newEngine()
		if err != nil {
			return nil, err
		}
		s.nodes = append(s.nodes, &Node{
			ID: i, Eng: e, sim: s,
			nonce: uint64(s.rnd.Int63()), // a random start, so the lottery differs by seed
		})
	}
	if cfg.Nodes > 1 {
		for i := 0; i < cfg.Nodes; i++ {
			s.Link(i, (i+1)%cfg.Nodes)
			for d := 0; d < cfg.Degree; d++ {
				if j := s.rnd.Intn(cfg.Nodes); j != i {
					s.Link(i, j)
				}
			}
		}
	}
	return s, nil
}

// newEngine makes one node's engine, following the whole series.
func (s *Sim) newEngine() (*engine.Engine, error) {
	c := s.engineCfg
	// Virtual time for what the credit pools date, so a run is the same
	// to the last hash (a config's own clock is kept).
	if c.Credit.Now == nil {
		c.Credit.Now = s.clock
	}
	if c.Versions.Pools.Now == nil {
		c.Versions.Pools.Now = s.clock
	}
	e := engine.New(c)
	e.AddSeries(s.s)
	if err := e.FollowSeries(s.s.ID()); err != nil {
		return nil, err
	}
	return e, nil
}

// Pools returns how many pools the run uses, from pool 0 (Config.Credits).
func (s *Sim) Pools() uint64 { return s.pools }

// Credits returns how many credits the run uses, from serial 0.
func (s *Sim) Credits() uint64 { return s.credits }

// clock gives the histories the virtual time as their first-seen clock.
func (s *Sim) clock() timeT { return epoch.Add(durationOf(s.now)) }

// Link connects two nodes, if they are not already linked, with a latency
// drawn from the configured range.
func (s *Sim) Link(a, b int) {
	if a == b {
		return
	}
	k := key(a, b)
	if _, ok := s.links[k]; ok {
		return
	}
	lat := s.cfg.MinLatency
	if d := s.cfg.MaxLatency - s.cfg.MinLatency; d > 0 {
		lat += Time(s.rnd.Int63n(int64(d) + 1))
	}
	s.links[k] = &link{a: k[0], b: k[1], latency: lat}
	s.nodes[a].nbrs = append(s.nodes[a].nbrs, b)
	s.nodes[b].nbrs = append(s.nodes[b].nbrs, a)
}

// Nodes returns the nodes.
func (s *Sim) Nodes() []*Node { return s.nodes }

// Node returns node i.
func (s *Sim) Node(i int) *Node { return s.nodes[i] }

// Stats returns the network counters so far.
func (s *Sim) Stats() Stats { return s.stats }

// At runs fn at time t (or now, if t is past).
func (s *Sim) At(t Time, fn func()) {
	if t < s.now {
		t = s.now
	}
	s.seq++
	heap.Push(&s.q, &event{at: t, seq: s.seq, fn: fn})
}

// After runs fn d from now.
func (s *Sim) After(d Time, fn func()) { s.At(s.now+d, fn) }

// Every runs fn every period from now until it returns false, or until
// the run stops.
func (s *Sim) Every(period Time, fn func() bool) {
	var tick func()
	tick = func() {
		if fn() {
			s.After(period, tick)
		}
	}
	s.After(period, tick)
}

// RunUntil handles events in time order until time t; events after t
// stay queued.
func (s *Sim) RunUntil(t Time) {
	for s.q.Len() > 0 && s.q[0].at <= t && !s.Interrupted() {
		ev := heap.Pop(&s.q).(*event)
		s.now = ev.at
		ev.fn()
	}
	if s.now < t {
		s.now = t
	}
}

// ctx is Config.Ctx, or a context never done.
func (s *Sim) ctx() context.Context {
	if s.cfg.Ctx != nil {
		return s.cfg.Ctx
	}
	return context.Background()
}

// Interrupted reports whether Config.Ctx is done (RED-147).
func (s *Sim) Interrupted() bool {
	return s.cfg.Ctx != nil && s.cfg.Ctx.Err() != nil
}

// Run handles events for d of virtual time.
func (s *Sim) Run(d Time) { s.RunUntil(s.now + d) }

// Settle runs until no message is in flight and nothing is scheduled
// before limit, or until limit. Recurring work keeps the queue busy, so
// stop it first (see Builder.Stop).
func (s *Sim) Settle(limit Time) {
	end := s.now + limit
	for s.q.Len() > 0 && s.q[0].at <= end && !s.Interrupted() {
		ev := heap.Pop(&s.q).(*event)
		s.now = ev.at
		ev.fn()
	}
}

// Partition cuts every link between nodes of different groups. Nodes not
// named stay linked to everyone they were linked to.
func (s *Sim) Partition(groups ...[]int) {
	side := map[int]int{}
	for g, ns := range groups {
		for _, n := range ns {
			side[n] = g + 1
		}
	}
	for _, l := range s.links {
		ga, gb := side[l.a], side[l.b]
		if ga != 0 && gb != 0 && ga != gb {
			l.cut = true
		}
	}
}

// Heal restores every cut link, and the two ends of each exchange every
// credit-path item they took, as two nodes reconnecting would catch up.
func (s *Sim) Heal() {
	var healed []*link
	for _, l := range s.links {
		if l.cut {
			l.cut = false
			healed = append(healed, l)
		}
	}
	sort.Slice(healed, func(i, j int) bool {
		if healed[i].a != healed[j].a {
			return healed[i].a < healed[j].a
		}
		return healed[i].b < healed[j].b
	})
	for _, l := range healed {
		s.nodes[l.a].syncCredit(l.b)
		s.nodes[l.b].syncCredit(l.a)
	}
}

// Isolate cuts every link of node i: the node leaves the network but
// keeps running (it may still build and pay on its own).
func (s *Sim) Isolate(i int) {
	if s.down == nil {
		s.down = map[int]bool{}
	}
	s.down[i] = true
	for _, b := range s.nodes[i].nbrs {
		s.links[key(i, b)].cut = true
	}
}

// Rejoin restores node i's links and both ends catch up, as a node
// reconnecting would.
func (s *Sim) Rejoin(i int) {
	delete(s.down, i)
	for _, b := range s.nodes[i].nbrs {
		l := s.links[key(i, b)]
		if !l.cut || s.down[b] {
			// A link to a neighbour still cut off stays cut
			// (ORANGE-054 finding 9, D225).
			continue
		}
		l.cut = false
		s.nodes[i].syncCredit(b)
		s.nodes[b].syncCredit(i)
	}
}

// Restart replaces node i's engine with a new, empty one, as a node that
// lost its data and starts again, then catches it up from its
// neighbours. Its links are restored too.
func (s *Sim) Restart(i int) error {
	e, err := s.newEngine()
	if err != nil {
		return err
	}
	n := s.nodes[i]
	n.Eng = e
	n.cr = nil
	delete(s.down, i)
	for _, b := range n.nbrs {
		if s.down[b] {
			continue // still cut off (ORANGE-054 finding 9)
		}
		s.links[key(i, b)].cut = false
		s.nodes[b].syncCredit(i)
	}
	return nil
}

// Down reports whether node i is cut off (Isolate) and not yet back.
func (s *Sim) Down(i int) bool { return s.down[i] }

// Linked reports whether a and b have a link that is up.
func (s *Sim) Linked(a, b int) bool {
	l, ok := s.links[key(a, b)]
	return ok && !l.cut
}

// send delivers m from a to b after the link's latency; a message over a
// cut link is lost.
func (s *Sim) send(from, to int, m msg) {
	s.stats.Messages++
	l := s.links[key(from, to)]
	if l == nil || l.cut {
		s.stats.Dropped++
		return
	}
	s.At(s.now+l.latency, func() {
		if l.cut {
			s.stats.Dropped++
			return
		}
		s.stats.Delivered++
		s.nodes[to].receive(from, m)
	})
}

// msg is one simulated message.
type msg struct {
	kind msgKind
	tx   *tx.Tx
	want hash.Hash
	// A credit entry, a pool entry, a leveled layer on a target of the
	// pool with id pid, or a release.
	ce  *credit.Entry
	pe  *poolentry.Entry
	lv  layer.Leveled
	pid hash.Hash
	rel *series.Release
}

type msgKind int

const (
	msgCreditTx    msgKind = iota // a transaction held per credit
	msgCreditEntry                // a credit entry
	msgPoolEntry                  // a pool entry
	msgLeveled                    // a leveled layer
	msgRelease                    // a batch release
	msgGetItem                    // asks for the credit-path item want
	msgGetLayersOn                // asks for the leveled layers on target want
)

type event struct {
	at  Time
	seq uint64
	fn  func()
}

type events []*event

func (q events) Len() int { return len(q) }
func (q events) Less(i, j int) bool {
	if q[i].at != q[j].at {
		return q[i].at < q[j].at
	}
	return q[i].seq < q[j].seq
}
func (q events) Swap(i, j int) { q[i], q[j] = q[j], q[i] }
func (q *events) Push(x any)   { *q = append(*q, x.(*event)) }
func (q *events) Pop() any {
	old := *q
	x := old[len(old)-1]
	*q = old[:len(old)-1]
	return x
}
