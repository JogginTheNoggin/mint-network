package node

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/store"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// BenchmarkO85AgedLogRewrite (ORANGE-085, RED-206): what writing a batch
// version's pool items log again costs once the age timer let go one
// pending entry from it (compactPoolItems): every record is read, its
// credit entry decoded and hashed (poolItemsKept), and all but one are
// written again. Records are KindCreditEntryAt (the arrival time ahead of
// the entry, D352) for empty credit entries; NoSync, so the figure is the
// work, not the disk's flush.
func BenchmarkO85AgedLogRewrite(b *testing.B) {
	s := testutil.ExampleSeries()
	h := s.Hash()
	for _, n := range []int{1024, 16384, 131072} {
		path := filepath.Join(b.TempDir(), "v.log")
		lg, _, err := store.OpenFunc(path, store.Options{NoSync: true}, func(*store.Log, store.Record, store.Loc) error { return nil })
		if err != nil {
			b.Fatal(err)
		}
		at := time.Unix(1_800_000_000, 0)
		for i := 0; i < n; i++ {
			e := &credit.Entry{Pool: s.PoolID(0), Serial: uint64(i % 4), Nonce: uint64(i)}
			e.Previous[0], e.Previous[1], e.Previous[2] = byte(i), byte(i>>8), byte(i>>16)
			if err := lg.Append(creditRecord(e, at)); err != nil {
				b.Fatal(err)
			}
		}
		if err := lg.Close(); err != nil {
			b.Fatal(err)
		}
		b.Run(fmt.Sprintf("records=%d", n), func(b *testing.B) {
			for b.Loop() {
				var keep []store.Loc
				lg, _, err := store.OpenFunc(path, store.Options{NoSync: true}, func(_ *store.Log, rec store.Record, loc store.Loc) error {
					data, _ := creditData(rec)
					e, err := credit.Decode(data)
					if err != nil {
						return err
					}
					_ = credit.HashOf(h, e.Pool, e.Serial, e.Previous, e.TIDs(h), e.Nonce)
					keep = append(keep, loc)
					return nil
				})
				if err != nil {
					b.Fatal(err)
				}
				// All but the first: one let go; the next run reads one
				// fewer, which at these sizes does not move the figure.
				last := append([]store.Loc(nil), keep...)
				if _, err := lg.RewriteFunc(len(last), func(i int) (store.Record, error) { return lg.ReadAt(last[i]) }); err != nil {
					b.Fatal(err)
				}
				if err := lg.Close(); err != nil {
					b.Fatal(err)
				}
			}
			fi, _ := filepathSize(path)
			b.ReportMetric(float64(fi), "logB")
		})
	}
}

func filepathSize(path string) (int64, error) {
	st, err := os.Stat(path)
	if err != nil {
		return 0, err
	}
	return st.Size(), nil
}
