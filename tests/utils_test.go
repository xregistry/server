package tests

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	gourl "net/url"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	log "github.com/duglin/dlog"
	. "github.com/xregistry/server/common"
	"github.com/xregistry/server/registry"
	_ "github.com/xregistry/server/registry/formats"
	xrhttp "github.com/xregistry/server/registry/http"
	"github.com/xregistry/server/registry/memory"
	"github.com/xregistry/server/registry/mysql"
)

const TestDBName = "registry"
const TestRegName = "testreg"
const specVersionPlaceholder = "$SPECVERSION"
const outputSpacePlaceholder = "$SPACE"

var XRServerConfig *Config
var MainServer *xrhttp.Server
var FileServer = testFileServer()

var outputSubstitutions = [][2]string{
	{specVersionPlaceholder, SPECVERSION},
	{outputSpacePlaceholder, " "},
}

const MODEL_DIRS = `{
  "groups": {
    "dirs": {
      "singular": "dir",
      "resources": {
        "files": {
          "singular": "file"
        }
      }
    }
  }
}`

const MODEL_DIRS_NODOC = `{
  "groups": {
    "dirs": {
      "singular": "dir",
      "resources": {
        "files": {
          "singular": "file",
          "hasdocument": false
        }
      }
    }
  }
}`

func SkipIfNotMySQL(t *testing.T) {
	t.Helper()
	if registry.BackendName(XRServerConfig) != "mysql" {
		t.Skip("mysql-specific test, backend is: " +
			registry.BackendName(XRServerConfig))
	}
}

func TestMain(m *testing.M) {
	// Point HOME at an empty dir so that a developer's own $HOME/.xrserver
	// config file doesn't affect the xrserver processes the tests start
	tmpHome, err := os.MkdirTemp("", "xrtests-home")
	if err != nil {
		panic(err)
	}
	os.Setenv("HOME", tmpHome)

	if tmp := os.Getenv("XR_VERBOSE"); tmp != "" {
		log.AddVerbose(tmp)
	}

	XRServerConfig = registry.NewXRServerConfig("")
	registry.SetXRServerConfigFromEnvVars(XRServerConfig)

	// call flag.Parse() here if TestMain uses flags
	if registry.BackendSupportsDBs(XRServerConfig) {
		registry.DBDelete(XRServerConfig, TestRegName)
		registry.DBCreate(XRServerConfig, TestRegName)
		registry.SetBackendOpt(XRServerConfig, "dbname", TestRegName)
	} else {
		memory.Reset()
	}

	// DBName := "registry"
	// if !registry.DBExists(XRServerConfig,DBName) {
	// registry.DBCreate(XRServerConfig,DBName)
	// }
	// XRServerConfig.Set("db.name", DBName)

	if IsPortInUse(8181) {
		panic("Port 8181 is already in use - kill it")
	}

	XRServerConfig.Set("rootapp", "xreg")
	XRServerConfig.Set("http.addr", "")
	XRServerConfig.Set("http.port", 8181)
	MainServer = xrhttp.NewServer(XRServerConfig).Start()

	// Start testing fileserver
	if IsPortInUse(8282) {
		panic("Port 8282 is already in use - kill it")
	}

	fsServer := &http.Server{
		Addr:    ":8282",
		Handler: FileServer,
	}
	go fsServer.ListenAndServe()

	// Run the tests
	rc := m.Run()

	// Shutdown HTTP servers
	MainServer.Close()
	fsServer.Close()

	if rc == 0 {
		// registry.DeleteDB(TestRegName)
	}

	if dump := mysql.DumpTimings(); dump != "" {
		now := time.Now()
		os.WriteFile(fmt.Sprintf("timings-%s.txt", now.Format("15-04-05")),
			[]byte(mysql.DumpTimings()), 0666)
	}
	os.RemoveAll(tmpHome)
	os.Exit(rc)
}

type TestFileServer struct {
	fileServer http.Handler
	mu         sync.RWMutex
	outputs    map[string]testServerOutput
}

type testServerOutput struct {
	code int
	body string
}

func testFileServer() *TestFileServer {
	return &TestFileServer{
		fileServer: http.FileServer(http.Dir("files")),
		outputs:    map[string]testServerOutput{},
	}
}

func (s *TestFileServer) SetOutput(t *testing.T, path string, code int,
	body string) {

	t.Helper()
	if !strings.HasPrefix(path, "/") {
		t.Fatalf("Test server path must start with '/': %q", path)
	}

	s.mu.Lock()
	previous, exists := s.outputs[path]
	s.outputs[path] = testServerOutput{code: code, body: body}
	s.mu.Unlock()

	t.Cleanup(func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if exists {
			s.outputs[path] = previous
		} else {
			delete(s.outputs, path)
		}
	})
}

func (s *TestFileServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	req := r
	if r.Method == http.MethodHead {
		req = r.Clone(r.Context())
		req.Method = http.MethodGet
	}

	s.mu.RLock()
	output, ok := s.outputs[r.URL.RequestURI()]
	s.mu.RUnlock()

	recorder := httptest.NewRecorder()
	if ok && req.Method == http.MethodGet {
		recorder.Header().Set("Content-Type", "application/json")
		recorder.WriteHeader(output.code)
		_, _ = io.WriteString(recorder, output.body)
	} else {
		s.fileServer.ServeHTTP(recorder, req)
	}

	res := recorder.Result()
	defer res.Body.Close()
	for name, values := range res.Header {
		w.Header()[name] = values
	}

	data, err := io.ReadAll(res.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	content := substituteOutput(string(data))
	w.Header().Set("Content-Length", strconv.Itoa(len(content)))
	w.WriteHeader(res.StatusCode)
	if r.Method != http.MethodHead {
		_, _ = io.WriteString(w, content)
	}
}

// The funcs that use registry.* types can't be in "common/test.go" because
// it causes a circular dependency issue. But I wanted to share the other
// testing utils outside of the "testing" dir, so that's why they're split
// across the 2 dirs this way. Kind of weird I know, but I'll clean it later

func NewRegistry(name string) *registry.Registry {
	reg, _ := registry.FindRegistryByUID(nil, XRServerConfig, name, FOR_WRITE)
	if reg != nil {
		reg.Delete()
		reg.SaveAllAndCommit()
	}

	reg, xErr := registry.NewRegistry(nil, XRServerConfig, name)
	if xErr != nil {
		fmt.Fprintf(os.Stderr, "Error creating registry %q: %s\n", name, xErr)
		ShowStack()
		os.Exit(1)
	}

	MainServer.XRSConfig.Set("DefaultRegistrySID", reg.SID)

	reg.SaveAllAndCommit()

	/*
		// Now find it again and start a new Tx
		reg, xErr = registry.FindRegistryByUID(nil, XRServerConfig, name, FOR_WRITE)
		if xErr != nil {
			panic(xErr.String())
		}
		if reg == nil {
			panic("nil")
		}
	*/

	return reg
}

func PassDeleteReg(t *testing.T, reg *registry.Registry) {
	tx := reg.GetTx()

	if !t.Failed() {
		// Drain any still-pending deferred Resource/Group validation
		// (see Tx.AddResourceToValidate()) before checking whether the
		// Tx/cache is "dirty" below - tests that create Resources via
		// the raw Go API (rather than an HTTP request, which always
		// drains this via info.tx.Validate()) can otherwise leave a
		// Resource/Meta legitimately pending (by design) at this
		// point, which isn't actually a bug.
		if tx != nil && tx.IsOpen() {
			if xErr := reg.Validate(); xErr != nil {
				panic(xErr.String())
			}
		}

		if tx != nil && tx.IsOpen() {
			if reg.Model.GetChanged() || tx.IsCacheDirty() {
				log.Printf("Tx still open")
				if reg.Model.GetChanged() {
					log.Printf("AND model is changed")
				}
				if tx.IsCacheDirty() {
					log.Printf("AND cache is dirty")
					tx.DumpCache()
				}
				registry.DumpTXs()
				ShowStack()
				os.Exit(1)
			}
		}

		if reg.Model.GetChanged() {
			// This is a show stopped
			panic("Unsaved model outside of a tx")
		}

		if tx := reg.GetTx(); tx.IsCacheDirty() {
			tx.DumpCache()
			panic("Cache is dirty outside of a tx")
		}

		xErr := reg.SaveAllAndCommit() // should this be Rollback() ?
		if xErr != nil {
			panic(xErr.String())
		}

		if os.Getenv("NO_DELETE_REGISTRY") == "" {
			// We do this to make sure that we can support more than
			// one registry in the DB at a time
			if xErr := reg.Delete(); xErr != nil {
				registry.DumpTXs()
				panic(xErr.String())
			}
		}
		MainServer.XRSConfig.Set("DefaultRegistrySID", nil)
	}

	/*
		xErr := reg.SaveAllAndCommit() // should this be Rollback() ?
		if xErr != nil {
			panic("SaveAllAndCommit: " + xErr.String())
		}
	*/

	// Close the Tx since we're done with all our work
	if tx != nil {
		tx.Commit()
	}
}

func XCheckGet(t *testing.T, reg *registry.Registry, url string, expected string) {
	t.Helper()
	XNoErr(t, reg.SaveModel(true))
	XNoErr(t, reg.SaveAllAndCommit())

	if len(url) > 0 {
		url = strings.TrimLeft(url, "/")
	}

	res, err := http.Get("http://localhost:8181/" + url)
	XNoErr(t, err)

	body, err := io.ReadAll(res.Body)
	buf := bytes.NewBuffer(body)
	daURL, _ := gourl.Parse(url)

	if daURL.Query().Has("oneline") {
		buf = bytes.NewBuffer(OneLine(buf.Bytes()))
		expected = string(OneLine([]byte(expected)))
	}

	XEqual(t, "URL: "+url+"\n", buf.String(), expected)
}

type HTTPTest struct {
	Name       string
	URL        string
	Method     string
	ReqHeaders []string // name:value
	ReqBody    string

	Code        int
	HeaderMasks []string
	ResHeaders  []string // name:value
	BodyMasks   []string // "PROPNAME" or "SEARCH||REPLACE"
	ResBody     string
}

func XHTTP(t *testing.T, reg *registry.Registry, verb, url, reqBody string, code int, resBody string, flags ...string) *HTTPResult {
	t.Helper()
	return XCheckHTTP(t, reg, &HTTPTest{
		URL:        url,
		Method:     verb,
		ReqBody:    reqBody,
		Code:       code,
		ResBody:    resBody,
		ResHeaders: []string{"*"},
	}, flags...)
}

type HTTPResult struct {
	http.Response
	body string
}

func (res *HTTPResult) ToMap() map[string]any {
	tmp := map[string]any(nil)

	json.Unmarshal([]byte(res.body), &tmp)
	return tmp
}

func XDoHTTP(t *testing.T, reg *registry.Registry, method string, path string,
	bodyStr string) *HTTPResult {

	XNoErr(t, reg.SaveModel(true))
	XNoErr(t, reg.SaveAllAndCommit())

	client := &http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		}}

	body := io.Reader(nil)
	if bodyStr != "" {
		body = bytes.NewReader([]byte(bodyStr))
	}

	path = strings.TrimLeft(path, "/")

	req, err := http.NewRequest(method, "http://localhost:8181/"+path, body)
	XNoErr(t, err)

	doRes, err := client.Do(req)
	XNoErr(t, err)

	result := &HTTPResult{
		Response: *doRes,
	}

	if doRes != nil {
		tmp, _ := io.ReadAll(doRes.Body)
		result.body = string(tmp)
	}
	return result
}

func XCheckHTTP(t *testing.T, reg *registry.Registry, test *HTTPTest, flags ...string) *HTTPResult {
	t.Helper()
	XNoErr(t, reg.SaveModel(true))
	XNoErr(t, reg.SaveAllAndCommit())

	// t.Logf("Test: %s", test.Name)
	// t.Logf(">> %s %s  (%s)", test.Method, test.URL, registry.GetStack()[1])

	if test.Name != "" {
		test.Name += ": "
	}

	client := &http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		}}
	body := io.Reader(nil)
	if test.ReqBody != "" {
		body = bytes.NewReader([]byte(test.ReqBody))
	}

	if len(test.URL) > 0 {
		test.URL = strings.TrimLeft(test.URL, "/")
	}

	daURL := test.URL
	if !strings.HasPrefix(daURL, "http") {
		daURL = "http://localhost:8181/" + daURL
	}

	req, err := http.NewRequest(test.Method, daURL, body)
	XNoErr(t, err)

	// Add all request headers to the outbound message
	for _, header := range test.ReqHeaders {
		name, value, _ := strings.Cut(header, ":")
		name = strings.TrimSpace(name)
		value = strings.TrimSpace(value)
		req.Header.Add(name, value)
	}

	resBody := []byte{}
	res, err := client.Do(req)
	if res != nil {
		resBody, _ = io.ReadAll(res.Body)
	}

	httpResult := &HTTPResult{
		Response: *res,
		body:     string(resBody),
	}

	XNoErr(t, err)
	if test.Code < 10 {
		XCheck(t, int(res.StatusCode/100) == test.Code,
			"Expected status %dxx, got %d\n%s",
			test.Code, res.StatusCode, string(resBody))
	} else {
		XCheck(t, res.StatusCode == test.Code,
			"Expected status %d, got %d\n%s",
			test.Code, res.StatusCode, string(resBody))
	}

	// t.Logf("%v\n%s", res.Header, string(resBody))
	testHeaders := map[string]string{}

	// This stuff is for masking timestamps. Need to make sure that we
	// process the expected and result timestamps in the same order, so
	// use 2 different "seenTS" maps
	testSeenTS := map[string]string{}
	resSeenTS := map[string]string{}
	replaceFunc := func(input string, seenTS map[string]string) string {
		if val, ok := seenTS[input]; ok {
			return val
		}
		val := fmt.Sprintf("YYYY-MM-DDTHH:MM:%02dZ", len(seenTS)+1)
		seenTS[input] = val
		return val
	}
	testReplaceFunc := func(input string) string {
		return replaceFunc(input, testSeenTS)
	}
	resReplaceFunc := func(input string) string {
		return replaceFunc(input, resSeenTS)
	}
	TSre := SavedREs[REG_RFC3339]

	// Parse expected headers - split and lowercase the name
	for _, v := range test.ResHeaders {
		name, value, _ := strings.Cut(v, ":")
		name = strings.ToLower(name)
		testHeaders[name] = strings.TrimSpace(value)
	}

	// Extract the response headers - lowercase the name.
	// Save the complete list for error reporting (gotHeaders)
	resHeaders := map[string]string{}
	gotHeaders := ""

	for _, key := range SortedKeys(res.Header) {
		name := key
		vals := res.Header[key]
		value := ""
		if len(vals) > 0 {
			value = vals[0]
		}

		name = strings.ToLower(name)
		resHeaders[name] = strings.TrimSpace(value)
		gotHeaders += fmt.Sprintf("\n%s: %s", name, value)
	}

	// Parse the headerMasks, if any so we can quickly use them later on
	headerMasks := []*regexp.Regexp{}
	headerReplace := []string{}
	for _, mask := range test.HeaderMasks {
		var re *regexp.Regexp
		search, replace, _ := strings.Cut(mask, "||")
		if re = SavedREs[search]; re == nil {
			re = regexp.MustCompile(search)
			SavedREs[search] = re
		}
		headerMasks = append(headerMasks, re)
		headerReplace = append(headerReplace, replace)
	}

	list := ToJSON(resHeaders)
	for name, value := range testHeaders {
		if name == "*" {
			continue
			// see comment in next section
		}

		// Make sure headers that start with '-' are NOT in the response
		if len(name) > 0 && name[0] == '-' {
			if _, ok := resHeaders[name[1:]]; ok {
				t.Errorf("%sHeader '%s: %s' should not be "+
					"present\n\nGot headers:%s",
					test.Name, name[1:], value, gotHeaders)
				t.FailNow()
			}
			continue
		}

		resValue, ok := resHeaders[name]
		if !ok {
			t.Errorf("%s\nMissing header: %s: %s\n\nGot headers:%s\n\nBody: %s",
				test.Name, name, value, gotHeaders, string(resBody))
			t.FailNow()
		}

		if name == "xregistry-txid" {
			if !regexp.MustCompile(`^[0-9a-f]{16}$`).MatchString(resValue) {
				t.Fatalf("%sBad %s header: %q", test.Name, HEADER_TXID, resValue)
			}
			if value == "xxx" {
				resValue = "xxx"
			}
		}

		if name == "xregistry-shortself" {
			value = "xxx"
			resValue = "xxx"
		}

		// Mask timestamps
		if strings.HasSuffix(name, "at") {
			value = TSre.ReplaceAllStringFunc(value, testReplaceFunc)
			resValue = TSre.ReplaceAllStringFunc(resValue, resReplaceFunc)
		}

		value = SavedREs[REG_SHORTSELF].ReplaceAllString(value, `"shortself": "xxx"`)
		resValue = SavedREs[REG_SHORTSELF].ReplaceAllString(resValue, `"shortself": "xxx"`)

		first := true // only mask the expected value once
		for i, re := range headerMasks {
			if first {
				value = re.ReplaceAllString(value, headerReplace[i])
				first = false
			}
			resValue = re.ReplaceAllString(resValue, headerReplace[i])
		}

		// t.Logf("Body: %s", string(resBody))
		XEqual(t, "Headers:\n"+list+"\n\nBad Header:"+name+"\n",
			resValue, value, flags...)
		// Delete the response header so we'll know if there are any
		// unexpected xregistry- headers left around
		delete(resHeaders, name)
	}

	// Make sure we don't have any extra xReg headers.
	// testHeaders with just "*":"" means skip all header checks.
	l := len(testHeaders)
	if _, ok := testHeaders["*"]; l > 0 && (!ok || l > 1) {
		for name, _ := range resHeaders {
			if !strings.HasPrefix(name, "xregistry-") {
				continue
			}
			t.Fatalf("%s\nExtra header(%s)\nGot:%s", test.Name, name, gotHeaders)
		}
	}

	// Only check body if not "*"
	if strings.HasPrefix(test.ResBody, "^") {
		re := regexp.MustCompile(test.ResBody[1:])
		if !re.Match(resBody) {
			t.Fatalf("Test: %s\nRegexp Expected:\n%s\nGot:\n%s",
				test.Name, test.ResBody, string(resBody))
			t.FailNow()
		}
	} else if test.ResBody != "*" {
		testBody := test.ResBody

		for _, mask := range test.BodyMasks {
			var re *regexp.Regexp
			search, replace, found := strings.Cut(mask, "||")
			if !found {
				// Must be just a property name
				search = fmt.Sprintf(`("%s": ")(.*)(")`, search)
				replace = `${1}xxx${3}`
			}

			if re = SavedREs[search]; re == nil {
				re = regexp.MustCompile(search)
				SavedREs[search] = re
			}

			resBody = re.ReplaceAll(resBody, []byte(replace))
			testBody = re.ReplaceAllString(testBody, replace)
		}

		XEqual(t, "Test: "+test.Name+"\nBody:\n",
			string(resBody), testBody, flags...)
		if t.Failed() {
			t.FailNow()
		}
	}

	return httpResult
}

func XCLIServer(serverURL string) {
	os.Setenv("XR_SERVER", serverURL)
}

func expectedOutput(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return substituteOutput(string(data))
}

func substituteOutput(output string) string {
	for _, sub := range outputSubstitutions {
		output = strings.ReplaceAll(output, sub[0], sub[1])
	}
	return output
}

func TestFileServerSpecVersion(t *testing.T) {
	raw, err := os.ReadFile("files/conform/index.html")
	XNoErr(t, err)
	XEqual(t, "", strings.Count(string(raw), specVersionPlaceholder), 1)

	req := httptest.NewRequest(http.MethodGet,
		"http://localhost:8282/conform/", nil)
	res := httptest.NewRecorder()
	testFileServer().ServeHTTP(res, req)
	XEqual(t, "", res.Code, http.StatusOK)

	data := res.Body.Bytes()
	XEqual(t, "", strings.Count(string(data), specVersionPlaceholder), 0)
	XEqual(t, "", res.Header().Get("Content-Length"),
		strconv.Itoa(len(data)))

	root := map[string]any{}
	XNoErr(t, json.Unmarshal(data, &root))
	XEqual(t, "", root["specversion"], SPECVERSION)

	const literalPath = "files/EMPTY-URL"
	literal, err := os.ReadFile(literalPath)
	XNoErr(t, err)

	req = httptest.NewRequest(http.MethodGet,
		"http://localhost:8282/EMPTY-URL", nil)
	res = httptest.NewRecorder()
	testFileServer().ServeHTTP(res, req)
	XEqual(t, "", res.Code, http.StatusOK)
	XEqual(t, "", res.Body.String(), string(literal))
}

func TestExpectedOutputSpecVersion(t *testing.T) {
	const path = "files/conform-output/smoke-multigroup.json"

	raw, err := os.ReadFile(path)
	XNoErr(t, err)
	XEqual(t, "", strings.Count(string(raw), specVersionPlaceholder), 2)

	output := expectedOutput(t, path)
	XEqual(t, "", strings.Count(output, specVersionPlaceholder), 0)
	XEqual(t, "",
		strings.Count(output, `\"specversion\" (`+SPECVERSION+`)`), 2)

	const literalPath = "files/conform-output/dependency-failure.json"
	literal, err := os.ReadFile(literalPath)
	XNoErr(t, err)
	XEqual(t, "", expectedOutput(t, literalPath), string(literal))
	XEqual(t, "", substituteOutput("$SPECVERSION:$SPACE$SPACE"),
		SPECVERSION+":  ")
}

func TestFileServerRegisteredOutputs(t *testing.T) {
	server := testFileServer()
	const path = "/TestFileServerRegisteredOutputs/widgets" +
		"?filter=widgetid=NULL&sort=name&inline"
	const output = `{"specversion":"$SPECVERSION","space":"$SPACE"}`
	server.SetOutput(t, path, http.StatusBadRequest, output)

	req := httptest.NewRequest(http.MethodGet, path, nil)
	res := httptest.NewRecorder()
	server.ServeHTTP(res, req)
	XEqual(t, "", res.Code, http.StatusBadRequest)
	XEqual(t, "", res.Body.String(),
		`{"specversion":"`+SPECVERSION+`","space":" "}`)
	XEqual(t, "", res.Header().Get("Content-Length"),
		strconv.Itoa(len(res.Body.Bytes())))

	req = httptest.NewRequest(http.MethodHead, path, nil)
	res = httptest.NewRecorder()
	server.ServeHTTP(res, req)
	XEqual(t, "", res.Code, http.StatusBadRequest)
	XEqual(t, "", res.Body.String(), "")
	XEqual(t, "", res.Header().Get("Content-Length"),
		strconv.Itoa(len(substituteOutput(output))))

	req = httptest.NewRequest(http.MethodGet,
		strings.ReplaceAll(path, "NULL", "null"), nil)
	res = httptest.NewRecorder()
	server.ServeHTTP(res, req)
	XEqual(t, "", res.Code, http.StatusNotFound)

	const cleanupPath = "/TestFileServerRegisteredOutputs/cleanup"
	t.Run("cleanup", func(t *testing.T) {
		server.SetOutput(t, cleanupPath, http.StatusOK, "{}")
		req := httptest.NewRequest(http.MethodGet, cleanupPath, nil)
		res := httptest.NewRecorder()
		server.ServeHTTP(res, req)
		XEqual(t, "", res.Code, http.StatusOK)
	})

	req = httptest.NewRequest(http.MethodGet, cleanupPath, nil)
	res = httptest.NewRecorder()
	server.ServeHTTP(res, req)
	XEqual(t, "", res.Code, http.StatusNotFound)
}

type CLIResult struct {
	T      *testing.T
	Code   int
	Stdout string
	Stderr string
}

// use code of -1 for any non-zero exit code
var txidRE = regexp.MustCompile(`(?i)(xregistry-txid: ?)[0-9a-f]{16}`)

func XCLI(t *testing.T, line string, in, Eout, Eerr string, code int, flags ...string) *CLIResult {
	t.Helper()

	if fn := os.Getenv("XR_HTTP_LOG"); fn != "" {
		os.Remove(fn)
	}

	args := SplitCommandLine(line)
	stdout := bytes.Buffer{}
	stderr := bytes.Buffer{}

	cmd := exec.Command("../xr", args...)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if in != "" {
		cmd.Stdin = bytes.NewBuffer([]byte(in))
	}

	err := cmd.Run()

	cliRes := &CLIResult{
		T:      t,
		Code:   0,
		Stdout: stdout.String(),
		Stderr: stderr.String(),
	}

	if !IsNil(err) {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			cliRes.Code = exitErr.ExitCode()
		}
	}

	if code == -1 {
		if cliRes.Code == 0 {
			t.Fatalf("Should have failed, but worked:\nStdout: %s\nStderr: %s",
				stdout.String(), stderr.String())
		}
	} else if code == 0 {
		if cliRes.Code != 0 {
			t.Fatalf("Should have worked, but failed(%d): %s\n"+
				"Stdout: %s\nStderr: %s",
				cliRes.Code, err, stdout.String(), stderr.String())
		}
	} else {
		if cliRes.Code == 0 {
			t.Fatalf("Should have failed, but worked:\nStdout: %s\nStderr: %s",
				stdout.String(), stderr.String())
		} else if cliRes.Code != code {
			t.Fatalf("Should have failed with code %d, but got %d: %s\n"+
				"Stdout: %s\nStderr: %s",
				code, cliRes.Code, err, stdout.String(), stderr.String())
		}
	}

	// The txid is random, so mask its value (like we do for timestamps)
	gotStdout := txidRE.ReplaceAllString(cliRes.Stdout, "${1}xxx")
	gotStderr := txidRE.ReplaceAllString(cliRes.Stderr, "${1}xxx")

	XEqual(t, "Stdout:", gotStdout, Eout, flags...)
	XEqual(t, "Stderr:", gotStderr, Eerr, flags...)

	return cliRes
}

func (c *CLIResult) ExpectCount(fn string, needle string, exp int) *CLIResult {
	c.T.Helper()

	buf := ""

	if fn == "out" {
		buf = c.Stdout
	} else if fn == "err" {
		buf = c.Stderr
	} else {
		b, err := os.ReadFile(fn)
		// treat a missing file as empty, else panic
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			panic(err)
		}
		buf = string(b)
	}

	count := 0

	if needle[0] == '^' {
		needle = needle[1:]
		re := regexp.MustCompile(needle)
		count = len(re.FindAllString(buf, -1))
	} else {
		count = strings.Count(buf, needle)
	}

	if count == exp {
		return c
	}

	c.T.Logf("Output(%s):\n%s\n", fn, buf)
	c.T.Logf("Expected %q to appear %d time(s), but saw it %d time(s)",
		needle, exp, count)
	c.T.FailNow()
	return c
}

func XServer(t *testing.T, line string, in, Eout, Eerr string, code int) {
	t.Helper()

	args := strings.Split(strings.TrimSpace(line), " ")
	stdout := bytes.Buffer{}
	stderr := bytes.Buffer{}

	cmd := exec.Command("../xrserver", args...)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if in != "" {
		cmd.Stdin = bytes.NewBuffer([]byte(in))
	}

	err := cmd.Run()

	if !IsNil(err) && code == 0 {
		t.Fatalf("Should have worked: %s\nStdout: %s\nStderr: %s",
			err, stdout.String(), stderr.String())
	} else if IsNil(err) && code == 1 {
		t.Fatalf("Should have failed:\nStdout: %s\nStderr: %s",
			stdout.String(), stderr.String())
	}

	if Eerr != "*" {
		XEqual(t, "Stderr:", stderr.String(), Eerr, MASK_SERVER)
	}
	if Eout != "*" {
		XEqual(t, "Stdout:", stdout.String(), Eout, MASK_SERVER)
	}
}

func WaitForURL(url string) error {
	for i := 0; ; i++ {
		res, xErr := HttpDo(&HttpRequest{
			Verb: "GET",
			URL:  url,
		})
		if res.Code == 200 {
			return nil
		}
		if !IsNil(xErr) &&
			!strings.Contains(xErr.String(), "connection refused") {
			return fmt.Errorf("%s", xErr.GetTitle())
		}

		time.Sleep(5 * time.Millisecond)
		if i == 2000 {
			return fmt.Errorf("Timed-out trying to access: %s\n"+
				"Err: %s", url, string(res.Body))
		}
	}
}

func LoadFullRegistry(t *testing.T, reg *registry.Registry) {
	importJSON := `{
  "capabilities": {
    "shortself": true
  },
  "modelsource": {
    "description": "Full registry",
    "documentation": "http://example.com",
    "labels": { "reglabel1": "val1", "regllabel2": "val2" },
    "attributes": {
      "strext": {
        "type": "string",
        "description": "string ext",
        "ifvalues": {
          "more": {
            "siblingattributes": {
              "strextmore": {
                "type": "string"
              }
            }
          }
        }
      },
      "intext": {
        "name": "intext",
        "type": "integer",
        "enum": [ 1,2,3 ],
        "strict": true,
        "required": true,
        "default": 2
      },
      "roext": {
        "type": "boolean",
        "readonly": true,
        "required": true,
        "default": true
      },
      "*": {
        "type": "string"
      }
    },
    "groups": {
      "dirs": {
        "singular": "dir",
        "description": "directories",
        "documentation": "http://example.com/dirs",
        "icon": "http://soaphub.org/svggen/folder/%20",
        "labels": { "groupdirlabel": "hi" },
        "modelversion": "v1.0",
        "modelcompatiblewith": "http://example.com/model",
        "attributes": {
          "dirext": {
            "type": "string"
          },
          "*": {
            "type": "string"
          }
        },
        "constraints": {
          "files.name": {
            "default": "myName"
          }
        },
  
        "resources": {
          "files": {
            "singular": "file",
            "description": "a file",
            "documentation": "http://example.com/docs/files",
            "icon": "http://soaphub.org/svggen/files/%20",
            "labels": { "filelabel1": "val" },
            "modelversion": "v2.0",
            "modelcompatiblewith": "http://example.com/resources/files",
            "maxversions": 5,
            "setversionid": false,
            "hasdocument": true,
            "versionmode": "createdat",
            "singleversionroot": true,
            "validateformat": true,
            "validatecompatibility": true,
            "strictvalidation": false,
            "typemap": {
              "text/*": "string"
            },
            "attributes": {
              "matcher": {
                "type": "integer",
                "matchversions": true
              },
              "*": {
                "type": "string"
              }
            },
            "metaattributes": {
              "*": {
                "type": "string"
              }
            }
          }
        }
      }
    }
  },
  "name": "regname",
  "description": "regdesc",
  "documentation": "urn://regdocs",
  "icon": "urn://regicon",
  "labels": { "reglabel": "foo" },
  "regext": "hello",
  "dirs": {
    "d1": {
      "name": "myName",
      "description": "ddesc",
      "documentation": "urn://ddocs",
      "icon": "urn://dicon",
      "labels": { "dirlabel": "dfoo" },
      "dirext": "dirhello",
      "deprecated": {},
      "constraints": {
        "files.name" : {
          "equals": "name"
        }
      },
      "files": {
        "f1": {
          "description": "fdesc",
          "documentation": "urn://fdocs",
          "icon": "urn://ficon",
          "labels": { "filelabel": "ffoo" },
          "fileext": "filehello",
          "meta": {
            "labels": { "metalabel": "mfoo" },
            "deprecated": {},
            "compatibility": "backward",
            "metaext": "metahello"
          },
          "format": "unknown",
          "file": "Hello world\n"
        }
      }
    }
  }
}
`

	XHTTP(t, reg, "PATCH", "/", importJSON, 200, "*")
}
