package tests

import (
	"encoding/json"
	"strings"
	"testing"

	. "github.com/xregistry/server/common"
)

func TestCapabilitySimple(t *testing.T) {
	reg := NewRegistry("TestCapabilitySimple")
	defer PassDeleteReg(t, reg)

	XHTTP(t, reg, "GET", "/capabilities/foo", ``, 404,
		`{
  "type": "https://github.com/xregistry/spec/blob/main/core/http.md#api_not_found",
  "title": "The specified API is not supported: /capabilities/foo.",
  "subject": "/capabilities/foo",
  "txid": "xxx",
  "source": ":registry:httpStuff:1258"
}
`)

	XHTTP(t, reg, "GET", "/capabilities", ``, 200, `{
  "available": {
    ".xregistry": {
      "mutable": false
    },
    "capabilities": {
      "mutable": true
    },
    "capabilitiesoffered": {
      "mutable": false
    },
    "entities": {
      "mutable": true
    },
    "export": {
      "mutable": false
    },
    "model": {
      "mutable": false
    },
    "modelsource": {
      "mutable": true
    }
  },
  "compatibilities": {
    "avro*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "jsonschema*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "jsonstructure*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "numbers": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "protobuf*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "xmlschema*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ]
  },
  "flags": [
    "bare",
    "binary",
    "collections",
    "doc",
    "epoch",
    "filter",
    "ignore",
    "inline",
    "limit",
    "offset",
    "setdefaultversionid",
    "sort",
    "specversion"
  ],
  "formats": [
    "avro*",
    "jsonschema*",
    "jsonstructure*",
    "numbers",
    "protobuf*",
    "xmlschema*"
  ],
  "ignores": [
    "capabilities",
    "defaultversionid",
    "defaultversionsticky",
    "epoch",
    "id",
    "modelsource",
    "readonly"
  ],
  "maxversionslimit": 0,
  "pagination": true,
  "shortself": false,
  "specversions": [
    "`+SPECVERSION+`"
  ],
  "versionmodes": [
    "createdat",
    "manual",
    "modifiedat",
    "semver"
  ]
}
`)

	XHTTP(t, reg, "GET", "?inline=capabilities", ``, 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestCapabilitySimple",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 1,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:01Z",

  "capabilities": {
    "available": {
      ".xregistry": {
        "mutable": false
      },
      "capabilities": {
        "mutable": true
      },
      "capabilitiesoffered": {
        "mutable": false
      },
      "entities": {
        "mutable": true
      },
      "export": {
        "mutable": false
      },
      "model": {
        "mutable": false
      },
      "modelsource": {
        "mutable": true
      }
    },
    "compatibilities": {
      "avro*": [
        "backward",
        "backward_transitive",
        "forward",
        "forward_transitive",
        "full",
        "full_transitive"
      ],
      "jsonschema*": [
        "backward",
        "backward_transitive",
        "forward",
        "forward_transitive",
        "full",
        "full_transitive"
      ],
      "jsonstructure*": [
        "backward",
        "backward_transitive",
        "forward",
        "forward_transitive",
        "full",
        "full_transitive"
      ],
      "numbers": [
        "backward",
        "backward_transitive",
        "forward",
        "forward_transitive",
        "full",
        "full_transitive"
      ],
      "protobuf*": [
        "backward",
        "backward_transitive",
        "forward",
        "forward_transitive",
        "full",
        "full_transitive"
      ],
      "xmlschema*": [
        "backward",
        "backward_transitive",
        "forward",
        "forward_transitive",
        "full",
        "full_transitive"
      ]
    },
    "flags": [
      "bare",
      "binary",
      "collections",
      "doc",
      "epoch",
      "filter",
      "ignore",
      "inline",
      "limit",
      "offset",
      "setdefaultversionid",
      "sort",
      "specversion"
    ],
    "formats": [
      "avro*",
      "jsonschema*",
      "jsonstructure*",
      "numbers",
      "protobuf*",
      "xmlschema*"
    ],
    "ignores": [
      "capabilities",
      "defaultversionid",
      "defaultversionsticky",
      "epoch",
      "id",
      "modelsource",
      "readonly"
    ],
    "maxversionslimit": 0,
    "pagination": true,
    "shortself": false,
    "specversions": [
      "`+SPECVERSION+`"
    ],
    "versionmodes": [
      "createdat",
      "manual",
      "modifiedat",
      "semver"
    ]
  }
}
`)

	tests := []struct {
		Name string
		Cap  string
		Exp  string
	}{
		{
			Name: "empty",
			Cap:  `{}`,
			Exp: `{
  "available": {
    "entities": {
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
    "` + SPECVERSION + `"
  ],
  "versionmodes": [
    "manual"
  ]
}`,
		},
		{
			Name: "full mutable",
			Cap: `{"available":{
                     "modelsource":{"mutable":true},
                     "entities":{"mutable":true},
                     "capabilities":{"mutable":true}}}`,
			Exp: `{
  "available": {
    "capabilities": {
      "mutable": true
    },
    "entities": {
      "mutable": true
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
    "` + SPECVERSION + `"
  ],
  "versionmodes": [
    "manual"
  ]
}`,
		},
		{
			Name: "dup mutable",
			Cap: `{"available":{
                     "modelsource":{"mutable":true},
                     "entities":{"mutable":true},
                     "capabilities":{"mutable":true}}}`,
			Exp: `{
  "available": {
    "capabilities": {
      "mutable": true
    },
    "entities": {
      "mutable": true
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
    "` + SPECVERSION + `"
  ],
  "versionmodes": [
    "manual"
  ]
}`,
		},

		{
			Name: "missing specversion",
			Cap:  `{"specversions":[]}`,
			Exp: `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#capability_missing_value",
  "title": "The \"specversions\" capability needs to contain \"` + SPECVERSION + `\".",
  "subject": "/capabilities",
  "args": {
    "name": "specversions",
    "value": "` + SPECVERSION + `"
  },
  "txid": "xxx",
  "source": ":common:capabilities:232"
}`,
		},

		{
			Name: "extra key",
			Cap:  `{"pagination": true, "bad": true}`,
			Exp: `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#capability_unknown",
  "title": "Unknown capability specified: bad.",
  "subject": "/capabilities",
  "args": {
    "field": "bad"
  },
  "txid": "xxx",
  "source": ":common:capabilities:251"
}`,
		},
	}

	for _, test := range tests {
		c, xErr := ParseCapabilities([]byte(test.Cap))
		if xErr == nil {
			xErr = c.Validate()
		}
		res := ""
		if xErr != nil {
			xErr.TxID = "xxx"
			res = xErr.ToJSON()
		} else {
			buf, _ := json.MarshalIndent(c, "", "  ")
			res = string(buf)
		}
		XEqual(t, test.Name, res, test.Exp)
	}
}

func TestCapabilityPath(t *testing.T) {
	reg := NewRegistry("TestCapabilityPath")
	defer PassDeleteReg(t, reg)

	XHTTP(t, reg, "GET", "/capabilities", ``, 200, `{
  "available": {
    ".xregistry": {
      "mutable": false
    },
    "capabilities": {
      "mutable": true
    },
    "capabilitiesoffered": {
      "mutable": false
    },
    "entities": {
      "mutable": true
    },
    "export": {
      "mutable": false
    },
    "model": {
      "mutable": false
    },
    "modelsource": {
      "mutable": true
    }
  },
  "compatibilities": {
    "avro*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "jsonschema*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "jsonstructure*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "numbers": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "protobuf*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "xmlschema*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ]
  },
  "flags": [
    "bare",
    "binary",
    "collections",
    "doc",
    "epoch",
    "filter",
    "ignore",
    "inline",
    "limit",
    "offset",
    "setdefaultversionid",
    "sort",
    "specversion"
  ],
  "formats": [
    "avro*",
    "jsonschema*",
    "jsonstructure*",
    "numbers",
    "protobuf*",
    "xmlschema*"
  ],
  "ignores": [
    "capabilities",
    "defaultversionid",
    "defaultversionsticky",
    "epoch",
    "id",
    "modelsource",
    "readonly"
  ],
  "maxversionslimit": 0,
  "pagination": true,
  "shortself": false,
  "specversions": [
    "`+SPECVERSION+`"
  ],
  "versionmodes": [
    "createdat",
    "manual",
    "modifiedat",
    "semver"
  ]
}
`)

	// Verify current epoch value
	XHTTP(t, reg, "GET", "/", ``, 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestCapabilityPath",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 1,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:01Z"
}
`)

	// Try to clear it all - some can't be totally erased
	XHTTP(t, reg, "PUT", "/capabilities", `{"flags":["inline"]}`, 200,
		`{
  "available": {
    "entities": {
      "mutable": true
    }
  },
  "compatibilities": {},
  "flags": [
    "inline"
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

	// Make sure it's turned off, but turn it on for the rest of the
	// tests
	XHTTP(t, reg, "GET", "/capabilities", ``, 400,
		`{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#not_available",
  "title": "The requested data (/capabilities) is not available.",
  "subject": "/capabilities",
  "txid": "xxx",
  "source": "b1fcff68b7f8:registry:httpStuff:655"
}
`)

	XNoErr(t, reg.Refresh(FOR_WRITE))
	reg.Capabilities.SetAvailable("capabilities", true)
	reg.Capabilities.SetAvailable("entities", true)
	XNoErr(t, reg.SaveCapabilities())
	// Epoch should now be 3

	// Notice no flags are enabled, so inline is ignored
	XHTTP(t, reg, "PUT", "/?inline=capabilities",
		`{"capabilities":{"available":{"capabilities":{"mutable":true}}}}`,
		200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestCapabilityPath",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 4,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z"
}
`)

	// Make sure the Registry epoch changed
	XHTTP(t, reg, "GET", "/", ``, 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestCapabilityPath",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 4,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z"
}
`)

	XHTTP(t, reg, "GET", "/capabilities", ``, 200, `{
  "available": {
    "capabilities": {
      "mutable": true
    },
    "entities": {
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

	// Setting to nulls
	XHTTP(t, reg, "PUT", "/capabilities", `{
  "available": {"capabilities":{"mutable":true}},
  "flags": null,
  "ignores": null,
  "pagination": null,
  "shortself": null,
  "specversions": null
}`, 200,
		`{
  "available": {
    "capabilities": {
      "mutable": true
    },
    "entities": {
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

	XHTTP(t, reg, "GET", "/capabilities", ``, 200, `{
  "available": {
    "capabilities": {
      "mutable": true
    },
    "entities": {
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

	// Testing setting everything to the default
	XHTTP(t, reg, "PUT", "/capabilities", `{
  "available": {
    "capabilities": {
      "mutable": true
    },
    "capabilitiesoffered": {
      "mutable": false
    },
    "entities": {
      "mutable": true
    },
    "export": {
      "mutable": false
    },
    "model": {
      "mutable": false
    },
    "modelsource": {
      "mutable": true
    }
  },
  "compatibilities": {
    "avro*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "jsonschema*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "jsonstructure*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "numbers": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "protobuf*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "xmlschema*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ]
  },
  "flags": [
    "bare", "binary", "collections", "doc", "epoch", "filter", "inline",
    "ignore", "setdefaultversionid", "sort", "specversion"
  ],
  "formats": [
    "avro*",
    "jsonschema*",
    "jsonstructure*",
    "numbers",
    "protobuf*",
    "xmlschema*"
  ],
  "ignores": [ "capabilities", "defaultversionid", "defaultversionsticky",
    "epoch", "id", "modelsource", "readonly" ],
  "maxversionslimit": 0,
  "pagination": true,
  "shortself": false,
  "specversions": [ "`+SPECVERSION+`" ],
  "versionmodes": [ "createdat", "manual", "modifiedat", "semver" ]
}`, 200,
		`{
  "available": {
    "capabilities": {
      "mutable": true
    },
    "capabilitiesoffered": {
      "mutable": false
    },
    "entities": {
      "mutable": true
    },
    "export": {
      "mutable": false
    },
    "model": {
      "mutable": false
    },
    "modelsource": {
      "mutable": true
    }
  },
  "compatibilities": {
    "avro*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "jsonschema*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "jsonstructure*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "numbers": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "protobuf*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "xmlschema*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ]
  },
  "flags": [
    "bare",
    "binary",
    "collections",
    "doc",
    "epoch",
    "filter",
    "ignore",
    "inline",
    "limit",
    "offset",
    "setdefaultversionid",
    "sort",
    "specversion"
  ],
  "formats": [
    "avro*",
    "jsonschema*",
    "jsonstructure*",
    "numbers",
    "protobuf*",
    "xmlschema*"
  ],
  "ignores": [
    "capabilities",
    "defaultversionid",
    "defaultversionsticky",
    "epoch",
    "id",
    "modelsource",
    "readonly"
  ],
  "maxversionslimit": 0,
  "pagination": true,
  "shortself": false,
  "specversions": [
    "`+SPECVERSION+`"
  ],
  "versionmodes": [
    "createdat",
    "manual",
    "modifiedat",
    "semver"
  ]
}
`)

	XHTTP(t, reg, "GET", "/capabilities", ``, 200, `{
  "available": {
    "capabilities": {
      "mutable": true
    },
    "capabilitiesoffered": {
      "mutable": false
    },
    "entities": {
      "mutable": true
    },
    "export": {
      "mutable": false
    },
    "model": {
      "mutable": false
    },
    "modelsource": {
      "mutable": true
    }
  },
  "compatibilities": {
    "avro*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "jsonschema*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "jsonstructure*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "numbers": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "protobuf*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "xmlschema*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ]
  },
  "flags": [
    "bare",
    "binary",
    "collections",
    "doc",
    "epoch",
    "filter",
    "ignore",
    "inline",
    "limit",
    "offset",
    "setdefaultversionid",
    "sort",
    "specversion"
  ],
  "formats": [
    "avro*",
    "jsonschema*",
    "jsonstructure*",
    "numbers",
    "protobuf*",
    "xmlschema*"
  ],
  "ignores": [
    "capabilities",
    "defaultversionid",
    "defaultversionsticky",
    "epoch",
    "id",
    "modelsource",
    "readonly"
  ],
  "maxversionslimit": 0,
  "pagination": true,
  "shortself": false,
  "specversions": [
    "`+SPECVERSION+`"
  ],
  "versionmodes": [
    "createdat",
    "manual",
    "modifiedat",
    "semver"
  ]
}
`)

	// Setting to minimal
	XHTTP(t, reg, "PUT", "/capabilities", `{"available":{"capabilities":{"mutable":true}}}`,
		200, `{
  "available": {
    "capabilities": {
      "mutable": true
    },
    "entities": {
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

	XHTTP(t, reg, "GET", "/capabilities", ``, 200, `{
  "available": {
    "capabilities": {
      "mutable": true
    },
    "entities": {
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

	// Test some bools
	XHTTP(t, reg, "PUT", "/capabilities", `{
    "available":{"capabilities":{"mutable":true}},
	"maxversionslimit": 0,
	"pagination": false,
	"shortself": false
}`, 200, `{
  "available": {
    "capabilities": {
      "mutable": true
    },
    "entities": {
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

	// We support it now!
	XHTTP(t, reg, "PUT", "/capabilities", `{
        "available":{"capabilities":{"mutable":true}},
        "pagination":true}`, 200,
		`{
  "available": {
    "capabilities": {
      "mutable": true
    },
    "entities": {
      "mutable": true
    }
  },
  "compatibilities": {},
  "flags": [
    "limit",
    "offset"
  ],
  "formats": [],
  "ignores": [],
  "maxversionslimit": 0,
  "pagination": true,
  "shortself": false,
  "specversions": [
    "1.0-rc4"
  ],
  "versionmodes": [
    "manual"
  ]
}
`)

	XHTTP(t, reg, "PUT", "/capabilities", `{"pagination":"false"}`, 400,
		`{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#capability_error",
  "title": "There was an error in the capabilities provided: error parsing data: path '.pagination': expected \"bool\", got \"string\".",
  "subject": "/capabilities",
  "args": {
    "error_detail": "error parsing data: path '.pagination': expected \"bool\", got \"string\""
  },
  "txid": "xxx",
  "source": ":common:capabilities:256"
}
`)

	/*
					XHTTP(t, reg, "PUT", "/capabilities", `{"shortself":true}`, 400,
						`{
				  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#capability_value",
				  "title": "Invalid value (true) specified for capability \"shortself\". Allowable values include: false.",
				  "subject": "/capabilities",
				  "args": {
				    "field": "shortself",
				    "list": "false",
				    "value": "true"
				  },
				  "txid": "xxx",
		  "source": ":common:capabilities:229"
				}
				`)
	*/

	// Setting some arrays to [] are an error because we can't do what they
	// asked - which is different from "null"/absent - which means "default"
	XHTTP(t, reg, "PUT", "/capabilities", `{ "specversions": [] }`,
		400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#capability_missing_value",
  "title": "The \"specversions\" capability needs to contain \"`+SPECVERSION+`\".",
  "subject": "/capabilities",
  "args": {
    "name": "specversions",
    "value": "`+SPECVERSION+`"
  },
  "txid": "xxx",
  "source": ":common:capabilities:236"
}
`)

	// Unknown key
	XHTTP(t, reg, "PUT", "/capabilities", `{ "foo": [] }`,
		400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#capability_unknown",
  "title": "Unknown capability specified: foo.",
  "subject": "/capabilities",
  "args": {
    "field": "foo"
  },
  "txid": "xxx",
  "source": ":common:capabilities:255"
}
`)
}

func TestCapabilityAttr(t *testing.T) {
	reg := NewRegistry("TestCapabilityAttr")
	defer PassDeleteReg(t, reg)

	// Verify epoch value
	XHTTP(t, reg, "GET", "/", ``, 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestCapabilityAttr",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 1,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:01Z"
}
`)

	// Try to clear it all - some can't be totally erased.
	// Notice epoch value changed
	XHTTP(t, reg, "PUT", "/?inline=capabilities", `{
      "capabilities": {
        "available":{
          "capabilities":{"mutable":true},
          "entities":{"mutable":true}
        },
        "flags": ["inline"]
      }
    }`, 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestCapabilityAttr",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 2,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z",

  "capabilities": {
    "available": {
      "capabilities": {
        "mutable": true
      },
      "entities": {
        "mutable": true
      }
    },
    "compatibilities": {},
    "flags": [
      "inline"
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
}
`)

	// Setting to nulls
	// notice ?inline is still disabled!
	XHTTP(t, reg, "PUT", "/?inline=capabilities", `{ "capabilities": {
  "available": {"capabilities":{"mutable":true},"entities":{"mutable":true}},
  "flags": null,
  "ignores": null,
  "pagination": null,
  "shortself": null,
  "specversions": null,
  "versionmodes": null
}}`, 200,
		`{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestCapabilityAttr",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 3,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z"
}
`)

	XHTTP(t, reg, "GET", "/capabilities", ``, 200, `{
  "available": {
    "capabilities": {
      "mutable": true
    },
    "entities": {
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

	// Testing setting everything to the default
	// inline will be enabled due to the update
	XHTTP(t, reg, "PUT", "/?inline=capabilities", `{ "capabilities": {
  "available": {
    "capabilities": { "mutable": true },
    "capabilitiesoffered": { "mutable": false },
    "entities": { "mutable": true },
    "export": { "mutable": false },
    "model": { "mutable": false },
    "modelsource": { "mutable": true }
  },
  "compatibilities": {
    "avro*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "jsonschema*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "jsonstructure*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "numbers": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "protobuf*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "xmlschema*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ]
  },
  "flags": [
    "bare", "binary", "collections", "doc", "epoch", "filter", "inline",
    "ignore", "setdefaultversionid", "sort", "specversion", "limit", "offset"
  ],
  "formats": [
    "avro*",
    "jsonschema*",
    "jsonstructure*",
    "numbers",
    "protobuf*",
    "xmlschema*"
  ],
  "ignores": [
    "capabilities", "defaultversionid", "defaultversionsticky", "epoch",
    "id", "modelsource", "readonly"
  ],
  "maxversionslimit": 0,
  "pagination": true,
  "shortself": false,
  "specversions": [ "`+SPECVERSION+`" ],
  "versionmodes": [ "createdat", "manual", "modifiedat", "semver" ]
}}`, 200,
		`{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestCapabilityAttr",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 4,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z",

  "capabilities": {
    "available": {
      "capabilities": {
        "mutable": true
      },
      "capabilitiesoffered": {
        "mutable": false
      },
      "entities": {
        "mutable": true
      },
      "export": {
        "mutable": false
      },
      "model": {
        "mutable": false
      },
      "modelsource": {
        "mutable": true
      }
    },
    "compatibilities": {
      "avro*": [
        "backward",
        "backward_transitive",
        "forward",
        "forward_transitive",
        "full",
        "full_transitive"
      ],
      "jsonschema*": [
        "backward",
        "backward_transitive",
        "forward",
        "forward_transitive",
        "full",
        "full_transitive"
      ],
      "jsonstructure*": [
        "backward",
        "backward_transitive",
        "forward",
        "forward_transitive",
        "full",
        "full_transitive"
      ],
      "numbers": [
        "backward",
        "backward_transitive",
        "forward",
        "forward_transitive",
        "full",
        "full_transitive"
      ],
      "protobuf*": [
        "backward",
        "backward_transitive",
        "forward",
        "forward_transitive",
        "full",
        "full_transitive"
      ],
      "xmlschema*": [
        "backward",
        "backward_transitive",
        "forward",
        "forward_transitive",
        "full",
        "full_transitive"
      ]
    },
    "flags": [
      "bare",
      "binary",
      "collections",
      "doc",
      "epoch",
      "filter",
      "ignore",
      "inline",
      "limit",
      "offset",
      "setdefaultversionid",
      "sort",
      "specversion"
    ],
    "formats": [
      "avro*",
      "jsonschema*",
      "jsonstructure*",
      "numbers",
      "protobuf*",
      "xmlschema*"
    ],
    "ignores": [
      "capabilities",
      "defaultversionid",
      "defaultversionsticky",
      "epoch",
      "id",
      "modelsource",
      "readonly"
    ],
    "maxversionslimit": 0,
    "pagination": true,
    "shortself": false,
    "specversions": [
      "`+SPECVERSION+`"
    ],
    "versionmodes": [
      "createdat",
      "manual",
      "modifiedat",
      "semver"
    ]
  }
}
`)

	XHTTP(t, reg, "GET", "/capabilities", ``, 200, `{
  "available": {
    "capabilities": {
      "mutable": true
    },
    "capabilitiesoffered": {
      "mutable": false
    },
    "entities": {
      "mutable": true
    },
    "export": {
      "mutable": false
    },
    "model": {
      "mutable": false
    },
    "modelsource": {
      "mutable": true
    }
  },
  "compatibilities": {
    "avro*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "jsonschema*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "jsonstructure*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "numbers": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "protobuf*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "xmlschema*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ]
  },
  "flags": [
    "bare",
    "binary",
    "collections",
    "doc",
    "epoch",
    "filter",
    "ignore",
    "inline",
    "limit",
    "offset",
    "setdefaultversionid",
    "sort",
    "specversion"
  ],
  "formats": [
    "avro*",
    "jsonschema*",
    "jsonstructure*",
    "numbers",
    "protobuf*",
    "xmlschema*"
  ],
  "ignores": [
    "capabilities",
    "defaultversionid",
    "defaultversionsticky",
    "epoch",
    "id",
    "modelsource",
    "readonly"
  ],
  "maxversionslimit": 0,
  "pagination": true,
  "shortself": false,
  "specversions": [
    "`+SPECVERSION+`"
  ],
  "versionmodes": [
    "createdat",
    "manual",
    "modifiedat",
    "semver"
  ]
}
`)

	// Setting to minimal
	// inline not enabled
	XHTTP(t, reg, "PUT", "/?inline=capabilities", `{
  "capabilities": {
    "available":{"capabilities":{"mutable":true},"entities":{"mutable":true}},
    "compatibilities": {},
    "flags": [],
    "formats": [],
    "ignores": [],
    "maxversionslimit": 0,
    "pagination": false,
    "shortself": false,
    "specversions": ["`+SPECVERSION+`"],
    "versionmodes": [ "manual" ]
  }
}`, 200,
		`{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestCapabilityAttr",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 5,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z"
}
`)

	XHTTP(t, reg, "GET", "/capabilities", ``, 200, `{
  "available": {
    "capabilities": {
      "mutable": true
    },
    "entities": {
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

	// Setting some arrays to [] are an error because we can't do what they
	// asked - which is different from "null"/absent - which means "default"
	XHTTP(t, reg, "PUT", "/?inline=capabilities", `{ "capabilities":
	    {"specversions": [] }}`,
		400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#capability_missing_value",
  "title": "The \"specversions\" capability needs to contain \"`+SPECVERSION+`\".",
  "subject": "/capabilities",
  "args": {
    "name": "specversions",
    "value": "`+SPECVERSION+`"
  },
  "txid": "xxx",
  "source": ":common:capabilities:236"
}
`)

	// Unknown key
	XHTTP(t, reg, "PUT", "/?inline=capabilities", `{ "capabilities":
	    {"foo": [] }}`,
		400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#capability_unknown",
  "title": "Unknown capability specified: foo.",
  "subject": "/capabilities",
  "args": {
    "field": "foo"
  },
  "txid": "xxx",
  "source": ":common:capabilities:255"
}
`)

}

// "bare", "binary", "collections", "doc", "epoch", "filter", "inline",
// "ignore", "setdefaultversionid", "sort", "specversion"})

func TestCapabilityFlagsOff(t *testing.T) {
	reg := NewRegistry("TestCapabilityFlags")
	defer PassDeleteReg(t, reg)

	XHTTP(t, reg, "PUT", "/modelsource", MODEL_DIRS_NODOC, 200, MODEL_DIRS_NODOC+"\n")

	XHTTP(t, reg, "PUT", "/capabilities", `{
      "available":{
        "capabilities":{"mutable":true},
        "entities":{"mutable":true},
        "model":{"mutable":false}}}`, 200, `{
  "available": {
    "capabilities": {
      "mutable": true
    },
    "entities": {
      "mutable": true
    },
    "model": {
      "mutable": false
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

	// Create a test file
	XHTTP(t, reg, "PUT", "/dirs/d1/files/f1", `{}`, 201, `{
  "fileid": "f1",
  "versionid": "1",
  "self": "http://localhost:8181/dirs/d1/files/f1",
  "xid": "/dirs/d1/files/f1",
  "epoch": 1,
  "isdefault": true,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
  "ancestorid": "1",

  "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
  "versionscount": 1
}
`)

	// Test ?doc
	XHTTP(t, reg, "GET", "/dirs/d1/files?doc", `{}`, 200, `{
  "f1": {
    "fileid": "f1",
    "versionid": "1",
    "self": "http://localhost:8181/dirs/d1/files/f1",
    "xid": "/dirs/d1/files/f1",
    "epoch": 1,
    "isdefault": true,
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
    "ancestorid": "1",

    "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",

    "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
    "versionscount": 1
  }
}
`)

	// Test ?filter & ?inline - notice value isn't even analyzed
	XHTTP(t, reg, "GET", "/dirs/d1/files?filter=foo&inline=bar", `{}`, 200, `{
  "f1": {
    "fileid": "f1",
    "versionid": "1",
    "self": "http://localhost:8181/dirs/d1/files/f1",
    "xid": "/dirs/d1/files/f1",
    "epoch": 1,
    "isdefault": true,
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
    "ancestorid": "1",

    "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",

    "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
    "versionscount": 1
  }
}
`)

	// Bad epoch should be ignored
	XHTTP(t, reg, "DELETE", "/dirs/d1/files/f1?epoch=99", `{}`, 204, ``)

	// Test ?setdefaultversionid
	XHTTP(t, reg, "PUT", "/dirs/d1/files/f1?setdefaultversionid=x", `{
}`, 201, `{
  "fileid": "f1",
  "versionid": "1",
  "self": "http://localhost:8181/dirs/d1/files/f1",
  "xid": "/dirs/d1/files/f1",
  "epoch": 1,
  "isdefault": true,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
  "ancestorid": "1",

  "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
  "versionscount": 1
}
`)

	// Test ?specversion
	XHTTP(t, reg, "GET", "/model?specversion=foo", ``, 200, `*`)

	// TODO ignore
}

func TestCapabilityOffered(t *testing.T) {
	reg := NewRegistry("TestCapabilityOffered")
	defer PassDeleteReg(t, reg)

	XHTTP(t, reg, "GET", "/capabilitiesoffered", ``, 200, `{
  "available": {
    "type": "object",
    "attributes": {
      ".xregistry": {
        "type": "object",
        "attributes": {
          "mutable": {
            "type": "boolean",
            "enum": [
              false
            ]
          }
        }
      },
      "capabilities": {
        "type": "object",
        "attributes": {
          "mutable": {
            "type": "boolean"
          }
        }
      },
      "capabilitiesoffered": {
        "type": "object",
        "attributes": {
          "mutable": {
            "type": "boolean"
          }
        }
      },
      "entities": {
        "type": "object",
        "attributes": {
          "mutable": {
            "type": "boolean"
          }
        }
      },
      "export": {
        "type": "object",
        "attributes": {
          "mutable": {
            "type": "boolean",
            "enum": [
              false
            ]
          }
        }
      },
      "model": {
        "type": "object",
        "attributes": {
          "mutable": {
            "type": "boolean",
            "enum": [
              false
            ]
          }
        }
      },
      "modelsource": {
        "type": "object",
        "attributes": {
          "mutable": {
            "type": "boolean"
          }
        }
      }
    }
  },
  "compatibilities": {
    "type": "object",
    "attributes": {
      "avro*": {
        "type": "array",
        "enum": [
          "backward",
          "backward_transitive",
          "forward",
          "forward_transitive",
          "full",
          "full_transitive"
        ],
        "item": {
          "type": "string"
        }
      },
      "jsonschema*": {
        "type": "array",
        "enum": [
          "backward",
          "backward_transitive",
          "forward",
          "forward_transitive",
          "full",
          "full_transitive"
        ],
        "item": {
          "type": "string"
        }
      },
      "jsonstructure*": {
        "type": "array",
        "enum": [
          "backward",
          "backward_transitive",
          "forward",
          "forward_transitive",
          "full",
          "full_transitive"
        ],
        "item": {
          "type": "string"
        }
      },
      "numbers": {
        "type": "array",
        "enum": [
          "backward",
          "backward_transitive",
          "forward",
          "forward_transitive",
          "full",
          "full_transitive"
        ],
        "item": {
          "type": "string"
        }
      },
      "protobuf*": {
        "type": "array",
        "enum": [
          "backward",
          "backward_transitive",
          "forward",
          "forward_transitive",
          "full",
          "full_transitive"
        ],
        "item": {
          "type": "string"
        }
      },
      "xmlschema*": {
        "type": "array",
        "enum": [
          "backward",
          "backward_transitive",
          "forward",
          "forward_transitive",
          "full",
          "full_transitive"
        ],
        "item": {
          "type": "string"
        }
      }
    }
  },
  "flags": {
    "type": "array",
    "enum": [
      "bare",
      "binary",
      "collections",
      "doc",
      "epoch",
      "filter",
      "ignore",
      "inline",
      "limit",
      "offset",
      "setdefaultversionid",
      "sort",
      "specversion"
    ],
    "item": {
      "type": "string"
    }
  },
  "formats": {
    "type": "array",
    "enum": [
      "avro*",
      "jsonschema*",
      "jsonstructure*",
      "numbers",
      "protobuf*",
      "xmlschema*"
    ],
    "item": {
      "type": "string"
    }
  },
  "ignores": {
    "type": "array",
    "enum": [
      "capabilities",
      "defaultversionid",
      "defaultversionsticky",
      "epoch",
      "id",
      "modelsource",
      "readonly"
    ],
    "item": {
      "type": "string"
    }
  },
  "maxversionslimit": {
    "type": "uinteger",
    "min": 0
  },
  "pagination": {
    "type": "boolean"
  },
  "shortself": {
    "type": "boolean"
  },
  "specversions": {
    "type": "array",
    "enum": [
      "`+SPECVERSION+`"
    ],
    "item": {
      "type": "string"
    }
  },
  "versionmodes": {
    "type": "array",
    "enum": [
      "createdat",
      "manual",
      "modifiedat",
      "semver"
    ],
    "item": {
      "type": "string"
    }
  }
}
`)
}

func TestCapabilityAvailable(t *testing.T) {
	reg := NewRegistry("TestCapabilityAPIs")
	defer PassDeleteReg(t, reg)

	// Try to clear it all
	XHTTP(t, reg, "PUT", "/capabilities", `{
      "available":{
        "entities":{
          "mutable":false
        }
      }
    }`, 200,
		`{
  "available": {
    "entities": {
      "mutable": false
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

	XHTTP(t, reg, "GET", "/capabilities", ``, 400,
		`{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#not_available",
  "title": "The requested data (/capabilities) is not available.",
  "subject": "/capabilities",
  "txid": "xxx",
  "source": "b1fcff68b7f8:registry:httpStuff:655"
}
`)
	XHTTP(t, reg, "GET", "/capabilitiesoffered", ``, 400,
		`{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#not_available",
  "title": "The requested data (/capabilitiesoffered) is not available.",
  "subject": "/capabilitiesoffered",
  "txid": "xxx",
  "source": "b1fcff68b7f8:registry:httpStuff:662"
}
`)
	XHTTP(t, reg, "GET", "/export", ``, 400,
		`{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#not_available",
  "title": "The requested data (/export) is not available.",
  "subject": "/export",
  "txid": "xxx",
  "source": "b1fcff68b7f8:registry:httpStuff:669"
}
`)
	XHTTP(t, reg, "GET", "/model", ``, 400,
		`{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#not_available",
  "title": "The requested data (/model) is not available.",
  "subject": "/model",
  "txid": "xxx",
  "source": "b1fcff68b7f8:registry:httpStuff:676"
}
`)
	XHTTP(t, reg, "GET", "/modelsource", ``, 400,
		`{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#not_available",
  "title": "The requested data (/modelsource) is not available.",
  "subject": "/modelsource",
  "txid": "xxx",
  "source": "b1fcff68b7f8:registry:httpStuff:683"
}
`)

	// Now test mutability
	XHTTP(t, reg, "PUT", "/capabilities", `{}`, 400,
		`{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#not_available",
  "title": "The requested data (/capabilities) is not available.",
  "subject": "/capabilities",
  "txid": "xxx",
  "source": "b1fcff68b7f8:registry:httpStuff:910"
}
`)

	XHTTP(t, reg, "PUT", "/", `{}`, 400,
		`{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#not_available",
  "title": "The requested data (/) is not available.",
  "detail": "Registry data is read-only.",
  "subject": "/",
  "txid": "xxx",
  "source": "b1fcff68b7f8:registry:httpStuff:930"
}
`)

	XHTTP(t, reg, "PUT", "/modelsource", ``, 400,
		`{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#not_available",
  "title": "The requested data (/modelsource) is not available.",
  "subject": "/modelsource",
  "txid": "xxx",
  "source": "b1fcff68b7f8:registry:httpStuff:924"
}
`)

	reg.Capabilities.SetAvailable("capabilities", true)
	reg.Capabilities.SetAvailable("entities", true)
	XNoErr(t, reg.SaveCapabilities())
	XNoErr(t, reg.Refresh(FOR_WRITE))

	// Open /capabilities back up
	XHTTP(t, reg, "PUT", "/capabilities",
		`{"available":{
            "capabilities":{"mutable":true},
            "entities":{"mutable":true}
          }}`, 200, `*`)

	XHTTP(t, reg, "PUT", "/?inline=capabilities",
		`{"capabilities":{
            "available":{
              "capabilities":{"mutable":true},
              "entities":{"mutable":true}
            }}}`,
		200, `*`)

	XHTTP(t, reg, "PUT", "/capabilities",
		`{"available":{
            "capabilities":{"mutable":true},
            "export":{"mutable":false}
          }}`,
		200, `{
  "available": {
    "capabilities": {
      "mutable": true
    },
    "entities": {
      "mutable": true
    },
    "export": {
      "mutable": false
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

	// XHTTP(t, reg, "GET", "/capabilities", ``, 200, "*")
	XHTTP(t, reg, "GET", "/export", ``, 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestCapabilityAPIs",
  "self": "#",
  "xid": "/",
  "epoch": 4,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z",

  "capabilities": {
    "available": {
      "capabilities": {
        "mutable": true
      },
      "entities": {
        "mutable": true
      },
      "export": {
        "mutable": false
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
}
`)

	XHTTP(t, reg, "GET", "/model", ``, 400,
		`{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#not_available",
  "title": "The requested data (/model) is not available.",
  "subject": "/model",
  "txid": "xxx",
  "source": "b1fcff68b7f8:registry:httpStuff:676"
}
`)
	XHTTP(t, reg, "GET", "/modelsource", ``, 400,
		`{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#not_available",
  "title": "The requested data (/modelsource) is not available.",
  "subject": "/modelsource",
  "txid": "xxx",
  "source": "b1fcff68b7f8:registry:httpStuff:683"
}
`)

	// Some errors
	XHTTP(t, reg, "PUT", "/capabilities", `{"available":{"foo":{}}}`, 400,
		`{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#capability_error",
  "title": "There was an error in the capabilities provided: Unknown \"available\" value: foo.",
  "subject": "/capabilities",
  "args": {
    "error_detail": "Unknown \"available\" value: foo"
  },
  "txid": "xxx",
  "source": "b1fcff68b7f8:common:capabilities:319"
}
`)
	XHTTP(t, reg, "PUT", "/capabilities", `{"available":{"/foo":{}}}`, 400,
		`{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#capability_error",
  "title": "There was an error in the capabilities provided: Unknown \"available\" value: /foo.",
  "subject": "/capabilities",
  "args": {
    "error_detail": "Unknown \"available\" value: /foo"
  },
  "txid": "xxx",
  "source": "b1fcff68b7f8:common:capabilities:319"
}
`)
	XHTTP(t, reg, "PUT", "/capabilities", `{
      "available":{
        "capabilities":{"mutable":true},
        "export":{"mutable":true}
      }
    }`, 400,
		`{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#capability_error",
  "title": "There was an error in the capabilities provided: \"available\" value \"export\" is not allowed to be mutable.",
  "subject": "/capabilities",
  "args": {
    "error_detail": "\"available\" value \"export\" is not allowed to be mutable"
  },
  "txid": "xxx",
  "source": "b1fcff68b7f8:common:capabilities:324"
}
`)

	// Test entity operations when entities.mutable = false
	// First, add a model and create some test entities while entities is still mutable
	XNoErr(t, reg.Refresh(FOR_WRITE))
	reg.Capabilities.SetAvailable("capabilities", true)
	reg.Capabilities.SetAvailable("entities", true)
	XNoErr(t, reg.SaveCapabilities())
	XNoErr(t, reg.Refresh(FOR_WRITE))

	gm, _ := reg.Model.AddGroupModel("dirs", "dir")
	gm.AddResourceModel("files", "file", 0, true, false)
	XNoErr(t, reg.SaveAllAndCommit())

	XHTTP(t, reg, "PUT", "/dirs/d1", `{}`, 201, `*`)
	XHTTP(t, reg, "PUT", "/dirs/d1/files/f1", `{}`, 201, `*`)

	// Now set entities.mutable = false
	XHTTP(t, reg, "PUT", "/capabilities", `{
      "available":{
        "capabilities":{"mutable":true},
        "entities":{"mutable":false}
      }
    }`, 200, `{
  "available": {
    "capabilities": {
      "mutable": true
    },
    "entities": {
      "mutable": false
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

	// Test POST operations to entity endpoints - should all fail
	XHTTP(t, reg, "POST", "/", `{"dirs":{"d2":{}}}`, 400,
		`{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#not_available",
  "title": "The requested data (/) is not available.",
  "detail": "Registry data is read-only.",
  "subject": "/",
  "txid": "xxx",
  "source": "b1fcff68b7f8:registry:httpStuff:936"
}
`)

	XHTTP(t, reg, "POST", "/dirs", `{"d2":{}}`, 400,
		`{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#not_available",
  "title": "The requested data (/dirs) is not available.",
  "detail": "Registry data is read-only.",
  "subject": "/dirs",
  "txid": "xxx",
  "source": "b1fcff68b7f8:registry:httpStuff:936"
}
`)

	XHTTP(t, reg, "POST", "/dirs/d1/files", `{"f2":{}}`, 400,
		`{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#not_available",
  "title": "The requested data (/dirs/d1/files) is not available.",
  "detail": "Registry data is read-only.",
  "subject": "/dirs/d1/files",
  "txid": "xxx",
  "source": "b1fcff68b7f8:registry:httpStuff:936"
}
`)

	XHTTP(t, reg, "POST", "/dirs/d1/files/f1", `{}`, 400,
		`{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#not_available",
  "title": "The requested data (/dirs/d1/files/f1) is not available.",
  "detail": "Registry data is read-only.",
  "subject": "/dirs/d1/files/f1",
  "txid": "xxx",
  "source": "b1fcff68b7f8:registry:httpStuff:936"
}
`)

	XHTTP(t, reg, "POST", "/dirs/d1/files/f1/versions", `{"v2":{}}`, 400,
		`{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#not_available",
  "title": "The requested data (/dirs/d1/files/f1/versions) is not available.",
  "detail": "Registry data is read-only.",
  "subject": "/dirs/d1/files/f1/versions",
  "txid": "xxx",
  "source": "b1fcff68b7f8:registry:httpStuff:936"
}
`)

	// Test PUT operations to entity endpoints - should all fail
	XHTTP(t, reg, "PUT", "/dirs/d1", `{"description":"test"}`, 400,
		`{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#not_available",
  "title": "The requested data (/dirs/d1) is not available.",
  "detail": "Registry data is read-only.",
  "subject": "/dirs/d1",
  "txid": "xxx",
  "source": "b1fcff68b7f8:registry:httpStuff:936"
}
`)

	XHTTP(t, reg, "PUT", "/dirs/d2", `{}`, 400,
		`{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#not_available",
  "title": "The requested data (/dirs/d2) is not available.",
  "detail": "Registry data is read-only.",
  "subject": "/dirs/d2",
  "txid": "xxx",
  "source": "b1fcff68b7f8:registry:httpStuff:936"
}
`)

	XHTTP(t, reg, "PUT", "/dirs/d1/files/f1", `{"description":"test"}`, 400,
		`{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#not_available",
  "title": "The requested data (/dirs/d1/files/f1) is not available.",
  "detail": "Registry data is read-only.",
  "subject": "/dirs/d1/files/f1",
  "txid": "xxx",
  "source": "b1fcff68b7f8:registry:httpStuff:936"
}
`)

	XHTTP(t, reg, "PUT", "/dirs/d1/files/f2", `{}`, 400,
		`{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#not_available",
  "title": "The requested data (/dirs/d1/files/f2) is not available.",
  "detail": "Registry data is read-only.",
  "subject": "/dirs/d1/files/f2",
  "txid": "xxx",
  "source": "b1fcff68b7f8:registry:httpStuff:936"
}
`)

	XHTTP(t, reg, "PUT", "/dirs/d1/files/f1/versions/1", `{"description":"test"}`, 400,
		`{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#not_available",
  "title": "The requested data (/dirs/d1/files/f1/versions/1) is not available.",
  "detail": "Registry data is read-only.",
  "subject": "/dirs/d1/files/f1/versions/1",
  "txid": "xxx",
  "source": "b1fcff68b7f8:registry:httpStuff:936"
}
`)

	// Test PUT to root registry with entities - should fail
	XHTTP(t, reg, "PUT", "/", `{"description":"test"}`, 400,
		`{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#not_available",
  "title": "The requested data (/) is not available.",
  "detail": "Registry data is read-only.",
  "subject": "/",
  "txid": "xxx",
  "source": "b1fcff68b7f8:registry:httpStuff:936"
}
`)

	// Test PATCH operations to entity endpoints - should all fail
	XHTTP(t, reg, "PATCH", "/dirs/d1", `{"description":"test"}`, 400,
		`{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#not_available",
  "title": "The requested data (/dirs/d1) is not available.",
  "detail": "Registry data is read-only.",
  "subject": "/dirs/d1",
  "txid": "xxx",
  "source": "b1fcff68b7f8:registry:httpStuff:936"
}
`)

	XHTTP(t, reg, "PATCH", "/dirs/d1/files/f1", `{"description":"test"}`, 400,
		`{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#not_available",
  "title": "The requested data (/dirs/d1/files/f1) is not available.",
  "detail": "Registry data is read-only.",
  "subject": "/dirs/d1/files/f1",
  "txid": "xxx",
  "source": "b1fcff68b7f8:registry:httpStuff:936"
}
`)

	XHTTP(t, reg, "PATCH", "/dirs/d1/files/f1/versions/1", `{"description":"test"}`, 400,
		`{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#not_available",
  "title": "The requested data (/dirs/d1/files/f1/versions/1) is not available.",
  "detail": "Registry data is read-only.",
  "subject": "/dirs/d1/files/f1/versions/1",
  "txid": "xxx",
  "source": "b1fcff68b7f8:registry:httpStuff:936"
}
`)

	// Test PATCH to root registry (without inline) - should fail
	XHTTP(t, reg, "PATCH", "/", `{"description":"test"}`, 400,
		`{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#not_available",
  "title": "The requested data (/) is not available.",
  "detail": "Registry data is read-only.",
  "subject": "/",
  "txid": "xxx",
  "source": "b1fcff68b7f8:registry:httpStuff:936"
}
`)

	// Verify GET operations still work when entities.mutable = false
	XHTTP(t, reg, "GET", "/dirs", ``, 200, `*`)
	XHTTP(t, reg, "GET", "/dirs/d1", ``, 200, `*`)
	XHTTP(t, reg, "GET", "/dirs/d1/files", ``, 200, `*`)
	XHTTP(t, reg, "GET", "/dirs/d1/files/f1", ``, 200, `*`)
	XHTTP(t, reg, "GET", "/dirs/d1/files/f1/versions/1", ``, 200, `*`)
	XHTTP(t, reg, "GET", "/", ``, 200, `*`)

	// Test DELETE operations - should also fail when entities.mutable = false
	XHTTP(t, reg, "DELETE", "/dirs/d1/files/f1/versions/1", ``, 400,
		`{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#not_available",
  "title": "The requested data (/dirs/d1/files/f1/versions/1) is not available.",
  "subject": "/dirs/d1/files/f1/versions/1",
  "txid": "xxx",
  "source": "b1fcff68b7f8:registry:httpStuff:936"
}
`)

	XHTTP(t, reg, "DELETE", "/dirs/d1/files/f1", ``, 400,
		`{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#not_available",
  "title": "The requested data (/dirs/d1/files/f1) is not available.",
  "subject": "/dirs/d1/files/f1",
  "txid": "xxx",
  "source": "b1fcff68b7f8:registry:httpStuff:936"
}
`)

	XHTTP(t, reg, "DELETE", "/dirs/d1", ``, 400,
		`{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#not_available",
  "title": "The requested data (/dirs/d1) is not available.",
  "subject": "/dirs/d1",
  "txid": "xxx",
  "source": "b1fcff68b7f8:registry:httpStuff:936"
}
`)

	// Reset to default with entities mutable again
	XNoErr(t, reg.Refresh(FOR_WRITE))
	reg.Capabilities.SetAvailable("capabilities", true)
	reg.Capabilities.SetAvailable("entities", true)
	XNoErr(t, reg.SaveCapabilities())
	XNoErr(t, reg.Refresh(FOR_WRITE))

	// Reset to default

	// despite "flags" being empty prior to this command, since capabilities
	// are being reset to their default values, "flags" should immediately
	// allow "inline" to be enabled for processing of the response
	XHTTP(t, reg, "PATCH", "/?inline=capabilities", `{"capabilities":null}`,
		200, `*`)
}

func TestCapabilityPatch(t *testing.T) {
	reg := NewRegistry("TestCapabilityPatch")
	defer PassDeleteReg(t, reg)

	// Try to clear it all
	XHTTP(t, reg, "PATCH", "/capabilities", `{
      "flags": ["inline"]
    }`, 200, `{
  "available": {
    ".xregistry": {
      "mutable": false
    },
    "capabilities": {
      "mutable": true
    },
    "capabilitiesoffered": {
      "mutable": false
    },
    "entities": {
      "mutable": true
    },
    "export": {
      "mutable": false
    },
    "model": {
      "mutable": false
    },
    "modelsource": {
      "mutable": true
    }
  },
  "compatibilities": {
    "avro*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "jsonschema*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "jsonstructure*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "numbers": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "protobuf*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "xmlschema*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ]
  },
  "flags": [
    "inline",
    "limit",
    "offset"
  ],
  "formats": [
    "avro*",
    "jsonschema*",
    "jsonstructure*",
    "numbers",
    "protobuf*",
    "xmlschema*"
  ],
  "ignores": [
    "capabilities",
    "defaultversionid",
    "defaultversionsticky",
    "epoch",
    "id",
    "modelsource",
    "readonly"
  ],
  "maxversionslimit": 0,
  "pagination": true,
  "shortself": false,
  "specversions": [
    "`+SPECVERSION+`"
  ],
  "versionmodes": [
    "createdat",
    "manual",
    "modifiedat",
    "semver"
  ]
}
`)

	XHTTP(t, reg, "PATCH", "/", `{
  "description": "test"
}`, 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestCapabilityPatch",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 3,
  "description": "test",
  "createdat": "2026-05-16T20:31:36.518315881Z",
  "modifiedat": "2026-05-16T20:31:36.540563891Z"
}
`)

	XHTTP(t, reg, "PATCH", "/?inline=capabilities", `{
  "capabilities": {
    "flags": [ "inline", "filter" ]
}
}`, 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestCapabilityPatch",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 4,
  "description": "test",
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z",

  "capabilities": {
    "available": {
      ".xregistry": {
        "mutable": false
      },
      "capabilities": {
        "mutable": true
      },
      "capabilitiesoffered": {
        "mutable": false
      },
      "entities": {
        "mutable": true
      },
      "export": {
        "mutable": false
      },
      "model": {
        "mutable": false
      },
      "modelsource": {
        "mutable": true
      }
    },
    "compatibilities": {
      "avro*": [
        "backward",
        "backward_transitive",
        "forward",
        "forward_transitive",
        "full",
        "full_transitive"
      ],
      "jsonschema*": [
        "backward",
        "backward_transitive",
        "forward",
        "forward_transitive",
        "full",
        "full_transitive"
      ],
      "jsonstructure*": [
        "backward",
        "backward_transitive",
        "forward",
        "forward_transitive",
        "full",
        "full_transitive"
      ],
      "numbers": [
        "backward",
        "backward_transitive",
        "forward",
        "forward_transitive",
        "full",
        "full_transitive"
      ],
      "protobuf*": [
        "backward",
        "backward_transitive",
        "forward",
        "forward_transitive",
        "full",
        "full_transitive"
      ],
      "xmlschema*": [
        "backward",
        "backward_transitive",
        "forward",
        "forward_transitive",
        "full",
        "full_transitive"
      ]
    },
    "flags": [
      "filter",
      "inline",
      "limit",
      "offset"
    ],
    "formats": [
      "avro*",
      "jsonschema*",
      "jsonstructure*",
      "numbers",
      "protobuf*",
      "xmlschema*"
    ],
    "ignores": [
      "capabilities",
      "defaultversionid",
      "defaultversionsticky",
      "epoch",
      "id",
      "modelsource",
      "readonly"
    ],
    "maxversionslimit": 0,
    "pagination": true,
    "shortself": false,
    "specversions": [
      "`+SPECVERSION+`"
    ],
    "versionmodes": [
      "createdat",
      "manual",
      "modifiedat",
      "semver"
    ]
  }
}
`)

}

func TestCapabilityPost(t *testing.T) {
	reg := NewRegistry("TestCapabilityPost")
	defer PassDeleteReg(t, reg)

	// Try to clear it all
	XHTTP(t, reg, "POST", "/capabilities", `{}`, 405,
		`{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#action_not_supported",
  "title": "The specified action (POST) is not supported for: /capabilities.",
  "subject": "/capabilities",
  "args": {
    "action": "POST"
  },
  "txid": "xxx",
  "source": ":registry:httpStuff:2540"
}
`)
	XHTTP(t, reg, "POST", "/", `{
  "capabilities": {}
}`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#groups_only",
  "title": "Attribute \"capabilities\" is invalid. Only Group types are allowed to be specified on this request: /.",
  "subject": "/",
  "args": {
    "name": "capabilities"
  },
  "txid": "xxx",
  "source": ":registry:httpStuff:1927"
}
`)

}

// TestCapabilityPatchRootSemantics verifies that PATCH / with capabilities
// only updates specified top-level capabilities and preserves others
func TestCapabilityPatchRootSemantics(t *testing.T) {
	reg := NewRegistry("TestCapabilityPatchRootSemantics")
	defer PassDeleteReg(t, reg)

	// Step 1: Verify initial state has full capabilities
	XHTTP(t, reg, "GET", "/capabilities", ``, 200, `{
  "available": {
    ".xregistry": {
      "mutable": false
    },
    "capabilities": {
      "mutable": true
    },
    "capabilitiesoffered": {
      "mutable": false
    },
    "entities": {
      "mutable": true
    },
    "export": {
      "mutable": false
    },
    "model": {
      "mutable": false
    },
    "modelsource": {
      "mutable": true
    }
  },
  "compatibilities": {
    "avro*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "jsonschema*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "jsonstructure*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "numbers": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "protobuf*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "xmlschema*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ]
  },
  "flags": [
    "bare",
    "binary",
    "collections",
    "doc",
    "epoch",
    "filter",
    "ignore",
    "inline",
    "limit",
    "offset",
    "setdefaultversionid",
    "sort",
    "specversion"
  ],
  "formats": [
    "avro*",
    "jsonschema*",
    "jsonstructure*",
    "numbers",
    "protobuf*",
    "xmlschema*"
  ],
  "ignores": [
    "capabilities",
    "defaultversionid",
    "defaultversionsticky",
    "epoch",
    "id",
    "modelsource",
    "readonly"
  ],
  "maxversionslimit": 0,
  "pagination": true,
  "shortself": false,
  "specversions": [
    "`+SPECVERSION+`"
  ],
  "versionmodes": [
    "createdat",
    "manual",
    "modifiedat",
    "semver"
  ]
}
`)

	// Step 2: PATCH / with only flags - should preserve all other capabilities
	XHTTP(t, reg, "PATCH", "/?inline=capabilities", `{
  "capabilities": {
    "flags": ["inline"]
  }
}`, 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestCapabilityPatchRootSemantics",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 2,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z",

  "capabilities": {
    "available": {
      ".xregistry": {
        "mutable": false
      },
      "capabilities": {
        "mutable": true
      },
      "capabilitiesoffered": {
        "mutable": false
      },
      "entities": {
        "mutable": true
      },
      "export": {
        "mutable": false
      },
      "model": {
        "mutable": false
      },
      "modelsource": {
        "mutable": true
      }
    },
    "compatibilities": {
      "avro*": [
        "backward",
        "backward_transitive",
        "forward",
        "forward_transitive",
        "full",
        "full_transitive"
      ],
      "jsonschema*": [
        "backward",
        "backward_transitive",
        "forward",
        "forward_transitive",
        "full",
        "full_transitive"
      ],
      "jsonstructure*": [
        "backward",
        "backward_transitive",
        "forward",
        "forward_transitive",
        "full",
        "full_transitive"
      ],
      "numbers": [
        "backward",
        "backward_transitive",
        "forward",
        "forward_transitive",
        "full",
        "full_transitive"
      ],
      "protobuf*": [
        "backward",
        "backward_transitive",
        "forward",
        "forward_transitive",
        "full",
        "full_transitive"
      ],
      "xmlschema*": [
        "backward",
        "backward_transitive",
        "forward",
        "forward_transitive",
        "full",
        "full_transitive"
      ]
    },
    "flags": [
      "inline",
      "limit",
      "offset"
    ],
    "formats": [
      "avro*",
      "jsonschema*",
      "jsonstructure*",
      "numbers",
      "protobuf*",
      "xmlschema*"
    ],
    "ignores": [
      "capabilities",
      "defaultversionid",
      "defaultversionsticky",
      "epoch",
      "id",
      "modelsource",
      "readonly"
    ],
    "maxversionslimit": 0,
    "pagination": true,
    "shortself": false,
    "specversions": [
      "`+SPECVERSION+`"
    ],
    "versionmodes": [
      "createdat",
      "manual",
      "modifiedat",
      "semver"
    ]
  }
}
`)

	// Step 3: PATCH / with multiple capabilities - should preserve others
	XHTTP(t, reg, "PATCH", "/", `{
  "capabilities": {
    "shortself": false
  }
}`, 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestCapabilityPatchRootSemantics",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 3,
  "createdat": "2026-05-26T19:44:40.224959792Z",
  "modifiedat": "2026-05-26T19:44:40.253314591Z"
}
`)

	// Verify flags is still ["inline"] and other capabilities preserved
	XHTTP(t, reg, "GET", "/capabilities", ``, 200, `{
  "available": {
    ".xregistry": {
      "mutable": false
    },
    "capabilities": {
      "mutable": true
    },
    "capabilitiesoffered": {
      "mutable": false
    },
    "entities": {
      "mutable": true
    },
    "export": {
      "mutable": false
    },
    "model": {
      "mutable": false
    },
    "modelsource": {
      "mutable": true
    }
  },
  "compatibilities": {
    "avro*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "jsonschema*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "jsonstructure*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "numbers": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "protobuf*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "xmlschema*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ]
  },
  "flags": [
    "inline",
    "limit",
    "offset"
  ],
  "formats": [
    "avro*",
    "jsonschema*",
    "jsonstructure*",
    "numbers",
    "protobuf*",
    "xmlschema*"
  ],
  "ignores": [
    "capabilities",
    "defaultversionid",
    "defaultversionsticky",
    "epoch",
    "id",
    "modelsource",
    "readonly"
  ],
  "maxversionslimit": 0,
  "pagination": true,
  "shortself": false,
  "specversions": [
    "`+SPECVERSION+`"
  ],
  "versionmodes": [
    "createdat",
    "manual",
    "modifiedat",
    "semver"
  ]
}
`)
}

// TestPutRootCapabilitiesSemantics verifies that PUT / with capabilities
// does complete replacement of all capabilities
func TestCapabilityPutRootSemantics(t *testing.T) {
	reg := NewRegistry("TestCapabilityPutRootSemantics")
	defer PassDeleteReg(t, reg)

	// Step 1: PUT / with minimal capabilities - should replace all
	XHTTP(t, reg, "PUT", "/?inline=capabilities", `{
  "registryid": "TestCapabilityPutRootSemantics",
  "capabilities": {
    "available": {
      "capabilities": {"mutable": true},
      "entities": {"mutable": true}
    },
    "flags": ["inline"],
    "specversions": ["`+SPECVERSION+`"]
  }
}`, 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestCapabilityPutRootSemantics",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 2,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z",

  "capabilities": {
    "available": {
      "capabilities": {
        "mutable": true
      },
      "entities": {
        "mutable": true
      }
    },
    "compatibilities": {},
    "flags": [
      "inline"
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
}
`)

	// Verify missing capabilities got defaults (empty arrays/maps, false for booleans)
	XHTTP(t, reg, "GET", "/capabilities", ``, 200, `{
  "available": {
    "capabilities": {
      "mutable": true
    },
    "entities": {
      "mutable": true
    }
  },
  "compatibilities": {},
  "flags": [
    "inline"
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
}

// TestCapabilityPatchRootVsPatch verifies that PATCH / and PATCH /capabilities
// have identical behavior for updating capabilities
func TestCapabilityPatchRootVsPatch(t *testing.T) {
	// Test with PATCH /capabilities
	reg1 := NewRegistry("TestCapabilityPatchRootVsPatch")
	defer PassDeleteReg(t, reg1)

	XHTTP(t, reg1, "PATCH", "/capabilities", `{
  "flags": ["inline"]
}`, 200, `{
  "available": {
    ".xregistry": {
      "mutable": false
    },
    "capabilities": {
      "mutable": true
    },
    "capabilitiesoffered": {
      "mutable": false
    },
    "entities": {
      "mutable": true
    },
    "export": {
      "mutable": false
    },
    "model": {
      "mutable": false
    },
    "modelsource": {
      "mutable": true
    }
  },
  "compatibilities": {
    "avro*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "jsonschema*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "jsonstructure*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "numbers": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "protobuf*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "xmlschema*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ]
  },
  "flags": [
    "inline",
    "limit",
    "offset"
  ],
  "formats": [
    "avro*",
    "jsonschema*",
    "jsonstructure*",
    "numbers",
    "protobuf*",
    "xmlschema*"
  ],
  "ignores": [
    "capabilities",
    "defaultversionid",
    "defaultversionsticky",
    "epoch",
    "id",
    "modelsource",
    "readonly"
  ],
  "maxversionslimit": 0,
  "pagination": true,
  "shortself": false,
  "specversions": [
    "`+SPECVERSION+`"
  ],
  "versionmodes": [
    "createdat",
    "manual",
    "modifiedat",
    "semver"
  ]
}
`)

	// Verify result has flags=["inline"], and all
	// other caps preserved
	XHTTP(t, reg1, "GET", "/capabilities", ``, 200, `{
  "available": {
    ".xregistry": {
      "mutable": false
    },
    "capabilities": {
      "mutable": true
    },
    "capabilitiesoffered": {
      "mutable": false
    },
    "entities": {
      "mutable": true
    },
    "export": {
      "mutable": false
    },
    "model": {
      "mutable": false
    },
    "modelsource": {
      "mutable": true
    }
  },
  "compatibilities": {
    "avro*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "jsonschema*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "jsonstructure*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "numbers": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "protobuf*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "xmlschema*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ]
  },
  "flags": [
    "inline",
    "limit",
    "offset"
  ],
  "formats": [
    "avro*",
    "jsonschema*",
    "jsonstructure*",
    "numbers",
    "protobuf*",
    "xmlschema*"
  ],
  "ignores": [
    "capabilities",
    "defaultversionid",
    "defaultversionsticky",
    "epoch",
    "id",
    "modelsource",
    "readonly"
  ],
  "maxversionslimit": 0,
  "pagination": true,
  "shortself": false,
  "specversions": [
    "`+SPECVERSION+`"
  ],
  "versionmodes": [
    "createdat",
    "manual",
    "modifiedat",
    "semver"
  ]
}
`)

	// Test with PATCH / with capabilities - should produce identical result
	reg2 := NewRegistry("TestCapabilityPatchRootVsPatch2")
	defer PassDeleteReg(t, reg2)

	XHTTP(t, reg2, "PATCH", "/", `{
  "capabilities": {
    "flags": ["inline"]
  }
}`, 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestCapabilityPatchRootVsPatch2",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 2,
  "createdat": "2026-05-26T19:45:48.473861802Z",
  "modifiedat": "2026-05-26T19:45:48.482776936Z"
}
`)

	// Verify result has flags=["inline"], and all
	// other caps preserved
	XHTTP(t, reg2, "GET", "/capabilities", ``, 200, `{
  "available": {
    ".xregistry": {
      "mutable": false
    },
    "capabilities": {
      "mutable": true
    },
    "capabilitiesoffered": {
      "mutable": false
    },
    "entities": {
      "mutable": true
    },
    "export": {
      "mutable": false
    },
    "model": {
      "mutable": false
    },
    "modelsource": {
      "mutable": true
    }
  },
  "compatibilities": {
    "avro*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "jsonschema*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "jsonstructure*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "numbers": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "protobuf*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "xmlschema*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ]
  },
  "flags": [
    "inline",
    "limit",
    "offset"
  ],
  "formats": [
    "avro*",
    "jsonschema*",
    "jsonstructure*",
    "numbers",
    "protobuf*",
    "xmlschema*"
  ],
  "ignores": [
    "capabilities",
    "defaultversionid",
    "defaultversionsticky",
    "epoch",
    "id",
    "modelsource",
    "readonly"
  ],
  "maxversionslimit": 0,
  "pagination": true,
  "shortself": false,
  "specversions": [
    "`+SPECVERSION+`"
  ],
  "versionmodes": [
    "createdat",
    "manual",
    "modifiedat",
    "semver"
  ]
}
`)
}

// TestCapabilityNullHandling verifies that null value correctly resets
// capabilities to defaults in both PATCH and PUT scenarios
func TestCapabilityNullHandling(t *testing.T) {
	// Test 1: PATCH / with null resets to defaults
	reg1 := NewRegistry("TestCapabilityNullHandling1")
	defer PassDeleteReg(t, reg1)

	// Step 1: Reduce capabilities
	XHTTP(t, reg1, "PUT", "/capabilities", `{
  "available": {
    "capabilities": {"mutable": true},
    "entities": {"mutable": true}
  },
  "flags": ["inline"],
  "specversions": ["`+SPECVERSION+`"]
}`, 200, `{
  "available": {
    "capabilities": {
      "mutable": true
    },
    "entities": {
      "mutable": true
    }
  },
  "compatibilities": {},
  "flags": [
    "inline"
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

	// Verify reduced state
	XHTTP(t, reg1, "GET", "/capabilities", ``, 200, `{
  "available": {
    "capabilities": {
      "mutable": true
    },
    "entities": {
      "mutable": true
    }
  },
  "compatibilities": {},
  "flags": [
    "inline"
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

	// Step 2: Reset with null using PATCH /
	XHTTP(t, reg1, "PATCH", "/?inline=capabilities", `{
  "capabilities": null
}`, 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestCapabilityNullHandling1",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 3,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z",

  "capabilities": {
    "available": {
      ".xregistry": {
        "mutable": false
      },
      "capabilities": {
        "mutable": true
      },
      "capabilitiesoffered": {
        "mutable": false
      },
      "entities": {
        "mutable": true
      },
      "export": {
        "mutable": false
      },
      "model": {
        "mutable": false
      },
      "modelsource": {
        "mutable": true
      }
    },
    "compatibilities": {
      "avro*": [
        "backward",
        "backward_transitive",
        "forward",
        "forward_transitive",
        "full",
        "full_transitive"
      ],
      "jsonschema*": [
        "backward",
        "backward_transitive",
        "forward",
        "forward_transitive",
        "full",
        "full_transitive"
      ],
      "jsonstructure*": [
        "backward",
        "backward_transitive",
        "forward",
        "forward_transitive",
        "full",
        "full_transitive"
      ],
      "numbers": [
        "backward",
        "backward_transitive",
        "forward",
        "forward_transitive",
        "full",
        "full_transitive"
      ],
      "protobuf*": [
        "backward",
        "backward_transitive",
        "forward",
        "forward_transitive",
        "full",
        "full_transitive"
      ],
      "xmlschema*": [
        "backward",
        "backward_transitive",
        "forward",
        "forward_transitive",
        "full",
        "full_transitive"
      ]
    },
    "flags": [
      "bare",
      "binary",
      "collections",
      "doc",
      "epoch",
      "filter",
      "ignore",
      "inline",
      "limit",
      "offset",
      "setdefaultversionid",
      "sort",
      "specversion"
    ],
    "formats": [
      "avro*",
      "jsonschema*",
      "jsonstructure*",
      "numbers",
      "protobuf*",
      "xmlschema*"
    ],
    "ignores": [
      "capabilities",
      "defaultversionid",
      "defaultversionsticky",
      "epoch",
      "id",
      "modelsource",
      "readonly"
    ],
    "maxversionslimit": 0,
    "pagination": true,
    "shortself": false,
    "specversions": [
      "`+SPECVERSION+`"
    ],
    "versionmodes": [
      "createdat",
      "manual",
      "modifiedat",
      "semver"
    ]
  }
}
`)

	// Should be back to default full capabilities
	XHTTP(t, reg1, "GET", "/capabilities", ``, 200, `{
  "available": {
    ".xregistry": {
      "mutable": false
    },
    "capabilities": {
      "mutable": true
    },
    "capabilitiesoffered": {
      "mutable": false
    },
    "entities": {
      "mutable": true
    },
    "export": {
      "mutable": false
    },
    "model": {
      "mutable": false
    },
    "modelsource": {
      "mutable": true
    }
  },
  "compatibilities": {
    "avro*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "jsonschema*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "jsonstructure*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "numbers": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "protobuf*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "xmlschema*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ]
  },
  "flags": [
    "bare",
    "binary",
    "collections",
    "doc",
    "epoch",
    "filter",
    "ignore",
    "inline",
    "limit",
    "offset",
    "setdefaultversionid",
    "sort",
    "specversion"
  ],
  "formats": [
    "avro*",
    "jsonschema*",
    "jsonstructure*",
    "numbers",
    "protobuf*",
    "xmlschema*"
  ],
  "ignores": [
    "capabilities",
    "defaultversionid",
    "defaultversionsticky",
    "epoch",
    "id",
    "modelsource",
    "readonly"
  ],
  "maxversionslimit": 0,
  "pagination": true,
  "shortself": false,
  "specversions": [
    "`+SPECVERSION+`"
  ],
  "versionmodes": [
    "createdat",
    "manual",
    "modifiedat",
    "semver"
  ]
}
`)

	// Test 2: PUT / with null also resets to defaults
	reg2 := NewRegistry("TestCapabilityNullHandling2")
	defer PassDeleteReg(t, reg2)

	// Step 1: Reduce capabilities
	XHTTP(t, reg2, "PUT", "/capabilities", `{
  "available": {
    "capabilities": {"mutable": true},
    "entities": {"mutable": true}
  },
  "flags": ["filter"],
  "specversions": ["`+SPECVERSION+`"]
}`, 200, `{
  "available": {
    "capabilities": {
      "mutable": true
    },
    "entities": {
      "mutable": true
    }
  },
  "compatibilities": {},
  "flags": [
    "filter"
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

	// Verify reduced state
	XHTTP(t, reg2, "GET", "/capabilities", ``, 200, `{
  "available": {
    "capabilities": {
      "mutable": true
    },
    "entities": {
      "mutable": true
    }
  },
  "compatibilities": {},
  "flags": [
    "filter"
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

	// Step 2: Reset with null using PUT /
	XHTTP(t, reg2, "PUT", "/", `{
  "registryid": "TestCapabilityNullHandling2",
  "capabilities": null
}`, 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestCapabilityNullHandling2",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 3,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z"
}
`)

	// Should be back to default full capabilities
	XHTTP(t, reg2, "GET", "/capabilities", ``, 200, `{
  "available": {
    ".xregistry": {
      "mutable": false
    },
    "capabilities": {
      "mutable": true
    },
    "capabilitiesoffered": {
      "mutable": false
    },
    "entities": {
      "mutable": true
    },
    "export": {
      "mutable": false
    },
    "model": {
      "mutable": false
    },
    "modelsource": {
      "mutable": true
    }
  },
  "compatibilities": {
    "avro*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "jsonschema*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "jsonstructure*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "numbers": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "protobuf*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ],
    "xmlschema*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ]
  },
  "flags": [
    "bare",
    "binary",
    "collections",
    "doc",
    "epoch",
    "filter",
    "ignore",
    "inline",
    "limit",
    "offset",
    "setdefaultversionid",
    "sort",
    "specversion"
  ],
  "formats": [
    "avro*",
    "jsonschema*",
    "jsonstructure*",
    "numbers",
    "protobuf*",
    "xmlschema*"
  ],
  "ignores": [
    "capabilities",
    "defaultversionid",
    "defaultversionsticky",
    "epoch",
    "id",
    "modelsource",
    "readonly"
  ],
  "maxversionslimit": 0,
  "pagination": true,
  "shortself": false,
  "specversions": [
    "`+SPECVERSION+`"
  ],
  "versionmodes": [
    "createdat",
    "manual",
    "modifiedat",
    "semver"
  ]
}
`)
}

// TestCapabilityPatchIndividualNull verifies that PATCH operations with
// individual capability properties set to null correctly reset those
// properties to defaults per spec (core/http.md lines 603-608)
func TestCapabilityPatchIndividualNull(t *testing.T) {
	// Test 1: PATCH /capabilities with individual null properties
	reg1 := NewRegistry("TestCapabilityPatchIndividualNull1")
	defer PassDeleteReg(t, reg1)

	// Step 1: Set some custom values
	XHTTP(t, reg1, "PUT", "/capabilities", `{
  "available": {"capabilities": {"mutable": true}, "entities": {"mutable": true}},
  "flags": ["filter", "inline"]
}`, 200, `{
  "available": {
    "capabilities": {
      "mutable": true
    },
    "entities": {
      "mutable": true
    }
  },
  "compatibilities": {},
  "flags": [
    "filter",
    "inline"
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

	// Verify custom values are set
	XHTTP(t, reg1, "GET", "/capabilities", ``, 200, `{
  "available": {
    "capabilities": {
      "mutable": true
    },
    "entities": {
      "mutable": true
    }
  },
  "compatibilities": {},
  "flags": [
    "filter",
    "inline"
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

	// Step 2: PATCH /capabilities setting all properties to null except available
	XHTTP(t, reg1, "PATCH", "/capabilities", `{
  "compatibilities": null,
  "flags": null,
  "formats": null,
  "ignores": null,
  "pagination": null,
  "shortself": null,
  "specversions": null,
  "versionmodes": null
}`, 200, `{
  "available": {
    "capabilities": {
      "mutable": true
    },
    "entities": {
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

	// Verify all properties reset to defaults
	XHTTP(t, reg1, "GET", "/capabilities", ``, 200, `{
  "available": {
    "capabilities": {
      "mutable": true
    },
    "entities": {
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

	// Test 2: PATCH / with individual null properties in capabilities
	reg2 := NewRegistry("TestCapabilityPatchIndividualNull2")
	defer PassDeleteReg(t, reg2)

	// Step 1: Set some custom values using PUT /
	XHTTP(t, reg2, "PUT", "/capabilities", `{
  "available": {"capabilities": {"mutable": true}, "entities": {"mutable": true}},
  "flags": ["filter", "inline"]
}`, 200, `{
  "available": {
    "capabilities": {
      "mutable": true
    },
    "entities": {
      "mutable": true
    }
  },
  "compatibilities": {},
  "flags": [
    "filter",
    "inline"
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

	// Verify custom values
	XHTTP(t, reg2, "GET", "/capabilities", ``, 200, `{
  "available": {
    "capabilities": {
      "mutable": true
    },
    "entities": {
      "mutable": true
    }
  },
  "compatibilities": {},
  "flags": [
    "filter",
    "inline"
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

	// Step 2: PATCH / with individual null properties in capabilities
	XHTTP(t, reg2, "PATCH", "/", `{
  "capabilities": {
    "compatibilities": null,
    "flags": null,
    "formats": null,
    "ignores": null,
    "pagination": null,
    "shortself": null,
    "specversions": null,
    "versionmodes": null
  }
}`, 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestCapabilityPatchIndividualNull2",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 3,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z"
}
`)

	// Verify all properties reset to defaults
	XHTTP(t, reg2, "GET", "/capabilities", ``, 200, `{
  "available": {
    "capabilities": {
      "mutable": true
    },
    "entities": {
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
}

func TestCapabilityWildcard(t *testing.T) {
	reg := NewRegistry("TestCapabilityWildcard")
	defer PassDeleteReg(t, reg)

	// Enable capabilities so we can test them
	XNoErr(t, reg.Refresh(FOR_WRITE))
	reg.Capabilities.SetAvailable("capabilities", true)
	XNoErr(t, reg.SaveCapabilities())

	// Test 1: Using "*" for flags should expand to all available flags
	XHTTP(t, reg, "PUT", "/capabilities", `{
  "available": {
    "capabilities": {"mutable": true}
  },
  "flags": ["*"]
}`, 200, `{
  "available": {
    "capabilities": {
      "mutable": true
    },
    "entities": {
      "mutable": true
    }
  },
  "compatibilities": {},
  "flags": [
    "bare",
    "binary",
    "collections",
    "doc",
    "epoch",
    "filter",
    "ignore",
    "inline",
    "setdefaultversionid",
    "sort",
    "specversion"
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

	// Verify the flags are actually set
	XHTTP(t, reg, "GET", "/capabilities", ``, 200, `{
  "available": {
    "capabilities": {
      "mutable": true
    },
    "entities": {
      "mutable": true
    }
  },
  "compatibilities": {},
  "flags": [
    "bare",
    "binary",
    "collections",
    "doc",
    "epoch",
    "filter",
    "ignore",
    "inline",
    "setdefaultversionid",
    "sort",
    "specversion"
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

	// Test 2: Using "*" with other values should fail for flags
	XHTTP(t, reg, "PUT", "/capabilities", `{
  "available": {
    "capabilities": {"mutable": true}
  },
  "flags": ["*", "inline"]
}`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#capability_wildcard",
  "title": "When \"flags\" includes a value of \"*\" then no other values are allowed.",
  "subject": "/capabilities",
  "args": {
    "field": "flags"
  },
  "txid": "xxx",
  "source": ":common:capabilities:*"
}
`)

	// Test 3: Using "*" for ignores should expand to all available ignores
	XHTTP(t, reg, "PUT", "/capabilities", `{
  "available": {
    "capabilities": {"mutable": true}
  },
  "ignores": ["*"]
}`, 200, `{
  "available": {
    "capabilities": {
      "mutable": true
    },
    "entities": {
      "mutable": true
    }
  },
  "compatibilities": {},
  "flags": [],
  "formats": [],
  "ignores": [
    "capabilities",
    "defaultversionid",
    "defaultversionsticky",
    "epoch",
    "id",
    "modelsource",
    "readonly"
  ],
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

	// Test 4: Using "*" with other values should fail for ignores
	XHTTP(t, reg, "PUT", "/capabilities", `{
  "available": {
    "capabilities": {"mutable": true}
  },
  "ignores": ["epoch", "*"]
}`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#capability_wildcard",
  "title": "When \"ignores\" includes a value of \"*\" then no other values are allowed.",
  "subject": "/capabilities",
  "args": {
    "field": "ignores"
  },
  "txid": "xxx",
  "source": ":common:capabilities:*"
}
`)

	// Test 5: Using "*" for formats should expand to all available formats
	XHTTP(t, reg, "PUT", "/capabilities", `{
  "available": {
    "capabilities": {"mutable": true}
  },
  "formats": ["*"]
}`, 200, `{
  "available": {
    "capabilities": {
      "mutable": true
    },
    "entities": {
      "mutable": true
    }
  },
  "compatibilities": {},
  "flags": [],
  "formats": [
    "avro*",
    "jsonschema*",
    "jsonstructure*",
    "numbers",
    "protobuf*",
    "xmlschema*"
  ],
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

	// Test 6: Using "*" with other values should fail for formats
	XHTTP(t, reg, "PUT", "/capabilities", `{
  "available": {
    "capabilities": {"mutable": true}
  },
  "formats": ["*", "numbers"]
}`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#capability_wildcard",
  "title": "When \"formats\" includes a value of \"*\" then no other values are allowed.",
  "subject": "/capabilities",
  "args": {
    "field": "formats"
  },
  "txid": "xxx",
  "source": ":common:capabilities:*"
}
`)

	// Test 7: Using "*" for versionmodes should expand to all available versionmodes
	XHTTP(t, reg, "PUT", "/capabilities", `{
  "available": {
    "capabilities": {"mutable": true}
  },
  "versionmodes": ["*"]
}`, 200, `{
  "available": {
    "capabilities": {
      "mutable": true
    },
    "entities": {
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
    "createdat",
    "manual",
    "modifiedat",
    "semver"
  ]
}
`)

	// Test 8: Using "*" with other values should fail for versionmodes
	XHTTP(t, reg, "PUT", "/capabilities", `{
  "available": {
    "capabilities": {"mutable": true}
  },
  "versionmodes": ["manual", "*"]
}`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#capability_wildcard",
  "title": "When \"versionmodes\" includes a value of \"*\" then no other values are allowed.",
  "subject": "/capabilities",
  "args": {
    "field": "versionmodes"
  },
  "txid": "xxx",
  "source": ":common:capabilities:*"
}
`)

	// Test 9: Using "*" for compatibilities for a specific format
	// First, enable the format
	XHTTP(t, reg, "PUT", "/capabilities", `{
  "available": {
    "capabilities": {"mutable": true}
  },
  "formats": ["avro*"],
  "compatibilities": {
    "avro*": ["*"]
  }
}`, 200, `{
  "available": {
    "capabilities": {
      "mutable": true
    },
    "entities": {
      "mutable": true
    }
  },
  "compatibilities": {
    "avro*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ]
  },
  "flags": [],
  "formats": [
    "avro*"
  ],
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

	// Test 10: Using "*" with other values should fail for compatibilities
	XHTTP(t, reg, "PUT", "/capabilities", `{
  "available": {
    "capabilities": {"mutable": true}
  },
  "formats": ["avro*"],
  "compatibilities": {
    "avro*": ["*", "backward"]
  }
}`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#capability_wildcard",
  "title": "When \"compatibilities[avro*]\" includes a value of \"*\" then no other values are allowed.",
  "subject": "/capabilities",
  "args": {
    "field": "compatibilities[avro*]"
  },
  "txid": "xxx",
  "source": ":common:capabilities:*"
}
`)

	// Test 11: PATCH with wildcard should also work
	XHTTP(t, reg, "PATCH", "/capabilities", `{
  "flags": ["*"]
}`, 200, `{
  "available": {
    "capabilities": {
      "mutable": true
    },
    "entities": {
      "mutable": true
    }
  },
  "compatibilities": {
    "avro*": [
      "backward",
      "backward_transitive",
      "forward",
      "forward_transitive",
      "full",
      "full_transitive"
    ]
  },
  "flags": [
    "bare",
    "binary",
    "collections",
    "doc",
    "epoch",
    "filter",
    "ignore",
    "inline",
    "setdefaultversionid",
    "sort",
    "specversion"
  ],
  "formats": [
    "avro*"
  ],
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

	// Test 12: PATCH via root with wildcard
	XHTTP(t, reg, "PATCH", "/?inline=capabilities", `{
  "capabilities": {
    "ignores": ["*"]
  }
}`, 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestCapabilityWildcard",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 9,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z",

  "capabilities": {
    "available": {
      "capabilities": {
        "mutable": true
      },
      "entities": {
        "mutable": true
      }
    },
    "compatibilities": {
      "avro*": [
        "backward",
        "backward_transitive",
        "forward",
        "forward_transitive",
        "full",
        "full_transitive"
      ]
    },
    "flags": [
      "bare",
      "binary",
      "collections",
      "doc",
      "epoch",
      "filter",
      "ignore",
      "inline",
      "setdefaultversionid",
      "sort",
      "specversion"
    ],
    "formats": [
      "avro*"
    ],
    "ignores": [
      "capabilities",
      "defaultversionid",
      "defaultversionsticky",
      "epoch",
      "id",
      "modelsource",
      "readonly"
    ],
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
}
`)

	// Test 13: Multiple wildcards in one call (should all expand)
	XHTTP(t, reg, "PUT", "/capabilities", `{
  "available": {
    "capabilities": {"mutable": true}
  },
  "flags": ["*"],
  "ignores": ["*"],
  "formats": ["*"]
}`, 200, `{
  "available": {
    "capabilities": {
      "mutable": true
    },
    "entities": {
      "mutable": true
    }
  },
  "compatibilities": {},
  "flags": [
    "bare",
    "binary",
    "collections",
    "doc",
    "epoch",
    "filter",
    "ignore",
    "inline",
    "setdefaultversionid",
    "sort",
    "specversion"
  ],
  "formats": [
    "avro*",
    "jsonschema*",
    "jsonstructure*",
    "numbers",
    "protobuf*",
    "xmlschema*"
  ],
  "ignores": [
    "capabilities",
    "defaultversionid",
    "defaultversionsticky",
    "epoch",
    "id",
    "modelsource",
    "readonly"
  ],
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
}

func TestCapabilityOfferedMinMax(t *testing.T) {
	item := func(typ string) *OfferedItem { return &OfferedItem{Type: typ} }

	for _, tc := range []struct {
		Name string
		Cap  OfferedCapability
		Err  string
	}{
		{"none", OfferedCapability{Type: "string"}, ""},
		{"int", OfferedCapability{Type: "integer", Min: -5, Max: 5}, ""},
		{"uint", OfferedCapability{Type: "uinteger", Min: 0, Max: 10}, ""},
		{"decimal", OfferedCapability{Type: "decimal", Min: 1.5, Max: 2}, ""},
		{"json num", OfferedCapability{Type: "uinteger", Min: float64(3)}, ""},
		{"array item", OfferedCapability{Type: "array", Item: item("integer"),
			Max: 3}, ""},
		{"min eq max", OfferedCapability{Type: "integer", Min: 2, Max: 2}, ""},
		{"string type", OfferedCapability{Type: "string", Min: 1},
			"only allowed on numeric"},
		{"array of str", OfferedCapability{Type: "array", Item: item("string"),
			Max: 1}, "only allowed on numeric"},
		{"str min", OfferedCapability{Type: "integer", Min: "1"},
			"must be of type"},
		{"bool max", OfferedCapability{Type: "integer", Max: true},
			"must be of type"},
		{"frac int", OfferedCapability{Type: "integer", Min: 1.5},
			"must be of type"},
		{"neg uint", OfferedCapability{Type: "uinteger", Min: -1},
			"must be of type"},
		{"min>max", OfferedCapability{Type: "integer", Min: 5, Max: 1},
			"must not be greater"},
		{"nested", OfferedCapability{Type: "object",
			Attributes: map[string]*OfferedCapability{
				"x": {Type: "string", Max: 1}}}, "only allowed on numeric"},
	} {
		xErr := tc.Cap.Validate("cap")
		if tc.Err == "" {
			XCheck(t, xErr == nil, "%s: unexpected err: %v", tc.Name, xErr)
		} else {
			XCheck(t, xErr != nil && strings.Contains(xErr.GetTitle(), tc.Err),
				"%s: expected %q, got: %v", tc.Name, tc.Err, xErr)
		}
	}
}

func TestCapabilityRangeCheck(t *testing.T) {
	oc := OfferedCapability{Type: "integer", Min: 2, Max: 4}
	for _, v := range []int{2, 3, 4} {
		XCheck(t, oc.CheckRange("cap", v) == nil, "%d should work", v)
	}
	for _, v := range []int{1, 5, -1} {
		xErr := oc.CheckRange("cap", v)
		XCheck(t, xErr != nil, "%d should fail", v)
	}

	// Only one bound
	oc = OfferedCapability{Type: "uinteger", Min: 1}
	XCheck(t, oc.CheckRange("cap", 1000) == nil, "no max")
	XCheck(t, oc.CheckRange("cap", 0) != nil, "below min")

	oc = OfferedCapability{Type: "array", Item: &OfferedItem{Type: "integer"},
		Max: 3}
	XCheck(t, oc.CheckRange("cap", []int{1, 3}) == nil, "array ok")
	XCheck(t, oc.CheckRange("cap", []int{1, 4}) != nil, "array bad")

	// No range means anything goes
	oc = OfferedCapability{Type: "integer"}
	XCheck(t, oc.CheckRange("cap", 12345) == nil, "unbounded")
}

func TestCapabilityMaxVersionsLimit(t *testing.T) {
	reg := NewRegistry("TestCapabilityMaxVersionsLimit")
	defer PassDeleteReg(t, reg)

	caps := func(limit string) string {
		return `{"maxversionslimit":` + limit + `,"available":{` +
			`"capabilities":{"mutable":true},"modelsource":{"mutable":true}}}`
	}
	model := func(maxV string) string {
		return `{"groups":{"dirs":{"singular":"dir","resources":{"files":{` +
			`"singular":"file","maxversions":` + maxV + `}}}}}`
	}

	// Below min (0)
	XHTTP(t, reg, "PUT", "/capabilities", `{"maxversionslimit":-1}`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#capability_value",
  "title": "Invalid value (-1) specified for capability \"maxversionslimit\". Allowable values include: >= 0.",
  "subject": "/capabilities",
  "args": {
    "field": "maxversionslimit",
    "list": ">= 0",
    "value": "-1"
  },
  "txid": "xxx",
  "source": ":common:capabilities:726"
}
`)

	XHTTP(t, reg, "PUT", "/capabilities", caps("2"), 200, `{
  "available": {
    "capabilities": {
      "mutable": true
    },
    "entities": {
      "mutable": true
    },
    "modelsource": {
      "mutable": true
    }
  },
  "compatibilities": {},
  "flags": [],
  "formats": [],
  "ignores": [],
  "maxversionslimit": 2,
  "pagination": false,
  "shortself": false,
  "specversions": [
    "1.0-rc4"
  ],
  "versionmodes": [
    "manual"
  ]
}
`)

	// At the limit
	XHTTP(t, reg, "PUT", "/modelsource", model("2"), 200, `{
  "groups": {
    "dirs": {
      "singular": "dir",
      "resources": {
        "files": {
          "singular": "file",
          "maxversions": 2
        }
      }
    }
  }
}
`)

	// Over the limit
	XHTTP(t, reg, "PUT", "/modelsource", model("3"), 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: \"maxversions\"(3) for Resource \"files\" must be between 1 and 2 (the \"maxversionslimit\" capability).",
  "subject": "/model",
  "args": {
    "error_detail": "\"maxversions\"(3) for Resource \"files\" must be between 1 and 2 (the \"maxversionslimit\" capability)"
  },
  "txid": "xxx",
  "source": ":registry:model:2672"
}
`)

	// 0 (unlimited) isn't allowed when there's a limit
	XHTTP(t, reg, "PUT", "/modelsource", model("0"), 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: \"maxversions\"(0) for Resource \"files\" must be between 1 and 2 (the \"maxversionslimit\" capability).",
  "subject": "/model",
  "args": {
    "error_detail": "\"maxversions\"(0) for Resource \"files\" must be between 1 and 2 (the \"maxversionslimit\" capability)"
  },
  "txid": "xxx",
  "source": ":registry:model:2672"
}
`)

	// 0 == no limit
	XHTTP(t, reg, "PUT", "/capabilities", caps("0"), 200, `{
  "available": {
    "capabilities": {
      "mutable": true
    },
    "entities": {
      "mutable": true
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
    "1.0-rc4"
  ],
  "versionmodes": [
    "manual"
  ]
}
`)
	XHTTP(t, reg, "PUT", "/modelsource", model("0"), 200, `{
  "groups": {
    "dirs": {
      "singular": "dir",
      "resources": {
        "files": {
          "singular": "file",
          "maxversions": 0
        }
      }
    }
  }
}
`)
	XHTTP(t, reg, "PUT", "/modelsource", model("100"), 200, `{
  "groups": {
    "dirs": {
      "singular": "dir",
      "resources": {
        "files": {
          "singular": "file",
          "maxversions": 100
        }
      }
    }
  }
}
`)
}
