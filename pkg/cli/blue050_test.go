package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// RED-147 (D226): an interrupt stops an in-memory poon sim run, even one
// whose floors it cannot reach, with the partial result marked.
func TestBlue050SimInterrupt(t *testing.T) {
	for _, args := range [][]string{
		{"sim", "partition", "-series", "testnet-quick", "-min-layer-strength", "40", "-nodes", "4", "-runs", "1"},
		{"sim", "load", "-series", "testnet-quick", "-min-layer-strength", "40", "-nodes", "4"},
	} {
		ctx, cancel := context.WithCancel(context.Background())
		time.AfterFunc(2*time.Second, cancel)
		var out, errOut bytes.Buffer
		began := time.Now()
		err := Run(ctx, args, Stdio{Out: &out, Err: &errOut})
		cancel()
		if took := time.Since(began); took > 30*time.Second {
			t.Fatalf("%v stopped %v after the start", args, took)
		}
		if err == nil || !strings.Contains(err.Error(), "interrupted") {
			t.Fatalf("%v: %v", args, err)
		}
		var r struct{ Interrupted bool }
		if jerr := json.Unmarshal(out.Bytes(), &r); jerr != nil || !r.Interrupted {
			t.Fatalf("%v: partial result %v: %s", args, jerr, out.String())
		}
	}
}
