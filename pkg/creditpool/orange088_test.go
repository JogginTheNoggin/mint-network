package creditpool_test

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"runtime/pprof"
	"strconv"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// Orange R76 C (ORANGE-088, S9-07, G24.3): pool size against the cost of
// one height at the PP 8 cap (one credit entry for every credit of the
// pool in each pool entry, one payment each). For each pool size it
// reports the builder's pool entry build, the receiver's intake of the
// credit entries and the pool entry, the pool entry's bytes, and the
// memory one followed pool holds after n heights. Gated: ORANGE088=1;
// O88_SIZES (comma list) and O88_HEIGHTS set the sweep.

func heapNow() uint64 {
	runtime.GC()
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return m.HeapAlloc
}

func o88Sizes() []uint64 {
	out := []uint64{4, 8, 16, 32, 64, 128, 256, 512, 1024}
	if v := os.Getenv("O88_SIZES"); v != "" {
		out = nil
		for _, f := range splitComma(v) {
			n, err := strconv.ParseUint(f, 10, 64)
			if err == nil {
				out = append(out, n)
			}
		}
	}
	return out
}

func splitComma(s string) []string {
	var out []string
	start := 0
	for i := 0; i <= len(s); i++ {
		if i == len(s) || s[i] == ',' {
			if i > start {
				out = append(out, s[start:i])
			}
			start = i + 1
		}
	}
	return out
}

func TestOrange088PoolSizeSweep(t *testing.T) {
	if os.Getenv("ORANGE088") == "" {
		t.Skip("measurement: ORANGE088=1")
	}
	heights := 0 // 0: 8,192 payments per pool size, under the witness list
	if v, err := strconv.Atoi(os.Getenv("O88_HEIGHTS")); err == nil && v > 0 {
		heights = v
	}
	fmt.Printf("O88 size heights build_us_per_height build_us_per_ce recv_us_per_height recv_us_per_tx pe_bytes pe_bytes_per_ce ce_bytes heap_kib_per_pool heap_b_per_tx recv_ce_us_per_height recv_pe_us_per_height cold_us_per_tx\n")
	for _, size := range o88Sizes() {
		p := testutil.ExampleParams()
		p.PoolSize, p.MinEntryStrength, p.MinLayerStrength = size, 0, 0
		p.Supply = 100
		p = testutil.WithCredits(p, size)
		s := testutil.MustSeries(p)
		heights := heights
		if heights == 0 {
			heights = max(int(8192/size), 4)
		}
		k := testutil.NewKeys(s)
		first, _ := s.PoolRange(0)
		h := s.Hash()
		pool := s.PoolID(0)

		// Payments: a claim, then spends of the last output.
		last := make([]*tx.Tx, size)
		txs := make([][]*tx.Tx, heights)
		for i := range txs {
			row := make([]*tx.Tx, size)
			for c := range row {
				serial := first + uint64(c)
				name := fmt.Sprintf("owner%d", c%16)
				if last[c] == nil {
					row[c] = k.Claim(serial, testutil.P(name, 100))
				} else {
					row[c] = k.Spend(serial, []testutil.In{k.Out(last[c], 0, name)}, testutil.P(name, 100))
				}
				last[c] = row[c]
			}
			txs[i] = row
		}

		// Builder side: credit entries per credit (independent of the
		// pool size), then the pool entry, timed alone.
		heads, err := poolentry.HeadsOf(s, 0)
		if err != nil {
			t.Fatal(err)
		}
		prevPool := poolentry.Root(h, pool)
		prevCE := make([]hash.Hash, size)
		for c := range prevCE {
			prevCE[c] = credit.Root(h, pool, first+uint64(c))
		}
		var steps []step
		var buildDur time.Duration
		ceBytes := 0
		for i := 0; i < heights; i++ {
			st := step{}
			for c := range prevCE {
				e, eh, err := credit.Build(context.Background(), s, first+uint64(c), prevCE[c], []*tx.Tx{txs[i][c]}, 0, 1<<20)
				if err != nil {
					t.Fatal(err)
				}
				st.ces, prevCE[c] = append(st.ces, e), eh
				ceBytes += e.Size()
			}
			// Build sets the head table on a copy? Time Build, then
			// Check moves the table, as the bench helper does.
			t0 := time.Now()
			pe, ph, err := poolentry.Build(context.Background(), s, heads, prevPool, st.ces, 0, 1<<20)
			buildDur += time.Since(t0)
			if err != nil {
				t.Fatal(err)
			}
			if _, _, err := poolentry.Check(s, heads, prevPool, pe, st.ces); err != nil {
				t.Fatal(err)
			}
			st.pe, prevPool = pe, ph
			steps = append(steps, st)
		}

		if f := os.Getenv("O88_PROF"); f != "" {
			pf, err := os.Create(fmt.Sprintf("%s-%d.prof", f, size))
			if err != nil {
				t.Fatal(err)
			}
			_ = pprof.StartCPUProfile(pf)
			defer func() { pprof.StopCPUProfile(); pf.Close() }()
		}
		// recv takes the heights in, best of 3. Warm: the series that
		// built them, whose witness list (16,384) already holds every
		// payment, as on a node that took the payments before the
		// entries. Cold: a fresh copy of the series, as in a catch-up.
		recv := func(cold bool) (best, bestCE, bestPE time.Duration) {
			best = time.Duration(1 << 62)
			for r := 0; r < 3; r++ {
				rs := s
				if cold {
					rs = testutil.MustSeries(p)
				}
				cs := creditpool.New(rs, creditpool.Config{}, func(uint64) bool { return true })
				var dCE, dPE time.Duration
				for _, st := range steps {
					t0 := time.Now()
					for _, ce := range st.ces {
						if _, err := cs.AddCreditEntry(ce, creditpool.Sender{}); err != nil {
							t.Fatal(err)
						}
					}
					t1 := time.Now()
					r, err := cs.AddPoolEntry(0, st.pe, creditpool.Sender{})
					if err != nil || r.Missing || r.Deferred {
						t.Fatal(r, err)
					}
					dCE, dPE = dCE+t1.Sub(t0), dPE+time.Since(t1)
				}
				if d := dCE + dPE; d < best {
					best, bestCE, bestPE = d, dCE, dPE
				}
			}
			return
		}
		best, bestCE, bestPE := recv(false)
		cold, _, _ := recv(true)
		bn := &bench{s: s, k: k, first: first}

		// Memory one followed pool holds after the heights (heap delta of
		// a fresh intake, everything else already allocated).
		before := heapNow()
		cs := creditpool.New(s, creditpool.Config{}, func(uint64) bool { return true })
		bn.add(t, cs, steps)
		after := heapNow()
		runtime.KeepAlive(cs)
		var heap uint64
		if after > before {
			heap = after - before
		}

		peBytes := steps[0].pe.Size()
		fmt.Printf("O88 %d %d %.1f %.3f %.1f %.2f %d %.1f %d %.1f %.0f %.1f %.1f %.2f\n",
			size, heights,
			float64(buildDur.Microseconds())/float64(heights),
			float64(buildDur.Nanoseconds())/1e3/float64(heights)/float64(size),
			float64(best.Microseconds())/float64(heights),
			float64(best.Nanoseconds())/1e3/float64(heights)/float64(size),
			peBytes, float64(peBytes)/float64(size),
			ceBytes/(heights*int(size)),
			float64(heap)/1024,
			float64(heap)/float64(size)/float64(heights),
			float64(bestCE.Microseconds())/float64(heights), float64(bestPE.Microseconds())/float64(heights),
			float64(cold.Nanoseconds())/1e3/float64(heights)/float64(size))
	}
}

// TestOrange088HeadTable is the head table alone per followed pool (D243):
// build time and heap of the initial table, one credit's head set, and
// the head proof's bytes, at pool sizes up to pool_ceiling's default.
func TestOrange088HeadTable(t *testing.T) {
	if os.Getenv("ORANGE088") == "" {
		t.Skip("measurement: ORANGE088=1")
	}
	fmt.Printf("O88H size depth build_us heap_bytes heap_b_per_credit set_ns proof_bytes\n")
	for _, size := range []uint64{4, 8, 16, 32, 64, 128, 256, 1024, 4096, 1 << 16, 1 << 20} {
		p := testutil.ExampleParams()
		p.PoolSize = size
		p = testutil.WithCredits(p, size)
		s := testutil.MustSeries(p)
		reps := 1
		if size <= 4096 {
			reps = int(1<<16/size) + 1
		}
		t0 := time.Now()
		for r := 0; r < reps; r++ {
			if _, err := poolentry.HeadsOf(s, 0); err != nil {
				t.Fatal(err)
			}
		}
		build := time.Since(t0) / time.Duration(reps)

		const keep = 8
		before := heapNow()
		hs := make([]*poolentry.Heads, keep)
		for i := range hs {
			hs[i], _ = poolentry.HeadsOf(s, 0)
		}
		after := heapNow()
		heap := (after - before) / keep
		runtime.KeepAlive(hs)

		first, _ := s.PoolRange(0)
		tb := hs[0]
		const sets = 20000
		t1 := time.Now()
		for i := uint64(0); i < sets; i++ {
			tb.Set(first+i%size, hash.Hash{byte(i), byte(i >> 8)})
		}
		set := time.Since(t1) / sets

		fmt.Printf("O88H %d %d %.1f %d %.1f %d %d\n", size, poolentry.Depth(size),
			float64(build.Nanoseconds())/1e3, heap, float64(heap)/float64(size),
			set.Nanoseconds(), hash.Size*poolentry.Depth(size))
	}
}
