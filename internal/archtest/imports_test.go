// Package archtest enforces the package dependency rules in DESIGN/README.md.
package archtest

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

const (
	modulePath  = "github.com/saitota/asq/"
	internalPre = modulePath + "internal/"
)

// allowed is the single table of dependency rules. Keys are packages
// relative to the module root; values are the internal packages (relative
// to internal/, or "cmd/asq") each may import. Keep entries in name order.
var allowed = map[string][]string{
	"cmd/asq":                 {"cli"},
	"internal/agentsview":     {"session"},
	"internal/agentsviewtest": {},
	"internal/ansitext":       {},
	"internal/archtest":       {},
	"internal/buildinfo":      {},
	"internal/cli":            {"agentsview", "ansitext", "buildinfo", "progress", "session", "source", "tui"},
	"internal/progress":       {},
	"internal/session":        {},
	"internal/source":         {"ansitext", "session"},
	"internal/tui":            {"ansitext"},
}

// Direction rules apply to non-test files only: tests may import more (for
// example the agentsview smoke test checks source.Resume against the real CLI).

// testOnly lists packages that only _test.go files may import.
var testOnly = map[string]bool{"agentsviewtest": true}

func moduleRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	return root
}

type fileImports struct {
	pkg    string
	isTest bool
	path   string
	file   *ast.File
}

func parseAll(t *testing.T, root string) []fileImports {
	t.Helper()
	var out []fileImports
	fset := token.NewFileSet()
	for _, top := range []string{"cmd", "internal"} {
		err := filepath.WalkDir(filepath.Join(root, top), func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || !strings.HasSuffix(p, ".go") {
				return nil
			}
			f, err := parser.ParseFile(fset, p, nil, parser.ImportsOnly|parser.SkipObjectResolution)
			if err != nil {
				return err
			}
			rel, _ := filepath.Rel(root, filepath.Dir(p))
			out = append(out, fileImports{pkg: filepath.ToSlash(rel), isTest: strings.HasSuffix(p, "_test.go"), path: p, file: f})
			return nil
		})
		if err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
	}
	return out
}

func TestImportRules(t *testing.T) {
	root := moduleRoot(t)
	files := parseAll(t, root)

	pkgs := map[string]bool{}
	for _, f := range files {
		pkgs[f.pkg] = true
	}
	var names []string
	for p := range pkgs {
		names = append(names, p)
	}
	sort.Strings(names)
	for _, p := range names {
		if _, ok := allowed[p]; !ok {
			t.Errorf("package %s is not in the rule table (internal/archtest/imports_test.go); add it and DESIGN/README.md", p)
		}
	}
	for p := range allowed {
		if !pkgs[p] {
			t.Errorf("rule table lists %s but the package does not exist", p)
		}
	}

	for _, f := range files {
		ok := map[string]bool{}
		for _, a := range allowed[f.pkg] {
			ok[a] = true
		}
		for _, imp := range f.file.Imports {
			path, _ := strconv.Unquote(imp.Path.Value)
			if !strings.HasPrefix(path, modulePath) {
				continue
			}
			target := strings.TrimPrefix(path, internalPre)
			if strings.HasPrefix(path, modulePath+"cmd/") {
				t.Errorf("%s imports %s: nothing may import cmd packages", f.pkg, path)
				continue
			}
			if testOnly[target] {
				if !f.isTest {
					t.Errorf("%s imports %s in %s: only _test.go files may import it", f.pkg, path, filepath.Base(f.path))
				}
				continue
			}
			if !ok[target] && !f.isTest {
				t.Errorf("%s must not import %s (%s); allowed: %v", f.pkg, path, filepath.Base(f.path), allowed[f.pkg])
			}
		}
	}
}

// TestSourceBranching checks that code outside internal/source does not name
// a registered session.Source value, which would be branching on it.
func TestSourceBranching(t *testing.T) {
	root := moduleRoot(t)
	fset := token.NewFileSet()
	src, err := parser.ParseFile(fset, filepath.Join(root, "internal/source/source.go"), nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	consts := map[string]bool{}
	values := map[string]bool{}
	for _, d := range src.Decls {
		gd, ok := d.(*ast.GenDecl)
		if !ok || gd.Tok != token.CONST {
			continue
		}
		for _, s := range gd.Specs {
			vs := s.(*ast.ValueSpec)
			for i, n := range vs.Names {
				consts[n.Name] = true
				if i < len(vs.Values) {
					if lit, ok := vs.Values[i].(*ast.BasicLit); ok {
						v, _ := strconv.Unquote(lit.Value)
						values[v] = true
					}
				}
			}
		}
	}
	if len(consts) == 0 {
		t.Fatal("no source constants found; the check is vacuous")
	}

	for _, top := range []string{"cmd", "internal"} {
		_ = filepath.WalkDir(filepath.Join(root, top), func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
				return nil
			}
			rel, _ := filepath.Rel(root, filepath.Dir(p))
			rel = filepath.ToSlash(rel)
			if rel == "internal/source" || rel == "internal/agentsviewtest" || rel == "internal/archtest" {
				return nil
			}
			f, perr := parser.ParseFile(fset, p, nil, parser.SkipObjectResolution)
			if perr != nil {
				t.Error(perr)
				return nil
			}
			ast.Inspect(f, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.SelectorExpr:
					if id, ok := x.X.(*ast.Ident); ok && id.Name == "source" && consts[x.Sel.Name] {
						t.Errorf("%s: %s uses source.%s; branch on session.Source only in internal/source", rel, filepath.Base(p), x.Sel.Name)
					}
				case *ast.BinaryExpr:
					if x.Op == token.EQL || x.Op == token.NEQ {
						for _, e := range []ast.Expr{x.X, x.Y} {
							if lit, ok := e.(*ast.BasicLit); ok && lit.Kind == token.STRING {
								if v, _ := strconv.Unquote(lit.Value); values[v] {
									t.Errorf("%s: %s compares with source name %s; branch on session.Source only in internal/source", rel, filepath.Base(p), lit.Value)
								}
							}
						}
					}
				case *ast.CaseClause:
					for _, e := range x.List {
						if lit, ok := e.(*ast.BasicLit); ok && lit.Kind == token.STRING {
							if v, _ := strconv.Unquote(lit.Value); values[v] {
								t.Errorf("%s: %s has case %s; branch on session.Source only in internal/source", rel, filepath.Base(p), lit.Value)
							}
						}
					}
				}
				return true
			})
			return nil
		})
	}
}
