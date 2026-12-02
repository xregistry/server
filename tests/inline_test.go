package tests

import (
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"testing"

	. "github.com/xregistry/server/common"
)

func TestInlineBasic(t *testing.T) {
	reg := NewRegistry("TestInlineBasic")
	defer PassDeleteReg(t, reg)

	model := `{
  "groups": {
    "dirs": {
      "singular": "dir",
      "resources": {
        "files": {
          "singular": "file",
          "maxversions": 0,
          "setversionid": true,
          "hasdocument": true
        }
      }
    },
    "dirs2": {
      "singular": "dir2",
      "resources": {
        "files": {
          "singular": "file",
          "maxversions": 0,
          "setversionid": true,
          "hasdocument": true
        }
      }
    }
  }
}`
	XHTTP(t, reg, "PUT", "/modelsource", model, 200, model+"\n")

	XHTTP(t, reg, "PUT", "/dirs/d1/files/f1/versions/v1$details", `{}`, 201, `{
  "fileid": "f1",
  "versionid": "v1",
  "self": "http://localhost:8181/dirs/d1/files/f1/versions/v1$details",
  "xid": "/dirs/d1/files/f1/versions/v1",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2024-01-01T12:00:01Z",
  "modifiedat": "2024-01-01T12:00:01Z",
  "ancestorid": "v1",

  "documenturl": "http://localhost:8181/dirs/d1/files/f1/versions/v1"
}
`)
	XHTTP(t, reg, "PUT", "/dirs/d1/files/f1/versions/v2$details", `{}`, 201, `{
  "fileid": "f1",
  "versionid": "v2",
  "self": "http://localhost:8181/dirs/d1/files/f1/versions/v2$details",
  "xid": "/dirs/d1/files/f1/versions/v2",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2024-01-01T12:00:01Z",
  "modifiedat": "2024-01-01T12:00:01Z",
  "ancestorid": "v1",

  "documenturl": "http://localhost:8181/dirs/d1/files/f1/versions/v2"
}
`)
	XHTTP(t, reg, "PUT", "/dirs/d2/files/f2/versions/v1$details", `{}`, 201, `{
  "fileid": "f2",
  "versionid": "v1",
  "self": "http://localhost:8181/dirs/d2/files/f2/versions/v1$details",
  "xid": "/dirs/d2/files/f2/versions/v1",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2024-01-01T12:00:01Z",
  "modifiedat": "2024-01-01T12:00:01Z",
  "ancestorid": "v1",

  "documenturl": "http://localhost:8181/dirs/d2/files/f2/versions/v1"
}
`)
	XHTTP(t, reg, "PUT", "/dirs/d2/files/f2/versions/v1.1$details", `{}`, 201, `{
  "fileid": "f2",
  "versionid": "v1.1",
  "self": "http://localhost:8181/dirs/d2/files/f2/versions/v1.1$details",
  "xid": "/dirs/d2/files/f2/versions/v1.1",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2024-01-01T12:00:01Z",
  "modifiedat": "2024-01-01T12:00:01Z",
  "ancestorid": "v1",

  "documenturl": "http://localhost:8181/dirs/d2/files/f2/versions/v1.1"
}
`)
	XHTTP(t, reg, "PUT", "/dirs2/d2/files/f2/versions/v1$details", `{}`, 201, `{
  "fileid": "f2",
  "versionid": "v1",
  "self": "http://localhost:8181/dirs2/d2/files/f2/versions/v1$details",
  "xid": "/dirs2/d2/files/f2/versions/v1",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2024-01-01T12:00:01Z",
  "modifiedat": "2024-01-01T12:00:01Z",
  "ancestorid": "v1",

  "documenturl": "http://localhost:8181/dirs2/d2/files/f2/versions/v1"
}
`)

	// /dirs/d1/files/f1/v1
	//                  /v2
	//      /d2/files/f2/v1
	//                  /v1.1
	// /dirs2/d2/files/f2/v1

	tests := []struct {
		Name string
		URL  string
		Exp  string
	}{
		{
			Name: "No Inline",
			URL:  "?",
			Exp: `{
  "specversion": "` + SPECVERSION + `",
  "registryid": "TestInlineBasic",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 5,
  "createdat": "2024-01-01T12:00:01Z",
  "modifiedat": "2024-01-01T12:00:02Z",

  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 2,
  "dirs2url": "http://localhost:8181/dirs2",
  "dirs2count": 1
}
`,
		},
		{
			Name: "Inline - No Filter - full",
			URL:  "?inline",
			Exp: `{
  "specversion": "` + SPECVERSION + `",
  "registryid": "TestInlineBasic",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 5,
  "createdat": "2024-01-01T12:00:01Z",
  "modifiedat": "2024-01-01T12:00:02Z",

  "dirs": {
    "d1": {
      "dirid": "d1",
      "self": "http://localhost:8181/dirs/d1",
      "xid": "/dirs/d1",
      "epoch": 1,
      "createdat": "2024-01-01T12:00:03Z",
      "modifiedat": "2024-01-01T12:00:03Z",

      "files": {
        "f1": {
          "fileid": "f1",
          "versionid": "v2",
          "self": "http://localhost:8181/dirs/d1/files/f1$details",
          "xid": "/dirs/d1/files/f1",
          "epoch": 1,
          "isdefault": true,
          "createdat": "2024-01-01T12:00:04Z",
          "modifiedat": "2024-01-01T12:00:04Z",
          "ancestorid": "v1",

          "documenturl": "http://localhost:8181/dirs/d1/files/f1",

          "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",
          "meta": {
            "fileid": "f1",
            "self": "http://localhost:8181/dirs/d1/files/f1/meta",
            "xid": "/dirs/d1/files/f1/meta",
            "epoch": 2,
            "createdat": "2024-01-01T12:00:03Z",
            "modifiedat": "2024-01-01T12:00:04Z",
            "readonly": false,

            "defaultversionid": "v2",
            "defaultversionurl": "http://localhost:8181/dirs/d1/files/f1/versions/v2$details",
            "defaultversionsticky": false
          },

          "versions": {
            "v1": {
              "fileid": "f1",
              "versionid": "v1",
              "self": "http://localhost:8181/dirs/d1/files/f1/versions/v1$details",
              "xid": "/dirs/d1/files/f1/versions/v1",
              "epoch": 1,
              "isdefault": false,
              "createdat": "2024-01-01T12:00:03Z",
              "modifiedat": "2024-01-01T12:00:03Z",
              "ancestorid": "v1",

              "documenturl": "http://localhost:8181/dirs/d1/files/f1/versions/v1"
            },
            "v2": {
              "fileid": "f1",
              "versionid": "v2",
              "self": "http://localhost:8181/dirs/d1/files/f1/versions/v2$details",
              "xid": "/dirs/d1/files/f1/versions/v2",
              "epoch": 1,
              "isdefault": true,
              "createdat": "2024-01-01T12:00:04Z",
              "modifiedat": "2024-01-01T12:00:04Z",
              "ancestorid": "v1",

              "documenturl": "http://localhost:8181/dirs/d1/files/f1/versions/v2"
            }
          },
          "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
          "versionscount": 2
        }
      },
      "filesurl": "http://localhost:8181/dirs/d1/files",
      "filescount": 1
    },
    "d2": {
      "dirid": "d2",
      "self": "http://localhost:8181/dirs/d2",
      "xid": "/dirs/d2",
      "epoch": 1,
      "createdat": "2024-01-01T12:00:05Z",
      "modifiedat": "2024-01-01T12:00:05Z",

      "files": {
        "f2": {
          "fileid": "f2",
          "versionid": "v1.1",
          "self": "http://localhost:8181/dirs/d2/files/f2$details",
          "xid": "/dirs/d2/files/f2",
          "epoch": 1,
          "isdefault": true,
          "createdat": "2024-01-01T12:00:06Z",
          "modifiedat": "2024-01-01T12:00:06Z",
          "ancestorid": "v1",

          "documenturl": "http://localhost:8181/dirs/d2/files/f2",

          "metaurl": "http://localhost:8181/dirs/d2/files/f2/meta",
          "meta": {
            "fileid": "f2",
            "self": "http://localhost:8181/dirs/d2/files/f2/meta",
            "xid": "/dirs/d2/files/f2/meta",
            "epoch": 2,
            "createdat": "2024-01-01T12:00:05Z",
            "modifiedat": "2024-01-01T12:00:06Z",
            "readonly": false,

            "defaultversionid": "v1.1",
            "defaultversionurl": "http://localhost:8181/dirs/d2/files/f2/versions/v1.1$details",
            "defaultversionsticky": false
          },

          "versions": {
            "v1": {
              "fileid": "f2",
              "versionid": "v1",
              "self": "http://localhost:8181/dirs/d2/files/f2/versions/v1$details",
              "xid": "/dirs/d2/files/f2/versions/v1",
              "epoch": 1,
              "isdefault": false,
              "createdat": "2024-01-01T12:00:05Z",
              "modifiedat": "2024-01-01T12:00:05Z",
              "ancestorid": "v1",

              "documenturl": "http://localhost:8181/dirs/d2/files/f2/versions/v1"
            },
            "v1.1": {
              "fileid": "f2",
              "versionid": "v1.1",
              "self": "http://localhost:8181/dirs/d2/files/f2/versions/v1.1$details",
              "xid": "/dirs/d2/files/f2/versions/v1.1",
              "epoch": 1,
              "isdefault": true,
              "createdat": "2024-01-01T12:00:06Z",
              "modifiedat": "2024-01-01T12:00:06Z",
              "ancestorid": "v1",

              "documenturl": "http://localhost:8181/dirs/d2/files/f2/versions/v1.1"
            }
          },
          "versionsurl": "http://localhost:8181/dirs/d2/files/f2/versions",
          "versionscount": 2
        }
      },
      "filesurl": "http://localhost:8181/dirs/d2/files",
      "filescount": 1
    }
  },
  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 2,
  "dirs2": {
    "d2": {
      "dir2id": "d2",
      "self": "http://localhost:8181/dirs2/d2",
      "xid": "/dirs2/d2",
      "epoch": 1,
      "createdat": "2024-01-01T12:00:02Z",
      "modifiedat": "2024-01-01T12:00:02Z",

      "files": {
        "f2": {
          "fileid": "f2",
          "versionid": "v1",
          "self": "http://localhost:8181/dirs2/d2/files/f2$details",
          "xid": "/dirs2/d2/files/f2",
          "epoch": 1,
          "isdefault": true,
          "createdat": "2024-01-01T12:00:02Z",
          "modifiedat": "2024-01-01T12:00:02Z",
          "ancestorid": "v1",

          "documenturl": "http://localhost:8181/dirs2/d2/files/f2",

          "metaurl": "http://localhost:8181/dirs2/d2/files/f2/meta",
          "meta": {
            "fileid": "f2",
            "self": "http://localhost:8181/dirs2/d2/files/f2/meta",
            "xid": "/dirs2/d2/files/f2/meta",
            "epoch": 1,
            "createdat": "2024-01-01T12:00:02Z",
            "modifiedat": "2024-01-01T12:00:02Z",
            "readonly": false,

            "defaultversionid": "v1",
            "defaultversionurl": "http://localhost:8181/dirs2/d2/files/f2/versions/v1$details",
            "defaultversionsticky": false
          },

          "versions": {
            "v1": {
              "fileid": "f2",
              "versionid": "v1",
              "self": "http://localhost:8181/dirs2/d2/files/f2/versions/v1$details",
              "xid": "/dirs2/d2/files/f2/versions/v1",
              "epoch": 1,
              "isdefault": true,
              "createdat": "2024-01-01T12:00:02Z",
              "modifiedat": "2024-01-01T12:00:02Z",
              "ancestorid": "v1",

              "documenturl": "http://localhost:8181/dirs2/d2/files/f2/versions/v1"
            }
          },
          "versionsurl": "http://localhost:8181/dirs2/d2/files/f2/versions",
          "versionscount": 1
        }
      },
      "filesurl": "http://localhost:8181/dirs2/d2/files",
      "filescount": 1
    }
  },
  "dirs2url": "http://localhost:8181/dirs2",
  "dirs2count": 1
}
`,
		},
		{
			Name: "Inline - No Filter",
			URL:  "?inline&oneline",
			Exp:  `{"dirs":{"d1":{"files":{"f1":{"meta":{},"versions":{"v1":{},"v2":{}}}}},"d2":{"files":{"f2":{"meta":{},"versions":{"v1":{},"v1.1":{}}}}}},"dirs2":{"d2":{"files":{"f2":{"meta":{},"versions":{"v1":{}}}}}}}`,
		},
		{
			Name: "Inline * - * Filter",
			URL:  "?inline=*&oneline",
			Exp:  `{"dirs":{"d1":{"files":{"f1":{"meta":{},"versions":{"v1":{},"v2":{}}}}},"d2":{"files":{"f2":{"meta":{},"versions":{"v1":{},"v1.1":{}}}}}},"dirs2":{"d2":{"files":{"f2":{"meta":{},"versions":{"v1":{}}}}}}}`,
		},
		{
			Name: "Inline * - * Filter - not first",
			URL:  "?inline=dirs2,*&oneline",
			Exp:  `{"dirs":{"d1":{"files":{"f1":{"meta":{},"versions":{"v1":{},"v2":{}}}}},"d2":{"files":{"f2":{"meta":{},"versions":{"v1":{},"v1.1":{}}}}}},"dirs2":{"d2":{"files":{"f2":{"meta":{},"versions":{"v1":{}}}}}}}`,
		},
		{
			Name: "inline one level",
			URL:  "?inline=dirs&oneline",
			Exp:  `{"dirs":{"d1":{},"d2":{}}}`,
		},
		{
			Name: "inline one level - invalid",
			URL:  "?inline=xxx",
			Exp: `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#bad_inline",
  "title": "For \"/?inline=xxx\", an error was found in \"inline\" value (xxx): unknown or non-inlineable attribute specified.",
  "subject": "/?inline=xxx",
  "args": {
    "error_detail": "unknown or non-inlineable attribute specified",
    "value": "xxx"
  },
  "txid": "110c23b310234f30",
  "source": "244463f5fd17:registry:info:161"
}
`,
		},
		{
			Name: "inline one level - invalid - bad case",
			URL:  "?inline=Dirs",
			Exp: `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#bad_inline",
  "title": "For \"/?inline=Dirs\", an error was found in \"inline\" value (Dirs): unknown or non-inlineable attribute specified.",
  "subject": "/?inline=Dirs",
  "args": {
    "error_detail": "unknown or non-inlineable attribute specified",
    "value": "Dirs"
  },
  "txid": "59eea720d59d4c91",
  "source": "244463f5fd17:registry:info:161"
}
`,
		},
		{
			Name: "inline two levels - invalid first",
			URL:  "?inline=xxx.files",
			Exp: `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#bad_inline",
  "title": "For \"/?inline=xxx.files\", an error was found in \"inline\" value (xxx.files): unknown or non-inlineable attribute specified.",
  "subject": "/?inline=xxx.files",
  "args": {
    "error_detail": "unknown or non-inlineable attribute specified",
    "value": "xxx.files"
  },
  "txid": "75ecc62388b64c7f",
  "source": "244463f5fd17:registry:info:161"
}
`,
		},
		{
			Name: "inline two levels - invalid second",
			URL:  "?inline=dirs.xxx",
			Exp: `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#bad_inline",
  "title": "For \"/?inline=dirs.xxx\", an error was found in \"inline\" value (dirs.xxx): unknown or non-inlineable attribute specified.",
  "subject": "/?inline=dirs.xxx",
  "args": {
    "error_detail": "unknown or non-inlineable attribute specified",
    "value": "dirs.xxx"
  },
  "txid": "54a49b795b4c4dfc",
  "source": "244463f5fd17:registry:info:161"
}
`,
		},
		{
			Name: "inline two levels",
			URL:  "?inline=dirs.files&oneline",
			Exp:  `{"dirs":{"d1":{"files":{"f1":{}}},"d2":{"files":{"f2":{}}}}}`,
		},
		{
			Name: "inline three levels",
			URL:  "?inline=dirs.files.versions&oneline",
			Exp:  `{"dirs":{"d1":{"files":{"f1":{"versions":{"v1":{},"v2":{}}}}},"d2":{"files":{"f2":{"versions":{"v1":{},"v1.1":{}}}}}}}`,
		},
		{
			Name: "get one level, inline one level - invalid",
			URL:  "dirs?inline=dirs",
			Exp: `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#bad_inline",
  "title": "For \"/dirs?inline=dirs\", an error was found in \"inline\" value (dirs): unknown or non-inlineable attribute specified.",
  "subject": "/dirs?inline=dirs",
  "args": {
    "error_detail": "unknown or non-inlineable attribute specified",
    "value": "dirs"
  },
  "txid": "7fb7bd1e6ef84522",
  "source": "244463f5fd17:registry:info:161"
}
`,
		},
		{
			Name: "get one level, inline one level",
			URL:  "dirs?inline=files&oneline",
			Exp:  `{"d1":{"files":{"f1":{}}},"d2":{"files":{"f2":{}}}}`,
		},
		{
			Name: "get one level, inline two levels",
			URL:  "dirs?inline=files.versions&oneline",
			Exp:  `{"d1":{"files":{"f1":{"versions":{"v1":{},"v2":{}}}}},"d2":{"files":{"f2":{"versions":{"v1":{},"v1.1":{}}}}}}`,
		},
		{
			Name: "get one level, inline three levels",
			URL:  "dirs?inline=files.versions.xxx",
			Exp: `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#bad_inline",
  "title": "For \"/dirs?inline=files.versions.xxx\", an error was found in \"inline\" value (files.versions.xxx): unknown or non-inlineable attribute specified.",
  "subject": "/dirs?inline=files.versions.xxx",
  "args": {
    "error_detail": "unknown or non-inlineable attribute specified",
    "value": "files.versions.xxx"
  },
  "txid": "84268f40298b4c99",
  "source": "244463f5fd17:registry:info:161"
}
`,
		},
		{
			Name: "get one level, inline one level",
			URL:  "dirs/d1?inline=files&oneline",
			Exp:  `{"files":{"f1":{}}}`,
		},
		{
			Name: "get one level, inline two levels",
			URL:  "dirs/d1?inline=files.versions&oneline",
			Exp:  `{"files":{"f1":{"versions":{"v1":{},"v2":{}}}}}`,
		},
		{
			Name: "get one level, inline all",
			URL:  "dirs/d1?inline=&oneline",
			Exp:  `{"files":{"f1":{"meta":{},"versions":{"v1":{},"v2":{}}}}}`,
		},

		{
			Name: "inline 2 top levels",
			URL:  "?inline=dirs,dirs2&oneline",
			Exp:  `{"dirs":{"d1":{},"d2":{}},"dirs2":{"d2":{}}}`,
		},
		{
			Name: "inline 2 top, 1 and 2 levels",
			URL:  "?inline=dirs,dirs2.files&oneline",
			Exp:  `{"dirs":{"d1":{},"d2":{}},"dirs2":{"d2":{"files":{"f2":{}}}}}`,
		},
		{
			Name: "inline 2 top, 1 and 2 levels - one err",
			URL:  "?inline=dirs,dirs2.files.xxx",
			Exp: `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#bad_inline",
  "title": "For \"/?inline=dirs,dirs2.files.xxx\", an error was found in \"inline\" value (dirs2.files.xxx): unknown or non-inlineable attribute specified.",
  "subject": "/?inline=dirs,dirs2.files.xxx",
  "args": {
    "error_detail": "unknown or non-inlineable attribute specified",
    "value": "dirs2.files.xxx"
  },
  "txid": "fbe2469f2c58484a",
  "source": "244463f5fd17:registry:info:161"
}
`,
		},
		{
			Name: "get one level, inline 2, 1 and 2 levels same top",
			URL:  "dirs?inline=files,files.meta,files.versions&oneline",
			Exp:  `{"d1":{"files":{"f1":{"meta":{},"versions":{"v1":{},"v2":{}}}}},"d2":{"files":{"f2":{"meta":{},"versions":{"v1":{},"v1.1":{}}}}}}`,
		},

		{
			Name: "get one level, inline all",
			URL:  "dirs?inline&oneline",
			Exp:  `{"d1":{"files":{"f1":{"meta":{},"versions":{"v1":{},"v2":{}}}}},"d2":{"files":{"f2":{"meta":{},"versions":{"v1":{},"v1.1":{}}}}}}`,
		},
		{
			Name: "get one level/res, inline all",
			URL:  "dirs/d2?inline&oneline",
			Exp:  `{"files":{"f2":{"meta":{},"versions":{"v1":{},"v1.1":{}}}}}`,
		},
	}

	for _, test := range tests {
		t.Logf("Testing: %s", test.Name)
		XCheckGet(t, reg, test.URL, test.Exp)
	}
}

func TestInlineResource(t *testing.T) {
	reg := NewRegistry("TestInlineResource")
	defer PassDeleteReg(t, reg)

	model := `{
  "groups": {
    "dirs": {
      "singular": "dir",
      "resources": {
        "files": {
          "singular": "file",
          "maxversions": 0,
          "setversionid": true,
          "hasdocument": true
        }
      }
    }
  }
}`
	XHTTP(t, reg, "PUT", "/modelsource", model, 200, model+"\n")

	b64 := func(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) }

	// ProxyURL
	// /dirs/d1/files/f1-proxy/v1 - resource
	//                        /v2 - URL
	//                        /v3 - ProxyURL  <- default
	XHTTP(t, reg, "PUT", "/dirs/d1/files/f1-proxy/versions/v1$details",
		`{"filebase64": "`+b64("Hello world! v1")+`"}`, 201, `{
  "fileid": "f1-proxy",
  "versionid": "v1",
  "self": "http://localhost:8181/dirs/d1/files/f1-proxy/versions/v1$details",
  "xid": "/dirs/d1/files/f1-proxy/versions/v1",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2024-01-01T12:00:01Z",
  "modifiedat": "2024-01-01T12:00:01Z",
  "ancestorid": "v1",

  "documenturl": "http://localhost:8181/dirs/d1/files/f1-proxy/versions/v1"
}
`)
	XHTTP(t, reg, "PUT", "/dirs/d1/files/f1-proxy/versions/v2$details",
		`{"fileurl": "http://localhost:8282/EMPTY-URL"}`, 201, `{
  "fileid": "f1-proxy",
  "versionid": "v2",
  "self": "http://localhost:8181/dirs/d1/files/f1-proxy/versions/v2$details",
  "xid": "/dirs/d1/files/f1-proxy/versions/v2",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2024-01-01T12:00:01Z",
  "modifiedat": "2024-01-01T12:00:01Z",
  "ancestorid": "v1",

  "fileurl": "http://localhost:8282/EMPTY-URL",
  "documenturl": "http://localhost:8282/EMPTY-URL"
}
`)
	XHTTP(t, reg, "PUT", "/dirs/d1/files/f1-proxy/versions/v3$details",
		`{"fileproxyurl": "http://localhost:8282/EMPTY-Proxy"}`, 201, `{
  "fileid": "f1-proxy",
  "versionid": "v3",
  "self": "http://localhost:8181/dirs/d1/files/f1-proxy/versions/v3$details",
  "xid": "/dirs/d1/files/f1-proxy/versions/v3",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2024-01-01T12:00:01Z",
  "modifiedat": "2024-01-01T12:00:01Z",
  "ancestorid": "v2",

  "fileproxyurl": "http://localhost:8282/EMPTY-Proxy",
  "documenturl": "http://localhost:8181/dirs/d1/files/f1-proxy/versions/v3"
}
`)

	// URL
	// /dirs/d1/files/f2-url/v1 - resource
	//                      /v2 - ProxyURL
	//                      /v3 - URL  <- default
	XHTTP(t, reg, "PUT", "/dirs/d1/files/f2-url/versions/v1$details",
		`{"filebase64": "`+b64("Hello world! v1")+`"}`, 201, `{
  "fileid": "f2-url",
  "versionid": "v1",
  "self": "http://localhost:8181/dirs/d1/files/f2-url/versions/v1$details",
  "xid": "/dirs/d1/files/f2-url/versions/v1",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2024-01-01T12:00:01Z",
  "modifiedat": "2024-01-01T12:00:01Z",
  "ancestorid": "v1",

  "documenturl": "http://localhost:8181/dirs/d1/files/f2-url/versions/v1"
}
`)
	XHTTP(t, reg, "PUT", "/dirs/d1/files/f2-url/versions/v2$details",
		`{"fileproxyurl": "http://localhost:8282/EMPTY-Proxy"}`, 201, `{
  "fileid": "f2-url",
  "versionid": "v2",
  "self": "http://localhost:8181/dirs/d1/files/f2-url/versions/v2$details",
  "xid": "/dirs/d1/files/f2-url/versions/v2",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2024-01-01T12:00:01Z",
  "modifiedat": "2024-01-01T12:00:01Z",
  "ancestorid": "v1",

  "fileproxyurl": "http://localhost:8282/EMPTY-Proxy",
  "documenturl": "http://localhost:8181/dirs/d1/files/f2-url/versions/v2"
}
`)
	XHTTP(t, reg, "PUT", "/dirs/d1/files/f2-url/versions/v3$details",
		`{"fileurl": "http://localhost:8282/EMPTY-URL"}`, 201, `{
  "fileid": "f2-url",
  "versionid": "v3",
  "self": "http://localhost:8181/dirs/d1/files/f2-url/versions/v3$details",
  "xid": "/dirs/d1/files/f2-url/versions/v3",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2024-01-01T12:00:01Z",
  "modifiedat": "2024-01-01T12:00:01Z",
  "ancestorid": "v2",

  "fileurl": "http://localhost:8282/EMPTY-URL",
  "documenturl": "http://localhost:8282/EMPTY-URL"
}
`)

	// Resource
	// /dirs/d1/files/f3-resource/v1 - ProxyURL
	//                           /v2 - URL
	//                           /v3 - resource  <- default
	XHTTP(t, reg, "PUT", "/dirs/d1/files/f3-resource/versions/v1$details",
		`{"fileproxyurl": "http://localhost:8282/EMPTY-Proxy"}`, 201, `{
  "fileid": "f3-resource",
  "versionid": "v1",
  "self": "http://localhost:8181/dirs/d1/files/f3-resource/versions/v1$details",
  "xid": "/dirs/d1/files/f3-resource/versions/v1",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2024-01-01T12:00:01Z",
  "modifiedat": "2024-01-01T12:00:01Z",
  "ancestorid": "v1",

  "fileproxyurl": "http://localhost:8282/EMPTY-Proxy",
  "documenturl": "http://localhost:8181/dirs/d1/files/f3-resource/versions/v1"
}
`)
	XHTTP(t, reg, "PUT", "/dirs/d1/files/f3-resource/versions/v2$details",
		`{"fileurl": "http://localhost:8282/EMPTY-URL"}`, 201, `{
  "fileid": "f3-resource",
  "versionid": "v2",
  "self": "http://localhost:8181/dirs/d1/files/f3-resource/versions/v2$details",
  "xid": "/dirs/d1/files/f3-resource/versions/v2",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2024-01-01T12:00:01Z",
  "modifiedat": "2024-01-01T12:00:01Z",
  "ancestorid": "v1",

  "fileurl": "http://localhost:8282/EMPTY-URL",
  "documenturl": "http://localhost:8282/EMPTY-URL"
}
`)
	XHTTP(t, reg, "PUT", "/dirs/d1/files/f3-resource/versions/v3$details",
		`{"filebase64": "`+b64("Hello world! v3")+`"}`, 201, `{
  "fileid": "f3-resource",
  "versionid": "v3",
  "self": "http://localhost:8181/dirs/d1/files/f3-resource/versions/v3$details",
  "xid": "/dirs/d1/files/f3-resource/versions/v3",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2024-01-01T12:00:01Z",
  "modifiedat": "2024-01-01T12:00:01Z",
  "ancestorid": "v2",

  "documenturl": "http://localhost:8181/dirs/d1/files/f3-resource/versions/v3"
}
`)

	// /dirs/d1/files/f1-proxy/v1 - resource
	//                        /v2 - URL
	//                        /v3 - ProxyURL  <- default
	// /dirs/d1/files/f2-url/v1 - resource
	//                      /v2 - ProxyURL
	//                      /v3 - URL  <- default
	// /dirs/d1/files/f3-resource/v1 - ProxyURL
	//                           /v2 - URL
	//                           /v3 - resource  <- default

	tests := []struct {
		Name string
		URL  string
		Exp  string
	}{
		{
			Name: "No Inline",
			URL:  "?",
			Exp: `{
  "dirscount": 1
}
`,
		},
		{
			Name: "Inline - No Filter - full",
			URL:  "?inline",
			Exp: `{
  "dirs": {
    "d1": {
      "files": {
        "f1-proxy": {
          "fileproxyurl": "http://localhost:8282/EMPTY-Proxy",
          "filebase64": "aGVsbG8tUHJveHkK",
          "documenturl": "http://localhost:8181/dirs/d1/files/f1-proxy",
          "meta": {
            "defaultversionid": "v3",
          },
          "versions": {
            "v1": {
              "filebase64": "SGVsbG8gd29ybGQhIHYx",
              "documenturl": "http://localhost:8181/dirs/d1/files/f1-proxy/versions/v1"
            },
            "v2": {
              "fileurl": "http://localhost:8282/EMPTY-URL",
              "documenturl": "http://localhost:8282/EMPTY-URL"
            },
            "v3": {
              "fileproxyurl": "http://localhost:8282/EMPTY-Proxy",
              "filebase64": "aGVsbG8tUHJveHkK",
              "documenturl": "http://localhost:8181/dirs/d1/files/f1-proxy/versions/v3"
            }
          },
          "versionscount": 3
        },
        "f2-url": {
          "fileurl": "http://localhost:8282/EMPTY-URL",
          "documenturl": "http://localhost:8282/EMPTY-URL",
          "meta": {
            "defaultversionid": "v3",
          },
          "versions": {
            "v1": {
              "filebase64": "SGVsbG8gd29ybGQhIHYx",
              "documenturl": "http://localhost:8181/dirs/d1/files/f2-url/versions/v1"
            },
            "v2": {
              "fileproxyurl": "http://localhost:8282/EMPTY-Proxy",
              "filebase64": "aGVsbG8tUHJveHkK",
              "documenturl": "http://localhost:8181/dirs/d1/files/f2-url/versions/v2"
            },
            "v3": {
              "fileurl": "http://localhost:8282/EMPTY-URL",
              "documenturl": "http://localhost:8282/EMPTY-URL"
            }
          },
          "versionscount": 3
        },
        "f3-resource": {
          "filebase64": "SGVsbG8gd29ybGQhIHYz",
          "documenturl": "http://localhost:8181/dirs/d1/files/f3-resource",
          "meta": {
            "defaultversionid": "v3",
          },
          "versions": {
            "v1": {
              "fileproxyurl": "http://localhost:8282/EMPTY-Proxy",
              "filebase64": "aGVsbG8tUHJveHkK",
              "documenturl": "http://localhost:8181/dirs/d1/files/f3-resource/versions/v1"
            },
            "v2": {
              "fileurl": "http://localhost:8282/EMPTY-URL",
              "documenturl": "http://localhost:8282/EMPTY-URL"
            },
            "v3": {
              "filebase64": "SGVsbG8gd29ybGQhIHYz",
              "documenturl": "http://localhost:8181/dirs/d1/files/f3-resource/versions/v3"
            }
          },
          "versionscount": 3
        }
      },
      "filesurl": "http://localhost:8181/dirs/d1/files",
      "filescount": 3
    }
  },
  "dirscount": 1
}
`,
		},
		{
			Name: "Inline - filter + inline file,meta",
			URL:  "?filter=dirs.files.fileid=f1-proxy&inline=dirs.files.meta,dirs.files.file",
			Exp: `{
  "dirs": {
    "d1": {
      "files": {
        "f1-proxy": {
          "fileproxyurl": "http://localhost:8282/EMPTY-Proxy",
          "filebase64": "aGVsbG8tUHJveHkK",
          "documenturl": "http://localhost:8181/dirs/d1/files/f1-proxy",
          "meta": {
            "defaultversionid": "v3",
          },
          "versionscount": 3
        }
      },
      "filesurl": "http://localhost:8181/dirs/d1/files?filter=fileid=f1-proxy",
      "filescount": 1
    }
  },
  "dirscount": 1
}
`,
		},
		{
			Name: "Inline - filter + inline vers.file,meta",
			URL:  "?filter=dirs.files.fileid=f1-proxy&inline=dirs.files.meta,dirs.files.versions.file",
			Exp: `{
  "dirs": {
    "d1": {
      "files": {
        "f1-proxy": {
          "fileproxyurl": "http://localhost:8282/EMPTY-Proxy",
          "documenturl": "http://localhost:8181/dirs/d1/files/f1-proxy",
          "meta": {
            "defaultversionid": "v3",
          },
          "versions": {
            "v1": {
              "filebase64": "SGVsbG8gd29ybGQhIHYx",
              "documenturl": "http://localhost:8181/dirs/d1/files/f1-proxy/versions/v1"
            },
            "v2": {
              "fileurl": "http://localhost:8282/EMPTY-URL",
              "documenturl": "http://localhost:8282/EMPTY-URL"
            },
            "v3": {
              "fileproxyurl": "http://localhost:8282/EMPTY-Proxy",
              "filebase64": "aGVsbG8tUHJveHkK",
              "documenturl": "http://localhost:8181/dirs/d1/files/f1-proxy/versions/v3"
            }
          },
          "versionscount": 3
        }
      },
      "filesurl": "http://localhost:8181/dirs/d1/files?filter=fileid=f1-proxy",
      "filescount": 1
    }
  },
  "dirscount": 1
}
`,
		},
		{
			Name: "file-proxy",
			URL:  "/dirs/d1/files/f1-proxy",
			Exp:  "hello-Proxy\n",
		},
		{
			Name: "file-url",
			URL:  "/dirs/d1/files/f2-url",
			Exp:  "hello-URL\n",
		},
		{
			Name: "file-resource",
			URL:  "/dirs/d1/files/f3-resource",
			Exp:  `Hello world! v3`,
		},
		{
			Name: "Inline - at file + inline file,meta",
			URL:  "/dirs/d1/files/f1-proxy$details?inline=file,meta",
			Exp: `{
  "fileproxyurl": "http://localhost:8282/EMPTY-Proxy",
  "filebase64": "aGVsbG8tUHJveHkK",
  "documenturl": "http://localhost:8181/dirs/d1/files/f1-proxy",
  "meta": {
    "defaultversionid": "v3",
  },
  "versionscount": 3
}
`,
		},
		{
			Name: "Inline - at file + inline versions.file,meta",
			URL:  "/dirs/d1/files/f1-proxy$details?inline=versions.file,meta",
			Exp: `{
  "fileproxyurl": "http://localhost:8282/EMPTY-Proxy",
  "documenturl": "http://localhost:8181/dirs/d1/files/f1-proxy",
  "meta": {
    "defaultversionid": "v3",
  },
  "versions": {
    "v1": {
      "filebase64": "SGVsbG8gd29ybGQhIHYx",
      "documenturl": "http://localhost:8181/dirs/d1/files/f1-proxy/versions/v1"
    },
    "v2": {
      "fileurl": "http://localhost:8282/EMPTY-URL",
      "documenturl": "http://localhost:8282/EMPTY-URL"
    },
    "v3": {
      "fileproxyurl": "http://localhost:8282/EMPTY-Proxy",
      "filebase64": "aGVsbG8tUHJveHkK",
      "documenturl": "http://localhost:8181/dirs/d1/files/f1-proxy/versions/v3"
    }
  },
  "versionscount": 3
}
`,
		},
		{
			Name: "Bad inline xx",
			URL:  "/dirs/d1/files/f1-proxy$details?inline=XXversions.file",
			Exp: `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#bad_inline",
  "title": "For \"//dirs/d1/files/f1-proxy$details?inline=XXversions.file\", an error was found in \"inline\" value (dirs.files.XXversions.file): unknown or non-inlineable attribute specified.",
  "subject": "//dirs/d1/files/f1-proxy$details?inline=XXversions.file",
  "args": {
    "error_detail": "unknown or non-inlineable attribute specified",
    "value": "dirs.files.XXversions.file"
  },
  "txid": "b353c89439984667",
  "source": "244463f5fd17:registry:info:161"
}
`,
		},
		{
			Name: "Bad inline yy",
			URL:  "/?inline=dirs.files.yy",
			Exp: `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#bad_inline",
  "title": "For \"//?inline=dirs.files.yy\", an error was found in \"inline\" value (dirs.files.yy): unknown or non-inlineable attribute specified.",
  "subject": "//?inline=dirs.files.yy",
  "args": {
    "error_detail": "unknown or non-inlineable attribute specified",
    "value": "dirs.files.yy"
  },
  "txid": "9a4fbcf376b141a1",
  "source": "244463f5fd17:registry:info:161"
}
`,
		},
		{
			Name: "Bad inline vers.yy",
			URL:  "/?inline=dirs.files.version.yy",
			Exp: `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#bad_inline",
  "title": "For \"//?inline=dirs.files.version.yy\", an error was found in \"inline\" value (dirs.files.version.yy): unknown or non-inlineable attribute specified.",
  "subject": "//?inline=dirs.files.version.yy",
  "args": {
    "error_detail": "unknown or non-inlineable attribute specified",
    "value": "dirs.files.version.yy"
  },
  "txid": "7fefe186850e4864",
  "source": "244463f5fd17:registry:info:161"
}
`,
		},
	}

	// Save everythign to the DB
	XNoErr(t, reg.SaveAllAndCommit())

	for _, test := range tests {
		t.Logf("Testing: %s", test.Name)

		remove := []string{
			`"specversion"`,
			`"registryid"`,
			`"dirid"`,
			`"fileid"`,
			`"versionid"`,
			`"epoch"`,
			`"self"`,
			`"xid"`,
			`"isdefault"`,
			`"metaurl"`,
			`"readonly"`,
			`"compatibility"`,
			`"defaultversionurl"`,
			`"defaultversionsticky"`,
			`"createdat"`,
			`"modifiedat"`,
			`"ancestorid"`,
			`"versionsurl"`,
			`"dirsurl"`,
		}

		res, err := http.Get("http://localhost:8181/" + test.URL)
		XCheck(t, err == nil, "%s", err)

		body, _ := io.ReadAll(res.Body)

		for _, str := range remove {
			str = fmt.Sprintf(`(?m)^ *%s.*$\n`, str)
			re := regexp.MustCompile(str)
			body = re.ReplaceAll(body, []byte{})
		}
		body = regexp.MustCompile(`(?m)^ *$\n`).ReplaceAll(body, []byte{})

		XEqual(t, "Test: "+test.Name+"\n", string(body), test.Exp)
	}
}

func TestInlineWildcards(t *testing.T) {
	reg := NewRegistry("TestInlineWildcards")
	defer PassDeleteReg(t, reg)

	model := `{
  "groups": {
    "dirs": {
      "singular": "dir",
      "resources": {
        "files": {
          "singular": "file",
          "maxversions": 0,
          "setversionid": true,
          "hasdocument": true
        }
      }
    }
  }
}`
	XHTTP(t, reg, "PUT", "/modelsource", model, 200, model+"\n")

	XHTTP(t, reg, "PUT", "/dirs/d1/files/f1/versions/v1$details",
		`{"file": { "hello": "world"}}`, 201, `*`)

	XHTTP(t, reg, "GET", "?inline=*", ``,
		200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestInlineWildcards",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 3,
  "createdat": "2025-01-01T12:00:01Z",
  "modifiedat": "2025-01-01T12:00:02Z",

  "dirs": {
    "d1": {
      "dirid": "d1",
      "self": "http://localhost:8181/dirs/d1",
      "xid": "/dirs/d1",
      "epoch": 1,
      "createdat": "2025-01-01T12:00:02Z",
      "modifiedat": "2025-01-01T12:00:02Z",

      "files": {
        "f1": {
          "fileid": "f1",
          "versionid": "v1",
          "self": "http://localhost:8181/dirs/d1/files/f1$details",
          "xid": "/dirs/d1/files/f1",
          "epoch": 1,
          "isdefault": true,
          "createdat": "2025-01-01T12:00:02Z",
          "modifiedat": "2025-01-01T12:00:02Z",
          "ancestorid": "v1",
          "contenttype": "application/json",

          "file": {
            "hello": "world"
          },
          "documenturl": "http://localhost:8181/dirs/d1/files/f1",

          "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",
          "meta": {
            "fileid": "f1",
            "self": "http://localhost:8181/dirs/d1/files/f1/meta",
            "xid": "/dirs/d1/files/f1/meta",
            "epoch": 1,
            "createdat": "2025-01-01T12:00:02Z",
            "modifiedat": "2025-01-01T12:00:02Z",
            "readonly": false,

            "defaultversionid": "v1",
            "defaultversionurl": "http://localhost:8181/dirs/d1/files/f1/versions/v1$details",
            "defaultversionsticky": false
          },

          "versions": {
            "v1": {
              "fileid": "f1",
              "versionid": "v1",
              "self": "http://localhost:8181/dirs/d1/files/f1/versions/v1$details",
              "xid": "/dirs/d1/files/f1/versions/v1",
              "epoch": 1,
              "isdefault": true,
              "createdat": "2025-01-01T12:00:02Z",
              "modifiedat": "2025-01-01T12:00:02Z",
              "ancestorid": "v1",
              "contenttype": "application/json",

              "file": {
                "hello": "world"
              },
              "documenturl": "http://localhost:8181/dirs/d1/files/f1/versions/v1"
            }
          },
          "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
          "versionscount": 1
        }
      },
      "filesurl": "http://localhost:8181/dirs/d1/files",
      "filescount": 1
    }
  },
  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 1
}
`)

	XHTTP(t, reg, "GET", "?inline=dirs.*", ``,
		200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestInlineWildcards",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 3,
  "createdat": "2025-01-01T12:00:01Z",
  "modifiedat": "2025-01-01T12:00:02Z",

  "dirs": {
    "d1": {
      "dirid": "d1",
      "self": "http://localhost:8181/dirs/d1",
      "xid": "/dirs/d1",
      "epoch": 1,
      "createdat": "2025-01-01T12:00:02Z",
      "modifiedat": "2025-01-01T12:00:02Z",

      "files": {
        "f1": {
          "fileid": "f1",
          "versionid": "v1",
          "self": "http://localhost:8181/dirs/d1/files/f1$details",
          "xid": "/dirs/d1/files/f1",
          "epoch": 1,
          "isdefault": true,
          "createdat": "2025-01-01T12:00:02Z",
          "modifiedat": "2025-01-01T12:00:02Z",
          "ancestorid": "v1",
          "contenttype": "application/json",

          "file": {
            "hello": "world"
          },
          "documenturl": "http://localhost:8181/dirs/d1/files/f1",

          "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",
          "meta": {
            "fileid": "f1",
            "self": "http://localhost:8181/dirs/d1/files/f1/meta",
            "xid": "/dirs/d1/files/f1/meta",
            "epoch": 1,
            "createdat": "2025-01-01T12:00:02Z",
            "modifiedat": "2025-01-01T12:00:02Z",
            "readonly": false,

            "defaultversionid": "v1",
            "defaultversionurl": "http://localhost:8181/dirs/d1/files/f1/versions/v1$details",
            "defaultversionsticky": false
          },

          "versions": {
            "v1": {
              "fileid": "f1",
              "versionid": "v1",
              "self": "http://localhost:8181/dirs/d1/files/f1/versions/v1$details",
              "xid": "/dirs/d1/files/f1/versions/v1",
              "epoch": 1,
              "isdefault": true,
              "createdat": "2025-01-01T12:00:02Z",
              "modifiedat": "2025-01-01T12:00:02Z",
              "ancestorid": "v1",
              "contenttype": "application/json",

              "file": {
                "hello": "world"
              },
              "documenturl": "http://localhost:8181/dirs/d1/files/f1/versions/v1"
            }
          },
          "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
          "versionscount": 1
        }
      },
      "filesurl": "http://localhost:8181/dirs/d1/files",
      "filescount": 1
    }
  },
  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 1
}
`)

	XHTTP(t, reg, "GET", "?inline=dirs.files.*", ``,
		200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestInlineWildcards",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 3,
  "createdat": "2025-01-01T12:00:01Z",
  "modifiedat": "2025-01-01T12:00:02Z",

  "dirs": {
    "d1": {
      "dirid": "d1",
      "self": "http://localhost:8181/dirs/d1",
      "xid": "/dirs/d1",
      "epoch": 1,
      "createdat": "2025-01-01T12:00:02Z",
      "modifiedat": "2025-01-01T12:00:02Z",

      "files": {
        "f1": {
          "fileid": "f1",
          "versionid": "v1",
          "self": "http://localhost:8181/dirs/d1/files/f1$details",
          "xid": "/dirs/d1/files/f1",
          "epoch": 1,
          "isdefault": true,
          "createdat": "2025-01-01T12:00:02Z",
          "modifiedat": "2025-01-01T12:00:02Z",
          "ancestorid": "v1",
          "contenttype": "application/json",

          "file": {
            "hello": "world"
          },
          "documenturl": "http://localhost:8181/dirs/d1/files/f1",

          "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",
          "meta": {
            "fileid": "f1",
            "self": "http://localhost:8181/dirs/d1/files/f1/meta",
            "xid": "/dirs/d1/files/f1/meta",
            "epoch": 1,
            "createdat": "2025-01-01T12:00:02Z",
            "modifiedat": "2025-01-01T12:00:02Z",
            "readonly": false,

            "defaultversionid": "v1",
            "defaultversionurl": "http://localhost:8181/dirs/d1/files/f1/versions/v1$details",
            "defaultversionsticky": false
          },

          "versions": {
            "v1": {
              "fileid": "f1",
              "versionid": "v1",
              "self": "http://localhost:8181/dirs/d1/files/f1/versions/v1$details",
              "xid": "/dirs/d1/files/f1/versions/v1",
              "epoch": 1,
              "isdefault": true,
              "createdat": "2025-01-01T12:00:02Z",
              "modifiedat": "2025-01-01T12:00:02Z",
              "ancestorid": "v1",
              "contenttype": "application/json",

              "file": {
                "hello": "world"
              },
              "documenturl": "http://localhost:8181/dirs/d1/files/f1/versions/v1"
            }
          },
          "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
          "versionscount": 1
        }
      },
      "filesurl": "http://localhost:8181/dirs/d1/files",
      "filescount": 1
    }
  },
  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 1
}
`)

	XHTTP(t, reg, "GET", "?inline=dirs.files.versions.*", ``,
		200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestInlineWildcards",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 3,
  "createdat": "2025-01-01T12:00:01Z",
  "modifiedat": "2025-01-01T12:00:02Z",

  "dirs": {
    "d1": {
      "dirid": "d1",
      "self": "http://localhost:8181/dirs/d1",
      "xid": "/dirs/d1",
      "epoch": 1,
      "createdat": "2025-01-01T12:00:02Z",
      "modifiedat": "2025-01-01T12:00:02Z",

      "files": {
        "f1": {
          "fileid": "f1",
          "versionid": "v1",
          "self": "http://localhost:8181/dirs/d1/files/f1$details",
          "xid": "/dirs/d1/files/f1",
          "epoch": 1,
          "isdefault": true,
          "createdat": "2025-01-01T12:00:02Z",
          "modifiedat": "2025-01-01T12:00:02Z",
          "ancestorid": "v1",
          "contenttype": "application/json",

          "documenturl": "http://localhost:8181/dirs/d1/files/f1",

          "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",

          "versions": {
            "v1": {
              "fileid": "f1",
              "versionid": "v1",
              "self": "http://localhost:8181/dirs/d1/files/f1/versions/v1$details",
              "xid": "/dirs/d1/files/f1/versions/v1",
              "epoch": 1,
              "isdefault": true,
              "createdat": "2025-01-01T12:00:02Z",
              "modifiedat": "2025-01-01T12:00:02Z",
              "ancestorid": "v1",
              "contenttype": "application/json",

              "file": {
                "hello": "world"
              },
              "documenturl": "http://localhost:8181/dirs/d1/files/f1/versions/v1"
            }
          },
          "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
          "versionscount": 1
        }
      },
      "filesurl": "http://localhost:8181/dirs/d1/files",
      "filescount": 1
    }
  },
  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 1
}
`)

	XHTTP(t, reg, "GET", "dirs/?inline=files.versions.*", ``,
		200, `{
  "d1": {
    "dirid": "d1",
    "self": "http://localhost:8181/dirs/d1",
    "xid": "/dirs/d1",
    "epoch": 1,
    "createdat": "2025-01-01T12:00:02Z",
    "modifiedat": "2025-01-01T12:00:02Z",

    "files": {
      "f1": {
        "fileid": "f1",
        "versionid": "v1",
        "self": "http://localhost:8181/dirs/d1/files/f1$details",
        "xid": "/dirs/d1/files/f1",
        "epoch": 1,
        "isdefault": true,
        "createdat": "2025-01-01T12:00:02Z",
        "modifiedat": "2025-01-01T12:00:02Z",
        "ancestorid": "v1",
        "contenttype": "application/json",

        "documenturl": "http://localhost:8181/dirs/d1/files/f1",

        "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",

        "versions": {
          "v1": {
            "fileid": "f1",
            "versionid": "v1",
            "self": "http://localhost:8181/dirs/d1/files/f1/versions/v1$details",
            "xid": "/dirs/d1/files/f1/versions/v1",
            "epoch": 1,
            "isdefault": true,
            "createdat": "2025-01-01T12:00:02Z",
            "modifiedat": "2025-01-01T12:00:02Z",
            "ancestorid": "v1",
            "contenttype": "application/json",

            "file": {
              "hello": "world"
            },
            "documenturl": "http://localhost:8181/dirs/d1/files/f1/versions/v1"
          }
        },
        "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
        "versionscount": 1
      }
    },
    "filesurl": "http://localhost:8181/dirs/d1/files",
    "filescount": 1
  }
}
`)

	XHTTP(t, reg, "GET", "dirs/?inline=files.*", ``,
		200, `{
  "d1": {
    "dirid": "d1",
    "self": "http://localhost:8181/dirs/d1",
    "xid": "/dirs/d1",
    "epoch": 1,
    "createdat": "2025-01-01T12:00:02Z",
    "modifiedat": "2025-01-01T12:00:02Z",

    "files": {
      "f1": {
        "fileid": "f1",
        "versionid": "v1",
        "self": "http://localhost:8181/dirs/d1/files/f1$details",
        "xid": "/dirs/d1/files/f1",
        "epoch": 1,
        "isdefault": true,
        "createdat": "2025-01-01T12:00:02Z",
        "modifiedat": "2025-01-01T12:00:02Z",
        "ancestorid": "v1",
        "contenttype": "application/json",

        "file": {
          "hello": "world"
        },
        "documenturl": "http://localhost:8181/dirs/d1/files/f1",

        "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",
        "meta": {
          "fileid": "f1",
          "self": "http://localhost:8181/dirs/d1/files/f1/meta",
          "xid": "/dirs/d1/files/f1/meta",
          "epoch": 1,
          "createdat": "2025-01-01T12:00:02Z",
          "modifiedat": "2025-01-01T12:00:02Z",
          "readonly": false,

          "defaultversionid": "v1",
          "defaultversionurl": "http://localhost:8181/dirs/d1/files/f1/versions/v1$details",
          "defaultversionsticky": false
        },

        "versions": {
          "v1": {
            "fileid": "f1",
            "versionid": "v1",
            "self": "http://localhost:8181/dirs/d1/files/f1/versions/v1$details",
            "xid": "/dirs/d1/files/f1/versions/v1",
            "epoch": 1,
            "isdefault": true,
            "createdat": "2025-01-01T12:00:02Z",
            "modifiedat": "2025-01-01T12:00:02Z",
            "ancestorid": "v1",
            "contenttype": "application/json",

            "file": {
              "hello": "world"
            },
            "documenturl": "http://localhost:8181/dirs/d1/files/f1/versions/v1"
          }
        },
        "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
        "versionscount": 1
      }
    },
    "filesurl": "http://localhost:8181/dirs/d1/files",
    "filescount": 1
  }
}
`)

	XHTTP(t, reg, "GET", "dirs/d1?inline=files.versions.*", ``,
		200, `{
  "dirid": "d1",
  "self": "http://localhost:8181/dirs/d1",
  "xid": "/dirs/d1",
  "epoch": 1,
  "createdat": "2025-01-01T12:00:02Z",
  "modifiedat": "2025-01-01T12:00:02Z",

  "files": {
    "f1": {
      "fileid": "f1",
      "versionid": "v1",
      "self": "http://localhost:8181/dirs/d1/files/f1$details",
      "xid": "/dirs/d1/files/f1",
      "epoch": 1,
      "isdefault": true,
      "createdat": "2025-01-01T12:00:02Z",
      "modifiedat": "2025-01-01T12:00:02Z",
      "ancestorid": "v1",
      "contenttype": "application/json",

      "documenturl": "http://localhost:8181/dirs/d1/files/f1",

      "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",

      "versions": {
        "v1": {
          "fileid": "f1",
          "versionid": "v1",
          "self": "http://localhost:8181/dirs/d1/files/f1/versions/v1$details",
          "xid": "/dirs/d1/files/f1/versions/v1",
          "epoch": 1,
          "isdefault": true,
          "createdat": "2025-01-01T12:00:02Z",
          "modifiedat": "2025-01-01T12:00:02Z",
          "ancestorid": "v1",
          "contenttype": "application/json",

          "file": {
            "hello": "world"
          },
          "documenturl": "http://localhost:8181/dirs/d1/files/f1/versions/v1"
        }
      },
      "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
      "versionscount": 1
    }
  },
  "filesurl": "http://localhost:8181/dirs/d1/files",
  "filescount": 1
}
`)

	XHTTP(t, reg, "GET", "dirs/d1?inline=files.*", ``,
		200, `{
  "dirid": "d1",
  "self": "http://localhost:8181/dirs/d1",
  "xid": "/dirs/d1",
  "epoch": 1,
  "createdat": "2025-01-01T12:00:02Z",
  "modifiedat": "2025-01-01T12:00:02Z",

  "files": {
    "f1": {
      "fileid": "f1",
      "versionid": "v1",
      "self": "http://localhost:8181/dirs/d1/files/f1$details",
      "xid": "/dirs/d1/files/f1",
      "epoch": 1,
      "isdefault": true,
      "createdat": "2025-01-01T12:00:02Z",
      "modifiedat": "2025-01-01T12:00:02Z",
      "ancestorid": "v1",
      "contenttype": "application/json",

      "file": {
        "hello": "world"
      },
      "documenturl": "http://localhost:8181/dirs/d1/files/f1",

      "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",
      "meta": {
        "fileid": "f1",
        "self": "http://localhost:8181/dirs/d1/files/f1/meta",
        "xid": "/dirs/d1/files/f1/meta",
        "epoch": 1,
        "createdat": "2025-01-01T12:00:02Z",
        "modifiedat": "2025-01-01T12:00:02Z",
        "readonly": false,

        "defaultversionid": "v1",
        "defaultversionurl": "http://localhost:8181/dirs/d1/files/f1/versions/v1$details",
        "defaultversionsticky": false
      },

      "versions": {
        "v1": {
          "fileid": "f1",
          "versionid": "v1",
          "self": "http://localhost:8181/dirs/d1/files/f1/versions/v1$details",
          "xid": "/dirs/d1/files/f1/versions/v1",
          "epoch": 1,
          "isdefault": true,
          "createdat": "2025-01-01T12:00:02Z",
          "modifiedat": "2025-01-01T12:00:02Z",
          "ancestorid": "v1",
          "contenttype": "application/json",

          "file": {
            "hello": "world"
          },
          "documenturl": "http://localhost:8181/dirs/d1/files/f1/versions/v1"
        }
      },
      "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
      "versionscount": 1
    }
  },
  "filesurl": "http://localhost:8181/dirs/d1/files",
  "filescount": 1
}
`)

	XHTTP(t, reg, "GET", "?inline=.*", ``, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#bad_inline",
  "title": "For \"/?inline=.*\", an error was found in \"inline\" value (.*): Unexpected \".\" in \".*\" at pos 1.",
  "subject": "/?inline=.*",
  "args": {
    "error_detail": "Unexpected \".\" in \".*\" at pos 1",
    "value": ".*"
  },
  "txid": "xxx",
  "source": "4a51b174cf4e:registry:info:94"
}
`)
	XHTTP(t, reg, "GET", "?inline=foo.*", ``, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#bad_inline",
  "title": "For \"/?inline=foo.*\", an error was found in \"inline\" value (foo.*): unknown or non-inlineable attribute specified.",
  "subject": "/?inline=foo.*",
  "args": {
    "error_detail": "unknown or non-inlineable attribute specified",
    "value": "foo.*"
  },
  "txid": "4f5a7cd3fd344b4e",
  "source": "244463f5fd17:registry:info:161"
}
`)
	XHTTP(t, reg, "GET", "?inline=foo*", ``, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#bad_inline",
  "title": "For \"/?inline=foo*\", an error was found in \"inline\" value (foo*): Unexpected \"*\" in \"foo*\".",
  "subject": "/?inline=foo*",
  "args": {
    "error_detail": "Unexpected \"*\" in \"foo*\"",
    "value": "foo*"
  },
  "txid": "xxx",
  "source": "4a51b174cf4e:registry:info:94"
}
`)

	XHTTP(t, reg, "GET", "?inline=dirs.bad*", ``, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#bad_inline",
  "title": "For \"/?inline=dirs.bad*\", an error was found in \"inline\" value (dirs.bad*): Unexpected \"*\" in \"bad*\".",
  "subject": "/?inline=dirs.bad*",
  "args": {
    "error_detail": "Unexpected \"*\" in \"bad*\"",
    "value": "dirs.bad*"
  },
  "txid": "xxx",
  "source": "4a51b174cf4e:registry:info:94"
}
`)
	XHTTP(t, reg, "GET", "?inline=dirs.bad.*", ``, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#bad_inline",
  "title": "For \"/?inline=dirs.bad.*\", an error was found in \"inline\" value (dirs.bad.*): unknown or non-inlineable attribute specified.",
  "subject": "/?inline=dirs.bad.*",
  "args": {
    "error_detail": "unknown or non-inlineable attribute specified",
    "value": "dirs.bad.*"
  },
  "txid": "6d41b9897cbb42fa",
  "source": "244463f5fd17:registry:info:161"
}
`)

	XHTTP(t, reg, "GET", "?inline=dirs.files.bad*", ``, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#bad_inline",
  "title": "For \"/?inline=dirs.files.bad*\", an error was found in \"inline\" value (dirs.files.bad*): Unexpected \"*\" in \"bad*\".",
  "subject": "/?inline=dirs.files.bad*",
  "args": {
    "error_detail": "Unexpected \"*\" in \"bad*\"",
    "value": "dirs.files.bad*"
  },
  "txid": "xxx",
  "source": "4a51b174cf4e:registry:info:94"
}
`)
	XHTTP(t, reg, "GET", "?inline=dirs.files.bad.*", ``, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#bad_inline",
  "title": "For \"/?inline=dirs.files.bad.*\", an error was found in \"inline\" value (dirs.files.bad.*): unknown or non-inlineable attribute specified.",
  "subject": "/?inline=dirs.files.bad.*",
  "args": {
    "error_detail": "unknown or non-inlineable attribute specified",
    "value": "dirs.files.bad.*"
  },
  "txid": "28d0b44fd45d4812",
  "source": "244463f5fd17:registry:info:161"
}
`)
	XHTTP(t, reg, "GET", "?inline=dirs.files.file*", ``, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#bad_inline",
  "title": "For \"/?inline=dirs.files.file*\", an error was found in \"inline\" value (dirs.files.file*): Unexpected \"*\" in \"file*\".",
  "subject": "/?inline=dirs.files.file*",
  "args": {
    "error_detail": "Unexpected \"*\" in \"file*\"",
    "value": "dirs.files.file*"
  },
  "txid": "xxx",
  "source": "4a51b174cf4e:registry:info:94"
}
`)
	XHTTP(t, reg, "GET", "?inline=dirs.files.file.*", ``, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#bad_inline",
  "title": "For \"/?inline=dirs.files.file.*\", an error was found in \"inline\" value (dirs.files.file.*): unknown or non-inlineable attribute specified.",
  "subject": "/?inline=dirs.files.file.*",
  "args": {
    "error_detail": "unknown or non-inlineable attribute specified",
    "value": "dirs.files.file.*"
  },
  "txid": "8b8628398365454e",
  "source": "244463f5fd17:registry:info:161"
}
`)

	XHTTP(t, reg, "GET", "?inline=dirs.files.meta*", ``, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#bad_inline",
  "title": "For \"/?inline=dirs.files.meta*\", an error was found in \"inline\" value (dirs.files.meta*): Unexpected \"*\" in \"meta*\".",
  "subject": "/?inline=dirs.files.meta*",
  "args": {
    "error_detail": "Unexpected \"*\" in \"meta*\"",
    "value": "dirs.files.meta*"
  },
  "txid": "xxx",
  "source": "4a51b174cf4e:registry:info:94"
}
`)
	XHTTP(t, reg, "GET", "?inline=dirs.files.meta.*", ``, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#bad_inline",
  "title": "For \"/?inline=dirs.files.meta.*\", an error was found in \"inline\" value (dirs.files.meta.*): unknown or non-inlineable attribute specified.",
  "subject": "/?inline=dirs.files.meta.*",
  "args": {
    "error_detail": "unknown or non-inlineable attribute specified",
    "value": "dirs.files.meta.*"
  },
  "txid": "64c5106237ec49ab",
  "source": "244463f5fd17:registry:info:161"
}
`)

	XHTTP(t, reg, "GET", "?inline=dirs.files.versions.bad*", ``, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#bad_inline",
  "title": "For \"/?inline=dirs.files.versions.bad*\", an error was found in \"inline\" value (dirs.files.versions.bad*): Unexpected \"*\" in \"bad*\".",
  "subject": "/?inline=dirs.files.versions.bad*",
  "args": {
    "error_detail": "Unexpected \"*\" in \"bad*\"",
    "value": "dirs.files.versions.bad*"
  },
  "txid": "xxx",
  "source": "4a51b174cf4e:registry:info:94"
}
`)
	XHTTP(t, reg, "GET", "?inline=dirs.files.versions.file*", ``, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#bad_inline",
  "title": "For \"/?inline=dirs.files.versions.file*\", an error was found in \"inline\" value (dirs.files.versions.file*): Unexpected \"*\" in \"file*\".",
  "subject": "/?inline=dirs.files.versions.file*",
  "args": {
    "error_detail": "Unexpected \"*\" in \"file*\"",
    "value": "dirs.files.versions.file*"
  },
  "txid": "xxx",
  "source": "4a51b174cf4e:registry:info:94"
}
`)
	XHTTP(t, reg, "GET", "?inline=dirs.files.versions.file.*", ``, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#bad_inline",
  "title": "For \"/?inline=dirs.files.versions.file.*\", an error was found in \"inline\" value (dirs.files.versions.file.*): unknown or non-inlineable attribute specified.",
  "subject": "/?inline=dirs.files.versions.file.*",
  "args": {
    "error_detail": "unknown or non-inlineable attribute specified",
    "value": "dirs.files.versions.file.*"
  },
  "txid": "0d675d639f9c406a",
  "source": "244463f5fd17:registry:info:161"
}
`)
	XHTTP(t, reg, "GET", "?inline=dirs.files.versions.file.bad*", ``, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#bad_inline",
  "title": "For \"/?inline=dirs.files.versions.file.bad*\", an error was found in \"inline\" value (dirs.files.versions.file.bad*): Unexpected \"*\" in \"bad*\".",
  "subject": "/?inline=dirs.files.versions.file.bad*",
  "args": {
    "error_detail": "Unexpected \"*\" in \"bad*\"",
    "value": "dirs.files.versions.file.bad*"
  },
  "txid": "xxx",
  "source": "4a51b174cf4e:registry:info:94"
}
`)

	XHTTP(t, reg, "GET", "?inline=model.*", ``, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#bad_inline",
  "title": "For \"/?inline=model.*\", an error was found in \"inline\" value (model.*): unknown or non-inlineable attribute specified.",
  "subject": "/?inline=model.*",
  "args": {
    "error_detail": "unknown or non-inlineable attribute specified",
    "value": "model.*"
  },
  "txid": "95963c602ea04f7b",
  "source": "244463f5fd17:registry:info:161"
}
`)
	XHTTP(t, reg, "GET", "?inline=model.bad*", ``, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#bad_inline",
  "title": "For \"/?inline=model.bad*\", an error was found in \"inline\" value (model.bad*): Unexpected \"*\" in \"bad*\".",
  "subject": "/?inline=model.bad*",
  "args": {
    "error_detail": "Unexpected \"*\" in \"bad*\"",
    "value": "model.bad*"
  },
  "txid": "xxx",
  "source": "4a51b174cf4e:registry:info:94"
}
`)
	XHTTP(t, reg, "GET", "?inline=capabilities.*", ``, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#bad_inline",
  "title": "For \"/?inline=capabilities.*\", an error was found in \"inline\" value (capabilities.*): unknown or non-inlineable attribute specified.",
  "subject": "/?inline=capabilities.*",
  "args": {
    "error_detail": "unknown or non-inlineable attribute specified",
    "value": "capabilities.*"
  },
  "txid": "18fc11cf26784374",
  "source": "244463f5fd17:registry:info:161"
}
`)
	XHTTP(t, reg, "GET", "?inline=capabilities.bad*", ``, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#bad_inline",
  "title": "For \"/?inline=capabilities.bad*\", an error was found in \"inline\" value (capabilities.bad*): Unexpected \"*\" in \"bad*\".",
  "subject": "/?inline=capabilities.bad*",
  "args": {
    "error_detail": "Unexpected \"*\" in \"bad*\"",
    "value": "capabilities.bad*"
  },
  "txid": "xxx",
  "source": "4a51b174cf4e:registry:info:94"
}
`)

}

func TestInlineEmpty(t *testing.T) {
	reg := NewRegistry("TestInlineEmpty")
	defer PassDeleteReg(t, reg)

	model := `{
  "groups": {
    "dirs": {
      "singular": "dir",
      "resources": {
        "files": {
          "singular": "file",
          "maxversions": 0,
          "setversionid": true,
          "hasdocument": true
        }
      }
    }
  }
}`
	XHTTP(t, reg, "PUT", "/modelsource", model, 200, model+"\n")

	XHTTP(t, reg, "GET", "/?inline", "", 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestInlineEmpty",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 2,
  "createdat": "2025-01-01T12:00:01Z",
  "modifiedat": "2025-01-01T12:00:02Z",

  "dirs": {},
  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 0
}
`)

	XHTTP(t, reg, "GET", "/?inline=dirs", "", 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestInlineEmpty",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 2,
  "createdat": "2025-01-01T12:00:01Z",
  "modifiedat": "2025-01-01T12:00:02Z",

  "dirs": {},
  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 0
}
`)

	XHTTP(t, reg, "GET", "/?inline=dirs.files", "", 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestInlineEmpty",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 2,
  "createdat": "2025-01-01T12:00:01Z",
  "modifiedat": "2025-01-01T12:00:02Z",

  "dirs": {},
  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 0
}
`)

	XHTTP(t, reg, "GET", "/?inline=dirs.files.versions", "", 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestInlineEmpty",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 2,
  "createdat": "2025-01-01T12:00:01Z",
  "modifiedat": "2025-01-01T12:00:02Z",

  "dirs": {},
  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 0
}
`)

	XHTTP(t, reg, "GET", "/?inline=dirs.files.versions,dirs.files.meta", "", 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestInlineEmpty",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 2,
  "createdat": "2025-01-01T12:00:01Z",
  "modifiedat": "2025-01-01T12:00:02Z",

  "dirs": {},
  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 0
}
`)

	XHTTP(t, reg, "PUT", "/dirs/d1", `{}`, 201, `{
  "dirid": "d1",
  "self": "http://localhost:8181/dirs/d1",
  "xid": "/dirs/d1",
  "epoch": 1,
  "createdat": "2024-01-01T12:00:01Z",
  "modifiedat": "2024-01-01T12:00:01Z",

  "filesurl": "http://localhost:8181/dirs/d1/files",
  "filescount": 0
}
`)

	XHTTP(t, reg, "GET", "/?inline", "", 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestInlineEmpty",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 3,
  "createdat": "2025-01-01T12:00:01Z",
  "modifiedat": "2025-01-01T12:00:02Z",

  "dirs": {
    "d1": {
      "dirid": "d1",
      "self": "http://localhost:8181/dirs/d1",
      "xid": "/dirs/d1",
      "epoch": 1,
      "createdat": "2025-01-01T12:00:02Z",
      "modifiedat": "2025-01-01T12:00:02Z",

      "files": {},
      "filesurl": "http://localhost:8181/dirs/d1/files",
      "filescount": 0
    }
  },
  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 1
}
`)

	XHTTP(t, reg, "GET", "/?inline=dirs", "", 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestInlineEmpty",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 3,
  "createdat": "2025-01-01T12:00:01Z",
  "modifiedat": "2025-01-01T12:00:02Z",

  "dirs": {
    "d1": {
      "dirid": "d1",
      "self": "http://localhost:8181/dirs/d1",
      "xid": "/dirs/d1",
      "epoch": 1,
      "createdat": "2025-01-01T12:00:02Z",
      "modifiedat": "2025-01-01T12:00:02Z",

      "filesurl": "http://localhost:8181/dirs/d1/files",
      "filescount": 0
    }
  },
  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 1
}
`)

	XHTTP(t, reg, "GET", "/?inline=dirs.files", "", 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestInlineEmpty",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 3,
  "createdat": "2025-01-01T12:00:01Z",
  "modifiedat": "2025-01-01T12:00:02Z",

  "dirs": {
    "d1": {
      "dirid": "d1",
      "self": "http://localhost:8181/dirs/d1",
      "xid": "/dirs/d1",
      "epoch": 1,
      "createdat": "2025-01-01T12:00:02Z",
      "modifiedat": "2025-01-01T12:00:02Z",

      "files": {},
      "filesurl": "http://localhost:8181/dirs/d1/files",
      "filescount": 0
    }
  },
  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 1
}
`)

	XHTTP(t, reg, "GET", "/?inline=dirs.files.versions", "", 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestInlineEmpty",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 3,
  "createdat": "2025-01-01T12:00:01Z",
  "modifiedat": "2025-01-01T12:00:02Z",

  "dirs": {
    "d1": {
      "dirid": "d1",
      "self": "http://localhost:8181/dirs/d1",
      "xid": "/dirs/d1",
      "epoch": 1,
      "createdat": "2025-01-01T12:00:02Z",
      "modifiedat": "2025-01-01T12:00:02Z",

      "files": {},
      "filesurl": "http://localhost:8181/dirs/d1/files",
      "filescount": 0
    }
  },
  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 1
}
`)

	XHTTP(t, reg, "GET", "/?inline=dirs.files.versions,dirs.files.meta", "", 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestInlineEmpty",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 3,
  "createdat": "2025-01-01T12:00:01Z",
  "modifiedat": "2025-01-01T12:00:02Z",

  "dirs": {
    "d1": {
      "dirid": "d1",
      "self": "http://localhost:8181/dirs/d1",
      "xid": "/dirs/d1",
      "epoch": 1,
      "createdat": "2025-01-01T12:00:02Z",
      "modifiedat": "2025-01-01T12:00:02Z",

      "files": {},
      "filesurl": "http://localhost:8181/dirs/d1/files",
      "filescount": 0
    }
  },
  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 1
}
`)

	XHTTP(t, reg, "GET", "/dirs?inline=files.versions,files.meta", "", 200, `{
  "d1": {
    "dirid": "d1",
    "self": "http://localhost:8181/dirs/d1",
    "xid": "/dirs/d1",
    "epoch": 1,
    "createdat": "2025-01-01T12:00:02Z",
    "modifiedat": "2025-01-01T12:00:02Z",

    "files": {},
    "filesurl": "http://localhost:8181/dirs/d1/files",
    "filescount": 0
  }
}
`)

	XHTTP(t, reg, "GET", "/dirs/d1?inline=files.versions,files.meta", "", 200, `{
  "dirid": "d1",
  "self": "http://localhost:8181/dirs/d1",
  "xid": "/dirs/d1",
  "epoch": 1,
  "createdat": "2025-01-01T12:00:02Z",
  "modifiedat": "2025-01-01T12:00:02Z",

  "files": {},
  "filesurl": "http://localhost:8181/dirs/d1/files",
  "filescount": 0
}
`)

}
