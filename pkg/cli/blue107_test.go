package cli

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

// RED-229 (BLUE-107, D611): the views take only the filter flags their
// credit-path read uses. A flag of the old pool-wide views (-address,
// -address-policy, -tid, and -pool or -serial where the read takes none)
// is an unknown flag at parsing, with no hand-written refusal and no list
// of old names (D597). poon watch keeps the whole filter. The node is
// never dialled: -root names an empty directory.
func TestBlue107ViewsTakeOnlyTheFlagsTheyRead(t *testing.T) {
	root := t.TempDir()
	run := func(args ...string) string {
		var out, errOut bytes.Buffer
		Main(context.Background(), append(args, "-root", root), Stdio{Out: &out, Err: &errOut})
		return errOut.String() + out.String()
	}
	const unknown = "flag provided but not defined"
	gone := map[string][]string{
		"pools":   {"-address", "-address-policy", "-tid", "-pool", "-serial"},
		"pending": {"-address", "-address-policy", "-tid"},
		"unspent": {"-address", "-address-policy", "-tid", "-pool"},
		"tx":      {"-address", "-address-policy", "-tid", "-pool"},
		"history": {"-address", "-address-policy", "-tid", "-serial"},
		"address": {"-address", "-address-policy", "-tid", "-pool"},
		"layers":  {"-address", "-address-policy", "-tid", "-serial"},
	}
	for cmd, flags := range gone {
		for _, f := range flags {
			if got := run(cmd, f, "00"); !strings.Contains(got, unknown+": "+f) {
				t.Errorf("poon %s %s: want %q, got %q", cmd, f, unknown, got)
			}
		}
		help := run(cmd, "-h")
		for _, word := range []string{"paying or spending", "only these transactions"} {
			if strings.Contains(help, word) {
				t.Errorf("poon %s -h still offers a pool-wide filter (%q)", cmd, word)
			}
		}
	}
	// The flags each read uses are still taken (the error is the node, not
	// the flag).
	kept := map[string][]string{
		"pools": {"-series"}, "pending": {"-series", "-pool", "-serial"}, "unspent": {"-series", "-serial"},
		"tx": {"-series", "-serial"}, "history": {"-series", "-pool"}, "address": {"-series", "-serial"},
		"layers": {"-series", "-pool"},
	}
	for cmd, flags := range kept {
		for _, f := range flags {
			if got := run(cmd, f, "1"); strings.Contains(got, unknown) {
				t.Errorf("poon %s %s: refused at parsing: %q", cmd, f, got)
			}
		}
	}
	// poon watch filters a stream, so it keeps every filter flag.
	help := run("watch", "-h")
	for _, f := range []string{"-address", "-address-policy", "-tid", "-kind", "-pool", "-serial"} {
		if !strings.Contains(help, "  "+f+" ") && !strings.Contains(help, "  "+f+"\n") {
			t.Errorf("poon watch -h lacks %s", f)
		}
	}
}

// RED-231 (BLUE-109, D614): poon build has no -for, and -device and
// -threads go with -work only (they grind its layer). Checked before the
// node is dialled.
func TestBlue109BuildTakesNoForAndGrindsOnlyWorksLayer(t *testing.T) {
	root := t.TempDir()
	run := func(args ...string) string {
		var out, errOut bytes.Buffer
		Main(context.Background(), append(args, "-root", root), Stdio{Out: &out, Err: &errOut})
		return errOut.String() + out.String()
	}
	if got := run("build", "-pool", "1", "-for", "30s"); !strings.Contains(got, "flag provided but not defined: -for") {
		t.Errorf("build -for: %q", got)
	}
	for _, f := range [][]string{{"-device", "cpu"}, {"-threads", "2"}} {
		got := run(append([]string{"build", "-pool", "1"}, f...)...)
		if !strings.Contains(got, "-device and -threads go with -work") {
			t.Errorf("build %v without -work: %q", f, got)
		}
		// With -work they are taken: the error is the missing node.
		got = run(append([]string{"build", "-pool", "1", "-work", "auto"}, f...)...)
		if strings.Contains(got, "go with -work") || strings.Contains(got, "not defined") {
			t.Errorf("build -work auto %v refused: %q", f, got)
		}
	}
	if help := run("build", "-h"); strings.Contains(help, "instead of a number of tries") || !strings.Contains(help, "with -work: the device") {
		t.Errorf("build -h: %q", help)
	}
}
