package floatentry

// This harness type-checks test source in memory, offline. The decimal
// library is the repo's own stub (moneycheck/internal/decimalstub), checked
// under its real import path; fake packages come from the test; the standard
// library is read from GOROOT source. Each internal package that needs it
// carries a copy: a shared non-test package would add uncovered statements
// to the profile.

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"testing"
)

const decimalPath = "github.com/shopspring/decimal"

type checked struct {
	file *ast.File
	info *types.Info
}

type srcImporter struct {
	fset *token.FileSet
	std  types.Importer
	srcs map[string]string
	pkgs map[string]*types.Package
}

var fset = token.NewFileSet()

// imp is shared so each package is checked once; tests must not run in
// parallel.
var imp = &srcImporter{
	fset: fset,
	std:  importer.ForCompiler(fset, "source", nil),
	srcs: map[string]string{},
	pkgs: map[string]*types.Package{},
}

func (im *srcImporter) Import(path string) (*types.Package, error) {
	if p := im.pkgs[path]; p != nil {
		return p, nil
	}
	src, ok := im.srcs[path]
	if !ok && path == decimalPath {
		b, err := os.ReadFile(filepath.Join("..", "decimalstub", "decimal.go"))
		if err != nil {
			return nil, err
		}
		src, ok = string(b), true
	}
	if !ok {
		return im.std.Import(path)
	}
	f, err := parser.ParseFile(im.fset, path+"/src.go", src, 0)
	if err != nil {
		return nil, err
	}
	conf := types.Config{Importer: im}
	p, err := conf.Check(path, im.fset, []*ast.File{f}, nil)
	if err != nil {
		return nil, err
	}
	im.pkgs[path] = p
	return p, nil
}

// check type-checks src as package example.com/p; deps maps import paths
// to the source of fake packages it imports.
func check(t *testing.T, src string, deps map[string]string) *checked {
	t.Helper()
	for path, s := range deps {
		if old, ok := imp.srcs[path]; ok && old != s {
			t.Fatalf("fake package %s registered twice with different source", path)
		}
		imp.srcs[path] = s
	}
	f, err := parser.ParseFile(fset, "p.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types:      map[ast.Expr]types.TypeAndValue{},
		Defs:       map[*ast.Ident]types.Object{},
		Uses:       map[*ast.Ident]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	conf := types.Config{Importer: imp}
	if _, err := conf.Check("example.com/p", fset, []*ast.File{f}, info); err != nil {
		t.Fatal(err)
	}
	return &checked{file: f, info: info}
}

// fn returns the top-level function called name.
func (c *checked) fn(t *testing.T, name string) *ast.FuncDecl {
	t.Helper()
	for _, d := range c.file.Decls {
		if fd, ok := d.(*ast.FuncDecl); ok && fd.Name.Name == name {
			return fd
		}
	}
	t.Fatalf("no func %s", name)
	return nil
}

// uses returns, in order, the arguments of every call to use(...) under n.
func uses(n ast.Node) []ast.Expr {
	var args []ast.Expr
	ast.Inspect(n, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			if id, ok := call.Fun.(*ast.Ident); ok && id.Name == "use" {
				args = append(args, call.Args...)
			}
		}
		return true
	})
	return args
}
