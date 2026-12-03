package tests

import (
	. "github.com/xregistry/server/common"
	"testing"
)

func TestOptions(t *testing.T) {
	reg := NewRegistry("TestOptions")
	defer PassDeleteReg(t, reg)

	// Test OPTIONS on root
	XCheckHTTP(t, reg, &HTTPTest{
		Name:   "OPTIONS /",
		URL:    "/",
		Method: "OPTIONS",

		Code: 200,
		ResHeaders: []string{
			"Allow:GET, OPTIONS, PATCH, POST, PUT",
			"Access-Control-Allow-Methods:GET, OPTIONS, PATCH, POST, PUT",
			"xRegistry-txid: xxx",
		},
		ResBody: "",
	})

	// Test OPTIONS on /capabilities
	XCheckHTTP(t, reg, &HTTPTest{
		Name:   "OPTIONS /capabilities",
		URL:    "/capabilities",
		Method: "OPTIONS",

		Code: 200,
		ResHeaders: []string{
			"Allow:GET, OPTIONS, PATCH, PUT",
			"Access-Control-Allow-Methods:GET, OPTIONS, PATCH, PUT",
			"xRegistry-txid: xxx",
		},
		ResBody: "",
	})

	// Test OPTIONS on /capabilitiesoffered (read-only)
	XCheckHTTP(t, reg, &HTTPTest{
		Name:   "OPTIONS /capabilitiesoffered",
		URL:    "/capabilitiesoffered",
		Method: "OPTIONS",

		Code: 200,
		ResHeaders: []string{
			"Allow:GET, OPTIONS",
			"Access-Control-Allow-Methods:GET, OPTIONS",
			"xRegistry-txid: xxx",
		},
		ResBody: "",
	})

	// Test OPTIONS on /model (read-only)
	XCheckHTTP(t, reg, &HTTPTest{
		Name:   "OPTIONS /model",
		URL:    "/model",
		Method: "OPTIONS",

		Code: 200,
		ResHeaders: []string{
			"Allow:GET, OPTIONS",
			"Access-Control-Allow-Methods:GET, OPTIONS",
			"xRegistry-txid: xxx",
		},
		ResBody: "",
	})

	// Test OPTIONS on /modelsource
	XCheckHTTP(t, reg, &HTTPTest{
		Name:   "OPTIONS /modelsource",
		URL:    "/modelsource",
		Method: "OPTIONS",

		Code: 200,
		ResHeaders: []string{
			"Allow:GET, OPTIONS, PUT",
			"Access-Control-Allow-Methods:GET, OPTIONS, PUT",
			"xRegistry-txid: xxx",
		},
		ResBody: "",
	})

	// Test OPTIONS on /export (read-only)
	XCheckHTTP(t, reg, &HTTPTest{
		Name:   "OPTIONS /export",
		URL:    "/export",
		Method: "OPTIONS",

		Code: 200,
		ResHeaders: []string{
			"Allow:GET, OPTIONS",
			"Access-Control-Allow-Methods:GET, OPTIONS",
			"xRegistry-txid: xxx",
		},
		ResBody: "",
	})
}

func TestOptionsWithGroups(t *testing.T) {
	reg := NewRegistry("TestOptionsWithGroups")
	defer PassDeleteReg(t, reg)

	// Add group and resource models
	model := `{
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
	XHTTP(t, reg, "PUT", "/modelsource", model, 200, model+"\n")

	// Create a group
	XHTTP(t, reg, "PUT", "/dirs/d1", "{}", 201, `{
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

	// Test OPTIONS on /dirs (collection)
	XCheckHTTP(t, reg, &HTTPTest{
		Name:   "OPTIONS /dirs",
		URL:    "/dirs",
		Method: "OPTIONS",

		Code: 200,
		ResHeaders: []string{
			"Allow:DELETE, GET, OPTIONS, PATCH, POST",
			"Access-Control-Allow-Methods:DELETE, GET, OPTIONS, PATCH, POST",
			"xRegistry-txid: xxx",
		},
		ResBody: "",
	})

	// Test OPTIONS on /dirs/d1 (group entity)
	XCheckHTTP(t, reg, &HTTPTest{
		Name:   "OPTIONS /dirs/d1",
		URL:    "/dirs/d1",
		Method: "OPTIONS",

		Code: 200,
		ResHeaders: []string{
			"Allow:DELETE, GET, OPTIONS, PATCH, POST, PUT",
			"Access-Control-Allow-Methods:DELETE, GET, OPTIONS, PATCH, POST, PUT",
			"xRegistry-txid: xxx",
		},
		ResBody: "",
	})

	// Test OPTIONS on /dirs/d1/files (resource collection)
	XCheckHTTP(t, reg, &HTTPTest{
		Name:   "OPTIONS /dirs/d1/files",
		URL:    "/dirs/d1/files",
		Method: "OPTIONS",

		Code: 200,
		ResHeaders: []string{
			"Allow:DELETE, GET, OPTIONS, PATCH, POST",
			"Access-Control-Allow-Methods:DELETE, GET, OPTIONS, PATCH, POST",
			"xRegistry-txid: xxx",
		},
		ResBody: "",
	})
}

func TestOptionsWithResources(t *testing.T) {
	reg := NewRegistry("TestOptionsWithResources")
	defer PassDeleteReg(t, reg)

	// Add group and resource models
	model := `{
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
	XHTTP(t, reg, "PUT", "/modelsource", model, 200, model+"\n")

	// Create a group and resource
	XHTTP(t, reg, "PUT", "/dirs/d1/files/f1/versions/v1$details", "{}", 201, `{
  "fileid": "f1",
  "versionid": "v1",
  "self": "http://localhost:8181/dirs/d1/files/f1/versions/v1",
  "xid": "/dirs/d1/files/f1/versions/v1",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2024-01-01T12:00:01Z",
  "modifiedat": "2024-01-01T12:00:01Z",
  "ancestorid": "v1"
}
`)

	// Test OPTIONS on /dirs/d1/files/f1 (resource entity)
	XCheckHTTP(t, reg, &HTTPTest{
		Name:   "OPTIONS /dirs/d1/files/f1",
		URL:    "/dirs/d1/files/f1",
		Method: "OPTIONS",

		Code: 200,
		ResHeaders: []string{
			"Allow:DELETE, GET, OPTIONS, PATCH, POST, PUT",
			"Access-Control-Allow-Methods:DELETE, GET, OPTIONS, PATCH, POST, PUT",
			"xRegistry-txid: xxx",
		},
		ResBody: "",
	})

	// Test OPTIONS on /dirs/d1/files/f1/meta
	XCheckHTTP(t, reg, &HTTPTest{
		Name:   "OPTIONS /dirs/d1/files/f1/meta",
		URL:    "/dirs/d1/files/f1/meta",
		Method: "OPTIONS",

		Code: 200,
		ResHeaders: []string{
			"Allow: GET, OPTIONS, PATCH, PUT",
			"Access-Control-Allow-Methods: GET, OPTIONS, PATCH, PUT",
			"xRegistry-txid: xxx",
		},
		ResBody: "",
	})

	// Test OPTIONS on /dirs/d1/files/f1/versions (versions collection)
	XCheckHTTP(t, reg, &HTTPTest{
		Name:   "OPTIONS /dirs/d1/files/f1/versions",
		URL:    "/dirs/d1/files/f1/versions",
		Method: "OPTIONS",

		Code: 200,
		ResHeaders: []string{
			"Allow:DELETE, GET, OPTIONS, PATCH, POST",
			"Access-Control-Allow-Methods:DELETE, GET, OPTIONS, PATCH, POST",
			"xRegistry-txid: xxx",
		},
		ResBody: "",
	})

	// Use "v1" as the version ID since that's what we created the resource with
	vID := "v1"

	// Test OPTIONS on /dirs/d1/files/f1/versions/v1 (version entity)
	XCheckHTTP(t, reg, &HTTPTest{
		Name:   "OPTIONS /dirs/d1/files/f1/versions/" + vID,
		URL:    "/dirs/d1/files/f1/versions/" + vID,
		Method: "OPTIONS",

		Code: 200,
		ResHeaders: []string{
			"Allow:DELETE, GET, OPTIONS, PATCH, PUT",
			"Access-Control-Allow-Methods:DELETE, GET, OPTIONS, PATCH, PUT",
			"xRegistry-txid: xxx",
		},
		ResBody: "",
	})
}

func TestOptionsWithCapabilities(t *testing.T) {
	reg := NewRegistry("TestOptionsWithCapabilities")
	defer PassDeleteReg(t, reg)

	// Add group and resource models
	model := `{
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
	XHTTP(t, reg, "PUT", "/modelsource", model, 200, model+"\n")

	// Disable entities.mutable capability
	XHTTP(t, reg, "PUT", "/capabilities", `{
		"available": {
			"entities": {
				"mutable": false
			},
			"modelsource": {
				"mutable": true
			},
			"capabilities": {
				"mutable": true
			}
		}
	}`, 200, `{
  "available": {
    "capabilities": {
      "mutable": true
    },
    "entities": {
      "mutable": false
    },
    "modelsource": {
      "mutable": true
    }
  },
  "compatibilities": {},
  "flags": [],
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

	// Test OPTIONS on root - should only have GET with entities immutable
	XCheckHTTP(t, reg, &HTTPTest{
		Name:   "OPTIONS / with immutable entities",
		URL:    "/",
		Method: "OPTIONS",

		Code: 200,
		ResHeaders: []string{
			"Allow:GET, OPTIONS",
			"Access-Control-Allow-Methods:GET, OPTIONS",
			"xRegistry-txid: xxx",
		},
		ResBody: "",
	})

	// Test OPTIONS on /capabilities - should still be mutable
	XCheckHTTP(t, reg, &HTTPTest{
		Name:   "OPTIONS /capabilities with immutable entities",
		URL:    "/capabilities",
		Method: "OPTIONS",

		Code: 200,
		ResHeaders: []string{
			"Allow:GET, OPTIONS, PATCH, PUT",
			"Access-Control-Allow-Methods:GET, OPTIONS, PATCH, PUT",
			"xRegistry-txid: xxx",
		},
		ResBody: "",
	})

	// Make capabilities immutable too
	XHTTP(t, reg, "PUT", "/capabilities", `{
		"available": {
			"capabilities": {
				"mutable": false
			},
			"entities": {
				"mutable": false
			},
			"modelsource": {
				"mutable": true
			}
		}
	}`, 200, `{
  "available": {
    "capabilities": {
      "mutable": false
    },
    "entities": {
      "mutable": false
    },
    "modelsource": {
      "mutable": true
    }
  },
  "compatibilities": {},
  "flags": [],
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

	// Test OPTIONS on /capabilities - should now be read-only
	XCheckHTTP(t, reg, &HTTPTest{
		Name:   "OPTIONS /capabilities with immutable capabilities",
		URL:    "/capabilities",
		Method: "OPTIONS",

		Code: 200,
		ResHeaders: []string{
			"Allow:GET, OPTIONS",
			"Access-Control-Allow-Methods:GET, OPTIONS",
			"xRegistry-txid: xxx",
		},
		ResBody: "",
	})

	// /modelsource should still be available since we didn't disable it
	XCheckHTTP(t, reg, &HTTPTest{
		Name:   "OPTIONS /modelsource (still available)",
		URL:    "/modelsource",
		Method: "OPTIONS",

		Code: 200,
		ResHeaders: []string{
			"Allow:GET, OPTIONS, PUT",
			"Access-Control-Allow-Methods:GET, OPTIONS, PUT",
			"xRegistry-txid: xxx",
		},
		ResBody: "",
	})
}
