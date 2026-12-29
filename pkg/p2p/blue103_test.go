package p2p_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
)

// BLUE-103 (RED-225, D601): every p2p.Config field is read somewhere
// outside the code that only fills it (DefaultConfig, fill and
// FromPolicy). CO-02 removed the pool-wide chase and serve paths but left
// node.json keys copied into Config fields nothing read, so a setting did
// nothing and its docs still described it. A field that only gets a value
// fails here, which also catches the next removal.
func TestBlue103EveryConfigFieldIsRead(t *testing.T) {
	fset := token.NewFileSet()
	read := map[string]bool{}
	err := filepath.WalkDir("..", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return err
		}
		inP2P := filepath.Base(filepath.Dir(path)) == "p2p"
		for _, decl := range f.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && inP2P {
				switch fn.Name.Name {
				case "DefaultConfig", "fill", "FromPolicy":
					continue
				}
			}
			ast.Inspect(decl, func(n ast.Node) bool {
				if s, ok := n.(*ast.SelectorExpr); ok {
					read[s.Sel.Name] = true
				}
				return true
			})
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	ct := reflect.TypeFor[p2p.Config]()
	for i := range ct.NumField() {
		f := ct.Field(i)
		if f.IsExported() && !read[f.Name] {
			t.Errorf("p2p.Config.%s is only filled, never read: remove it and its node.json key, or read it", f.Name)
		}
	}
}
