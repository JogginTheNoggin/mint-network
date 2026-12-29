package store_test

import (
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/store"
)

// TestDurableGroupCommit appends from many goroutines, each waiting for
// its own record outside the caller's lock, while the log is rewritten and
// finally closed, and checks that every record is read back and no wait
// fails.
func TestDurableGroupCommit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pool.log")
	l, _, err := store.Open(path, store.Options{})
	if err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex // the node's lock: every call but Durable runs under it
	var all []store.Record
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for i := 0; i < 50; i++ {
				rec := store.Record{Kind: store.KindTx, Data: []byte{byte(g), byte(i)}}
				mu.Lock()
				tk, err := l.AppendLater(rec)
				all = append(all, rec)
				if g == 0 && i == 25 {
					// Compact in the middle of the waits.
					if err := l.Rewrite(all); err != nil {
						t.Error(err)
					}
				}
				mu.Unlock()
				if err != nil {
					t.Error(err)
					return
				}
				if err := l.Durable(tk); err != nil {
					t.Error(err)
					return
				}
			}
		}(g)
	}
	wg.Wait()
	mu.Lock()
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	mu.Unlock()
	l, op, err := store.Open(path, store.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	if len(op.Records) != len(all) {
		t.Fatalf("read back %d records, want %d", len(op.Records), len(all))
	}
}

// RED-010: a failed fsync stops the log. A later sync that succeeds does
// not make the records of the failed one durable, and the log takes no
// more appends.
func TestFailedSyncIsLatched(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pool.log")
	l, _, err := store.Open(path, store.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t1, err := l.AppendLater(store.Record{Kind: store.KindTx, Data: []byte{1}})
	if err != nil {
		t.Fatal(err)
	}
	if err := l.Durable(t1); err != nil {
		t.Fatal(err)
	}
	t2, _ := l.AppendLater(store.Record{Kind: store.KindTx, Data: []byte{2}})
	t3, _ := l.AppendLater(store.Record{Kind: store.KindTx, Data: []byte{3}})
	// The first sync fails and every later one would succeed, as on Linux
	// after a writeback error.
	calls := 0
	restore := store.SetFileSync(func(f *os.File) error {
		calls++
		if calls == 1 {
			return errors.New("injected I/O error")
		}
		return f.Sync()
	})
	defer restore()
	if err := l.Durable(t2); !errors.Is(err, store.ErrFailed) {
		t.Fatalf("failed sync: %v", err)
	}
	if err := l.Durable(t3); !errors.Is(err, store.ErrFailed) {
		t.Fatalf("a waiter behind the failed sync was told %v", err)
	}
	if calls != 1 {
		t.Fatalf("the failed sync was retried: %d calls", calls)
	}
	if err := l.Durable(t1); err != nil {
		t.Fatalf("a record synced before the failure: %v", err)
	}
	if _, err := l.AppendLater(store.Record{Kind: store.KindTx, Data: []byte{4}}); !errors.Is(err, store.ErrFailed) {
		t.Fatalf("append after a failed sync: %v", err)
	}
	if err := l.Rewrite(nil); !errors.Is(err, store.ErrFailed) {
		t.Fatalf("rewrite after a failed sync: %v", err)
	}
	if err := l.Close(); !errors.Is(err, store.ErrFailed) {
		t.Fatalf("close after a failed sync: %v", err)
	}
}

// D301: Rewrite and Close never close the file under a Durable that is
// syncing it. Before, a compaction that closed the old file while a group
// commit synced it made the sync fail, and when that failure landed before
// the rewrite marked its records synced it stopped the log.
func TestNoCloseUnderASync(t *testing.T) {
	for _, name := range []string{"rewrite", "close"} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "pool.log")
			l, _, err := store.Open(path, store.Options{})
			if err != nil {
				t.Fatal(err)
			}
			rec := store.Record{Kind: store.KindTx, Data: []byte{1}}
			tk, err := l.AppendLater(rec)
			if err != nil {
				t.Fatal(err)
			}
			entered := make(chan struct{})
			release := make(chan struct{})
			var once sync.Once
			var syncErr error
			restore := store.SetFileSync(func(f *os.File) error {
				first := false
				once.Do(func() { first = true })
				if first {
					close(entered)
					<-release
					syncErr = f.Sync()
					return syncErr
				}
				return f.Sync()
			})
			defer restore()
			durable := make(chan error, 1)
			go func() { durable <- l.Durable(tk) }()
			<-entered
			done := make(chan error, 1)
			go func() {
				if name == "rewrite" {
					done <- l.Rewrite([]store.Record{rec})
				} else {
					done <- l.Close()
				}
			}()
			select {
			case err := <-done:
				close(release)
				<-durable
				t.Fatalf("%s finished while a sync ran (err %v)", name, err)
			case <-time.After(200 * time.Millisecond):
			}
			close(release)
			if err := <-durable; err != nil {
				t.Fatalf("durable: %v", err)
			}
			if syncErr != nil {
				t.Fatalf("the sync ran on a closed file: %v", syncErr)
			}
			if err := <-done; err != nil {
				t.Fatal(err)
			}
			if name == "rewrite" {
				if err := l.Close(); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}
