package cli

import (
	"errors"
	"fmt"
	"io"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
)

// creditView is poon pools, unspent, tx and pending on the credit path
// (S9-03, D500; the only form since CO-12a), each printing the node's
// JSON:
//
//   - pools [-from K] [-limit N]: GET /v1/credit/pools
//   - unspent -serial N: GET /v1/credit/holdings
//   - tx [-serial N] TID: GET /v1/credit/tx
//   - pending -pool K | -serial N: GET /v1/credit/pool/pending or
//     GET /v1/credit/pending
func creditView(out io.Writer, o *outputFlags, cl *rpc.Client, name string, v *viewFlags, limit int, from uint64) error {
	f := v.f
	sid, err := v.oneSeries()
	if err != nil {
		return err
	}
	if name == "pools" {
		if limit < 0 || limit > rpc.MaxCreditPoolsPage {
			return fmt.Errorf("-limit must be 0 to %d pools", rpc.MaxCreditPoolsPage)
		}
		r, err := cl.CreditPools(sid, from, limit)
		if err != nil {
			return err
		}
		return o.write(out, r)
	}
	id, err := seriesIDOf(cl, sid)
	if err != nil {
		return err
	}
	if name == "pending" {
		switch {
		case len(f.Pools) == 1 && len(f.Serials) == 0:
			r, err := cl.CreditPoolPending(id, f.Pools[0])
			if err != nil {
				return err
			}
			return o.write(out, r)
		case len(f.Serials) == 1 && len(f.Pools) == 0:
			r, err := cl.CreditPending(id, f.Serials[0])
			if err != nil {
				return err
			}
			return o.write(out, r)
		}
		return errors.New("poon pending needs one -pool or one -serial")
	}
	if name == "tx" {
		return creditTxView(out, o, cl, id, v)
	}
	if len(f.Serials) != 1 {
		return fmt.Errorf("poon %s needs one -serial, the credit", name)
	}
	r, err := cl.CreditHoldings(id, f.Serials[0])
	if err != nil {
		return err
	}
	return o.write(out, r)
}

// creditTxView is poon tx -credit-path [-serial N] TID: with no -serial
// the node finds the credit holding the tid (D502).
func creditTxView(out io.Writer, o *outputFlags, cl *rpc.Client, id hash.Hash, v *viewFlags) error {
	f := v.f
	if len(f.Serials) > 1 {
		return errors.New("poon tx takes at most one -serial, the credit")
	}
	var serial *uint64
	if len(f.Serials) == 1 {
		serial = &f.Serials[0]
	}
	tid, err := hash.Parse(v.pos[0])
	if err != nil {
		return fmt.Errorf("tid: %w", err)
	}
	r, err := cl.CreditTx(id, serial, tid)
	if err != nil {
		return err
	}
	return o.write(out, r)
}
