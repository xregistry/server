package main

import (
	"fmt"
	"io"
	"sort"
	"strings"
)

type TestEdge struct {
	To  string
	Dep bool // true: DependsOn(), false: Run()
}

// printTestTree writes the hierarchy of the tests that start at "roots".
// If roots is empty then all non-internal tests that aren't referenced by
// another test are used. A test that has already been shown is not expanded
// a second time.
func printTestTree(out io.Writer, roots []string) error {
	tree := testEdges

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
