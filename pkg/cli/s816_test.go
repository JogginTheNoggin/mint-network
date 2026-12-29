package cli

import (
	"strings"
	"testing"
)

// S9-03: the views print a renamed field under its credit-series name
// only, in JSON and in a table. Since CU-09 a batch row, too, prints its
// ranges under the new names only, so a table shows the new names and no
// old one.
func TestS816TableShowsTheNewNameOnly(t *testing.T) {
	// The pool-wide holding row went with its view (CO-12a). CU-09: a batch row prints only the new range names; the old ones
	// went once GUI White confirmed C-G1.
	rows := []batchRow{{Batch: 1, StartCredit: 8, EndCredit: 15, StartPool: 2, EndPool: 3}}
	js := render(t, rows)
	for _, k := range []string{"start_credit_serial_id", "end_credit_serial_id", "start_pool_serial_id", "end_pool_serial_id"} {
		if !strings.Contains(js, `"`+k+`"`) {
			t.Fatalf("batch row json lacks %s:\n%s", k, js)
		}
	}
	for _, k := range []string{"first_serial", "last_serial", "first_pool", "last_pool"} {
		if strings.Contains(js, `"`+k+`"`) {
			t.Fatalf("batch row json still prints %s:\n%s", k, js)
		}
	}
	tab := render(t, rows, "-o", "table")
	head := strings.Fields(strings.SplitN(tab, "\n", 2)[0])
	has := map[string]bool{}
	for _, h := range head {
		has[strings.ToLower(h)] = true
	}
	for old, nw := range map[string]string{"first_serial": "start_credit_serial_id", "last_serial": "end_credit_serial_id", "first_pool": "start_pool_serial_id", "last_pool": "end_pool_serial_id"} {
		if !has[nw] || has[old] {
			t.Fatalf("table head %v: want %s and not %s", head, nw, old)
		}
	}
}
