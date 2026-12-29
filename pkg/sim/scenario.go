package sim

import (
	"context"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
)

// Net is the shape of a network for a scenario.
type Net struct {
	Nodes                  int  `json:"nodes"`
	Degree                 int  `json:"degree"`
	MinLatency, MaxLatency Time `json:"-"`
	// Builders is how many nodes build and work, spread evenly.
	Builders int `json:"builders"`
	// Tries is each builder's nonces per WorkEvery: its power.
	Tries     uint64 `json:"tries"`
	WorkEvery Time   `json:"work_every_ms"`
	// BuildEvery is how often a builder bundles pending transactions.
	BuildEvery Time `json:"build_every_ms"`
	// Credits limits the run to the first Credits credits, in whole pools (0:
	// all; Config.Credits).
	Credits uint64 `json:"credits,omitempty"`
	// Engine is every node's engine config (Config.Engine; nil: the
	// default node policy's). nodepolicy.Tightest().EngineConfig gives
	// the tightest a node can run with (C51).
	Engine *engine.Config `json:"-"`
	// Ctx, when set, stops the run once done (Config.Ctx, RED-147).
	Ctx context.Context `json:"-"`
}

// DefaultNet is a small busy network: 16 nodes, 4 builders.
func DefaultNet() Net {
	return Net{Nodes: 16, Degree: 2, MinLatency: 20, MaxLatency: 200, Builders: 4, Tries: 64, WorkEvery: 500, BuildEvery: 2 * Second}
}

func (n Net) sim(seed int64, s *series.Series) (*Sim, error) {
	return New(Config{Seed: seed, Nodes: n.Nodes, Degree: n.Degree, MinLatency: n.MinLatency, MaxLatency: n.MaxLatency, Series: s, Credits: n.Credits, Engine: n.Engine, Ctx: n.Ctx})
}
