package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/sim"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

const simUsage = `poon sim: run the network simulator on a series (default: the built-in default series)

Usage: poon sim SCENARIO [flags]

  load        payments under load: agreement, conservation, payments included
  partition   split the network, heal it: every node must end on the
              heavier side
  churn       nodes leave, rejoin and restart with no data under load
  cluster     real poon nodes on this machine over real sockets, in real
              time: payments, building, kills and restarts, bad peers;
              every node must end on the same history (poon sim cluster -h)
  sandbox     real poon nodes kept running until Ctrl-C, paying and
              building, for you to join with a node of your own
              (poon sim sandbox -h)

load, partition and churn run in one process, on the nodes' engines, on
the credit path: payments held per credit, built into credit entries and
pool entries, and weighed by leveled layers at the pool entry, credit
entry and transaction levels. Each node runs with the default node
policy's limits.

-series picks the series: default, testnet, testnet-quick, example (the
worked example's) or a series file. -pools runs on its first pools only.
-min-entry-strength and -min-layer-strength lower (or raise) the series'
floors for the run, on a copy marked as a test series, so its id is its
own; every other rule stays the same. The simulator grinds real hashes,
so at the default series' floors (20 and 24 bits) a run takes minutes;
-tries follows the layer floor unless given.

Every run is deterministic for its -seed. Results are JSON, with the
series used under "series". load, partition and churn exit 1 when
nothing was tested ("vacuous": true: no payment included, or the sides
of a partition never differed).
An interrupt (Ctrl-C) stops a run where it is: the partial result is
written with "interrupted": true and it exits 1.
`

// simFlags are the network flags every scenario takes.
type simFlags struct {
	seed                          *int64
	runs                          *int
	nodes, degree, builders       *int
	tries                         *uint64
	minLat, maxLat, work, build   *int64
	duration, payEvery, partition *int64
	series, minEntry, minLayer    *string
	pools                         *uint64
	churnEvery, down              *int64
	restart                       *float64
}

func addSim(fs *flag.FlagSet) *simFlags {
	d := sim.DefaultNet()
	return &simFlags{
		seed:       fs.Int64("seed", 1, "first seed"),
		runs:       fs.Int("runs", 1, "runs, with seeds from -seed up"),
		nodes:      fs.Int("nodes", d.Nodes, "full nodes"),
		degree:     fs.Int("degree", d.Degree, "random links each node starts, besides the ring"),
		builders:   fs.Int("builders", d.Builders, "nodes that build and add work"),
		tries:      fs.Uint64("tries", 0, "nonces per builder per pool per work period (0: auto, from the layer floor: at least 64, about one layer at the floor per period across the builders)"),
		minLat:     fs.Int64("min-latency", int64(d.MinLatency), "least one-way link delay, ms"),
		maxLat:     fs.Int64("max-latency", int64(d.MaxLatency), "greatest one-way link delay, ms"),
		work:       fs.Int64("work-every", int64(d.WorkEvery), "work period, ms"),
		build:      fs.Int64("build-every", int64(d.BuildEvery), "how often builders bundle, ms"),
		duration:   fs.Int64("duration", 60000, "how long payments run, ms"),
		payEvery:   fs.Int64("pay-every", 300, "one payment every this many ms"),
		partition:  fs.Int64("split", 30000, "partition: how long the network stays split, ms"),
		series:     fs.String("series", "default", "the series: default, testnet, testnet-quick, example, or a series file"),
		minEntry:   fs.String("min-entry-strength", "", "run with this entry floor instead of the series' own, on a test copy of the series"),
		minLayer:   fs.String("min-layer-strength", "", "run with this layer floor instead of the series' own, on a test copy of the series"),
		pools:      fs.Uint64("pools", 2, "run on the series' first this many pools only (0: every pool); every node still follows the whole series"),
		churnEvery: fs.Int64("churn-every", 3000, "churn: a node goes down every this many ms"),
		down:       fs.Int64("down", 4000, "churn: how long a node stays down, ms"),
		restart:    fs.Float64("restart", 0.5, "churn: the share of downs that restart with no data (the rest rejoin with what they held)"),
	}
}

// simSeries is the series a run used, as the output shows it.
type simSeries struct {
	Name string `json:"name"`
	ID   string `json:"id"`
	// Base is the series' own id when the run used a test copy with
	// other floors.
	Base             string `json:"base_id,omitempty"`
	Test             bool   `json:"test,omitempty"`
	MinEntryStrength uint16 `json:"min_entry_strength"`
	MinLayerStrength uint16 `json:"min_layer_strength"`
	Pools            uint64 `json:"pools"`
	PoolsTotal       uint64 `json:"pools_total"`
	Tries            uint64 `json:"tries"`
}

// simSeriesOf resolves -series and the floor flags: a built-in series by
// name or full id, the worked example's, or a file. Other floors make a
// copy marked as a test series (D221), so its id is never the series'
// own; every other rule is kept (D223).
func (f *simFlags) simSeriesOf() (*series.Series, simSeries, error) {
	return resolveSimSeries(*f.series, *f.minEntry, *f.minLayer, *f.pools)
}

// resolveSimSeries is simSeriesOf for any command that takes the same
// flags (poon sim and poon sim cluster).
func resolveSimSeries(name, minEntry, minLayer string, pools uint64) (*series.Series, simSeries, error) {
	var p series.Params
	switch strings.ToLower(name) {
	case rpc.BuiltinDefault, series.ReserveID:
		p, name = series.Reserve(), rpc.BuiltinDefault
	case rpc.BuiltinTestnet, series.TestnetID:
		p, name = series.Testnet(), rpc.BuiltinTestnet
	case rpc.BuiltinQuickTestnet, series.QuickTestnetID:
		p, name = series.QuickTestnet(), rpc.BuiltinQuickTestnet
	case "example":
		p = testutil.ExampleParams()
	default:
		s, err := readSeriesFile(name)
		if err != nil {
			return nil, simSeries{}, fmt.Errorf("-series: %w (or give default, testnet, testnet-quick or example)", err)
		}
		p = s.Params()
	}
	base, err := series.New(p)
	if err != nil {
		return nil, simSeries{}, err
	}
	changed := false
	for _, fl := range []struct {
		v    string
		flag string
		into *uint16
	}{{minEntry, "min-entry-strength", &p.MinEntryStrength}, {minLayer, "min-layer-strength", &p.MinLayerStrength}} {
		if fl.v == "" {
			continue
		}
		n, err := strconv.ParseUint(fl.v, 10, 16)
		if err != nil || n > 256 {
			return nil, simSeries{}, fmt.Errorf("-%s: a strength from 0 to 256", fl.flag)
		}
		if uint16(n) != *fl.into {
			*fl.into, changed = uint16(n), true
		}
	}
	if changed {
		p.Test = true
	}
	s, err := series.New(p)
	if err != nil {
		return nil, simSeries{}, err
	}
	info := simSeries{Name: name, ID: s.ID().String(), Test: p.Test, MinEntryStrength: p.MinEntryStrength, MinLayerStrength: p.MinLayerStrength, PoolsTotal: s.PoolCount()}
	if changed {
		info.Base = base.ID().String()
	}
	info.Pools = s.PoolCount()
	if pools > 0 && pools < info.Pools {
		info.Pools = pools
	}
	return s, info, nil
}

// autoTries is -tries 0: at least 64 (the worked example's), else about
// one layer at the floor per work period across the builders.
func autoTries(floor uint16, builders int) uint64 {
	n := uint64(64)
	if builders < 1 {
		builders = 1
	}
	if floor < 63 {
		if t := (uint64(1) << floor) / uint64(builders); t > n {
			n = t
		}
	} else {
		n = 1 << 62
	}
	return n
}

func (f *simFlags) net(s *series.Series, info *simSeries) sim.Net {
	tries := *f.tries
	if tries == 0 {
		tries = autoTries(uint16(s.MinLayerStrength()), *f.builders)
	}
	info.Tries = tries
	return sim.Net{
		Nodes: *f.nodes, Degree: *f.degree, Builders: *f.builders, Tries: tries,
		MinLatency: sim.Time(*f.minLat), MaxLatency: sim.Time(*f.maxLat),
		WorkEvery: sim.Time(*f.work), BuildEvery: sim.Time(*f.build),
		Credits: info.Pools * s.Params().PoolSize,
	}
}

func simCmd(args []string, out io.Writer) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		fmt.Fprint(out, simUsage)
		return nil
	}
	if args[0] == "cluster" {
		return clusterCmd(args[1:], out)
	}
	if args[0] == "sandbox" {
		return sandboxCmd(args[1:], out)
	}
	fs := newFlagSet("sim "+args[0], out)
	f := addSim(fs)
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	if err := flagsFor(fs, args[0], map[string][]string{
		"duration": {"load", "churn"}, "pay-every": {"load", "churn"},
		"churn-every": {"churn"}, "down": {"churn"}, "restart": {"churn"},
		"split": {"partition"},
	}); err != nil {
		return err
	}
	if *f.runs < 1 {
		return errors.New("-runs must be at least 1")
	}
	s, info, err := f.simSeriesOf()
	if err != nil {
		return err
	}
	n := f.net(s, &info)
	// An interrupt (Ctrl-C, SIGTERM) stops the run where it is, and the
	// partial result is written with "interrupted": true (RED-147).
	ctx := contextOf(out)
	n.Ctx = ctx
	stopped := func() bool { return ctx.Err() != nil }
	var results []any
	vacuous := false
	switch args[0] {
	case "load":
		for i := 0; i < *f.runs; i++ {
			r, err := sim.Load(*f.seed+int64(i), n, s, sim.Time(*f.payEvery), sim.Time(*f.duration))
			if err != nil {
				return err
			}
			vacuous = vacuous || r.Vacuous
			results = append(results, struct {
				Series simSeries `json:"series"`
				sim.LoadReport
				Interrupted bool `json:"interrupted,omitempty"`
			}{info, r, stopped()})
			if stopped() {
				break
			}
		}
	case "partition":
		for i := 0; i < *f.runs; i++ {
			r, err := sim.Partition(*f.seed+int64(i), n, s, sim.Time(*f.partition))
			if err != nil {
				return err
			}
			vacuous = vacuous || r.Vacuous
			results = append(results, struct {
				Series simSeries `json:"series"`
				sim.PartitionReport
				Interrupted bool `json:"interrupted,omitempty"`
			}{info, r, stopped()})
			if stopped() {
				break
			}
		}
	case "churn":
		c := sim.ChurnConfig{Net: n, PayEvery: sim.Time(*f.payEvery), Duration: sim.Time(*f.duration), Every: sim.Time(*f.churnEvery), Down: sim.Time(*f.down), Restart: *f.restart}
		for i := 0; i < *f.runs; i++ {
			r, err := sim.Churn(*f.seed+int64(i), c, s)
			if err != nil {
				return err
			}
			vacuous = vacuous || r.Vacuous
			results = append(results, struct {
				Series simSeries `json:"series"`
				sim.ChurnReport
				Interrupted bool `json:"interrupted,omitempty"`
			}{info, r, stopped()})
			if stopped() {
				break
			}
		}
	default:
		return fmt.Errorf("unknown scenario %q\n\n%s", args[0], simUsage)
	}
	var err2 error
	if len(results) == 1 {
		err2 = writeJSON(out, results[0])
	} else {
		err2 = writeJSON(out, results)
	}
	switch {
	case err2 != nil:
	case stopped():
		err2 = errInterrupted
	case vacuous:
		err2 = errVacuous
	}
	return err2
}

// errInterrupted is the error of a run an interrupt stopped (RED-147).
var errInterrupted = errors.New(`interrupted: the run was stopped and the partial result is above ("interrupted": true)`)

// errVacuous is the error of a run that settled nothing (RED-143): its
// agreement and conservation held without testing anything.
var errVacuous = errors.New(`nothing was settled, so agreement and conservation were not tested (see "vacuous" in the result); lower the floors with -min-entry-strength and -min-layer-strength, or run longer`)
