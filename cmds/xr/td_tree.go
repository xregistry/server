package main

import (
	"embed"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"sort"
	"strings"
)

// The test sources are embedded so that the Run()/DependsOn() relationships
// can be extracted (via the Go parser) without needing the source tree.
//
//go:embed conform.go td.go td_misc.go td_mutations.go td_registry.go
var testSources embed.FS

type TestEdge struct {
	To  string
	Dep bool // true: DependsOn(), false: Run()
}

// buildTestTree returns, for each CTests method, the tests that it
// references via td.Run(ctests.X) or td.DependsOn(ctests.X), in source order.
func buildTestTree() (map[string][]TestEdge, error) {
	tree := map[string][]TestEdge{}

	files, err := testSources.ReadDir(".")
	if err != nil {
		return nil, err
	}

	fset := token.NewFileSet()
	for _, f := range files {
		src, err := testSources.ReadFile(f.Name())
		if err != nil {
			return nil, err
		}
		file, err := parser.ParseFile(fset, f.Name(), src, 0)
		if err != nil {
			return nil, err
		}

		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv == nil || fn.Body == nil ||
				len(fn.Recv.List) != 1 || !isCTestsRecv(fn.Recv.List[0].Type) {
				continue
			}

			recv := ""
			if names := fn.Recv.List[0].Names; len(names) > 0 {
				recv = names[0].Name
			}
			name := fn.Name.Name
			tree[name] = nil

			ast.Inspect(fn.Body, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok || len(call.Args) != 1 {
					return true
				}
				method, ok := call.Fun.(*ast.SelectorExpr)
				if !ok || (method.Sel.Name != "Run" &&
					method.Sel.Name != "DependsOn") {
					return true
				}
				arg, ok := call.Args[0].(*ast.SelectorExpr)
				if !ok {
					return true
				}
				if id, ok := arg.X.(*ast.Ident); !ok || id.Name != recv {
					return true
				}
				tree[name] = append(tree[name], TestEdge{
					To:  arg.Sel.Name,
					Dep: method.Sel.Name == "DependsOn",
				})
				return true
			})
		}
	}
	return tree, nil
}

func isCTestsRecv(t ast.Expr) bool {
	if star, ok := t.(*ast.StarExpr); ok {
		t = star.X
	}
	id, ok := t.(*ast.Ident)
	return ok && id.Name == "CTests"
}

// printTestTree writes the hierarchy of the tests that start at "roots".
// If roots is empty then all non-internal tests that aren't referenced by
// another test are used. A test that has already been shown is not expanded
// a second time.
func printTestTree(out io.Writer, roots []string) error {
	tree, err := buildTestTree()
	if err != nil {
		return err
	}

	if len(roots) == 0 {
		referenced := map[string]bool{}
		for _, edges := range tree {
			for _, e := range edges {
				referenced[e.To] = true
			}
		}
		for _, name := range ListTests(false) {
			if !referenced[name] {
				roots = append(roots, name)
			}
		}
	}
	sort.Strings(roots)

	seen := map[string]bool{}
	var walk func(name, prefix string)
	walk = func(name, prefix string) {
		edges := tree[name]
		for i, e := range edges {
			last := i == len(edges)-1
			branch, indent := "├─ ", "│  "
			if last {
				branch, indent = "└─ ", "   "
			}

			kind := "run"
			if e.Dep {
				kind = "dep"
			}
			label := fmt.Sprintf("%s (%s)", e.To, kind)

			if seen[e.To] && len(tree[e.To]) > 0 {
				label += " (see above)"
				fmt.Fprintln(out, prefix+branch+label)
				continue
			}
			fmt.Fprintln(out, prefix+branch+label)
			seen[e.To] = true
			walk(e.To, prefix+indent)
		}
	}

	for _, root := range roots {
		fmt.Fprintln(out, strings.TrimSpace(root))
		seen = map[string]bool{root: true}
		walk(root, "")
	}
	return nil
}
