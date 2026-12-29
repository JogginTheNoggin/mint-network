package cli

import (
	"strings"
	"testing"
)

// GUI ORANGE-030 (D229): poon policy export -network prints only which
// network the node policy is on.
func TestPolicyExportNetwork(t *testing.T) {
	off := []string{"-listen", "127.0.0.1:0", "-p2p", "off"}
	cases := []struct {
		init []string
		want string
	}{
		{nil, `"real"`},
		{[]string{"-testnet"}, `"test"`},
		{[]string{"-no-series"}, `"none"`},
	}
	for _, c := range cases {
		root := t.TempDir()
		runOut(t, append(append([]string{"init", "-root", root}, c.init...), off...)...)
		out := runOut(t, "policy", "export", "-network", "-root", root)
		if !strings.Contains(out, `"network"`) || !strings.Contains(out, c.want) || strings.Contains(out, "policies") {
			t.Fatalf("init %v: -network printed %q, want %s alone", c.init, out, c.want)
		}
	}
	if _, err := runErr("policy", "export", "-network", "-all", "-root", t.TempDir()); err == nil || !strings.Contains(err.Error(), "-network prints one answer") {
		t.Fatalf("-network -all: %v", err)
	}
}
