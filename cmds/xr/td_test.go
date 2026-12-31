package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"

	. "github.com/xregistry/server/common"
	"github.com/xregistry/server/registry"
)

var ctests CTests

func TestDiscoverTests(t *testing.T) {
	name, fn, ok := FindTest("capabilities")
	XEqual(t, "Found", ok, true)
	XEqual(t, "Canonical name", name, "Capabilities")
	XEqual(t, "Fn name matches DependsOn cache key",
		TestFn(ctests.Capabilities).Name(), "Capabilities")
	XCheck(t, fn != nil, "Fn must be set")

	_, _, ok = FindTest("NoSuchTest")
	XEqual(t, "Unknown found", ok, false)

	public := ListTests(false)
	XCheck(t, strings.Join(public, ",") != "", "Should list tests")
	for _, n := range public {
		XCheck(t, !strings.HasPrefix(n, "TD"), "Internal test listed: %s", n)
	}
	XCheck(t, strings.Contains(","+strings.Join(public, ",")+",", ",Mutations,"),
		"Mutations should be listed")
	XCheck(t, strings.Contains(","+strings.Join(ListTests(true), ",")+",",
		",TDMixture,"), "Internal tests listed when requested")
}

func TestPrettyPrint(t *testing.T) {
	tests := []struct {
		indent   string
		prefix   string
		line     string
		expected string
	}{
		{line: "", expected: "\n"},
		{line: "\n", expected: "\n\n"},
		{line: " \n", expected: "\n\n"},
		{line: "\n\n", expected: "\n\n\n"},
		{line: "1\n2", expected: "1\n2\n"},
		{line: "123456789012345678901234567890123456789012345678901234567890123456789012345678", expected: "123456789012345678901234567890123456789012345678901234567890123456789012345678\n"},
		{line: "1234567890123456789012345678901234567890123456789012345678901234567890123456789", expected: "1234567890123456789012345678901234567890123456789012345678901234567890123456789\n"},
		{line: "12345678901234567890123456789012345678901234567890123456789012345678901234567890", expected: "1234567890123456789012345678901234567890123456789012345678901234567890123456789\n0\n"},
		{line: "1234567890123456789012345678901234567890123456789012345678901234567890123456789 0", expected: "1234567890123456789012345678901234567890123456789012345678901234567890123456789\n0\n"},
		{line: "123456789012345678901234567890123456789012345678901234567890123456789012345678 90", expected: "123456789012345678901234567890123456789012345678901234567890123456789012345678\n90\n"},
		{line: "123456789012345678901234567890123456789012345678901234567890123456789012345678  90", expected: "123456789012345678901234567890123456789012345678901234567890123456789012345678\n90\n"},
		{line: "123456789012345678901234567890123456789012345678901234567890123456789012345678  9 0", expected: "123456789012345678901234567890123456789012345678901234567890123456789012345678\n9 0\n"},
		{line: "1234567890123456789012345678901234567890123456789012345678901234567890123456789 0", expected: "1234567890123456789012345678901234567890123456789012345678901234567890123456789\n0\n"},
		{line: "123456789012345678901234567890123456789012345678901234567890123456789012345 6789 0", expected: "123456789012345678901234567890123456789012345678901234567890123456789012345\n6789 0\n"},
		{line: " 12345678901234567890123456789012345678901234567890123456789012345678901234567890", expected: "\n1234567890123456789012345678901234567890123456789012345678901234567890123456789\n0\n"},
		{line: "\n12345678901234567890123456789012345678901234567890123456789012345678901234567890", expected: "\n1234567890123456789012345678901234567890123456789012345678901234567890123456789\n0\n"},
		{line: "  \n  12345678901234567890123456789012345678901234567890123456789012345678901234567890", expected: "\n\n1234567890123456789012345678901234567890123456789012345678901234567890123456789\n0\n"},
		{line: "  \n  1 2345678901234567890123456789012345678901234567890123456789012345678901234567890123", expected: "\n  1\n2345678901234567890123456789012345678901234567890123456789012345678901234567890\n123\n"},
		{line: "123456789012345678901234567890123456789012345678901234567890123456789012345678\n90123", expected: "123456789012345678901234567890123456789012345678901234567890123456789012345678\n90123\n"},
		{line: "1234567890123456789012345678901234567890123456789012345678901234567890123456789\n0123", expected: "1234567890123456789012345678901234567890123456789012345678901234567890123456789\n0123\n"},
		{line: "12345678901234567890123456789012345678901234567890123456789012345678901234567890\n123", expected: "1234567890123456789012345678901234567890123456789012345678901234567890123456789\n0\n123\n"},

		{
			indent:   "ab",
			prefix:   "cd",
			line:     "  \n  1 2345678901234567890123456789012345678901234567890123456789012345678901234567890123",
			expected: "abcd\nab    1\nab  234567890123456789012345678901234567890123456789012345678901234567890123456\nab  7890123\n",
		},
		{
			indent:   "ab",
			prefix:   "",
			line:     "  \n  1 2345678901234567890123456789012345678901234567890123456789012345678901234567890123",
			expected: "ab\nab  1\nab23456789012345678901234567890123456789012345678901234567890123456789012345678\nab90123\n",
		},
		{
			indent:   "",
			prefix:   "cd",
			line:     "  \n  1 2345678901234567890123456789012345678901234567890123456789012345678901234567890123",
			expected: "cd\n    1\n  23456789012345678901234567890123456789012345678901234567890123456789012345678\n  90123\n",
		},
		{
			indent:   "  ",
			prefix:   "cd",
			line:     "12345678901234567890123456789012345678901234567890123456789012345678901234567890123",
			expected: "  cd123456789012345678901234567890123456789012345678901234567890123456789012345\n    67890123\n",
		},
		{
			indent:   "  ",
			prefix:   "cd",
			line:     "12345678901234567890123456789012345678901234567890123456789012345678901234 567890123",
			expected: "  cd12345678901234567890123456789012345678901234567890123456789012345678901234\n    567890123\n",
		},
		{
			indent:   "  ",
			prefix:   "cd",
			line:     "123456789012345678901234567890123456789012345678901234567890123456789012345 67890123",
			expected: "  cd123456789012345678901234567890123456789012345678901234567890123456789012345\n    67890123\n",
		},
		{
			indent:   "  ",
			prefix:   "cd",
			line:     "1234567890123456789012345678901234567890123456789012345678901234567890123456 7890123",
			expected: "  cd123456789012345678901234567890123456789012345678901234567890123456789012345\n    6 7890123\n",
		},

		{
			indent:   "LD",
			prefix:   "test:",
			line:     "a2345678901234567890123456789012345678901234567890123456789012345678901234567890123",
			expected: "LDtest:a23456789012345678901234567890123456789012345678901234567890123456789012\n       34567890123\n",
		},
		{
			indent:   "TD",
			prefix:   "test:",
			line:     "b2345678901234567890123456789012345678901234567890123456789012345678901234567890123",
			expected: "TDtest:b23456789012345678901234567890123456789012345678901234567890123456789012\nB      34567890123\n",
		},
		{
			indent:   "B ",
			prefix:   "test:",
			line:     "c2345678901234567890123456789012345678901234567890123456789012345678901234567890123",
			expected: "B test:c23456789012345678901234567890123456789012345678901234567890123456789012\nB      34567890123\n",
		},
		{
			indent:   "B B ",
			prefix:   "test:",
			line:     "d2345678901234567890123456789012345678901234567890123456789012345678901234567890123",
			expected: "B B test:d234567890123456789012345678901234567890123456789012345678901234567890\nB B      1234567890123\n",
		},
		{
			indent:   "B LD",
			prefix:   "test:",
			line:     "e2345678901234567890123456789012345678901234567890123456789012345678901234567890123",
			expected: "B LDtest:e234567890123456789012345678901234567890123456789012345678901234567890\nB        1234567890123\n",
		},
		{
			indent:   "B TD",
			prefix:   "test:",
			line:     "f2345678901234567890123456789012345678901234567890123456789012345678901234567890123",
			expected: "B TDtest:f234567890123456789012345678901234567890123456789012345678901234567890\nB B      1234567890123\n",
		},
	}

	for i, test := range tests {
		res := PrettyPrint(Twiddle(test.indent), test.prefix, test.line)
		if res != Twiddle(test.expected) {
			t.Logf("\nTest #%d:\nExp:\n%s\nGot:\n%s", i+1,
				Twiddle(test.expected), res)
			t.FailNow()
		}
	}
}

func TestTDPrintUsesSuppliedWriter(t *testing.T) {
	td := NewTD(nil, "writer")
	td.Pass("entry")

	out := bytes.Buffer{}
	stdout := captureTestStdout(t, func() {
		td.Print(&out, "", 1)
	})

	expected := `PASS: writer
└─ PASS: entry
Pass: 2   Fail: 0   Warn: 0   Skip: 0
`
	XEqual(t, "Writer Output", out.String(), expected)
	XEqual(t, "Stdout", stdout, "")
}

func TestTDHTTPGetJSON(t *testing.T) {
	tests := []struct {
		name   string
		code   int
		body   string
		status int
	}{
		{"object", 200, `{"null":{}}`, PASS},
		{"empty object", 200, `{}`, PASS},
		{"wrong success status", 201, `{}`, FAIL},
		{"error with null body", 500, `null`, FAIL},
		{"empty body", 200, ``, FAIL},
		{"null", 200, `null`, FAIL},
		{"array", 200, `[]`, FAIL},
		{"string", 200, `"not an object"`, FAIL},
		{"malformed", 200, `{"null":`, FAIL},
		{"transport", 200, `{}`, FAIL},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(test.code)
					_, _ = w.Write([]byte(test.body))
				}))
			defer server.Close()
			if test.name == "transport" {
				server.Close()
			}

			td := newTestTD("HTTP GET")

			reg, xErr := registry.DefineRegistry(server.URL, XRConfig)
			td.NoErrorStop(xErr)

			td.SetRegistry(reg)
			const path = "/widgets?filter=widgetid=NULL"
			res := td.HTTPGetJSON(path)

			XEqual(t, "Root status", td.Status, test.status)
			XEqual(t, "Request subtests", len(td.Logs), 1)
			requestTD := td.Logs[0].Subtest
			XEqual(t, "Request name", requestTD.TestName, "GET "+path)
			XEqual(t, "Request status", requestTD.Status, test.status)
			if test.status == PASS {
				XCheck(t, res != nil, "Expected a JSON response")
				XEqual(t, "Response status", res.Code, 200)
				XEqual(t, "Response body", string(res.Body), test.body)
				XCheck(t, res.JSON != nil, "Expected a JSON object")
			} else {
				XCheck(t, res == nil, "A failed request must return nil")
			}
			td.Pass("continued")
			XEqual(t, "Final status", td.Status, test.status)
		})
	}

	t.Run("independent requests", func(t *testing.T) {
		var requests atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				if requests.Add(1) == 1 {
					_, _ = w.Write([]byte("null"))
				} else {
					_, _ = w.Write([]byte("{}"))
				}
			}))
		defer server.Close()

		td := newTestTD("HTTP GET")

		reg, xErr := registry.DefineRegistry(server.URL, XRConfig)
		td.NoErrorStop(xErr)

		td.SetRegistry(reg)
		first := td.HTTPGetJSON("/widgets?filter=widgetid=NULL")
		second := td.HTTPGetJSON("/widgets?filter=widgetid=null")
		XCheck(t, first == nil, "The first request must fail")
		XCheck(t, second != nil, "The second request must still run")
		XEqual(t, "Requests", requests.Load(), int32(2))
		XEqual(t, "First status", td.Logs[0].Subtest.Status, FAIL)
		XEqual(t, "Second status", td.Logs[1].Subtest.Status, PASS)
	})

	t.Run("failfast", func(t *testing.T) {
		var requests atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				_, _ = w.Write([]byte("null"))
			}))
		defer server.Close()

		td := newTestTD("HTTP GET")

		reg, xErr := registry.DefineRegistry(server.URL, XRConfig)
		td.NoErrorStop(xErr)

		td.SetRegistry(reg)
		td.Config.FailFast = true
		continued := false
		CatchFailFast(func() {
			td.Run(func(td *TD) {
				td.HTTPGetJSON("/widgets?filter=widgetid=NULL")
				continued = true
				td.HTTPGetJSON("/widgets?filter=widgetid=null")
			})
		})
		XEqual(t, "Root status", td.Status, FAIL)
		XEqual(t, "Requests", requests.Load(), int32(1))
		XEqual(t, "Continued", continued, false)
	})
}

func TestCapabilitiesMissingResponseStatus(t *testing.T) {
	tests := []struct {
		name   string
		code   int
		body   string
		status int
	}{
		{"no capabilities", 200, "null", SKIP},
		{"malformed capabilities", 200, "{", FAIL},
		{"capabilities HTTP error", 500, "null", FAIL},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var requests atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					requests.Add(1)
					w.WriteHeader(test.code)
					_, _ = w.Write([]byte(test.body))
				}))
			defer server.Close()

			root := newTestTD("Capabilities")

			reg, xErr := registry.DefineRegistry(server.URL, XRConfig)
			root.NoErrorStop(xErr)

			root.SetRegistry(reg)
			td := root.Run(ctests.Capabilities)
			XEqual(t, "Capabilities status", td.Status, test.status)
			XEqual(t, "Requests", requests.Load(), int32(1))
			XEqual(t, "Diagnostic",
				td.Logs[len(td.Logs)-1].Text,
				"No capabilities found - leaving")
		})
	}
}

func TestModelLeavesOperationalModelDiscoveryToRegistry(t *testing.T) {
	var modelRequests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if r.URL.Path == "/model" {
				modelRequests.Add(1)
				_, _ = w.Write([]byte(`{
  "groups": {
    "dirs": {
      "singular": "dir",
      "resources": {
        "files": {"singular": "file"}
      }
    }
  }
}`))
			} else {
				_, _ = w.Write([]byte(`{}`))
			}
		}))
	defer server.Close()

	root := newTestTD("Model")
	reg, xErr := registry.DefineRegistry(server.URL, XRConfig)
	root.NoErrorStop(xErr)
	root.SetRegistry(reg)
	result := root.Run(ctests.Model)
	XEqual(t, "Status", result.Status, PASS)
	XCheck(t, reg.Model == nil,
		"Raw model conformance testing MUST NOT seed Registry.Model")
	XEqual(t, "Raw model requests", modelRequests.Load(), int32(1))

	model, xErr := reg.GetModel()
	XNoErr(t, xErr)
	XCheck(t, model == reg.Model, "GetModel MUST own the operational model")
	XEqual(t, "Operational model requests", modelRequests.Load(), int32(2))

	cachedModel, xErr := reg.GetModel()
	XNoErr(t, xErr)
	XCheck(t, cachedModel == model, "GetModel MUST cache the operational model")
	XEqual(t, "Cached model requests", modelRequests.Load(), int32(2))
	XCheck(t, model.Groups["dirs"].GetBaseAttributes()["labels"] != nil,
		"Operational model MUST include processed core attributes")
}

func TestRunConformIsolatesOutputAndConfigState(t *testing.T) {
	staleRun := NewTD(nil, "stale")
	staleRun.Fail("stale failure")

	reg, xErr := registry.DefineRegistry("http://stale.example", XRConfig)
	staleRun.NoErrorStop(xErr)

	staleRegistry := reg
	out := bytes.Buffer{}
	config := &TDConfig{
		Out:          &out,
		Registry:     staleRegistry,
		IgnoreWarn:   true,
		NextStatus:   FAIL,
		ConsoleDepth: 2,
		RunTests:     []string{"TDAllPass"},
		TestRuns: map[string]*TD{
			TestFn(ctests.TDInit).Name(): staleRun,
		},
	}
	targets := []string{"http://one.example", "http://one.example"}
	expected := `PASS: http://one.example
└─ PASS: TDAllPass
Pass: 18   Fail: 0   Warn: 0   Skip: 0

PASS: http://one.example
└─ PASS: TDAllPass
Pass: 18   Fail: 0   Warn: 0   Skip: 0
`

	stdout := captureTestStdout(t, func() {
		if rc := runConform(targets, config); rc != 0 {
			t.Fatalf("Conform run returned %d:\n%s", rc, out.String())
		}
	})
	if stdout != "" {
		t.Fatalf("Conform wrote outside config.Out: %q", stdout)
	}
	if out.String() != expected {
		t.Fatalf("Wrong conform output:\nExpected:\n%s\nGot:\n%s",
			expected, out.String())
	}
	if config.Registry != staleRegistry ||
		config.NextStatus != FAIL ||
		config.ConsoleDepth != 2 ||
		len(config.TestRuns) != 1 ||
		config.TestRuns[TestFn(ctests.TDInit).Name()] != staleRun {

		t.Fatalf("Base TDConfig was mutated: %#v", config)
	}
}

func TestFailedDependenciesPropagateConsistently(t *testing.T) {
	oldWidth := terminalWidth
	terminalWidth = 0
	defer func() {
		terminalWidth = oldWidth
	}()

	freshRoot := newTestTD("fresh")
	freshRoot.Config.FailFast = true
	CatchFailFast(func() { freshRoot.Run(dependencyCaller) })
	freshDependent := freshRoot.Logs[0].Subtest
	fresh := printTD(freshRoot)

	cachedRoot := newTestTD("cached")
	// Seed the cached failure before enabling FailFast for the dependent.
	cachedDependency := NewTD(nil, TestFn(dependencyFailure).Name())
	cachedDependency.Fail("dependency failed")
	cachedRoot.Config.FailFast = true
	cachedRoot.Config.TestRuns[TestFn(dependencyFailure).Name()] =
		cachedDependency
	cachedDependent := cachedRoot.Run(dependencyCaller)
	cached := printTD(cachedRoot)

	XEqual(t, "Fresh Root Status", freshRoot.Status, FAIL)
	XEqual(t, "Fresh Dependent Status", freshDependent.Status, FAIL)
	XEqual(t, "Fresh Dependency Output", fresh, `FAIL: fresh
└─ FAIL: dependencyCaller
   └─ FAIL: dependencyFailure
      └─ FAIL: dependency failed
Pass: 0   Fail: 4   Warn: 0   Skip: 0
`)

	XEqual(t, "Cached Root Status", cachedRoot.Status, FAIL)
	XEqual(t, "Cached Dependent Status", cachedDependent.Status, FAIL)
	XEqual(t, "Cached Dependency Output", cached, `FAIL: cached
└─ FAIL: dependencyCaller
   ├─ FAIL: dependencyFailure (cached)
   └─ Dependency "dependencyFailure" failed, leaving
Pass: 0   Fail: 3   Warn: 0   Skip: 0
`)
}

func TestStopOnFail(t *testing.T) {
	passTD := newTestTD("pass")
	passTD.StopOnFail()

	deferred := false
	continued := false
	root := newTestTD("root")
	result := root.Run(TestFn(func(td *TD) {
		defer func() {
			deferred = true
		}()
		td.Fail("stop")
		td.StopOnFail()
		continued = true
	}))

	XEqual(t, "Status", result.Status, FAIL)
	XEqual(t, "Deferred cleanup", deferred, true)
	XEqual(t, "Continued after failure", continued, false)
}

func TestFailFastStopsEnclosingTests(t *testing.T) {
	for _, failFast := range []bool{false, true} {
		ran := []string{}
		root := newTestTD("root")
		root.Config.FailFast = failFast
		var parent *TD
		CatchFailFast(func() {
			parent = root.Run(TestFn(func(td *TD) {
				td.Run(TestFn(func(td *TD) {
					ran = append(ran, "first")
					td.Fail("boom")
					ran = append(ran, "after-fail")
				}))
				ran = append(ran, "second")
			}))
			root.Run(TestFn(func(td *TD) { ran = append(ran, "sibling") }))
		})

		if failFast {
			XEqual(t, "FailFast ran", ran, []string{"first"})
			XEqual(t, "Root status", root.Status, FAIL)
		} else {
			XEqual(t, "Default ran", ran, []string{
				"first", "after-fail", "second", "sibling"})
			XEqual(t, "Parent status", parent.Status, FAIL)
		}
	}
}

func TestFailFastStopsInsideInlineTests(t *testing.T) {
	ran := []string{}
	root := newTestTD("root")
	root.Config.FailFast = true
	CatchFailFast(func() {
		root.RunInline(TestFn(func(td *TD) {
			td.Run(TestFn(func(td *TD) {
				ran = append(ran, "first")
				td.Fail("boom")
			}))
			td.Run(TestFn(func(td *TD) { ran = append(ran, "second") }))
		}))
		ran = append(ran, "after-inline")
	})
	XEqual(t, "Ran", ran, []string{"first"})
	XEqual(t, "Status", root.Status, FAIL)
}

func TestFailFastNestedInlineAndLocalStop(t *testing.T) {
	ran := []string{}
	root := newTestTD("root")
	root.Config.FailFast = true

	// Plain Stop() only aborts the current test, even with FailFast
	root.Run(TestFn(func(td *TD) {
		td.Run(TestFn(func(td *TD) {
			ran = append(ran, "stopped")
			td.Stop()
		}))
		ran = append(ran, "after-stop")
	}))
	XEqual(t, "Local stop", ran, []string{"stopped", "after-stop"})
	XEqual(t, "Local stop status", root.Status, PASS)

	// A failure under a nested RunInline stops everything, siblings included
	ran = []string{}
	CatchFailFast(func() {
		root.RunInline(TestFn(func(td *TD) {
			td.RunInline(TestFn(func(td *TD) {
				td.Run(TestFn(func(td *TD) {
					ran = append(ran, "first")
					td.Fail("boom")
				}))
				ran = append(ran, "inner-after")
			}))
			ran = append(ran, "outer-after")
		}))
		ran = append(ran, "after-inline")
	})
	XEqual(t, "Nested inline", ran, []string{"first"})
	XEqual(t, "Nested status", root.Status, FAIL)
}

func TestLogHTTP(t *testing.T) {
	td := newTestTD("http")
	res := &HttpResponse{
		Code:   http.StatusTemporaryRedirect,
		Status: "307 Temporary Redirect",
		Body:   []byte("moved"),
		Header: http.Header{
			"Authorization": []string{"secret"},
			"Location":      []string{"https://example.com/next"},
		},
		Error: NewXRError("talking_to_server", "https://example.com",
			"error_detail=moved"),
		JSON: map[string]any{"moved": true},
	}
	td.LogHTTP(res)

	XEqual(t, "Logged", res.Logged, true)
	XEqual(t, "Logs", len(td.Logs), 4)
	XCheck(t, strings.Contains(td.Logs[0].Text, "HTTP error:"),
		"Expected HTTP error log: %q", td.Logs[0].Text)
	XEqual(t, "Status log", td.Logs[1].Text,
		"HTTP status: 307 Temporary Redirect")
	XEqual(t, "Location log", td.Logs[2].Text,
		"HTTP Location: https://example.com/next")
	XEqual(t, "Body log", td.Logs[3].Text, "HTTP body: moved")
	for _, entry := range td.Logs {
		XCheck(t, !strings.Contains(entry.Text, "secret"),
			"HTTP logging MUST NOT expose request secrets: %q", entry.Text)
	}

	td.LogHTTP(res)
	XEqual(t, "Repeated LogHTTP logs", len(td.Logs), 4)

	td.HTTPBodyMustJSON(res, "redirect")
	XEqual(t, "HTTPBodyMustJSON logs", len(td.Logs), 6)

	bodyTD := newTestTD("body")
	bodyRes := &HttpResponse{
		Code:   http.StatusOK,
		Status: "200 OK",
		Body:   []byte(`{"ok":true}`),
		Header: http.Header{},
		JSON:   map[string]any{"ok": true},
	}
	bodyTD.HTTPBodyMustJSON(bodyRes, "body")
	XEqual(t, "Body response logged", bodyRes.Logged, true)
	XEqual(t, "Body logs", len(bodyTD.Logs), 4)
	bodyTD.LogHTTP(bodyRes)
	XEqual(t, "Repeated body logs", len(bodyTD.Logs), 4)

	whitespaceTD := newTestTD("whitespace")
	whitespaceTD.LogHTTP(&HttpResponse{Body: []byte(" \n\n ")})
	XEqual(t, "Whitespace body log", whitespaceTD.Logs[0].Text,
		"HTTP body:  \n\n ")

	emptyTD := newTestTD("empty")
	emptyTD.LogHTTP(&HttpResponse{})
	XEqual(t, "Empty body log", emptyTD.Logs[0].Text,
		"HTTP body: <empty>")

	nilTD := newTestTD("nil")
	nilTD.LogHTTP(nil)
	XEqual(t, "Nil response log", nilTD.Logs[0].Text,
		"HTTP response: <nil>")
}

func TestSetTDStatus(t *testing.T) {
	td := NewTD(nil, "").Run(func(td *TD) { td.Skip() })
	XEqual(t, "", printTD(td), `SKIP: func1 (skip:1)
Pass: 0   Fail: 0   Warn: 0   Skip: 1
`)

	td = NewTD(nil, "").Run(func(td *TD) { td.Fail(); td.Skip() })
	XEqual(t, "", printTD(td), `FAIL: func2
Pass: 0   Fail: 1   Warn: 0   Skip: 0
`)

	td = NewTD(nil, "").Run(func(td *TD) { td.Fail(); td.Warn() })
	XEqual(t, "", printTD(td), `FAIL: func3
Pass: 0   Fail: 1   Warn: 0   Skip: 0
`)

	td = NewTD(nil, "").Run(func(td *TD) { td.Fail(); td.Pass() })
	XEqual(t, "", printTD(td), `FAIL: func4
Pass: 0   Fail: 1   Warn: 0   Skip: 0
`)

	td = NewTD(nil, "").Run(func(td *TD) { td.Warn(); td.Skip() })
	XEqual(t, "", printTD(td), `WARN: func5 (warn:1)
Pass: 0   Fail: 0   Warn: 1   Skip: 0
`)

	td = NewTD(nil, "").Run(func(td *TD) { td.Warn(); td.Fail() })
	XEqual(t, "", printTD(td), `FAIL: func6
Pass: 0   Fail: 1   Warn: 0   Skip: 0
`)

	td = NewTD(nil, "").Run(func(td *TD) { td.Warn(); td.Skip() })
	XEqual(t, "", printTD(td), `WARN: func7 (warn:1)
Pass: 0   Fail: 0   Warn: 1   Skip: 0
`)

	td = NewTD(nil, "").Run(func(td *TD) { td.Warn(); td.Pass() })
	XEqual(t, "", printTD(td), `WARN: func8 (warn:1)
Pass: 0   Fail: 0   Warn: 1   Skip: 0
`)

	td = NewTD(nil, "").Run(func(td *TD) { td.Skip(); td.Fail() })
	XEqual(t, "", printTD(td), `FAIL: func9
Pass: 0   Fail: 1   Warn: 0   Skip: 0
`)

	td = NewTD(nil, "").Run(func(td *TD) { td.Skip(); td.Warn() })
	XEqual(t, "", printTD(td), `WARN: func10 (warn:1)
Pass: 0   Fail: 0   Warn: 1   Skip: 0
`)

	td = NewTD(nil, "").Run(func(td *TD) { td.Skip(); td.Pass() })
	XEqual(t, "", printTD(td), `SKIP: func11 (skip:1)
Pass: 0   Fail: 0   Warn: 0   Skip: 1
`)

}

func dependencyFailure(td *TD) {
	td.Fail("dependency failed")
}

func dependencyCaller(td *TD) {
	td.DependsOn(dependencyFailure)
	td.Pass("unreachable")
}

func newTestTD(name string) *TD {
	td := NewTD(nil, name)
	td.Config = &TDConfig{
		IgnoreWarn: true,
		TestRuns:   map[string]*TD{},
	}
	return td
}

func printTD(td *TD) string {
	out := bytes.Buffer{}
	td.Print(&out, "", 99)
	return out.String()
}

func cachePassedTest(td *TD, fn TestFn) {
	cached := NewTD(nil, fn.Name())
	cached.Config = td.Config
	td.Config.TestRuns[fn.Name()] = cached
}

func captureTestStdout(t *testing.T, fn func()) string {
	t.Helper()

	file, err := os.CreateTemp(t.TempDir(), "stdout")
	if err != nil {
		t.Fatal(err)
	}

	stdout := os.Stdout
	os.Stdout = file
	defer func() {
		os.Stdout = stdout
	}()

	fn()
	os.Stdout = stdout

	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	buf, err := os.ReadFile(file.Name())
	if err != nil {
		t.Fatal(err)
	}
	return string(buf)
}

func Twiddle(in string) string {
	in = strings.ReplaceAll(in, "T", "├")
	in = strings.ReplaceAll(in, "L", "└")
	in = strings.ReplaceAll(in, "D", "─")
	in = strings.ReplaceAll(in, "B", "│")
	return in
}

func TestTreeEdges(t *testing.T) {
	tree := testEdges

	XEqual(t, "All", tree["All"][:3], []TestEdge{
		{"Sniff", false}, {"Model", false}, {"Capabilities", false},
	})
	XEqual(t, "Registry", tree["Registry"], []TestEdge{
		{"Model", true}, {"Capabilities", true},
	})
	XEqual(t, "Sniff", len(tree["Sniff"]), 0)

	// Capabilities has "// td.DependsOn(ctests.Model)" commented out
	XEqual(t, "Capabilities", len(tree["Capabilities"]), 0)
}

func TestTDJSONPreservesOrderAndEscaping(t *testing.T) {
	root := NewTD(nil, `root "quoted"`)
	root.Config.ShowLogs = true

	child := NewTD(root, "child")
	child.Pass("line\n\"value\"")
	root.Warn("careful")
	root.Log("<raw>")

	out := bytes.Buffer{}
	if err := printTDJSON(&out, []*TD{root}); err != nil {
		t.Fatal(err)
	}

	XEqual(t, "TD JSON", out.String(), `[
  {
    "name": "root \"quoted\"",
    "status": "PASS",
    "pass": 3,
    "fail": 0,
    "warn": 1,
    "skip": 0,
    "entries": [
      {
        "subtest": {
          "name": "child",
          "status": "PASS",
          "pass": 2,
          "fail": 0,
          "warn": 0,
          "skip": 0,
          "entries": [
            {
              "status": "PASS",
              "text": "line\n\"value\""
            }
          ]
        }
      },
      {
        "status": "WARN",
        "text": "careful"
      },
      {
        "status": "LOG",
        "text": "\u003craw\u003e"
      }
    ]
  }
]
`)
}

func TestTDJSONRejectsInvalidStatus(t *testing.T) {
	defer func() {
		XEqual(t, "Panic", fmt.Sprint(recover()), "invalid TD status: 0")
	}()
	tdJSONStatus(0)
}
