package tests

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	. "github.com/xregistry/server/common"
	"github.com/xregistry/server/registry"
)

func TestContentResource(t *testing.T) {
	reg := NewRegistry("TestContentResource")
	defer PassDeleteReg(t, reg)

	XHTTP(t, reg, "PUT", "/", `{
      "modelsource": {
        "groups": {
          "dirs": {
            "singular": "dir",
            "resources": {
              "files": {
                "singular": "file",
                "attributes": {
                  "str1": { "type": "string" },
                  "str2": { "type": "string" },
                  "int1": { "type": "integer" },
                  "int2": { "type": "integer" },
                  "int3": { "type": "integer" },
                  "bool1": { "type": "boolean" },
                  "bool2": { "type": "boolean" },
                  "dec1": { "type": "decimal" },
                  "dec2": { "type": "decimal" },
                  "dec3": { "type": "decimal" }
                }
              }
            }
          }
        }
      },
      "dirs": { "d1": { "files": { "f1": { "versions": { "v1": {
        "name": "file1",
        "labels": { "str1": "foo", "str2": "" },
        "str1": "foo",
        "str2": "",
        "int1": 6,
        "int2": -5,
        "int3": 0,
        "bool1": true,
        "bool2": false,
        "dec1": 123.456,
        "dec2": -456.876,
        "dec3": 0.0,
        "file": "Hello there"
      } } } } } }
    }`, 200, "*")

	// XEqual(t, "", Any2String(f1.Get("file")), "Hello there")

	CompareContentMeta(t, reg, &Test{
		Code:    200,
		URL:     "dirs/d1/files/f1",
		Body:    "Hello there",
		Headers: nil,
	})

	CompareContentMeta(t, reg, &Test{
		Code:    200,
		URL:     "dirs/d1/files/f1/versions/v1",
		Body:    "Hello there",
		Headers: nil,
	})

	XHTTP(t, reg, "PUT", "/dirs/d1/files/f1/versions/v2", "This is version 2",
		201, "This is version 2")

	CompareContentMeta(t, reg, &Test{
		Code:    200,
		URL:     "dirs/d1/files/f1",
		Body:    "This is version 2",
		Headers: nil,
	})

	CompareContentMeta(t, reg, &Test{
		Code:    200,
		URL:     "dirs/d1/files/f1/versions/v2",
		Body:    "This is version 2",
		Headers: nil,
	})

	XHTTP(t, reg, "PUT", "/dirs/d1/files/f1/versions/v3$details", `{
      "fileproxyurl": "http://example.com"
    }`, 201, "*")

	CompareContentMeta(t, reg, &Test{
		Code:    200,
		URL:     "dirs/d1/files/f1",
		Body:    "*Example Domain", // contains
		Headers: []string{"Content-Type: text/html"},
	})

	CompareContentMeta(t, reg, &Test{
		Code:    200,
		URL:     "dirs/d1/files/f1/versions/v3",
		Body:    "*Example Domain", // contains
		Headers: []string{"Content-Type: text/html"},
	})

	XHTTP(t, reg, "PUT", "/dirs/d1/files/f1/versions/v4$details", `{
      "fileurl": "http://example.com"
    }`, 201, "*")

	CompareContentMeta(t, reg, &Test{
		Code: 303,
		URL:  "dirs/d1/files/f1",
		Body: "",
		Headers: []string{
			"xRegistry-fileurl: http://example.com",
			"Location: http://example.com",
		},
	})

	CompareContentMeta(t, reg, &Test{
		Code: 303,
		URL:  "dirs/d1/files/f1/versions/v4",
		Body: "",
		Headers: []string{
			"xRegistry-fileurl: http://example.com",
			"Location: http://example.com",
		},
	})

	// v4 = fileURL
	XHTTP(t, reg, "PATCH", "dirs/d1/files/f1/versions/v4$details?inline=file",
		`{"contenttype":null, "description":"hi"}`, 200, `{
  "fileid": "f1",
  "versionid": "v4",
  "self": "http://localhost:8181/dirs/d1/files/f1/versions/v4$details",
  "xid": "/dirs/d1/files/f1/versions/v4",
  "epoch": 2,
  "isdefault": true,
  "description": "hi",
  "createdat": "2025-01-01T12:00:01Z",
  "modifiedat": "2025-01-01T12:00:02Z",
  "ancestorid": "v3",

  "fileurl": "http://example.com",
  "documenturl": "http://example.com"
}
`)

	XHTTP(t, reg, "GET", "dirs/d1/files/f1$details?doc&inline=file", ``, 200, `{
  "fileid": "f1",
  "self": "#",
  "xid": "/dirs/d1/files/f1",

  "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
  "versionscount": 4
}
`)

	// Set default to v2
	XHTTP(t, reg, "PATCH", "dirs/d1/files/f1/meta",
		`{"defaultversionid":"v2", "defaultversionsticky":true}`, 200, `{
  "fileid": "f1",
  "self": "http://localhost:8181/dirs/d1/files/f1/meta",
  "xid": "/dirs/d1/files/f1/meta",
  "epoch": 5,
  "createdat": "2025-01-01T12:00:01Z",
  "modifiedat": "2025-01-01T12:00:02Z",
  "readonly": false,

  "defaultversionid": "v2",
  "defaultversionurl": "http://localhost:8181/dirs/d1/files/f1/versions/v2$details",
  "defaultversionsticky": true
}
`)

	// v2 = file
	XHTTP(t, reg, "PATCH", "dirs/d1/files/f1$details?doc&inline=file",
		`{"contenttype":null, "description":"hi"}`, 200, `{
  "fileid": "f1",
  "self": "#",
  "xid": "/dirs/d1/files/f1",

  "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
  "versionscount": 4
}
`)

}

type Test struct {
	Code    int
	URL     string
	Body    string
	Headers []string
}

func CompareContentMeta(t *testing.T, reg *registry.Registry, test *Test) {
	t.Helper()
	XNoErr(t, reg.SaveAllAndCommit())

	u := test.URL

	t.Logf("Testing: URL: %s", test.URL)
	metaResp, err := http.Get("http://localhost:8181/" + u + "$details")
	XNoErr(t, err)
	if metaResp == nil {
		t.Fatalf("metaResp is nil")
	}
	metaBody, err := io.ReadAll(metaResp.Body)
	XNoErr(t, err)
	if metaResp.StatusCode/100 != 2 {
		t.Fatalf("Bad response: %s\n%s", metaResp.Status, metaBody)
	}
	metaProps := map[string]any{}
	err = json.Unmarshal(metaBody, &metaProps)
	if err != nil {
		t.Fatalf("Err: %s\n Body:\n%s", err, string(metaBody))
	}

	client := &http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		}}

	res, err := client.Get("http://localhost:8181/" + u)
	XNoErr(t, err)

	resBody, err := io.ReadAll(res.Body)
	XNoErr(t, err)

	XCheck(t, res.StatusCode == test.Code,
		"\nTest: %s\nBad http code: %d should be %d\n%s", u,
		res.StatusCode, test.Code, string(resBody))

	// Make sure any headers have the expected text someplace
	for _, header := range test.Headers {
		name, value, _ := strings.Cut(header, ":")
		name = strings.TrimSpace(name)
		value = strings.TrimSpace(value)
		h := res.Header.Get(name)
		XCheck(t, strings.Contains(h, value),
			"Test %s\nHeader %q(%s) should be %q",
			u, name, h, value)
	}

	if test.Body == "" || test.Body[0] != '*' {
		XEqual(t, "body", string(resBody), test.Body)
	} else {
		if !strings.Contains(string(resBody), test.Body[1:]) {
			t.Fatalf("Unexpected body for %q\nGot:\n%s\nExpected:\n%s",
				u, string(resBody), test.Body[1:])
		}
	}

	headerLabels := map[string]string{}
	metaSelf := fmt.Sprintf("%v", metaProps["self"])

	for name, value := range res.Header {
		name = strings.ToLower(name)
		// t.Logf("Header: %s", name)

		// Special!  TODO make this less special
		if strings.ToLower(name) == "content-type" {
			// Only check if metaProps has it
			if metaProps["contenttype"] == nil {
				continue
			}
			name = "xregistry-contenttype"
		}

		if !strings.HasPrefix(name, "xregistry-") {
			continue
		}
		name = name[len("xregistry-"):]

		if strings.HasPrefix(name, "labels.") {
			headerLabels[name[7:]] = value[0]
			continue
		}

		// Transaction id of the request, not an attribute of the entity
		if name == "txid" {
			continue
		}

		// Only appears as a header, it points to the $details view itself
		if name == "detailsurl" {
			XEqual(t, "detailsurl", value[0], metaSelf)
			continue
		}

		// t.Logf("metaProps:\n%s\n", ToJSON(metaProps))

		foundIt := false
		for propName, propValue := range metaProps {
			if strings.ToLower(propName) != name {
				continue
			}

			delete(metaProps, propName)
			foundIt = true

			// TODO will need to sort the maps before diff'ing
			str := ""
			str = fmt.Sprintf("%v", propValue)
			if name == "self" || name == "defaultversionurl" {
				XEqual(t, propName, value[0]+"$details", str)
				break
			}

			XEqual(t, propName+"(exp:header, got:$details)", value[0], str)
			break
		}
		if !foundIt {
			t.Fatalf("Missing %q in $details version(%s)", name, u)
		}
	}

	var metaLabels map[string]interface{}
	if tmp := metaProps["labels"]; tmp != nil {
		metaLabels = tmp.(map[string]interface{})
	}

	for k, v := range headerLabels {
		metaVal, ok := metaLabels[k]
		if !ok {
			t.Fatalf("metaLabel %v is missing: %s", k, u)
			continue
		}

		metaStr := fmt.Sprintf("%v", metaVal)
		if v != metaStr {
			t.Fatalf("metaLabel %v value mismatch(%q vs %q): %s",
				k, v, metaStr, u)
		}
		delete(metaLabels, k)
	}
	if len(metaLabels) != 0 {
		t.Fatalf("Extra metaLabels: %v for url: %q", metaLabels, u)
	}

	for propName, _ := range metaProps {
		if propName == "labels" {
			continue
		}
		t.Fatalf("Extra prop %q in $details, not in header: %s", propName, u)
	}
}
