package cli

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/filter"
)

// S8-18 (D399): poon demo runs on the credit path: claims and payments
// are held per credit, built into credit entries that pool entries list,
// a layer is a pool entry layer, and the store reads its payment's
// settlement level; the rival history and the honest one's return are
// played out on pool entries.
func TestS818DemoRunsOnTheCreditPath(t *testing.T) {
	var out bytes.Buffer
	if err := demo(&out, false); err != nil {
		t.Fatalf("demo: %v\n%s", err, out.String())
	}
	got := out.String()
	for _, want := range []string{
		"on the credit path",
		"builds credit entry",
		"builds pool entry",
		"adds a pool entry layer",
		"reads the store's payment: level pool-entry, selected true",
		"reads the store's payment: level credit-entry, selected false",
		"store's payment selected again: true (level pool-entry)",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the demo never says %q:\n%s", want, got)
		}
	}
	// Nothing of the pool-wide path: no pool-wide entry is built.
	if strings.Contains(got, "builds entry") {
		t.Errorf("the demo builds a pool-wide entry:\n%s", got)
	}
}

// S8-18 (D400): help names every step 8 command, flag and kind, and
// completion offers them: batch, proof and build credit|pool as
// subcommands, -since, -level and -work auto, and every
// watch kind.
func TestS818HelpAndCompletionNameStep8(t *testing.T) {
	for _, want := range []string{
		"poon batch new|sign|info|check|list|add",
		"poon proof head|credit|check",
		"poon build credit|pool",
		"-work N|auto",
		"-level L -target HASH",
		"-since",
	} {
		if !strings.Contains(usage, want) {
			t.Errorf("the usage never names %q", want)
		}
	}
	watch := commandUsage("watch")
	var kinds []string
	for _, k := range filter.Kinds {
		kinds = append(kinds, string(k))
		if !slices.Contains(strings.Fields(watch), string(k)) {
			t.Errorf("poon help watch never names the kind %q:\n%s", k, watch)
		}
	}

	for _, c := range []struct {
		words []string
		want  []string
	}{
		{[]string{"batch", ""}, []string{"new", "sign", "info", "check", "list", "add"}},
		{[]string{"proof", ""}, []string{"head", "credit", "check"}},
		{[]string{"build", ""}, []string{"credit", "pool"}},
		// pay's and address's -credit-path went with the pool-wide reads
		// (CO-12a, D610).
		{[]string{"pay", "-cr"}, nil},
		{[]string{"address", "-cr"}, nil},
		{[]string{"proof", "credit", "-si"}, []string{"-since"}},
		{[]string{"watch", "-kind", ""}, kinds},
		{[]string{"watch", "-kind", "pool"}, []string{"pool-entry"}},
		{[]string{"work", "-level", ""}, []string{"batch", "pool-entry", "credit-entry", "transaction"}},
		{[]string{"bounty", "post", "-level", ""}, []string{"batch", "pool-entry", "credit-entry", "transaction"}},
		{[]string{"build", "credit", "-work", ""}, []string{"auto"}},
		{[]string{"claim", "-work", "a"}, []string{"auto"}},
	} {
		got := complete(c.words[:len(c.words)-1], c.words[len(c.words)-1])
		if !slices.Equal(got, c.want) {
			t.Errorf("complete %q: %q, want %q", c.words, got, c.want)
		}
	}
}

// S8-18 (D400): the hints and doctor's fix for a release name poon batch
// add, the command that replaces poon series add-release.
func TestS818HintsNameTheBatchCommand(t *testing.T) {
	for _, h := range []string{waitingHint, batchNote} {
		if !strings.Contains(h, "poon batch add") || strings.Contains(h, "add-release") {
			t.Errorf("hint %q", h)
		}
	}
}
