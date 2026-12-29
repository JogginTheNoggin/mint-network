package cli

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/filter"
)

// RED-234 (BLUE-112, D620): the -kind list in poon -h, filter.md and
// poon.md is filter.Kinds, in order, and every -kind example in poon.md
// names only kinds poon watch takes, so a removed kind cannot be offered
// again.
func TestBlue112WatchKindsInHelpAndDocsAreFilterKinds(t *testing.T) {
	var want []string
	for _, k := range filter.Kinds {
		want = append(want, string(k))
	}
	i := strings.Index(usage, "-kind: ")
	if i < 0 {
		t.Fatal("poon -h lists no -kind values")
	}
	var help []string
	for _, line := range strings.Split(usage[i+len("-kind: "):], "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "poon ") {
			break
		}
		help = append(help, strings.Fields(line)...)
	}
	if !slices.Equal(help, want) {
		t.Errorf("poon -h -kind: %v, filter.Kinds: %v", help, want)
	}

	docs := filepath.Join("..", "..", "docs", "modules")
	code := regexp.MustCompile("`([a-z-]+)`")
	for _, c := range []struct{ page, from, to string }{
		{"filter.md", "- **kind**:", "(`filter.Kinds`)"},
		{"poon.md", "`-tid` and `-kind` (", "), all of them"},
	} {
		b, err := os.ReadFile(filepath.Join(docs, c.page))
		if err != nil {
			t.Fatal(err)
		}
		s := string(b)
		i := strings.Index(s, c.from)
		j := strings.Index(s[max(i, 0):], c.to)
		if i < 0 || j < 0 {
			t.Fatalf("%s: no kind list", c.page)
		}
		var got []string
		for _, m := range code.FindAllStringSubmatch(s[i+len(c.from):i+j], -1) {
			got = append(got, m[1])
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s lists %v, filter.Kinds is %v", c.page, got, want)
		}
	}

	b, err := os.ReadFile(filepath.Join(docs, "poon.md"))
	if err != nil {
		t.Fatal(err)
	}
	examples := regexp.MustCompile(`-kind ([a-z,-]+)`).FindAllStringSubmatch(string(b), -1)
	if len(examples) == 0 {
		t.Fatal("poon.md has no -kind example")
	}
	for _, m := range examples {
		for _, k := range strings.Split(m[1], ",") {
			if !slices.Contains(want, k) {
				t.Errorf("poon.md's example -kind %s names %q, not a kind poon watch takes", m[1], k)
			}
		}
	}
}
