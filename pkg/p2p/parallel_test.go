package p2p_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// Parallel tests in pkg/p2p (ORANGE-087 P3, D426). The package's tests
// mostly wait on timers and paces, so the slow ones that share nothing
// run side by side (t.Parallel). A test that lowers a package-level
// setting for its run (p2p.SetDiskSpace, p2p.SetRetakeWait, p2p.SetRetakeBounds
// and the other Set* overrides of export_test.go, or a package-level
// counter such as delayProxy's proxyBytes) changes it for every host in
// the process, so it must not run beside other tests: it stays a plain
// sequential test, and go test runs every sequential test before the
// parallel ones start. The whole-step joins mark such a check with
// step8Join.setsVars.
//
// TestParallelTestsSetNoPackageVars keeps that rule: no function that
// calls t.Parallel() may write a package-level variable, directly or
// through any function of the package it names. It reads names, not
// types, so it errs on the side of refusing: a helper that shares its
// name with one that writes a package variable counts as writing one.
func TestParallelTestsSetNoPackageVars(t *testing.T) {
	fset := token.NewFileSet()
	paths, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	var files []*ast.File
	for _, p := range paths {
		f, err := parser.ParseFile(fset, p, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, f)
	}
	// The package-level variables of the package and its tests.
	vars := map[string]bool{}
	for _, f := range files {
		for _, d := range f.Decls {
			if g, ok := d.(*ast.GenDecl); ok && g.Tok == token.VAR {
				for _, s := range g.Specs {
					for _, n := range s.(*ast.ValueSpec).Names {
						vars[n.Name] = true
					}
				}
			}
		}
	}
	type fn struct {
		pos      token.Position
		refs     map[string]bool
		writes   string // the first package variable it writes, if any
		parallel bool
	}
	funcs := map[string][]*fn{}
	for i, f := range files {
		if !strings.HasSuffix(paths[i], "_test.go") {
			continue // the package's own code is not a test's override
		}
		for _, d := range f.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Body == nil || fd.Name.Name == "init" {
				continue
			}
			x := &fn{pos: fset.Position(fd.Pos()), refs: map[string]bool{}}
			locals := map[string]bool{}
			if fd.Recv != nil {
				for _, r := range fd.Recv.List {
					for _, n := range r.Names {
						locals[n.Name] = true
					}
				}
			}
			for _, p := range fd.Type.Params.List {
				for _, n := range p.Names {
					locals[n.Name] = true
				}
			}
			write := func(e ast.Expr) {
				for {
					switch y := e.(type) {
					case *ast.IndexExpr:
						e = y.X
						continue
					case *ast.SelectorExpr:
						e = y.X
						continue
					case *ast.StarExpr:
						e = y.X
						continue
					case *ast.ParenExpr:
						e = y.X
						continue
					}
					break
				}
				if id, ok := e.(*ast.Ident); ok && vars[id.Name] && !locals[id.Name] && x.writes == "" {
					x.writes = id.Name
				}
			}
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				switch y := n.(type) {
				case *ast.AssignStmt:
					for _, l := range y.Lhs {
						if y.Tok == token.DEFINE {
							if id, ok := l.(*ast.Ident); ok {
								locals[id.Name] = true
							}
							continue
						}
						write(l)
					}
				case *ast.ValueSpec:
					for _, id := range y.Names {
						locals[id.Name] = true
					}
				case *ast.RangeStmt:
					if y.Tok == token.DEFINE {
						for _, e := range []ast.Expr{y.Key, y.Value} {
							if id, ok := e.(*ast.Ident); ok {
								locals[id.Name] = true
							}
						}
					}
				case *ast.FuncLit:
					for _, p := range y.Type.Params.List {
						for _, n := range p.Names {
							locals[n.Name] = true
						}
					}
				case *ast.IncDecStmt:
					write(y.X)
				case *ast.CallExpr:
					if se, ok := y.Fun.(*ast.SelectorExpr); ok {
						switch se.Sel.Name {
						case "Store", "Swap", "Add", "CompareAndSwap":
							write(se.X)
						case "Parallel":
							if len(y.Args) == 0 {
								x.parallel = true
							}
						}
					}
				case *ast.Ident:
					x.refs[y.Name] = true
				}
				return true
			})
			funcs[fd.Name.Name] = append(funcs[fd.Name.Name], x)
		}
	}
	// writer[name] says which package variable a function of that name
	// writes, directly or through the functions it names.
	writer := map[string]string{}
	for name, l := range funcs {
		for _, x := range l {
			if x.writes != "" {
				writer[name] = x.writes
			}
		}
	}
	for more := true; more; {
		more = false
		for name, l := range funcs {
			if writer[name] != "" {
				continue
			}
			for _, x := range l {
				for r := range x.refs {
					if w := writer[r]; w != "" && r != name {
						writer[name] = r + " -> " + w
						more = true
						break
					}
				}
			}
		}
	}
	var bad []string
	parallel := 0
	for name, l := range funcs {
		for _, x := range l {
			if !x.parallel {
				continue
			}
			parallel++
			if w := writer[name]; w != "" {
				bad = append(bad, x.pos.String()+": "+name+" calls t.Parallel and writes a package variable: "+w)
			}
		}
	}
	// A whole-step join (step8Join) runs in parallel unless it sets
	// setsVars, so a join whose run names a function that writes a
	// package variable must set it to true. Joins are built in init
	// functions, often in loops (creditKinds), so every step8Join
	// literal of every test file is read.
	for i, f := range files {
		if !strings.HasSuffix(paths[i], "_test.go") {
			continue
		}
		ast.Inspect(f, func(n ast.Node) bool {
			cl, ok := n.(*ast.CompositeLit)
			if !ok {
				return true
			}
			if id, ok := cl.Type.(*ast.Ident); !ok || id.Name != "step8Join" {
				return true
			}
			var run ast.Expr
			sets := false
			for _, e := range cl.Elts {
				kv, ok := e.(*ast.KeyValueExpr)
				if !ok {
					continue
				}
				switch k, _ := kv.Key.(*ast.Ident); {
				case k == nil:
				case k.Name == "run":
					run = kv.Value
				case k.Name == "setsVars":
					v, ok := kv.Value.(*ast.Ident)
					sets = ok && v.Name == "true"
				}
			}
			if run == nil || sets {
				return true
			}
			ast.Inspect(run, func(m ast.Node) bool {
				if id, ok := m.(*ast.Ident); ok {
					if w := writer[id.Name]; w != "" {
						bad = append(bad, fset.Position(cl.Pos()).String()+": a step8Join whose run names "+id.Name+" (writes "+w+") without setsVars: true")
						return false
					}
				}
				return true
			})
			return true
		})
	}
	sort.Strings(bad)
	for _, b := range bad {
		t.Error(b)
	}
	if parallel == 0 {
		t.Fatal("no test calls t.Parallel: the check reads nothing")
	}
}
