package main

import (
	"fmt"
	"io"
	"os"
	"reflect"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/xregistry/server/cmds/xr/xrlib"
	. "github.com/xregistry/server/common"
	"github.com/xregistry/server/registry"
	"golang.org/x/term"
)

var PASS = 1
var FAIL = 2
var WARN = 3
var SKIP = 4
var LOG = 5 // Only shown on failure or when they ask to see all logs
var MSG = 6 // Like LOG but will always be printed
var StatusText = []string{"", "PASS", "FAIL", "WARN", "SKIP", "LOG", "MSG"}

var tdDebug = false
var terminalWidth = 79

type TestFn func(td *TD)

// CTests is the receiver for all conformance tests. Every exported method of
// the form "func (ctests *CTests) Name(td *TD)" is discoverable and can be
// selected via "--run Name" (case-insensitive). Methods prefixed with "TD"
// test the TD infrastructure itself and are not meant for end-users.
type CTests struct{}

func init() {
	fd := int(os.Stdout.Fd())
	if term.IsTerminal(fd) {
		w, _, err := term.GetSize(fd)
		if err == nil && w > 20 {
			terminalWidth = w - 1
		}
	}
}

type TDConfig struct {
	Out          io.Writer
	Output       string
	Server       string
	Registry     *registry.Registry
	Capabilities *Capabilities

	FailFast       bool
	IgnoreWarn     bool
	NextStatus     int
	ShowSkips      bool
	ShowWarns      bool
	ShowLogs       bool // EnvBool("XR_SHOWLOGS", false)
	ShowStats      bool
	ConsoleDepth   int
	AllowMutations bool

	TestRuns map[string]*TD
	RunTests []string // Names of CTests methods, as returned by FindTest
}

// TestData
type TD struct {
	TestName string
	Parent   *TD `json:"-"`
	Logs     []*LogEntry

	Status int // PASS, FAIL, ...
	Config *TDConfig

	NumPass int // These will include the status of _this_ TD and its children
	NumFail int
	NumWarn int
	NumSkip int
}

type LogEntry struct {
	Date    time.Time
	Type    int // pass, fail, warning, skip, else log or TD
	Text    string
	Subtest *TD
}

func (fn TestFn) Name() string {
	name := runtime.FuncForPC(reflect.ValueOf(fn).Pointer()).Name()
	index := strings.LastIndex(name, ".")
	if index >= 0 {
		name = name[index+1:]
	}
	// Method values (s.Foo) get a "-fm" suffix
	return strings.TrimSuffix(name, "-fm")
}

// "args" is an sprintf set of args - e.g. ["foo %d", 5] to allow for
// dynamic naming of the new TD
func NewTD(args ...any) *TD {
	name := ""

	if len(args) > 0 {
		if f, ok := args[0].(string); !ok {
			panic("initial arg must be a string")
		} else {
			name = fmt.Sprintf(f, args[1:]...)
		}
	}

	newTD := &TD{
		TestName: name,
		Parent:   nil,
		Logs:     []*LogEntry{},

		Status: PASS,
		Config: &TDConfig{
			Out:      os.Stdout,
			TestRuns: map[string]*TD{},
		},
		NumPass: 1,
	}

	return newTD
}

func (td *TD) NewTD(args ...any) *TD {
	newTD := NewTD(args...)

	newTD.Parent = td
	newTD.Config = td.Config

	newLE := &LogEntry{
		Date:    time.Now(),
		Type:    0,
		Text:    "",
		Subtest: newTD,
	}

	td.Logs = append(td.Logs, newLE)
	td.AddStatus(PASS)

	return newTD
}

func (td *TD) ExitCode() int {
	if td.Status == PASS || td.Status == SKIP ||
		(td.Config.IgnoreWarn && td.Status == WARN) {

		return 0
	}
	if td.Status == 0 {
		return 255
	}
	return td.Status
}

func (td *TD) Dump(indent string) {
	fmt.Printf("%sTestName: %s\n", indent, td.TestName)
	if len(td.Logs) > 0 {
		fmt.Printf("%s  Logs:\n", indent)
		for _, le := range td.Logs {
			if le.Subtest != nil {
				fmt.Printf("%s    %s", indent, le.Date.Format(time.RFC3339))
				le.Subtest.Dump(indent + "    ")
			} else {
				fmt.Printf("%s    %s (%s) %q\n", indent,
					le.Date.Format(time.RFC3339), StatusText[le.Type],
					le.Text)
			}
		}
	}
}

func (td *TD) String() string {
	str := strings.Builder{}

	td.Print(&str, "", 0)
	return str.String()
}

func (td *TD) Print(out io.Writer, indent string, depth int) {
	goDeep := depth >= 0 || td.Status == FAIL ||
		(td.Config.ShowWarns && td.NumWarn > 0) ||
		(td.Config.ShowSkips && td.NumSkip > 0)
	if goDeep {
		td.write(out, indent, depth)
	}

	fmt.Fprintf(out, indent+"Pass: %d   Fail: %d   Warn: %d   Skip: %d\n",
		td.NumPass, td.NumFail, td.NumWarn, td.NumSkip)
}

func TDDebug(out io.Writer, fmtStr string, args ...any) {
	if tdDebug {
		str := fmt.Sprintf(fmtStr, args...)
		if str[len(str)-1] != '\n' {
			str += "\n"
		}
		out.Write([]byte(str))
	}
}

func (td *TD) write(out io.Writer, indent string, depth int) {
	goDeep := depth >= 0 || td.Status == FAIL ||
		(td.Config.ShowWarns && td.NumWarn > 0) ||
		(td.Config.ShowSkips && td.NumSkip > 0)

	td.writeHeader(out, indent, depth)
	if goDeep {
		td.writeBody(out, indent, depth-1)
	}
}

func (td *TD) writeHeader(out io.Writer, indent string, depth int) {
	// PASS: NAME
	// PASS: NAME (warn:X,skip:X)
	// PASS: NAME (pass:X,fail:X,warn:X,skip:X)   --stats
	str := indent + StatusText[td.Status] + ": " + td.TestName

	if td.Config.ShowStats || td.NumSkip > 0 || td.NumWarn > 0 {
		strs := []string{}

		if td.Config.ShowStats {
			strs = append(strs, fmt.Sprintf("pass:%d", td.NumPass))
			strs = append(strs, fmt.Sprintf("fail:%d", td.NumFail))
		}
		if td.Config.ShowStats || td.NumWarn > 0 {
			strs = append(strs, fmt.Sprintf("warn:%d", td.NumWarn))
		}
		if td.Config.ShowStats || td.NumSkip > 0 {
			strs = append(strs, fmt.Sprintf("skip:%d", td.NumSkip))
		}

		str += " (" + strings.Join(strs, ",") + ")"
	}

	if tdDebug {
		str += fmt.Sprintf(" (hd: %d", depth)
	}
	out.Write([]byte(str + "\n"))

	// TDDebug(out,"%s %d/%d/%d/%d",
	// str, td.NumPass, td.NumFail, td.NumWarn, td.NumSkip)
}

func (td *TD) writeBody(out io.Writer, indent string, depth int) {
	goDeep := depth >= 0 || td.Status == FAIL ||
		(td.Config.ShowWarns && td.NumWarn > 0) ||
		(td.Config.ShowSkips && td.NumSkip > 0)

	if !goDeep {
		return
	}
	saveIndent := indent
	endSaveIndent := strings.ReplaceAll(saveIndent, "├─", "│ ")

	// Calc the last logEntry - skipping the LOG messages at the end
	lastLog := len(td.Logs) - 1
	TDDebug(out, "%sstat:%s sl:%v", indent, StatusText[td.Status],
		td.Config.ShowLogs)
	// if td.Status != FAIL && td.Config.ShowLogs == false {
	// I can't remember why I wanted to skip the trailing LOG messages, so
	// for now just comment it out but keep it
	/*
				if td.Config.ShowLogs == false {
					for ; lastLog > 0; lastLog-- {
						log := td.Logs[lastLog]
						if log.Type == LOG {
							TDDebug(out, "%s  dropping  le:%s", indent, log.Text)
							continue
						}

						if (log.Type == FAIL ||
		                (log.Subtest != nil && log.Subtest.Status == FAIL)) ||
		                depth > 0 {
							break
						}
						TDDebug(out, "%s  dropping  le:%s", indent, log.Text)
					}
				}
	*/
	TDDebug(out, "%sLL:%d len:%d depth:%d", indent, lastLog, len(td.Logs), depth)

	for i := 0; i <= lastLog; i++ {
		le := td.Logs[i]
		TDDebug(out, "%sprocessing %s l#%d depth:%d", indent, le.Text, i, depth)
		str := ""
		// date := le.Date.Format(time.RFC3339)
		if i == lastLog {
			indent = endSaveIndent + "└─ "
		} else if i < lastLog {
			indent = endSaveIndent + "├─ "
		}

		if tdDebug {
			le.Text += fmt.Sprintf(" (bd: %d ll:%d i:%d", depth, lastLog, i)
		}
		if le.Type > 0 && le.Type < LOG {
			str = PrettyPrint(indent, StatusText[le.Type]+": ", le.Text)
		} else if le.Subtest == nil { // log or msg
			// Show logs it's a MSG, they asked for all logs, or TD=FAIL
			if le.Type == MSG || td.Config.ShowLogs || td.Status == FAIL {
				str = PrettyPrint(indent, "", le.Text)
			}
		} else { // subtest
			// nextDepth := depth
			// if depth > 0 {
			// nextDepth = nextDepth - 1
			// }
			if i == lastLog {
				le.Subtest.writeHeader(out, endSaveIndent+"└─ ", depth)
				le.Subtest.writeBody(out, saveIndent+"   ", depth-1)
			} else /* if i < lastLog */ {
				le.Subtest.write(out, indent, depth)
			}
		}
		out.Write([]byte(str))
	}
}

func (td *TD) AddStatus(status int) {
	if status == 0 || status >= LOG {
		return
	}
	/*
		fmt.Printf("  %q before status: %s", td.TestName, StatusText[td.Status])
		fmt.Printf(" ( %d / %d / %d / %d\n", td.NumPass, td.NumFail,
		td.NumWarn, td.NumSkip)
	*/

	if status == FAIL {
		td.Status = FAIL
	}

	// Recalc totals, up the chain
	// [] = Pass, Fail, Warn, Skip
	for p := td; p != nil; p = p.Parent {
		// fmt.Printf("    Recalc'ing: %s\n", p.TestName)
		sums := [4]int{0, 0, 0, 0}
		sums[p.Status-1] = 1
		for _, le := range p.Logs {
			if le.Subtest != nil {
				sums[0] += le.Subtest.NumPass
				sums[1] += le.Subtest.NumFail
				sums[2] += le.Subtest.NumWarn
				sums[3] += le.Subtest.NumSkip
			} else if le.Type > 0 && le.Type < LOG {
				sums[le.Type-1]++
			}
		}
		p.NumPass = sums[0]
		p.NumFail = sums[1]
		p.NumWarn = sums[2]
		p.NumSkip = sums[3]
		// fmt.Printf("    After Recalc: %s - %v\n", p.TestName, sums)
	}

	// ShowStack()
	/*
		fmt.Printf("  %q after status: %s", td.TestName, StatusText[td.Status])
		fmt.Printf(" ( %d / %d / %d / %d\n", td.NumPass, td.NumFail,
		td.NumWarn, td.NumSkip)
	*/

	if status == FAIL && td.Parent != nil {
		td.Parent.AddStatus(td.Status)
	}
}

// For testing of TD itself. Tell the system what the next status is meant
// to be, and if it matches then it passed.
func (td *TD) Expect(status int) {
	td.Config.NextStatus = status
}

// PASS|FAIL|WARN|SKIP, testNameText, substitute args for testName
func (td *TD) Report(status int, args ...any) {
	status = td.recordStatus(status, args...)
	if td.Config.FailFast && status == FAIL {
		panic(failFastStop)
	}
}

func (td *TD) recordStatus(status int, args ...any) int {
	// fmt.Printf("Report: %q %s : %v\n", td.TestName, StatusText[status], args)

	line := ""
	if len(args) > 0 {
		line = fmt.Sprintf(args[0].(string), args[1:]...)
	}

	// Strictly for testing of TD itself
	if td.Config.NextStatus != 0 {
		if td.Config.NextStatus == status {
			line = StatusText[status] + ": " + line
			status = PASS
		} else {
			line = fmt.Sprintf("Expected %q, got: %s: %s",
				StatusText[td.Config.NextStatus], StatusText[status], line)
			status = FAIL
		}
		td.Config.NextStatus = 0
	}

	if len(args) > 0 {
		td.Logs = append(td.Logs, &LogEntry{
			Date:    time.Now(),
			Type:    status,
			Text:    line,
			Subtest: nil,
		})
	} else {
		// No args means we're trying to change the current TD's status
		if status < LOG {
			switch td.Status {
			case FAIL:
				// don't change me
			case PASS:
				td.Status = status
			case SKIP:
				// FAIL or WARN can change me
				if status != PASS {
					td.Status = status
				}
			case WARN:
				// Only FAIL is worth changing over
				if status == FAIL {
					td.Status = status
				}
			}
		}
	}
	td.AddStatus(status)
	return status
}

// IMPORTANT!!!! No args means set the status of "td", while any args
// means we want a nested/child log entry with the passed-in status.
// So td.Skip() will set td's status to SKIP
// while td.Skip("hello") will NOT changes td's status directly, it'll
// add a new log entry with a status of SKIP.
// The pattern for setting a TD and adding a comment about "why?" is to do:
// td.Msg("...reason...")
// td.Skip()
// NOT: td.Skip("...reason...")
// Consider adding: SkipReason(args), others?
func (td *TD) Pass(args ...any)    { td.Report(PASS, args...) }
func (td *TD) Fail(args ...any)    { td.Report(FAIL, args...) }
func (td *TD) FailNow(args ...any) { td.Report(FAIL, args...); td.Stop() }
func (td *TD) Warn(args ...any)    { td.Report(WARN, args...) }
func (td *TD) Skip(args ...any)    { td.Report(SKIP, args...) }
func (td *TD) Log(args ...any)     { td.Report(LOG, args...) }
func (td *TD) Msg(args ...any)     { td.Report(MSG, args...) }
func (td *TD) Stop()               { panic("stop") }

func (td *TD) StopOnFail() {
	if td.Status == FAIL {
		td.Stop()
	}
}

func (td *TD) DependsOn(fn TestFn) {
	depStatus := PASS

	if prevTD, ok := td.Config.TestRuns[fn.Name()]; ok {
		depStatus = prevTD.Status
		stats := ""
		if td.Config.ShowStats {
			stats = fmt.Sprintf(" - pass:%d,fail:%d,warn:%d,skip:%d",
				td.NumPass, td.NumFail, td.NumWarn, td.NumSkip)
		}
		td.recordStatus(prevTD.Status, "%s (cached%s)", fn.Name(), stats)
	} else {
		newTD := td.Run(fn)
		depStatus = newTD.Status
	}

	if depStatus == FAIL {
		td.AddStatus(FAIL)
		td.Msg("Dependency %q failed, stopping", fn.Name())
		td.Stop()
	}
}

func (td *TD) Run(fn TestFn) *TD {
	return td.RunNamed(fn.Name(), fn)
}

// RunNamed is Run for functions whose name can't be derived from fn itself,
// e.g. ones discovered via reflection.
func (td *TD) RunNamed(fnName string, fn TestFn) *TD {
	before, name, _ := strings.Cut(fnName, ".")
	if name == "" {
		name = before
	}
	newTD := td.NewTD(name)

	// Save in the cache
	td.Config.TestRuns[fnName] = newTD

	runCatchStop(fn, newTD)

	return newTD
}

// RunInline runs fn against td itself instead of a new child TD, so fn adds
// no level of its own (or any stats) to the results.
func (td *TD) RunInline(fn TestFn) {
	runCatchStop(fn, td)
}

// failFastStop is panic'd (rather than "stop") when --failfast sees a
// failure so that it unwinds through every enclosing test instead of just
// the failing one. Use CatchFailFast at the top to stop the whole run.
const failFastStop = "failfast"

// CatchFailFast runs fn and swallows a --failfast stop, which ends fn
// immediately. The failure is already recorded in the TD tree.
func CatchFailFast(fn func()) {
	defer func() {
		if r := recover(); r != nil && r != failFastStop {
			panic(r)
		}
	}()
	fn()
}

// runCatchStop runs fn(td) and catches any panic("stop") from td.Stop().
func runCatchStop(fn TestFn, td *TD) {
	defer func() {
		if r := recover(); r != nil && r != "stop" {
			panic(r)
		}
	}()
	fn(td)
}

func (td *TD) Must(expr bool, args ...any) {
	if !expr {
		td.Fail(args...)
		return
	}
	td.Pass(args...)
}

func (td *TD) MustEqual(exp any, got any, args ...any) {
	// Special-case int so it looks nicer
	expInt, ok1 := exp.(int)
	gotInt, ok2 := got.(int)
	if ok1 && ok2 && (expInt != gotInt) {
		nTD := td.NewTD(args...)
		nTD.Log("Exp(%T): %d", exp, exp)
		nTD.Log("Got(%T): %d", got, got)
		nTD.Fail()
		return
	}

	expJSON := ToJSON(exp)
	gotJSON := ToJSON(got)

	if expJSON != gotJSON {
		// Created nested TD to indent diff
		nTD := td.NewTD(args...)
		nTD.Log("Exp(%T): %s", exp, expJSON)
		nTD.Log("Got(%T): %s", got, gotJSON)
		nTD.Log("Diff(exp/got): %s", Diff("Exp", expJSON, "Got", gotJSON))
		nTD.Fail()
		// nTD.FailNow()
		// td.Fail(args...)
		return
	}
	td.Pass(args...)
}

func oldDiff(exp string, got string) string {
	expPos, gotPos := 0, 0
	expLen, gotLen := len(exp), len(got)

	for {
		if expPos == expLen && gotPos == gotLen {
			return ""
		}
		if expPos == expLen && gotPos < gotLen {
			return fmt.Sprintf("Exp ended early. Remaining Got: %.20s",
				got[gotPos:])
		}
		if expPos < expLen && gotPos == gotLen {
			return fmt.Sprintf("Got ended early. Remaining Exp: %.20s",
				exp[expPos:])
		}
		if exp[expPos] != got[gotPos] {
			return fmt.Sprintf("(pos: %d) '%.15s' vs '%.15s'",
				expPos, exp[expPos:], got[gotPos:])
		}
		expPos++
		gotPos++
	}
}

func (td *TD) MustNotEqual(exp any, got any, args ...any) {
	if reflect.DeepEqual(exp, got) {
		td.Log("Exp(%T): %s", exp, ToJSON(exp))
		td.Log("Got(%T): %s", got, ToJSON(got))
		td.Fail(args...)
		return
	}
	td.Pass(args...)
}

func (td *TD) GetObjProp(obj map[string]any, prop string) (any, bool) {
	pp, err := PropPathFromUI(prop)
	PanicIf(err != nil, "Error in test prop: %s(%s)", prop, err)
	val, ok, err := ObjectGetProp(obj, pp)
	PanicIf(err != nil, "Error in test prop: %s(%s)", prop, err)
	return val, ok
}

func (td *TD) NoError(errAny any, args ...any) {
	if IsNil(errAny) {
		return
	}
	td.Log("Unexpected error: %s", errAny)
	td.Fail(args...)
}

func (td *TD) NoErrorStop(errAny any, args ...any) {
	if IsNil(errAny) {
		return
	}
	td.Log("Unexpected error: %s", errAny)
	td.FailNow(args...)
}

func (td *TD) ObjPropMustEqual(obj map[string]any, prop string, exp any) {
	pp, err := PropPathFromUI(prop)
	if err != nil {
		Panicf("Error in test prep: %s(%s)", prop, err)
	}
	res, _, err := ObjectGetProp(obj, pp)
	td.NoError(err, "Error getting prop(%s): %s", pp.UI(), err)
	daInt, err := AnyToUInt(res)
	if err == nil {
		res = daInt
	}
	if !reflect.DeepEqual(exp, res) {
		td.Log("Exp(%T): %s", exp, ToJSON(exp))
		td.Log("Got(%T): %s", res, ToJSON(res))
		td.Fail("Wrong value for attribute %q", prop)
		return
	}
	td.Pass("%q (%d) MUST be = %q", prop, daInt, exp)
}

func (td *TD) ObjPropMustNotEqual(obj map[string]any, prop string, exp any) {
	pp, err := PropPathFromUI(prop)
	if err != nil {
		Panicf("Error in test prep: %s(%s)", prop, err)
	}
	res, _, err := ObjectGetProp(obj, pp)
	td.NoError(err, "Error getting prop(%s): %s", pp.UI(), err)
	if IsNil(res) {
		td.Fail("%q MUST not be null", prop)
		return
	}

	// expStr := MaxString(exp, 20)
	resStr := MaxString(res, 20)
	if reflect.DeepEqual(exp, res) {
		td.Log("Exp(%T): %s", exp, ToJSON(exp))
		td.Log("Got(%T): %s", res, ToJSON(res))
		td.Fail("Wrong value for attribute %q (%s)", prop, resStr)
		return
	}
	td.Pass("%q (%s) MUST be != %q", prop, resStr, exp)
}

func (td *TD) ObjPropMustExist(obj map[string]any, prop string) {
	pp, err := PropPathFromUI(prop)
	if err != nil {
		Panicf("Error in test prep: %s(%s)", prop, err)
	}
	res, _, err := ObjectGetProp(obj, pp)
	td.NoError(err, "Error getting prop(%s): %s", pp.UI(), err)
	if IsNil(res) {
		td.Fail("Attribute %q MUST not be null", prop)
		return
	}
	td.Pass("%q MUST exist", prop)
}

func (td *TD) ObjPropMustNotExist(obj map[string]any, prop string) {
	pp, err := PropPathFromUI(prop)
	if err != nil {
		Panicf("Error in test prep: %s(%s)", prop, err)
	}
	res, _, err := ObjectGetProp(obj, pp)
	td.NoError(err, "Error getting prop(%s): %s", pp.UI(), err)
	if !IsNil(res) {
		td.Fail("Attribute %q MUST be null", prop)
		return
	}
	td.Pass("%q MUST not exist", prop)
}

var RFC3339re = regexp.MustCompile("^" + REG_RFC3339 + "$")

func (td *TD) ObjPropMustBeTimestamp(obj map[string]any, prop string) {
	pp, err := PropPathFromUI(prop)
	if err != nil {
		Panicf("Error in test prep: %s(%s)", prop, err)
	}
	res, _, err := ObjectGetProp(obj, pp)
	td.NoError(err, "Error getting prop(%s): %s", pp.UI(), err)

	if resStr, ok := res.(string); ok && RFC3339re.MatchString(resStr) {
		td.Pass("%q (%s) MUST be a timestmap", prop, resStr)
	} else {
		td.Fail("%q (%v) MUST be a timestmap", prop, res)
	}
}

func (td *TD) ObjPropMustBeLargerInt(obj map[string]any, prop string, val int) {
	pp, err := PropPathFromUI(prop)
	if err != nil {
		Panicf("Error in test prep: %s(%s)", prop, err)
	}
	res, _, err := ObjectGetProp(obj, pp)
	td.NoError(err, "Error getting prop(%s): %s", pp.UI(), err)

	resFloat, ok1 := res.(float64)
	resInt, ok2 := res.(int64)
	if !ok1 && !ok2 {
		td.Fail("%q (%v) MUST be an int", prop, res)
		return
	}
	if !ok2 {
		resInt = int64(resFloat)
		if resFloat != float64(resInt) {
			td.Fail("%q (%v) MUST be an int", prop, res)
			return
		}
	}

	if resInt > int64(val) {
		td.Fail("%q (%v) MUST be > %d", prop, res, val)
	} else {
		td.Pass("%q (%v) MUST be > %d", prop, res, val)
	}
}

func (td *TD) ObjPropMustBeGreaterEqualInt(obj map[string]any, prop string, val int) {
	pp, err := PropPathFromUI(prop)
	if err != nil {
		Panicf("Error in test prep: %s(%s)", prop, err)
	}
	res, _, err := ObjectGetProp(obj, pp)
	td.NoError(err, "Error getting prop(%s): %s", pp.UI(), err)

	resFloat, ok1 := res.(float64)
	resInt, ok2 := res.(int64)
	if !ok1 && !ok2 {
		td.Fail("%q (%v) MUST be a int", prop, res)
		return
	}
	if !ok2 {
		resInt = int64(resFloat)
		if resFloat != float64(resInt) {
			td.Fail("%q (%v) MUST be a int", prop, res)
			return
		}
	}

	if resInt >= int64(val) {
		td.Pass("%q (%v) MUST be >= %d", prop, res, val)
	} else {
		td.Fail("%q (%v) MUST be >= %d", prop, res, val)
	}
}

func (td *TD) Should(expr bool, args ...any) {
	if !expr {
		td.Warn(args...)
		return
	}
	td.Pass(args...)
}

func (td *TD) ShouldEqual(exp any, got any, args ...any) {
	if !reflect.DeepEqual(exp, got) {
		td.Log("Exp: %s", ToJSON(exp))
		td.Log("Got: %s", ToJSON(got))
		td.Warn(args...)
		return
	}
	td.Pass(args...)
}

// HTTPGetJSON records a request subtest and returns nil after a failed check.
// FailFast still stops execution on the first failure.
func (td *TD) HTTPGetJSON(path string) *HttpResponse {
	nTD := td.NewTD("GET %s", path)
	res, xErr := HttpDo(&HttpRequest{
		Verb:    "GET",
		URL:     td.GetRegistry().WithPath(path),
		Headers: xrlib.HTTPHeaders,
		Body:    nil,
		Debug:   VerboseCount > 2,
	})
	nTD.LogHTTP(res)
	if res == nil {
		nTD.Fail("GET %s MUST return an HTTP response", path)
		return nil
	}
	nTD.NoError(xErr, "GET %s", path)
	if nTD.Status == FAIL {
		return nil
	}

	nTD.HTTPStatusMustEqual(res, 200, "GET %s", path)
	if nTD.Status == FAIL {
		return nil
	}

	nTD.HTTPBodyMustJSON(res, "GET %s", path)
	if nTD.Status == FAIL {
		return nil
	}
	return res
}

func (td *TD) LogHTTP(res *HttpResponse) {
	if res == nil {
		td.Log("HTTP response: <nil>")
		return
	}
	if res.Logged {
		return
	}
	res.Logged = true

	if res.Error != nil {
		td.Log("HTTP error: %s", res.Error)
	}
	if res.Status != "" {
		td.Log("HTTP status: %s", res.Status)
	} else if res.Code != 0 {
		td.Log("HTTP status: %d", res.Code)
	}
	if location := res.Header.Get("Location"); location != "" {
		td.Log("HTTP Location: %s", location)
	}

	if len(res.Body) == 0 {
		td.Log("HTTP body: <empty>")
	} else {
		td.Log("HTTP body: %s", string(res.Body))
	}
}

func (td *TD) HTTPStatusMustEqual(res *HttpResponse, exp int, args ...any) {
	if res == nil {
		td.Fail(args...)
		return
	}
	str := ""
	if len(args) > 0 {
		str = "'" + fmt.Sprintf(args[0].(string), args[1:]...) + "' "
	}
	td.MustEqual(exp, res.Code, "%sMUST return %d", str, exp)
}

func (td *TD) HTTPStatusShouldEqual(res *HttpResponse, exp int, args ...any) {
	if res == nil {
		td.Fail(args...)
		return
	}
	td.ShouldEqual(exp, res.Code, args...)
}

func (td *TD) HTTPHeaderMustEqual(res *HttpResponse, header, exp string, args ...any) {
	if res == nil {
		td.Fail(args...)
		return
	}
	gotHeader := res.Header.Get(header)
	td.MustEqual(exp, gotHeader, args...)
}

func (td *TD) HTTPGetProp(res *HttpResponse, prop string) any {
	if res == nil {
		td.Fail("No HttpResponse")
		return nil
	}
	return res.JSON[prop]
}

func (td *TD) HTTPPropMustEqual(res *HttpResponse, prop string, exp any) {
	if res == nil {
		td.Fail("No HttpResponse")
		return
	}
	td.ObjPropMustEqual(res.JSON, prop, exp)
}

func (td *TD) HTTPPropMustNotEqual(res *HttpResponse, prop string, exp any) {
	if res == nil {
		td.Fail("No HttpResponse")
		return
	}
	td.ObjPropMustNotEqual(res.JSON, prop, exp)
}

func (td *TD) HTTPPropMustBeTimestamp(res *HttpResponse, prop string) {
	if res == nil {
		td.Fail("No HttpResponse")
		return
	}
	td.ObjPropMustBeTimestamp(res.JSON, prop)
}

func (td *TD) HTTPBodyMustJSON(res *HttpResponse, args ...any) {
	td.LogHTTP(res)

	str := ""
	if len(args) > 0 {
		str = "'" + fmt.Sprintf(args[0].(string), args[1:]...) + "' "
	}

	if res == nil {
		td.Fail("%sMUST return an HTTP response", str)
		return
	}
	td.Must(len(res.Body) > 0, "%sMUST return a non-empty body", str)
	td.Must(res.JSON != nil, "%sMUST return a JSON body", str)
}

func PrettyPrint(indent string, prefix string, text string) string {
	rIndent := []rune(indent)                     // rune-Indent
	rPrefix := []rune(prefix)                     // rune-Prefix
	rRest := []rune(strings.TrimRight(text, " ")) // rune-Rest-of-text

	cIndent := append([]rune{}, rIndent...) // clean-Indent
	cIndent = append(cIndent, []rune(strings.Repeat(" ", len(rPrefix)))...)
	width := terminalWidth - len(cIndent)

	// Just for first line, then use cIndent
	rIndent = append(rIndent, rPrefix...)

	str := []rune{}
	first := true

	for len(rRest) > 0 || first {
		first = false
		chopAt := 0
		lastSpace := -1
		skip := false

		for ; chopAt < len(rRest); chopAt++ {
			if rRest[chopAt] == '\n' {
				str = append(str, rIndent...)
				tmp := strings.TrimRight(string(rRest[:chopAt]), " ") + "\n"
				str = append(str, []rune(tmp)...)
				rRest = rRest[chopAt+1:]
				if len(rRest) == 0 {
					// Make sure we go thru it one more time to add blank line
					first = true
				}
				skip = true
				break
			}
			if rRest[chopAt] == ' ' {
				lastSpace = chopAt
			}

			// Normally we'd check this before the \n and ' ' but if the next
			// char (the one we want to skip on at the end of the line) is a
			// space then go ahead and break on that instead
			if (terminalWidth > 20) && chopAt+1 > width {
				break
			}
		}
		if !skip {
			if (terminalWidth > 20) && chopAt+1 > width && lastSpace >= 0 {
				chopAt = lastSpace
			}
			str = append(str, rIndent...)
			tmp := strings.TrimRight(string(rRest[:chopAt]), " ")
			str = append(str, []rune(tmp)...)
			str = append(str, rune('\n'))
			rRest = []rune(strings.TrimLeft(string(rRest[chopAt:]), " "))
		}
		rIndent = cIndent

		tmp := strings.ReplaceAll(string(rIndent), "└─", "  ")
		rIndent = []rune(strings.ReplaceAll(tmp, "├─", "│ "))
	}

	return string(str)
}

func (td *TD) GetRegistry() *xrlib.CLIReg {
	if td.Config.Registry == nil {
		td.FailNow("Registry isn't set")
	}
	return (*xrlib.CLIReg)(td.Config.Registry)
}

func (td *TD) SetRegistry(r *registry.Registry) *TD {
	td.Config.Registry = r
	return td
}

func (td *TD) GetCapabilities() *Capabilities {
	if td.Config.Capabilities == nil {
		td.FailNow("Capabilities isn't set")
	}
	return td.Config.Capabilities
}

func (td *TD) SetCapabilities(c *Capabilities) *TD {
	td.Config.Capabilities = c
	return td
}

var TD_OPTIONAL = "optional" // MAY be present
var TD_REQUIRED = "required" // MUST be present
var TD_RE = ".re."
var TD_EQ = "="
var TD_NE = "!="
var TD_LT = "<"
var TD_LE = "<="
var TD_GT = ">"
var TD_GE = ">="
var TD_EXIST = "exists"
var TD_NOT_EXIST = "not exists"
var TD_MAY = "MAY"       // MAY meet the op criteria ("must" var)
var TD_MUST = "MUST"     // MUST meet the op criteria ("must" var)
var TD_SHOULD = "SHOULD" // SHOULD meet the op criteria ("must" var)

func (td *TD) ObjCheck(obj map[string]any, attr string, args ...any) {
	required := false
	op := TD_EQ
	must := TD_MUST
	expAny := any(nil)
	expAnySet := false
	textArgs := []any{}
	text := ""

	if obj == nil {
		panic("obj is nil")
	}

	for _, arg := range args {
		if arg == TD_OPTIONAL || arg == TD_REQUIRED {
			required = (arg == TD_REQUIRED)
		} else if arg == TD_MUST || arg == TD_SHOULD || arg == TD_MAY {
			must = arg.(string)
		} else if arg == TD_RE || arg == TD_EQ || arg == TD_NE ||
			arg == TD_LT || arg == TD_LE || arg == TD_GT || arg == TD_GE ||
			arg == TD_EXIST || arg == TD_NOT_EXIST {
			op = arg.(string)
		} else {
			if !expAnySet {
				expAny = arg
				expAnySet = true
			} else {
				textArgs = append(textArgs, arg)
			}
		}
	}

	expNice := expAny

	if len(textArgs) > 0 {
		f, ok := textArgs[0].(string)
		if !ok {
			panic(fmt.Sprintf("first text arg (%v) must be a string",
				textArgs[0]))
		}
		text = fmt.Sprintf(f, textArgs[1:]...)
		// text = ". " + text
	}

	attrAny, ok := obj[attr]
	if !ok {
		if required || (op == TD_EXIST && must == TD_MUST) {
			if text != "" {
				td.Fail(text)
			} else {
				td.Fail("%q MUST be present, and is absent", attr)
			}
			return
		}
		if op == TD_NOT_EXIST {
			if text != "" {
				td.Pass(text)
			} else {
				td.Pass("%q %s NOT be present, and isn't", attr, must)
			}
			return
		}

		if op == TD_EXIST {
			op = "be present"
		} else {
			if expStr, ok := expAny.(string); ok {
				expNice = `"` + expStr + `"`
			}
			op = fmt.Sprintf("%s %v (if present)", op, expNice)
		}
		what := fmt.Sprintf("%q %s %s, and is absent",
			attr, must, op)

		if text != "" {
			what = text
		}
		if must == TD_SHOULD {
			td.Warn(what)
		} else {
			td.Pass(what)
		}
		return
	}
	attrNice := attrAny

	daType := ""
	expStr := ""
	expInt := 0
	expFloat := 0.0
	expTS := ""
	expBool := false

	if !IsNil(expAny) {
		if expStr, ok = expAny.(string); ok {
			if expStr == "ts" || expStr == "YYYY-MM-DD" {
				daType = "timestamp"
				expTS = ""
				// op = TD_EQ
				expStr = "<timestamp>"
			} else if expStr == "any" {
				daType = "any"
				expStr = ""
			} else {
				if RFC3339re.MatchString(expStr) {
					daType = "timestamp"
					expTS = expStr
					// expStr = ""
				} else {
					daType = "string"
				}
			}
		} else if expFloat, ok = expAny.(float64); ok {
			daType = "float"
		} else if expInt, ok = expAny.(int); ok {
			daType = "int"
		} else if expBool, ok = expAny.(bool); ok {
			daType = "bool"
		} else {
			daType = "any"
		}
	}

	typeMismatch := false
	attrStr := ""
	attrTS := ""
	attrInt := 0
	attrFloat := 0.0
	attrBool := false

	if daType != "" && daType != "any" {
		switch daType {
		case "string":
			attrStr, ok = attrAny.(string)
			if !ok {
				typeMismatch = true
			}
		case "timestamp":
			if attrTS, ok = attrAny.(string); !ok {
				typeMismatch = true
			} else {
				typeMismatch = !RFC3339re.MatchString(attrTS)
			}
		case "int":
			if tmpInt, ok := attrAny.(int64); !ok {
				if tmpFloat, ok := attrAny.(float64); !ok {
					typeMismatch = true
				} else {
					tmpInt = int64(tmpFloat)
					if tmpFloat != float64(tmpInt) {
						typeMismatch = true
					} else {
						attrInt = int(tmpInt)
					}
				}
			} else {
				attrInt = int(tmpInt)
			}
		case "float":
			if tmpFloat, ok := attrAny.(float64); !ok {
				typeMismatch = true
			} else {
				attrFloat = float64(tmpFloat)
			}
		case "bool":
			if attrBool, ok = attrAny.(bool); !ok {
				typeMismatch = true
			}
		default:
			panic(daType)
		}
	}

	if typeMismatch {
		if text != "" {
			td.Fail(text)
		} else {
			td.Fail("%q (%v) MUST be of type %q", attr, attrAny, daType)
		}
		return
	}

	if op == TD_EXIST {
		if text != "" {
			td.Pass(text)
		} else {
			// td.Pass(fmt.Sprintf("%q %s be present", attr, must))
			td.Pass("%q %s be present", attr, must)
		}
		return
	}

	if op == TD_NOT_EXIST {
		what := fmt.Sprintf("%q %s NOT be present, but is", attr, must)
		if text != "" {
			what = text
		}
		if must == TD_MUST {
			td.Fail(what)
		} else if must == TD_SHOULD {
			td.Warn(what)
		} else {
			td.Pass(what)
		}
		return
	}

	passed := false
	nestedTD := (*TD)(nil)

	switch op {
	case TD_RE:
		switch daType {
		case "string":
			re := regexp.MustCompile(expStr)
			passed = re.MatchString(attrStr)
			op = "~="
			expNice = "\"" + expStr + "\""
		default:
			panic(daType)
		}
	case TD_EQ:
		switch daType {
		case "string":
			passed = (attrStr == expStr)
			expNice = "\"" + expStr + "\""
		case "timestamp":
			passed = (expTS == "" || (attrTS == expTS))
			expNice = "\"" + expStr + "\"" // expStr not expTS
		case "int":
			passed = (attrInt == expInt)
		case "float":
			passed = (attrFloat == expFloat)
		case "bool":
			passed = (attrBool == expBool)
			expNice = fmt.Sprintf("%v", expBool)
		case "any":
			passed = reflect.DeepEqual(attrAny, expAny)
			expNice = reflect.ValueOf(expAny).Kind().String()
			attrNice = reflect.ValueOf(attrAny).Kind().String()
			/*
				if !passed {
					// Created nested TD to indent diff
					nestedTD = td.NewTD()
					expJSON := ToJSON(expAny)
					attrJSON := ToJSON(attrAny)
					nestedTD.Log("Exp(%T): %s", expAny, expJSON)
					nestedTD.Log("Got(%T): %s", attrAny, attrJSON)
					nestedTD.Log("Diff(exp/got): %s", Diff(expJSON, attrJSON))
					nestedTD.Fail()
				}
			*/

			// attrAny = fmt.Sprintf("%q", reflect.ValueOf(attrAny).Kind())
			// expAny = fmt.Sprintf("%q", reflect.ValueOf(expAny).Kind().String())

		default:
			panic(daType)
		}
	case TD_NE:
		switch daType {
		case "string":
			passed = (attrStr != expStr)
			expNice = "\"" + expStr + "\""
		case "timestamp":
			passed = (expTS != "" && (attrTS != expTS))
			expNice = "\"" + expStr + "\"" // expStr not expTS
		case "int":
			passed = (attrInt != expInt)
		case "float":
			passed = (attrFloat != expFloat)
		case "bool":
			passed = (attrBool != expBool)
			expNice = fmt.Sprintf("%v", expBool)
		case "any":
			passed = !reflect.DeepEqual(attrAny, expAny)
			attrNice = fmt.Sprintf("%q", reflect.ValueOf(attrAny).Kind())
			expNice = fmt.Sprintf("%q", reflect.ValueOf(expAny).Kind())
		default:
			panic(daType)
		}
	case TD_LT:
		switch daType {
		case "string":
			passed = (attrStr < expStr)
			expNice = "\"" + expStr + "\""
		case "timestamp":
			passed = (expTS != "" && (attrTS < expTS))
			expNice = "\"" + expStr + "\"" // expStr not expTS
		case "int":
			passed = (attrInt < expInt)
		case "float":
			passed = (attrFloat < expFloat)
		case "bool":
			passed = (!attrBool && expBool)
			expNice = fmt.Sprintf("%v", expBool)
		default:
			panic(daType)
		}
	case TD_LE:
		switch daType {
		case "string":
			passed = (attrStr <= expStr)
			expNice = "\"" + expStr + "\""
		case "timestamp":
			passed = (expTS != "" && (attrTS <= expTS))
			expNice = "\"" + expStr + "\"" // expStr not expTS
		case "int":
			passed = (attrInt <= expInt)
		case "float":
			passed = (attrFloat <= expFloat)
		case "bool":
			passed = (!attrBool && expBool) || (attrBool == expBool)
			expNice = fmt.Sprintf("%v", expBool)
		default:
			panic(daType)
		}
	case TD_GT:
		switch daType {
		case "string":
			passed = (attrStr > expStr)
			expNice = "\"" + expStr + "\""
		case "timestamp":
			passed = (expTS != "" && (attrTS > expTS))
			expNice = "\"" + expStr + "\"" // expStr not expTS
		case "int":
			passed = (attrInt > expInt)
		case "float":
			passed = (attrFloat > expFloat)
		case "bool":
			passed = (attrBool && !expBool)
			expNice = fmt.Sprintf("%v", expBool)
		default:
			panic(daType)
		}
	case TD_GE:
		switch daType {
		case "string":
			passed = (attrStr >= expStr)
			expNice = "\"" + expStr + "\""
		case "timestamp":
			passed = (expTS != "" && (attrTS >= expTS))
			expNice = "\"" + expStr + "\"" // expStr not expTS
		case "int":
			passed = (attrInt >= expInt)
		case "float":
			passed = (attrFloat >= expFloat)
		case "bool":
			passed = (attrBool && !expBool) || (attrBool == expBool)
			expNice = fmt.Sprintf("%v", expBool)
		default:
			panic(daType)
		}
	default:
		panic(op)
	}

	if !passed && daType == "any" {
		// Created nested TD to indent diff
		nestedTD = td.NewTD()

		// Special-case int so it looks nicer
		expInt, ok1 := expAny.(int)
		attrInt, ok2 := attrAny.(int)
		if ok1 && ok2 {
			nestedTD.Log("Exp(%T): %d", expAny, expInt)
			nestedTD.Log("Got(%T): %d", attrAny, attrInt)
		} else {
			expJSON := ToJSON(expAny)
			attrJSON := ToJSON(attrAny)
			nestedTD.Log("Exp(%T): %s", expAny, expJSON)
			nestedTD.Log("Got(%T): %s", attrAny, attrJSON)
			nestedTD.Log("Diff(exp/got): %s", Diff("Exp", expJSON, "Got", attrJSON))
		}

		nestedTD.Fail()
	}

	if text == "" {
		text = fmt.Sprintf("%q (%v) %s %s %v",
			attr, attrNice, must, op, expNice)
	}

	if nestedTD != nil {
		nestedTD.TestName = text
		return
	}

	if !passed {
		if must == TD_MUST {
			td.Fail(text)
			return
		} else if must == TD_SHOULD {
			td.Warn(text)
			return
		}
	}

	td.Pass(text)
}

// -------
func (td *TD) ObjReqMustRe(obj map[string]any, attr string, val any) {
	td.ObjCheck(obj, attr, TD_REQUIRED, TD_MUST, TD_RE, val)
}
func (td *TD) ObjReqMustEq(obj map[string]any, attr string, val any, args ...any) {
	args = append([]any{TD_REQUIRED, TD_MUST, TD_EQ, val}, args...)
	td.ObjCheck(obj, attr, args...)
}
func (td *TD) ObjReqMustNe(obj map[string]any, attr string, val any, args ...any) {
	args = append([]any{TD_REQUIRED, TD_MUST, TD_NE, val}, args...)
	td.ObjCheck(obj, attr, args...)
}
func (td *TD) ObjReqMustLt(obj map[string]any, attr string, val any) {
	td.ObjCheck(obj, attr, TD_REQUIRED, TD_MUST, TD_LT, val)
}
func (td *TD) ObjReqMustLe(obj map[string]any, attr string, val any) {
	td.ObjCheck(obj, attr, TD_REQUIRED, TD_MUST, TD_LE, val)
}
func (td *TD) ObjReqMustGt(obj map[string]any, attr string, val any) {
	td.ObjCheck(obj, attr, TD_REQUIRED, TD_MUST, TD_GT, val)
}
func (td *TD) ObjReqMustGe(obj map[string]any, attr string, val any) {
	td.ObjCheck(obj, attr, TD_REQUIRED, TD_MUST, TD_GE, val)
}

// -------
func (td *TD) ObjOptMustRe(obj map[string]any, attr string, val any) {
	td.ObjCheck(obj, attr, TD_OPTIONAL, TD_MUST, TD_RE, val)
}
func (td *TD) ObjOptMustEq(obj map[string]any, attr string, val any) {
	td.ObjCheck(obj, attr, TD_OPTIONAL, TD_MUST, TD_EQ, val)
}
func (td *TD) ObjOptMustNe(obj map[string]any, attr string, val any) {
	td.ObjCheck(obj, attr, TD_OPTIONAL, TD_MUST, TD_NE, val)
}
func (td *TD) ObjOptMustLt(obj map[string]any, attr string, val any) {
	td.ObjCheck(obj, attr, TD_OPTIONAL, TD_MUST, TD_LT, val)
}
func (td *TD) ObjOptMustLe(obj map[string]any, attr string, val any) {
	td.ObjCheck(obj, attr, TD_OPTIONAL, TD_MUST, TD_LE, val)
}
func (td *TD) ObjOptMustGt(obj map[string]any, attr string, val any) {
	td.ObjCheck(obj, attr, TD_OPTIONAL, TD_MUST, TD_GT, val)
}
func (td *TD) ObjOptMustGe(obj map[string]any, attr string, val any) {
	td.ObjCheck(obj, attr, TD_OPTIONAL, TD_MUST, TD_GE, val)
}

// -------
func (td *TD) ObjReqShouldRe(obj map[string]any, attr string, val any) {
	td.ObjCheck(obj, attr, TD_REQUIRED, TD_SHOULD, TD_RE, val)
}
func (td *TD) ObjReqShouldEq(obj map[string]any, attr string, val any) {
	td.ObjCheck(obj, attr, TD_REQUIRED, TD_SHOULD, TD_EQ, val)
}
func (td *TD) ObjReqShouldNe(obj map[string]any, attr string, val any) {
	td.ObjCheck(obj, attr, TD_REQUIRED, TD_SHOULD, TD_NE, val)
}
func (td *TD) ObjReqShouldLt(obj map[string]any, attr string, val any) {
	td.ObjCheck(obj, attr, TD_REQUIRED, TD_SHOULD, TD_LT, val)
}
func (td *TD) ObjReqShouldLe(obj map[string]any, attr string, val any) {
	td.ObjCheck(obj, attr, TD_REQUIRED, TD_SHOULD, TD_LE, val)
}
func (td *TD) ObjReqShouldGt(obj map[string]any, attr string, val any) {
	td.ObjCheck(obj, attr, TD_REQUIRED, TD_SHOULD, TD_GT, val)
}
func (td *TD) ObjReqShouldGe(obj map[string]any, attr string, val any) {
	td.ObjCheck(obj, attr, TD_REQUIRED, TD_SHOULD, TD_GE, val)
}

// -------
func (td *TD) ObjReqMayRe(obj map[string]any, attr string, val any) {
	td.ObjCheck(obj, attr, TD_REQUIRED, TD_MAY, TD_RE, val)
}
func (td *TD) ObjReqMayEq(obj map[string]any, attr string, val any) {
	td.ObjCheck(obj, attr, TD_REQUIRED, TD_MAY, TD_EQ, val)
}
func (td *TD) ObjReqMayNe(obj map[string]any, attr string, val any) {
	td.ObjCheck(obj, attr, TD_REQUIRED, TD_MAY, TD_NE, val)
}
func (td *TD) ObjReqMayLt(obj map[string]any, attr string, val any) {
	td.ObjCheck(obj, attr, TD_REQUIRED, TD_MAY, TD_LT, val)
}
func (td *TD) ObjReqMayLe(obj map[string]any, attr string, val any) {
	td.ObjCheck(obj, attr, TD_REQUIRED, TD_MAY, TD_LE, val)
}
func (td *TD) ObjReqMayGt(obj map[string]any, attr string, val any) {
	td.ObjCheck(obj, attr, TD_REQUIRED, TD_MAY, TD_GT, val)
}
func (td *TD) ObjReqMayGe(obj map[string]any, attr string, val any) {
	td.ObjCheck(obj, attr, TD_REQUIRED, TD_MAY, TD_GE, val)
}

// -------
func (td *TD) ObjOptMayRe(obj map[string]any, attr string, val any) {
	td.ObjCheck(obj, attr, TD_OPTIONAL, TD_MAY, TD_RE, val)
}
func (td *TD) ObjOptMayEq(obj map[string]any, attr string, val any) {
	td.ObjCheck(obj, attr, TD_OPTIONAL, TD_MAY, TD_EQ, val)
}
func (td *TD) ObjOptMayNe(obj map[string]any, attr string, val any) {
	td.ObjCheck(obj, attr, TD_OPTIONAL, TD_MAY, TD_NE, val)
}
func (td *TD) ObjOptMayLt(obj map[string]any, attr string, val any) {
	td.ObjCheck(obj, attr, TD_OPTIONAL, TD_MAY, TD_LT, val)
}
func (td *TD) ObjOptMayLe(obj map[string]any, attr string, val any) {
	td.ObjCheck(obj, attr, TD_OPTIONAL, TD_MAY, TD_LE, val)
}
func (td *TD) ObjOptMayGt(obj map[string]any, attr string, val any) {
	td.ObjCheck(obj, attr, TD_OPTIONAL, TD_MAY, TD_GT, val)
}
func (td *TD) ObjOptMayGe(obj map[string]any, attr string, val any) {
	td.ObjCheck(obj, attr, TD_OPTIONAL, TD_MAY, TD_GE, val)
}

// -------
func (td *TD) ObjMustExist(obj map[string]any, attr string, args ...any) {
	args = append([]any{TD_MUST, TD_EXIST}, args...)
	td.ObjCheck(obj, attr, args...)
}
func (td *TD) ObjMustNotExist(obj map[string]any, attr string, args ...any) {
	args = append([]any{TD_MUST, TD_NOT_EXIST}, args...)
	td.ObjCheck(obj, attr, args...)
}
func (td *TD) ObjShouldExist(obj map[string]any, attr string, args ...any) {
	args = append([]any{TD_SHOULD, TD_EXIST}, args...)
	td.ObjCheck(obj, attr, args...)
}
func (td *TD) ObjShouldNotExist(obj map[string]any, attr string, args ...any) {
	args = append([]any{TD_SHOULD, TD_NOT_EXIST}, args...)
	td.ObjCheck(obj, attr, args...)
}
func (td *TD) ObjMayExist(obj map[string]any, attr string, args ...any) {
	args = append([]any{TD_MAY, TD_EXIST}, args...)
	td.ObjCheck(obj, attr, args...)
}
func (td *TD) ObjMayNotExist(obj map[string]any, attr string, args ...any) {
	args = append([]any{TD_MAY, TD_NOT_EXIST}, args...)
	td.ObjCheck(obj, attr, args...)
}
