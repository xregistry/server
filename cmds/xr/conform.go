package main

import (
	"fmt"
	"os"
	"reflect"
	"sort"
	"strings"

	"github.com/spf13/cobra"
	"github.com/xregistry/server/registry"
)

// Methods starting with this prefix test the TD infrastructure itself and
// are hidden from end-users.
const internalTestPrefix = "TD"

type testEntry struct {
	Name string
	Fn   TestFn
}

// discoverTests returns all of the "CTests" methods, keyed by their
// lowercased name (so that --run is case-insensitive).
func discoverTests() map[string]testEntry {
	tests := map[string]testEntry{}

	val := reflect.ValueOf(&CTests{})
	typ := val.Type()
	for i := 0; i < typ.NumMethod(); i++ {
		if fn, ok := val.Method(i).Interface().(func(*TD)); ok {
			name := typ.Method(i).Name
			tests[strings.ToLower(name)] = testEntry{name, fn}
		}
	}
	return tests
}

// FindTest does a case-insensitive lookup of a test and returns its
// canonical name and function.
func FindTest(name string) (string, TestFn, bool) {
	e, ok := discoverTests()[strings.ToLower(name)]
	return e.Name, e.Fn, ok
}

// ListTests returns the sorted names of the tests. Internal TD tests are
// only included when "internal" is true.
func ListTests(internal bool) []string {
	names := []string{}
	for _, e := range discoverTests() {
		if internal || !strings.HasPrefix(e.Name, internalTestPrefix) {
			names = append(names, e.Name)
		}
	}
	sort.Strings(names)
	return names
}

func conformFunc(cmd *cobra.Command, args []string) {
	if list, _ := cmd.Flags().GetBool("tests"); list {
		for _, name := range ListTests(false) {
			fmt.Println(name)
		}
		return
	}

	if tree, _ := cmd.Flags().GetBool("tree"); tree {
		roots := []string{}
		runNames, _ := cmd.Flags().GetStringSlice("run")
		for _, name := range runNames {
			canonical, _, ok := FindTest(name)
			if !ok {
				Error("Unknown --run value: %q. Valid values: %s",
					name, strings.Join(ListTests(false), ", "))
			}
			roots = append(roots, canonical)
		}
		if err := printTestTree(os.Stdout, roots); err != nil {
			Error("Error building the test tree: %s", err)
		}
		return
	}

	runNames, _ := cmd.Flags().GetStringSlice("run")

	servers := []string{}

	if len(args) > 0 {
		servers = args
	} else {
		servers = []string{GetServer()}
	}

	if NoWrap, _ := cmd.Flags().GetBool("nowrap"); NoWrap {
		terminalWidth = 0
	}

	config := &TDConfig{
		// FailFast:   false,
		IgnoreWarn: true,
		NextStatus: 0,
		Out:        os.Stdout,
		// ShowSkips:  false,
		// ShowWarns:  false,
		// ShowLogs:   false, // EnvBool("XR_SHOWLOGS", false)
		// ShowStats:  false,
	}

	config.FailFast, _ = cmd.Flags().GetBool("failfast")
	config.ShowWarns, _ = cmd.Flags().GetBool("warns")
	config.ShowSkips, _ = cmd.Flags().GetBool("skips")
	config.ShowLogs, _ = cmd.Flags().GetBool("logs")
	config.ShowStats, _ = cmd.Flags().GetBool("stats")
	config.ConsoleDepth, _ = cmd.Flags().GetInt("depth")
	config.Output, _ = cmd.Flags().GetString("output")
	config.AllowMutations, _ = cmd.Flags().GetBool("allow-mutations")
	config.RunTests = resolveConformRunTests(runNames)
	if config.Output != "text" && config.Output != "json" {
		Error("--output must be one of: text, json")
	}

	rc := runConform(servers, config)
	if rc != 0 {
		os.Exit(rc)
	}
}

func runConform(servers []string, config *TDConfig) int {
	out := config.Out
	if out == nil {
		out = os.Stdout
	}
	output := config.Output
	if output == "" {
		output = "text"
	}

	rc := 0
	results := []*TD{}
	for i, server := range servers {
		// Create new config for each server tested
		nextConfig := *config
		nextConfig.Server = server
		nextConfig.Registry = nil
		nextConfig.Capabilities = nil
		nextConfig.NextStatus = 0
		nextConfig.Out = out
		nextConfig.Output = output
		nextConfig.TestRuns = map[string]*TD{}

		if output == "text" && i != 0 {
			fmt.Fprintln(out)
		}

		td := NewTD(nil, server)
		td.Config = &nextConfig
		testServer(td)
		results = append(results, td)

		if output == "text" {
			printDepth := nextConfig.ConsoleDepth
			if printDepth <= 0 {
				printDepth = 9999999
			}
			td.Print(out, "", printDepth-1)
		}

		if td.ExitCode() != 0 {
			rc = 1
			if nextConfig.FailFast {
				break
			}
		}
	}

	if output == "json" {
		Error(printTDJSON(out, results))
	}

	return rc
}

func testServer(td *TD) {
	config := td.Config

	reg, xErr := registry.DefineRegistry(config.Server, XRConfig)
	td.NoErrorStop(xErr)

	td.SetRegistry(reg)

	runTests := config.RunTests
	if len(runTests) == 0 {
		runTests = []string{"All"}
	}

	// With --failfast the first failure unwinds to here and ends the run
	CatchFailFast(func() {
		for _, name := range runTests {
			canonical, fn, ok := FindTest(name)
			if !ok {
				td.Fail("Unknown test: %s", name)
				return
			}
			if inlineTests[canonical] {
				td.RunInline(fn)
			} else {
				td.RunNamed(canonical, fn)
			}
		}
	})
}

// inlineTests are grouping tests that only call other tests. They run
// directly on the parent TD so they don't add a level to the results.
var inlineTests = map[string]bool{"All": true}

// resolveConformRunTests validates the --run values, returning their
// canonical names without duplicates.
func resolveConformRunTests(names []string) []string {
	tests := make([]string, 0, len(names))
	seen := map[string]bool{}
	for _, name := range names {
		canonical, _, ok := FindTest(name)
		if !ok {
			Error("Unknown --run value: %q. Valid values: %s",
				name, strings.Join(ListTests(false), ", "))
		}
		if seen[canonical] {
			continue
		}
		seen[canonical] = true
		tests = append(tests, canonical)
	}
	return tests
}

func (ctests *CTests) All(td *TD) {
	td.Run(ctests.Sniff)

	td.Run(ctests.Model)
	td.Run(ctests.Capabilities)

	td.Run(ctests.Registry)
	td.Run(ctests.Groups)
	td.Run(ctests.Resources)

	td.Run(ctests.Filter)
	td.Run(ctests.Mutations)
}

func addConformCmd(parent *cobra.Command) {
	conformCmd := &cobra.Command{
		Use:     "conform [URL...]",
		Short:   "xRegistry Conformance Tester",
		Run:     conformFunc,
		GroupID: "Admin",
	}
	conformCmd.Flags().BoolP("logs", "l", false, "Show logs even on success")
	conformCmd.Flags().IntP("depth", "d", 2, "Console depth (0=all)")
	conformCmd.Flags().BoolVarP(&tdDebug, "tdDebug", "t", tdDebug, "td debug")
	conformCmd.Flags().Bool("warns", false, "Show WARNs in console")
	conformCmd.Flags().Bool("skips", false, "Show SKIPs in console")
	conformCmd.Flags().Bool("failfast", false, "Stop on first failure")
	conformCmd.Flags().Bool("stats", false, "Show full stats on all tests")
	conformCmd.Flags().StringSliceP("run", "r", nil,
		"Run tests by name, case-insensitive (see --tests)")
	conformCmd.Flags().Bool("tests", false,
		"List the available tests (for --run)")
	conformCmd.Flags().Bool("tree", false,
		"Show the test hierarchy")
	conformCmd.Flags().Bool("allow-mutations", false,
		"Authorize mutation tests")
	conformCmd.Flags().StringP("output", "o", "text",
		"Output format (text*, json)")
	conformCmd.Flag("output").DefValue = "" // hide default text
	conformCmd.Flags().BoolP("nowrap", "", false, "Don't wrap output")

	conformCmd.Flags().MarkHidden("tdDebug")

	parent.AddCommand(conformCmd)
}
