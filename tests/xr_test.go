package tests

// ├ │ └

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	. "github.com/xregistry/server/common"
	xrhttp "github.com/xregistry/server/registry/http"
)

var RepoBase = "https://raw.githubusercontent.com/xregistry/spec/main"
var conformRunIDRE = regexp.MustCompile(`xr-conform-[0-9a-f-]+`)

func TestXRBasic(t *testing.T) {
	reg := NewRegistry("TestXRBasic")
	defer PassDeleteReg(t, reg)

	os.Setenv("XR_SERVER", "")
	XCLI(t, "get", "", "", "*", 1)

	os.Setenv("XR_SERVER", "http://example.com")
	XCLI(t, "get", "", "", "*", 1)

	cmd := exec.Command("../xr")
	out, err := cmd.CombinedOutput()
	XNoErr(t, err)
	lines, _, _ := strings.Cut(string(out), ":")

	// Just look for the first 3 lines of 'xr' to look right
	XEqual(t, "", lines, "xRegistry CLI\n\nUsage")

	// Make sure we can validate the various spec owned model files
	files := []string{
		"sample-model.json",
		"endpoint/model.json",
		"message/model.json",
		"schema/model.json",
	}
	paths := os.Getenv("XR_MODEL_PATH") + ":files:" + RepoBase
	os.Setenv("XR_MODEL_PATH", paths)

	for _, file := range files {
		fn := file
		if !strings.HasPrefix(fn, "http") {
			fn, _ = FindModelFile(file)
		}
		if fn == "" {
			t.Errorf("Can't find %q in %q", file, paths)
			t.FailNow()
		}

		XCLI(t, "model verify "+fn, "", "", "", 0)
	}

	// Test for no server specified
	XCLIServer("localhost:8181")

	XCLI(t, "get", "", `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestXRBasic",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 1,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:01Z"
}
`, "", 0)

	XCLI(t, "model group create -v dirs:dir", "",
		"", "Created Group type: dirs:dir\n", 0)

	XCLI(t, "model resource create -v -g dirs files:file", "",
		"", "Created Resource type: files\n", 0)

	XCLI(t, "model get", "",
		`xRegistry Model:

ATTRIBUTES:   TYPE         REQ   RO   MUT   DEFAULT
├ dirs        map/object   -     -    y
│ └ *         any          -     -    y
├ dirscount   uinteger     y     y    y
└ dirsurl     url          y     y    -

GROUP: dirs / dir

  ATTRIBUTES:    TYPE         REQ   RO   MUT   DEFAULT
  ├ files        map/object   -     -    y
  │ └ *          any          -     -    y
  ├ filescount   uinteger     y     y    y
  └ filesurl     url          y     y    -

  RESOURCE: files / file
    Max versions        : 0
    Set version id      : true
    Has document        : true
    Version mode        : manual
    Single version root : false
    Validate format     : false
    Validate compat     : false
    Strict valiation    : false
`, "", 0)

	XCLI(t, "model get -a", "",
		`xRegistry Model:

ATTRIBUTES:       TYPE         REQ   RO   MUT   DEFAULT
├ capabilities    object       -     -    y
│ └ *             any          -     -    y
├ createdat       timestamp    y     -    y
├ description     string       -     -    y
├ dirs            map/object   -     -    y
│ └ *             any          -     -    y
├ dirscount       uinteger     y     y    y
├ dirsurl         url          y     y    -
├ documentation   url          -     -    y
├ epoch           uinteger     y     y    y
├ icon            url          -     -    y
├ labels          map/string   -     -    y
├ model           object       -     y    y
│ └ *             any          -     -    y
├ modelsource     object       -     -    y
│ └ *             any          -     -    y
├ modifiedat      timestamp    y     -    y
├ name            string       -     -    y
├ registryid      string       y     y    -
├ self            url          y     y    -
├ shortself       url          -     y    -
├ specversion     string       y     y    y     "`+SPECVERSION+`"
└ xid             xid          y     y    -

GROUP: dirs / dir

  ATTRIBUTES:         TYPE         REQ   RO   MUT   DEFAULT
  ├ constraints       map/object   -     -    y
  │ ├ default         any          -     -    y
  │ ├ enum            array/any    -     -    y
  │ └ equals          string       -     -    y
  ├ createdat         timestamp    y     -    y
  ├ deprecated        object       -     -    y
  │ ├ alternative     url          -     -    y
  │ ├ documentation   url          -     -    y
  │ ├ effective       timestamp    -     -    y
  │ ├ removal         timestamp    -     -    y
  │ └ *               any          -     -    y
  ├ description       string       -     -    y
  ├ dirid             string       y     -    -
  ├ documentation     url          -     -    y
  ├ epoch             uinteger     y     y    y
  ├ files             map/object   -     -    y
  │ └ *               any          -     -    y
  ├ filescount        uinteger     y     y    y
  ├ filesurl          url          y     y    -
  ├ icon              url          -     -    y
  ├ labels            map/string   -     -    y
  ├ modifiedat        timestamp    y     -    y
  ├ name              string       -     -    y
  ├ self              url          y     y    -
  ├ shortself         url          -     y    -
  └ xid               xid          y     y    -

  RESOURCE: files / file
    Max versions        : 0
    Set version id      : true
    Has document        : true
    Version mode        : manual
    Single version root : false
    Validate format     : false
    Validate compat     : false
    Strict valiation    : false

    ATTRIBUTES:                      TYPE         REQ   RO   MUT   DEFAULT
    ├ ancestorid                     string       y     -    y
    ├ compatibilityvalidated         boolean      -     y    y
    ├ compatibilityvalidatedreason   string       -     y    y
    ├ contenttype                    string       -     -    y
    ├ createdat                      timestamp    y     -    y
    ├ description                    string       -     -    y
    ├ documentation                  url          -     -    y
    ├ documenturl                    uri          -     y    y
    ├ epoch                          uinteger     y     y    y
    ├ file                           any          -     -    y
    ├ filebase64                     string       -     -    y
    ├ fileid                         string       y     -    -
    ├ fileproxyurl                   url          -     -    y
    ├ fileurl                        uri          -     -    y
    ├ format                         string       -     -    y
    ├ formatvalidated                boolean      -     y    y
    ├ formatvalidatedreason          string       -     y    y
    ├ icon                           url          -     -    y
    ├ isdefault                      boolean      y     y    y     false
    ├ labels                         map/string   -     -    y
    ├ modifiedat                     timestamp    y     -    y
    ├ name                           string       -     -    y
    ├ self                           url          y     y    -
    ├ shortself                      url          -     y    -
    ├ versionid                      string       y     -    -
    └ xid                            xid          y     y    -

    RESOURCE ATTRIBUTES:   TYPE         REQ   RO   MUT   DEFAULT
    ├ fileid               string       y     -    -
    ├ meta                 object       -     -    y
    │ └ *                  any          -     -    y
    ├ metaurl              url          y     y    -
    ├ self                 url          y     y    -
    ├ shortself            url          -     y    -
    ├ versions             map/object   -     -    y
    │ └ *                  any          -     -    y
    ├ versionscount        uinteger     y     y    y
    ├ versionsurl          url          y     y    -
    └ xid                  xid          y     y    -

    META ATTRIBUTES:         TYPE         REQ   RO   MUT   DEFAULT
    ├ compatibility          string       -     -    y
    ├ createdat              timestamp    y     -    y
    ├ defaultversionid       string       y     -    y
    ├ defaultversionsticky   boolean      y     -    y     false
    ├ defaultversionurl      url          y     y    y
    ├ deprecated             object       -     -    y
    │ ├ alternative          url          -     -    y
    │ ├ documentation        url          -     -    y
    │ ├ effective            timestamp    -     -    y
    │ ├ removal              timestamp    -     -    y
    │ └ *                    any          -     -    y
    ├ epoch                  uinteger     y     y    y
    ├ fileid                 string       y     -    -
    ├ labels                 map/string   -     -    y
    ├ modifiedat             timestamp    y     -    y
    ├ readonly               boolean      y     y    y     false
    ├ self                   url          y     y    -
    ├ shortself              url          -     y    -
    ├ xid                    xid          y     y    -
    └ xref                   xid          -     -    y
`, "", 0)

	XCLI(t, "create /dirs/d1/files/f1/versions/v1 -vd hello_world", "",
		"", "Created: /dirs/d1/files/f1/versions/v1\n", 0)

	XCLI(t, "get /dirs/d1/files/f1", "",
		"hello_world", "", 0)

	XCLI(t, "get /dirs/d1/files/f1$details", "",
		`{
  "fileid": "f1",
  "versionid": "v1",
  "self": "http://localhost:8181/dirs/d1/files/f1$details",
  "xid": "/dirs/d1/files/f1",
  "epoch": 1,
  "isdefault": true,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
  "ancestorid": "v1",

  "documenturl": "http://localhost:8181/dirs/d1/files/f1",

  "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
  "versionscount": 1
}
`, "", 0)
}

func TestXRModel(t *testing.T) {
	reg := NewRegistry("TestXRModel")
	defer PassDeleteReg(t, reg)

	os.Setenv("XR_SERVER", "localhost:8181")

	XCLI(t, "model update -vd @files/dir/model-dirs-inc-docs.json", "",
		"", "Model updated\n", 0)

	XCLI(t, "model group create -v gts:gt", "",
		"", "Created Group type: gts:gt\n", 0)

	XCLI(t, "model resource create -vg gts rts:rt", "",
		"", "Created Resource type: rts\n", 0)

	XCLI(t, "model resource create -vg gt2s:gt2 rt2s:rt2", "",
		"", "Created Group type: gt2s:gt2\nCreated Resource type: rt2s\n", 0)

	XCLI(t, "model get", "",

		`xRegistry Model:

ATTRIBUTES:   TYPE         REQ   RO   MUT   DEFAULT
├ dirs        map/object   -     -    y
│ └ *         any          -     -    y
├ dirscount   uinteger     y     y    y
├ dirsurl     url          y     y    -
├ docs        map/object   -     -    y
│ └ *         any          -     -    y
├ docscount   uinteger     y     y    y
├ docsurl     url          y     y    -
├ gt2s        map/object   -     -    y
│ └ *         any          -     -    y
├ gt2scount   uinteger     y     y    y
├ gt2surl     url          y     y    -
├ gts         map/object   -     -    y
│ └ *         any          -     -    y
├ gtscount    uinteger     y     y    y
└ gtsurl      url          y     y    -

GROUP: dirs / dir

  ATTRIBUTES:    TYPE         REQ   RO   MUT   DEFAULT
  ├ files        map/object   -     -    y
  │ └ *          any          -     -    y
  ├ filescount   uinteger     y     y    y
  └ filesurl     url          y     y    -

  RESOURCE: files / file
    Max versions        : 0
    Set version id      : true
    Has document        : true
    Version mode        : manual
    Single version root : false
    Validate format     : false
    Validate compat     : false
    Strict valiation    : false

GROUP: docs / doc

  ATTRIBUTES:    TYPE         REQ   RO   MUT   DEFAULT
  ├ types        map/object   -     -    y
  │ └ *          any          -     -    y
  ├ typescount   uinteger     y     y    y
  └ typesurl     url          y     y    -

  RESOURCE: types / type
    Max versions        : 0
    Set version id      : true
    Has document        : true
    Version mode        : manual
    Single version root : false
    Validate format     : false
    Validate compat     : false
    Strict valiation    : false

GROUP: gt2s / gt2

  ATTRIBUTES:   TYPE         REQ   RO   MUT   DEFAULT
  ├ rt2s        map/object   -     -    y
  │ └ *         any          -     -    y
  ├ rt2scount   uinteger     y     y    y
  └ rt2surl     url          y     y    -

  RESOURCE: rt2s / rt2
    Max versions        : 0
    Set version id      : true
    Has document        : true
    Version mode        : manual
    Single version root : false
    Validate format     : false
    Validate compat     : false
    Strict valiation    : false

GROUP: gts / gt

  ATTRIBUTES:   TYPE         REQ   RO   MUT   DEFAULT
  ├ rts         map/object   -     -    y
  │ └ *         any          -     -    y
  ├ rtscount    uinteger     y     y    y
  └ rtsurl      url          y     y    -

  RESOURCE: rts / rt
    Max versions        : 0
    Set version id      : true
    Has document        : true
    Version mode        : manual
    Single version root : false
    Validate format     : false
    Validate compat     : false
    Strict valiation    : false
`, "", 0)

	// Test some ifvalues
	XCLI(t, "model update -vd @-", `{
  "attributes": {
    "mystr": {
      "type": "string",
      "ifvalues": {
        "abc": {
          "siblingattributes": {
            "myint": {
              "type": "integer"
            }
          }
        },
        "def": {
          "siblingattributes": {
            "myobj": {
              "type": "object",
              "attributes": {
                "anint": {
                  "type": "integer",
                  "ifvalues": {
                    "1": {
                      "siblingattributes": {
                        "int2": {
                          "type": "integer"
                        },
                        "int3": {
                          "type": "integer"
                        }
                      }
                    }
                  }
                }
              }
            },
            "foo": {
              "type": "string"
            },
            "zzz": {
              "type": "string"
            }
          }
        }
      }
    },
    "obj": {
      "type": "object",
      "attributes": {
        "astr": {
          "type": "string",
          "ifvalues": {
            "foo": {
              "siblingattributes": {
                "amap": {
                  "type": "map",
                  "item": {
                    "type": "string"
                  }
                }
              }
            }
          }
        }
      }
    },
    "obj2": {
      "type": "object",
      "attributes": {
        "astr": {
          "type": "string",
          "ifvalues": {
            "foo": {},
            "foo2": {}
          }
        }
      }
    }
  }
}`, "", "Model updated\n", 0)

	XCLI(t, "model get", "",
		`xRegistry Model:

ATTRIBUTES:   TYPE         REQ   RO   MUT   DEFAULT
├ mystr       string       -     -    y
│ >> if mystr="abc"
├ myint       integer      -     -    y
│ << endif
│ >> if mystr="def"
├ foo         string       -     -    y
├ myobj       object       -     -    y
│ ├ anint     integer      -     -    y
│ │ >> if anint="1"
│ ├ int2      integer      -     -    y
│ └ int3      integer      -     -    y
│   << endif
├ zzz         string       -     -    y
│ << endif
├ obj         object       -     -    y
│ ├ astr      string       -     -    y
│ │ >> if astr="foo"
│ └ amap      map/string   -     -    y
│   << endif
└ obj2        object       -     -    y
  └ astr      string       -     -    y
    >> if astr="foo"
    << endif
    >> if astr="foo2"
    << endif
`, "", 0)

}

func TestXRUpdateRegistry(t *testing.T) {
	reg := NewRegistry("TestXRUpdateRegistry")
	defer PassDeleteReg(t, reg)

	model := `{
  "attributes": {
    "bool": {
      "type": "boolean"
    },
    "int": {
      "type": "integer"
    },
    "decimal": {
      "type": "decimal"
    },
    "obj": {
      "type": "object",
      "attributes": {
        "age": {
          "type": "integer"
        }
      }
    },
    "map": {
      "type": "map",
      "item": {
        "type": "integer"
      }
    },
    "arrint": {
      "type": "array",
      "item": {
        "type": "integer"
      }
    },
    "arrstr": {
      "type": "array",
      "item": {
        "type": "string"
      }
    },
    "arrarr": {
      "type": "array",
      "item": {
        "type": "array",
        "item": {
          "type": "string"
        }
      }
    }
  }
}`

	XCLIServer("localhost:8181")

	XCLI(t, "model update -vd @-", model, "", "Model updated\n", 0)

	XCLI(t, "create", "", "", "Must specify the XID of an entity.\n", 1)

	XCLI(t, "create /", "", "",
		"To create a registry use the 'xrserver registry create' command.\n", 1)

	XCLI(t, "update", "", "", "Must specify the XID of an entity.\n", 1)
	XCLI(t, "update /", "", "", "", 0)
	XCLI(t, "update -v /", "", "", "Updated: /\n", 0)

	XCLI(t, "update -vo json /", "",
		`{
  "specversion": "$SPECVERSION",
  "registryid": "TestXRUpdateRegistry",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 5,
  "createdat": "2026-09-10T21:03:21.551707687Z",
  "modifiedat": "2026-09-10T21:03:21.699933632Z"
}
`, "Updated: /\n", 0)

	// Del on non-existing attrs
	XCLI(t, "update -o=json / --del name --del arrstr "+
		"--del arrint[0] --del obj --del map", "",
		`{
  "specversion": "$SPECVERSION",
  "registryid": "TestXRUpdateRegistry",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 6,
  "createdat": "2026-09-10T21:04:37.194238574Z",
  "modifiedat": "2026-09-10T21:04:37.400412906Z"
}
`, "", 0)

	// Simple set
	XCLI(t, "update -o=json / --set name=myreg --set arrstr[0]=hi "+
		"--set arrstr[1]=bye --set map.env=2", "",
		`{
  "specversion": "$SPECVERSION",
  "registryid": "TestXRUpdateRegistry",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 7,
  "name": "myreg",
  "createdat": "2026-09-10T21:05:00.831787172Z",
  "modifiedat": "2026-09-10T21:05:01.079150889Z",
  "arrstr": [
    "hi",
    "bye"
  ],
  "map": {
    "env": 2
  }
}
`, "", 0)

	// Append more data
	XCLI(t, "update -o=json / --set name=xxx --set arrstr[2]=foo "+
		"--set map.dev=1", "",
		`{
  "specversion": "$SPECVERSION",
  "registryid": "TestXRUpdateRegistry",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 8,
  "name": "xxx",
  "createdat": "2026-09-10T21:05:27.46998384Z",
  "modifiedat": "2026-09-10T21:05:27.749134157Z",
  "arrstr": [
    "hi",
    "bye",
    "foo"
  ],
  "map": {
    "dev": 1,
    "env": 2
  }
}
`, "", 0)

	// Now do some deletes
	XCLI(t, "update -o=json / --del name --del arrstr[1] --del map.env", "",
		`{
  "specversion": "$SPECVERSION",
  "registryid": "TestXRUpdateRegistry",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 9,
  "createdat": "2026-09-10T21:05:51.85974202Z",
  "modifiedat": "2026-09-10T21:05:52.19694767Z",
  "arrstr": [
    "hi",
    "foo"
  ],
  "map": {
    "dev": 1
  }
}
`, "", 0)

	// Load 'em up..
	XCLI(t, "update -o=json / --set=name=nam --set description=desc "+
		"--set labels.foo=bar", "",
		`{
  "specversion": "$SPECVERSION",
  "registryid": "TestXRUpdateRegistry",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 10,
  "name": "nam",
  "description": "desc",
  "labels": {
    "foo": "bar"
  },
  "createdat": "2026-09-10T21:06:16.464050516Z",
  "modifiedat": "2026-09-10T21:06:16.841068681Z",
  "arrstr": [
    "hi",
    "foo"
  ],
  "map": {
    "dev": 1
  }
}
`, "", 0)

	// Now set some odd values delete name, desc="" , load labels
	XCLI(t, "update -o=json / --set=name --set description= "+
		"--set labels.foo=null --set bool=false", "",
		`{
  "specversion": "$SPECVERSION",
  "registryid": "TestXRUpdateRegistry",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 11,
  "description": "",
  "labels": {},
  "createdat": "2026-09-10T21:06:43.608501699Z",
  "modifiedat": "2026-09-10T21:06:44.030278141Z",
  "arrstr": [
    "hi",
    "foo"
  ],
  "bool": false,
  "map": {
    "dev": 1
  }
}
`, "", 0)

	// More odd...
	XCLI(t, `update -o=json / --set name="a b" --set bool=true `+
		`--set int=5 --set description='"4"' --set labels.foo='"null"' `+
		`--set obj={} --set arrstr=[] --set labels.bar='""'`, ``,
		`{
  "specversion": "$SPECVERSION",
  "registryid": "TestXRUpdateRegistry",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 12,
  "name": "a b",
  "description": "4",
  "labels": {
    "bar": "",
    "foo": "null"
  },
  "createdat": "2026-09-10T21:07:14.499952363Z",
  "modifiedat": "2026-09-10T21:07:14.965840666Z",
  "arrstr": [],
  "bool": true,
  "int": 5,
  "map": {
    "dev": 1
  },
  "obj": {}
}
`, "", 0)

	// Empty obj and array
	XCLI(t, "update -o=json / --set obj={} --set arrstr=[]", "",
		`{
  "specversion": "$SPECVERSION",
  "registryid": "TestXRUpdateRegistry",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 13,
  "name": "a b",
  "description": "4",
  "labels": {
    "bar": "",
    "foo": "null"
  },
  "createdat": "2026-09-10T21:07:34.241399942Z",
  "modifiedat": "2026-09-10T21:07:34.750580459Z",
  "arrstr": [],
  "bool": true,
  "int": 5,
  "map": {
    "dev": 1
  },
  "obj": {}
}
`, ``, 0)

	// Make sure order is taken into account
	XCLI(t, `update / -o=json --set name=foo --del name `+
		`--set map.dev=2 --set map.dev=4 --del map --set map.dev=3 `+
		`--del labels.bar --set labels={} --del labels --set labels.x=y`, ``,
		`{
  "specversion": "$SPECVERSION",
  "registryid": "TestXRUpdateRegistry",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 14,
  "description": "4",
  "labels": {
    "x": "y"
  },
  "createdat": "2026-09-10T21:07:57.658435669Z",
  "modifiedat": "2026-09-10T21:07:58.207525638Z",
  "arrstr": [],
  "bool": true,
  "int": 5,
  "map": {
    "dev": 3
  },
  "obj": {}
}
`, ``, 0)

	// just for fun, delete everything
	// Note timestamps should be the same
	XCLI(t, `update / -o=json --del arrstr --del bool --del description `+
		`--del int --del labels --del map --del obj --del createdat `+
		`--del epoch --del modifiedat --del registryid --del self `+
		`--del xid --del specversion`, ``,
		`{
  "specversion": "$SPECVERSION",
  "registryid": "TestXRUpdateRegistry",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 15,
  "createdat": "2026-09-10T21:08:23.105835894Z",
  "modifiedat": "2026-09-10T21:08:23.105835894Z"
}
`, ``, 0)

	// set using json string + --del + --set
	XCLI(t, `update / -o=json --data '{"obj":{},"description":"foo"}' `+
		`--set name=myname --del description`, ``,
		`{
  "specversion": "$SPECVERSION",
  "registryid": "TestXRUpdateRegistry",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 16,
  "name": "myname",
  "createdat": "2026-09-10T21:08:49.347801106Z",
  "modifiedat": "2026-09-10T21:08:49.388273793Z",
  "obj": {}
}
`, ``, 0)

	// set using json stdin + --del + --set
	XCLI(t, `update / -o=json --data @- --set description=cool --del name`, `{
          "obj": { "age": 12 },
          "name": "joe"
        }`,
		`{
  "specversion": "$SPECVERSION",
  "registryid": "TestXRUpdateRegistry",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 17,
  "description": "cool",
  "createdat": "2026-09-10T21:09:14.643114978Z",
  "modifiedat": "2026-09-10T21:09:14.722136276Z",
  "obj": {
    "age": 12
  }
}
`, ``, 0)

	// delete unknown attr
	XCLI(t, `update / -o=json --del bad`, ``, ``,
		"An unknown attribute (bad) was specified for \"/\".\n", 1)

}

func TestXRGroupType(t *testing.T) {
	reg := NewRegistry("TestXRGroupType")
	defer PassDeleteReg(t, reg)

	XCLIServer("localhost:8181")

	XCLI(t, "model group create", "",
		"", "At least one Group type name must be specified.\n", 1)

	XCLI(t, "model group create dirs", "",
		"", "Group type name must be of the form: PLURAL:SINGULAR.\n", 1)

	XCLI(t, "model group create dirs dir", "",
		"", "Group type name must be of the form: PLURAL:SINGULAR.\n", 1)

	XCLI(t, "model group create dirs:dir", "", "", "", 0)

	XCLI(t, "model group create dirs:dir", "", "",
		"PLURAL value (dirs) conflicts with an existing Group PLURAL name.\n",
		1)

	XCLI(t, "model group create -o table -v dirs2:dir2", "",
		"GROUP: dirs2 / dir2\n", "Created Group type: dirs2:dir2\n", 0)

	XCLI(t, "model group create dirs3:dir3 -v -o json", "",
		`{
  "plural": "dirs3",
  "singular": "dir3",
  "attributes": {
    "constraints": {
      "name": "constraints",
      "type": "map",
      "item": {
        "type": "object",
        "attributes": {
          "default": {
            "name": "default",
            "type": "any"
          },
          "enum": {
            "name": "enum",
            "type": "array",
            "item": {
              "type": "any"
            }
          },
          "equals": {
            "name": "equals",
            "type": "string"
          }
        }
      }
    },
    "createdat": {
      "name": "createdat",
      "type": "timestamp",
      "required": true
    },
    "deprecated": {
      "name": "deprecated",
      "type": "object",
      "attributes": {
        "alternative": {
          "name": "alternative",
          "type": "url"
        },
        "documentation": {
          "name": "documentation",
          "type": "url"
        },
        "effective": {
          "name": "effective",
          "type": "timestamp"
        },
        "removal": {
          "name": "removal",
          "type": "timestamp"
        },
        "*": {
          "name": "*",
          "type": "any"
        }
      }
    },
    "description": {
      "name": "description",
      "type": "string"
    },
    "dir3id": {
      "name": "dir3id",
      "type": "string",
      "immutable": true,
      "required": true
    },
    "documentation": {
      "name": "documentation",
      "type": "url"
    },
    "epoch": {
      "name": "epoch",
      "type": "uinteger",
      "readonly": true,
      "required": true
    },
    "icon": {
      "name": "icon",
      "type": "url"
    },
    "labels": {
      "name": "labels",
      "type": "map",
      "item": {
        "type": "string"
      }
    },
    "modifiedat": {
      "name": "modifiedat",
      "type": "timestamp",
      "required": true
    },
    "name": {
      "name": "name",
      "type": "string"
    },
    "self": {
      "name": "self",
      "type": "url",
      "readonly": true,
      "immutable": true,
      "required": true
    },
    "shortself": {
      "name": "shortself",
      "type": "url",
      "readonly": true,
      "immutable": true
    },
    "xid": {
      "name": "xid",
      "type": "xid",
      "readonly": true,
      "immutable": true,
      "required": true
    }
  }
}
`, "Created Group type: dirs3:dir3\n", 0)

	XCLI(t, "model group create -ao table -v dirs4:dir4", "",
		`GROUP: dirs4 / dir4

  ATTRIBUTES:         TYPE         REQ   RO   MUT   DEFAULT
  ├ constraints       map/object   -     -    y
  │ ├ default         any          -     -    y
  │ ├ enum            array/any    -     -    y
  │ └ equals          string       -     -    y
  ├ createdat         timestamp    y     -    y
  ├ deprecated        object       -     -    y
  │ ├ alternative     url          -     -    y
  │ ├ documentation   url          -     -    y
  │ ├ effective       timestamp    -     -    y
  │ ├ removal         timestamp    -     -    y
  │ └ *               any          -     -    y
  ├ description       string       -     -    y
  ├ dir4id            string       y     -    -
  ├ documentation     url          -     -    y
  ├ epoch             uinteger     y     y    y
  ├ icon              url          -     -    y
  ├ labels            map/string   -     -    y
  ├ modifiedat        timestamp    y     -    y
  ├ name              string       -     -    y
  ├ self              url          y     y    -
  ├ shortself         url          -     y    -
  └ xid               xid          y     y    -
`, "Created Group type: dirs4:dir4\n", 0)

	XCLI(t, "model group create -aro table dirs5:dir5", "",
		`GROUP: dirs5 / dir5

  ATTRIBUTES:         TYPE         REQ   RO   MUT   DEFAULT
  ├ constraints       map/object   -     -    y
  │ ├ default         any          -     -    y
  │ ├ enum            array/any    -     -    y
  │ └ equals          string       -     -    y
  ├ createdat         timestamp    y     -    y
  ├ deprecated        object       -     -    y
  │ ├ alternative     url          -     -    y
  │ ├ documentation   url          -     -    y
  │ ├ effective       timestamp    -     -    y
  │ ├ removal         timestamp    -     -    y
  │ └ *               any          -     -    y
  ├ description       string       -     -    y
  ├ dir5id            string       y     -    -
  ├ documentation     url          -     -    y
  ├ epoch             uinteger     y     y    y
  ├ icon              url          -     -    y
  ├ labels            map/string   -     -    y
  ├ modifiedat        timestamp    y     -    y
  ├ name              string       -     -    y
  ├ self              url          y     y    -
  ├ shortself         url          -     y    -
  └ xid               xid          y     y    -
`, "", 0)

	XCLI(t, "model group create -aro xxx dirs6:dir6", "",
		"", "--output must be one of 'json', 'none', 'table'.\n", 1)

	XCLI(t, "model group get dirs2", "", "GROUP: dirs2 / dir2\n", "", 0)

	XCLI(t, "model group get -o json dirs2", "",
		`{
  "plural": "dirs2",
  "singular": "dir2",
  "attributes": {
    "constraints": {
      "name": "constraints",
      "type": "map",
      "item": {
        "type": "object",
        "attributes": {
          "default": {
            "name": "default",
            "type": "any"
          },
          "enum": {
            "name": "enum",
            "type": "array",
            "item": {
              "type": "any"
            }
          },
          "equals": {
            "name": "equals",
            "type": "string"
          }
        }
      }
    },
    "createdat": {
      "name": "createdat",
      "type": "timestamp",
      "required": true
    },
    "deprecated": {
      "name": "deprecated",
      "type": "object",
      "attributes": {
        "alternative": {
          "name": "alternative",
          "type": "url"
        },
        "documentation": {
          "name": "documentation",
          "type": "url"
        },
        "effective": {
          "name": "effective",
          "type": "timestamp"
        },
        "removal": {
          "name": "removal",
          "type": "timestamp"
        },
        "*": {
          "name": "*",
          "type": "any"
        }
      }
    },
    "description": {
      "name": "description",
      "type": "string"
    },
    "dir2id": {
      "name": "dir2id",
      "type": "string",
      "immutable": true,
      "required": true
    },
    "documentation": {
      "name": "documentation",
      "type": "url"
    },
    "epoch": {
      "name": "epoch",
      "type": "uinteger",
      "readonly": true,
      "required": true
    },
    "icon": {
      "name": "icon",
      "type": "url"
    },
    "labels": {
      "name": "labels",
      "type": "map",
      "item": {
        "type": "string"
      }
    },
    "modifiedat": {
      "name": "modifiedat",
      "type": "timestamp",
      "required": true
    },
    "name": {
      "name": "name",
      "type": "string"
    },
    "self": {
      "name": "self",
      "type": "url",
      "readonly": true,
      "immutable": true,
      "required": true
    },
    "shortself": {
      "name": "shortself",
      "type": "url",
      "readonly": true,
      "immutable": true
    },
    "xid": {
      "name": "xid",
      "type": "xid",
      "readonly": true,
      "immutable": true,
      "required": true
    }
  }
}
`, "", 0)

	XCLI(t, "model group get -a -o json dirs2 dirs", "",
		`[
  {
    "plural": "dirs2",
    "singular": "dir2",
    "attributes": {
      "constraints": {
        "name": "constraints",
        "type": "map",
        "item": {
          "type": "object",
          "attributes": {
            "default": {
              "name": "default",
              "type": "any"
            },
            "enum": {
              "name": "enum",
              "type": "array",
              "item": {
                "type": "any"
              }
            },
            "equals": {
              "name": "equals",
              "type": "string"
            }
          }
        }
      },
      "createdat": {
        "name": "createdat",
        "type": "timestamp",
        "required": true
      },
      "deprecated": {
        "name": "deprecated",
        "type": "object",
        "attributes": {
          "alternative": {
            "name": "alternative",
            "type": "url"
          },
          "documentation": {
            "name": "documentation",
            "type": "url"
          },
          "effective": {
            "name": "effective",
            "type": "timestamp"
          },
          "removal": {
            "name": "removal",
            "type": "timestamp"
          },
          "*": {
            "name": "*",
            "type": "any"
          }
        }
      },
      "description": {
        "name": "description",
        "type": "string"
      },
      "dir2id": {
        "name": "dir2id",
        "type": "string",
        "immutable": true,
        "required": true
      },
      "documentation": {
        "name": "documentation",
        "type": "url"
      },
      "epoch": {
        "name": "epoch",
        "type": "uinteger",
        "readonly": true,
        "required": true
      },
      "icon": {
        "name": "icon",
        "type": "url"
      },
      "labels": {
        "name": "labels",
        "type": "map",
        "item": {
          "type": "string"
        }
      },
      "modifiedat": {
        "name": "modifiedat",
        "type": "timestamp",
        "required": true
      },
      "name": {
        "name": "name",
        "type": "string"
      },
      "self": {
        "name": "self",
        "type": "url",
        "readonly": true,
        "immutable": true,
        "required": true
      },
      "shortself": {
        "name": "shortself",
        "type": "url",
        "readonly": true,
        "immutable": true
      },
      "xid": {
        "name": "xid",
        "type": "xid",
        "readonly": true,
        "immutable": true,
        "required": true
      }
    }
  },
  {
    "plural": "dirs",
    "singular": "dir",
    "attributes": {
      "constraints": {
        "name": "constraints",
        "type": "map",
        "item": {
          "type": "object",
          "attributes": {
            "default": {
              "name": "default",
              "type": "any"
            },
            "enum": {
              "name": "enum",
              "type": "array",
              "item": {
                "type": "any"
              }
            },
            "equals": {
              "name": "equals",
              "type": "string"
            }
          }
        }
      },
      "createdat": {
        "name": "createdat",
        "type": "timestamp",
        "required": true
      },
      "deprecated": {
        "name": "deprecated",
        "type": "object",
        "attributes": {
          "alternative": {
            "name": "alternative",
            "type": "url"
          },
          "documentation": {
            "name": "documentation",
            "type": "url"
          },
          "effective": {
            "name": "effective",
            "type": "timestamp"
          },
          "removal": {
            "name": "removal",
            "type": "timestamp"
          },
          "*": {
            "name": "*",
            "type": "any"
          }
        }
      },
      "description": {
        "name": "description",
        "type": "string"
      },
      "dirid": {
        "name": "dirid",
        "type": "string",
        "immutable": true,
        "required": true
      },
      "documentation": {
        "name": "documentation",
        "type": "url"
      },
      "epoch": {
        "name": "epoch",
        "type": "uinteger",
        "readonly": true,
        "required": true
      },
      "icon": {
        "name": "icon",
        "type": "url"
      },
      "labels": {
        "name": "labels",
        "type": "map",
        "item": {
          "type": "string"
        }
      },
      "modifiedat": {
        "name": "modifiedat",
        "type": "timestamp",
        "required": true
      },
      "name": {
        "name": "name",
        "type": "string"
      },
      "self": {
        "name": "self",
        "type": "url",
        "readonly": true,
        "immutable": true,
        "required": true
      },
      "shortself": {
        "name": "shortself",
        "type": "url",
        "readonly": true,
        "immutable": true
      },
      "xid": {
        "name": "xid",
        "type": "xid",
        "readonly": true,
        "immutable": true,
        "required": true
      }
    }
  }
]
`, "", 0)

	XCLI(t, "model group get -o table dirs2 dirs", "",
		`GROUP: dirs2 / dir2

GROUP: dirs / dir
`, "", 0)

	XCLI(t, "model resource create -v -g dirs2 files:file", "",
		``, "Created Resource type: files\n", 0)

	XCLI(t, "model resource create -v -g dirs2 files2:file2 -o table", "",
		`RESOURCE: files2 / file2
  Max versions        : 0
  Set version id      : true
  Has document        : true
  Version mode        : manual
  Single version root : false
  Validate format     : false
  Validate compat     : false
  Strict valiation    : false
`, "Created Resource type: files2\n", 0)

	XCLI(t, "model resource create -v -g dirs7 files2:file2 -o table", "",
		``, "Group type \"dirs7\" does not exist.\n", 1)

	XCLI(t, "model resource create -v -g dirs7:dir7 files2:file2 -o table", "",
		`RESOURCE: files2 / file2
  Max versions        : 0
  Set version id      : true
  Has document        : true
  Version mode        : manual
  Single version root : false
  Validate format     : false
  Validate compat     : false
  Strict valiation    : false
`, `Created Group type: dirs7:dir7
Created Resource type: files2
`, 0)

	XCLI(t, "model group list", "", `GROUP          RESOURCES   DESCRIPTION
dirs / dir     0
dirs2 / dir2   2
dirs3 / dir3   0
dirs4 / dir4   0
dirs5 / dir5   0
dirs7 / dir7   1
`, ``, 0)

	XCLI(t, "model group list -o json", "", `*`, ``, 0) // cheat

	XCLI(t, "model resource list", "", "",
		"A Group type name must be provided via the --group flag.\n", 1)

	XCLI(t, "model resource list files -g dirs", "", "",
		"No arguments allowed.\n", 1)

	XCLI(t, "model resource list -g dirs7", "", `RESOURCE         HAS DOC   EXT ATTRS   DESCRIPTION
files2 / file2   true      0
`,
		"", 0)

	XCLI(t, "model resource list -g dirs7 -o json", "", `{
  "files2": {
    "plural": "files2",
    "singular": "file2",
    "maxversions": 0,
    "setversionid": true,
    "hasdocument": true,
    "versionmode": "manual",
    "singleversionroot": false,
    "validateformat": false,
    "validatecompatibility": false,
    "strictvalidation": false,
    "attributes": {
      "ancestorid": {
        "name": "ancestorid",
        "type": "string",
        "required": true
      },
      "compatibilityvalidated": {
        "name": "compatibilityvalidated",
        "type": "boolean",
        "readonly": true
      },
      "compatibilityvalidatedreason": {
        "name": "compatibilityvalidatedreason",
        "type": "string",
        "readonly": true
      },
      "contenttype": {
        "name": "contenttype",
        "type": "string"
      },
      "createdat": {
        "name": "createdat",
        "type": "timestamp",
        "required": true
      },
      "description": {
        "name": "description",
        "type": "string"
      },
      "documentation": {
        "name": "documentation",
        "type": "url"
      },
      "documenturl": {
        "name": "documenturl",
        "type": "uri",
        "readonly": true
      },
      "epoch": {
        "name": "epoch",
        "type": "uinteger",
        "readonly": true,
        "required": true
      },
      "file2": {
        "name": "file2",
        "type": "any"
      },
      "file2base64": {
        "name": "file2base64",
        "type": "string"
      },
      "file2id": {
        "name": "file2id",
        "type": "string",
        "immutable": true,
        "required": true
      },
      "file2proxyurl": {
        "name": "file2proxyurl",
        "type": "url"
      },
      "file2url": {
        "name": "file2url",
        "type": "uri"
      },
      "format": {
        "name": "format",
        "type": "string"
      },
      "formatvalidated": {
        "name": "formatvalidated",
        "type": "boolean",
        "readonly": true
      },
      "formatvalidatedreason": {
        "name": "formatvalidatedreason",
        "type": "string",
        "readonly": true
      },
      "icon": {
        "name": "icon",
        "type": "url"
      },
      "isdefault": {
        "name": "isdefault",
        "type": "boolean",
        "readonly": true,
        "required": true,
        "default": false
      },
      "labels": {
        "name": "labels",
        "type": "map",
        "item": {
          "type": "string"
        }
      },
      "modifiedat": {
        "name": "modifiedat",
        "type": "timestamp",
        "required": true
      },
      "name": {
        "name": "name",
        "type": "string"
      },
      "self": {
        "name": "self",
        "type": "url",
        "readonly": true,
        "immutable": true,
        "required": true
      },
      "shortself": {
        "name": "shortself",
        "type": "url",
        "readonly": true,
        "immutable": true
      },
      "versionid": {
        "name": "versionid",
        "type": "string",
        "immutable": true,
        "required": true
      },
      "xid": {
        "name": "xid",
        "type": "xid",
        "readonly": true,
        "immutable": true,
        "required": true
      }
    },
    "resourceattributes": {
      "file2id": {
        "name": "file2id",
        "type": "string",
        "immutable": true,
        "required": true
      },
      "meta": {
        "name": "meta",
        "type": "object",
        "attributes": {
          "*": {
            "name": "*",
            "type": "any"
          }
        }
      },
      "metaurl": {
        "name": "metaurl",
        "type": "url",
        "readonly": true,
        "immutable": true,
        "required": true
      },
      "self": {
        "name": "self",
        "type": "url",
        "readonly": true,
        "immutable": true,
        "required": true
      },
      "shortself": {
        "name": "shortself",
        "type": "url",
        "readonly": true,
        "immutable": true
      },
      "versions": {
        "name": "versions",
        "type": "map",
        "item": {
          "type": "object",
          "attributes": {
            "*": {
              "name": "*",
              "type": "any"
            }
          }
        }
      },
      "versionscount": {
        "name": "versionscount",
        "type": "uinteger",
        "readonly": true,
        "required": true
      },
      "versionsurl": {
        "name": "versionsurl",
        "type": "url",
        "readonly": true,
        "immutable": true,
        "required": true
      },
      "xid": {
        "name": "xid",
        "type": "xid",
        "readonly": true,
        "immutable": true,
        "required": true
      }
    },
    "metaattributes": {
      "compatibility": {
        "name": "compatibility",
        "type": "string",
        "enum": [
          "backward",
          "backward_transitive",
          "forward",
          "forward_transitive",
          "full",
          "full_transitive"
        ],
        "strict": true
      },
      "createdat": {
        "name": "createdat",
        "type": "timestamp",
        "required": true
      },
      "defaultversionid": {
        "name": "defaultversionid",
        "type": "string",
        "required": true
      },
      "defaultversionsticky": {
        "name": "defaultversionsticky",
        "type": "boolean",
        "required": true,
        "default": false
      },
      "defaultversionurl": {
        "name": "defaultversionurl",
        "type": "url",
        "readonly": true,
        "required": true
      },
      "deprecated": {
        "name": "deprecated",
        "type": "object",
        "attributes": {
          "alternative": {
            "name": "alternative",
            "type": "url"
          },
          "documentation": {
            "name": "documentation",
            "type": "url"
          },
          "effective": {
            "name": "effective",
            "type": "timestamp"
          },
          "removal": {
            "name": "removal",
            "type": "timestamp"
          },
          "*": {
            "name": "*",
            "type": "any"
          }
        }
      },
      "epoch": {
        "name": "epoch",
        "type": "uinteger",
        "readonly": true,
        "required": true
      },
      "file2id": {
        "name": "file2id",
        "type": "string",
        "immutable": true,
        "required": true
      },
      "labels": {
        "name": "labels",
        "type": "map",
        "item": {
          "type": "string"
        }
      },
      "modifiedat": {
        "name": "modifiedat",
        "type": "timestamp",
        "required": true
      },
      "readonly": {
        "name": "readonly",
        "type": "boolean",
        "readonly": true,
        "required": true,
        "default": false
      },
      "self": {
        "name": "self",
        "type": "url",
        "readonly": true,
        "immutable": true,
        "required": true
      },
      "shortself": {
        "name": "shortself",
        "type": "url",
        "readonly": true,
        "immutable": true
      },
      "xid": {
        "name": "xid",
        "type": "xid",
        "readonly": true,
        "immutable": true,
        "required": true
      },
      "xref": {
        "name": "xref",
        "type": "xid"
      }
    }
  }
}
`,
		"", 0)

}

func TestXRIgnore(t *testing.T) {
	reg := NewRegistry("TestXRIgnore")
	defer PassDeleteReg(t, reg)

	os.Setenv("XR_SERVER", "localhost:8181")

	// cmd, stdin, stdout, stderr, pass?

	XCLI(t, "model resource create files:file -g dirs:dir --has-doc=false", "",
		"", "", 0)

	XCLI(t, "create /dirs/d1/files/f1 --set fileid=f2", ``,
		"", `The specified "fileid" value (f2) for "/dirs/d1/files/f1" needs to be "f1".`+"\n", 1)

	XCLI(t, "create -v /dirs/d1/files/f1 -d @- --ignore=id", `{ "fileid": "f2" }`,
		"", `Created: /dirs/d1/files/f1`+"\n", 0)

	XCLI(t, "update -v /dirs/d1/files/f1 --set epoch=5", ``,
		"", `The specified epoch value (5) for "/dirs/d1/files/f1/versions/1" does not match its current value (1).`+"\n", 1)

	XCLI(t, "update -v /dirs/d1/files/f1 --set epoch=5 --set fileid=foo --ignore=id --ignore=epoch", ``,
		"", `Updated: /dirs/d1/files/f1`+"\n", 0)
}

func TestXRResourceType(t *testing.T) {
	reg := NewRegistry("TestXRResourceType")
	defer PassDeleteReg(t, reg)

	XCLIServer("localhost:8181")

	// XCLI(t, "cmd", "stdin", "stdout", "stderr", true/1)
	XCLI(t, "model resource create files", "", "",
		"A Group type name must be provided via the --group flag.\n", 1)
	XCLI(t, "model resource create files -g dirs", "", "",
		`Group type "dirs" does not exist.`+"\n", 1)
	XCLI(t, "model resource create files -g dirs:dir", "", "",
		"Resource type name must be of the form: PLURAL:SINGULAR.\n", 1)

	XCLI(t, "model resource create files:file -g dirs:dir", "", "", "", 0)
	XCLI(t, "model resource delete files -g dirs", "", "", "", 0)

	XCLI(t, "model resource create -v files:file -g dirs", "",
		"", "Created Resource type: files\n", 0)

	XCLI(t, "model resource create f2s:f2 -g dirs -o table", "",
		`RESOURCE: f2s / f2
  Max versions        : 0
  Set version id      : true
  Has document        : true
  Version mode        : manual
  Single version root : false
  Validate format     : false
  Validate compat     : false
  Strict valiation    : false
`, "", 0)

	XCLI(t, "model resource create f3s:f3 -g dirs -o table "+
		"--description desc --docs docURL --has-doc "+
		"--icon iconURL --label foo=bar --label=abc=def --max-versions 1 "+
		"--model-compat-with mcw --model-version 1.0 "+
		"--set-version-id --single-version-root --strict-validation "+
		"--type-map tm1=json --type-map tm2=string --validate-compat "+
		"--validate-format --version-mode=createdat", "",
		`RESOURCE: f3s / f3
  Description         : desc
  Documentation       : docURL
  Max versions        : 1
  Set version id      : true
  Has document        : true
  Version mode        : createdat
  Single version root : true
  Validate format     : true
  Validate compat     : true
  Strict valiation    : true
  Icon URL            : iconURL
  Model version       : 1.0
  Model Compat with   : mcw
  Labels              : abc=def
                        foo=bar
  Type map            : tm1=json
                        tm2=string
`, ``, 0)

	XCLI(t, "model resource create f4s:f4 -g dirs -o table "+
		"--has-doc=true "+
		"--set-version-id=true "+
		"--no-single-version-root=false --strict-validation=true "+
		"--validate-compat=true --validate-format=true", "",
		`RESOURCE: f4s / f4
  Max versions        : 0
  Set version id      : true
  Has document        : true
  Version mode        : manual
  Single version root : true
  Validate format     : true
  Validate compat     : true
  Strict valiation    : true
`, ``, 0)

	XCLI(t, "model resource create f5s:f5 -g dirs -o table "+
		"--has-doc=false "+
		"--set-version-id=false "+
		"--single-version-root=false --strict-validation=false "+
		"--validate-compat=false --validate-format=false", "",
		`RESOURCE: f5s / f5
  Max versions        : 0
  Set version id      : false
  Has document        : false
  Version mode        : manual
  Single version root : false
  Validate format     : false
  Validate compat     : false
  Strict valiation    : false
`, ``, 0)

	XCLI(t, "model resource create f6s:f6 -g dirs -o table "+
		"--no-has-doc "+
		"--no-set-version-id "+
		"--no-single-version-root --no-strict-validation "+
		"--no-validate-compat --no-validate-format", "",
		`RESOURCE: f6s / f6
  Max versions        : 0
  Set version id      : false
  Has document        : false
  Version mode        : manual
  Single version root : false
  Validate format     : false
  Validate compat     : false
  Strict valiation    : false
`, ``, 0)

	XCLI(t, "model resource create f7s:f7 -g dirs -o table "+
		"--no-has-doc=true "+
		"--no-set-version-id=true "+
		"--no-single-version-root=true --no-strict-validation=true "+
		"--no-validate-compat=true --no-validate-format=true", "",
		`RESOURCE: f7s / f7
  Max versions        : 0
  Set version id      : false
  Has document        : false
  Version mode        : manual
  Single version root : false
  Validate format     : false
  Validate compat     : false
  Strict valiation    : false
`, ``, 0)

	XCLI(t, "model resource create f8s:f8 -g dirs -o table "+
		"--no-has-doc=false "+
		"--no-set-version-id=false "+
		"--no-single-version-root=false --no-strict-validation=false "+
		"--no-validate-compat=false --no-validate-format=false", "",
		`RESOURCE: f8s / f8
  Max versions        : 0
  Set version id      : true
  Has document        : true
  Version mode        : manual
  Single version root : true
  Validate format     : true
  Validate compat     : true
  Strict valiation    : true
`, ``, 0)

	// Some errors and test create vs update vs upsert
	XCLI(t, "model resource create fsc:fc -g dirs -f -v", "",
		"", "Created Resource type: fsc\n", 0)

	// ---

	XCLI(t, "model resource update fs:f -g dirs -v", "",
		"", `Resource type "fs" doesn't exists.`+"\n", 1)

	XCLI(t, "model resource update fs:f -g dirs -f -v", "",
		"", "Created Resource type: fs\n", 0)

	XCLI(t, "model resource update fs:f -g dirs -v", "",
		"", "Updated Resource type: fs\n", 0)

	XCLI(t, "model resource update fs -g dirs -v", "",
		"", "Updated Resource type: fs\n", 0)

	// ---

	XCLI(t, "model resource upsert fs:f -g dirs -f -v", "",
		"", "Error: unknown shorthand flag: 'f' in -f\n", 1)

	XCLI(t, "model resource upsert fs -g dirs -v", "",
		"", "Updated Resource type: fs\n", 0)

	XCLI(t, "model resource upsert fs:f -g dirs -v", "",
		"", "Updated Resource type: fs\n", 0)

	XCLI(t, "model resource upsert fs2 -g dirs -v", "",
		"", "Resource type name must be of the form: PLURAL:SINGULAR.\n", 1)

	XCLI(t, "model resource upsert fs22:f22 -g dirs -v", "",
		"", "Created Resource type: fs22\n", 0)
}

func TestXRResourceFlags(t *testing.T) {
	reg := NewRegistry("TestXRResourceFlags")
	defer PassDeleteReg(t, reg)

	XCLIServer("localhost:8181")

	XCLI(t, "model resource create files:file -g dirs:dir --has-doc", "", "", "", 0)
	XCLI(t, "model resource create datas:data -g dirs --no-has-doc", "", "", "", 0)

	// Test --set during create
	XCLI(t, "create /dirs/d1/files/f1 --set name=file1", "", "", "", 0)
	XCLI(t, "get /dirs/d1/files/f1 -m", "", `{
  "fileid": "f1",
  "versionid": "1",
  "self": "http://localhost:8181/dirs/d1/files/f1$details",
  "xid": "/dirs/d1/files/f1",
  "epoch": 1,
  "name": "file1",
  "isdefault": true,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
  "ancestorid": "1",

  "documenturl": "http://localhost:8181/dirs/d1/files/f1",

  "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
  "versionscount": 1
}
`, "", 0)

	XCLI(t, "create /dirs/d1/datas/d1 --set name=data1", "", "", "", 0)
	XCLI(t, "get /dirs/d1/datas/d1", "", `{
  "dataid": "d1",
  "versionid": "1",
  "self": "http://localhost:8181/dirs/d1/datas/d1",
  "xid": "/dirs/d1/datas/d1",
  "epoch": 1,
  "name": "data1",
  "isdefault": true,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
  "ancestorid": "1",

  "metaurl": "http://localhost:8181/dirs/d1/datas/d1/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/datas/d1/versions",
  "versionscount": 1
}
`, "", 0)

	// Test --set during update
	XCLI(t, "update /dirs/d1/files/f1 --set name=file2", "", "", "", 0)
	XCLI(t, "get /dirs/d1/files/f1 -m", "", `{
  "fileid": "f1",
  "versionid": "1",
  "self": "http://localhost:8181/dirs/d1/files/f1$details",
  "xid": "/dirs/d1/files/f1",
  "epoch": 2,
  "name": "file2",
  "isdefault": true,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z",
  "ancestorid": "1",

  "documenturl": "http://localhost:8181/dirs/d1/files/f1",

  "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
  "versionscount": 1
}
`, "", 0)

	XCLI(t, "update /dirs/d1/datas/d1 --set name=data2", "", "", "", 0)
	XCLI(t, "get /dirs/d1/datas/d1", "", `{
  "dataid": "d1",
  "versionid": "1",
  "self": "http://localhost:8181/dirs/d1/datas/d1",
  "xid": "/dirs/d1/datas/d1",
  "epoch": 2,
  "name": "data2",
  "isdefault": true,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z",
  "ancestorid": "1",

  "metaurl": "http://localhost:8181/dirs/d1/datas/d1/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/datas/d1/versions",
  "versionscount": 1
}
`, "", 0)

	// Test --set with -d on resource with document
	XCLI(t, "update /dirs/d1/files/f1 -d 'hello world' --set name=file4", "", "", "", 0)
	XCLI(t, "get /dirs/d1/files/f1", "", "hello world", "", 0)
	XCLI(t, "get /dirs/d1/files/f1 -m", "", `{
  "fileid": "f1",
  "versionid": "1",
  "self": "http://localhost:8181/dirs/d1/files/f1$details",
  "xid": "/dirs/d1/files/f1",
  "epoch": 3,
  "name": "file4",
  "isdefault": true,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z",
  "ancestorid": "1",

  "documenturl": "http://localhost:8181/dirs/d1/files/f1",

  "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
  "versionscount": 1
}
`, "", 0)

	// Test --set with -d on resource without document
	XCLI(t, `update /dirs/d1/datas/d1 -d '{"name":"data3","description":"data3"}' --set name=data4`, "", "", "", 0)
	XCLI(t, "get /dirs/d1/datas/d1", "", `{
  "dataid": "d1",
  "versionid": "1",
  "self": "http://localhost:8181/dirs/d1/datas/d1",
  "xid": "/dirs/d1/datas/d1",
  "epoch": 3,
  "name": "data4",
  "isdefault": true,
  "description": "data3",
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z",
  "ancestorid": "1",

  "metaurl": "http://localhost:8181/dirs/d1/datas/d1/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/datas/d1/versions",
  "versionscount": 1
}
`, "", 0)

	// Test --set with -d and GET + --min on resource with document
	XCLI(t, `update /dirs/d1/files/f1 -m --set name=file5 -d '{"name":"file6","description":"file5"}'`, "", "", "", 0)
	XCLI(t, "get /dirs/d1/files/f1", "", "hello world", "", 0)
	XCLI(t, "get /dirs/d1/files/f1 -m --min", "", `{
  "versionid": "1",
  "xid": "/dirs/d1/files/f1",
  "name": "file5",
  "description": "file5",
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z",

  "documenturl": "http://localhost:8181/dirs/d1/files/f1",

  "versionscount": 1
}
`, "", 0)

	// Again with $details
	XCLI(t, "get /dirs/d1/files/f1$details --min", "", `{
  "versionid": "1",
  "xid": "/dirs/d1/files/f1",
  "name": "file5",
  "description": "file5",
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z",

  "documenturl": "http://localhost:8181/dirs/d1/files/f1",

  "versionscount": 1
}
`, "", 0)

	// Test -d is processed before --set on resource without document
	XCLI(t, `update /dirs/d1/datas/d1 --set name=data5 -d '{"name":"data6","description":"data7"}'`, "", "", "", 0)
	XCLI(t, "get /dirs/d1/datas/d1", "", `{
  "dataid": "d1",
  "versionid": "1",
  "self": "http://localhost:8181/dirs/d1/datas/d1",
  "xid": "/dirs/d1/datas/d1",
  "epoch": 4,
  "name": "data5",
  "isdefault": true,
  "description": "data7",
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z",
  "ancestorid": "1",

  "metaurl": "http://localhost:8181/dirs/d1/datas/d1/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/datas/d1/versions",
  "versionscount": 1
}
`, "", 0)

	// Test -d is processed before --set on resource with document
	XCLI(t, "update /dirs/d1/files/f1 -d 'hello world2' --set filebase64=aGVsbG8gd29ybGQz", "", "", "", 0)
	XCLI(t, "get /dirs/d1/files/f1", "", "hello world3", "", 0)
}

func TestXRConfig(t *testing.T) {
	reg := NewRegistry("TestXRConfig")
	defer PassDeleteReg(t, reg)

	tmphome := t.TempDir()

	// Clear it so local env doesn't impact the test
	os.Unsetenv("XR_SERVER")

	configStr := `# a config file
server.url: localhost:666
header.foo: bar
# another comment
header.bar2: foo2`

	// Set HOME to tmp dir but no config file YET
	XNoErr(t, os.Setenv("HOME", tmphome))

	// 0 - Just print help text
	XCLI(t, "", "", "*", "", 0)

	// 1 - make sure we use default w/o config, cmd-line or env
	// Should fail trying to GET localhost:8080
	XCLI(t, "get", "", "", "*localhost:8080*", 1)

	// 2 - now add config file to HOME dir, make sure we try example.com
	XNoErr(t, os.WriteFile(tmphome+"/.xr", []byte(configStr), 0600))
	// Should fail trying to GET localhost:666
	XCLI(t, "get", "", "", "*localhost:666*", 1)

	// 3 - now add env var
	os.Setenv("XR_SERVER", "localhost:9999")
	// Should fail trying to GET localhost:9999
	XCLI(t, "get", "", "", "*localhost:9999*", 1)

	// 4 - now add cmd line and make sure we use that
	os.Setenv("XR_SERVER", "localhost:9999")
	// Should fail trying to GET localhost:1234
	XCLI(t, "get -s localhost:1234", "", "", "*localhost:1234*", 1)

	// 5 - Pointer to missing config file
	XCLI(t, "--config bogusfile", "", "",
		"Error loading config file (bogusfile): open bogusfile: no such file or directory.\n", 1)

	// Remove server.url from config and make sure we don't use it
	// Clear env var too
	configStr = `# a config file
# server.url: localhost:666
header.foo: bar
# another comment
header.bar2: foo2`
	os.Unsetenv("XR_SERVER")

	XNoErr(t, os.WriteFile(tmphome+"/.xr", []byte(configStr), 0600))
	XCLI(t, "get", "", "", "*localhost:8080*", 1)

	// Make config file point to our test server
	configStr = `# a config file
server.url: localhost:8181
header.foo: bar
# another comment
header.bar2: foo2`
	XNoErr(t, os.WriteFile(tmphome+"/.xr", []byte(configStr), 0600))

	// Make sure vanilla GET looks ok
	XCLI(t, "get", "", `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestXRConfig",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 1,
  "createdat": "2026-05-19T17:11:24.85742361Z",
  "modifiedat": "2026-05-19T17:11:24.85742361Z"
}
`, "", 0)

	// Now make sure the headers are in the outbound msg
	XCLI(t, "get -vv", "", `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestXRConfig",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 1,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:01Z"
}
`, `2026/05/19 18:01:50 Request: GET http://localhost:8181/
2026/05/19 18:01:50 Header: bar2: foo2
2026/05/19 18:01:50 Header: foo: bar
2026/05/19 18:01:50 Request Body: <empty>
2026/05/19 18:01:50 Response: 200 OK
2026/05/19 18:01:50 access-control-allow-methods: GET, OPTIONS, PATCH, POST, PUT
2026/05/19 18:01:50 access-control-allow-origin: *
2026/05/19 18:01:50 content-type: application/json
2026/05/19 18:01:50 xRegistry-txid: xxx
2026/05/19 18:01:50 Response Body:
{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestXRConfig",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 1,
  "createdat": "2026-05-19T18:01:50.860438234Z",
  "modifiedat": "2026-05-19T18:01:50.860438234Z"
}
2026/05/19 18:01:50 --------------------
`, 0, MASK_LOGS)

	// Test that --cset works too by adding another header
	XCLI(t, "get -vv --cset header.bar3=33 --cset header.bar2=22", "", `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestXRConfig",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 1,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:01Z"
}
`, `2026/05/19 18:01:50 Request: GET http://localhost:8181/
2026/05/19 18:01:50 Header: bar2: 22
2026/05/19 18:01:50 Header: bar3: 33
2026/05/19 18:01:50 Header: foo: bar
2026/05/19 18:01:50 Request Body: <empty>
2026/05/19 18:01:50 Response: 200 OK
2026/05/19 18:01:50 access-control-allow-methods: GET, OPTIONS, PATCH, POST, PUT
2026/05/19 18:01:50 access-control-allow-origin: *
2026/05/19 18:01:50 content-type: application/json
2026/05/19 18:01:50 xRegistry-txid: xxx
2026/05/19 18:01:50 Response Body:
{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestXRConfig",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 1,
  "createdat": "2026-05-19T18:01:50.860438234Z",
  "modifiedat": "2026-05-19T18:01:50.860438234Z"
}
2026/05/19 18:01:50 --------------------
`, 0, MASK_LOGS)
}

func TestXRGet(t *testing.T) {
	reg := NewRegistry("TestXRGet")
	defer PassDeleteReg(t, reg)

	os.Setenv("XR_SERVER", "localhost:8181")

	clog := t.TempDir() + "/clog"
	defer SetHTTPLog(clog)()

	// Empty registry
	XCLI(t, "get", "", `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestXRGet",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 1,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:01Z"
}
`, "", 0).
		ExpectCount(clog, "Request: ", 1).
		ExpectCount(clog, "^GET .*/\n", 1)

	XCLI(t, "get -o json", "", `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestXRGet",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 1,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:01Z"
}
`, "", 0).
		ExpectCount(clog, "Request: ", 1).
		ExpectCount(clog, "^GET .*/\n", 1)

	XCLI(t, "model resource create files:file -g dirs:dir", "", "", "", 0)

	// non-empty registry
	XCLI(t, "get", "", `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestXRGet",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 2,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z",

  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 0
}
`, "", 0)

	// Meaningless flags when on root
	XCLI(t, "get -o table", "", `Registry: TestXRGet
  Created At          : 2026-11-02T16:03:05.777697083Z
  Modified At         : 2026-11-02T16:03:05.831834569Z
`, "", 0)

	// test docview
	XCLI(t, "get --doc", "", `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestXRGet",
  "self": "#",
  "xid": "/",
  "epoch": 2,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z",

  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 0
}
`, "", 0)

	XCLI(t, "create /dirs/d1/files/f1/versions/v1 -d @-", "hi", "", "", 0)
	XCLI(t, "get /dirs/d1/files/f1/versions/v1", "", "hi", "", 0)

	XCLI(t, "update /dirs/d1/files/f1/versions/v1 -d hello_world", "", "", "", 0)
	// Now we should see some dirs
	XCLI(t, "get", "", `{
  "specversion": "$SPECVERSION",
  "registryid": "TestXRGet",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 3,
  "createdat": "2026-11-01T18:58:26.326452418Z",
  "modifiedat": "2026-11-01T18:58:26.465220422Z",

  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 1
}
`, "", 0)
	XCLI(t, "get -o table", "", `Registry: TestXRGet
  Created At          : 2026-11-02T16:03:05.777697083Z
  Modified At         : 2026-11-02T16:03:05.831834569Z
`, "", 0)

	// min and docview
	XCLI(t, "get --min --doc", "", `{
  "registryid": "TestXRGet",
  "xid": "/",
  "createdat": "2026-11-01T18:58:26.326452418Z",
  "modifiedat": "2026-11-01T18:58:26.465220422Z",

  "dirscount": 1
}
`, "", 0)
	XCLI(t, "get -o table", "", `Registry: TestXRGet
  Created At          : 2026-11-02T16:45:38.856181699Z
  Modified At         : 2026-11-02T16:45:38.991373927Z
`, "", 0)

	XCLI(t, "get /dirs", "", `{
  "d1": {
    "dirid": "d1",
    "self": "http://localhost:8181/dirs/d1",
    "xid": "/dirs/d1",
    "epoch": 1,
    "createdat": "2026-11-02T17:08:55.925094415Z",
    "modifiedat": "2026-11-02T17:08:55.925094415Z",

    "filesurl": "http://localhost:8181/dirs/d1/files",
    "filescount": 1
  }
}
`, "", 0).
		ExpectCount(clog, "Request: ", 1).
		ExpectCount(clog, "^GET .*/dirs\n", 1)

	XCLI(t, "get /dirs/d1", "", `{
  "dirid": "d1",
  "self": "http://localhost:8181/dirs/d1",
  "xid": "/dirs/d1",
  "epoch": 1,
  "createdat": "2026-11-02T17:12:22.095910656Z",
  "modifiedat": "2026-11-02T17:12:22.095910656Z",

  "filesurl": "http://localhost:8181/dirs/d1/files",
  "filescount": 1
}
`, "", 0).
		ExpectCount(clog, "Request: ", 1).
		ExpectCount(clog, "^GET .*/dirs/d1\n", 1)

	XCLI(t, "get /dirs/d1/files", "", `{
  "f1": {
    "fileid": "f1",
    "versionid": "v1",
    "self": "http://localhost:8181/dirs/d1/files/f1$details",
    "xid": "/dirs/d1/files/f1",
    "epoch": 2,
    "isdefault": true,
    "createdat": "2026-11-02T17:12:47.042424521Z",
    "modifiedat": "2026-11-02T17:12:47.042424522Z",
    "ancestorid": "v1",

    "documenturl": "http://localhost:8181/dirs/d1/files/f1",

    "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",

    "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
    "versionscount": 1
  }
}
`, "", 0).
		ExpectCount(clog, "Request: ", 1).
		ExpectCount(clog, "^GET .*/dirs/d1/files\n", 1)

	XCLI(t, "get /dirs/d1/files/f1", "", `hello_world`, "", 0).
		ExpectCount(clog, "Request: ", 2).
		ExpectCount(clog, "^GET .*/model\n", 1).
		ExpectCount(clog, "^GET .*/dirs/d1/files/f1\n", 1)

	XCLI(t, "get /dirs/d1/files/f1$details", "", `{
  "fileid": "f1",
  "versionid": "v1",
  "self": "http://localhost:8181/dirs/d1/files/f1$details",
  "xid": "/dirs/d1/files/f1",
  "epoch": 2,
  "isdefault": true,
  "createdat": "2026-11-02T19:50:02.202806382Z",
  "modifiedat": "2026-11-02T19:50:02.287531849Z",
  "ancestorid": "v1",

  "documenturl": "http://localhost:8181/dirs/d1/files/f1",

  "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
  "versionscount": 1
}
`, "", 0).
		ExpectCount(clog, "Request: ", 1).
		ExpectCount(clog, "^GET .*/dirs/d1/files/f1\\$details\n", 1)

	XCLI(t, "get /dirs/d1/files/f1$details -m", "", `{
  "fileid": "f1",
  "versionid": "v1",
  "self": "http://localhost:8181/dirs/d1/files/f1$details",
  "xid": "/dirs/d1/files/f1",
  "epoch": 2,
  "isdefault": true,
  "createdat": "2026-11-02T19:50:02.202806382Z",
  "modifiedat": "2026-11-02T19:50:02.287531849Z",
  "ancestorid": "v1",

  "documenturl": "http://localhost:8181/dirs/d1/files/f1",

  "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
  "versionscount": 1
}
`, "", 0).
		ExpectCount(clog, "Request: ", 1).
		ExpectCount(clog, "^GET .*/dirs/d1/files/f1\\$details\n", 1)

	XCLI(t, "get /dirs/d1/files/f1 -m", "", `{
  "fileid": "f1",
  "versionid": "v1",
  "self": "http://localhost:8181/dirs/d1/files/f1$details",
  "xid": "/dirs/d1/files/f1",
  "epoch": 2,
  "isdefault": true,
  "createdat": "2026-11-02T19:50:02.202806382Z",
  "modifiedat": "2026-11-02T19:50:02.287531849Z",
  "ancestorid": "v1",

  "documenturl": "http://localhost:8181/dirs/d1/files/f1",

  "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
  "versionscount": 1
}
`, "", 0).
		ExpectCount(clog, "Request: ", 1).
		ExpectCount(clog, "^GET .*/dirs/d1/files/f1\\$details\n", 1)

	XCLI(t, "get /dirs/d1/files/f1/versions", "", `{
  "v1": {
    "fileid": "f1",
    "versionid": "v1",
    "self": "http://localhost:8181/dirs/d1/files/f1/versions/v1$details",
    "xid": "/dirs/d1/files/f1/versions/v1",
    "epoch": 2,
    "isdefault": true,
    "createdat": "2026-11-02T20:17:25.419776609Z",
    "modifiedat": "2026-11-02T20:17:25.513830942Z",
    "ancestorid": "v1",

    "documenturl": "http://localhost:8181/dirs/d1/files/f1/versions/v1"
  }
}
`, "", 0).
		ExpectCount(clog, "Request: ", 1).
		ExpectCount(clog, "^GET .*/dirs/d1/files/f1/versions\n", 1)

	XCLI(t, "get /dirs/d1/files/f1/versions/v1", "", `hello_world`, "", 0).
		ExpectCount(clog, "Request: ", 2).
		ExpectCount(clog, "^GET .*/model\n", 1).
		ExpectCount(clog, "^GET .*/dirs/d1/files/f1/versions/v1\n", 1)

	XCLI(t, "get /dirs/d1/files/f1/versions/v1$details", "", `{
  "fileid": "f1",
  "versionid": "v1",
  "self": "http://localhost:8181/dirs/d1/files/f1/versions/v1$details",
  "xid": "/dirs/d1/files/f1/versions/v1",
  "epoch": 2,
  "isdefault": true,
  "createdat": "2026-11-02T20:19:03.770664183Z",
  "modifiedat": "2026-11-02T20:19:03.859613143Z",
  "ancestorid": "v1",

  "documenturl": "http://localhost:8181/dirs/d1/files/f1/versions/v1"
}
`, "", 0).
		ExpectCount(clog, "Request: ", 1).
		ExpectCount(clog, "^GET .*/dirs/d1/files/f1/versions/v1\\$details\n", 1)

	XCLI(t, "get /dirs/d1/files/f1/versions/v1$details -m", "", `{
  "fileid": "f1",
  "versionid": "v1",
  "self": "http://localhost:8181/dirs/d1/files/f1/versions/v1$details",
  "xid": "/dirs/d1/files/f1/versions/v1",
  "epoch": 2,
  "isdefault": true,
  "createdat": "2026-11-02T20:19:03.770664183Z",
  "modifiedat": "2026-11-02T20:19:03.859613143Z",
  "ancestorid": "v1",

  "documenturl": "http://localhost:8181/dirs/d1/files/f1/versions/v1"
}
`, "", 0).
		ExpectCount(clog, "Request: ", 1).
		ExpectCount(clog, "^GET .*/dirs/d1/files/f1/versions/v1\\$details\n", 1)

	XCLI(t, "get /dirs/d1/files/f1/versions/v1 -m", "", `{
  "fileid": "f1",
  "versionid": "v1",
  "self": "http://localhost:8181/dirs/d1/files/f1/versions/v1$details",
  "xid": "/dirs/d1/files/f1/versions/v1",
  "epoch": 2,
  "isdefault": true,
  "createdat": "2026-11-02T20:19:03.770664183Z",
  "modifiedat": "2026-11-02T20:19:03.859613143Z",
  "ancestorid": "v1",

  "documenturl": "http://localhost:8181/dirs/d1/files/f1/versions/v1"
}
`, "", 0).
		ExpectCount(clog, "Request: ", 1).
		ExpectCount(clog, "^GET .*/dirs/d1/files/f1/versions/v1\\$details\n", 1)

		// Make sure unsetting it works
	os.Unsetenv("XR_HTTP_LOG")
	os.Remove(clog)
	XCLI(t, "get /", "", `*`, "", 0).
		ExpectCount(clog, "^.", 0)
}

func TestXRModify(t *testing.T) {
	reg := NewRegistry("TestXRModify")
	defer PassDeleteReg(t, reg)

	os.Setenv("XR_SERVER", "localhost:8181")

	clog := t.TempDir() + "/clog"
	defer SetHTTPLog(clog)()

	// Test while there is no model
	XCLI(t, "create /", "", "",
		"To create a registry use the 'xrserver registry create' command.\n", 1).
		ExpectCount(clog, "Request: ", 0)

		// XID testing more than anything else

	XCLI(t, "create dirs", "", "",
		"The targeted entity (/dirs) cannot be found. Unknown Group type: dirs.\n", 1)
	XCLI(t, "create -vvv dirs", "", "", `^.*Unknown Group type: dirs.*`, 1).
		ExpectCount("err", "^ Request: ", 1).
		ExpectCount("err", "^GET .*/model\n", 1).
		ExpectCount(clog, "Request: ", 1).
		ExpectCount(clog, "^GET .*/model\n", 1)

	XCLI(t, "create /dirs", "", "", "^Unknown Group type: dirs.\n", 1).
		ExpectCount(clog, "Request: ", 1).
		ExpectCount(clog, "^GET .*/model\n", 1)

	XCLI(t, "create /dirs/d1", "", "",
		"The targeted entity (/dirs) cannot be found. Unknown Group type: dirs.\n",
		1).
		ExpectCount(clog, "Request: ", 1).
		ExpectCount(clog, "^GET .*/model\n", 1)

	XCLI(t, "create /dirs/d1/files/f1", "", "",
		"The targeted entity (/dirs) cannot be found. Unknown Group type: dirs.\n", 1).
		ExpectCount(clog, "Request: ", 1).
		ExpectCount(clog, "^GET .*/model\n", 1)

	XCLI(t, "update /dirs/d1/files/f1", "", "",
		"The targeted entity (/dirs) cannot be found. Unknown Group type: dirs.\n", 1).
		ExpectCount(clog, "Request: ", 1).
		ExpectCount(clog, "^GET .*/model\n", 1)

	XCLI(t, "upsert /dirs/d1/files/f1", "", "",
		"The targeted entity (/dirs) cannot be found. Unknown Group type: dirs.\n", 1).
		ExpectCount(clog, "Request: ", 1).
		ExpectCount(clog, "^GET .*/model\n", 1)

	XCLI(t, "create /dirs/d1/files/f1/foo", "", "",
		`"/dirs/d1/files/f1/foo" has "foo" at position 5, needs to be either "versions" or "meta".
`, 1).
		ExpectCount(clog, "Request: ", 0)

	XCLI(t, "create /ds/d/f/f/meta/foo", "", "",
		"XID(/ds/d/f/f/meta/foo) is too long.\n", 1).
		ExpectCount(clog, "Request: ", 0)

	XCLI(t, "create /ds/d/f/f/versions/v1/foo", "", "",
		"XID(/ds/d/f/f/versions/v1/foo) is too long.\n", 1).
		ExpectCount(clog, "Request: ", 0)

	// Now define the model and create stuff
	XCLI(t, "model resource create files:file -g dirs:dir", "", "", "", 0)

	// Make sure -d is processed before --set
	XCLI(t, `create dirs/d1 --set name=foo -d '{"name":"old"}' -o json`, "",
		`{
  "dirid": "d1",
  "self": "http://localhost:8181/dirs/d1",
  "xid": "/dirs/d1",
  "epoch": 1,
  "name": "foo",
  "createdat": "2026-10-29T23:11:14.70823477Z",
  "modifiedat": "2026-10-29T23:11:14.70823477Z",

  "filesurl": "http://localhost:8181/dirs/d1/files",
  "filescount": 0
}
`, "", 0).
		ExpectCount(clog, "Request: ", 3).
		ExpectCount(clog, "^ GET.*model\n", 1).
		ExpectCount(clog, "^ GET.*d1\n", 1).
		ExpectCount(clog, "^ PATCH.*d1\n", 1)

	XCLI(t, `create dirs/d1 --set name=foo -d '{"name":"old"}' -o json`, "",
		``, `"/dirs/d1" already exists.`+"\n", 1).
		ExpectCount(clog, "Request: ", 2).
		ExpectCount(clog, "^ GET.*model\n", 1).
		ExpectCount(clog, "^ GET.*d1\n", 1)

		// -d still processed before --set
	XCLI(t, `create dirs/d2 -d '{"name":"old"}' --set name=foo -o json`, "",
		`{
  "dirid": "d2",
  "self": "http://localhost:8181/dirs/d2",
  "xid": "/dirs/d2",
  "epoch": 1,
  "name": "foo",
  "createdat": "2026-10-29T23:11:14.70823477Z",
  "modifiedat": "2026-10-29T23:11:14.70823477Z",

  "filesurl": "http://localhost:8181/dirs/d2/files",
  "filescount": 0
}
`, "", 0).
		ExpectCount(clog, "Request: ", 3).
		ExpectCount(clog, "^ GET.*model\n", 1).
		ExpectCount(clog, "^ GET.*d2\n", 1).
		ExpectCount(clog, "^ PATCH.*d2\n", 1)

	XCLI(t, `update dirs/d2 -o json`, "", `{
  "dirid": "d2",
  "self": "http://localhost:8181/dirs/d2",
  "xid": "/dirs/d2",
  "epoch": 2,
  "name": "foo",
  "createdat": "2026-10-30T22:21:27.888372687Z",
  "modifiedat": "2026-10-30T22:21:27.921815074Z",

  "filesurl": "http://localhost:8181/dirs/d2/files",
  "filescount": 0
}
`, "", 0).
		ExpectCount(clog, "Request: ", 3).
		ExpectCount(clog, "^ GET.*model\n", 1).
		ExpectCount(clog, "^ GET.*d2\n", 1).
		ExpectCount(clog, "^ PATCH.*d2\n", 1)

		// Make sure we don't get unnecessary GETs (like /model), due to -f
	XCLI(t, `update -f dirs/d2 -o json --set name=bar`, "", `{
  "dirid": "d2",
  "self": "http://localhost:8181/dirs/d2",
  "xid": "/dirs/d2",
  "epoch": 3,
  "name": "bar",
  "createdat": "2026-10-30T22:21:27.888372687Z",
  "modifiedat": "2026-10-30T22:21:27.921815074Z",

  "filesurl": "http://localhost:8181/dirs/d2/files",
  "filescount": 0
}
`, "", 0).
		ExpectCount(clog, "Request: ", 2).
		ExpectCount(clog, "^ GET.*d2\n", 1).
		ExpectCount(clog, "^ PATCH.*d2\n", 1)

		// upsert + Verify correct # of HTTP calls
	XCLI(t, `upsert dirs/d2 -o json --set name=aaa`, "", `{
  "dirid": "d2",
  "self": "http://localhost:8181/dirs/d2",
  "xid": "/dirs/d2",
  "epoch": 4,
  "name": "aaa",
  "createdat": "2026-10-30T22:21:27.888372687Z",
  "modifiedat": "2026-10-30T22:21:27.921815074Z",

  "filesurl": "http://localhost:8181/dirs/d2/files",
  "filescount": 0
}
`, "", 0).
		ExpectCount(clog, "Request: ", 3).
		ExpectCount(clog, "^ GET.*model\n", 1).
		ExpectCount(clog, "^ GET.*d2\n", 1).
		ExpectCount(clog, "^ PATCH.*d2\n", 1)

	// Full replace + force, no extra http calls at all
	XCLI(t, `create -r -f  dirs/d2 -o json`, "", `{
  "dirid": "d2",
  "self": "http://localhost:8181/dirs/d2",
  "xid": "/dirs/d2",
  "epoch": 5,
  "createdat": "2026-10-30T22:21:27.888372687Z",
  "modifiedat": "2026-10-30T22:21:27.921815074Z",

  "filesurl": "http://localhost:8181/dirs/d2/files",
  "filescount": 0
}
`, "", 0).
		ExpectCount(clog, "Request: ", 1).
		ExpectCount(clog, "^ PUT.*d2\n", 1)

		// No need for GET since we have -r
	XCLI(t, `update -r -f  dirs/d2 -o json --set name=ccc`, "", `{
  "dirid": "d2",
  "self": "http://localhost:8181/dirs/d2",
  "xid": "/dirs/d2",
  "epoch": 6,
  "name": "ccc",
  "createdat": "2026-10-30T22:21:27.888372687Z",
  "modifiedat": "2026-10-30T22:21:27.921815074Z",

  "filesurl": "http://localhost:8181/dirs/d2/files",
  "filescount": 0
}
`, "", 0).
		ExpectCount(clog, "Request: ", 1).
		ExpectCount(clog, "^ PUT.*d2\n", 1)

		//  same for upsert
	XCLI(t, `upsert -r -f  dirs/d2 -o json`, "", `{
  "dirid": "d2",
  "self": "http://localhost:8181/dirs/d2",
  "xid": "/dirs/d2",
  "epoch": 7,
  "createdat": "2026-10-30T22:21:27.888372687Z",
  "modifiedat": "2026-10-30T22:21:27.921815074Z",

  "filesurl": "http://localhost:8181/dirs/d2/files",
  "filescount": 0
}
`, "", 0).
		ExpectCount(clog, "Request: ", 1).
		ExpectCount(clog, "^ PUT.*d2\n", 1)

}

func TestXRModifyDetails(t *testing.T) {
	reg := NewRegistry("TestXRModifyDetails")
	defer PassDeleteReg(t, reg)

	os.Setenv("XR_SERVER", "localhost:8181")

	clog := t.TempDir() + "/clog"
	defer SetHTTPLog(clog)()

	for _, arg := range []string{
		"$details", "/$details", "dirs$details", "dirs/$details",
		"dirs/d1/$details", "dirs/d1/files$details", "dirs/d1/files/$details",
		"dirs/d1/files/f1/versions/$details",
	} {
		extra := ""
		if arg[0] != '/' {
			extra = "/"
		}
		XCLI(t, "create "+arg, "", "",
			`"`+extra+arg+`" has an incorrectly specified $details.`+"\n", 1).
			ExpectCount(clog, "Request: ", 0)
	}

	XCLI(t, "create /dirs/d1/files/f1/meta$details", "", "",
		`"/dirs/d1/files/f1/meta$details" has "meta$details" at position 5, needs to be either "versions" or "meta".`+"\n", 1).
		ExpectCount(clog, "Request: ", 0)

	XCLI(t, "create /dirs/d1/files/f1/versions/v1/$details", "", "",
		`XID(/dirs/d1/files/f1/versions/v1/$details) is too long.`+"\n", 1).
		ExpectCount(clog, "Request: ", 0)

	XCLI(t, "model resource create files:file -g dirs:dir", "", "", "", 0)

	XCLI(t, "create /dirs/d1$detailsfoo", "", "",
		`The attribute "dirid" for "/dirs/d1$detailsfoo" is not valid: value "d1$detailsfoo" must match: ^[a-zA-Z0-9_][a-zA-Z0-9_.\-~:@]{0,127}$.`+"\n", 1)

	XCLI(t, "create dirs/d1/files/f1$details", "", "", "", 0).
		ExpectCount(clog, "Request: ", 3).
		ExpectCount(clog, "^ GET .*/model\n", 1).
		ExpectCount(clog, "^ GET.*f1\\$details\n", 1).
		ExpectCount(clog, "^ PATCH.*f1\\$details\n", 1)

	XCLI(t, "create dirs/d1/files/f1/versions/v2$details", "", "", "", 0).
		ExpectCount(clog, "Request: ", 3).
		ExpectCount(clog, "^ GET .*/model\n", 1).
		ExpectCount(clog, "^ GET.*v2\\$details\n", 1).
		ExpectCount(clog, "^ PATCH.*v2\\$details\n", 1)

	XCLI(t, "create dirs/d1$details/files/f1/versions/v2$details", "", "",
		`"/dirs/d1$details/files/f1/versions/v2$details" has an incorrectly specified $details.`+"\n", 1).
		ExpectCount(clog, "Request: ", 0)

	XCLI(t, "create dirs/d1/files/f1$details/versions/v2$details", "", "",
		`"/dirs/d1/files/f1$details/versions/v2$details" has an incorrectly specified $details.`+"\n", 1).
		ExpectCount(clog, "Request: ", 0)
}

func TestXRModifyForce(t *testing.T) {
	reg := NewRegistry("TestXRModifyForce")
	defer PassDeleteReg(t, reg)

	os.Setenv("XR_SERVER", "localhost:8181")

	clog := t.TempDir() + "/clog"
	defer SetHTTPLog(clog)()

	XCLI(t, "create -f /", "", "",
		"To create a registry use the 'xrserver registry create' command.\n",
		1).
		ExpectCount(clog, "Request: ", 0)

	XCLI(t, "create -f /$details", "", "",
		`"/$details" has an incorrectly specified $details.`+"\n", 1).
		ExpectCount(clog, "Request: ", 0)

	XCLI(t, "create -f / -m", "", "",
		"To create a registry use the 'xrserver registry create' command.\n",
		1).
		ExpectCount(clog, "Request: ", 0)

	XCLI(t, "create -f /dirs", "", "",
		`Missing 'data'.`+"\n", 1).
		ExpectCount(clog, "Request: ", 0)

	XCLI(t, "create -f /dirs/d1", "", "",
		`The targeted entity (/dirs) cannot be found. Unknown Group type: dirs.`+"\n", 1).
		ExpectCount(clog, "Request: ", 1).
		ExpectCount(clog, "^ PATCH ", 1)

		// Since we have a domain doc, we'll get the model to know the
		// RESOURCEbase64 attr name
	XCLI(t, "create -f /dirs/d1/file/f1 -d hello", "", "",
		`The targeted entity (/dirs) cannot be found. Unknown Group type: dirs.`+"\n", 1).
		ExpectCount(clog, "Request: ", 1).
		ExpectCount(clog, "^ GET .*/model\n", 1)

	XCLI(t, "create -f /dirs/d1/file/f1$details -d hello", "", "",
		`There was an error parsing "/": path '': unexpected character 'h'.`+"\n", 1).
		ExpectCount(clog, "Request: ", 0)

	XCLI(t, "create -f /dirs/d1/file/f1 -m -d hello", "", "",
		`There was an error parsing "/": path '': unexpected character 'h'.`+"\n", 1).
		ExpectCount(clog, "Request: ", 0)

	XCLI(t, "create -r -f /dirs/d1/file/f1$details --set name=foo", "", "",
		`The targeted entity (/dirs) cannot be found. Unknown Group type: dirs.
`, 1).
		ExpectCount(clog, "Request: ", 1).
		ExpectCount(clog, "^ PUT ", 1)

	XCLI(t, "create -r -f /dirs/d1/file/f1 -m --set name=foo", "", "",
		`The targeted entity (/dirs) cannot be found. Unknown Group type: dirs.
`, 1).
		ExpectCount(clog, "Request: ", 1).
		ExpectCount(clog, "^ PUT ", 1)

	// Now define the model and create stuff
	XCLI(t, "model resource create files:file -g dirs:dir", "", "", "", 0)

	XCLI(t, `create dirs/d1`, "", "", "", 0).
		ExpectCount(clog, "Request: ", 3).
		ExpectCount(clog, "^ GET.*model\n", 1).
		ExpectCount(clog, "^ GET.*d1\n", 1).
		ExpectCount(clog, "^ PATCH.*d1\n", 1)

	XCLI(t, `create dirs/d1`, "", "", `"/dirs/d1" already exists.`+"\n", 1).
		ExpectCount(clog, "Request: ", 2).
		ExpectCount(clog, "^ GET.*model\n", 1).
		ExpectCount(clog, "^ GET.*d1\n", 1)

	XCLI(t, `create -f dirs/d1`, "", "", "", 0).
		ExpectCount(clog, "Request: ", 1).
		ExpectCount(clog, "^ PATCH.*d1\n", 1)

	XCLI(t, `create -f dirs/d1 --set name=foo`, "", "", "", 0).
		ExpectCount(clog, "Request: ", 2).
		ExpectCount(clog, "^ GET.*d1\n", 1).
		ExpectCount(clog, "^ PATCH.*d1\n", 1)

	XCLI(t, `create -r -f dirs/d1 --set name=foo`, "", "", "", 0).
		ExpectCount(clog, "Request: ", 1).
		ExpectCount(clog, "^ PUT.*d1\n", 1)

	XCLI(t, `update -f dirs/d1`, "", "", "", 0).
		ExpectCount(clog, "Request: ", 1).
		ExpectCount(clog, "^ PATCH.*d1\n", 1)

	XCLI(t, `update -f dirs/d1 -d '{"name":"bar"}'`, "", "", "", 0).
		ExpectCount(clog, "Request: ", 1).
		ExpectCount(clog, "^ PATCH.*d1\n", 1)

	XCLI(t, `update -r -f dirs/d1 --set name=foo`, "", "", "", 0).
		ExpectCount(clog, "Request: ", 1).
		ExpectCount(clog, "^ PUT.*d1\n", 1)

	XCLI(t, `upsert -f dirs/d1`, "", "", "", 0).
		ExpectCount(clog, "Request: ", 1).
		ExpectCount(clog, "^ PATCH.*d1\n", 1)

	XCLI(t, `upsert -f dirs/d1 --set description=cool`, "", "", "", 0).
		ExpectCount(clog, "Request: ", 2).
		ExpectCount(clog, "^ GET.*d1\n", 1).
		ExpectCount(clog, "^ PATCH.*d1\n", 1)

	XCLI(t, `upsert -r -f dirs/d1 --set description=cool`, "", "", "", 0).
		ExpectCount(clog, "Request: ", 1).
		ExpectCount(clog, "^ PUT.*d1\n", 1)
}

func TestXRConformRunGroups(t *testing.T) {
	XCLI(t,
		"conform -d2 --run sniff --run groups,resources --run sniff "+
			"http://localhost:8282/conform",
		"",
		`PASS: http://localhost:8282/conform (skip:4)
├─ PASS: Sniff
├─ SKIP: Groups (skip:2)
└─ SKIP: Resources (skip:2)
Pass: 54   Fail: 0   Warn: 0   Skip: 4
`, "", 0)
}

func TestXRConformRunAllBeforeSniff(t *testing.T) {
	XCLI(t,
		"conform -d2 --run all --run sniff "+
			"http://localhost:8282/conform",
		"",
		`PASS: http://localhost:8282/conform (skip:6)
├─ PASS: Sniff
├─ PASS: Model
├─ PASS: Capabilities (skip:1)
├─ PASS: Registry
├─ SKIP: Groups (skip:1)
├─ SKIP: Resources (skip:2)
├─ SKIP: Filter (skip:1)
├─ SKIP: Mutations (skip:1)
└─ PASS: Sniff
Pass: 63   Fail: 0   Warn: 0   Skip: 6
`, "", 0)
}

func TestXRConformRunAllAfterSniff(t *testing.T) {
	XCLI(t,
		"conform -d2 --run sniff --run all "+
			"http://localhost:8282/conform",
		"",
		`PASS: http://localhost:8282/conform (skip:6)
├─ PASS: Sniff
├─ PASS: Sniff
├─ PASS: Model
├─ PASS: Capabilities (skip:1)
├─ PASS: Registry
├─ SKIP: Groups (skip:1)
├─ SKIP: Resources (skip:2)
├─ SKIP: Filter (skip:1)
└─ SKIP: Mutations (skip:1)
Pass: 63   Fail: 0   Warn: 0   Skip: 6
`, "", 0)
}

func TestXRConformFilter(t *testing.T) {
	const target = "http://localhost:8181"
	tests := []struct {
		name    string
		flags   string
		groups  string
		count   int
		query   string
		options string
		output  string
	}{
		{
			name:   "literal null ID",
			flags:  `["filter"]`,
			groups: `{"null":{},"z@":{}}`,
			count:  2,
			query:  "NULL",
			output: `PASS: http://localhost:8181 (skip:4)
├─ PASS: Sniff
├─ PASS: Model
├─ PASS: Capabilities (skip:1)
├─ PASS: Registry
├─ PASS: Groups
├─ SKIP: Resources (skip:2)
├─ PASS: Filter
└─ SKIP: Mutations (skip:1)
Pass: 98   Fail: 0   Warn: 0   Skip: 4
`,
		},
		{
			name:    "escaped ID and repeated all selection",
			flags:   `["filter"]`,
			groups:  `{"z@":{},"zz":{}}`,
			count:   2,
			query:   "z%40",
			options: "--run all --run all",
			output: `PASS: http://localhost:8181 (skip:4)
├─ PASS: Sniff
├─ PASS: Model
├─ PASS: Capabilities (skip:1)
├─ PASS: Registry
├─ PASS: Groups
├─ SKIP: Resources (skip:2)
├─ PASS: Filter
└─ SKIP: Mutations (skip:1)
Pass: 98   Fail: 0   Warn: 0   Skip: 4
`,
		},
		{
			// Groups exist, so only the capability gate prevents probes.
			name:    "filter not advertised",
			flags:   `[]`,
			groups:  `{"null":{},"z@":{}}`,
			count:   2,
			options: "--skips",
			output: `PASS: http://localhost:8181 (skip:5)
├─ PASS: Sniff
├─ PASS: Model
├─ PASS: Capabilities (skip:1)
│  ├─ PASS: Retrieving capabilities
│  ├─ PASS: capabilities.available MUST include "capabilities"
│  ├─ PASS: capabilities.available MUST include "entities"
│  ├─ PASS: capabilities.available MUST include "model"
│  ├─ PASS: capabilities.available.entities MUST NOT be "mutable"
│  ├─ PASS: GET /capabilities
│  ├─ PASS: Parsing capabilities MUST work
│  ├─ PASS: GET /
│  ├─ PASS: 'GET /' MUST NOT include 'capabilities' attribute
│  ├─ SKIP: Testing ?inline=capabilities (skip:1)
│  │  └─ ?inline not supported
│  └─ PASS: Parsing Capabilities MUST work
├─ PASS: Registry
├─ PASS: Groups
├─ SKIP: Resources (skip:2)
│  ├─ PASS: Groups (cached)
│  ├─ SKIP: Group Type: widgets (skip:1)
│  │  └─ No Resource Types defined - skipping
│  └─ No instances found - skipping
├─ SKIP: Filter (skip:1)
│  ├─ PASS: Capabilities (cached)
│  └─ ?filter not supported - skipping
└─ SKIP: Mutations (skip:1)
   └─ Mutation tests require --allow-mutations - skipping
Pass: 85   Fail: 0   Warn: 0   Skip: 5
`,
		},
		{
			// Filtering is advertised, but the collection has no groups.
			name:    "empty modeled collection",
			flags:   `["filter"]`,
			groups:  `{}`,
			options: "--run all --skips",
			output: `PASS: http://localhost:8181 (skip:5)
├─ PASS: Sniff
├─ PASS: Model
├─ PASS: Capabilities (skip:1)
│  ├─ PASS: Retrieving capabilities
│  ├─ PASS: capabilities.available MUST include "capabilities"
│  ├─ PASS: capabilities.available MUST include "entities"
│  ├─ PASS: capabilities.available MUST include "model"
│  ├─ PASS: capabilities.available.entities MUST NOT be "mutable"
│  ├─ PASS: GET /capabilities
│  ├─ PASS: Parsing capabilities MUST work
│  ├─ PASS: GET /
│  ├─ PASS: 'GET /' MUST NOT include 'capabilities' attribute
│  ├─ SKIP: Testing ?inline=capabilities (skip:1)
│  │  └─ ?inline not supported
│  └─ PASS: Parsing Capabilities MUST work
├─ PASS: Registry
├─ PASS: Groups (skip:1)
│  ├─ PASS: Model (cached)
│  ├─ PASS: Capabilities (cached)
│  ├─ PASS: Registry (cached)
│  ├─ PASS: GET /widgets
│  └─ SKIP: GroupType: widgets (skip:1)
│     └─ No Group instances defined - skipping
├─ SKIP: Resources (skip:1)
│  ├─ PASS: Groups (cached)
│  └─ No eligible Group Types found - skipping
├─ SKIP: Filter (skip:1)
│  ├─ PASS: Capabilities (cached)
│  ├─ PASS: Groups (cached)
│  └─ No eligible Group Types found - skipping
└─ SKIP: Mutations (skip:1)
   └─ Mutation tests require --allow-mutations - skipping
Pass: 67   Fail: 0   Warn: 0   Skip: 5
`,
		},
	}

	for _, test := range tests {
		t.Logf("Test: %s", test.name)

		func() {
			reg := NewRegistry("TestXRConformFilter")
			defer PassDeleteReg(t, reg)

			XHTTP(t, reg, "PUT", "/", fmt.Sprintf(`{
  "capabilities": {
    "available": {
      "capabilities": {"mutable": true},
      "entities": {"mutable": true},
      "model": {"mutable": false}
    },
    "flags": %s
  },
  "modelsource": {
    "groups": {
      "widgets": {
        "singular": "widget"
      }
    }
  },
  "widgets": %s
}`, test.flags, test.groups), 200, fmt.Sprintf(`{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestXRConformFilter",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 2,
  "createdat": "2026-10-01T12:00:00Z",
  "modifiedat": "2026-10-01T12:00:01Z",

  "widgetsurl": "http://localhost:8181/widgets",
  "widgetscount": %d
}
`, test.count))

			cliResult := XCLI(t, "conform "+test.options+" -d2 -vvv "+
				target, "", test.output, "*", 0)
			if test.query == "" {
				XEqual(t, "Filter requests",
					strings.Count(cliResult.Stderr, "?filter="), 0)
			} else {
				for _, query := range []string{test.query, "null"} {
					request := "Request: GET " + target +
						"/widgets?filter=widgetid=" + query
					XEqual(t, request,
						strings.Count(cliResult.Stderr, request), 1)
				}
				XEqual(t, "Filter requests",
					strings.Count(cliResult.Stderr, "?filter="), 2)
			}

			if test.query == "z%40" {
				XEqual(t, "Unescaped filter",
					strings.Count(cliResult.Stderr, "filter=widgetid=z@"), 0)
				const expected = `{
  "z@": {
    "widgetid": "z@",
    "self": "http://localhost:8181/widgets/z@",
    "xid": "/widgets/z@",
    "epoch": 1,
    "createdat": "2026-10-01T12:00:00Z",
    "modifiedat": "2026-10-01T12:00:00Z"
  }
}
`
				// Filter strings compare case-insensitively, unlike URL IDs.
				XHTTP(t, reg, "GET", "/widgets?filter=widgetid=z%40",
					"", 200, expected)
				XHTTP(t, reg, "GET", "/widgets?filter=widgetid=Z%40",
					"", 200, expected)
			}

			if test.count == 0 {
				XCLI(t, "conform --output json --run all "+target, "",
					expectedOutput(t,
						"files/conform-output/all-filter-empty.json"),
					"", 0)
			}
		}()
	}
}

func TestXRConformFilterResponses(t *testing.T) {
	const path = "/TestXRConformFilterResponses"
	const target = "http://localhost:8282" + path
	const capabilities = `{
  "available": {
    "capabilities": {"mutable": true},
    "entities": {"mutable": true},
    "model": {"mutable": false}
  },
  "flags": ["filter"]
}`
	const model = `{
  "groups": {
    "widgets": {"plural":"widgets","singular":"widget"}
  }
}`
	const groups = `{"null":{},"z@":{}}`
	const root = `{
  "specversion": "$SPECVERSION",
  "registryid": "TestXRConformFilterResponses",
  "self": "http://localhost:8282/TestXRConformFilterResponses/",
  "xid": "/",
  "epoch": 1,
  "createdat": "2026-01-01T00:00:00Z",
  "modifiedat": "2026-01-01T00:00:00Z",
  "widgetscount": 2,
  "widgetsurl": "http://localhost:8282/TestXRConformFilterResponses/widgets"
}`
	const group = `{
  "widgetid": "null",
  "self": "http://localhost:8282/TestXRConformFilterResponses/widgets/null",
  "xid": "/widgets/null",
  "epoch": 1,
  "createdat": "2026-01-01T00:00:00Z",
  "modifiedat": "2026-01-01T00:00:00Z"
}`
	tests := []struct {
		name     string
		code     int
		match    string
		absent   string
		failfast bool
		output   string
	}{
		{
			// Advertised filtering is deliberately ignored for both probes.
			name:   "advertised filter ignored",
			code:   200,
			match:  groups,
			absent: groups,
			output: `FAIL: http://localhost:8282/TestXRConformFilterResponses (skip:4)
├─ PASS: Sniff
├─ PASS: Model
├─ PASS: Capabilities (skip:1)
├─ PASS: Registry
├─ PASS: Groups
├─ SKIP: Resources (skip:2)
├─ FAIL: Filter
│  ├─ PASS: Capabilities (cached)
│  ├─ PASS: Groups (cached)
│  ├─ PASS: GET /widgets?filter=widgetid=NULL
│  ├─ FAIL: 'GET /widgets?filter=widgetid=NULL' MUST return exactly Group "null"
│  │  ├─ Exp([]string): [
│  │  │    "null"
│  │  │  ]
│  │  ├─ Got([]string): [
│  │  │    "null",
│  │  │    "z@"
│  │  │  ]
│  │  └─ Diff(exp/got): diff Exp Got
│  │     --- Exp
│  │     +++ Got
│  │     @@ -1,3 +1,4 @@
│  │      [
│  │     -  "null"
│  │     +  "null",
│  │     +  "z@"
│  │      ]
│  │     \ No newline at end of file
│  │$SPACE$SPACE$SPACE$SPACE$SPACE
│  ├─ PASS: 'GET /widgets?filter=widgetid=NULL' Group "null" MUST NOT be nil
│  ├─ PASS: GET /widgets?filter=widgetid=null
│  └─ FAIL: 'GET /widgets?filter=widgetid=null' MUST return an empty collection
│     ├─ Exp(int): 0
│     └─ Got(int): 2
└─ SKIP: Mutations (skip:1)
Pass: 94   Fail: 4   Warn: 0   Skip: 4
`,
		},
		{
			name:   "invalid JSON for both probes",
			code:   200,
			match:  "not-json\n",
			absent: "not-json\n",
			output: `FAIL: http://localhost:8282/TestXRConformFilterResponses (skip:4)
├─ PASS: Sniff
├─ PASS: Model
├─ PASS: Capabilities (skip:1)
├─ PASS: Registry
├─ PASS: Groups
├─ SKIP: Resources (skip:2)
├─ FAIL: Filter
│  ├─ PASS: Capabilities (cached)
│  ├─ PASS: Groups (cached)
│  ├─ FAIL: GET /widgets?filter=widgetid=NULL
│  │  ├─ HTTP status: 200 OK
│  │  ├─ HTTP body: not-json
` + "│  │  │  \n" + `│  │  ├─ PASS: 'GET /widgets?filter=widgetid=NULL' MUST return 200
│  │  ├─ PASS: 'GET /widgets?filter=widgetid=NULL' MUST return a non-empty
│  │  │        body
│  │  └─ FAIL: 'GET /widgets?filter=widgetid=NULL' MUST return a JSON body
│  └─ FAIL: GET /widgets?filter=widgetid=null
│     ├─ HTTP status: 200 OK
│     ├─ HTTP body: not-json
` + "│     │  \n" + `│     ├─ PASS: 'GET /widgets?filter=widgetid=null' MUST return 200
│     ├─ PASS: 'GET /widgets?filter=widgetid=null' MUST return a non-empty
│     │        body
│     └─ FAIL: 'GET /widgets?filter=widgetid=null' MUST return a JSON body
└─ SKIP: Mutations (skip:1)
Pass: 89   Fail: 6   Warn: 0   Skip: 4
`,
		},
		{
			name:   "HTTP error with null body",
			code:   500,
			match:  "null",
			absent: "{}",
			output: `FAIL: http://localhost:8282/TestXRConformFilterResponses (skip:4)
├─ PASS: Sniff
├─ PASS: Model
├─ PASS: Capabilities (skip:1)
├─ PASS: Registry
├─ PASS: Groups
├─ SKIP: Resources (skip:2)
├─ FAIL: Filter
│  ├─ PASS: Capabilities (cached)
│  ├─ PASS: Groups (cached)
│  ├─ FAIL: GET /widgets?filter=widgetid=NULL
│  │  ├─ HTTP error: There was an error talking to the server
│  │  │  (http://localhost:8282/TestXRConformFilterResponses/widgets?filter=wid
│  │  │  getid=NULL): null.
│  │  ├─ HTTP status: 500 Internal Server Error
│  │  ├─ HTTP body: null
│  │  ├─ Unexpected error: There was an error talking to the server
│  │  │  (http://localhost:8282/TestXRConformFilterResponses/widgets?filter=wid
│  │  │  getid=NULL): null.
│  │  └─ FAIL: GET /widgets?filter=widgetid=NULL
│  ├─ PASS: GET /widgets?filter=widgetid=null
│  └─ PASS: 'GET /widgets?filter=widgetid=null' MUST return an empty
│           collection
└─ SKIP: Mutations (skip:1)
Pass: 90   Fail: 4   Warn: 0   Skip: 4
`,
		},
		{
			name:     "failfast after malformed matching response",
			code:     200,
			match:    "not-json\n",
			absent:   "{}",
			failfast: true,
			output: `FAIL: http://localhost:8282/TestXRConformFilterResponses (skip:3)
├─ PASS: Sniff
├─ PASS: Model
├─ PASS: Capabilities (skip:1)
├─ PASS: Registry
├─ PASS: Groups
├─ SKIP: Resources (skip:2)
└─ FAIL: Filter
   ├─ PASS: Capabilities (cached)
   ├─ PASS: Groups (cached)
   └─ FAIL: GET /widgets?filter=widgetid=NULL
      ├─ HTTP status: 200 OK
      ├─ HTTP body: not-json
` + "      │  \n" + `      ├─ PASS: 'GET /widgets?filter=widgetid=NULL' MUST return 200
      ├─ PASS: 'GET /widgets?filter=widgetid=NULL' MUST return a non-empty
      │        body
      └─ FAIL: 'GET /widgets?filter=widgetid=NULL' MUST return a JSON body
Pass: 87   Fail: 4   Warn: 0   Skip: 3
`,
		},
	}

	for _, test := range tests {
		t.Logf("Test: %s", test.name)

		FileServer.SetOutput(t, path+"/", 200, root)
		FileServer.SetOutput(t, path+"/model", 200, model)
		FileServer.SetOutput(t, path+"/capabilities", 200, capabilities)
		FileServer.SetOutput(t, path+"/widgets", 200, groups)
		FileServer.SetOutput(t, path+"/widgets/null", 200, group)
		FileServer.SetOutput(t, path+"/widgets?filter=widgetid=NULL",
			test.code, test.match)
		FileServer.SetOutput(t, path+"/widgets?filter=widgetid=null",
			200, test.absent)

		options := ""
		if test.failfast {
			options = "--failfast "
		}
		XCLI(t, "conform "+options+"-d2 "+target, "",
			substituteOutput(test.output), "", 1)
	}

	// Keep the existing nil-capabilities skip contract until discovery changes.
	FileServer.SetOutput(t, path+"/", 200, `{
  "specversion": "$SPECVERSION",
  "registryid": "TestXRConformFilterResponses",
  "self": "http://localhost:8282/TestXRConformFilterResponses/",
  "xid": "/",
  "epoch": 1,
  "createdat": "2026-01-01T00:00:00Z",
  "modifiedat": "2026-01-01T00:00:00Z"
}`)
	FileServer.SetOutput(t, path+"/model", 200, "{}")
	FileServer.SetOutput(t, path+"/capabilities", 200, "null")
	cliResult := XCLI(t, "conform --run all --skips -d2 -vvv "+target,
		"", substituteOutput(`PASS: http://localhost:8282/TestXRConformFilterResponses (skip:10)
├─ PASS: Sniff
├─ PASS: Model
├─ SKIP: Capabilities (skip:1)
│  ├─ PASS: Retrieving capabilities
│  └─ No capabilities found - skipping
├─ PASS: Registry (skip:2)
│  ├─ PASS: Model (cached)
│  ├─ SKIP: Capabilities (cached)
│  ├─ PASS: GET /
│  ├─ PASS: "specversion" (`+SPECVERSION+`) MUST > "1.0"
│  ├─ PASS: "registryid" (TestXRConformFilterResponses) MUST != ""
│  ├─ PASS: "self" (http://localhost:8282/TestXRConformFilterResponses/) MUST
│  │        != ""
│  ├─ SKIP: "shortself" - Capabilities not available
│  ├─ PASS: "xid" (/) MUST = "/"
│  ├─ PASS: "epoch" (1) MUST >= 0
│  ├─ PASS: "name" MAY be present, and is absent
│  ├─ PASS: "description" MAY be present, and is absent
│  ├─ PASS: "documentation" MAY be present, and is absent
│  ├─ PASS: "icon" MUST != "" (if present), and is absent
│  ├─ PASS: "labels" MAY be present, and is absent
│  ├─ PASS: "createdat" (2026-01-01T00:00:00Z) MUST = "<timestamp>"
│  ├─ PASS: "modifiedat" (2026-01-01T00:00:00Z) MUST = "<timestamp>"
│  ├─ PASS: "capabilities" MUST NOT be present, and isn't
│  ├─ PASS: "model" MUST NOT be present, and isn't
│  └─ PASS: "modelsource" MUST NOT be present, and isn't
├─ SKIP: Groups (skip:2)
│  ├─ PASS: Model (cached)
│  ├─ SKIP: Capabilities (cached)
│  ├─ PASS: Registry (cached)
│  └─ No Group Types defined - skipping
├─ SKIP: Resources (skip:2)
│  ├─ SKIP: Groups (cached)
│  └─ No eligible Group Types found - skipping
├─ SKIP: Filter (skip:2)
│  ├─ SKIP: Capabilities (cached)
│  └─ No capabilities found - skipping
└─ SKIP: Mutations (skip:1)
   └─ Mutation tests require --allow-mutations - skipping
Pass: 38   Fail: 0   Warn: 0   Skip: 10
`), "*", 0)
	XEqual(t, "Filter requests",
		strings.Count(cliResult.Stderr, "?filter="), 0)
}

func TestXRConformAllGroupResources(t *testing.T) {
	reg := NewRegistry("TestXRConformAllGroupResources")
	defer PassDeleteReg(t, reg)

	XHTTP(t, reg, "PUT", "/", `{
  "modelsource": {
    "groups": {
      "zgroups": {
        "singular": "zgroup",
        "resources": {
          "zresources": { "singular": "zresource" },
          "aresources": { "singular": "aresource" }
        }
      },
      "mgroups": { "singular": "mgroup" },
      "ngroups": { "singular": "ngroup" },
      "agroups": {
        "singular": "agroup",
        "resources": {
          "yresources": { "singular": "yresource" },
          "mresources": { "singular": "mresource" },
          "bresources": { "singular": "bresource" }
        }
      }
    }
  },
  "zgroups": {
    "zg1": {
      "zresources": { "zr1": { "versionid": "v1" } },
      "aresources": { "ar1": { "versionid": "v1" } }
    }
  },
  "ngroups": { "ng1": {} },
  "agroups": {
    "ag2": {},
    "ag1": {
      "yresources": { "yr1": { "versionid": "v1" } },
      "bresources": {
        "br2": { "versionid": "v1" },
        "br1": { "versionid": "v1" }
      }
    }
  }
}`, 200, "*")

	const target = "http://localhost:8181"
	XCLI(t, "conform --run groups --run resources --skips -d0 "+target, "",
		`PASS: http://localhost:8181 (skip:3)
├─ PASS: Groups (skip:1)
│  ├─ PASS: Model
│  │  ├─ PASS: Sniff
│  │  │  └─ PASS: GET /
│  │  │     ├─ PASS: 'GET /' MUST return 200
│  │  │     ├─ PASS: 'GET /' MUST return a non-empty body
│  │  │     └─ PASS: 'GET /' MUST return a JSON body
│  │  ├─ PASS: GET /model
│  │  │  ├─ PASS: 'GET /model' MUST return 200
│  │  │  ├─ PASS: 'GET /model' MUST return a non-empty body
│  │  │  └─ PASS: 'GET /model' MUST return a JSON body
│  │  ├─ PASS: Parsing model MUST work
│  │  └─ PASS: Verifying model MUST work
│  ├─ PASS: Capabilities
│  │  ├─ PASS: Retrieving capabilities
│  │  ├─ PASS: capabilities.available MUST include "capabilities"
│  │  ├─ PASS: capabilities.available MUST include "entities"
│  │  ├─ PASS: capabilities.available MUST include "model"
│  │  ├─ PASS: capabilities.available.entities MUST NOT be "mutable"
│  │  ├─ PASS: GET /capabilities
│  │  │  ├─ PASS: 'GET /capabilities' MUST return 200
│  │  │  ├─ PASS: 'GET /capabilities' MUST return a non-empty body
│  │  │  └─ PASS: 'GET /capabilities' MUST return a JSON body
│  │  ├─ PASS: Parsing capabilities MUST work
│  │  ├─ PASS: GET /
│  │  │  ├─ PASS: 'GET /' MUST return 200
│  │  │  ├─ PASS: 'GET /' MUST return a non-empty body
│  │  │  └─ PASS: 'GET /' MUST return a JSON body
│  │  ├─ PASS: 'GET /' MUST NOT include 'capabilities' attribute
│  │  ├─ PASS: Testing ?inline=capabilities
│  │  │  ├─ PASS: GET /?inline=capabilities
│  │  │  │  ├─ PASS: 'GET /?inline=capabilities' MUST return 200
│  │  │  │  ├─ PASS: 'GET /?inline=capabilities' MUST return a non-empty body
│  │  │  │  └─ PASS: 'GET /?inline=capabilities' MUST return a JSON body
│  │  │  ├─ PASS: "capabilities" MUST be present
│  │  │  └─ PASS: /capabilities MUST = ?inline=capabilities
│  │  └─ PASS: Parsing Capabilities MUST work
│  ├─ PASS: Registry
│  │  ├─ PASS: Model (cached)
│  │  ├─ PASS: Capabilities (cached)
│  │  ├─ PASS: GET /
│  │  │  ├─ PASS: 'GET /' MUST return 200
│  │  │  ├─ PASS: 'GET /' MUST return a non-empty body
│  │  │  └─ PASS: 'GET /' MUST return a JSON body
│  │  ├─ PASS: "specversion" (`+SPECVERSION+`) MUST > "1.0"
│  │  ├─ PASS: "registryid" (TestXRConformAllGroupResources) MUST != ""
│  │  ├─ PASS: "self" (http://localhost:8181/) MUST != ""
│  │  ├─ PASS: "shortself" MUST NOT be present, and isn't
│  │  ├─ PASS: "xid" (/) MUST = "/"
│  │  ├─ PASS: "epoch" (2) MUST >= 0
│  │  ├─ PASS: "name" MAY be present, and is absent
│  │  ├─ PASS: "description" MAY be present, and is absent
│  │  ├─ PASS: "documentation" MAY be present, and is absent
│  │  ├─ PASS: "icon" MUST != "" (if present), and is absent
│  │  ├─ PASS: "labels" MAY be present, and is absent
│  │  ├─ PASS: "createdat" (2026-12-31T16:43:55.620553848Z) MUST =
│  │  │        "<timestamp>"
│  │  ├─ PASS: "modifiedat" (2026-12-31T16:43:55.620994526Z) MUST =
│  │  │        "<timestamp>"
│  │  ├─ PASS: "capabilities" MUST NOT be present, and isn't
│  │  ├─ PASS: "model" MUST NOT be present, and isn't
│  │  ├─ PASS: "modelsource" MUST NOT be present, and isn't
│  │  ├─ PASS: "agroupscount" MUST be present
│  │  ├─ PASS: "agroupsurl" (http://localhost:8181/agroups) MUST =
│  │  │        "http://localhost:8181/agroups"
│  │  ├─ PASS: "mgroupscount" MUST be present
│  │  ├─ PASS: "mgroupsurl" (http://localhost:8181/mgroups) MUST =
│  │  │        "http://localhost:8181/mgroups"
│  │  ├─ PASS: "ngroupscount" MUST be present
│  │  ├─ PASS: "ngroupsurl" (http://localhost:8181/ngroups) MUST =
│  │  │        "http://localhost:8181/ngroups"
│  │  ├─ PASS: "zgroupscount" MUST be present
│  │  └─ PASS: "zgroupsurl" (http://localhost:8181/zgroups) MUST =
│  │           "http://localhost:8181/zgroups"
│  ├─ PASS: GET /agroups
│  │  ├─ PASS: 'GET /agroups' MUST return 200
│  │  ├─ PASS: 'GET /agroups' MUST return a non-empty body
│  │  └─ PASS: 'GET /agroups' MUST return a JSON body
│  ├─ PASS: GroupType: agroups
│  │  ├─ PASS: "ag1" MUST match "^[a-zA-Z0-9_][a-zA-Z0-9-\\._~:@]{0,127}$"
│  │  ├─ PASS: Value of "ag1" MUST NOT be nil
│  │  └─ PASS: Group: ag1
│  │     ├─ PASS: GET /agroups/ag1
│  │     │  ├─ PASS: 'GET /agroups/ag1' MUST return 200
│  │     │  ├─ PASS: 'GET /agroups/ag1' MUST return a non-empty body
│  │     │  └─ PASS: 'GET /agroups/ag1' MUST return a JSON body
│  │     ├─ PASS: "agroupid" (ag1) MUST = "ag1"
│  │     ├─ PASS: "self" (http://localhost:8181/agroups/ag1) MUST =
│  │     │        "http://localhost:8181/agroups/ag1"
│  │     ├─ PASS: "xid" (/agroups/ag1) MUST = "/agroups/ag1"
│  │     ├─ PASS: "epoch" (1) MUST >= 0
│  │     ├─ PASS: "name" MAY be present, and is absent
│  │     ├─ PASS: "description" MAY be present, and is absent
│  │     ├─ PASS: "documentation" MAY be present, and is absent
│  │     ├─ PASS: "icon" MUST != "" (if present), and is absent
│  │     ├─ PASS: "labels" MAY be present, and is absent
│  │     ├─ PASS: "createdat" (2026-12-31T16:43:55.620994526Z) MUST =
│  │     │        "<timestamp>"
│  │     └─ PASS: "modifiedat" (2026-12-31T16:43:55.620994526Z) MUST =
│  │              "<timestamp>"
│  ├─ PASS: GET /mgroups
│  │  ├─ PASS: 'GET /mgroups' MUST return 200
│  │  ├─ PASS: 'GET /mgroups' MUST return a non-empty body
│  │  └─ PASS: 'GET /mgroups' MUST return a JSON body
│  ├─ SKIP: GroupType: mgroups (skip:1)
│  │  └─ No Group instances defined - skipping
│  ├─ PASS: GET /ngroups
│  │  ├─ PASS: 'GET /ngroups' MUST return 200
│  │  ├─ PASS: 'GET /ngroups' MUST return a non-empty body
│  │  └─ PASS: 'GET /ngroups' MUST return a JSON body
│  ├─ PASS: GroupType: ngroups
│  │  ├─ PASS: "ng1" MUST match "^[a-zA-Z0-9_][a-zA-Z0-9-\\._~:@]{0,127}$"
│  │  ├─ PASS: Value of "ng1" MUST NOT be nil
│  │  └─ PASS: Group: ng1
│  │     ├─ PASS: GET /ngroups/ng1
│  │     │  ├─ PASS: 'GET /ngroups/ng1' MUST return 200
│  │     │  ├─ PASS: 'GET /ngroups/ng1' MUST return a non-empty body
│  │     │  └─ PASS: 'GET /ngroups/ng1' MUST return a JSON body
│  │     ├─ PASS: "ngroupid" (ng1) MUST = "ng1"
│  │     ├─ PASS: "self" (http://localhost:8181/ngroups/ng1) MUST =
│  │     │        "http://localhost:8181/ngroups/ng1"
│  │     ├─ PASS: "xid" (/ngroups/ng1) MUST = "/ngroups/ng1"
│  │     ├─ PASS: "epoch" (1) MUST >= 0
│  │     ├─ PASS: "name" MAY be present, and is absent
│  │     ├─ PASS: "description" MAY be present, and is absent
│  │     ├─ PASS: "documentation" MAY be present, and is absent
│  │     ├─ PASS: "icon" MUST != "" (if present), and is absent
│  │     ├─ PASS: "labels" MAY be present, and is absent
│  │     ├─ PASS: "createdat" (2026-12-31T16:43:55.620994526Z) MUST =
│  │     │        "<timestamp>"
│  │     └─ PASS: "modifiedat" (2026-12-31T16:43:55.620994526Z) MUST =
│  │              "<timestamp>"
│  ├─ PASS: GET /zgroups
│  │  ├─ PASS: 'GET /zgroups' MUST return 200
│  │  ├─ PASS: 'GET /zgroups' MUST return a non-empty body
│  │  └─ PASS: 'GET /zgroups' MUST return a JSON body
│  └─ PASS: GroupType: zgroups
│     ├─ PASS: "zg1" MUST match "^[a-zA-Z0-9_][a-zA-Z0-9-\\._~:@]{0,127}$"
│     ├─ PASS: Value of "zg1" MUST NOT be nil
│     └─ PASS: Group: zg1
│        ├─ PASS: GET /zgroups/zg1
│        │  ├─ PASS: 'GET /zgroups/zg1' MUST return 200
│        │  ├─ PASS: 'GET /zgroups/zg1' MUST return a non-empty body
│        │  └─ PASS: 'GET /zgroups/zg1' MUST return a JSON body
│        ├─ PASS: "zgroupid" (zg1) MUST = "zg1"
│        ├─ PASS: "self" (http://localhost:8181/zgroups/zg1) MUST =
│        │        "http://localhost:8181/zgroups/zg1"
│        ├─ PASS: "xid" (/zgroups/zg1) MUST = "/zgroups/zg1"
│        ├─ PASS: "epoch" (1) MUST >= 0
│        ├─ PASS: "name" MAY be present, and is absent
│        ├─ PASS: "description" MAY be present, and is absent
│        ├─ PASS: "documentation" MAY be present, and is absent
│        ├─ PASS: "icon" MUST != "" (if present), and is absent
│        ├─ PASS: "labels" MAY be present, and is absent
│        ├─ PASS: "createdat" (2026-12-31T16:43:55.620994526Z) MUST =
│        │        "<timestamp>"
│        └─ PASS: "modifiedat" (2026-12-31T16:43:55.620994526Z) MUST =
│                 "<timestamp>"
└─ PASS: Resources (skip:2)
   ├─ PASS: Groups (cached)
   ├─ PASS: Group Type: agroups (skip:1)
   │  ├─ PASS: Resource Type: bresources
   │  │  ├─ PASS: GET /agroups/ag1/bresources
   │  │  │  ├─ PASS: 'GET /agroups/ag1/bresources' MUST return 200
   │  │  │  ├─ PASS: 'GET /agroups/ag1/bresources' MUST return a non-empty
   │  │  │  │        body
   │  │  │  └─ PASS: 'GET /agroups/ag1/bresources' MUST return a JSON body
   │  │  ├─ PASS: "br1" MUST match "^[a-zA-Z0-9_][a-zA-Z0-9-\\._~:@]{0,127}$"
   │  │  ├─ PASS: Value of "br1" MUST NOT be nil
   │  │  └─ PASS: Resource: br1
   │  │     ├─ PASS: GET /agroups/ag1/bresources/br1$details
   │  │     │  ├─ PASS: 'GET /agroups/ag1/bresources/br1$details' MUST return
   │  │     │  │        200
   │  │     │  ├─ PASS: 'GET /agroups/ag1/bresources/br1$details' MUST return a
   │  │     │  │        non-empty body
   │  │     │  └─ PASS: 'GET /agroups/ag1/bresources/br1$details' MUST return a
   │  │     │           JSON body
   │  │     ├─ PASS: "bresourceid" (br1) MUST = "br1"
   │  │     ├─ PASS: "self"
   │  │     │        (http://localhost:8181/agroups/ag1/bresources/br1$details)
   │  │     │        MUST >=
   │  │     │        "http://localhost:8181/agroups/ag1/bresources/br1"
   │  │     ├─ PASS: "xid" (/agroups/ag1/bresources/br1) MUST =
   │  │     │        "/agroups/ag1/bresources/br1"
   │  │     ├─ PASS: "epoch" (1) MUST >= 0
   │  │     ├─ PASS: "name" MAY be present, and is absent
   │  │     ├─ PASS: "description" MAY be present, and is absent
   │  │     ├─ PASS: "documentation" MAY be present, and is absent
   │  │     ├─ PASS: "icon" MUST != "" (if present), and is absent
   │  │     ├─ PASS: "labels" MAY be present, and is absent
   │  │     ├─ PASS: "createdat" (2026-12-31T16:43:55.620994526Z) MUST =
   │  │     │        "<timestamp>"
   │  │     └─ PASS: "modifiedat" (2026-12-31T16:43:55.620994526Z) MUST =
   │  │              "<timestamp>"
   │  ├─ SKIP: Resource Type: mresources (skip:1)
   │  │  ├─ PASS: GET /agroups/ag1/mresources
   │  │  │  ├─ PASS: 'GET /agroups/ag1/mresources' MUST return 200
   │  │  │  ├─ PASS: 'GET /agroups/ag1/mresources' MUST return a non-empty
   │  │  │  │        body
   │  │  │  └─ PASS: 'GET /agroups/ag1/mresources' MUST return a JSON body
   │  │  └─ No Resource instances defined - skipping
   │  └─ PASS: Resource Type: yresources
   │     ├─ PASS: GET /agroups/ag1/yresources
   │     │  ├─ PASS: 'GET /agroups/ag1/yresources' MUST return 200
   │     │  ├─ PASS: 'GET /agroups/ag1/yresources' MUST return a non-empty
   │     │  │        body
   │     │  └─ PASS: 'GET /agroups/ag1/yresources' MUST return a JSON body
   │     ├─ PASS: "yr1" MUST match "^[a-zA-Z0-9_][a-zA-Z0-9-\\._~:@]{0,127}$"
   │     ├─ PASS: Value of "yr1" MUST NOT be nil
   │     └─ PASS: Resource: yr1
   │        ├─ PASS: GET /agroups/ag1/yresources/yr1$details
   │        │  ├─ PASS: 'GET /agroups/ag1/yresources/yr1$details' MUST return
   │        │  │        200
   │        │  ├─ PASS: 'GET /agroups/ag1/yresources/yr1$details' MUST return a
   │        │  │        non-empty body
   │        │  └─ PASS: 'GET /agroups/ag1/yresources/yr1$details' MUST return a
   │        │           JSON body
   │        ├─ PASS: "yresourceid" (yr1) MUST = "yr1"
   │        ├─ PASS: "self"
   │        │        (http://localhost:8181/agroups/ag1/yresources/yr1$details)
   │        │        MUST >=
   │        │        "http://localhost:8181/agroups/ag1/yresources/yr1"
   │        ├─ PASS: "xid" (/agroups/ag1/yresources/yr1) MUST =
   │        │        "/agroups/ag1/yresources/yr1"
   │        ├─ PASS: "epoch" (1) MUST >= 0
   │        ├─ PASS: "name" MAY be present, and is absent
   │        ├─ PASS: "description" MAY be present, and is absent
   │        ├─ PASS: "documentation" MAY be present, and is absent
   │        ├─ PASS: "icon" MUST != "" (if present), and is absent
   │        ├─ PASS: "labels" MAY be present, and is absent
   │        ├─ PASS: "createdat" (2026-12-31T16:43:55.620994526Z) MUST =
   │        │        "<timestamp>"
   │        └─ PASS: "modifiedat" (2026-12-31T16:43:55.620994526Z) MUST =
   │                 "<timestamp>"
   ├─ SKIP: Group Type: ngroups (skip:1)
   │  └─ No Resource Types defined - skipping
   └─ PASS: Group Type: zgroups
      ├─ PASS: Resource Type: aresources
      │  ├─ PASS: GET /zgroups/zg1/aresources
      │  │  ├─ PASS: 'GET /zgroups/zg1/aresources' MUST return 200
      │  │  ├─ PASS: 'GET /zgroups/zg1/aresources' MUST return a non-empty
      │  │  │        body
      │  │  └─ PASS: 'GET /zgroups/zg1/aresources' MUST return a JSON body
      │  ├─ PASS: "ar1" MUST match "^[a-zA-Z0-9_][a-zA-Z0-9-\\._~:@]{0,127}$"
      │  ├─ PASS: Value of "ar1" MUST NOT be nil
      │  └─ PASS: Resource: ar1
      │     ├─ PASS: GET /zgroups/zg1/aresources/ar1$details
      │     │  ├─ PASS: 'GET /zgroups/zg1/aresources/ar1$details' MUST return
      │     │  │        200
      │     │  ├─ PASS: 'GET /zgroups/zg1/aresources/ar1$details' MUST return a
      │     │  │        non-empty body
      │     │  └─ PASS: 'GET /zgroups/zg1/aresources/ar1$details' MUST return a
      │     │           JSON body
      │     ├─ PASS: "aresourceid" (ar1) MUST = "ar1"
      │     ├─ PASS: "self"
      │     │        (http://localhost:8181/zgroups/zg1/aresources/ar1$details)
      │     │        MUST >=
      │     │        "http://localhost:8181/zgroups/zg1/aresources/ar1"
      │     ├─ PASS: "xid" (/zgroups/zg1/aresources/ar1) MUST =
      │     │        "/zgroups/zg1/aresources/ar1"
      │     ├─ PASS: "epoch" (1) MUST >= 0
      │     ├─ PASS: "name" MAY be present, and is absent
      │     ├─ PASS: "description" MAY be present, and is absent
      │     ├─ PASS: "documentation" MAY be present, and is absent
      │     ├─ PASS: "icon" MUST != "" (if present), and is absent
      │     ├─ PASS: "labels" MAY be present, and is absent
      │     ├─ PASS: "createdat" (2026-12-31T16:43:55.620994526Z) MUST =
      │     │        "<timestamp>"
      │     └─ PASS: "modifiedat" (2026-12-31T16:43:55.620994526Z) MUST =
      │              "<timestamp>"
      └─ PASS: Resource Type: zresources
         ├─ PASS: GET /zgroups/zg1/zresources
         │  ├─ PASS: 'GET /zgroups/zg1/zresources' MUST return 200
         │  ├─ PASS: 'GET /zgroups/zg1/zresources' MUST return a non-empty
         │  │        body
         │  └─ PASS: 'GET /zgroups/zg1/zresources' MUST return a JSON body
         ├─ PASS: "zr1" MUST match "^[a-zA-Z0-9_][a-zA-Z0-9-\\._~:@]{0,127}$"
         ├─ PASS: Value of "zr1" MUST NOT be nil
         └─ PASS: Resource: zr1
            ├─ PASS: GET /zgroups/zg1/zresources/zr1$details
            │  ├─ PASS: 'GET /zgroups/zg1/zresources/zr1$details' MUST return
            │  │        200
            │  ├─ PASS: 'GET /zgroups/zg1/zresources/zr1$details' MUST return a
            │  │        non-empty body
            │  └─ PASS: 'GET /zgroups/zg1/zresources/zr1$details' MUST return a
            │           JSON body
            ├─ PASS: "zresourceid" (zr1) MUST = "zr1"
            ├─ PASS: "self"
            │        (http://localhost:8181/zgroups/zg1/zresources/zr1$details)
            │        MUST >=
            │        "http://localhost:8181/zgroups/zg1/zresources/zr1"
            ├─ PASS: "xid" (/zgroups/zg1/zresources/zr1) MUST =
            │        "/zgroups/zg1/zresources/zr1"
            ├─ PASS: "epoch" (1) MUST >= 0
            ├─ PASS: "name" MAY be present, and is absent
            ├─ PASS: "description" MAY be present, and is absent
            ├─ PASS: "documentation" MAY be present, and is absent
            ├─ PASS: "icon" MUST != "" (if present), and is absent
            ├─ PASS: "labels" MAY be present, and is absent
            ├─ PASS: "createdat" (2026-12-31T16:43:55.620994526Z) MUST =
            │        "<timestamp>"
            └─ PASS: "modifiedat" (2026-12-31T16:43:55.620994526Z) MUST =
                     "<timestamp>"
Pass: 242   Fail: 0   Warn: 0   Skip: 3
`, "", 0)

	XCLI(t, "conform -d2 "+target, "",
		`PASS: http://localhost:8181 (skip:4)
├─ PASS: Sniff
├─ PASS: Model
├─ PASS: Capabilities
├─ PASS: Registry
├─ PASS: Groups (skip:1)
├─ PASS: Resources (skip:2)
├─ PASS: Filter
└─ SKIP: Mutations (skip:1)
Pass: 260   Fail: 0   Warn: 0   Skip: 4
`, "", 0)

	XCLI(t, "conform --run all -d2 "+target, "",
		`PASS: http://localhost:8181 (skip:4)
├─ PASS: Sniff
├─ PASS: Model
├─ PASS: Capabilities
├─ PASS: Registry
├─ PASS: Groups (skip:1)
├─ PASS: Resources (skip:2)
├─ PASS: Filter
└─ SKIP: Mutations (skip:1)
Pass: 260   Fail: 0   Warn: 0   Skip: 4
`, "", 0)
}

func TestXRConformMutations(t *testing.T) {
	const target = "http://localhost:8181"

	clog := t.TempDir() + "/clog"
	defer SetHTTPLog(clog)()

	// Authorization is checked before any target request.
	XCLI(t, "conform --run mutations http://127.0.0.1:1", "",
		`PASS: http://127.0.0.1:1 (skip:1)
└─ SKIP: Mutations (skip:1)
Pass: 1   Fail: 0   Warn: 0   Skip: 1
`, "", 0).
		ExpectCount(clog, "Request: ", 0)

	// Authorization alone does not expand the selected/default read-only run.
	XCLI(t, "conform --allow-mutations --run sniff -d1 "+
		"http://localhost:8282/conform", "",
		`PASS: http://localhost:8282/conform
Pass: 6   Fail: 0   Warn: 0   Skip: 0
`, "", 0).
		ExpectCount(clog, "Request: PUT ", 0).
		ExpectCount(clog, "Request: DELETE ", 0)

	XCLI(t, "conform --allow-mutations -d1 "+
		"http://localhost:8282/conform", "",
		`PASS: http://localhost:8282/conform (skip:6)
Pass: 60   Fail: 0   Warn: 0   Skip: 6
`, "", 0).
		ExpectCount(clog, "Request: PUT ", 0).
		ExpectCount(clog, "Request: DELETE ", 0)

	func() {
		reg := NewRegistry("TestXRConformMutations")
		defer PassDeleteReg(t, reg)

		XHTTP(t, reg, "PUT", "/", `{
  "capabilities": {
    "available": {
      "capabilities": {"mutable": true},
      "entities": {"mutable": true},
      "model": {"mutable": false}
    },
    "flags": ["epoch"]
  },
  "modelsource": {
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
  },
  "dirs": {
    "existing": {
      "name": "original",
      "labels": {
        "fixture": "true"
      }
    }
  }
}`, 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestXRConformMutations",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 2,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z",

  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 1
}
`)

		XCLI(t, "conform --run mutations --allow-mutations -d3 "+target, "",
			`PASS: http://localhost:8181 (skip:1)
└─ PASS: Mutations (skip:1)
   ├─ PASS: Model
   ├─ PASS: Capabilities (skip:1)
   ├─ PASS: Confirm target Group is absent
   ├─ PASS: Create run-owned Group
   ├─ PASS: Read run-owned Group
   └─ PASS: Clean up run-owned Group
Pass: 73   Fail: 0   Warn: 0   Skip: 1
`, "", 0)

		expectedCollection := `{
  "existing": {
    "dirid": "existing",
    "self": "http://localhost:8181/dirs/existing",
    "xid": "/dirs/existing",
    "epoch": 1,
    "name": "original",
    "labels": {
      "fixture": "true"
    },
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",

    "filesurl": "http://localhost:8181/dirs/existing/files",
    "filescount": 0
  }
}
`
		XHTTP(t, reg, "GET", "/dirs", "", 200, expectedCollection)

		cliResult := XCLI(t,
			"conform --run mutations --allow-mutations --output json "+
				target, "", "*", "", 0)
		XEqual(t, "Mutation JSON output",
			conformRunIDRE.ReplaceAllString(cliResult.Stdout, "xr-conform-RUN"),
			expectedOutput(t, "files/conform-output/mutations-success.json"))

		XHTTP(t, reg, "GET", "/dirs", "", 200, expectedCollection)

		XCLI(t,
			"conform --run all --allow-mutations -d1 "+target,
			"", `PASS: http://localhost:8181 (skip:4)
Pass: 135   Fail: 0   Warn: 0   Skip: 4
`, "", 0).
			ExpectCount(clog, "Request: PUT ", 1).
			ExpectCount(clog, "Request: DELETE ", 1)
		XHTTP(t, reg, "GET", "/dirs", "", 200, expectedCollection)
	}()

	func() {
		reg := NewRegistry("TestXRConformMutationsNoEpochFlag")
		defer PassDeleteReg(t, reg)

		XHTTP(t, reg, "PUT", "/", `{
  "capabilities": {
    "available": {
      "capabilities": {"mutable": true},
      "entities": {"mutable": true},
      "model": {"mutable": false}
    }
  },
  "modelsource": {
    "groups": {
      "dirs": {
        "singular": "dir",
        "resources": {
          "files": {"singular": "file"}
        }
      }
    }
  }
}`, 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestXRConformMutationsNoEpochFlag",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 2,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z",

  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 0
}
`)

		XCLI(t, "conform --run mutations --allow-mutations -d3 "+target, "",
			`PASS: http://localhost:8181 (skip:1)
└─ PASS: Mutations (skip:1)
   ├─ PASS: Model
   ├─ PASS: Capabilities (skip:1)
   ├─ PASS: Confirm target Group is absent
   ├─ PASS: Create run-owned Group
   ├─ PASS: Read run-owned Group
   └─ PASS: Clean up run-owned Group
Pass: 73   Fail: 0   Warn: 0   Skip: 1
`, "", 0)

		XHTTP(t, reg, "GET", "/dirs", "", 200, "{}\n")
	}()

	tests := []struct {
		name       string
		mutable    bool
		noGroups   bool
		attributes string
		reason     string
		detail     string
	}{
		{
			name:    "entities are read only",
			mutable: false,
			reason:  "Registry entities are not advertised as mutable - skipping",
		},
		{
			name:     "model has no Group Types",
			mutable:  true,
			noGroups: true,
			reason:   "No Group Type supports run-owned creation - skipping",
			detail:   "The model defines no Group Types.",
		},
		{
			name:    "model requires client name",
			mutable: true,
			attributes: `,
          "attributes": {
            "name": {
              "type": "string",
              "required": true
            }
          }`,
			reason: "No Group Type supports run-owned creation - skipping",
			detail: `Group Type "dirs" requires client attribute(s) with no ` +
				`default: name.`,
		},
	}

	for _, test := range tests {
		t.Logf("Test: %s", test.name)
		func() {
			reg := NewRegistry("TestXRConformMutationSkip")
			defer PassDeleteReg(t, reg)

			if !test.mutable {
				XHTTP(t, reg, "PUT", "/", `{
  "modelsource": {
    "groups": {
      "dirs": {
        "singular": "dir",
        "resources": {
          "files": {"singular": "file"}
        }
      }
    }
  }
}`, 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestXRConformMutationSkip",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 2,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z",

  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 0
}
`)

				XHTTP(t, reg, "PUT", "/capabilities", `{
  "available": {
    "capabilities": {"mutable": true},
    "entities": {"mutable": false},
    "model": {"mutable": false}
  },
  "flags": ["epoch"]
}`, 200, `{
  "available": {
    "capabilities": {
      "mutable": true
    },
    "entities": {
      "mutable": false
    },
    "model": {
      "mutable": false
    }
  },
  "compatibilities": {},
  "flags": [
    "epoch"
  ],
  "formats": [],
  "ignores": [],
  "maxversionslimit": 0,
  "pagination": false,
  "shortself": false,
  "specversions": [
    "`+SPECVERSION+`"
  ],
  "versionmodes": [
    "manual"
  ]
}
`)
			} else if test.noGroups {
				XHTTP(t, reg, "PUT", "/", `{
  "capabilities": {
    "available": {
      "capabilities": {"mutable": true},
      "entities": {"mutable": true},
      "model": {"mutable": false}
    },
    "flags": ["epoch"]
  },
  "modelsource": {
    "groups": {}
  }
}`, 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestXRConformMutationSkip",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 2,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z"
}
`)
			} else {
				XHTTP(t, reg, "PUT", "/", fmt.Sprintf(`{
  "capabilities": {
    "available": {
      "capabilities": {"mutable": true},
      "entities": {"mutable": %t},
      "model": {"mutable": false}
    },
    "flags": ["epoch"]
  },
  "modelsource": {
    "groups": {
      "dirs": {
        "singular": "dir",
        "resources": {
          "files": {"singular": "file"}
        }%s
      }
    }
  }
}`, test.mutable, test.attributes), 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestXRConformMutationSkip",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 2,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z",

  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 0
}
`)
			}

			expected := `PASS: http://localhost:8181 (skip:2)
└─ SKIP: Mutations (skip:2)
   ├─ PASS: Model
   ├─ PASS: Capabilities (skip:1)
   │  ├─ PASS: Retrieving capabilities
   │  ├─ PASS: capabilities.available MUST include "capabilities"
   │  ├─ PASS: capabilities.available MUST include "entities"
   │  ├─ PASS: capabilities.available MUST include "model"
   │  ├─ PASS: capabilities.available.entities MUST NOT be "mutable"
   │  ├─ PASS: GET /capabilities
   │  ├─ PASS: Parsing capabilities MUST work
   │  ├─ PASS: GET /
   │  ├─ PASS: 'GET /' MUST NOT include 'capabilities' attribute
   │  ├─ SKIP: Testing ?inline=capabilities (skip:1)
   │  │  └─ ?inline not supported
   │  └─ PASS: Parsing Capabilities MUST work
   └─ ` + test.reason + `
Pass: 30   Fail: 0   Warn: 0   Skip: 2
`
			if test.detail != "" {
				expected = `PASS: http://localhost:8181 (skip:2)
└─ SKIP: Mutations (skip:2)
   ├─ PASS: Model
   ├─ PASS: Capabilities (skip:1)
   │  ├─ PASS: Retrieving capabilities
   │  ├─ PASS: capabilities.available MUST include "capabilities"
   │  ├─ PASS: capabilities.available MUST include "entities"
   │  ├─ PASS: capabilities.available MUST include "model"
   │  ├─ PASS: capabilities.available.entities MUST NOT be "mutable"
   │  ├─ PASS: GET /capabilities
   │  ├─ PASS: Parsing capabilities MUST work
   │  ├─ PASS: GET /
   │  ├─ PASS: 'GET /' MUST NOT include 'capabilities' attribute
   │  ├─ SKIP: Testing ?inline=capabilities (skip:1)
   │  │  └─ ?inline not supported
   │  └─ PASS: Parsing Capabilities MUST work
   ├─ Mutation tests require a Group Type whose client-required attributes all
   │  have server defaults.
   ├─ ` + test.detail + `
   └─ ` + test.reason + `
Pass: 30   Fail: 0   Warn: 0   Skip: 2
`
			}
			XCLI(t, "conform --run mutations --allow-mutations --skips -d3 "+
				target, "", expected, "", 0)
		}()
	}
}

func TestXRConformMutationCleanupOutput(t *testing.T) {
	for _, failfast := range []bool{false, true} {
		for _, output := range []string{"text", "json"} {
			t.Logf("Output: %s, failfast: %t", output, failfast)
			func() {
				reg := NewRegistry("TestXRConformMutationCleanupOutput")
				defer PassDeleteReg(t, reg)

				XHTTP(t, reg, "PUT", "/", `{
  "capabilities": {
    "available": {
      "capabilities": {"mutable": true},
      "entities": {"mutable": true},
      "model": {"mutable": false}
    },
    "flags": ["epoch"]
  },
  "modelsource": {
    "groups": {
      "dirs": {
        "singular": "dir",
        "resources": {
          "files": {"singular": "file"}
        }
      }
    }
  }
}`, 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestXRConformMutationCleanupOutput",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 2,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z",

  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 0
}
`)

				var mu sync.Mutex
				groupPath := ""
				groupGets := 0
				deletes := 0
				server := httptest.NewServer(http.HandlerFunc(
					func(w http.ResponseWriter, r *http.Request) {
						mu.Lock()
						defer mu.Unlock()

						if r.Method == http.MethodPut {
							groupPath = r.URL.Path
						}
						if r.URL.Path == groupPath {
							switch r.Method {
							case http.MethodGet:
								groupGets++
								// The first GET is the normal read. The second
								// is the deferred cleanup state probe.
								if groupGets == 2 {
									// Fail only cleanup so we can assert that
									// no DELETE follows and the Group remains.
									http.Error(w, "cleanup unavailable",
										http.StatusServiceUnavailable)
									return
								}
							case http.MethodDelete:
								deletes++
							}
						}
						// Keep normal traffic on the real server; this wrapper
						// only injects the cleanup GET failure above.
						response := httptest.NewRecorder()
						MainServer.ServeHTTP(response, r)
						for name, values := range response.Header() {
							w.Header()[name] = values
						}
						w.WriteHeader(response.Code)
						_, _ = w.Write(response.Body.Bytes())
					}))
				defer server.Close()

				result := XCLI(t, fmt.Sprintf(
					"conform --run mutations --allow-mutations "+
						"--failfast=%t --output %s --nowrap -d3 %s",
					failfast, output, server.URL), "", "*", "", 1)

				mu.Lock()
				path := groupPath
				gotGroupGets := groupGets
				gotDeletes := deletes
				mu.Unlock()
				XCheck(t, strings.HasPrefix(path, "/dirs/xr-conform-"),
					"Expected the run-owned Group path, got %q", path)
				XEqual(t, "Run-owned Group GET requests", gotGroupGets, 2)
				XEqual(t, "Cleanup DELETE requests", gotDeletes, 0)

				expected := `FAIL: http://mutation-test (skip:1)
└─ FAIL: Mutations (skip:1)
   ├─ PASS: Model
   ├─ PASS: Capabilities (skip:1)
   ├─ PASS: Confirm target Group is absent
   ├─ PASS: Create run-owned Group
   ├─ PASS: Read run-owned Group
   └─ FAIL: Clean up run-owned Group
      ├─ HTTP error: There was an error talking to the server (http://mutation-test/dirs/xr-conform-RUN): cleanup unavailable.
      ├─ HTTP status: 503 Service Unavailable
      ├─ HTTP body: cleanup unavailable
` + "      │  \n" + `      ├─ FAIL: Cleanup GET MUST return 200
      └─ Run-owned Group may remain: /dirs/xr-conform-RUN
Pass: 59   Fail: 4   Warn: 0   Skip: 1
`
				if output == "json" {
					expected = expectedOutput(t,
						"files/conform-output/mutations-cleanup-failure.json")
				}
				got := strings.NewReplacer(
					server.URL, "http://mutation-test",
				).Replace(result.Stdout)
				got = conformRunIDRE.ReplaceAllString(got, "xr-conform-RUN")
				XEqual(t, "Cleanup failure output", got, expected)

				id := strings.TrimPrefix(path, "/dirs/")
				XHTTP(t, reg, "GET", path, "", 200, fmt.Sprintf(`{
  "dirid": "%s",
  "self": "http://localhost:8181%s",
  "xid": "%s",
  "epoch": 1,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:01Z",

  "filesurl": "http://localhost:8181%s/files",
  "filescount": 0
}
`, id, path, path, path))
			}()
		}
	}
}

func TestXRConformUnknownRun(t *testing.T) {
	XCLI(t, "conform --run bogus http://127.0.0.1:1", "", "",
		"Unknown --run value: \"bogus\". Valid values: All, Capabilities, Filter, Groups, Model, Mutations, Registry, Resources, Sniff.\n",
		1)
}

func TestXRConformRunFailfast(t *testing.T) {
	XCLI(t,
		"conform --failfast --run TDDepFail --run sniff http://one.example",
		"", `FAIL: http://one.example
└─ FAIL: TDDepFail
   └─ FAIL: TDInitFail
      └─ FAIL: Init
Pass: 0   Fail: 4   Warn: 0   Skip: 0
`, "", 1)
}

func TestXRConformFailfastDeadServer(t *testing.T) {
	// Default run (All) must stop after the first failing child (Sniff)
	XCLI(t, "conform --failfast -d2 http://127.0.0.1:1", "",
		"*", "", 1).
		ExpectCount("out", "Sniff", 1).
		ExpectCount("out", "Model", 0).
		ExpectCount("out", "Registry", 0)
}

func TestXRConformRunHelp(t *testing.T) {
	XCLI(t, "conform --help", "", `xRegistry Conformance Tester

Usage:
  xr conform [URL...] [flags]

Flags:
      --allow-mutations   Authorize mutation tests
  -d, --depth int         Console depth (0=all) (default 2)
      --failfast          Stop on first failure
  -l, --logs              Show logs even on success
      --nowrap            Don't wrap output
  -o, --output string     Output format (text*, json)
  -r, --run strings       Run tests by name, case-insensitive (see --tests)
      --skips             Show SKIPs in console
      --stats             Show full stats on all tests
      --tests             List the available tests (for --run)
      --tree              Show the test hierarchy
      --warns             Show WARNs in console

Global Flags:
      --cacert string      CA cert file (PEM) to trust for HTTPS
      --config string      Config file ($HOME/.xr)
      --cset stringArray   Override configFile property: --cset NAME[:VALUE]
      --errjson            Print errors as json
  -?, --help               Help for xr
      --insecure           Don't verify the server's TLS certificate
  -s, --server string      xRegistry server URL
  -v, --verbose            Be chatty
      --version            Print command version string
`, "", 0)
}

func TestXRConformTestsTree(t *testing.T) {
	XCLI(t, "conform --tree --run all --run filter", "", `All
├─ Sniff (run)
├─ Model (run)
│  └─ Sniff (dep)
├─ Capabilities (run)
├─ Registry (run)
│  ├─ Model (dep) (see above)
│  └─ Capabilities (dep)
├─ Groups (run)
│  ├─ Model (dep) (see above)
│  ├─ Capabilities (dep)
│  └─ Registry (dep) (see above)
├─ Resources (run)
│  └─ Groups (dep) (see above)
├─ Filter (run)
│  ├─ Capabilities (dep)
│  └─ Groups (dep) (see above)
└─ Mutations (run)
   ├─ Model (dep) (see above)
   └─ Capabilities (dep)
Filter
├─ Capabilities (dep)
└─ Groups (dep)
   ├─ Model (dep)
   │  └─ Sniff (dep)
   ├─ Capabilities (dep)
   └─ Registry (dep)
      ├─ Model (dep) (see above)
      └─ Capabilities (dep)
`, "", 0)
}

func TestXRConformTests(t *testing.T) {
	XCLI(t, "conform --tests", "", `All
Capabilities
Filter
Groups
Model
Mutations
Registry
Resources
Sniff
`, "", 0)
}

func TestXRConformOutput(t *testing.T) {
	XCLI(t, "conform --run sniff http://localhost:8282/conform", "",
		`PASS: http://localhost:8282/conform
└─ PASS: Sniff
Pass: 6   Fail: 0   Warn: 0   Skip: 0
`, "", 0)

	XCLI(t, "conform --output text --run sniff "+
		"http://localhost:8282/conform", "",
		`PASS: http://localhost:8282/conform
└─ PASS: Sniff
Pass: 6   Fail: 0   Warn: 0   Skip: 0
`, "", 0)

	const target = "http://localhost:8282/conform-multigroup"
	XCLI(t, "conform --output json --run sniff "+target+" "+target, "",
		expectedOutput(t, "files/conform-output/sniff-multigroup.json"),
		"", 0)

	XCLI(t, "conform --output json --run TDDepFail "+
		"http://one.example http://two.example", "",
		expectedOutput(t, "files/conform-output/dependency-failure.json"),
		"", 1)

	const invalidModel = "http://localhost:8282/conform-invalid-model"
	XCLI(t, "conform --output json --run model "+invalidModel, "",
		expectedOutput(t, "files/conform-output/invalid-model.json"),
		"", 1)

	XCLI(t, "conform --output yaml http://127.0.0.1:1", "", "",
		"--output must be one of: text, json.\n", 1)
}

func TestXRConformRepeatedTargetsUseFreshRegistries(t *testing.T) {
	const target = "http://localhost:8282/conform"
	cliResult := XCLI(t, "conform --run registry --skips -vvv "+target+" "+target, "",
		`PASS: http://localhost:8282/conform (skip:1)
└─ PASS: Registry (skip:1)
   ├─ PASS: Model
   ├─ PASS: Capabilities (skip:1)
   │  ├─ PASS: Retrieving capabilities
   │  ├─ PASS: capabilities.available MUST include "capabilities"
   │  ├─ PASS: capabilities.available MUST include "entities"
   │  ├─ PASS: capabilities.available MUST include "model"
   │  ├─ PASS: capabilities.available.entities MUST NOT be "mutable"
   │  ├─ PASS: GET /capabilities
   │  ├─ PASS: Parsing capabilities MUST work
   │  ├─ PASS: GET /
   │  ├─ PASS: 'GET /' MUST NOT include 'capabilities' attribute
   │  ├─ SKIP: Testing ?inline=capabilities (skip:1)
   │  │  └─ ?inline not supported
   │  └─ PASS: Parsing Capabilities MUST work
   ├─ PASS: GET /
   ├─ PASS: "specversion" (`+SPECVERSION+`) MUST > "1.0"
   ├─ PASS: "registryid" (conform) MUST != ""
   ├─ PASS: "self" (http://localhost:8282/conform/) MUST != ""
   ├─ PASS: "shortself" MUST NOT be present, and isn't
   ├─ PASS: "xid" (/) MUST = "/"
   ├─ PASS: "epoch" (1) MUST >= 0
   ├─ PASS: "name" MAY be present, and is absent
   ├─ PASS: "description" MAY be present, and is absent
   ├─ PASS: "documentation" MAY be present, and is absent
   ├─ PASS: "icon" MUST != "" (if present), and is absent
   ├─ PASS: "labels" MAY be present, and is absent
   ├─ PASS: "createdat" (2026-01-01T00:00:00Z) MUST = "<timestamp>"
   ├─ PASS: "modifiedat" (2026-01-01T00:00:00Z) MUST = "<timestamp>"
   ├─ PASS: "capabilities" MUST NOT be present, and isn't
   ├─ PASS: "model" MUST NOT be present, and isn't
   └─ PASS: "modelsource" MUST NOT be present, and isn't
Pass: 51   Fail: 0   Warn: 0   Skip: 1

PASS: http://localhost:8282/conform (skip:1)
└─ PASS: Registry (skip:1)
   ├─ PASS: Model
   ├─ PASS: Capabilities (skip:1)
   │  ├─ PASS: Retrieving capabilities
   │  ├─ PASS: capabilities.available MUST include "capabilities"
   │  ├─ PASS: capabilities.available MUST include "entities"
   │  ├─ PASS: capabilities.available MUST include "model"
   │  ├─ PASS: capabilities.available.entities MUST NOT be "mutable"
   │  ├─ PASS: GET /capabilities
   │  ├─ PASS: Parsing capabilities MUST work
   │  ├─ PASS: GET /
   │  ├─ PASS: 'GET /' MUST NOT include 'capabilities' attribute
   │  ├─ SKIP: Testing ?inline=capabilities (skip:1)
   │  │  └─ ?inline not supported
   │  └─ PASS: Parsing Capabilities MUST work
   ├─ PASS: GET /
   ├─ PASS: "specversion" (`+SPECVERSION+`) MUST > "1.0"
   ├─ PASS: "registryid" (conform) MUST != ""
   ├─ PASS: "self" (http://localhost:8282/conform/) MUST != ""
   ├─ PASS: "shortself" MUST NOT be present, and isn't
   ├─ PASS: "xid" (/) MUST = "/"
   ├─ PASS: "epoch" (1) MUST >= 0
   ├─ PASS: "name" MAY be present, and is absent
   ├─ PASS: "description" MAY be present, and is absent
   ├─ PASS: "documentation" MAY be present, and is absent
   ├─ PASS: "icon" MUST != "" (if present), and is absent
   ├─ PASS: "labels" MAY be present, and is absent
   ├─ PASS: "createdat" (2026-01-01T00:00:00Z) MUST = "<timestamp>"
   ├─ PASS: "modifiedat" (2026-01-01T00:00:00Z) MUST = "<timestamp>"
   ├─ PASS: "capabilities" MUST NOT be present, and isn't
   ├─ PASS: "model" MUST NOT be present, and isn't
   └─ PASS: "modelsource" MUST NOT be present, and isn't
Pass: 51   Fail: 0   Warn: 0   Skip: 1
`, `*`, 0)

	for _, check := range []struct {
		request string
		count   int
	}{
		{request: "Request: GET " + target + "/model", count: 4},
		{request: "Request: GET " + target + "/capabilities", count: 4},
	} {
		// Need to distinguish between /model and /modelsource
		modStderr := strings.ReplaceAll(cliResult.Stderr, "\n", "$")
		got := strings.Count(modStderr, check.request+"$")
		if got != check.count {
			t.Fatalf("%s logged %d times, expected %d:\n%s",
				check.request, got, check.count, cliResult.Stderr)
		}
	}
	if got := strings.Count(cliResult.Stderr, "?filter="); got != 0 {
		t.Fatalf("filter requests logged %d times, expected 0:\n%s",
			got, cliResult.Stderr)
	}
}

func TestXRConformMalformedCapabilitiesRenderCompleteResult(t *testing.T) {
	const target = "http://localhost:8282/conform-error"
	XCLI(t, "conform --run TDUtils -d0 "+target, "",
		`FAIL: http://localhost:8282/conform-error
└─ FAIL: TDUtils
   ├─ PASS: GET /
   │  ├─ PASS: 'GET /' MUST return 200
   │  ├─ PASS: 'GET /' MUST return a non-empty body
   │  └─ PASS: 'GET /' MUST return a JSON body
   ├─ ==== PASSing tests ====
   ├─ PASS: "specversion" (`+SPECVERSION+`) MUST = "`+SPECVERSION+`"
   ├─ PASS: "registryid" (conform-error) MUST != ""
   ├─ PASS: "self" (http://localhost:8282/conform-error/) MUST != ""
   ├─ PASS: "xid" (/) MUST = "/"
   ├─ PASS: "epoch" (1) MUST >= 0
   ├─ PASS: "createdat" (2026-01-01T00:00:00Z) MUST = "<timestamp>"
   ├─ PASS: "modifiedat" (2026-01-01T00:00:00Z) MUST = "<timestamp>"
   ├─ Unexpected error: There was an error parsing "/capabilities": unexpected
   │  end of JSON input. Response: {
   │  .
   └─ FAIL: Retrieving capabilities MUST work
Pass: 11   Fail: 3   Warn: 0   Skip: 0
`, ``, 1)
}

func TestXRConformFailureExitCode(t *testing.T) {
	XCLI(t, "conform --run TDDepFail -d0 "+
		"http://one.example http://two.example", "",
		`FAIL: http://one.example
└─ FAIL: TDDepFail
   ├─ FAIL: TDInitFail
   │  └─ FAIL: Init
   └─ Dependency "TDInitFail" failed, stopping
Pass: 0   Fail: 4   Warn: 0   Skip: 0

FAIL: http://two.example
└─ FAIL: TDDepFail
   ├─ FAIL: TDInitFail
   │  └─ FAIL: Init
   └─ Dependency "TDInitFail" failed, stopping
Pass: 0   Fail: 4   Warn: 0   Skip: 0
`, "", 1)

	XCLI(t, "conform --run TDDepFail -d0 --failfast "+
		"http://one.example http://two.example", "",
		`FAIL: http://one.example
└─ FAIL: TDDepFail
   └─ FAIL: TDInitFail
      └─ FAIL: Init
Pass: 0   Fail: 4   Warn: 0   Skip: 0
`, "", 1)
}

func TestXRConformBasic(t *testing.T) {
	reg := NewRegistry("TestXRConformBasic")
	defer PassDeleteReg(t, reg)

	model := `{
  "attributes": {
    "dec": {
      "type": "decimal"
    },
    "bool": {
      "type": "boolean"
    }
  },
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

	XHTTP(t, reg, "PUT", "/modelsource", model, 200, model+"\n")
	XHTTP(t, reg, "PUT", "/", `{"dec":1.1,"bool":true}`, 200, "*")
	XHTTP(t, reg, "PUT", "/dirs/d1/files/f1/versions/v1", `{}`, 201, "*")

	os.Setenv("XR_SERVER", "localhost:8181")

	// Make sure the minimal looks ok
	// Also verifies the default (All) is conformant
	XCLI(t, "conform", "", `PASS: http://localhost:8181 (skip:1)
├─ PASS: Sniff
├─ PASS: Model
├─ PASS: Capabilities
├─ PASS: Registry
├─ PASS: Groups
├─ PASS: Resources
├─ PASS: Filter
└─ SKIP: Mutations (skip:1)
Pass: 130   Fail: 0   Warn: 0   Skip: 1
`, ``, 0)

	XCLI(t, "conform --run TDAllPass -d0", "", `PASS: http://localhost:8181
└─ PASS: TDAllPass
   ├─ PASS: TDInit
   │  └─ PASS: Init
   ├─ PASS: TDSimple1
   │  └─ PASS: Simple1
   ├─ PASS: Local passing test
   ├─ PASS: TDLevel2
   │  └─ PASS: TDLevel3
   │     ├─ PASS: TDInit (cached)
   │     └─ PASS: Level3
   ├─ PASS: TDLevel3
   │  ├─ PASS: TDInit (cached)
   │  └─ PASS: Level3
   ├─ PASS: TDInit
   │  └─ PASS: Init
   └─ PASS: TDLevel2a
      └─ PASS: Level2a
Pass: 18   Fail: 0   Warn: 0   Skip: 0
`, ``, 0)

	XCLI(t, "conform --run TDDepFail -d0", "",
		`FAIL: http://localhost:8181
└─ FAIL: TDDepFail
   ├─ FAIL: TDInitFail
   │  └─ FAIL: Init
   └─ Dependency "TDInitFail" failed, stopping
Pass: 0   Fail: 4   Warn: 0   Skip: 0
`, ``, 1)

	XCLI(t, "conform --run TDMixture -d0", "",
		`FAIL: http://localhost:8181 (warn:1,skip:3)
└─ FAIL: TDMixture (warn:1,skip:3)
   ├─ PASS: TDInit
   │  └─ PASS: Init
   ├─ PASS: TDSimple1
   │  └─ PASS: Simple1
   ├─ FAIL: Local fail test
   ├─ FAIL: TDSimpleFail
   │  └─ FAIL: SimpleFail
   ├─ PASS: TDSimpleSkip (skip:1)
   │  └─ SKIP: SimpleSkip
   ├─ PASS: TDSimpleWarn (warn:1)
   │  └─ WARN: SimpleWarn
   ├─ PASS: TDLevel2Fail
   │  ├─ PASS: TDLevel3
   │  │  ├─ PASS: TDInit (cached)
   │  │  └─ PASS: Level3
   │  └─ PASS: Level2Fail
   ├─ SKIP: Top-level-skip
   ├─ FAIL: TDDepDepFail
   │  ├─ FAIL: TDLevel3DepF
   │  │  ├─ FAIL: TDInitFail
   │  │  │  └─ FAIL: Init
   │  │  └─ Dependency "TDInitFail" failed, stopping
   │  └─ Dependency "TDLevel3DepF" failed, stopping
   ├─ FAIL: TDLevel2DepF
   │  └─ FAIL: TDLevel3DepF
   │     ├─ FAIL: TDInitFail (cached)
   │     └─ Dependency "TDInitFail" failed, stopping
   ├─ PASS: TDLevel23Skip (skip:1)
   │  ├─ PASS: TDSimpleSkip (cached)
   │  ├─ PASS: TDLevel3Skip (skip:1)
   │  │  └─ SKIP: Level3skip
   │  └─ PASS: Level23Skip-2PASS
   ├─ FAIL: TDDepCacheFail
   │  ├─ FAIL: TDSimpleFail (cached)
   │  └─ Dependency "TDSimpleFail" failed, stopping
   └─ FAIL: TDLevel23Fail
      ├─ FAIL: TDLevel3Fail
      │  └─ FAIL: Level3Fail
      └─ PASS: Level2Pass
Pass: 16   Fail: 17   Warn: 1   Skip: 3
`, ``, 1)

	XCLI(t, "conform --run TDMixture -d0 --failfast", "",
		`FAIL: http://localhost:8181
└─ FAIL: TDMixture
   ├─ PASS: TDInit
   │  └─ PASS: Init
   ├─ PASS: TDSimple1
   │  └─ PASS: Simple1
   └─ FAIL: Local fail test
Pass: 4   Fail: 3   Warn: 0   Skip: 0
`, ``, 1)

	XCLI(t, "conform --run TDMixture --failfast", "",
		`FAIL: http://localhost:8181
└─ FAIL: TDMixture
   ├─ PASS: TDInit
   ├─ PASS: TDSimple1
   └─ FAIL: Local fail test
Pass: 4   Fail: 3   Warn: 0   Skip: 0
`, ``, 1)

	XCLI(t, "conform --run TDMixture", "",
		`FAIL: http://localhost:8181 (warn:1,skip:3)
└─ FAIL: TDMixture (warn:1,skip:3)
   ├─ PASS: TDInit
   ├─ PASS: TDSimple1
   ├─ FAIL: Local fail test
   ├─ FAIL: TDSimpleFail
   │  └─ FAIL: SimpleFail
   ├─ PASS: TDSimpleSkip (skip:1)
   ├─ PASS: TDSimpleWarn (warn:1)
   ├─ PASS: TDLevel2Fail
   ├─ SKIP: Top-level-skip
   ├─ FAIL: TDDepDepFail
   │  ├─ FAIL: TDLevel3DepF
   │  │  ├─ FAIL: TDInitFail
   │  │  │  └─ FAIL: Init
   │  │  └─ Dependency "TDInitFail" failed, stopping
   │  └─ Dependency "TDLevel3DepF" failed, stopping
   ├─ FAIL: TDLevel2DepF
   │  └─ FAIL: TDLevel3DepF
   │     ├─ FAIL: TDInitFail (cached)
   │     └─ Dependency "TDInitFail" failed, stopping
   ├─ PASS: TDLevel23Skip (skip:1)
   ├─ FAIL: TDDepCacheFail
   │  ├─ FAIL: TDSimpleFail (cached)
   │  └─ Dependency "TDSimpleFail" failed, stopping
   └─ FAIL: TDLevel23Fail
      ├─ FAIL: TDLevel3Fail
      │  └─ FAIL: Level3Fail
      └─ PASS: Level2Pass
Pass: 16   Fail: 17   Warn: 1   Skip: 3
`, ``, 1)

	XCLI(t, "conform --run TDMixture --stats", "",
		`FAIL: http://localhost:8181 (pass:16,fail:17,warn:1,skip:3)
└─ FAIL: TDMixture (pass:16,fail:16,warn:1,skip:3)
   ├─ PASS: TDInit (pass:2,fail:0,warn:0,skip:0)
   ├─ PASS: TDSimple1 (pass:2,fail:0,warn:0,skip:0)
   ├─ FAIL: Local fail test
   ├─ FAIL: TDSimpleFail (pass:0,fail:2,warn:0,skip:0)
   │  └─ FAIL: SimpleFail
   ├─ PASS: TDSimpleSkip (pass:1,fail:0,warn:0,skip:1)
   ├─ PASS: TDSimpleWarn (pass:1,fail:0,warn:1,skip:0)
   ├─ PASS: TDLevel2Fail (pass:5,fail:0,warn:0,skip:0)
   ├─ SKIP: Top-level-skip
   ├─ FAIL: TDDepDepFail (pass:0,fail:4,warn:0,skip:0)
   │  ├─ FAIL: TDLevel3DepF (pass:0,fail:3,warn:0,skip:0)
   │  │  ├─ FAIL: TDInitFail (pass:0,fail:2,warn:0,skip:0)
   │  │  │  └─ FAIL: Init
   │  │  └─ Dependency "TDInitFail" failed, stopping
   │  └─ Dependency "TDLevel3DepF" failed, stopping
   ├─ FAIL: TDLevel2DepF (pass:0,fail:3,warn:0,skip:0)
   │  └─ FAIL: TDLevel3DepF (pass:0,fail:2,warn:0,skip:0)
   │     ├─ FAIL: TDInitFail (cached - pass:1,fail:0,warn:0,skip:0)
   │     └─ Dependency "TDInitFail" failed, stopping
   ├─ PASS: TDLevel23Skip (pass:4,fail:0,warn:0,skip:1)
   ├─ FAIL: TDDepCacheFail (pass:0,fail:2,warn:0,skip:0)
   │  ├─ FAIL: TDSimpleFail (cached - pass:1,fail:0,warn:0,skip:0)
   │  └─ Dependency "TDSimpleFail" failed, stopping
   └─ FAIL: TDLevel23Fail (pass:1,fail:3,warn:0,skip:0)
      ├─ FAIL: TDLevel3Fail (pass:0,fail:2,warn:0,skip:0)
      │  └─ FAIL: Level3Fail
      └─ PASS: Level2Pass
Pass: 16   Fail: 17   Warn: 1   Skip: 3
`, ``, 1)

	XCLI(t, "conform --run TDUtils  -d0 --nowrap", "",
		`PASS: http://localhost:8181
└─ PASS: TDUtils
   ├─ PASS: GET /
   │  ├─ PASS: 'GET /' MUST return 200
   │  ├─ PASS: 'GET /' MUST return a non-empty body
   │  └─ PASS: 'GET /' MUST return a JSON body
   ├─ PASS: "specversion" ($SPECVERSION) MUST = "$SPECVERSION"
   ├─ PASS: "registryid" (TestXRConformBasic) MUST != ""
   ├─ PASS: "self" (http://localhost:8181/) MUST != ""
   ├─ PASS: "xid" (/) MUST = "/"
   ├─ PASS: "epoch" (4) MUST >= 0
   ├─ PASS: "createdat" (2026-08-23T02:04:59.263754424Z) MUST = "<timestamp>"
   ├─ PASS: "modifiedat" (2026-08-23T02:04:59.300338744Z) MUST = "<timestamp>"
   ├─ PASS: "shortself" MUST NOT be present, and isn't
   ├─ PASS: Bad type tests
   │  ├─ PASS: FAIL: "registryid" (TestXRConformBasic) MUST be of type "int"
   │  ├─ PASS: FAIL: "registryid" (TestXRConformBasic) MUST be of type "int"
   │  └─ PASS: FAIL: "registryid" (TestXRConformBasic) MUST be of type "int"
   ├─ PASS: String tests
   │  ├─ PASS: testing RE
   │  │  ├─ PASS: "registryid" (TestXRConformBasic) MUST ~= ".*"
   │  │  ├─ PASS: FAIL: "registryid" (TestXRConformBasic) MUST ~= ".*zBOGUSz*"
   │  │  ├─ PASS: "registryid" (TestXRConformBasic) SHOULD ~= ".*"
   │  │  ├─ PASS: WARN: "registryid" (TestXRConformBasic) SHOULD ~= ".*zBOGUSz*"
   │  │  ├─ PASS: "registryid" (TestXRConformBasic) MAY ~= ".*"
   │  │  └─ PASS: "registryid" (TestXRConformBasic) MAY ~= ".*zBOGUSz*"
   │  ├─ PASS: testing EQ & must/should/may
   │  │  ├─ PASS: FAIL: "registryid" (TestXRConformBasic) MUST = "hi"
   │  │  ├─ PASS: WARN: "registryid" (TestXRConformBasic) SHOULD = "hi"
   │  │  ├─ PASS: "registryid" (TestXRConformBasic) MAY = "hi"
   │  │  └─ PASS: FAIL: "registryid" (TestXRConformBasic) MUST = "hi"
   │  ├─ PASS: testing NE
   │  │  ├─ PASS: "registryid" (TestXRConformBasic) MUST != ""
   │  │  ├─ PASS: "registryid" (TestXRConformBasic) MUST != "hi"
   │  │  └─ PASS: FAIL: "registryid" (TestXRConformBasic) MUST != "TestXRConformBasic"
   │  ├─ PASS: testing LT
   │  │  ├─ PASS: FAIL: "registryid" (TestXRConformBasic) MUST < ""
   │  │  ├─ PASS: "registryid" (TestXRConformBasic) MUST < "ZZ"
   │  │  └─ PASS: FAIL: "registryid" (TestXRConformBasic) MUST < "TestXRConformBasic"
   │  ├─ PASS: testing LE
   │  │  ├─ PASS: FAIL: "registryid" (TestXRConformBasic) MUST <= ""
   │  │  ├─ PASS: "registryid" (TestXRConformBasic) MUST <= "ZZ"
   │  │  └─ PASS: "registryid" (TestXRConformBasic) MUST <= "TestXRConformBasic"
   │  ├─ PASS: testing GT
   │  │  ├─ PASS: "registryid" (TestXRConformBasic) MUST > ""
   │  │  ├─ PASS: FAIL: "registryid" (TestXRConformBasic) MUST > "ZZ"
   │  │  └─ PASS: FAIL: "registryid" (TestXRConformBasic) MUST > "TestXRConformBasic"
   │  ├─ PASS: testing GE
   │  │  ├─ PASS: "registryid" (TestXRConformBasic) MUST >= ""
   │  │  ├─ PASS: FAIL: "registryid" (TestXRConformBasic) MUST >= "ZZ"
   │  │  └─ PASS: "registryid" (TestXRConformBasic) MUST >= "TestXRConformBasic"
   │  ├─ PASS: testing EXIST
   │  │  ├─ PASS: "registryid" MUST be present
   │  │  ├─ PASS: FAIL: "name" MUST be present, and is absent
   │  │  └─ PASS: FAIL: "registryid" (TestXRConformBasic) MUST be of type "int"
   │  ├─ PASS: testing OPTIONAL
   │  │  ├─ PASS: "registryid" (TestXRConformBasic) MUST = "TestXRConformBasic"
   │  │  ├─ PASS: FAIL: "registryid" (TestXRConformBasic) MUST = ""
   │  │  ├─ PASS: "registryid" (TestXRConformBasic) MUST != ""
   │  │  ├─ PASS: FAIL: "registryid" (TestXRConformBasic) MUST != "TestXRConformBasic"
   │  │  └─ PASS: "name" MUST != "" (if present), and is absent
   │  └─ PASS: testing REQUIRED
   │     ├─ PASS: "registryid" (TestXRConformBasic) MUST != ""
   │     ├─ PASS: "registryid" (TestXRConformBasic) MUST = "TestXRConformBasic"
   │     └─ PASS: FAIL: "name" MUST be present, and is absent
   ├─ PASS: Timestamp testsQ
   │  ├─ PASS: EQ
   │  │  ├─ PASS: "createdat" (2026-08-23T02:04:59.263754424Z) MUST = "<timestamp>"
   │  │  ├─ PASS: "createdat" (2026-08-23T02:04:59.263754424Z) SHOULD = "<timestamp>"
   │  │  ├─ PASS: "createdat" (2026-08-23T02:04:59.263754424Z) MAY = "<timestamp>"
   │  │  ├─ PASS: "createdat" (2026-08-23T02:04:59.263754424Z) MUST = "<timestamp>"
   │  │  ├─ PASS: "createdat" (2026-08-23T02:04:59.263754424Z) SHOULD = "<timestamp>"
   │  │  ├─ PASS: "createdat" (2026-08-23T02:04:59.263754424Z) MAY = "<timestamp>"
   │  │  ├─ PASS: FAIL: "createdat" (2026-08-23T02:04:59.263754424Z) MUST = ""
   │  │  ├─ PASS: WARN: "createdat" (2026-08-23T02:04:59.263754424Z) SHOULD = ""
   │  │  ├─ PASS: "createdat" (2026-08-23T02:04:59.263754424Z) MAY = ""
   │  │  ├─ PASS: FAIL: "createdat" (2026-08-23T02:04:59.263754424Z) MUST = "2026-01-01T12:00:00Z"
   │  │  ├─ PASS: WARN: "createdat" (2026-08-23T02:04:59.263754424Z) SHOULD = "2026-01-01T12:00:00Z"
   │  │  ├─ PASS: "createdat" (2026-08-23T02:04:59.263754424Z) MAY = "2026-01-01T12:00:00Z"
   │  │  ├─ PASS: FAIL: "createdat" (2026-08-23T02:04:59.263754424Z) MUST = "2026/01/01T12:00:00"
   │  │  ├─ PASS: FAIL: "registryid" (TestXRConformBasic) MUST be of type "timestamp"
   │  │  └─ PASS: FAIL: "description" MUST be present, and is absent
   │  ├─ PASS: NE
   │  │  ├─ PASS: "createdat" (2026-08-23T02:04:59.263754424Z) MUST != "2026-01-01T12:00:00Z"
   │  │  ├─ PASS: FAIL: "createdat" (2026-08-23T02:04:59.263754424Z) MUST != "2026-08-23T02:04:59.263754424Z"
   │  │  ├─ PASS: FAIL: "createdat" (2026-08-23T02:04:59.263754424Z) MUST != "<timestamp>"
   │  │  ├─ PASS: FAIL: "createdat" (2026-08-23T02:04:59.263754424Z) MUST != "<timestamp>"
   │  │  ├─ PASS: FAIL: "foo" MUST be present, and is absent
   │  │  ├─ PASS: "createdat" (2026-08-23T02:04:59.263754424Z) SHOULD != "2026-01-01T12:00:00Z"
   │  │  ├─ PASS: WARN: "createdat" (2026-08-23T02:04:59.263754424Z) SHOULD != "2026-08-23T02:04:59.263754424Z"
   │  │  ├─ PASS: WARN: "createdat" (2026-08-23T02:04:59.263754424Z) SHOULD != "<timestamp>"
   │  │  ├─ PASS: WARN: "createdat" (2026-08-23T02:04:59.263754424Z) SHOULD != "<timestamp>"
   │  │  ├─ PASS: FAIL: "foo" MUST be present, and is absent
   │  │  ├─ PASS: "createdat" (2026-08-23T02:04:59.263754424Z) MAY != "2026-01-01T12:00:00Z"
   │  │  ├─ PASS: "createdat" (2026-08-23T02:04:59.263754424Z) MAY != "2026-08-23T02:04:59.263754424Z"
   │  │  ├─ PASS: "createdat" (2026-08-23T02:04:59.263754424Z) MAY != "<timestamp>"
   │  │  ├─ PASS: "createdat" (2026-08-23T02:04:59.263754424Z) MAY != "<timestamp>"
   │  │  └─ PASS: FAIL: "foo" MUST be present, and is absent
   │  ├─ PASS: LT
   │  │  ├─ PASS: "createdat" (2026-08-23T02:04:59.263754424Z) MUST < "3026-01-01T12:00:00Z"
   │  │  ├─ PASS: FAIL: "createdat" (2026-08-23T02:04:59.263754424Z) MUST < "2026-01-01T12:00:00Z"
   │  │  ├─ PASS: FAIL: "createdat" (2026-08-23T02:04:59.263754424Z) MUST < "2026-08-23T02:04:59.263754424Z"
   │  │  ├─ PASS: FAIL: "createdat" (2026-08-23T02:04:59.263754424Z) MUST < "<timestamp>"
   │  │  └─ PASS: FAIL: "createdat" (2026-08-23T02:04:59.263754424Z) MUST != "<timestamp>"
   │  ├─ PASS: LE
   │  │  ├─ PASS: "createdat" (2026-08-23T02:04:59.263754424Z) MUST <= "3026-01-01T12:00:00Z"
   │  │  ├─ PASS: FAIL: "createdat" (2026-08-23T02:04:59.263754424Z) MUST <= "2026-01-01T12:00:00Z"
   │  │  ├─ PASS: "createdat" (2026-08-23T02:04:59.263754424Z) MUST <= "2026-08-23T02:04:59.263754424Z"
   │  │  ├─ PASS: FAIL: "createdat" (2026-08-23T02:04:59.263754424Z) MUST <= "<timestamp>"
   │  │  └─ PASS: FAIL: "createdat" (2026-08-23T02:04:59.263754424Z) MUST <= "<timestamp>"
   │  ├─ PASS: GT
   │  │  ├─ PASS: FAIL: "createdat" (2026-08-23T02:04:59.263754424Z) MUST > "3026-01-01T12:00:00Z"
   │  │  ├─ PASS: "createdat" (2026-08-23T02:04:59.263754424Z) MUST > "2026-01-01T12:00:00Z"
   │  │  ├─ PASS: FAIL: "createdat" (2026-08-23T02:04:59.263754424Z) MUST > "2026-08-23T02:04:59.263754424Z"
   │  │  ├─ PASS: FAIL: "createdat" (2026-08-23T02:04:59.263754424Z) MUST > "<timestamp>"
   │  │  └─ PASS: FAIL: "createdat" (2026-08-23T02:04:59.263754424Z) MUST > "<timestamp>"
   │  ├─ PASS: GE
   │  │  ├─ PASS: FAIL: "createdat" (2026-08-23T02:04:59.263754424Z) MUST >= "3026-01-01T12:00:00Z"
   │  │  ├─ PASS: "createdat" (2026-08-23T02:04:59.263754424Z) MUST >= "2026-01-01T12:00:00Z"
   │  │  ├─ PASS: "createdat" (2026-08-23T02:04:59.263754424Z) MUST >= "2026-08-23T02:04:59.263754424Z"
   │  │  ├─ PASS: FAIL: "createdat" (2026-08-23T02:04:59.263754424Z) MUST >= "<timestamp>"
   │  │  └─ PASS: FAIL: "createdat" (2026-08-23T02:04:59.263754424Z) MUST >= "<timestamp>"
   │  └─ PASS: OPTIONAL
   │     ├─ PASS: "createdat" (2026-08-23T02:04:59.263754424Z) MUST = "<timestamp>"
   │     ├─ PASS: "createdat" (2026-08-23T02:04:59.263754424Z) MUST = "2026-08-23T02:04:59.263754424Z"
   │     ├─ PASS: FAIL: "createdat" (2026-08-23T02:04:59.263754424Z) MUST = "2026-01-01T12:00:00Z"
   │     ├─ PASS: FAIL: "createdat" (2026-08-23T02:04:59.263754424Z) MUST != "2026-08-23T02:04:59.263754424Z"
   │     └─ PASS: "foo" MUST != "ts" (if present), and is absent
   ├─ PASS: Int checks
   │  ├─ PASS: EQ
   │  │  ├─ PASS: "epoch" (4) MUST = 4
   │  │  ├─ PASS: "epoch" (4) SHOULD = 4
   │  │  ├─ PASS: "epoch" (4) MAY = 4
   │  │  ├─ PASS: FAIL: "epoch" (4) MUST = 0
   │  │  ├─ PASS: WARN: "epoch" (4) SHOULD = 0
   │  │  ├─ PASS: "epoch" (4) MAY = 0
   │  │  ├─ PASS: FAIL: "epoch" (4) MUST be of type "string"
   │  │  ├─ PASS: FAIL: "epoch" (4) MUST be of type "string"
   │  │  └─ PASS: FAIL: "xid" (/) MUST be of type "int"
   │  ├─ PASS: NE
   │  │  ├─ PASS: "epoch" (4) MUST != 0
   │  │  ├─ PASS: FAIL: "epoch" (4) MUST != 4
   │  │  ├─ PASS: "epoch" (4) SHOULD != 0
   │  │  ├─ PASS: WARN: "epoch" (4) SHOULD != 4
   │  │  ├─ PASS: "epoch" (4) MAY != 0
   │  │  └─ PASS: "epoch" (4) MAY != 4
   │  ├─ PASS: LT
   │  │  ├─ PASS: "epoch" (4) MUST < 100000
   │  │  ├─ PASS: FAIL: "epoch" (4) MUST < 0
   │  │  ├─ PASS: "epoch" (4) SHOULD < 100000
   │  │  ├─ PASS: WARN: "epoch" (4) SHOULD < 0
   │  │  ├─ PASS: "epoch" (4) MAY < 100000
   │  │  └─ PASS: "epoch" (4) MAY < 0
   │  ├─ PASS: LE
   │  │  ├─ PASS: "epoch" (4) MUST <= 100000
   │  │  ├─ PASS: "epoch" (4) MUST <= 4
   │  │  ├─ PASS: FAIL: "epoch" (4) MUST <= 0
   │  │  ├─ PASS: "epoch" (4) SHOULD <= 100000
   │  │  ├─ PASS: "epoch" (4) SHOULD <= 4
   │  │  ├─ PASS: WARN: "epoch" (4) SHOULD <= 0
   │  │  ├─ PASS: "epoch" (4) MAY <= 100000
   │  │  ├─ PASS: "epoch" (4) MAY <= 4
   │  │  └─ PASS: "epoch" (4) MAY <= 0
   │  ├─ PASS: GT
   │  │  ├─ PASS: FAIL: "epoch" (4) MUST > 10000
   │  │  ├─ PASS: FAIL: "epoch" (4) MUST > 4
   │  │  ├─ PASS: "epoch" (4) MUST > 0
   │  │  ├─ PASS: WARN: "epoch" (4) SHOULD > 100000
   │  │  ├─ PASS: WARN: "epoch" (4) SHOULD > 4
   │  │  ├─ PASS: "epoch" (4) SHOULD > 0
   │  │  ├─ PASS: "epoch" (4) MAY > 100000
   │  │  ├─ PASS: "epoch" (4) MAY > 4
   │  │  └─ PASS: "epoch" (4) MAY > 0
   │  ├─ PASS: GE
   │  │  ├─ PASS: FAIL: "epoch" (4) MUST >= 10000
   │  │  ├─ PASS: "epoch" (4) MUST >= 4
   │  │  ├─ PASS: "epoch" (4) MUST >= 0
   │  │  ├─ PASS: WARN: "epoch" (4) SHOULD >= 10000
   │  │  ├─ PASS: "epoch" (4) SHOULD >= 4
   │  │  ├─ PASS: "epoch" (4) SHOULD >= 0
   │  │  ├─ PASS: "epoch" (4) MAY >= 10000
   │  │  ├─ PASS: "epoch" (4) MAY >= 4
   │  │  └─ PASS: "epoch" (4) MAY >= 0
   │  └─ PASS: OPTIONAL
   │     ├─ PASS: FAIL: "epoch" (4) MUST = 10000
   │     ├─ PASS: "epoch" (4) MUST = 4
   │     ├─ PASS: FAIL: "epoch" (4) MUST != 4
   │     └─ PASS: "foo" MUST != 1 (if present), and is absent
   ├─ PASS: Float/decimal tests
   │  ├─ PASS: EQ
   │  │  ├─ PASS: "dec" (1.1) MUST = 1.1
   │  │  ├─ PASS: "dec" (1.1) SHOULD = 1.1
   │  │  ├─ PASS: "dec" (1.1) MAY = 1.1
   │  │  ├─ PASS: FAIL: "dec" (1.1) MUST = 0
   │  │  ├─ PASS: WARN: "dec" (1.1) SHOULD = 0
   │  │  ├─ PASS: "dec" (1.1) MAY = 0
   │  │  ├─ PASS: FAIL: "dec" (1.1) MUST be of type "string"
   │  │  ├─ PASS: FAIL: "dec" (1.1) MUST be of type "string"
   │  │  └─ PASS: FAIL: "xid" (/) MUST be of type "float"
   │  ├─ PASS: NE
   │  │  ├─ PASS: "dec" (1.1) MUST != 0
   │  │  ├─ PASS: FAIL: "dec" (1.1) MUST != 1.1
   │  │  ├─ PASS: "dec" (1.1) SHOULD != 0
   │  │  ├─ PASS: WARN: "dec" (1.1) SHOULD != 1.1
   │  │  ├─ PASS: "dec" (1.1) MAY != 0
   │  │  └─ PASS: "dec" (1.1) MAY != 1.1
   │  ├─ PASS: LT
   │  │  ├─ PASS: "dec" (1.1) MUST < 100000
   │  │  ├─ PASS: FAIL: "dec" (1.1) MUST < 0
   │  │  ├─ PASS: "dec" (1.1) SHOULD < 100000
   │  │  ├─ PASS: WARN: "dec" (1.1) SHOULD < 0
   │  │  ├─ PASS: "dec" (1.1) MAY < 100000
   │  │  └─ PASS: "dec" (1.1) MAY < 0
   │  ├─ PASS: LE
   │  │  ├─ PASS: "dec" (1.1) MUST <= 100000
   │  │  ├─ PASS: "dec" (1.1) MUST <= 1.1
   │  │  ├─ PASS: FAIL: "dec" (1.1) MUST <= 0
   │  │  ├─ PASS: "dec" (1.1) SHOULD <= 100000
   │  │  ├─ PASS: "dec" (1.1) SHOULD <= 1.1
   │  │  ├─ PASS: WARN: "dec" (1.1) SHOULD <= 0
   │  │  ├─ PASS: "dec" (1.1) MAY <= 100000
   │  │  ├─ PASS: "dec" (1.1) MAY <= 1.1
   │  │  └─ PASS: "dec" (1.1) MAY <= 0
   │  ├─ PASS: GT
   │  │  ├─ PASS: FAIL: "dec" (1.1) MUST > 10000
   │  │  ├─ PASS: FAIL: "dec" (1.1) MUST > 1.1
   │  │  ├─ PASS: "dec" (1.1) MUST > 0
   │  │  ├─ PASS: WARN: "dec" (1.1) SHOULD > 100000
   │  │  ├─ PASS: WARN: "dec" (1.1) SHOULD > 1.1
   │  │  ├─ PASS: "dec" (1.1) SHOULD > 0
   │  │  ├─ PASS: "dec" (1.1) MAY > 100000
   │  │  ├─ PASS: "dec" (1.1) MAY > 1.1
   │  │  └─ PASS: "dec" (1.1) MAY > 0
   │  ├─ PASS: GE
   │  │  ├─ PASS: FAIL: "dec" (1.1) MUST >= 10000
   │  │  ├─ PASS: "dec" (1.1) MUST >= 1.1
   │  │  ├─ PASS: "dec" (1.1) MUST >= 0
   │  │  ├─ PASS: WARN: "dec" (1.1) SHOULD >= 10000
   │  │  ├─ PASS: "dec" (1.1) SHOULD >= 1.1
   │  │  ├─ PASS: "dec" (1.1) SHOULD >= 0
   │  │  ├─ PASS: "dec" (1.1) MAY >= 10000
   │  │  ├─ PASS: "dec" (1.1) MAY >= 1.1
   │  │  └─ PASS: "dec" (1.1) MAY >= 0
   │  └─ PASS: OPTIONAL
   │     ├─ PASS: FAIL: "dec" (1.1) MUST = 10000
   │     ├─ PASS: "dec" (1.1) MUST = 1.1
   │     ├─ PASS: FAIL: "dec" (1.1) MUST != 1.1
   │     └─ PASS: "foo" MUST != 0 (if present), and is absent
   ├─ PASS: Bool checks
   │  ├─ PASS: EQ
   │  │  ├─ PASS: "bool" (true) MUST = true
   │  │  ├─ PASS: "bool" (true) SHOULD = true
   │  │  ├─ PASS: "bool" (true) MAY = true
   │  │  ├─ PASS: FAIL: "bool" (true) MUST = false
   │  │  ├─ PASS: WARN: "bool" (true) SHOULD = false
   │  │  ├─ PASS: "bool" (true) MAY = false
   │  │  ├─ PASS: FAIL: "bool" (true) MUST be of type "string"
   │  │  ├─ PASS: FAIL: "bool" (true) MUST be of type "string"
   │  │  └─ PASS: FAIL: "xid" (/) MUST be of type "bool"
   │  ├─ PASS: NE
   │  │  ├─ PASS: "bool" (true) MUST != false
   │  │  ├─ PASS: FAIL: "bool" (true) MUST != true
   │  │  ├─ PASS: "bool" (true) SHOULD != false
   │  │  ├─ PASS: WARN: "bool" (true) SHOULD != true
   │  │  ├─ PASS: "bool" (true) MAY != false
   │  │  └─ PASS: "bool" (true) MAY != true
   │  ├─ PASS: LT
   │  │  ├─ PASS: FAIL: "bool" (true) MUST < false
   │  │  ├─ PASS: FAIL: "bool" (true) MUST < true
   │  │  ├─ PASS: WARN: "bool" (true) SHOULD < false
   │  │  ├─ PASS: WARN: "bool" (true) SHOULD < true
   │  │  ├─ PASS: "bool" (true) MAY < false
   │  │  └─ PASS: "bool" (true) MAY < true
   │  ├─ PASS: LE
   │  │  ├─ PASS: FAIL: "bool" (true) MUST <= false
   │  │  ├─ PASS: "bool" (true) MUST <= true
   │  │  ├─ PASS: WARN: "bool" (true) SHOULD <= false
   │  │  ├─ PASS: "bool" (true) SHOULD <= true
   │  │  ├─ PASS: "bool" (true) MAY <= false
   │  │  └─ PASS: "bool" (true) MAY <= true
   │  ├─ PASS: GT
   │  │  ├─ PASS: "bool" (true) MUST > false
   │  │  ├─ PASS: FAIL: "bool" (true) MUST > true
   │  │  ├─ PASS: "bool" (true) SHOULD > false
   │  │  ├─ PASS: WARN: "bool" (true) SHOULD > true
   │  │  ├─ PASS: "bool" (true) MAY > false
   │  │  └─ PASS: "bool" (true) MAY > true
   │  ├─ PASS: GE
   │  │  ├─ PASS: "bool" (true) MUST >= false
   │  │  ├─ PASS: "bool" (true) MUST >= true
   │  │  ├─ PASS: "bool" (true) SHOULD >= false
   │  │  ├─ PASS: "bool" (true) SHOULD >= true
   │  │  ├─ PASS: "bool" (true) MAY >= false
   │  │  └─ PASS: "bool" (true) MAY >= true
   │  └─ PASS: OPTIONAL
   │     ├─ PASS: FAIL: "bool" (true) MUST = false
   │     ├─ PASS: "bool" (true) MUST = true
   │     ├─ PASS: FAIL: "bool" (true) MUST != true
   │     └─ PASS: "foo" MUST != true (if present), and is absent
   └─ PASS: Exists checks
      ├─ PASS: MUST
      │  ├─ PASS: "xid" MUST be present
      │  ├─ PASS: "registryid" MUST be present
      │  ├─ PASS: "epoch" MUST be present
      │  ├─ PASS: "createdat" MUST be present
      │  ├─ PASS: FAIL: "xid" (/) MUST be of type "timestamp"
      │  ├─ PASS: FAIL: "foo" MUST be present, and is absent
      │  ├─ PASS: FAIL: "name" MUST be present, and is absent
      │  ├─ PASS: FAIL: "name" MUST be present, and is absent
      │  ├─ PASS: FAIL: "foo" MUST be present, and is absent
      │  ├─ PASS: FAIL: "foo" MUST be present, and is absent
      │  └─ PASS: FAIL: "epoch" (4) MUST be of type "string"
      ├─ PASS: SHOULD
      │  ├─ PASS: "xid" SHOULD be present
      │  ├─ PASS: "registryid" SHOULD be present
      │  ├─ PASS: "epoch" SHOULD be present
      │  ├─ PASS: "createdat" SHOULD be present
      │  ├─ PASS: FAIL: "xid" (/) MUST be of type "timestamp"
      │  ├─ PASS: WARN: "foo" SHOULD be present, and is absent
      │  ├─ PASS: WARN: "name" SHOULD be present, and is absent
      │  ├─ PASS: WARN: "name" SHOULD be present, and is absent
      │  ├─ PASS: WARN: "foo" SHOULD be present, and is absent
      │  ├─ PASS: WARN: "foo" SHOULD be present, and is absent
      │  └─ PASS: FAIL: "epoch" (4) MUST be of type "string"
      ├─ PASS: MAY
      │  ├─ PASS: "xid" MAY be present
      │  ├─ PASS: "registryid" MAY be present
      │  ├─ PASS: "epoch" MAY be present
      │  ├─ PASS: "createdat" MAY be present
      │  ├─ PASS: "foo" MAY be present, and is absent
      │  ├─ PASS: FAIL: "xid" (/) MUST be of type "timestamp"
      │  ├─ PASS: "name" MAY be present, and is absent
      │  ├─ PASS: "name" MAY be present, and is absent
      │  ├─ PASS: "foo" MAY be present, and is absent
      │  ├─ PASS: "foo" MAY be present, and is absent
      │  └─ PASS: FAIL: "epoch" (4) MUST be of type "string"
      ├─ PASS: MUST NOT
      │  ├─ PASS: FAIL: "xid" MUST NOT be present, but is
      │  ├─ PASS: FAIL: "registryid" MUST NOT be present, but is
      │  ├─ PASS: FAIL: "epoch" MUST NOT be present, but is
      │  ├─ PASS: FAIL: "createdat" MUST NOT be present, but is
      │  ├─ PASS: FAIL: "xid" (/) MUST be of type "timestamp"
      │  ├─ PASS: "foo" MUST NOT be present, and isn't
      │  ├─ PASS: "name" MUST NOT be present, and isn't
      │  ├─ PASS: "name" MUST NOT be present, and isn't
      │  └─ PASS: FAIL: "xid" (/) MUST be of type "int"
      ├─ PASS: SHOULD NOT
      │  ├─ PASS: WARN: "xid" SHOULD NOT be present, but is
      │  ├─ PASS: WARN: "registryid" SHOULD NOT be present, but is
      │  ├─ PASS: WARN: "epoch" SHOULD NOT be present, but is
      │  ├─ PASS: WARN: "createdat" SHOULD NOT be present, but is
      │  ├─ PASS: FAIL: "xid" (/) MUST be of type "timestamp"
      │  ├─ PASS: "foo" SHOULD NOT be present, and isn't
      │  ├─ PASS: "name" SHOULD NOT be present, and isn't
      │  ├─ PASS: "name" SHOULD NOT be present, and isn't
      │  ├─ PASS: WARN: "xid" SHOULD NOT be present, but is
      │  └─ PASS: FAIL: "xid" (/) MUST be of type "int"
      └─ PASS: MAY NOT
         ├─ PASS: "xid" MAY NOT be present, but is
         ├─ PASS: "registryid" MAY NOT be present, but is
         ├─ PASS: "epoch" MAY NOT be present, but is
         ├─ PASS: "createdat" MAY NOT be present, but is
         ├─ PASS: FAIL: "xid" (/) MUST be of type "timestamp"
         ├─ PASS: "foo" MAY NOT be present, and isn't
         ├─ PASS: FAIL: "epoch" (4) MUST be of type "string"
         ├─ PASS: "name" MAY NOT be present, and isn't
         └─ PASS: "name" MAY NOT be present, and isn't
Pass: 367   Fail: 0   Warn: 0   Skip: 0
`, ``, 0)

	// Test network issue
	XCLI(t, "conform --run sniff -s localhost:8888", "",
		`^FAIL: http://localhost:8888
└─ FAIL: Sniff
   ├─ Server URL: http://localhost:8888
   └─ FAIL: GET /
      ├─ HTTP error: There was an error talking to the server
      │  \(http://localhost:8888/\): Get "http://localhost:8888/": dial tcp
      │  .*:8888: connect: connection refused.
      ├─ HTTP body: <empty>
      ├─ Unexpected error: There was an error talking to the server
      │  \(http://localhost:8888/\): Get "http://localhost:8888/": dial tcp
      │  .*:8888: connect: connection refused.
      └─ FAIL: GET /
Pass: 0   Fail: 4   Warn: 0   Skip: 0
`, ``, 1)
}

func TestXRDownloadGet(t *testing.T) {
	reg := NewRegistry("TestXRDownloadGet")
	defer PassDeleteReg(t, reg)

	tmpDir := t.TempDir()

	XCLIServer("localhost:8181")

	XCLI(t, "model resource create files:file -g dirs:dir", "", "", "", 0)
	XCLI(t, "model resource create datas:data -g dirs --no-has-doc", "", "",
		"", 0)
	XCLI(t, "model resource create ones:one -g dirs --no-has-doc "+
		"--max-versions=1", "", "", "", 0)

	XCLI(t, "create /dirs/d1/datas/d1/versions/v1", "", "", "", 0)
	XCLI(t, "create /dirs/d1/datas/d2/versions/v1", "", "", "", 0)
	XCLI(t, "create /dirs/d1/datas/d2/versions/v2", "", "", "", 0)
	XCLI(t, "create /dirs/d1/files/f1/versions/v1 -d hi", "", "", "", 0)
	XCLI(t, "create /dirs/d1/files/f2/versions/v1 -d hi", "", "", "", 0)
	XCLI(t, "create /dirs/d1/files/f2/versions/v2 -d hi", "", "", "", 0)
	XCLI(t, "create /dirs/d1/files/f3.md/versions/v1 -d @-", `
# A header

and some text
`, "", "", 0)
	XCLI(t, "create /dirs/d1/ones/o1/versions/v1", "", "", "", 0)
	XCLI(t, "create /dirs/d2 --set name=med2", "", "", "", 0)
	XCLI(t, "update / --set name=mereg", "", "", "", 0)

	XCLI(t, "download --md2html "+tmpDir+"/", "", "", "", 0)

	fileOutputs := strings.Builder{}
	fn := func(path string, de os.DirEntry) bool {
		if de.IsDir() {
			fileOutputs.WriteString("# " + path + "/\n")
		} else {
			fileOutputs.WriteString("# " + path + "\n")
			buf, err := os.ReadFile(tmpDir + "/" + path)
			if err != nil {
				t.Errorf("Can't read %q: %s", tmpDir+"/"+path, err)
				return false
			}
			fileOutputs.WriteString(string(buf))
			if len(buf) > 0 && buf[len(buf)-1] != '\n' {
				fileOutputs.WriteString("\n")
			}
		}
		return true
	}

	XNoErr(t, DirIterator(tmpDir, fn, true))

	XEqual(t, "", txidRE.ReplaceAllString(fileOutputs.String(), "${1}xxx"), `# dirs/
# dirs/d1/
# dirs/d1/datas/
# dirs/d1/datas/d1/
# dirs/d1/datas/d1/index.html
{
  "dataid": "d1",
  "versionid": "v1",
  "self": "http://localhost:8181/dirs/d1/datas/d1",
  "xid": "/dirs/d1/datas/d1",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2026-09-10T19:11:49.476633227Z",
  "modifiedat": "2026-09-10T19:11:49.476633227Z",
  "ancestorid": "v1",

  "metaurl": "http://localhost:8181/dirs/d1/datas/d1/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/datas/d1/versions",
  "versionscount": 1
}
# dirs/d1/datas/d1/index.html.hdr
content-type: application/json
# dirs/d1/datas/d1/meta
{
  "dataid": "d1",
  "self": "http://localhost:8181/dirs/d1/datas/d1/meta",
  "xid": "/dirs/d1/datas/d1/meta",
  "epoch": 1,
  "createdat": "2026-09-10T19:11:49.476633227Z",
  "modifiedat": "2026-09-10T19:11:49.476633227Z",
  "readonly": false,

  "defaultversionid": "v1",
  "defaultversionurl": "http://localhost:8181/dirs/d1/datas/d1/versions/v1",
  "defaultversionsticky": false
}
# dirs/d1/datas/d1/meta.hdr
content-type: application/json
# dirs/d1/datas/d1/versions/
# dirs/d1/datas/d1/versions/index.html
{
  "v1": {
    "dataid": "d1",
    "versionid": "v1",
    "self": "http://localhost:8181/dirs/d1/datas/d1/versions/v1",
    "xid": "/dirs/d1/datas/d1/versions/v1",
    "epoch": 1,
    "isdefault": true,
    "createdat": "2026-09-10T19:11:49.476633227Z",
    "modifiedat": "2026-09-10T19:11:49.476633227Z",
    "ancestorid": "v1"
  }
}
# dirs/d1/datas/d1/versions/index.html.hdr
content-type: application/json
# dirs/d1/datas/d1/versions/v1/
# dirs/d1/datas/d1/versions/v1/index.html
{
  "dataid": "d1",
  "versionid": "v1",
  "self": "http://localhost:8181/dirs/d1/datas/d1/versions/v1",
  "xid": "/dirs/d1/datas/d1/versions/v1",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2026-09-10T19:11:49.476633227Z",
  "modifiedat": "2026-09-10T19:11:49.476633227Z",
  "ancestorid": "v1"
}
# dirs/d1/datas/d1/versions/v1/index.html.hdr
content-type: application/json
# dirs/d1/datas/d1/versions/v1$details
{
  "dataid": "d1",
  "versionid": "v1",
  "self": "http://localhost:8181/dirs/d1/datas/d1/versions/v1",
  "xid": "/dirs/d1/datas/d1/versions/v1",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2026-09-10T19:11:49.476633227Z",
  "modifiedat": "2026-09-10T19:11:49.476633227Z",
  "ancestorid": "v1"
}
# dirs/d1/datas/d1/versions/v1$details.hdr
content-type: application/json
# dirs/d1/datas/d1$details
{
  "dataid": "d1",
  "versionid": "v1",
  "self": "http://localhost:8181/dirs/d1/datas/d1",
  "xid": "/dirs/d1/datas/d1",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2026-09-10T19:11:49.476633227Z",
  "modifiedat": "2026-09-10T19:11:49.476633227Z",
  "ancestorid": "v1",

  "metaurl": "http://localhost:8181/dirs/d1/datas/d1/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/datas/d1/versions",
  "versionscount": 1
}
# dirs/d1/datas/d1$details.hdr
content-type: application/json
# dirs/d1/datas/d2/
# dirs/d1/datas/d2/index.html
{
  "dataid": "d2",
  "versionid": "v2",
  "self": "http://localhost:8181/dirs/d1/datas/d2",
  "xid": "/dirs/d1/datas/d2",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2026-09-10T19:11:49.64377259Z",
  "modifiedat": "2026-09-10T19:11:49.64377259Z",
  "ancestorid": "v1",

  "metaurl": "http://localhost:8181/dirs/d1/datas/d2/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/datas/d2/versions",
  "versionscount": 2
}
# dirs/d1/datas/d2/index.html.hdr
content-type: application/json
# dirs/d1/datas/d2/meta
{
  "dataid": "d2",
  "self": "http://localhost:8181/dirs/d1/datas/d2/meta",
  "xid": "/dirs/d1/datas/d2/meta",
  "epoch": 2,
  "createdat": "2026-09-10T19:11:49.564808098Z",
  "modifiedat": "2026-09-10T19:11:49.64377259Z",
  "readonly": false,

  "defaultversionid": "v2",
  "defaultversionurl": "http://localhost:8181/dirs/d1/datas/d2/versions/v2",
  "defaultversionsticky": false
}
# dirs/d1/datas/d2/meta.hdr
content-type: application/json
# dirs/d1/datas/d2/versions/
# dirs/d1/datas/d2/versions/index.html
{
  "v1": {
    "dataid": "d2",
    "versionid": "v1",
    "self": "http://localhost:8181/dirs/d1/datas/d2/versions/v1",
    "xid": "/dirs/d1/datas/d2/versions/v1",
    "epoch": 1,
    "isdefault": false,
    "createdat": "2026-09-10T19:11:49.564808098Z",
    "modifiedat": "2026-09-10T19:11:49.564808098Z",
    "ancestorid": "v1"
  },
  "v2": {
    "dataid": "d2",
    "versionid": "v2",
    "self": "http://localhost:8181/dirs/d1/datas/d2/versions/v2",
    "xid": "/dirs/d1/datas/d2/versions/v2",
    "epoch": 1,
    "isdefault": true,
    "createdat": "2026-09-10T19:11:49.64377259Z",
    "modifiedat": "2026-09-10T19:11:49.64377259Z",
    "ancestorid": "v1"
  }
}
# dirs/d1/datas/d2/versions/index.html.hdr
content-type: application/json
# dirs/d1/datas/d2/versions/v1/
# dirs/d1/datas/d2/versions/v1/index.html
{
  "dataid": "d2",
  "versionid": "v1",
  "self": "http://localhost:8181/dirs/d1/datas/d2/versions/v1",
  "xid": "/dirs/d1/datas/d2/versions/v1",
  "epoch": 1,
  "isdefault": false,
  "createdat": "2026-09-10T19:11:49.564808098Z",
  "modifiedat": "2026-09-10T19:11:49.564808098Z",
  "ancestorid": "v1"
}
# dirs/d1/datas/d2/versions/v1/index.html.hdr
content-type: application/json
# dirs/d1/datas/d2/versions/v1$details
{
  "dataid": "d2",
  "versionid": "v1",
  "self": "http://localhost:8181/dirs/d1/datas/d2/versions/v1",
  "xid": "/dirs/d1/datas/d2/versions/v1",
  "epoch": 1,
  "isdefault": false,
  "createdat": "2026-09-10T19:11:49.564808098Z",
  "modifiedat": "2026-09-10T19:11:49.564808098Z",
  "ancestorid": "v1"
}
# dirs/d1/datas/d2/versions/v1$details.hdr
content-type: application/json
# dirs/d1/datas/d2/versions/v2/
# dirs/d1/datas/d2/versions/v2/index.html
{
  "dataid": "d2",
  "versionid": "v2",
  "self": "http://localhost:8181/dirs/d1/datas/d2/versions/v2",
  "xid": "/dirs/d1/datas/d2/versions/v2",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2026-09-10T19:11:49.64377259Z",
  "modifiedat": "2026-09-10T19:11:49.64377259Z",
  "ancestorid": "v1"
}
# dirs/d1/datas/d2/versions/v2/index.html.hdr
content-type: application/json
# dirs/d1/datas/d2/versions/v2$details
{
  "dataid": "d2",
  "versionid": "v2",
  "self": "http://localhost:8181/dirs/d1/datas/d2/versions/v2",
  "xid": "/dirs/d1/datas/d2/versions/v2",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2026-09-10T19:11:49.64377259Z",
  "modifiedat": "2026-09-10T19:11:49.64377259Z",
  "ancestorid": "v1"
}
# dirs/d1/datas/d2/versions/v2$details.hdr
content-type: application/json
# dirs/d1/datas/d2$details
{
  "dataid": "d2",
  "versionid": "v2",
  "self": "http://localhost:8181/dirs/d1/datas/d2",
  "xid": "/dirs/d1/datas/d2",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2026-09-10T19:11:49.64377259Z",
  "modifiedat": "2026-09-10T19:11:49.64377259Z",
  "ancestorid": "v1",

  "metaurl": "http://localhost:8181/dirs/d1/datas/d2/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/datas/d2/versions",
  "versionscount": 2
}
# dirs/d1/datas/d2$details.hdr
content-type: application/json
# dirs/d1/datas/index.html
{
  "d1": {
    "dataid": "d1",
    "versionid": "v1",
    "self": "http://localhost:8181/dirs/d1/datas/d1",
    "xid": "/dirs/d1/datas/d1",
    "epoch": 1,
    "isdefault": true,
    "createdat": "2026-09-10T19:11:49.476633227Z",
    "modifiedat": "2026-09-10T19:11:49.476633227Z",
    "ancestorid": "v1",

    "metaurl": "http://localhost:8181/dirs/d1/datas/d1/meta",

    "versionsurl": "http://localhost:8181/dirs/d1/datas/d1/versions",
    "versionscount": 1
  },
  "d2": {
    "dataid": "d2",
    "versionid": "v2",
    "self": "http://localhost:8181/dirs/d1/datas/d2",
    "xid": "/dirs/d1/datas/d2",
    "epoch": 1,
    "isdefault": true,
    "createdat": "2026-09-10T19:11:49.64377259Z",
    "modifiedat": "2026-09-10T19:11:49.64377259Z",
    "ancestorid": "v1",

    "metaurl": "http://localhost:8181/dirs/d1/datas/d2/meta",

    "versionsurl": "http://localhost:8181/dirs/d1/datas/d2/versions",
    "versionscount": 2
  }
}
# dirs/d1/datas/index.html.hdr
content-type: application/json
# dirs/d1/files/
# dirs/d1/files/f1/
# dirs/d1/files/f1/index.html
hi
# dirs/d1/files/f1/meta
{
  "fileid": "f1",
  "self": "http://localhost:8181/dirs/d1/files/f1/meta",
  "xid": "/dirs/d1/files/f1/meta",
  "epoch": 1,
  "createdat": "2026-09-10T19:11:49.712352951Z",
  "modifiedat": "2026-09-10T19:11:49.712352951Z",
  "readonly": false,

  "defaultversionid": "v1",
  "defaultversionurl": "http://localhost:8181/dirs/d1/files/f1/versions/v1$details",
  "defaultversionsticky": false
}
# dirs/d1/files/f1/meta.hdr
content-type: application/json
# dirs/d1/files/f1/versions/
# dirs/d1/files/f1/versions/index.html
{
  "v1": {
    "fileid": "f1",
    "versionid": "v1",
    "self": "http://localhost:8181/dirs/d1/files/f1/versions/v1$details",
    "xid": "/dirs/d1/files/f1/versions/v1",
    "epoch": 1,
    "isdefault": true,
    "createdat": "2026-09-10T19:11:49.712352951Z",
    "modifiedat": "2026-09-10T19:11:49.712352951Z",
    "ancestorid": "v1",

    "documenturl": "http://localhost:8181/dirs/d1/files/f1/versions/v1"
  }
}
# dirs/d1/files/f1/versions/index.html.hdr
content-type: application/json
# dirs/d1/files/f1/versions/v1/
# dirs/d1/files/f1/versions/v1/index.html
hi
# dirs/d1/files/f1/versions/v1$details
{
  "fileid": "f1",
  "versionid": "v1",
  "self": "http://localhost:8181/dirs/d1/files/f1/versions/v1$details",
  "xid": "/dirs/d1/files/f1/versions/v1",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2026-09-10T19:11:49.712352951Z",
  "modifiedat": "2026-09-10T19:11:49.712352951Z",
  "ancestorid": "v1",

  "documenturl": "http://localhost:8181/dirs/d1/files/f1/versions/v1"
}
# dirs/d1/files/f1/versions/v1$details.hdr
content-type: application/json
# dirs/d1/files/f1/versions/v1.hdr
content-disposition:inline; filename="f1"
content-length:2
content-location:dirs/d1/files/f1/versions/v1
xregistry-ancestorid:v1
xregistry-createdat:2026-09-10T19:11:49.712352951Z
xregistry-detailsurl:http://localhost:8181/dirs/d1/files/f1/versions/v1$details
xregistry-documenturl:http://localhost:8181/dirs/d1/files/f1/versions/v1
xregistry-epoch:1
xregistry-fileid:f1
xregistry-isdefault:true
xregistry-modifiedat:2026-09-10T19:11:49.712352951Z
xregistry-self:dirs/d1/files/f1/versions/v1
xregistry-txid:xxx
xregistry-versionid:v1
xregistry-xid:/dirs/d1/files/f1/versions/v1
# dirs/d1/files/f1$details
{
  "fileid": "f1",
  "versionid": "v1",
  "self": "http://localhost:8181/dirs/d1/files/f1$details",
  "xid": "/dirs/d1/files/f1",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2026-09-10T19:11:49.712352951Z",
  "modifiedat": "2026-09-10T19:11:49.712352951Z",
  "ancestorid": "v1",

  "documenturl": "http://localhost:8181/dirs/d1/files/f1",

  "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
  "versionscount": 1
}
# dirs/d1/files/f1$details.hdr
content-type: application/json
# dirs/d1/files/f1.hdr
content-disposition:inline; filename="f1"
content-length:2
content-location:dirs/d1/files/f1/versions/v1
xregistry-ancestorid:v1
xregistry-createdat:2026-09-10T19:11:49.712352951Z
xregistry-detailsurl:http://localhost:8181/dirs/d1/files/f1$details
xregistry-documenturl:http://localhost:8181/dirs/d1/files/f1
xregistry-epoch:1
xregistry-fileid:f1
xregistry-isdefault:true
xregistry-metaurl:dirs/d1/files/f1/meta
xregistry-modifiedat:2026-09-10T19:11:49.712352951Z
xregistry-self:dirs/d1/files/f1
xregistry-txid:xxx
xregistry-versionid:v1
xregistry-versionscount:1
xregistry-versionsurl:dirs/d1/files/f1/versions
xregistry-xid:/dirs/d1/files/f1
# dirs/d1/files/f2/
# dirs/d1/files/f2/index.html
hi
# dirs/d1/files/f2/meta
{
  "fileid": "f2",
  "self": "http://localhost:8181/dirs/d1/files/f2/meta",
  "xid": "/dirs/d1/files/f2/meta",
  "epoch": 2,
  "createdat": "2026-09-10T19:11:49.799020789Z",
  "modifiedat": "2026-09-10T19:11:49.884833835Z",
  "readonly": false,

  "defaultversionid": "v2",
  "defaultversionurl": "http://localhost:8181/dirs/d1/files/f2/versions/v2$details",
  "defaultversionsticky": false
}
# dirs/d1/files/f2/meta.hdr
content-type: application/json
# dirs/d1/files/f2/versions/
# dirs/d1/files/f2/versions/index.html
{
  "v1": {
    "fileid": "f2",
    "versionid": "v1",
    "self": "http://localhost:8181/dirs/d1/files/f2/versions/v1$details",
    "xid": "/dirs/d1/files/f2/versions/v1",
    "epoch": 1,
    "isdefault": false,
    "createdat": "2026-09-10T19:11:49.799020789Z",
    "modifiedat": "2026-09-10T19:11:49.799020789Z",
    "ancestorid": "v1",

    "documenturl": "http://localhost:8181/dirs/d1/files/f2/versions/v1"
  },
  "v2": {
    "fileid": "f2",
    "versionid": "v2",
    "self": "http://localhost:8181/dirs/d1/files/f2/versions/v2$details",
    "xid": "/dirs/d1/files/f2/versions/v2",
    "epoch": 1,
    "isdefault": true,
    "createdat": "2026-09-10T19:11:49.884833835Z",
    "modifiedat": "2026-09-10T19:11:49.884833835Z",
    "ancestorid": "v1",

    "documenturl": "http://localhost:8181/dirs/d1/files/f2/versions/v2"
  }
}
# dirs/d1/files/f2/versions/index.html.hdr
content-type: application/json
# dirs/d1/files/f2/versions/v1/
# dirs/d1/files/f2/versions/v1/index.html
hi
# dirs/d1/files/f2/versions/v1$details
{
  "fileid": "f2",
  "versionid": "v1",
  "self": "http://localhost:8181/dirs/d1/files/f2/versions/v1$details",
  "xid": "/dirs/d1/files/f2/versions/v1",
  "epoch": 1,
  "isdefault": false,
  "createdat": "2026-09-10T19:11:49.799020789Z",
  "modifiedat": "2026-09-10T19:11:49.799020789Z",
  "ancestorid": "v1",

  "documenturl": "http://localhost:8181/dirs/d1/files/f2/versions/v1"
}
# dirs/d1/files/f2/versions/v1$details.hdr
content-type: application/json
# dirs/d1/files/f2/versions/v1.hdr
content-disposition:inline; filename="f2"
content-length:2
content-location:dirs/d1/files/f2/versions/v1
xregistry-ancestorid:v1
xregistry-createdat:2026-09-10T19:11:49.799020789Z
xregistry-detailsurl:http://localhost:8181/dirs/d1/files/f2/versions/v1$details
xregistry-documenturl:http://localhost:8181/dirs/d1/files/f2/versions/v1
xregistry-epoch:1
xregistry-fileid:f2
xregistry-isdefault:false
xregistry-modifiedat:2026-09-10T19:11:49.799020789Z
xregistry-self:dirs/d1/files/f2/versions/v1
xregistry-txid:xxx
xregistry-versionid:v1
xregistry-xid:/dirs/d1/files/f2/versions/v1
# dirs/d1/files/f2/versions/v2/
# dirs/d1/files/f2/versions/v2/index.html
hi
# dirs/d1/files/f2/versions/v2$details
{
  "fileid": "f2",
  "versionid": "v2",
  "self": "http://localhost:8181/dirs/d1/files/f2/versions/v2$details",
  "xid": "/dirs/d1/files/f2/versions/v2",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2026-09-10T19:11:49.884833835Z",
  "modifiedat": "2026-09-10T19:11:49.884833835Z",
  "ancestorid": "v1",

  "documenturl": "http://localhost:8181/dirs/d1/files/f2/versions/v2"
}
# dirs/d1/files/f2/versions/v2$details.hdr
content-type: application/json
# dirs/d1/files/f2/versions/v2.hdr
content-disposition:inline; filename="f2"
content-length:2
content-location:dirs/d1/files/f2/versions/v2
xregistry-ancestorid:v1
xregistry-createdat:2026-09-10T19:11:49.884833835Z
xregistry-detailsurl:http://localhost:8181/dirs/d1/files/f2/versions/v2$details
xregistry-documenturl:http://localhost:8181/dirs/d1/files/f2/versions/v2
xregistry-epoch:1
xregistry-fileid:f2
xregistry-isdefault:true
xregistry-modifiedat:2026-09-10T19:11:49.884833835Z
xregistry-self:dirs/d1/files/f2/versions/v2
xregistry-txid:xxx
xregistry-versionid:v2
xregistry-xid:/dirs/d1/files/f2/versions/v2
# dirs/d1/files/f2$details
{
  "fileid": "f2",
  "versionid": "v2",
  "self": "http://localhost:8181/dirs/d1/files/f2$details",
  "xid": "/dirs/d1/files/f2",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2026-09-10T19:11:49.884833835Z",
  "modifiedat": "2026-09-10T19:11:49.884833835Z",
  "ancestorid": "v1",

  "documenturl": "http://localhost:8181/dirs/d1/files/f2",

  "metaurl": "http://localhost:8181/dirs/d1/files/f2/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/files/f2/versions",
  "versionscount": 2
}
# dirs/d1/files/f2$details.hdr
content-type: application/json
# dirs/d1/files/f2.hdr
content-disposition:inline; filename="f2"
content-length:2
content-location:dirs/d1/files/f2/versions/v2
xregistry-ancestorid:v1
xregistry-createdat:2026-09-10T19:11:49.884833835Z
xregistry-detailsurl:http://localhost:8181/dirs/d1/files/f2$details
xregistry-documenturl:http://localhost:8181/dirs/d1/files/f2
xregistry-epoch:1
xregistry-fileid:f2
xregistry-isdefault:true
xregistry-metaurl:dirs/d1/files/f2/meta
xregistry-modifiedat:2026-09-10T19:11:49.884833835Z
xregistry-self:dirs/d1/files/f2
xregistry-txid:xxx
xregistry-versionid:v2
xregistry-versionscount:2
xregistry-versionsurl:dirs/d1/files/f2/versions
xregistry-xid:/dirs/d1/files/f2
# dirs/d1/files/f3.html
<html>
<head>
<style>
  .anchor {
    font-size: 12px ;
    vertical-align: middle ;
    text-decoration: none ;
  }
  body {
    font-family: sans-serif ;
    font-size: 16px ;
    line-height: 1.5 ;
    padding: 5% 10% 5% 10% ;
  }
  pre {
    font-size: 80% ;
    background-color: #f2f2f2 ;
    padding: 12px ;
  }
  code {
    font-size: 85% ;
    background-color: #f2f2f2 ;
    padding: .2em .4em ;
  }
  pre code {
    font-size: inherit ;
    background-color: inherit ;
    padding: 0px ;
  }
  table {
    border: 1px solid lightgray ;
    border-collapse: collapse ;
    border-spacing: 0px ;
    line-height: 24px ;
  }
  tr:nth-child(even) {
    background-color: #f2f2f2 ;
  }
  td,th {
    border: 1px solid lightgray ;
    padding: 5px ;
  }
  td code, th code {
    font-size: inherit ;
  }
</style>

</head>
<h1 id="a-header">A header <a class="anchor" href="#a-header">🔗</a></h1>
<p>and some text</p>

</html>
# dirs/d1/files/f3.md/
# dirs/d1/files/f3.md/index.html

# A header

and some text
# dirs/d1/files/f3.md/meta
{
  "fileid": "f3.md",
  "self": "http://localhost:8181/dirs/d1/files/f3.md/meta",
  "xid": "/dirs/d1/files/f3.md/meta",
  "epoch": 1,
  "createdat": "2026-09-10T19:11:49.956542808Z",
  "modifiedat": "2026-09-10T19:11:49.956542808Z",
  "readonly": false,

  "defaultversionid": "v1",
  "defaultversionurl": "http://localhost:8181/dirs/d1/files/f3.md/versions/v1$details",
  "defaultversionsticky": false
}
# dirs/d1/files/f3.md/meta.hdr
content-type: application/json
# dirs/d1/files/f3.md/versions/
# dirs/d1/files/f3.md/versions/index.html
{
  "v1": {
    "fileid": "f3.md",
    "versionid": "v1",
    "self": "http://localhost:8181/dirs/d1/files/f3.md/versions/v1$details",
    "xid": "/dirs/d1/files/f3.md/versions/v1",
    "epoch": 1,
    "isdefault": true,
    "createdat": "2026-09-10T19:11:49.956542808Z",
    "modifiedat": "2026-09-10T19:11:49.956542808Z",
    "ancestorid": "v1",

    "documenturl": "http://localhost:8181/dirs/d1/files/f3.md/versions/v1"
  }
}
# dirs/d1/files/f3.md/versions/index.html.hdr
content-type: application/json
# dirs/d1/files/f3.md/versions/v1/
# dirs/d1/files/f3.md/versions/v1/index.html

# A header

and some text
# dirs/d1/files/f3.md/versions/v1$details
{
  "fileid": "f3.md",
  "versionid": "v1",
  "self": "http://localhost:8181/dirs/d1/files/f3.md/versions/v1$details",
  "xid": "/dirs/d1/files/f3.md/versions/v1",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2026-09-10T19:11:49.956542808Z",
  "modifiedat": "2026-09-10T19:11:49.956542808Z",
  "ancestorid": "v1",

  "documenturl": "http://localhost:8181/dirs/d1/files/f3.md/versions/v1"
}
# dirs/d1/files/f3.md/versions/v1$details.hdr
content-type: application/json
# dirs/d1/files/f3.md/versions/v1.hdr
content-disposition:inline; filename="f3.md"
content-length:27
content-location:dirs/d1/files/f3.md/versions/v1
xregistry-ancestorid:v1
xregistry-createdat:2026-09-10T19:11:49.956542808Z
xregistry-detailsurl:http://localhost:8181/dirs/d1/files/f3.md/versions/v1$details
xregistry-documenturl:http://localhost:8181/dirs/d1/files/f3.md/versions/v1
xregistry-epoch:1
xregistry-fileid:f3.md
xregistry-isdefault:true
xregistry-modifiedat:2026-09-10T19:11:49.956542808Z
xregistry-self:dirs/d1/files/f3.md/versions/v1
xregistry-txid:xxx
xregistry-versionid:v1
xregistry-xid:/dirs/d1/files/f3.md/versions/v1
# dirs/d1/files/f3.md$details
{
  "fileid": "f3.md",
  "versionid": "v1",
  "self": "http://localhost:8181/dirs/d1/files/f3.md$details",
  "xid": "/dirs/d1/files/f3.md",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2026-09-10T19:11:49.956542808Z",
  "modifiedat": "2026-09-10T19:11:49.956542808Z",
  "ancestorid": "v1",

  "documenturl": "http://localhost:8181/dirs/d1/files/f3.md",

  "metaurl": "http://localhost:8181/dirs/d1/files/f3.md/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/files/f3.md/versions",
  "versionscount": 1
}
# dirs/d1/files/f3.md$details.hdr
content-type: application/json
# dirs/d1/files/f3.md.hdr
content-disposition:inline; filename="f3.md"
content-length:27
content-location:dirs/d1/files/f3.md/versions/v1
xregistry-ancestorid:v1
xregistry-createdat:2026-09-10T19:11:49.956542808Z
xregistry-detailsurl:http://localhost:8181/dirs/d1/files/f3.md$details
xregistry-documenturl:http://localhost:8181/dirs/d1/files/f3.md
xregistry-epoch:1
xregistry-fileid:f3.md
xregistry-isdefault:true
xregistry-metaurl:dirs/d1/files/f3.md/meta
xregistry-modifiedat:2026-09-10T19:11:49.956542808Z
xregistry-self:dirs/d1/files/f3.md
xregistry-txid:xxx
xregistry-versionid:v1
xregistry-versionscount:1
xregistry-versionsurl:dirs/d1/files/f3.md/versions
xregistry-xid:/dirs/d1/files/f3.md
# dirs/d1/files/index.html
{
  "f1": {
    "fileid": "f1",
    "versionid": "v1",
    "self": "http://localhost:8181/dirs/d1/files/f1$details",
    "xid": "/dirs/d1/files/f1",
    "epoch": 1,
    "isdefault": true,
    "createdat": "2026-09-10T19:11:49.712352951Z",
    "modifiedat": "2026-09-10T19:11:49.712352951Z",
    "ancestorid": "v1",

    "documenturl": "http://localhost:8181/dirs/d1/files/f1",

    "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",

    "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
    "versionscount": 1
  },
  "f2": {
    "fileid": "f2",
    "versionid": "v2",
    "self": "http://localhost:8181/dirs/d1/files/f2$details",
    "xid": "/dirs/d1/files/f2",
    "epoch": 1,
    "isdefault": true,
    "createdat": "2026-09-10T19:11:49.884833835Z",
    "modifiedat": "2026-09-10T19:11:49.884833835Z",
    "ancestorid": "v1",

    "documenturl": "http://localhost:8181/dirs/d1/files/f2",

    "metaurl": "http://localhost:8181/dirs/d1/files/f2/meta",

    "versionsurl": "http://localhost:8181/dirs/d1/files/f2/versions",
    "versionscount": 2
  },
  "f3.md": {
    "fileid": "f3.md",
    "versionid": "v1",
    "self": "http://localhost:8181/dirs/d1/files/f3.md$details",
    "xid": "/dirs/d1/files/f3.md",
    "epoch": 1,
    "isdefault": true,
    "createdat": "2026-09-10T19:11:49.956542808Z",
    "modifiedat": "2026-09-10T19:11:49.956542808Z",
    "ancestorid": "v1",

    "documenturl": "http://localhost:8181/dirs/d1/files/f3.md",

    "metaurl": "http://localhost:8181/dirs/d1/files/f3.md/meta",

    "versionsurl": "http://localhost:8181/dirs/d1/files/f3.md/versions",
    "versionscount": 1
  }
}
# dirs/d1/files/index.html.hdr
content-type: application/json
# dirs/d1/index.html
{
  "dirid": "d1",
  "self": "http://localhost:8181/dirs/d1",
  "xid": "/dirs/d1",
  "epoch": 6,
  "createdat": "2026-09-10T19:11:49.476633227Z",
  "modifiedat": "2026-09-10T19:11:50.050600287Z",

  "datasurl": "http://localhost:8181/dirs/d1/datas",
  "datascount": 2,
  "filesurl": "http://localhost:8181/dirs/d1/files",
  "filescount": 3,
  "onesurl": "http://localhost:8181/dirs/d1/ones",
  "onescount": 1
}
# dirs/d1/index.html.hdr
content-type: application/json
# dirs/d1/ones/
# dirs/d1/ones/index.html
{
  "o1": {
    "oneid": "o1",
    "versionid": "v1",
    "self": "http://localhost:8181/dirs/d1/ones/o1",
    "xid": "/dirs/d1/ones/o1",
    "epoch": 1,
    "isdefault": true,
    "createdat": "2026-09-10T19:11:50.050600287Z",
    "modifiedat": "2026-09-10T19:11:50.050600287Z",
    "ancestorid": "v1",

    "metaurl": "http://localhost:8181/dirs/d1/ones/o1/meta",

    "versionsurl": "http://localhost:8181/dirs/d1/ones/o1/versions",
    "versionscount": 1
  }
}
# dirs/d1/ones/index.html.hdr
content-type: application/json
# dirs/d1/ones/o1/
# dirs/d1/ones/o1/index.html
{
  "oneid": "o1",
  "versionid": "v1",
  "self": "http://localhost:8181/dirs/d1/ones/o1",
  "xid": "/dirs/d1/ones/o1",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2026-09-10T19:11:50.050600287Z",
  "modifiedat": "2026-09-10T19:11:50.050600287Z",
  "ancestorid": "v1",

  "metaurl": "http://localhost:8181/dirs/d1/ones/o1/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/ones/o1/versions",
  "versionscount": 1
}
# dirs/d1/ones/o1/index.html.hdr
content-type: application/json
# dirs/d1/ones/o1/meta
{
  "oneid": "o1",
  "self": "http://localhost:8181/dirs/d1/ones/o1/meta",
  "xid": "/dirs/d1/ones/o1/meta",
  "epoch": 1,
  "createdat": "2026-09-10T19:11:50.050600287Z",
  "modifiedat": "2026-09-10T19:11:50.050600287Z",
  "readonly": false,

  "defaultversionid": "v1",
  "defaultversionurl": "http://localhost:8181/dirs/d1/ones/o1/versions/v1",
  "defaultversionsticky": false
}
# dirs/d1/ones/o1/meta.hdr
content-type: application/json
# dirs/d1/ones/o1/versions/
# dirs/d1/ones/o1/versions/index.html
{
  "v1": {
    "oneid": "o1",
    "versionid": "v1",
    "self": "http://localhost:8181/dirs/d1/ones/o1/versions/v1",
    "xid": "/dirs/d1/ones/o1/versions/v1",
    "epoch": 1,
    "isdefault": true,
    "createdat": "2026-09-10T19:11:50.050600287Z",
    "modifiedat": "2026-09-10T19:11:50.050600287Z",
    "ancestorid": "v1"
  }
}
# dirs/d1/ones/o1/versions/index.html.hdr
content-type: application/json
# dirs/d1/ones/o1/versions/v1/
# dirs/d1/ones/o1/versions/v1/index.html
{
  "oneid": "o1",
  "versionid": "v1",
  "self": "http://localhost:8181/dirs/d1/ones/o1/versions/v1",
  "xid": "/dirs/d1/ones/o1/versions/v1",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2026-09-10T19:11:50.050600287Z",
  "modifiedat": "2026-09-10T19:11:50.050600287Z",
  "ancestorid": "v1"
}
# dirs/d1/ones/o1/versions/v1/index.html.hdr
content-type: application/json
# dirs/d1/ones/o1/versions/v1$details
{
  "oneid": "o1",
  "versionid": "v1",
  "self": "http://localhost:8181/dirs/d1/ones/o1/versions/v1",
  "xid": "/dirs/d1/ones/o1/versions/v1",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2026-09-10T19:11:50.050600287Z",
  "modifiedat": "2026-09-10T19:11:50.050600287Z",
  "ancestorid": "v1"
}
# dirs/d1/ones/o1/versions/v1$details.hdr
content-type: application/json
# dirs/d1/ones/o1$details
{
  "oneid": "o1",
  "versionid": "v1",
  "self": "http://localhost:8181/dirs/d1/ones/o1",
  "xid": "/dirs/d1/ones/o1",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2026-09-10T19:11:50.050600287Z",
  "modifiedat": "2026-09-10T19:11:50.050600287Z",
  "ancestorid": "v1",

  "metaurl": "http://localhost:8181/dirs/d1/ones/o1/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/ones/o1/versions",
  "versionscount": 1
}
# dirs/d1/ones/o1$details.hdr
content-type: application/json
# dirs/d2/
# dirs/d2/datas/
# dirs/d2/datas/index.html
{}
# dirs/d2/datas/index.html.hdr
content-type: application/json
# dirs/d2/files/
# dirs/d2/files/index.html
{}
# dirs/d2/files/index.html.hdr
content-type: application/json
# dirs/d2/index.html
{
  "dirid": "d2",
  "self": "http://localhost:8181/dirs/d2",
  "xid": "/dirs/d2",
  "epoch": 1,
  "name": "med2",
  "createdat": "2026-09-10T19:11:50.148754035Z",
  "modifiedat": "2026-09-10T19:11:50.148754035Z",

  "datasurl": "http://localhost:8181/dirs/d2/datas",
  "datascount": 0,
  "filesurl": "http://localhost:8181/dirs/d2/files",
  "filescount": 0,
  "onesurl": "http://localhost:8181/dirs/d2/ones",
  "onescount": 0
}
# dirs/d2/index.html.hdr
content-type: application/json
# dirs/d2/ones/
# dirs/d2/ones/index.html
{}
# dirs/d2/ones/index.html.hdr
content-type: application/json
# dirs/index.html
{
  "d1": {
    "dirid": "d1",
    "self": "http://localhost:8181/dirs/d1",
    "xid": "/dirs/d1",
    "epoch": 6,
    "createdat": "2026-09-10T19:11:49.476633227Z",
    "modifiedat": "2026-09-10T19:11:50.050600287Z",

    "datasurl": "http://localhost:8181/dirs/d1/datas",
    "datascount": 2,
    "filesurl": "http://localhost:8181/dirs/d1/files",
    "filescount": 3,
    "onesurl": "http://localhost:8181/dirs/d1/ones",
    "onescount": 1
  },
  "d2": {
    "dirid": "d2",
    "self": "http://localhost:8181/dirs/d2",
    "xid": "/dirs/d2",
    "epoch": 1,
    "name": "med2",
    "createdat": "2026-09-10T19:11:50.148754035Z",
    "modifiedat": "2026-09-10T19:11:50.148754035Z",

    "datasurl": "http://localhost:8181/dirs/d2/datas",
    "datascount": 0,
    "filesurl": "http://localhost:8181/dirs/d2/files",
    "filescount": 0,
    "onesurl": "http://localhost:8181/dirs/d2/ones",
    "onescount": 0
  }
}
# dirs/index.html.hdr
content-type: application/json
# index.html
{
  "specversion": "$SPECVERSION",
  "registryid": "TestXRDownloadGet",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 7,
  "name": "mereg",
  "createdat": "2026-09-10T19:11:49.259808852Z",
  "modifiedat": "2026-09-10T19:11:50.217985328Z",

  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 2
}
# index.html.hdr
content-type: application/json
`)

	tmpDir = t.TempDir()

	XCLI(t, "download --md2html --min "+tmpDir+"/", "", "", "", 0)

	fileOutputs.Reset()
	XNoErr(t, DirIterator(tmpDir, fn, true))

	XEqual(t, "", fileOutputs.String(), `# dirs/
# dirs/d1/
# dirs/d1/datas/
# dirs/d1/datas/d1/
# dirs/d1/datas/d1/meta
{
  "defaultversionid": "v1"
}
# dirs/d1/datas/d1/versions/
# dirs/d1/datas/d1/versions/v1$details
{
  "ancestorid": "v1"
}
# dirs/d1/datas/d2/
# dirs/d1/datas/d2/meta
{
  "defaultversionid": "v2"
}
# dirs/d1/datas/d2/versions/
# dirs/d1/datas/d2/versions/v1$details
{
  "ancestorid": "v1"
}
# dirs/d1/datas/d2/versions/v2$details
{
  "ancestorid": "v1"
}
# dirs/d1/files/
# dirs/d1/files/f1/
# dirs/d1/files/f1/meta
{
  "defaultversionid": "v1"
}
# dirs/d1/files/f1/versions/
# dirs/d1/files/f1/versions/v1/
# dirs/d1/files/f1/versions/v1/document
hi
# dirs/d1/files/f1/versions/v1$details
{
  "ancestorid": "v1",

  "documenturl": "http://localhost:8181/dirs/d1/files/f1/versions/v1"
}
# dirs/d1/files/f2/
# dirs/d1/files/f2/meta
{
  "defaultversionid": "v2"
}
# dirs/d1/files/f2/versions/
# dirs/d1/files/f2/versions/v1/
# dirs/d1/files/f2/versions/v1/document
hi
# dirs/d1/files/f2/versions/v1$details
{
  "ancestorid": "v1",

  "documenturl": "http://localhost:8181/dirs/d1/files/f2/versions/v1"
}
# dirs/d1/files/f2/versions/v2/
# dirs/d1/files/f2/versions/v2/document
hi
# dirs/d1/files/f2/versions/v2$details
{
  "ancestorid": "v1",

  "documenturl": "http://localhost:8181/dirs/d1/files/f2/versions/v2"
}
# dirs/d1/files/f3.md/
# dirs/d1/files/f3.md/meta
{
  "defaultversionid": "v1"
}
# dirs/d1/files/f3.md/versions/
# dirs/d1/files/f3.md/versions/v1/
# dirs/d1/files/f3.md/versions/v1/document

# A header

and some text
# dirs/d1/files/f3.md/versions/v1$details
{
  "ancestorid": "v1",

  "documenturl": "http://localhost:8181/dirs/d1/files/f3.md/versions/v1"
}
# dirs/d1/ones/
# dirs/d1/ones/o1/
# dirs/d1/ones/o1/meta
{
  "defaultversionid": "v1"
}
# dirs/d1/ones/o1/versions/
# dirs/d1/ones/o1/versions/v1$details
{
  "ancestorid": "v1"
}
# dirs/d2/
# dirs/d2/document
{
  "name": "med2"
}
# document
{
  "name": "mereg"
}
`)

	XCLI(t, "get / --min", "", `{
  "registryid": "TestXRDownloadGet",
  "xid": "/",
  "name": "mereg",
  "createdat": "2026-09-29T19:46:59.988346045Z",
  "modifiedat": "2026-09-29T19:47:00.584252698Z",

  "dirscount": 2
}
`, "", 0)

	XCLI(t, "get /dirs --min", "", `{
  "d1": {
    "xid": "/dirs/d1",
    "createdat": "2026-09-29T19:47:49.998529431Z",
    "modifiedat": "2026-09-29T19:47:50.358900036Z",

    "datascount": 2,
    "filescount": 3,
    "onescount": 1
  },
  "d2": {
    "xid": "/dirs/d2",
    "name": "med2",
    "createdat": "2026-09-29T19:47:50.418314392Z",
    "modifiedat": "2026-09-29T19:47:50.418314392Z",

    "datascount": 0,
    "filescount": 0,
    "onescount": 0
  }
}
`, "", 0)

	XCLI(t, "get / --inline= --min", "", `{
  "registryid": "TestXRDownloadGet",
  "xid": "/",
  "name": "mereg",
  "createdat": "2026-09-29T19:48:22.116704747Z",
  "modifiedat": "2026-09-29T19:48:22.700134214Z",

  "dirs": {
    "d1": {
      "xid": "/dirs/d1",
      "createdat": "2026-09-29T19:48:22.248371057Z",
      "modifiedat": "2026-09-29T19:48:22.604766622Z",

      "datas": {
        "d1": {
          "meta": {
            "xid": "/dirs/d1/datas/d1/meta",
            "createdat": "2026-09-29T19:48:22.248371057Z",
            "modifiedat": "2026-09-29T19:48:22.248371057Z",

            "defaultversionid": "v1"
          },
          "versions": {
            "v1": {
              "xid": "/dirs/d1/datas/d1/versions/v1",
              "isdefault": true,
              "createdat": "2026-09-29T19:48:22.248371057Z",
              "modifiedat": "2026-09-29T19:48:22.248371057Z",
              "ancestorid": "v1"
            }
          }
        },
        "d2": {
          "meta": {
            "xid": "/dirs/d1/datas/d2/meta",
            "createdat": "2026-09-29T19:48:22.303926502Z",
            "modifiedat": "2026-09-29T19:48:22.353980008Z",

            "defaultversionid": "v2"
          },
          "versions": {
            "v1": {
              "xid": "/dirs/d1/datas/d2/versions/v1",
              "createdat": "2026-09-29T19:48:22.303926502Z",
              "modifiedat": "2026-09-29T19:48:22.303926502Z",
              "ancestorid": "v1"
            },
            "v2": {
              "xid": "/dirs/d1/datas/d2/versions/v2",
              "isdefault": true,
              "createdat": "2026-09-29T19:48:22.353980008Z",
              "modifiedat": "2026-09-29T19:48:22.353980008Z",
              "ancestorid": "v1"
            }
          }
        }
      },
      "files": {
        "f1": {
          "meta": {
            "xid": "/dirs/d1/files/f1/meta",
            "createdat": "2026-09-29T19:48:22.398575841Z",
            "modifiedat": "2026-09-29T19:48:22.398575841Z",

            "defaultversionid": "v1"
          },
          "versions": {
            "v1": {
              "xid": "/dirs/d1/files/f1/versions/v1",
              "isdefault": true,
              "createdat": "2026-09-29T19:48:22.398575841Z",
              "modifiedat": "2026-09-29T19:48:22.398575841Z",
              "ancestorid": "v1",

              "filebase64": "aGk=",
              "documenturl": "http://localhost:8181/dirs/d1/files/f1/versions/v1"
            }
          }
        },
        "f2": {
          "meta": {
            "xid": "/dirs/d1/files/f2/meta",
            "createdat": "2026-09-29T19:48:22.450740332Z",
            "modifiedat": "2026-09-29T19:48:22.502983824Z",

            "defaultversionid": "v2"
          },
          "versions": {
            "v1": {
              "xid": "/dirs/d1/files/f2/versions/v1",
              "createdat": "2026-09-29T19:48:22.450740332Z",
              "modifiedat": "2026-09-29T19:48:22.450740332Z",
              "ancestorid": "v1",

              "filebase64": "aGk=",
              "documenturl": "http://localhost:8181/dirs/d1/files/f2/versions/v1"
            },
            "v2": {
              "xid": "/dirs/d1/files/f2/versions/v2",
              "isdefault": true,
              "createdat": "2026-09-29T19:48:22.502983824Z",
              "modifiedat": "2026-09-29T19:48:22.502983824Z",
              "ancestorid": "v1",

              "filebase64": "aGk=",
              "documenturl": "http://localhost:8181/dirs/d1/files/f2/versions/v2"
            }
          }
        },
        "f3.md": {
          "meta": {
            "xid": "/dirs/d1/files/f3.md/meta",
            "createdat": "2026-09-29T19:48:22.550208222Z",
            "modifiedat": "2026-09-29T19:48:22.550208222Z",

            "defaultversionid": "v1"
          },
          "versions": {
            "v1": {
              "xid": "/dirs/d1/files/f3.md/versions/v1",
              "isdefault": true,
              "createdat": "2026-09-29T19:48:22.550208222Z",
              "modifiedat": "2026-09-29T19:48:22.550208222Z",
              "ancestorid": "v1",

              "filebase64": "CiMgQSBoZWFkZXIKCmFuZCBzb21lIHRleHQK",
              "documenturl": "http://localhost:8181/dirs/d1/files/f3.md/versions/v1"
            }
          }
        }
      },
      "ones": {
        "o1": {
          "versionid": "v1",
          "xid": "/dirs/d1/ones/o1",
          "createdat": "2026-09-29T19:48:22.604766622Z",
          "modifiedat": "2026-09-29T19:48:22.604766622Z",

          "meta": {
            "xid": "/dirs/d1/ones/o1/meta",
            "createdat": "2026-09-29T19:48:22.604766622Z",
            "modifiedat": "2026-09-29T19:48:22.604766622Z",

            "defaultversionid": "v1"
          }
        }
      }
    },
    "d2": {
      "xid": "/dirs/d2",
      "name": "med2",
      "createdat": "2026-09-29T19:48:22.659749284Z",
      "modifiedat": "2026-09-29T19:48:22.659749284Z"
    }
  }
}
`, "", 0)
}

func TestXRRawJSON(t *testing.T) {
	reg := NewRegistry("TestXRRawJSON")
	defer PassDeleteReg(t, reg)

	XCLIServer("localhost:8282/xreg")

	// Should be pretty-printed
	XCLI(t, "get /", "", `{
  "registryid": "testXReg",
  "xid": "/",
  "epoch": 666
}
`, "", 0)

	// Still pretty-printed
	XCLI(t, "get --cset rawjson:false /", "", `{
  "registryid": "testXReg",
  "xid": "/",
  "epoch": 666
}
`, "", 0)

	XCLI(t, "get --cset rawjson:true /", "",
		`{ "xid": "/", "epoch": 666, "registryid": "testXReg" }`+"\n", "", 0)
}

func TestXRConfigAlias(t *testing.T) {
	reg := NewRegistry("TestXRConfigAlias")
	defer PassDeleteReg(t, reg)

	XCLIServer("localhost:8181")

	XCLI(t, "get -s mine /", "", "", `^There was an error`, 1)

	XCLI(t, "get -s mine --cset server.alias.mine:localhost:8181", "", `{
  "specversion": "$SPECVERSION",
  "registryid": "TestXRConfigAlias",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 1,
  "createdat": "2026-09-11T18:08:58.404899465Z",
  "modifiedat": "2026-09-11T18:08:58.404899465Z"
}
`, "", 0)

	XCLI(t, "get -s mine --cset server.alias.mine:localhost:8181 -vv", "", `{
  "specversion": "$SPECVERSION",
  "registryid": "TestXRConfigAlias",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 1,
  "createdat": "2026-09-11T18:08:58.404899465Z",
  "modifiedat": "2026-09-11T18:08:58.404899465Z"
}
`,
		`2026/09/11 18:10:25 Request: GET http://localhost:8181/
2026/09/11 18:10:25 Request Body: <empty>
2026/09/11 18:10:25 Response: 200 OK
2026/09/11 18:10:25 access-control-allow-methods: GET, OPTIONS, PATCH, POST, PUT
2026/09/11 18:10:25 access-control-allow-origin: *
2026/09/11 18:10:25 content-type: application/json
2026/09/11 18:10:25 xRegistry-txid: xxx
2026/09/11 18:10:25 Response Body:
{
  "specversion": "$SPECVERSION",
  "registryid": "TestXRConfigAlias",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 1,
  "createdat": "2026-09-11T18:10:25.090709121Z",
  "modifiedat": "2026-09-11T18:10:25.090709121Z"
}
2026/09/11 18:10:25 --------------------
`, 0, MASK_LOGS)

	XCLI(t, "get -s mine --cset server.alias.mine:localhost:8181 "+
		"--cset server.alias.mine.header.:foo -vv", "", "",
		`^server.alias.mine.header. is missing a NAME in config file`, 1)

	XCLI(t, "get -s mine --cset server.alias.mine:localhost:8181 "+
		"--cset server.alias.mine.header.foo:bar -vv", "", `{
  "specversion": "$SPECVERSION",
  "registryid": "TestXRConfigAlias",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 1,
  "createdat": "2026-09-11T19:23:08.524830906Z",
  "modifiedat": "2026-09-11T19:23:08.524830906Z"
}
`, `2026/09/11 19:23:27 Request: GET http://localhost:8181/
2026/09/11 19:23:27 Header: foo: bar
2026/09/11 19:23:27 Request Body: <empty>
2026/09/11 19:23:27 Response: 200 OK
2026/09/11 19:23:27 access-control-allow-methods: GET, OPTIONS, PATCH, POST, PUT
2026/09/11 19:23:27 access-control-allow-origin: *
2026/09/11 19:23:27 content-type: application/json
2026/09/11 19:23:27 xRegistry-txid: xxx
2026/09/11 19:23:27 Response Body:
{
  "specversion": "$SPECVERSION",
  "registryid": "TestXRConfigAlias",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 1,
  "createdat": "2026-09-11T19:23:27.353370803Z",
  "modifiedat": "2026-09-11T19:23:27.353370803Z"
}
2026/09/11 19:23:27 --------------------
`, 0, MASK_LOGS)

}

func TestXRCACert(t *testing.T) {
	reg := NewRegistry("TestXRCACert")
	defer PassDeleteReg(t, reg)

	certFile, keyFile, _ := writeTestCert(t, t.TempDir())

	const port = 8484
	XCheck(t, !IsPortInUse(port), "Port %d is already in use", port)
	cfg := XRServerConfig.Clone()
	cfg.Set("http.port", port)
	cfg.Set("http.tlscert", certFile)
	cfg.Set("http.tlskey", keyFile)
	cfg.Set("DefaultRegistrySID", reg.SID)
	server := xrhttp.NewServer(cfg).Start()
	defer server.Close()
	for i := 0; i < 100 && !IsPortInUse(port); i++ {
		time.Sleep(20 * time.Millisecond)
	}

	tmphome := t.TempDir()
	XNoErr(t, os.Setenv("HOME", tmphome))
	os.Unsetenv("XR_CACERT")
	os.Unsetenv("XR_INSECURE")
	defer os.Unsetenv("XR_SERVER")
	defer os.Unsetenv("XR_CACERT")
	defer os.Unsetenv("XR_INSECURE")

	url := fmt.Sprintf("https://localhost:%d/", port)
	XCLIServer(url)
	ok := `{
  "specversion": "` + SPECVERSION + `",
  "registryid": "TestXRCACert",
  "self": "` + url + `",
  "xid": "/",
  "epoch": 1,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:01Z"
}
`
	bad := "*unknown authority*"

	// Untrusted cert
	XCLI(t, "get", "", "", bad, 1)

	// Cmd line flag
	XCLI(t, "get --cacert "+certFile, "", ok, "", 0)

	// Missing cert file
	XCLI(t, "get --cacert /nonexist", "", "", "*Error reading CA cert*", 1)

	// Env var
	os.Setenv("XR_CACERT", certFile)
	XCLI(t, "get", "", ok, "", 0)
	os.Unsetenv("XR_CACERT")

	// Config file
	XNoErr(t, os.WriteFile(tmphome+"/.xr", []byte("cacert: "+certFile+"\n"),
		0600))
	XCLI(t, "get", "", ok, "", 0)

	// Server alias overrides the top-level (bad) value
	XNoErr(t, os.WriteFile(tmphome+"/.xr", []byte(
		"cacert: /nonexist\nserver.alias.tls: "+url+
			"\nserver.alias.tls.cacert: "+certFile+"\n"), 0600))
	XCLI(t, "get -s tls", "", ok, "", 0)

	// Insecure: flag, env and alias
	XNoErr(t, os.Remove(tmphome+"/.xr"))
	XCLI(t, "get --insecure", "", ok, "*verification is disabled*", 0)
	os.Setenv("XR_INSECURE", "true")
	XCLI(t, "get", "", ok, "*verification is disabled*", 0)
	os.Unsetenv("XR_INSECURE")
	XNoErr(t, os.WriteFile(tmphome+"/.xr", []byte(
		"server.alias.tls: "+url+"\nserver.alias.tls.insecure: true\n"), 0600))
	XCLI(t, "get -s tls", "", ok, "*verification is disabled*", 0)
}
