package cli

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// modulePage names the module page of the packages whose page is not
// docs/modules/<package>.md.
var modulePage = map[string]string{"cli": "poon", "testutil": "vectors-and-testutil", "vectors": "vectors-and-testutil"}

// S9-18 (G27.3, D453): every package under pkg/ has a page in
// docs/modules, and the page names every exported type the package
// declares, so a new or renamed type fails here until its page names it,
// and a row of a page's Types table naming a type the package no longer
// declares fails too.
func TestModulePagesNameTheirTypes(t *testing.T) {
	root := filepath.Join("..", "..")
	dirs, err := os.ReadDir(filepath.Join(root, "pkg"))
	if err != nil {
		t.Fatal(err)
	}
	row := regexp.MustCompile("(?m)^\\| `([A-Z]\\w*)` \\|")
	for _, d := range dirs {
		if !d.IsDir() {
			continue
		}
		name := d.Name()
		page := modulePage[name]
		if page == "" {
			page = name
		}
		b, err := os.ReadFile(filepath.Join(root, "docs", "modules", page+".md"))
		if err != nil {
			t.Errorf("pkg/%s has no module page: %v", name, err)
			continue
		}
		text := string(b)
		types := map[string]bool{}
		fs := token.NewFileSet()
		pkgs, err := parser.ParseDir(fs, filepath.Join(root, "pkg", name), func(fi os.FileInfo) bool { return !strings.HasSuffix(fi.Name(), "_test.go") }, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range pkgs {
			for _, f := range p.Files {
				for _, decl := range f.Decls {
					g, ok := decl.(*ast.GenDecl)
					if !ok || g.Tok != token.TYPE {
						continue
					}
					for _, s := range g.Specs {
						if n := s.(*ast.TypeSpec).Name.Name; ast.IsExported(n) {
							types[n] = true
							if !regexp.MustCompile(`\b` + n + `\b`).MatchString(text) {
								t.Errorf("docs/modules/%s.md does not name pkg/%s's type %s", page, name, n)
							}
						}
					}
				}
			}
		}
		// A row of the Types table names a type the package still has
		// (one page may cover two packages, so rows of either count).
		if _, shared := modulePage[name]; shared && page != "poon" {
			continue
		}
		for _, m := range row.FindAllStringSubmatch(text[max(0, strings.Index(text, "## Types")):], -1) {
			if strings.Contains(text, "## Types") && !types[m[1]] {
				t.Errorf("docs/modules/%s.md lists type %s, which pkg/%s no longer declares", page, m[1], name)
			}
		}
	}
}
