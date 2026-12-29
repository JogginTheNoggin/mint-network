package rpc_test

import (
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
)

// CU-17: each row of GET /v1/credit/pools (poon pools -credit-path)
// carries its pool's first and last credit serial, under the names plain
// GET /v1/pools uses, for an implied series and an explicit chain series,
// beside the fields the row had before.
func TestCU17CreditPoolRowsCarryTheCreditRange(t *testing.T) {
	check := func(t *testing.T, f *fixture, s *series.Series) {
		t.Helper()
		id := s.ID()
		r, err := f.c.CreditPools(&id, 0, 0)
		if err != nil || len(r.Rows) == 0 {
			t.Fatalf("credit pools: %+v %v", r, err)
		}
		size := s.Params().PoolSize
		for _, row := range r.Rows {
			first, last := s.PoolRange(row.Pool)
			if row.FirstSerial != first || row.LastSerial != last || last-first+1 != size || first != row.Pool*size {
				t.Fatalf("pool %d: range %d to %d, want %d to %d", row.Pool, row.FirstSerial, row.LastSerial, first, last)
			}
		}
		// The JSON names, beside the old fields (new fields only).
		m := getJSON(t, f, "/v1/credit/pools?series="+id.String()+"&from=1&limit=1")
		rows, _ := m["rows"].([]any)
		if len(rows) != 1 {
			t.Fatalf("rows: %v", m)
		}
		row := rows[0].(map[string]any)
		for _, k := range []string{"pool", "pool_id", "followed", "tip", "height", "weight", "pending", "start_credit_serial_id", "end_credit_serial_id"} {
			if _, ok := row[k]; !ok {
				t.Fatalf("row lacks %q: %v", k, row)
			}
		}
		if row["start_credit_serial_id"] != float64(size) || row["end_credit_serial_id"] != float64(2*size-1) {
			t.Fatalf("pool 1's range: %v", row)
		}
	}
	t.Run("implied", func(t *testing.T) {
		f := newFixture(t)
		check(t, f, f.s)
	})
	t.Run("explicit chain", func(t *testing.T) {
		cf := newChainFixture(t)
		check(t, cf.fixture, cf.s)
	})
}
