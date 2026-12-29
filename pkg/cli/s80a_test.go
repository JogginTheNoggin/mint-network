package cli

import (
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
)

// S9-03 (R80 A, D500, D501): the credit-path forms of poon pools,
// unspent, tx and pending read what a node holds on the credit path, each
// printing the node's JSON; poon layers -entry is dropped, and bad flag
// sets are refused before the node is asked.
func TestS903CreditPathViews(t *testing.T) {
	root := t.TempDir()
	r := []string{"-root", root}
	cli(t, nil, append([]string{"init", "-example", "-listen", "127.0.0.1:0", "-p2p", "off"}, r...)...)
	stop := startNode(t, root+"/policies/default")
	defer stop()

	seed := seedFile(t, strings.Repeat("a1", 32))
	var claim rpc.TxReply
	cli(t, &claim, append([]string{"claim", "-seed-file", seed, "-serial", "5"}, r...)...)

	// Pending, before any build: per credit and per pool.
	var pc []rpc.CreditPendingTx
	cli(t, &pc, append([]string{"pending", "-serial", "5"}, r...)...)
	if len(pc) != 1 || pc[0].TID != claim.TID || pc[0].Tx == "" {
		t.Fatalf("pending -credit-path -serial: %+v", pc)
	}
	var pp rpc.CreditPoolPendingReply
	cli(t, &pp, append([]string{"pending", "-pool", "1"}, r...)...)
	if pp.Pool != 1 || pp.Count != 1 || len(pp.Credits) != 1 || pp.Credits[0].Serial != 5 || len(pp.Credits[0].Txs) != 1 || pp.Credits[0].Txs[0].TID != claim.TID {
		t.Fatalf("pending -credit-path -pool: %+v", pp)
	}
	var tp rpc.CreditTxReply
	cli(t, &tp, append([]string{"tx", "-serial", "5", claim.TID.String()}, r...)...)
	if !tp.Held || !tp.TxPending || tp.Selected || tp.Tx == nil || tp.Tx.Raw != pc[0].Tx || tp.Tx.TID != claim.TID || !tp.Tx.Claim || tp.Tx.Serial != 5 || tp.Serial == nil || *tp.Serial != 5 || tp.Level != "none" && tp.Level != "transaction" {
		t.Fatalf("tx -credit-path, pending: %+v", tp)
	}
	// D502: with no -serial the node finds the credit, here by the
	// pending index.
	var found rpc.CreditTxReply
	cli(t, &found, append([]string{"tx", claim.TID.String()}, r...)...)
	if !found.Held || found.Serial == nil || *found.Serial != 5 || found.Tx == nil || found.Tx.Raw != pc[0].Tx || !found.TxPending {
		t.Fatalf("tx -credit-path with no -serial, pending: %+v", found)
	}
	var pools rpc.CreditPoolsReply
	cli(t, &pools, append([]string{"pools"}, r...)...)
	if pools.Pools == 0 || len(pools.Rows) == 0 || uint64(len(pools.Rows)) > pools.Pools || pools.Rows[1].Pool != 1 || pools.Rows[1].Pending != 1 || pools.Rows[1].Height != 0 {
		t.Fatalf("pools -credit-path before a build: %+v", pools)
	}

	var ce, pe rpc.BuiltReply
	cli(t, &ce, append([]string{"build", "credit", "-serial", "5"}, r...)...)
	cli(t, &pe, append([]string{"build", "pool", "-serial", "5"}, r...)...)

	pools = rpc.CreditPoolsReply{}
	cli(t, &pools, append([]string{"pools", "-from", "1", "-limit", "1"}, r...)...)
	if pools.From != 1 || len(pools.Rows) != 1 || pools.Rows[0].Pool != 1 || !pools.Rows[0].Followed || pools.Rows[0].Tip != pe.Hash || pools.Rows[0].Height != 1 || pools.Rows[0].Weight.IsZero() || pools.Rows[0].Pending != 0 {
		t.Fatalf("pools -credit-path after the build: %+v", pools)
	}
	if pools.Pools > 2 && (pools.Next == nil || *pools.Next != 2) {
		t.Fatalf("pools -credit-path next: %+v", pools)
	}
	tp = rpc.CreditTxReply{}
	cli(t, &tp, append([]string{"tx", "-serial", "5", claim.TID.String()}, r...)...)
	if !tp.Held || tp.TxPending || !tp.Selected || tp.PoolEntry == nil || *tp.PoolEntry != pe.Hash || tp.CreditEntry == nil || *tp.CreditEntry != ce.Hash || tp.Tx == nil || tp.Tx.Raw == "" || len(tp.Tx.Outputs) == 0 || tp.Level == "none" {
		t.Fatalf("tx -credit-path, selected: %+v", tp)
	}
	// D502: no -serial, found in the selected pool entry's credit entry.
	found = rpc.CreditTxReply{}
	cli(t, &found, append([]string{"tx", claim.TID.String()}, r...)...)
	if !found.Held || found.Serial == nil || *found.Serial != 5 || !found.Selected || found.Tx == nil || found.Tx.Raw != tp.Tx.Raw {
		t.Fatalf("tx -credit-path with no -serial, selected: %+v", found)
	}
	var hs []rpc.Holding
	cli(t, &hs, append([]string{"unspent", "-serial", "5"}, r...)...)
	if len(hs) == 0 || hs[0].TID != claim.TID {
		t.Fatalf("unspent -credit-path: %+v", hs)
	}
	pp = rpc.CreditPoolPendingReply{}
	cli(t, &pp, append([]string{"pending", "-pool", "1"}, r...)...)
	if pp.Count != 0 || pp.Credits == nil || len(pp.Credits) != 0 {
		t.Fatalf("pending -credit-path -pool after the build: %+v", pp)
	}
	// A tid the node holds nothing of.
	h := strings.Repeat("ab", 32)
	tp = rpc.CreditTxReply{}
	cli(t, &tp, append([]string{"tx", "-serial", "5", h}, r...)...)
	if tp.Held || tp.Tx != nil || tp.Level != "none" {
		t.Fatalf("tx -credit-path, unknown: %+v", tp)
	}
	found = rpc.CreditTxReply{}
	cli(t, &found, append([]string{"tx", h}, r...)...)
	if found.Held || found.Serial != nil || found.Tx != nil || found.Level != "none" || found.TID.String() != h {
		t.Fatalf("tx -credit-path with no -serial, unknown: %+v", found)
	}

	for _, bad := range [][]string{
		{"pools", "-pool", "1"},
		{"pools", "-limit", "5000"},
		// -credit-path, true only since CO-12a (D610), went with S2
		// (D613): it is an unknown flag, true or false.
		{"pools", "-credit-path"},
		{"pools", "-credit-path=false"},
		{"tx", "-credit-path", h},
		{"unspent", "-credit-path", "-serial", "5"},
		{"pending", "-credit-path", "-pool", "1"},
		{"unspent"},
		{"unspent", "-serial", "5", "-serial", "6"},
		{"unspent", "-pool", "1", "-serial", "5"},
		{"tx", "-serial", "5", "-serial", "6", h},
		{"tx", "-pool", "1", h},
		{"tx", "-serial", "5", "-in-serial", "5", h},
		{"tx", "-serial", "5", "-tid", h, h},
		{"pending"},
		{"pending", "-pool", "1", "-serial", "5"},
		{"pending", "-pool", "1", "-pool", "2"},
		{"pending", "-pool", "1", "-address", h},
		{"layers", "-entry", h},
		{"layers", h},
		{"layers", "-pool", "1"},
	} {
		if _, err := runErr(append(bad, r...)...); err == nil {
			t.Errorf("%v accepted", bad)
		}
	}
}
