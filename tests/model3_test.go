package tests

import (
	"strings"
	"testing"

	. "github.com/xregistry/server/common"
	// "github.com/xregistry/server/registry"
)

func TestModelXImportErrors(t *testing.T) {
	reg := NewRegistry("TestModelXImportErrors")
	defer PassDeleteReg(t, reg)

	// bad syntax - no resource
	XHTTP(t, reg, "PUT", "/modelsource", `{
      "groups": {
        "g1p": {
          "singular": "g1s",
          "resources": { "r1p": { "singular": "r1s" } }
        },
        "g2p": {
          "singular": "g2s",
          "ximportresources": [ "/g1p" ]
        }
      }
    }`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: Group \"g2p\" has an invalid \"ximportresources\" value (/g1p), must be of the form \"/GROUP/RESOURCE\".",
  "subject": "/model",
  "args": {
    "error_detail": "Group \"g2p\" has an invalid \"ximportresources\" value (/g1p), must be of the form \"/GROUP/RESOURCE\""
  },
  "txid": "xxx",
  "source": "e4e59b8a76c4:registry:shared_model:1933"
}
`)

	// bad syntax - empty resource
	XHTTP(t, reg, "PUT", "/modelsource", `{
      "groups": {
        "g1p": {
          "singular": "g1s",
          "resources": { "r1p": { "singular": "r1s" } }
        },
        "g2p": {
          "singular": "g2s",
          "ximportresources": [ "/g1p/" ]
        }
      }
    }`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: Group \"g2p\" has an invalid \"ximportresources\" value (/g1p/), must be of the form \"/GROUP/RESOURCE\".",
  "subject": "/model",
  "args": {
    "error_detail": "Group \"g2p\" has an invalid \"ximportresources\" value (/g1p/), must be of the form \"/GROUP/RESOURCE\""
  },
  "txid": "xxx",
  "source": "49a49fc034c5:registry:shared_model:2127"
}
`)

	// bad syntax - need leading /
	XHTTP(t, reg, "PUT", "/modelsource", `{
      "groups": {
        "g1p": {
          "singular": "g1s",
          "resources": { "r1p": { "singular": "r1s" } }
        },
        "g2p": {
          "singular": "g2s",
          "ximportresources": [ "g1p/r1s" ]
        }
      }
    }`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: Group \"g2p\" has an invalid \"ximportresources\" value (g1p/r1s), must start with \"/\" and be of the form \"/GROUP/RESOURCE\".",
  "subject": "/model",
  "args": {
    "error_detail": "Group \"g2p\" has an invalid \"ximportresources\" value (g1p/r1s), must start with \"/\" and be of the form \"/GROUP/RESOURCE\""
  },
  "txid": "xxx",
  "source": "49a49fc034c5:registry:shared_model:2117"
}
`)

	// bad syntax - too many chars
	XHTTP(t, reg, "PUT", "/modelsource", `{
      "groups": {
        "g1p": {
          "singular": "g1s",
          "resources": { "r1p": { "singular": "r1s" } }
        },
        "g2p": {
          "singular": "g2s",
          "ximportresources": [ "/g1p/r1s/" ]
        }
      }
    }`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: Group \"g2p\" has an invalid \"ximportresources\" value (/g1p/r1s/), must be of the form \"/GROUP/RESOURCE\".",
  "subject": "/model",
  "args": {
    "error_detail": "Group \"g2p\" has an invalid \"ximportresources\" value (/g1p/r1s/), must be of the form \"/GROUP/RESOURCE\""
  },
  "txid": "xxx",
  "source": "49a49fc034c5:registry:shared_model:2127"
}
`)

	// unknown group
	XHTTP(t, reg, "PUT", "/modelsource", `{
      "groups": {
        "g1p": {
          "singular": "g1s",
          "resources": { "r1p": { "singular": "r1s" } }
        },
        "g2p": {
          "singular": "g2s",
          "ximportresources": [ "/gxx/xxx" ]
        }
      }
    }`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: Group \"g2p\" references a non-existing Resource \"/gxx/xxx\".",
  "subject": "/model",
  "args": {
    "error_detail": "Group \"g2p\" references a non-existing Resource \"/gxx/xxx\""
  },
  "txid": "xxx",
  "source": "4ee3efa85d83:registry:shared_model:2173"
}
`)

	// unknown resource
	XHTTP(t, reg, "PUT", "/modelsource", `{
      "groups": {
        "g1p": {
          "singular": "g1s",
          "resources": { "r1p": { "singular": "r1s" } }
        },
        "g2p": {
          "singular": "g2s",
          "ximportresources": [ "/g1p/xxx" ]
        }
      }
    }`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: Group \"g2p\" references a non-existing Resource \"/g1p/xxx\".",
  "subject": "/model",
  "args": {
    "error_detail": "Group \"g2p\" references a non-existing Resource \"/g1p/xxx\""
  },
  "txid": "xxx",
  "source": "e4e59b8a76c4:registry:shared_model:1974"
}
`)

	// Not really an ximport issue
	XHTTP(t, reg, "PUT", "/modelsource", `{
      "groups": {
        "g1p": {
          "singular": "g1s",
          "resources": { "r1p": { "singular": "r1p" } }
        },
        "g2p": {
          "singular": "g2s"
        }
      }
    }`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: Resource \"r1p\" has same value for \"plural\" and \"singular\".",
  "subject": "/model",
  "args": {
    "error_detail": "Resource \"r1p\" has same value for \"plural\" and \"singular\""
  },
  "txid": "xxx",
  "source": "e4e59b8a76c4:registry:shared_model:2270"
}
`)

	// Dup singular names
	XHTTP(t, reg, "PUT", "/modelsource", `{
      "groups": {
        "g1p": {
          "singular": "g1s",
          "resources": { 
            "r1p": { "singular": "r1s" },
            "r2p": { "singular": "r1s" }
          }
        },
        "g2p": {
          "singular": "g2s"
        }
      }
    }`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: Group \"g1p\" has a Resource \"r2p\" that has a duplicate \"singular\" name \"r1s\".",
  "subject": "/model",
  "args": {
    "error_detail": "Group \"g1p\" has a Resource \"r2p\" that has a duplicate \"singular\" name \"r1s\""
  },
  "txid": "xxx",
  "source": "e4e59b8a76c4:registry:shared_model:2047"
}
`)

	// dup singular imports
	XHTTP(t, reg, "PUT", "/modelsource", `{
      "groups": {
        "g1p": {
          "singular": "g1s",
          "resources": { "r1p": { "singular": "r1s" } }
        },
        "g2p": {
          "singular": "g2s",
          "ximportresources": [ "/g1p/r1p", "/g1p/r1p" ]
        }
      }
    }`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: Group \"g2p\" is trying to ximport a Resource (/g1p/r1p) but a Resource with that name (r1p) already exists.",
  "subject": "/model",
  "args": {
    "error_detail": "Group \"g2p\" is trying to ximport a Resource (/g1p/r1p) but a Resource with that name (r1p) already exists"
  },
  "txid": "xxx",
  "source": "4ee3efa85d83:registry:shared_model:2115"
}
`)

	// Bad singular name
	XHTTP(t, reg, "PUT", "/modelsource", `{
      "groups": {
        "g1p": {
          "singular": "g1s",
          "resources": {
            "r1p": { "singular": "r1s" },
            "r2p": { "singular": "R1S" }
          }
        },
        "g2p": {
          "singular": "g2s"
        }
      }
    }`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: model type name \"R1S\" must match: ^[a-z_][a-z_0-9]{0,56}$.",
  "subject": "/model",
  "args": {
    "error_detail": "model type name \"R1S\" must match: ^[a-z_][a-z_0-9]{0,56}$"
  },
  "txid": "xxx",
  "source": "e4e59b8a76c4:registry:shared_model:33"
}
`)

	// Can't import one of its own
	XHTTP(t, reg, "PUT", "/modelsource", `{
      "groups": {
        "g1p": {
          "singular": "g1s",
          "ximportresources": [ "/g1p/r1p" ],
          "resources": {
            "r1p": { "singular": "r1s" }
          }
        }
      }
    }`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: Group \"g1p\" has a bad \"ximportresources\" value (/g1p/r1p), it can't reference its own Group.",
  "subject": "/model",
  "args": {
    "error_detail": "Group \"g1p\" has a bad \"ximportresources\" value (/g1p/r1p), it can't reference its own Group"
  },
  "txid": "xxx",
  "source": "e4e59b8a76c4:registry:shared_model:1947"
}
`)

	// Circular ximports - 2 levels
	XHTTP(t, reg, "PUT", "/modelsource", `{
      "groups": {
        "g1p": { "singular": "g1s", "ximportresources": [ "/g2p/r1p" ] },
        "g2p": { "singular": "g2s", "ximportresources": [ "/g1p/r1p" ] }
      }
    }`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: The ximportresources reference \"/g2p/r1p\" is circular.",
  "subject": "/model",
  "args": {
    "error_detail": "The ximportresources reference \"/g2p/r1p\" is circular"
  },
  "txid": "xxx",
  "source": "49a49fc034c5:registry:shared_model:928"
}
`)

	// Circular ximports - 3 levels
	XHTTP(t, reg, "PUT", "/modelsource", `{
      "groups": {
        "g1p": { "singular": "g1s", "ximportresources": [ "/g3p/r1p" ] },
        "g2p": { "singular": "g2s", "ximportresources": [ "/g1p/r1p" ] },
        "g3p": { "singular": "g2s", "ximportresources": [ "/g2p/r1p" ] }
      }
    }`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: The ximportresources reference \"/g3p/r1p\" is circular.",
  "subject": "/model",
  "args": {
    "error_detail": "The ximportresources reference \"/g3p/r1p\" is circular"
  },
  "txid": "xxx",
  "source": "49a49fc034c5:registry:shared_model:928"
}
`)

	// Dup import name
	XHTTP(t, reg, "PUT", "/modelsource", `{
      "groups": {
        "g1p": {"singular":"g1s","resources":{"r1p":{"singular":"r1s"}}},
        "g2p": {"singular":"g2s","resources":{"r1p":{"singular":"r1s"}}},
        "g3p": {"singular":"g2s","ximportresources":[ "/g1p/r1p","/g2p/r1p" ] }
      }
    }`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: Group \"g3p\" is trying to ximport a Resource (/g2p/r1p) but a Resource with that name (r1p) already exists.",
  "subject": "/model",
  "args": {
    "error_detail": "Group \"g3p\" is trying to ximport a Resource (/g2p/r1p) but a Resource with that name (r1p) already exists"
  },
  "txid": "xxx",
  "source": "49a49fc034c5:registry:shared_model:2158"
}
`)

}

func TestModelXImport(t *testing.T) {
	reg := NewRegistry("TestModel")
	defer PassDeleteReg(t, reg)

	XHTTP(t, reg, "PUT", "/modelsource", `{
      "groups": {
        "g1p": {
          "singular": "g1s",
          "resources": {
            "r1p": { "singular": "r1s" },
            "r2p": { "singular": "r2s" }
          }
        },
        "g2p": {
          "singular": "g2s",
          "ximportresources": [ "/g1p/r1p" ]
        }
      }
    }`, 200, "*")

	// Make sure ximportresources isn't in "model"
	res := XHTTP(t, reg, "GET", "/model", "", 200, "*")
	if strings.Contains(res.body, "ximportresources") {
		t.Logf("Body should not contain ximportresources but it does.\n%s",
			res.body)
		t.FailNow()
	}

	XHTTP(t, reg, "PUT", "/g1p/g1/r1p/r1", "{}", 201, "*")
	XHTTP(t, reg, "PUT", "/g2p/g1/r1p/r1", "{}", 201, "*")
	XHTTP(t, reg, "PUT", "/g2p/g1/r2p/r2", "{}", 404, "*")

	// Erase everything, including the model itself
	XHTTP(t, reg, "DELETE", "/g1p", "", 204, "*")
	XHTTP(t, reg, "DELETE", "/g2p", "", 204, "*")
	XHTTP(t, reg, "PUT", "/modelsource", `{}`, 200, `{}
`)

	XHTTP(t, reg, "PUT", "/modelsource", `{
      "groups": {
        "g1p": {
          "singular": "g1s",
          "ximportresources": [ "/g2p/g2r2p" ],
          "resources": {
            "r1p": { "singular": "r1s" },
            "r2p": { "singular": "r2s" }
          }
        },
        "g2p": {
          "singular": "g2s",
          "ximportresources": [ "/g1p/r1p", "/g1p/r2p" ],
          "resources": {
            "g2r2p": { "singular": "g2r2s" }
          }
        }
      }
    }`, 200, "*")

	XHTTP(t, reg, "PUT", "/g1p/g1/r1p/r1", "{}", 201, "*")
	XHTTP(t, reg, "PUT", "/g1p/g1/r2p/r1", "{}", 201, "*")
	XHTTP(t, reg, "PUT", "/g1p/g1/g2r2p/r1", "{}", 201, "*")

	XHTTP(t, reg, "PUT", "/g2p/g1/r1p/r1", "{}", 201, "*")
	XHTTP(t, reg, "PUT", "/g2p/g1/r2p/r1", "{}", 201, "*")
	XHTTP(t, reg, "PUT", "/g2p/g1/g2r2p/r1", "{}", 201, "*")

	XHTTP(t, reg, "PUT", "/g2p/g1/r2p/r2/meta", `{"xref":"/g1p/g1/r1p/r1"}`,
		400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#malformed_xref",
  "title": "For \"/g2p/g1/r2p/r2/meta\", the specified xref value (/g1p/g1/r1p/r1) is malformed: must point to a \"/g1p/r2p\" not \"/g1p/r1p\".",
  "subject": "/g2p/g1/r2p/r2/meta",
  "args": {
    "error_detail": "must point to a \"/g1p/r2p\" not \"/g1p/r1p\"",
    "xref": "/g1p/g1/r1p/r1"
  },
  "txid": "xxx",
  "source": "4a51b174cf4e:registry:resource:714"
}
`)

	// Delete groups before we try to delete their model
	XHTTP(t, reg, "DELETE", "/g1p", "", 204, "")
	XHTTP(t, reg, "DELETE", "/g2p", "", 204, "")

	// Used to be an error, but now transitive is ok
	XHTTP(t, reg, "PUT", "/modelsource", `{}`, 200, "{}\n")

	// non-alphabetical order
	XHTTP(t, reg, "PUT", "/modelsource", `{
      "groups": {
        "g3p":{"singular":"g3s","resources":{"r1p":{"singular":"r1s" }}},
        "g2p":{"singular":"g2s","ximportresources":["/g3p/r1p"]},
        "g1p":{"singular":"g1s","ximportresources":["/g2p/r1p"]}
      }
    }`, 200, `{
  "groups": {
    "g3p": {
      "singular": "g3s",
      "resources": {
        "r1p": {
          "singular": "r1s"
        }
      }
    },
    "g2p": {
      "singular": "g2s",
      "ximportresources": [
        "/g3p/r1p"
      ]
    },
    "g1p": {
      "singular": "g1s",
      "ximportresources": [
        "/g2p/r1p"
      ]
    }
  }
}
`)
	XHTTP(t, reg, "PUT", "/g1p/g1/r1p/r1", "{}", 201, "*")
	XHTTP(t, reg, "PUT", "/g1p/g1/r1p/r2/meta", `{"xref":"/g1p/g3/r1p/r1"}`,
		201, `*`)

}

/* not allowed any more
func TestModelResourceAttrs(t *testing.T) {
	reg := NewRegistry("TestModelResourceAttrs")
	defer PassDeleteReg(t, reg)

	gm, _ := reg.Model.AddGroupModel("dirs", "dir")
	rm, _ := gm.AddResourceModel("files", "file", 0, true, false)

	_, err := rm.AddResourceAttr("rstring", STRING)
	XNoErr(t, err)

	_, err = rm.AddResourceAttrMap("rmap", registry.NewItemType(STRING))
	XNoErr(t, err)

	_, err = rm.AddResourceAttrObj("robj")
	XNoErr(t, err)

	_, err = rm.AddResourceAttrArray("rarray", registry.NewItemType(INTEGER))
	XNoErr(t, err)

	XNoErr(t, reg.SaveModel(true))

	XHTTP(t, reg, "GET", "/model", "{}", 200, `{
  "attributes": {
    "specversion": {
      "name": "specversion",
      "type": "string",
      "readonly": true,
      "required": true,
      "default": "`+SPECVERSION+`"
    },
    "registryid": {
      "name": "registryid",
      "type": "string",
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
    "xid": {
      "name": "xid",
      "type": "xid",
      "readonly": true,
      "immutable": true,
      "required": true
    },
    "epoch": {
      "name": "epoch",
      "type": "uinteger",
      "readonly": true,
      "required": true
    },
    "name": {
      "name": "name",
      "type": "string"
    },
    "description": {
      "name": "description",
      "type": "string"
    },
    "documentation": {
      "name": "documentation",
      "type": "url"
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
    "createdat": {
      "name": "createdat",
      "type": "timestamp",
      "required": true
    },
    "modifiedat": {
      "name": "modifiedat",
      "type": "timestamp",
      "required": true
    },
    "capabilities": {
      "name": "capabilities",
      "type": "object",
      "attributes": {
        "*": {
          "name": "*",
          "type": "any"
        }
      }
    },
    "model": {
      "name": "model",
      "type": "object",
      "readonly": true,
      "attributes": {
        "*": {
          "name": "*",
          "type": "any"
        }
      }
    },
    "modelsource": {
      "name": "modelsource",
      "type": "object",
      "attributes": {
        "*": {
          "name": "*",
          "type": "any"
        }
      }
    },
    "dirsurl": {
      "name": "dirsurl",
      "type": "url",
      "readonly": true,
      "immutable": true,
      "required": true
    },
    "dirscount": {
      "name": "dirscount",
      "type": "uinteger",
      "readonly": true,
      "required": true
    },
    "dirs": {
      "name": "dirs",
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
    }
  },
  "groups": {
    "dirs": {
      "plural": "dirs",
      "singular": "dir",
      "attributes": {
        "dirid": {
          "name": "dirid",
          "type": "string",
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
        "xid": {
          "name": "xid",
          "type": "xid",
          "readonly": true,
          "immutable": true,
          "required": true
        },
        "epoch": {
          "name": "epoch",
          "type": "uinteger",
          "readonly": true,
          "required": true
        },
        "name": {
          "name": "name",
          "type": "string"
        },
        "description": {
          "name": "description",
          "type": "string"
        },
        "documentation": {
          "name": "documentation",
          "type": "url"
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
        "createdat": {
          "name": "createdat",
          "type": "timestamp",
          "required": true
        },
        "modifiedat": {
          "name": "modifiedat",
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
        "filesurl": {
          "name": "filesurl",
          "type": "url",
          "readonly": true,
          "immutable": true,
          "required": true
        },
        "filescount": {
          "name": "filescount",
          "type": "uinteger",
          "readonly": true,
          "required": true
        },
        "files": {
          "name": "files",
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
        }
      },
      "resources": {
        "files": {
          "plural": "files",
          "singular": "file",
          "maxversions": 0,
          "setversionid": true,
          "hasdocument": false,
          "versionmode": "manual",
          "singleversionroot": false,
          "validateformat": false,
          "validatecompatibility": false,
          "strictvalidation": false,
          "attributes": {
            "fileid": {
              "name": "fileid",
              "type": "string",
              "immutable": true,
              "required": true
            },
            "versionid": {
              "name": "versionid",
              "type": "string",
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
            "xid": {
              "name": "xid",
              "type": "xid",
              "readonly": true,
              "immutable": true,
              "required": true
            },
            "epoch": {
              "name": "epoch",
              "type": "uinteger",
              "readonly": true,
              "required": true
            },
            "name": {
              "name": "name",
              "type": "string"
            },
            "isdefault": {
              "name": "isdefault",
              "type": "boolean",
              "readonly": true,
              "required": true,
              "default": false
            },
            "description": {
              "name": "description",
              "type": "string"
            },
            "documentation": {
              "name": "documentation",
              "type": "url"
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
            "createdat": {
              "name": "createdat",
              "type": "timestamp",
              "required": true
            },
            "modifiedat": {
              "name": "modifiedat",
              "type": "timestamp",
              "required": true
            },
            "ancestorid": {
              "name": "ancestorid",
              "type": "string",
              "required": true
            },
            "contenttype": {
              "name": "contenttype",
              "type": "string"
            },
            "format": {
              "name": "format",
              "type": "string"
            }
          },
          "resourceattributes": {
            "fileid": {
              "name": "fileid",
              "type": "string",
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
            "xid": {
              "name": "xid",
              "type": "xid",
              "readonly": true,
              "immutable": true,
              "required": true
            },
            "rarray": {
              "name": "rarray",
              "type": "array",
              "item": {
                "type": "integer"
              }
            },
            "rmap": {
              "name": "rmap",
              "type": "map",
              "item": {
                "type": "string"
              }
            },
            "robj": {
              "name": "robj",
              "type": "object"
            },
            "rstring": {
              "name": "rstring",
              "type": "string"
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
            "versionsurl": {
              "name": "versionsurl",
              "type": "url",
              "readonly": true,
              "immutable": true,
              "required": true
            },
            "versionscount": {
              "name": "versionscount",
              "type": "uinteger",
              "readonly": true,
              "required": true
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
            }
          },
          "metaattributes": {
            "fileid": {
              "name": "fileid",
              "type": "string",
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
            "xid": {
              "name": "xid",
              "type": "xid",
              "readonly": true,
              "immutable": true,
              "required": true
            },
            "xref": {
              "name": "xref",
              "type": "url"
            },
            "epoch": {
              "name": "epoch",
              "type": "uinteger",
              "readonly": true,
              "required": true
            },
            "labels": {
              "name": "labels",
              "type": "map",
              "item": {
                "type": "string"
              }
            },
            "createdat": {
              "name": "createdat",
              "type": "timestamp",
              "required": true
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
            "defaultversionid": {
              "name": "defaultversionid",
              "type": "string",
              "required": true
            },
            "defaultversionurl": {
              "name": "defaultversionurl",
              "type": "url",
              "readonly": true,
              "required": true
            },
            "defaultversionsticky": {
              "name": "defaultversionsticky",
              "type": "boolean",
              "required": true,
              "default": false
            }
          }
        }
      }
    }
  }
}
`)

	XHTTP(t, reg, "PUT", "/modelsource", `{
      "groups": {
        "dirs": {
          "singular": "dir",
          "resources": {
            "files": {
              "singular": "file",
              "resourceattributes": {
                "myattr": {
                  "type": "string"
                }
              }
            }
          }
        }
      }
    }`, 200, `{
  "groups": {
    "dirs": {
      "singular": "dir",
      "resources": {
        "files": {
          "singular": "file",
          "resourceattributes": {
            "myattr": {
              "type": "string"
            }
          }
        }
      }
    }
  }
}
`)

	XHTTP(t, reg, "GET", "/model", "{}", 200, `{
  "attributes": {
    "specversion": {
      "name": "specversion",
      "type": "string",
      "readonly": true,
      "required": true,
      "default": "`+SPECVERSION+`"
    },
    "registryid": {
      "name": "registryid",
      "type": "string",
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
    "xid": {
      "name": "xid",
      "type": "xid",
      "readonly": true,
      "immutable": true,
      "required": true
    },
    "epoch": {
      "name": "epoch",
      "type": "uinteger",
      "readonly": true,
      "required": true
    },
    "name": {
      "name": "name",
      "type": "string"
    },
    "description": {
      "name": "description",
      "type": "string"
    },
    "documentation": {
      "name": "documentation",
      "type": "url"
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
    "createdat": {
      "name": "createdat",
      "type": "timestamp",
      "required": true
    },
    "modifiedat": {
      "name": "modifiedat",
      "type": "timestamp",
      "required": true
    },
    "capabilities": {
      "name": "capabilities",
      "type": "object",
      "attributes": {
        "*": {
          "name": "*",
          "type": "any"
        }
      }
    },
    "model": {
      "name": "model",
      "type": "object",
      "readonly": true,
      "attributes": {
        "*": {
          "name": "*",
          "type": "any"
        }
      }
    },
    "modelsource": {
      "name": "modelsource",
      "type": "object",
      "attributes": {
        "*": {
          "name": "*",
          "type": "any"
        }
      }
    },
    "dirsurl": {
      "name": "dirsurl",
      "type": "url",
      "readonly": true,
      "immutable": true,
      "required": true
    },
    "dirscount": {
      "name": "dirscount",
      "type": "uinteger",
      "readonly": true,
      "required": true
    },
    "dirs": {
      "name": "dirs",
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
    }
  },
  "groups": {
    "dirs": {
      "plural": "dirs",
      "singular": "dir",
      "attributes": {
        "dirid": {
          "name": "dirid",
          "type": "string",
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
        "xid": {
          "name": "xid",
          "type": "xid",
          "readonly": true,
          "immutable": true,
          "required": true
        },
        "epoch": {
          "name": "epoch",
          "type": "uinteger",
          "readonly": true,
          "required": true
        },
        "name": {
          "name": "name",
          "type": "string"
        },
        "description": {
          "name": "description",
          "type": "string"
        },
        "documentation": {
          "name": "documentation",
          "type": "url"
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
        "createdat": {
          "name": "createdat",
          "type": "timestamp",
          "required": true
        },
        "modifiedat": {
          "name": "modifiedat",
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
        "filesurl": {
          "name": "filesurl",
          "type": "url",
          "readonly": true,
          "immutable": true,
          "required": true
        },
        "filescount": {
          "name": "filescount",
          "type": "uinteger",
          "readonly": true,
          "required": true
        },
        "files": {
          "name": "files",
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
        }
      },
      "resources": {
        "files": {
          "plural": "files",
          "singular": "file",
          "maxversions": 0,
          "setversionid": true,
          "hasdocument": true,
          "versionmode": "manual",
          "singleversionroot": false,
          "validateformat": false,
          "validatecompatibility": false,
          "strictvalidation": false,
          "attributes": {
            "fileid": {
              "name": "fileid",
              "type": "string",
              "immutable": true,
              "required": true
            },
            "versionid": {
              "name": "versionid",
              "type": "string",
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
            "xid": {
              "name": "xid",
              "type": "xid",
              "readonly": true,
              "immutable": true,
              "required": true
            },
            "epoch": {
              "name": "epoch",
              "type": "uinteger",
              "readonly": true,
              "required": true
            },
            "name": {
              "name": "name",
              "type": "string"
            },
            "isdefault": {
              "name": "isdefault",
              "type": "boolean",
              "readonly": true,
              "required": true,
              "default": false
            },
            "description": {
              "name": "description",
              "type": "string"
            },
            "documentation": {
              "name": "documentation",
              "type": "url"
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
            "createdat": {
              "name": "createdat",
              "type": "timestamp",
              "required": true
            },
            "modifiedat": {
              "name": "modifiedat",
              "type": "timestamp",
              "required": true
            },
            "ancestorid": {
              "name": "ancestorid",
              "type": "string",
              "required": true
            },
            "contenttype": {
              "name": "contenttype",
              "type": "string"
            },
            "format": {
              "name": "format",
              "type": "string"
            },
            "fileurl": {
              "name": "fileurl",
              "type": "url"
            },
            "fileproxyurl": {
              "name": "fileproxyurl",
              "type": "url"
            },
            "file": {
              "name": "file",
              "type": "any"
            },
            "filebase64": {
              "name": "filebase64",
              "type": "string"
            },
            "documenturl": {
              "name": "documenturl",
              "type": "string",
              "readonly": true,
              "immutable": true
            }
          },
          "resourceattributes": {
            "fileid": {
              "name": "fileid",
              "type": "string",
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
            "xid": {
              "name": "xid",
              "type": "xid",
              "readonly": true,
              "immutable": true,
              "required": true
            },
            "myattr": {
              "name": "myattr",
              "type": "string"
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
            "versionsurl": {
              "name": "versionsurl",
              "type": "url",
              "readonly": true,
              "immutable": true,
              "required": true
            },
            "versionscount": {
              "name": "versionscount",
              "type": "uinteger",
              "readonly": true,
              "required": true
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
            }
          },
          "metaattributes": {
            "fileid": {
              "name": "fileid",
              "type": "string",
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
            "xid": {
              "name": "xid",
              "type": "xid",
              "readonly": true,
              "immutable": true,
              "required": true
            },
            "xref": {
              "name": "xref",
              "type": "url"
            },
            "epoch": {
              "name": "epoch",
              "type": "uinteger",
              "readonly": true,
              "required": true
            },
            "labels": {
              "name": "labels",
              "type": "map",
              "item": {
                "type": "string"
              }
            },
            "createdat": {
              "name": "createdat",
              "type": "timestamp",
              "required": true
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
            "defaultversionid": {
              "name": "defaultversionid",
              "type": "string",
              "required": true
            },
            "defaultversionurl": {
              "name": "defaultversionurl",
              "type": "url",
              "readonly": true,
              "required": true
            },
            "defaultversionsticky": {
              "name": "defaultversionsticky",
              "type": "boolean",
              "required": true,
              "default": false
            }
          }
        }
      }
    }
  }
}
`)

}
*/

func TestModelSetDefaultVersionID(t *testing.T) {
	reg := NewRegistry("TestModelSetDefaultVersionID")
	defer PassDeleteReg(t, reg)

	XHTTP(t, reg, "PUT", "/", `{
      "modelsource": {
        "groups": {
          "dirs": {
            "singular": "dir",
            "resources": {
              "files": {
                "singular": "file",
                "setversionid": false
              }
            }
          }
        }
      }
    }`, 200, `*`)

	XHTTP(t, reg, "PUT", "/", `{
      "dirs": {
        "d1": {
          "files": {
            "f1": {
              "versionid": "v1"
            }
          }
        }
      }
    }`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#versionid_not_allowed",
  "title": "While creating a new Version for \"/dirs/d1/files/f1\", a \"versionid\" was specified but the \"setversionid\" model aspect for entities of type \"files\" is \"false\".",
  "subject": "/dirs/d1/files/f1",
  "args": {
    "plural": "files"
  },
  "txid": "xxx",
  "source": ":registry:group:464"
}
`)

	XHTTP(t, reg, "PUT", "/", `{
      "dirs": {
        "d1": {
          "files": {
            "f1": {
              "versions": {
                "v1": {}
              }
            }
          }
        }
      }
    }`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#versionid_not_allowed",
  "title": "While creating a new Version for \"/dirs/d1/files/f1\", a \"versionid\" was specified but the \"setversionid\" model aspect for entities of type \"files\" is \"false\".",
  "subject": "/dirs/d1/files/f1",
  "args": {
    "plural": "files"
  },
  "txid": "xxx",
  "source": ":registry:group:464"
}
`)

	XHTTP(t, reg, "PUT", "/dirs/d1/files/f1$details", `{
  "versions": { "v1": {} }
}`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#versionid_not_allowed",
  "title": "While creating a new Version for \"/dirs/d1/files/f1\", a \"versionid\" was specified but the \"setversionid\" model aspect for entities of type \"files\" is \"false\".",
  "subject": "/dirs/d1/files/f1",
  "args": {
    "plural": "files"
  },
  "txid": "xxx",
  "source": ":registry:resource:957"
}
`)

	XHTTP(t, reg, "PUT", "/dirs/d1/files/f1/versions/v1", ``, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#versionid_not_allowed",
  "title": "While creating a new Version for \"/dirs/d1/files/f1\", a \"versionid\" was specified but the \"setversionid\" model aspect for entities of type \"files\" is \"false\".",
  "subject": "/dirs/d1/files/f1",
  "args": {
    "plural": "files"
  },
  "txid": "xxx",
  "source": ":registry:resource:957"
}
`)

	XHTTP(t, reg, "PUT", "/dirs/d1/files/f1", `hello`, 201, `hello`)
	XHTTP(t, reg, "PUT", "/dirs/d1/files/f1", `bye`, 200, `bye`)
	XHTTP(t, reg, "PUT", "/dirs/d1/files/f2$details", `{}`, 201, `*`)

	XHTTP(t, reg, "PATCH", "/dirs/d1/files/f4$details", `{}`, 201, `*`)

	XHTTP(t, reg, "POST", "/dirs/d1/files/f5", `hello`, 201, `*`)
	XHTTP(t, reg, "POST", "/dirs/d1/files/f6$details", `{}`, 201, `*`)

	XHTTP(t, reg, "POST", "/dirs/d1/files/f7/versions", `{"v1":{}}`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#versionid_not_allowed",
  "title": "While creating a new Version for \"/dirs/d1/files/f7\", a \"versionid\" was specified but the \"setversionid\" model aspect for entities of type \"files\" is \"false\".",
  "subject": "/dirs/d1/files/f7",
  "args": {
    "plural": "files"
  },
  "txid": "xxx",
  "source": ":registry:resource:966"
}
`)

	XHTTP(t, reg, "PUT", "/dirs/d1/files/f7/versions/v1", `{}`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#versionid_not_allowed",
  "title": "While creating a new Version for \"/dirs/d1/files/f7\", a \"versionid\" was specified but the \"setversionid\" model aspect for entities of type \"files\" is \"false\".",
  "subject": "/dirs/d1/files/f7",
  "args": {
    "plural": "files"
  },
  "txid": "xxx",
  "source": ":registry:resource:966"
}
`)

	XHTTP(t, reg, "PUT", "/dirs/d1/files/f7/versions/v1$details", `{}`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#versionid_not_allowed",
  "title": "While creating a new Version for \"/dirs/d1/files/f7\", a \"versionid\" was specified but the \"setversionid\" model aspect for entities of type \"files\" is \"false\".",
  "subject": "/dirs/d1/files/f7",
  "args": {
    "plural": "files"
  },
  "txid": "xxx",
  "source": ":registry:resource:966"
}
`)
	XHTTP(t, reg, "PATCH", "/dirs/d1/files/f7/versions/v1$details", `{}`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#versionid_not_allowed",
  "title": "While creating a new Version for \"/dirs/d1/files/f7\", a \"versionid\" was specified but the \"setversionid\" model aspect for entities of type \"files\" is \"false\".",
  "subject": "/dirs/d1/files/f7",
  "args": {
    "plural": "files"
  },
  "txid": "xxx",
  "source": ":registry:resource:966"
}
`)
}

func TestModelFullModel(t *testing.T) {
	reg := NewRegistry("TestModelFullModel")
	defer PassDeleteReg(t, reg)

	// XHTTP(t, reg, "PUT", "/modelsource", model, 200, model)
	XHTTP(t, reg, "PUT", "/?inline=model,*", `{
      "name": "my reg",
      "description": "reg instance desc",
      "documentation": "reg instance docs",
      "icon": "reg instance icon",
      "labels": {
        "reg_instance_label_1": "ril1"
      },
      "createdat": "2025-01-01T12:00:00",
      "modifiedat": "2025-01-02T12:00:00",
      "regext1": "reg instance ext1",
      "modelsource": {
        "description": "reg desc",
        "documentation": "reg doc",
        "labels": {
          "reg_model_label_1": "rml1"
        },
        "attributes": {
          "regext1": {
            "type": "string"
          }
        },
        "groups": {
          "dirs": {
            "singular": "dir",
            "description": "group desc",
            "documentation": "group docs",
            "icon": "group icon",
            "labels": {
              "group_type_label_1": "gtl1"
            },
            "modelversion": "gmv1",
            "modelcompatiblewith": "gcw1",
            "attributes": {
              "gext1": {
                "type": "string"
              }
            },
            "resources": {
              "files": {
                "singular": "file",
                "description": "resource desc",
                "documentation": "resource docs",
                "icon": "resource icon",
                "labels": {
                  "resource_type_label_1": "rtl1"
                },
                "modelversion": "rmv1",
                "modelcompatiblewith": "rcw1",
                "maxversions": 5,
                "setversionid": true,
                "hasdocument": false,
                "versionmode": "manual",
                "singleversionroot": true,
                "validateformat": false,
                "validatecompatibility": false,
                "strictvalidation": false,
                "typemap": {
                  "text/mine": "json"
                },
                "attributes": {
                  "vext1": {
                    "type": "boolean"
                  }
                },
                "resourceattributes": {},
                "metaattributes": {
                  "mext1": {
                    "type": "decimal"
                  }
                }
              }
            }
          }
        }
      },
      "dirs": {
        "d1": {
          "name": "d1 name",
          "description": "d1 desc",
          "documentation": "d1 docs",
          "icon": "d1 icon",
          "labels": {
            "d1-label": "dl1"
          },
          "createdat": "2026-01-01T12:01:01",
          "modifiedat": "2026-01-02T12:02:02",
          "gext1": "d1 ext 1",
          "files": {
            "f1": {
              "versionid": "v1",
              "name": "v1 name",
              "description": "v1 desc",
              "documentation": "v1 docs",
              "icon": "v1 icon", 
              "labels": {
                "v1-label": "v1l"
              },
              "createdat": "2027-01-03T12:03:03",
              "modifiedat": "2027-01-03T12:03:04",
              "ancestorid": "v1",
              "contenttype": "text/text",
              "vext1": false,
              "meta": {
                "createdat": "2027-01-04T12:04:03",
                "modifiedat": "2027-01-04T12:04:04",
                "compatibility": "forward",
                "deprecated": {
                  "alternative": "alt url",
                  "documentation": "dep docs",
                  "effective": "2000-01-01T00:00:00",
                  "removal": "3000-01-01T12:12:12",
                  "depext1": "dep ext"
                },
                "mext1": 1.5
              }
            }
          }
        }
      }
    }`, 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestModelFullModel",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 2,
  "name": "my reg",
  "description": "reg instance desc",
  "documentation": "reg instance docs",
  "icon": "reg instance icon",
  "labels": {
    "reg_instance_label_1": "ril1"
  },
  "createdat": "2025-01-01T12:00:00Z",
  "modifiedat": "2025-01-02T12:00:00Z",
  "regext1": "reg instance ext1",

  "model": {
    "description": "reg desc",
    "documentation": "reg doc",
    "labels": {
      "reg_model_label_1": "rml1"
    },
    "attributes": {
      "specversion": {
        "name": "specversion",
        "type": "string",
        "readonly": true,
        "required": true,
        "default": "`+SPECVERSION+`"
      },
      "registryid": {
        "name": "registryid",
        "type": "string",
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
      "xid": {
        "name": "xid",
        "type": "xid",
        "readonly": true,
        "immutable": true,
        "required": true
      },
      "epoch": {
        "name": "epoch",
        "type": "uinteger",
        "readonly": true,
        "required": true
      },
      "name": {
        "name": "name",
        "type": "string"
      },
      "description": {
        "name": "description",
        "type": "string"
      },
      "documentation": {
        "name": "documentation",
        "type": "url"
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
      "createdat": {
        "name": "createdat",
        "type": "timestamp",
        "required": true
      },
      "modifiedat": {
        "name": "modifiedat",
        "type": "timestamp",
        "required": true
      },
      "regext1": {
        "name": "regext1",
        "type": "string"
      },
      "capabilities": {
        "name": "capabilities",
        "type": "object",
        "attributes": {
          "*": {
            "name": "*",
            "type": "any"
          }
        }
      },
      "model": {
        "name": "model",
        "type": "object",
        "readonly": true,
        "attributes": {
          "*": {
            "name": "*",
            "type": "any"
          }
        }
      },
      "modelsource": {
        "name": "modelsource",
        "type": "object",
        "attributes": {
          "*": {
            "name": "*",
            "type": "any"
          }
        }
      },
      "dirsurl": {
        "name": "dirsurl",
        "type": "url",
        "readonly": true,
        "immutable": true,
        "required": true
      },
      "dirscount": {
        "name": "dirscount",
        "type": "uinteger",
        "readonly": true,
        "required": true
      },
      "dirs": {
        "name": "dirs",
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
      }
    },
    "groups": {
      "dirs": {
        "plural": "dirs",
        "singular": "dir",
        "description": "group desc",
        "documentation": "group docs",
        "icon": "group icon",
        "labels": {
          "group_type_label_1": "gtl1"
        },
        "modelversion": "gmv1",
        "modelcompatiblewith": "gcw1",
        "attributes": {
          "dirid": {
            "name": "dirid",
            "type": "string",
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
          "xid": {
            "name": "xid",
            "type": "xid",
            "readonly": true,
            "immutable": true,
            "required": true
          },
          "epoch": {
            "name": "epoch",
            "type": "uinteger",
            "readonly": true,
            "required": true
          },
          "name": {
            "name": "name",
            "type": "string"
          },
          "description": {
            "name": "description",
            "type": "string"
          },
          "documentation": {
            "name": "documentation",
            "type": "url"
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
          "createdat": {
            "name": "createdat",
            "type": "timestamp",
            "required": true
          },
          "modifiedat": {
            "name": "modifiedat",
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
          "gext1": {
            "name": "gext1",
            "type": "string"
          },
          "filesurl": {
            "name": "filesurl",
            "type": "url",
            "readonly": true,
            "immutable": true,
            "required": true
          },
          "filescount": {
            "name": "filescount",
            "type": "uinteger",
            "readonly": true,
            "required": true
          },
          "files": {
            "name": "files",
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
          }
        },
        "resources": {
          "files": {
            "plural": "files",
            "singular": "file",
            "description": "resource desc",
            "documentation": "resource docs",
            "icon": "resource icon",
            "labels": {
              "resource_type_label_1": "rtl1"
            },
            "modelversion": "rmv1",
            "modelcompatiblewith": "rcw1",
            "maxversions": 5,
            "setversionid": true,
            "hasdocument": false,
            "versionmode": "manual",
            "singleversionroot": true,
            "validateformat": false,
            "validatecompatibility": false,
            "strictvalidation": false,
            "typemap": {
              "text/mine": "json"
            },
            "attributes": {
              "fileid": {
                "name": "fileid",
                "type": "string",
                "immutable": true,
                "required": true
              },
              "versionid": {
                "name": "versionid",
                "type": "string",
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
              "xid": {
                "name": "xid",
                "type": "xid",
                "readonly": true,
                "immutable": true,
                "required": true
              },
              "epoch": {
                "name": "epoch",
                "type": "uinteger",
                "readonly": true,
                "required": true
              },
              "name": {
                "name": "name",
                "type": "string"
              },
              "isdefault": {
                "name": "isdefault",
                "type": "boolean",
                "readonly": true,
                "required": true,
                "default": false
              },
              "description": {
                "name": "description",
                "type": "string"
              },
              "documentation": {
                "name": "documentation",
                "type": "url"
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
              "createdat": {
                "name": "createdat",
                "type": "timestamp",
                "required": true
              },
              "modifiedat": {
                "name": "modifiedat",
                "type": "timestamp",
                "required": true
              },
              "ancestorid": {
                "name": "ancestorid",
                "type": "string",
                "required": true
              },
              "contenttype": {
                "name": "contenttype",
                "type": "string"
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
              "vext1": {
                "name": "vext1",
                "type": "boolean"
              },
              "documenturl": {
                "name": "documenturl",
                "type": "string",
                "readonly": true,
                "immutable": true
              }
            },
            "resourceattributes": {
              "fileid": {
                "name": "fileid",
                "type": "string",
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
              "xid": {
                "name": "xid",
                "type": "xid",
                "readonly": true,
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
              "versionsurl": {
                "name": "versionsurl",
                "type": "url",
                "readonly": true,
                "immutable": true,
                "required": true
              },
              "versionscount": {
                "name": "versionscount",
                "type": "uinteger",
                "readonly": true,
                "required": true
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
              }
            },
            "metaattributes": {
              "fileid": {
                "name": "fileid",
                "type": "string",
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
              "xid": {
                "name": "xid",
                "type": "xid",
                "readonly": true,
                "immutable": true,
                "required": true
              },
              "xref": {
                "name": "xref",
                "type": "url"
              },
              "epoch": {
                "name": "epoch",
                "type": "uinteger",
                "readonly": true,
                "required": true
              },
              "labels": {
                "name": "labels",
                "type": "map",
                "item": {
                  "type": "string"
                }
              },
              "createdat": {
                "name": "createdat",
                "type": "timestamp",
                "required": true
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
              "mext1": {
                "name": "mext1",
                "type": "decimal"
              },
              "defaultversionid": {
                "name": "defaultversionid",
                "type": "string",
                "required": true
              },
              "defaultversionurl": {
                "name": "defaultversionurl",
                "type": "url",
                "readonly": true,
                "required": true
              },
              "defaultversionsticky": {
                "name": "defaultversionsticky",
                "type": "boolean",
                "required": true,
                "default": false
              }
            }
          }
        }
      }
    }
  },

  "dirs": {
    "d1": {
      "dirid": "d1",
      "self": "http://localhost:8181/dirs/d1",
      "xid": "/dirs/d1",
      "epoch": 1,
      "name": "d1 name",
      "description": "d1 desc",
      "documentation": "d1 docs",
      "icon": "d1 icon",
      "labels": {
        "d1-label": "dl1"
      },
      "createdat": "2026-01-01T12:01:01Z",
      "modifiedat": "2026-01-02T12:02:02Z",
      "gext1": "d1 ext 1",

      "files": {
        "f1": {
          "fileid": "f1",
          "versionid": "v1",
          "self": "http://localhost:8181/dirs/d1/files/f1",
          "xid": "/dirs/d1/files/f1",
          "epoch": 1,
          "name": "v1 name",
          "isdefault": true,
          "description": "v1 desc",
          "documentation": "v1 docs",
          "icon": "v1 icon",
          "labels": {
            "v1-label": "v1l"
          },
          "createdat": "2027-01-03T12:03:03Z",
          "modifiedat": "2027-01-03T12:03:04Z",
          "ancestorid": "v1",
          "contenttype": "text/text",
          "vext1": false,

          "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",
          "meta": {
            "fileid": "f1",
            "self": "http://localhost:8181/dirs/d1/files/f1/meta",
            "xid": "/dirs/d1/files/f1/meta",
            "epoch": 1,
            "createdat": "2027-01-04T12:04:03Z",
            "modifiedat": "2027-01-04T12:04:04Z",
            "readonly": false,
            "compatibility": "forward",
            "deprecated": {
              "effective": "2000-01-01T00:00:00Z",
              "removal": "3000-01-01T12:12:12Z",
              "alternative": "alt url",
              "documentation": "dep docs",
              "depext1": "dep ext"
            },
            "mext1": 1.5,

            "defaultversionid": "v1",
            "defaultversionurl": "http://localhost:8181/dirs/d1/files/f1/versions/v1",
            "defaultversionsticky": false
          },

          "versions": {
            "v1": {
              "fileid": "f1",
              "versionid": "v1",
              "self": "http://localhost:8181/dirs/d1/files/f1/versions/v1",
              "xid": "/dirs/d1/files/f1/versions/v1",
              "epoch": 1,
              "name": "v1 name",
              "isdefault": true,
              "description": "v1 desc",
              "documentation": "v1 docs",
              "icon": "v1 icon",
              "labels": {
                "v1-label": "v1l"
              },
              "createdat": "2027-01-03T12:03:03Z",
              "modifiedat": "2027-01-03T12:03:04Z",
              "ancestorid": "v1",
              "contenttype": "text/text",
              "vext1": false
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
`, NOMASK_TS)

}

func TestModelNoResAttrExts(t *testing.T) {
	reg := NewRegistry("TestModelNoResAttrExts")
	defer PassDeleteReg(t, reg)

	XHTTP(t, reg, "PUT", "/modelsource", `{
      "groups": {
        "dirs": {
          "singular": "dir",
          "resources": {
            "files": {
              "singular": "file",
              "resourceattributes": {
                "xid": {
                  "type": "xid",
                  "required": true,
                  "readonly": true
                },
                "myext": {
                  "type": "string"
                }
              }
            }
          }
        }
      }
}`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: extension attributes are not allowed in \"resourceattributes\": myext.",
  "subject": "/model",
  "args": {
    "error_detail": "extension attributes are not allowed in \"resourceattributes\": myext"
  },
  "txid": "xxx",
  "source": "e4e59b8a76c4:registry:shared_model:2344"
}
`)

	XHTTP(t, reg, "PUT", "/modelsource", `{
      "groups": {
        "dirs": {
          "singular": "dir",
          "resources": {
            "files": {
              "singular": "file",
              "resourceattributes": {
                "myext2": { "type": "string" },
                "xid": {
                  "type": "xid",
                  "required": true,
                  "readonly": true
                },
                "myext1": { "type": "string" }
              }
            }
          }
        }
      }
}`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: extension attributes are not allowed in \"resourceattributes\": myext1,myext2.",
  "subject": "/model",
  "args": {
    "error_detail": "extension attributes are not allowed in \"resourceattributes\": myext1,myext2"
  },
  "txid": "xxx",
  "source": "e4e59b8a76c4:registry:shared_model:2344"
}
`)
}

func TestModelUpdateSingular(t *testing.T) {
	reg := NewRegistry("TestModelUpdateSingular")
	defer PassDeleteReg(t, reg)

	model := `{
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

	XHTTP(t, reg, "PUT", "/modelsource", `{
      "groups": {
        "dirs": {
          "singular": "foo",
          "resources": {
            "files": {
              "singular": "file"
            }
          }
        }
      }
}`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: changing the singular name of Group \"dirs\" is not allowed.",
  "subject": "/model",
  "args": {
    "error_detail": "changing the singular name of Group \"dirs\" is not allowed"
  },
  "txid": "xxx",
  "source": "e4e59b8a76c4:registry:model:217"
}
`)

	XHTTP(t, reg, "PUT", "/modelsource", `{
      "groups": {
        "dirs": {
          "singular": "dir",
          "resources": {
            "files": {
              "singular": "foo"
            }
          }
        }
      }
}`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: changing the singular name of Resource \"files\" is not allowed.",
  "subject": "/model",
  "args": {
    "error_detail": "changing the singular name of Resource \"files\" is not allowed"
  },
  "txid": "xxx",
  "source": "e4e59b8a76c4:registry:model:228"
}
`)

}

func TestModelSourceDelete(t *testing.T) {
	reg := NewRegistry("TestModelSourceDelete")
	defer PassDeleteReg(t, reg)

	modelWithDirs := `{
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

	// epoch: NewRegistry=1
	// ---- PUT /modelsource {} ----
	// epoch: PUT /modelsource=2
	XHTTP(t, reg, "PUT", "/modelsource", modelWithDirs, 200,
		modelWithDirs+"\n")
	XHTTP(t, reg, "GET", "/modelsource", ``, 200, modelWithDirs+"\n")

	// epoch: PUT /modelsource=3
	XHTTP(t, reg, "PUT", "/modelsource", `{}`, 200, "{}\n")
	XHTTP(t, reg, "GET", "/modelsource", ``, 200, "{}\n")

	// ---- PUT /modelsource null ----
	// epoch: PUT /modelsource=4
	XHTTP(t, reg, "PUT", "/modelsource", modelWithDirs, 200,
		modelWithDirs+"\n")
	// epoch: PUT /modelsource null=5
	XHTTP(t, reg, "PUT", "/modelsource", `null`, 200, "{}\n")
	XHTTP(t, reg, "GET", "/modelsource", ``, 200, "{}\n")

	// ---- PUT / {"modelsource": {}} ----
	// epoch: PUT /modelsource=6
	XHTTP(t, reg, "PUT", "/modelsource", modelWithDirs, 200,
		modelWithDirs+"\n")
	// epoch: PUT /=7
	XHTTP(t, reg, "PUT", "/", `{"modelsource": {}}`, 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestModelSourceDelete",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 7,
  "createdat": "2024-01-01T12:00:01Z",
  "modifiedat": "2024-01-01T12:00:02Z"
}
`)
	XHTTP(t, reg, "GET", "/modelsource", ``, 200, "{}\n")

	// ---- PUT / {"modelsource": null} ----
	// epoch: PUT /modelsource=8
	XHTTP(t, reg, "PUT", "/modelsource", modelWithDirs, 200,
		modelWithDirs+"\n")
	// epoch: PUT /=9
	XHTTP(t, reg, "PUT", "/", `{"modelsource": null}`, 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestModelSourceDelete",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 9,
  "createdat": "2024-01-01T12:00:01Z",
  "modifiedat": "2024-01-01T12:00:02Z"
}
`)
	XHTTP(t, reg, "GET", "/modelsource", ``, 200, "{}\n")

	// ---- PATCH / {"modelsource": {}} ----
	// epoch: PUT /modelsource=10
	XHTTP(t, reg, "PUT", "/modelsource", modelWithDirs, 200,
		modelWithDirs+"\n")
	// epoch: PATCH /=11
	XHTTP(t, reg, "PATCH", "/", `{"modelsource": {}}`, 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestModelSourceDelete",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 11,
  "createdat": "2024-01-01T12:00:01Z",
  "modifiedat": "2024-01-01T12:00:02Z"
}
`)
	XHTTP(t, reg, "GET", "/modelsource", ``, 200, "{}\n")

	// ---- PATCH / {"modelsource": null} ----
	// epoch: PUT /modelsource=12
	XHTTP(t, reg, "PUT", "/modelsource", modelWithDirs, 200,
		modelWithDirs+"\n")
	// epoch: PATCH /=13
	XHTTP(t, reg, "PATCH", "/", `{"modelsource": null}`, 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestModelSourceDelete",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 13,
  "createdat": "2024-01-01T12:00:01Z",
  "modifiedat": "2024-01-01T12:00:02Z"
}
`)
	XHTTP(t, reg, "GET", "/modelsource", ``, 200, "{}\n")
}

// TestModelSourceSpecCompliance tests spec-required behaviors for modelsource:
//   - empty modelsource = {} not ""
//   - missing body = error
//   - Absent modelsource in PUT / MUST NOT change the model
//   - Absent modelsource in PATCH / MUST NOT change the model
//   - ?inline=* MUST NOT include modelsource
//   - ?inline=modelsource MUST include modelsource
func TestModelSourceSpecCompliance(t *testing.T) {
	reg := NewRegistry("TestModelSourceSpecCompliance")
	defer PassDeleteReg(t, reg)

	// Empty modelsource
	XHTTP(t, reg, "GET", "/modelsource", ``, 200, "{}\n")

	// Test missing body
	XHTTP(t, reg, "PUT", "/modelsource", ``, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/http.md#missing_body",
  "title": "For \"/modelsource\", the request is missing an HTTP body - try '{}'.",
  "subject": "/modelsource",
  "txid": "xxx",
  "source": "dc6f67fbba78:registry:httpStuff:1928"
}
`)

	modelWithDirs := `{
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

	// epoch: NewRegistry=1, PUT /modelsource=2
	XHTTP(t, reg, "PUT", "/modelsource", modelWithDirs, 200,
		modelWithDirs+"\n")

	// ---- PUT / without modelsource → model MUST be unchanged ----
	// epoch: PUT /=3
	XHTTP(t, reg, "PUT", "/", `{
  "registryid": "TestModelSourceSpecCompliance"
}`, 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestModelSourceSpecCompliance",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 3,
  "createdat": "2024-01-01T12:00:01Z",
  "modifiedat": "2024-01-01T12:00:02Z",

  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 0
}
`)
	// Model must still be intact after PUT without modelsource.
	XHTTP(t, reg, "GET", "/modelsource", ``, 200, modelWithDirs+"\n")

	// ---- PATCH / without modelsource → model MUST be unchanged ----
	// epoch: PATCH /=4
	XHTTP(t, reg, "PATCH", "/", `{}`, 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestModelSourceSpecCompliance",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 4,
  "createdat": "2024-01-01T12:00:01Z",
  "modifiedat": "2024-01-01T12:00:02Z",

  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 0
}
`)
	// Model must still be intact after PATCH without modelsource.
	XHTTP(t, reg, "GET", "/modelsource", ``, 200, modelWithDirs+"\n")

	// ---- ?inline=* MUST NOT include modelsource ----
	// Per spec: modelsource MUST only appear when explicitly requested.
	// epoch: GET doesn't increment (still 4)
	XHTTP(t, reg, "GET", "/?inline=*", ``, 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestModelSourceSpecCompliance",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 4,
  "createdat": "2024-01-01T12:00:01Z",
  "modifiedat": "2024-01-01T12:00:02Z",

  "dirs": {},
  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 0
}
`)

	// ---- ?inline=modelsource MUST include modelsource ----
	// Explicit inline of modelsource must show it in the response.
	// epoch: GET doesn't increment (still 4)
	XHTTP(t, reg, "GET", "/?inline=modelsource", ``, 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestModelSourceSpecCompliance",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 4,
  "createdat": "2024-01-01T12:00:01Z",
  "modifiedat": "2024-01-01T12:00:02Z",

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

  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 0
}
`)
}

// TestModelSourcePatchReplacement tests that PATCH / with modelsource does
// full replacement, not merge. Per spec: modelsource is never merged, always
// replaced entirely.
func TestModelSourcePatchReplacement(t *testing.T) {
	reg := NewRegistry("TestModelSourcePatchReplacement")
	defer PassDeleteReg(t, reg)

	// ---- Test 1: PATCH replaces entire model (dirs → foos) ----
	// Start with dirs/files model
	// epoch: NewRegistry=1, PUT /modelsource=2
	XHTTP(t, reg, "PUT", "/modelsource", `{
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
}`, 200, `{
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
}
`)

	// Verify dirs is in the model
	res := XHTTP(t, reg, "GET", "/?inline=model", "", 200, "*")
	XCheck(t, strings.Contains(res.body, `"dirs"`), "Model should contain 'dirs' group")
	XCheck(t, strings.Contains(res.body, `"files"`), "Model should contain 'files' resource")
	XCheck(t, !strings.Contains(res.body, `"foos"`), "Model should NOT contain 'foos' group yet")

	// PATCH with completely different model (foos) - should replace, not merge
	// epoch: PATCH /=3
	XHTTP(t, reg, "PATCH", "/", `{
  "modelsource": {
    "groups": {
      "foos": {
        "singular": "foo"
      }
    }
  }
}`, 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestModelSourcePatchReplacement",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 3,
  "createdat": "2024-01-01T12:00:01Z",
  "modifiedat": "2024-01-01T12:00:02Z",

  "foosurl": "http://localhost:8181/foos",
  "fooscount": 0
}
`)

	// Verify: dirs is GONE from model, only foos remains
	res = XHTTP(t, reg, "GET", "/?inline=model", "", 200, "*")
	XCheck(t, !strings.Contains(res.body, `"dirs"`), "Model should NOT contain 'dirs' group anymore")
	XCheck(t, !strings.Contains(res.body, `"files"`), "Model should NOT contain 'files' resource anymore")
	XCheck(t, strings.Contains(res.body, `"foos"`), "Model should contain 'foos' group")

	// ---- Test 2: PATCH reuses group, adds new resource ----
	// Reset: Start with dirs/files
	// epoch: PUT /modelsource=4
	XHTTP(t, reg, "PUT", "/modelsource", `{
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
}`, 200, `{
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
}
`)

	// PATCH with dirs/files AND dirs/data - should have both
	// epoch: PATCH /=5
	XHTTP(t, reg, "PATCH", "/", `{
  "modelsource": {
    "groups": {
      "dirs": {
        "singular": "dir",
        "resources": {
          "files": {
            "singular": "file"
          },
          "data": {
            "singular": "datum"
          }
        }
      }
    }
  }
}`, 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestModelSourcePatchReplacement",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 5,
  "createdat": "2024-01-01T12:00:01Z",
  "modifiedat": "2024-01-01T12:00:02Z",

  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 0
}
`)

	// Verify: dirs now has BOTH files and data in the model
	res = XHTTP(t, reg, "GET", "/?inline=model", "", 200, "*")
	XCheck(t, strings.Contains(res.body, `"dirs"`), "Model should contain 'dirs' group")
	XCheck(t, strings.Contains(res.body, `"files"`), "Model should contain 'files' resource")
	XCheck(t, strings.Contains(res.body, `"data"`), "Model should contain 'data' resource")

	// ---- Test 3: PATCH reuses group, replaces all resources ----
	// PATCH with dirs/data only (no files) - files should be gone
	// epoch: PATCH /=6
	XHTTP(t, reg, "PATCH", "/", `{
  "modelsource": {
    "groups": {
      "dirs": {
        "singular": "dir",
        "resources": {
          "data": {
            "singular": "datum"
          }
        }
      }
    }
  }
}`, 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestModelSourcePatchReplacement",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 6,
  "createdat": "2024-01-01T12:00:01Z",
  "modifiedat": "2024-01-01T12:00:02Z",

  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 0
}
`)

	// Verify: files is GONE from model, only data remains
	res = XHTTP(t, reg, "GET", "/?inline=model", "", 200, "*")
	XCheck(t, strings.Contains(res.body, `"dirs"`), "Model should contain 'dirs' group")
	XCheck(t, !strings.Contains(res.body, `"files"`), "Model should NOT contain 'files' resource anymore")
	XCheck(t, strings.Contains(res.body, `"data"`), "Model should contain 'data' resource")

	// ---- Test 4: PATCH removes all resources from group ----
	// PATCH with dirs but no resources
	// epoch: PATCH /=7
	XHTTP(t, reg, "PATCH", "/", `{
  "modelsource": {
    "groups": {
      "dirs": {
        "singular": "dir"
      }
    }
  }
}`, 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestModelSourcePatchReplacement",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 7,
  "createdat": "2024-01-01T12:00:01Z",
  "modifiedat": "2024-01-01T12:00:02Z",

  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 0
}
`)

	// Verify: dirs exists but has NO resources in the model
	res = XHTTP(t, reg, "GET", "/?inline=model", "", 200, "*")
	XCheck(t, strings.Contains(res.body, `"dirs"`), "Model should contain 'dirs' group")
	XCheck(t, !strings.Contains(res.body, `"files"`), "Model should NOT contain 'files' resource")
	XCheck(t, !strings.Contains(res.body, `"data"`), "Model should NOT contain 'data' resource")

	// ---- Test 5: PATCH removes entire group ----
	// Start with dirs AND foos
	// epoch: PUT /modelsource=8
	XHTTP(t, reg, "PUT", "/modelsource", `{
  "groups": {
    "dirs": {
      "singular": "dir",
      "resources": {
        "files": {
          "singular": "file"
        }
      }
    },
    "foos": {
      "singular": "foo"
    }
  }
}`, 200, `{
  "groups": {
    "dirs": {
      "singular": "dir",
      "resources": {
        "files": {
          "singular": "file"
        }
      }
    },
    "foos": {
      "singular": "foo"
    }
  }
}
`)

	// PATCH with only foos (no dirs) - dirs should be gone
	// epoch: PATCH /=9
	XHTTP(t, reg, "PATCH", "/", `{
  "modelsource": {
    "groups": {
      "foos": {
        "singular": "foo"
      }
    }
  }
}`, 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestModelSourcePatchReplacement",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 9,
  "createdat": "2024-01-01T12:00:01Z",
  "modifiedat": "2024-01-01T12:00:02Z",

  "foosurl": "http://localhost:8181/foos",
  "fooscount": 0
}
`)

	// Verify: dirs is GONE from model, only foos remains
	res = XHTTP(t, reg, "GET", "/?inline=model", "", 200, "*")
	XCheck(t, !strings.Contains(res.body, `"dirs"`), "Model should NOT contain 'dirs' group anymore")
	XCheck(t, !strings.Contains(res.body, `"files"`), "Model should NOT contain 'files' resource anymore")
	XCheck(t, strings.Contains(res.body, `"foos"`), "Model should contain 'foos' group")
}

func TestModelHasDocumentValidation(t *testing.T) {
	reg := NewRegistry("TestModelHasDocumentValidation")
	defer PassDeleteReg(t, reg)

	// Test 1: Create model with hasdocument=true, add resource with document
	XHTTP(t, reg, "PUT", "/modelsource", `{
  "groups": {
    "dirs": {
      "singular": "dir",
      "plural": "dirs",
      "resources": {
        "files": {
          "singular": "file",
          "plural": "files",
          "hasdocument": true
        }
      }
    }
  }
}`, 200, `{
  "groups": {
    "dirs": {
      "singular": "dir",
      "plural": "dirs",
      "resources": {
        "files": {
          "singular": "file",
          "plural": "files",
          "hasdocument": true
        }
      }
    }
  }
}
`)

	// Create a file with document content
	XHTTP(t, reg, "PUT", "/dirs/d1/files/f1", `hello world`, 201, `hello world`)

	// Test 2: Try to change model to hasdocument=false via PUT /modelsource - should FAIL
	XHTTP(t, reg, "PUT", "/modelsource", `{
  "groups": {
    "dirs": {
      "singular": "dir",
      "plural": "dirs",
      "resources": {
        "files": {
          "singular": "file",
          "plural": "files",
          "hasdocument": false
        }
      }
    }
  }
}`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#hasdocument_violation",
  "title": "The request would cause Version \"/dirs/d1/files/f1/versions/1\" to be non-compliant. The model definition of \"files\" has \"hasdocument\" set to \"false\" but this Version has document content.",
  "subject": "/dirs/d1/files/f1/versions/1",
  "args": {
    "plural": "files"
  },
  "txid": "xxx",
  "source": "4a51b174cf4e:registry:resource:1318"
}
`)

	// Test 3: Try to change model to hasdocument=false via PUT / with modelsource - should FAIL
	XHTTP(t, reg, "PUT", "/", `{
  "modelsource": {
    "groups": {
      "dirs": {
        "singular": "dir",
        "plural": "dirs",
        "resources": {
          "files": {
            "singular": "file",
            "plural": "files",
            "hasdocument": false
          }
        }
      }
    }
  }
}`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#hasdocument_violation",
  "title": "The request would cause Version \"/dirs/d1/files/f1/versions/1\" to be non-compliant. The model definition of \"files\" has \"hasdocument\" set to \"false\" but this Version has document content.",
  "subject": "/dirs/d1/files/f1/versions/1",
  "args": {
    "plural": "files"
  },
  "txid": "xxx",
  "source": "4a51b174cf4e:registry:resource:1318"
}
`)

	// Test 4: Try to change model to hasdocument=false via PATCH / with modelsource - should FAIL
	XHTTP(t, reg, "PATCH", "/", `{
  "modelsource": {
    "groups": {
      "dirs": {
        "singular": "dir",
        "plural": "dirs",
        "resources": {
          "files": {
            "singular": "file",
            "plural": "files",
            "hasdocument": false
          }
        }
      }
    }
  }
}`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#hasdocument_violation",
  "title": "The request would cause Version \"/dirs/d1/files/f1/versions/1\" to be non-compliant. The model definition of \"files\" has \"hasdocument\" set to \"false\" but this Version has document content.",
  "subject": "/dirs/d1/files/f1/versions/1",
  "args": {
    "plural": "files"
  },
  "txid": "xxx",
  "source": "4a51b174cf4e:registry:resource:1318"
}
`)

	// Test 5: Change model but KEEP hasdocument=true (change description) - should SUCCEED
	XHTTP(t, reg, "PUT", "/modelsource", `{
  "groups": {
    "dirs": {
      "singular": "dir",
      "plural": "dirs",
      "resources": {
        "files": {
          "singular": "file",
          "plural": "files",
          "description": "A collection of files",
          "hasdocument": true
        }
      }
    }
  }
}`, 200, `{
  "groups": {
    "dirs": {
      "singular": "dir",
      "plural": "dirs",
      "resources": {
        "files": {
          "singular": "file",
          "plural": "files",
          "description": "A collection of files",
          "hasdocument": true
        }
      }
    }
  }
}
`)

	// Test 6: Delete the document content, then change model to hasdocument=false - should SUCCEED
	XHTTP(t, reg, "DELETE", "/dirs/d1/files/f1", "", 204, "")

	XHTTP(t, reg, "PUT", "/modelsource", `{
  "groups": {
    "dirs": {
      "singular": "dir",
      "plural": "dirs",
      "resources": {
        "files": {
          "singular": "file",
          "plural": "files",
          "hasdocument": false
        }
      }
    }
  }
}`, 200, `{
  "groups": {
    "dirs": {
      "singular": "dir",
      "plural": "dirs",
      "resources": {
        "files": {
          "singular": "file",
          "plural": "files",
          "hasdocument": false
        }
      }
    }
  }
}
`)

	// Test 7: Create a resource with file attribute (document inline), try to change to hasdocument=false - should FAIL
	XHTTP(t, reg, "PUT", "/modelsource", `{
  "groups": {
    "dirs": {
      "singular": "dir",
      "plural": "dirs",
      "resources": {
        "files": {
          "singular": "file",
          "plural": "files",
          "hasdocument": true
        }
      }
    }
  }
}`, 200, `{
  "groups": {
    "dirs": {
      "singular": "dir",
      "plural": "dirs",
      "resources": {
        "files": {
          "singular": "file",
          "plural": "files",
          "hasdocument": true
        }
      }
    }
  }
}
`)

	XHTTP(t, reg, "PUT", "/dirs/d2/files/f2$details", `{
  "file": "This is some document content"
}`, 201, `{
  "fileid": "f2",
  "versionid": "1",
  "self": "http://localhost:8181/dirs/d2/files/f2$details",
  "xid": "/dirs/d2/files/f2",
  "epoch": 1,
  "isdefault": true,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
  "ancestorid": "1",
  "contenttype": "application/json",

  "documenturl": "http://localhost:8181/dirs/d2/files/f2",

  "metaurl": "http://localhost:8181/dirs/d2/files/f2/meta",

  "versionsurl": "http://localhost:8181/dirs/d2/files/f2/versions",
  "versionscount": 1
}
`)

	XHTTP(t, reg, "PUT", "/modelsource", `{
  "groups": {
    "dirs": {
      "singular": "dir",
      "plural": "dirs",
      "resources": {
        "files": {
          "singular": "file",
          "plural": "files",
          "hasdocument": false
        }
      }
    }
  }
}`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#hasdocument_violation",
  "title": "The request would cause Version \"/dirs/d2/files/f2/versions/1\" to be non-compliant. The model definition of \"files\" has \"hasdocument\" set to \"false\" but this Version has document content.",
  "subject": "/dirs/d2/files/f2/versions/1",
  "args": {
    "plural": "files"
  },
  "txid": "xxx",
  "source": "4a51b174cf4e:registry:resource:1318"
}
`)

	// Test 8: Create a resource with fileurl attribute (a reference, not
	// actual document content), try to change to hasdocument=false. This
	// should FAIL, but not because of hasdocument_violation - "fileurl" is
	// only a reserved attribute name when hasdocument=true, so once the
	// model changes to hasdocument=false the (undefined) "fileurl" simply
	// becomes an unrecognized attribute like any other, and the generic
	// attribute validator already correctly rejects it.
	// First, clean up from previous tests
	XHTTP(t, reg, "DELETE", "/dirs/d1", "", 204, "")
	XHTTP(t, reg, "DELETE", "/dirs/d2", "", 204, "")

	XHTTP(t, reg, "PUT", "/modelsource", `{
  "groups": {
    "dirs": {
      "singular": "dir",
      "plural": "dirs",
      "resources": {
        "files": {
          "singular": "file",
          "plural": "files",
          "hasdocument": true
        }
      }
    }
  }
}`, 200, `{
  "groups": {
    "dirs": {
      "singular": "dir",
      "plural": "dirs",
      "resources": {
        "files": {
          "singular": "file",
          "plural": "files",
          "hasdocument": true
        }
      }
    }
  }
}
`)

	XHTTP(t, reg, "PUT", "/dirs/d3", `{}`, 201, `{
  "dirid": "d3",
  "self": "http://localhost:8181/dirs/d3",
  "xid": "/dirs/d3",
  "epoch": 1,
  "createdat": "2026-05-26T18:12:11.913710425Z",
  "modifiedat": "2026-05-26T18:12:11.913710425Z",

  "filesurl": "http://localhost:8181/dirs/d3/files",
  "filescount": 0
}
`)

	XHTTP(t, reg, "PUT", "/dirs/d3/files/f3/versions/1$details", `{
  "fileurl": "http://example.com/somefile.txt"
}`, 201, `{
  "fileid": "f3",
  "versionid": "1",
  "self": "http://localhost:8181/dirs/d3/files/f3/versions/1$details",
  "xid": "/dirs/d3/files/f3/versions/1",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2026-05-26T18:14:26.813463329Z",
  "modifiedat": "2026-05-26T18:14:26.813463329Z",
  "ancestorid": "1",

  "fileurl": "http://example.com/somefile.txt",
  "documenturl": "http://example.com/somefile.txt"
}
`)

	XHTTP(t, reg, "PUT", "/modelsource", `{
  "groups": {
    "dirs": {
      "singular": "dir",
      "plural": "dirs",
      "resources": {
        "files": {
          "singular": "file",
          "plural": "files",
          "hasdocument": false
        }
      }
    }
  }
}`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#unknown_attribute",
  "title": "An unknown attribute (fileurl) was specified for \"/dirs/d3/files/f3/versions/1\".",
  "subject": "/dirs/d3/files/f3/versions/1",
  "args": {
    "name": "fileurl"
  },
  "txid": "xxx",
  "source": "xxx"
}
`)
	model := `{
  "groups": {
    "dirs": {
      "singular": "dir",
      "plural": "dirs",
      "resources": {
        "files": {
          "singular": "file",
          "plural": "files",
          "hasdocument": false,
          "attributes": {
            "*": {
              "type": "any"
            }
          }
        }
      }
    }
  }
}`
	XHTTP(t, reg, "PUT", "/modelsource", model, 200, model+"\n")

	// Test 9: Create a resource with fileproxyurl attribute (a reference,
	// not actual document content), try to change to hasdocument=false.
	// Same reasoning as Test 8 - "fileproxyurl" is only reserved when
	// hasdocument=true, so this becomes a plain unknown_attribute once
	// hasdocument=false, not a hasdocument_violation.
	// First, clean up from previous tests
	XHTTP(t, reg, "DELETE", "/dirs/d3", "", 204, "")

	XHTTP(t, reg, "PUT", "/modelsource", `{
  "groups": {
    "dirs": {
      "singular": "dir",
      "plural": "dirs",
      "resources": {
        "files": {
          "singular": "file",
          "plural": "files",
          "hasdocument": true
        }
      }
    }
  }
}`, 200, `{
  "groups": {
    "dirs": {
      "singular": "dir",
      "plural": "dirs",
      "resources": {
        "files": {
          "singular": "file",
          "plural": "files",
          "hasdocument": true
        }
      }
    }
  }
}
`)

	XHTTP(t, reg, "PUT", "/dirs/d4", `{}`, 201, `{
  "dirid": "d4",
  "self": "http://localhost:8181/dirs/d4",
  "xid": "/dirs/d4",
  "epoch": 1,
  "createdat": "2026-05-26T18:12:11.913710425Z",
  "modifiedat": "2026-05-26T18:12:11.913710425Z",

  "filesurl": "http://localhost:8181/dirs/d4/files",
  "filescount": 0
}
`)

	XHTTP(t, reg, "PUT", "/dirs/d4/files/f4/versions/1$details", `{
  "fileproxyurl": "http://example.com/proxy/doc.txt"
}`, 201, `{
  "fileid": "f4",
  "versionid": "1",
  "self": "http://localhost:8181/dirs/d4/files/f4/versions/1$details",
  "xid": "/dirs/d4/files/f4/versions/1",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2026-05-26T18:14:26.813463329Z",
  "modifiedat": "2026-05-26T18:14:26.813463329Z",
  "ancestorid": "1",

  "fileproxyurl": "http://example.com/proxy/doc.txt",
  "documenturl": "http://localhost:8181/dirs/d4/files/f4/versions/1"
}
`)

	XHTTP(t, reg, "PUT", "/modelsource", `{
  "groups": {
    "dirs": {
      "singular": "dir",
      "plural": "dirs",
      "resources": {
        "files": {
          "singular": "file",
          "plural": "files",
          "hasdocument": false
        }
      }
    }
  }
}`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#unknown_attribute",
  "title": "An unknown attribute (fileproxyurl) was specified for \"/dirs/d4/files/f4/versions/1\".",
  "subject": "/dirs/d4/files/f4/versions/1",
  "args": {
    "name": "fileproxyurl"
  },
  "txid": "xxx",
  "source": "xxx"
}
`)

	model = `{
  "groups": {
    "dirs": {
      "singular": "dir",
      "plural": "dirs",
      "resources": {
        "files": {
          "singular": "file",
          "plural": "files",
          "hasdocument": false,
          "attributes": {
            "*": {
              "type": "any"
            }
          }
        }
      }
    }
  }
}`

	// But when there's a "*" extension, then it's ok
	XHTTP(t, reg, "PUT", "/modelsource", model, 200, model+"\n")

}

func TestModelStrictEnum(t *testing.T) {
	reg := NewRegistry("TestModelStrictEnum")
	defer PassDeleteReg(t, reg)

	XHTTP(t, reg, "PUT", "/modelsource", `{
      "groups": {
        "dirs": {
          "singular": "dir",
          "resources": {
            "files": {
              "singular": "file",
              "metaattributes": {
                "compatibility": {
                  "type": "string",
                  "enum": [ "backward" ],
                  "strict": false
                }
              }
            }
          }
        }
      }
    }`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: \"model.compatibility\" must have \"strict\" set to \"true\".",
  "subject": "/model",
  "args": {
    "error_detail": "\"model.compatibility\" must have \"strict\" set to \"true\""
  },
  "txid": "xxx",
  "source": "9263661f51d9:registry:shared_model:1743"
}
`)

	XHTTP(t, reg, "PUT", "/modelsource", `{
      "groups": {
        "dirs": {
          "singular": "dir",
          "resources": {
            "files": {
              "singular": "file",
              "metaattributes": {
                "compatibility": {
                  "type": "string",
                  "enum": [ "foo" ],
                  "strict": true
                }
              }
            }
          }
        }
      }
    }`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: \"model.compatibility\" has an \"enum\" val (foo) that isn't allowed. Must be one of: backward, backward_transitive, forward, forward_transitive, full, full_transitive.",
  "subject": "/model",
  "args": {
    "error_detail": "\"model.compatibility\" has an \"enum\" val (foo) that isn't allowed. Must be one of: backward, backward_transitive, forward, forward_transitive, full, full_transitive"
  },
  "txid": "xxx",
  "source": "9263661f51d9:registry:shared_model:1779"
}
`)
}

// TestModelDeleteBlocksOnLiveData verifies that a model update is
// rejected - instead of silently deleting data - if it would drop a
// Group or Resource type that still has live entities. The user must
// explicitly delete those entities first.
func TestModelDeleteBlocksOnLiveData(t *testing.T) {
	reg := NewRegistry("TestModelDeleteBlocksOnLiveData")
	defer PassDeleteReg(t, reg)

	// Scenario A: removing a Resource type ("files") while it still has a
	// live instance should FAIL, and the existing data must be untouched.
	XHTTP(t, reg, "PUT", "/modelsource", MODEL_DIRS, 200, MODEL_DIRS+"\n")
	XHTTP(t, reg, "PUT", "/dirs/d1/files/f1", "hello", 201, "*")

	modelNoFiles := `{
  "groups": {
    "dirs": {
      "singular": "dir"
    }
  }
}`
	XHTTP(t, reg, "PUT", "/modelsource", modelNoFiles, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: can't remove Resource type \"files\" from Group type \"dirs\" - it still has 1 entities. Delete them before removing the type.",
  "subject": "/model",
  "args": {
    "error_detail": "can't remove Resource type \"files\" from Group type \"dirs\" - it still has 1 entities. Delete them before removing the type"
  },
  "txid": "xxx",
  "source": "xxx"
}
`)

	// Data should still be intact - the rejected model update must not
	// have deleted anything.
	XHTTP(t, reg, "GET", "/dirs/d1/files/f1$details", "", 200, `{
  "fileid": "f1",
  "versionid": "1",
  "self": "http://localhost:8181/dirs/d1/files/f1$details",
  "xid": "/dirs/d1/files/f1",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2026-08-02T18:00:43.555444419Z",
  "modifiedat": "2026-08-02T18:00:43.555444419Z",
  "ancestorid": "1",

  "documenturl": "http://localhost:8181/dirs/d1/files/f1",

  "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
  "versionscount": 1
}
`)

	// Scenario B: removing a Group type ("extra") while it still has a
	// live instance should FAIL, and the existing data must be untouched.
	XHTTP(t, reg, "DELETE", "/dirs/d1/files/f1", "", 204, "")

	modelWithExtra := `{
  "groups": {
    "dirs": {
      "singular": "dir",
      "resources": {
        "files": {
          "singular": "file"
        }
      }
    },
    "extra": {
      "singular": "ex"
    }
  }
}
`
	XHTTP(t, reg, "PUT", "/modelsource", modelWithExtra, 200, modelWithExtra)
	XHTTP(t, reg, "PUT", "/extra/e1", "{}", 201, "*")

	XHTTP(t, reg, "PUT", "/modelsource", MODEL_DIRS, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: can't remove Group type \"extra\" from the model - it still has 1 entities. Delete them before removing the type.",
  "subject": "/model",
  "args": {
    "error_detail": "can't remove Group type \"extra\" from the model - it still has 1 entities. Delete them before removing the type"
  },
  "txid": "xxx",
  "source": "xxx"
}
`)

	XHTTP(t, reg, "GET", "/extra/e1", "", 200, `{
  "exid": "e1",
  "self": "http://localhost:8181/extra/e1",
  "xid": "/extra/e1",
  "epoch": 1,
  "createdat": "2026-08-02T18:04:16.968654205Z",
  "modifiedat": "2026-08-02T18:04:16.968654205Z"
}
`)

	// Regression: once the "extra" Group instance is actually deleted
	// first, the same model update should succeed.
	XHTTP(t, reg, "DELETE", "/extra/e1", "", 204, "")
	XHTTP(t, reg, "PUT", "/modelsource", MODEL_DIRS, 200, MODEL_DIRS+"\n")
}

// TestModelHasDocumentReservedNameCollision documents (intentional,
// non-error) behavior: the "$RESOURCE*"-derived reserved attribute names
// (<singular>, <singular>base64, <singular>url, <singular>proxyurl) are
// NOT user-overridable once "hasdocument" is "true" - just like the
// "versions"/"versionsurl"/"versionscount" collection attributes are never
// user-overridable. While "hasdocument" is "false" these names aren't
// reserved at all, so a user is free to declare "fileurl" (for example) as
// a plain attribute of any type they want. If the user then flips
// "hasdocument" to "true" while STILL declaring that same name, the spec's
// reserved definition silently takes over - it's not merged, type-checked,
// or rejected against the user's prior declaration. This is intentional,
// not a bug: it exactly mirrors how the collection attributes have always
// behaved.
func TestModelHasDocumentReservedNameCollision(t *testing.T) {
	reg := NewRegistry("TestModelHasDocumentReservedNameCollision")
	defer PassDeleteReg(t, reg)

	// While hasdocument=false, "fileurl" isn't reserved, so declaring it
	// as a plain "integer" attribute is legit.
	model := `{
  "groups": {
    "dirs": {
      "singular": "dir",
      "resources": {
        "files": {
          "singular": "file",
          "hasdocument": false,
          "attributes": {
            "fileurl": {
              "type": "integer"
            }
          }
        }
      }
    }
  }
}
`
	XHTTP(t, reg, "PUT", "/modelsource", model, 200, model)

	// Flip hasdocument to "true" while STILL declaring "fileurl" (with a
	// deliberately wrong type, to prove the point) - this succeeds, no
	// model_error, exactly like it would for a collision with "versions".
	model = `{
  "groups": {
    "dirs": {
      "singular": "dir",
      "resources": {
        "files": {
          "singular": "file",
          "hasdocument": true,
          "attributes": {
            "fileurl": {
              "type": "integer"
            }
          }
        }
      }
    }
  }
}
`
	XHTTP(t, reg, "PUT", "/modelsource", model, 200, model)
}

// TestModelHasDocumentStaleExtensionBecomesReserved confirms that a
// "hasdocument" false->true model transition is REJECTED when a Resource
// already has stale extension DATA (not a re-declared model attribute)
// under a name that becomes reserved once "hasdocument" is true
// ("<singular>", "<singular>url", "<singular>base64",
// "<singular>proxyurl"). Without this check, that pre-existing data would
// be silently reinterpreted as document content the moment the model
// changes - so the transition must fail instead, symmetric with the
// existing true->false block (checkHasDocumentViolation()), and the
// caller must explicitly clear the conflicting data first.
func TestModelHasDocumentStaleExtensionBecomesReserved(t *testing.T) {
	reg := NewRegistry("TestModelHasDocumentStaleExtensionBecomesReserved")
	defer PassDeleteReg(t, reg)

	newModelSrc := `{
  "groups": {
    "dirs": {
      "singular": "dir",
      "resources": {
        "files": {
          "singular": "file",
          "hasdocument": true
        }
      }
    }
  }
}
`

	// Establish the "dirs" group type up-front so the per-iteration DELETE
	// below has something valid to target even on the first pass.
	model := `{
  "groups": {
    "dirs": {
      "singular": "dir"
    }
  }
}
`
	XHTTP(t, reg, "PUT", "/modelsource", model, 200, model)

	for _, name := range []string{"file", "filebase64", "fileurl", "fileproxyurl"} {
		// Reset: remove any data from the previous iteration and start each
		// pass with hasdocument=false so "name" is just a legit user-declared
		// string extension attribute - nothing reserved about it yet.
		XHTTP(t, reg, "DELETE", "/dirs", "", 204, "")
		model := `{
  "groups": {
    "dirs": {
      "singular": "dir",
      "resources": {
        "files": {
          "singular": "file",
          "hasdocument": false,
          "attributes": {
            "` + name + `": {
              "type": "string"
            }
          }
        }
      }
    }
  }
}
`
		XHTTP(t, reg, "PUT", "/modelsource", model, 200, model)

		// A value is set - it's just plain extension data at this point,
		// no document semantics apply yet.
		XHTTP(t, reg, "PUT", "/dirs/d1/files/f1",
			`{ "`+name+`": "some data" }`, 201, "*")

		// Flip hasdocument to "true" WITHOUT re-declaring "name" anywhere -
		// this must be REJECTED because f1's existing data would
		// otherwise silently become the document reference/content.
		XHTTP(t, reg, "PUT", "/modelsource", newModelSrc, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#hasdocument_enable_violation",
  "title": "The request would cause Version \"/dirs/d1/files/f1/versions/1\" to be non-compliant. The Resource model is changing \"hasdocument\" to \"true\" but this Version already has data for the reserved attribute \"`+name+`\".",
  "subject": "/dirs/d1/files/f1/versions/1",
  "args": {
    "name": "`+name+`"
  },
  "txid": "xxx",
  "source": "xxx"
}
`)

		// clearing the conflicting data first must allow the
		// exact same model update to succeed afterward.
		XHTTP(t, reg, "PUT", "/dirs/d1/files/f1", `{}`, 200, "*")
		XHTTP(t, reg, "PUT", "/modelsource", newModelSrc, 200, newModelSrc)
	}
}

func TestModelAttrSerialization(t *testing.T) {
	reg := NewRegistry("TestModelAttrSerialization")
	defer PassDeleteReg(t, reg)

	src := `{
  "description": "My model",
  "documentation": "docs.com",
  "labels": {
    "l1": "v1",
    "l2": "v2"
  },
  "attributes": {
    "scalar": {
      "name": "scalar",
      "description": "attr desc",
      "type": "url",
      "enum": [
        "s1",
        "s2"
      ],
      "strict": true,
      "target": "/ignored",
      "namecharset": null,
      "matchversions": true,
      "readonly": true,
      "immutable": true,
      "required": true,
      "default": "s1",
      "ifvalues": {
        "hi": {
          "siblingattributes": {
            "subscalar": {
              "type": "integer"
            }
          }
        }
      }
    },
    "anarray": {
      "name": "anarray",
      "description": "attr desc",
      "type": "array",
      "namecharset": null,
      "readonly": true,
      "immutable": true,
      "item": {
        "type": "url",
        "enum": [
          "hi",
          "bye"
        ],
        "strict": false,
        "target": "/ignoremetoo"
      },
      "ifvalues": {
        "hi": {
          "siblingattributes": {
            "subarray": {
              "type": "integer"
            }
          }
        }
      }
    }
  }
}
`

	XHTTP(t, reg, "PUT", "/modelsource", src, 200, src)
	XHTTP(t, reg, "GET", "/model", src, 200, `{
  "description": "My model",
  "documentation": "docs.com",
  "labels": {
    "l1": "v1",
    "l2": "v2"
  },
  "attributes": {
    "specversion": {
      "name": "specversion",
      "type": "string",
      "readonly": true,
      "required": true,
      "default": "1.0-rc4"
    },
    "registryid": {
      "name": "registryid",
      "type": "string",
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
    "xid": {
      "name": "xid",
      "type": "xid",
      "readonly": true,
      "immutable": true,
      "required": true
    },
    "epoch": {
      "name": "epoch",
      "type": "uinteger",
      "readonly": true,
      "required": true
    },
    "name": {
      "name": "name",
      "type": "string"
    },
    "description": {
      "name": "description",
      "type": "string"
    },
    "documentation": {
      "name": "documentation",
      "type": "url"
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
    "createdat": {
      "name": "createdat",
      "type": "timestamp",
      "required": true
    },
    "modifiedat": {
      "name": "modifiedat",
      "type": "timestamp",
      "required": true
    },
    "anarray": {
      "name": "anarray",
      "description": "attr desc",
      "type": "array",
      "readonly": true,
      "immutable": true,
      "item": {
        "type": "url",
        "enum": [
          "hi",
          "bye"
        ],
        "strict": false,
        "target": "/ignoremetoo"
      },
      "ifvalues": {
        "hi": {
          "siblingattributes": {
            "subarray": {
              "name": "subarray",
              "type": "integer"
            }
          }
        }
      }
    },
    "scalar": {
      "name": "scalar",
      "description": "attr desc",
      "type": "url",
      "enum": [
        "s1",
        "s2"
      ],
      "strict": true,
      "target": "/ignored",
      "matchversions": true,
      "readonly": true,
      "immutable": true,
      "required": true,
      "default": "s1",
      "ifvalues": {
        "hi": {
          "siblingattributes": {
            "subscalar": {
              "name": "subscalar",
              "type": "integer"
            }
          }
        }
      }
    },
    "capabilities": {
      "name": "capabilities",
      "type": "object",
      "attributes": {
        "*": {
          "name": "*",
          "type": "any"
        }
      }
    },
    "model": {
      "name": "model",
      "type": "object",
      "readonly": true,
      "attributes": {
        "*": {
          "name": "*",
          "type": "any"
        }
      }
    },
    "modelsource": {
      "name": "modelsource",
      "type": "object",
      "attributes": {
        "*": {
          "name": "*",
          "type": "any"
        }
      }
    }
  }
}
`)

}

func TestModelResourceConflict(t *testing.T) {
	reg := NewRegistry("TestModelResourceConflict")
	defer PassDeleteReg(t, reg)

	src := `{
  "groups": {
    "dirs": {
      "singular": "dir",
      "resources": {
        "formats": {
          "singular": "format",
          "hasdocument": false
        }
      }
    }
  }
}
`

	XHTTP(t, reg, "PUT", "/modelsource", src, 200, src)

	// Now force an error
	src = `{
  "groups": {
    "dirs": {
      "singular": "dir",
      "resources": {
        "formats": {
          "singular": "format"
        }
      }
    }
  }
}
`
	XHTTP(t, reg, "PUT", "/modelsource", src, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: Resource \"formats\" has a singular name of \"format\" which conflicts with a specification defined attribute.",
  "subject": "/model",
  "args": {
    "error_detail": "Resource \"formats\" has a singular name of \"format\" which conflicts with a specification defined attribute"
  },
  "txid": "9e09a838cf6c4b06",
  "source": "fca2e1d8bc73:registry:shared_model:2576"
}
`)
}
