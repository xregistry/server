package tests

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	. "github.com/xregistry/server/common"
	"github.com/xregistry/server/registry"
	xrhttp "github.com/xregistry/server/registry/http"
)

func TestHTTPMixedCase(t *testing.T) {
	reg := NewRegistry("TestHTTPMixedCase")
	defer PassDeleteReg(t, reg)

	XHTTP(t, reg, "PUT", "/modelsource", MODEL_DIRS, 200, MODEL_DIRS+"\n")

	XHTTP(t, reg, "POST", "/?inline&doc", `{
  "dirs": {
    "Dir1": {
      "files": {
        "File1": {
          "versionid": "_",
          "versions": {
            "_": {
              "contenttype": "application/json",
              "file": { "hello": "world" }
            }
          }
        }
      }
    },
    "DiR2_.-~@DiR": {
      "files": {
        "FiLe2_.-~@FiL": {
          "versionid": "666"
        }
      }
    }
  }
}`, 200, `{
  "dirs": {
    "Dir1": {
      "dirid": "Dir1",
      "self": "#/dirs/Dir1",
      "xid": "/dirs/Dir1",
      "epoch": 1,
      "createdat": "YYYY-MM-DDTHH:MM:01Z",
      "modifiedat": "YYYY-MM-DDTHH:MM:01Z",

      "files": {
        "File1": {
          "fileid": "File1",
          "self": "#/dirs/Dir1/files/File1",
          "xid": "/dirs/Dir1/files/File1",

          "metaurl": "#/dirs/Dir1/files/File1/meta",
          "meta": {
            "fileid": "File1",
            "self": "#/dirs/Dir1/files/File1/meta",
            "xid": "/dirs/Dir1/files/File1/meta",
            "epoch": 1,
            "createdat": "YYYY-MM-DDTHH:MM:01Z",
            "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
            "readonly": false,

            "defaultversionid": "_",
            "defaultversionurl": "#/dirs/Dir1/files/File1/versions/_",
            "defaultversionsticky": false
          },

          "versions": {
            "_": {
              "fileid": "File1",
              "versionid": "_",
              "self": "#/dirs/Dir1/files/File1/versions/_",
              "xid": "/dirs/Dir1/files/File1/versions/_",
              "epoch": 1,
              "isdefault": true,
              "createdat": "YYYY-MM-DDTHH:MM:01Z",
              "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
              "ancestorid": "_",
              "contenttype": "application/json",

              "file": {
                "hello": "world"
              }
            }
          },
          "versionsurl": "#/dirs/Dir1/files/File1/versions",
          "versionscount": 1
        }
      },
      "filesurl": "#/dirs/Dir1/files",
      "filescount": 1
    },
    "DiR2_.-~@DiR": {
      "dirid": "DiR2_.-~@DiR",
      "self": "#/dirs/DiR2_.-~0@DiR",
      "xid": "/dirs/DiR2_.-~@DiR",
      "epoch": 1,
      "createdat": "YYYY-MM-DDTHH:MM:01Z",
      "modifiedat": "YYYY-MM-DDTHH:MM:01Z",

      "files": {
        "FiLe2_.-~@FiL": {
          "fileid": "FiLe2_.-~@FiL",
          "self": "#/dirs/DiR2_.-~0@DiR/files/FiLe2_.-~0@FiL",
          "xid": "/dirs/DiR2_.-~@DiR/files/FiLe2_.-~@FiL",

          "metaurl": "#/dirs/DiR2_.-~0@DiR/files/FiLe2_.-~0@FiL/meta",
          "meta": {
            "fileid": "FiLe2_.-~@FiL",
            "self": "#/dirs/DiR2_.-~0@DiR/files/FiLe2_.-~0@FiL/meta",
            "xid": "/dirs/DiR2_.-~@DiR/files/FiLe2_.-~@FiL/meta",
            "epoch": 1,
            "createdat": "YYYY-MM-DDTHH:MM:01Z",
            "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
            "readonly": false,

            "defaultversionid": "666",
            "defaultversionurl": "#/dirs/DiR2_.-~0@DiR/files/FiLe2_.-~0@FiL/versions/666",
            "defaultversionsticky": false
          },

          "versions": {
            "666": {
              "fileid": "FiLe2_.-~@FiL",
              "versionid": "666",
              "self": "#/dirs/DiR2_.-~0@DiR/files/FiLe2_.-~0@FiL/versions/666",
              "xid": "/dirs/DiR2_.-~@DiR/files/FiLe2_.-~@FiL/versions/666",
              "epoch": 1,
              "isdefault": true,
              "createdat": "YYYY-MM-DDTHH:MM:01Z",
              "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
              "ancestorid": "666"
            }
          },
          "versionsurl": "#/dirs/DiR2_.-~0@DiR/files/FiLe2_.-~0@FiL/versions",
          "versionscount": 1
        }
      },
      "filesurl": "#/dirs/DiR2_.-~0@DiR/files",
      "filescount": 1
    }
  }
}
`)

	// Empty collection under a Group with a "~" in its ID
	XHTTP(t, reg, "PUT", "/dirs/Em~Pty", "{}", 201, `{
  "dirid": "Em~Pty",
  "self": "http://localhost:8181/dirs/Em~Pty",
  "xid": "/dirs/Em~Pty",
  "epoch": 1,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:01Z",

  "filesurl": "http://localhost:8181/dirs/Em~Pty/files",
  "filescount": 0
}
`)
	XHTTP(t, reg, "GET", "/dirs?doc&inline=files", "", 200, `{
  "Dir1": {
    "dirid": "Dir1",
    "self": "#/Dir1",
    "xid": "/dirs/Dir1",
    "epoch": 1,
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",

    "files": {
      "File1": {
        "fileid": "File1",
        "self": "#/Dir1/files/File1",
        "xid": "/dirs/Dir1/files/File1",

        "metaurl": "http://localhost:8181/dirs/Dir1/files/File1/meta",

        "versionsurl": "http://localhost:8181/dirs/Dir1/files/File1/versions",
        "versionscount": 1
      }
    },
    "filesurl": "#/Dir1/files",
    "filescount": 1
  },
  "DiR2_.-~@DiR": {
    "dirid": "DiR2_.-~@DiR",
    "self": "#/DiR2_.-~0@DiR",
    "xid": "/dirs/DiR2_.-~@DiR",
    "epoch": 1,
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",

    "files": {
      "FiLe2_.-~@FiL": {
        "fileid": "FiLe2_.-~@FiL",
        "self": "#/DiR2_.-~0@DiR/files/FiLe2_.-~0@FiL",
        "xid": "/dirs/DiR2_.-~@DiR/files/FiLe2_.-~@FiL",

        "metaurl": "http://localhost:8181/dirs/DiR2_.-~@DiR/files/FiLe2_.-~@FiL/meta",

        "versionsurl": "http://localhost:8181/dirs/DiR2_.-~@DiR/files/FiLe2_.-~@FiL/versions",
        "versionscount": 1
      }
    },
    "filesurl": "#/DiR2_.-~0@DiR/files",
    "filescount": 1
  },
  "Em~Pty": {
    "dirid": "Em~Pty",
    "self": "#/Em~0Pty",
    "xid": "/dirs/Em~Pty",
    "epoch": 1,
    "createdat": "YYYY-MM-DDTHH:MM:02Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:02Z",

    "files": {},
    "filesurl": "#/Em~0Pty/files",
    "filescount": 0
  }
}
`)

	// ?doc on a sub-path, with and without a filter, so "~" shows up in
	// shortself/defaultversionurl-type relative (and absolute) URLs too
	XHTTP(t, reg, "GET", "/dirs/DiR2_.-~@DiR?doc&inline", "", 200, `{
  "dirid": "DiR2_.-~@DiR",
  "self": "#",
  "xid": "/dirs/DiR2_.-~@DiR",
  "epoch": 1,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:01Z",

  "files": {
    "FiLe2_.-~@FiL": {
      "fileid": "FiLe2_.-~@FiL",
      "self": "#/files/FiLe2_.-~0@FiL",
      "xid": "/dirs/DiR2_.-~@DiR/files/FiLe2_.-~@FiL",

      "metaurl": "#/files/FiLe2_.-~0@FiL/meta",
      "meta": {
        "fileid": "FiLe2_.-~@FiL",
        "self": "#/files/FiLe2_.-~0@FiL/meta",
        "xid": "/dirs/DiR2_.-~@DiR/files/FiLe2_.-~@FiL/meta",
        "epoch": 1,
        "createdat": "YYYY-MM-DDTHH:MM:01Z",
        "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
        "readonly": false,

        "defaultversionid": "666",
        "defaultversionurl": "#/files/FiLe2_.-~0@FiL/versions/666",
        "defaultversionsticky": false
      },

      "versions": {
        "666": {
          "fileid": "FiLe2_.-~@FiL",
          "versionid": "666",
          "self": "#/files/FiLe2_.-~0@FiL/versions/666",
          "xid": "/dirs/DiR2_.-~@DiR/files/FiLe2_.-~@FiL/versions/666",
          "epoch": 1,
          "isdefault": true,
          "createdat": "YYYY-MM-DDTHH:MM:01Z",
          "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
          "ancestorid": "666"
        }
      },
      "versionsurl": "#/files/FiLe2_.-~0@FiL/versions",
      "versionscount": 1
    }
  },
  "filesurl": "#/files",
  "filescount": 1
}
`)
	XHTTP(t, reg, "GET", "/dirs/DiR2_.-~@DiR/files/FiLe2_.-~@FiL/versions?doc", "", 200, `{
  "666": {
    "fileid": "FiLe2_.-~@FiL",
    "versionid": "666",
    "self": "#/666",
    "xid": "/dirs/DiR2_.-~@DiR/files/FiLe2_.-~@FiL/versions/666",
    "epoch": 1,
    "isdefault": true,
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
    "ancestorid": "666"
  }
}
`)
}

func TestHTTPModelSource(t *testing.T) {
	reg := NewRegistry("TestHTTPModelSource")
	defer PassDeleteReg(t, reg)

	// Make sure 'model' is ignored
	// Make sure we process "modelsource" before we process the data
	XHTTP(t, reg, "PUT", "/", `{
  "model": { "ignore": "me" },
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
    "d1": {
      "files": {
       "f1": {
         "file": "hello world"
       }
      }
    }
  }
}`, 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestHTTPModelSource",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 2,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z",

  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 1
}
`)

	// Delete the "dirs" data first - the model update below drops the
	// "dirs" Group type entirely (renaming it to "dirs1"), and the model
	// is no longer allowed to silently delete live entities of a removed
	// type.
	XHTTP(t, reg, "DELETE", "/dirs", "", 204, "")

	XHTTP(t, reg, "PUT", "/?inline=modelsource,model", `{
  "model": { "ignore": "me" },
  "modelsource": {
    "groups": {
      "dirs1": {
        "singular": "dir",
        "resources": {
          "files": {
            "singular": "file"
          }
        }
      }
    }
  },
  "dirs1": {
    "d1": {
      "files": {
       "f1": {
         "file": "hello world"
       }
      }
    }
  }
}`, 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestHTTPModelSource",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 4,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z",

  "model": {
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
      "dirs1url": {
        "name": "dirs1url",
        "type": "url",
        "readonly": true,
        "immutable": true,
        "required": true
      },
      "dirs1count": {
        "name": "dirs1count",
        "type": "uinteger",
        "readonly": true,
        "required": true
      },
      "dirs1": {
        "name": "dirs1",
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
      "dirs1": {
        "plural": "dirs1",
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
              "fileurl": {
                "name": "fileurl",
                "type": "uri"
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
                "type": "uri",
                "readonly": true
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
                "type": "xid"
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
  },
  "modelsource": {
    "groups": {
      "dirs1": {
        "singular": "dir",
        "resources": {
          "files": {
            "singular": "file"
          }
        }
      }
    }
  },

  "dirs1url": "http://localhost:8181/dirs1",
  "dirs1count": 1
}
`)

	// Delete the "dirs1" data first - the model update below erases the
	// model entirely, dropping the "dirs1" Group type, and a model update
	// is no longer allowed to silently delete live entities of a removed
	// type.
	XHTTP(t, reg, "DELETE", "/dirs1", "", 204, "")

	// Notice modelsource={} means erase model
	XHTTP(t, reg, "PUT", "/?inline=model,modelsource", `{
  "model": { "ignore": "me" },
  "modelsource": {}
}`, 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestHTTPModelSource",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 6,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z",

  "model": {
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
      }
    }
  },
  "modelsource": {}
}
`)

	// Load something to delete
	XHTTP(t, reg, "PUT", "/", `{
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
  }
}`, 200, `*`)

	// Notice "{}" means erase model
	XHTTP(t, reg, "PUT", "/?inline=model,modelsource", `{
  "model": { "ignore": "me" },
  "modelsource": {}
}`, 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestHTTPModelSource",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 8,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z",

  "model": {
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
      }
    }
  },
  "modelsource": {}
}
`)

	// Load something to delete
	XHTTP(t, reg, "PUT", "/", `{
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
  }
}`, 200, `*`)

	// Notice "null" and {} both erase the model - they behave identically
	XHTTP(t, reg, "PUT", "/?inline=model,modelsource", `{
  "model": { "ignore": "me" },
  "modelsource": null
}`, 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestHTTPModelSource",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 10,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z",

  "model": {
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
      }
    }
  },
  "modelsource": {}
}
`)

	// Some errors
	XHTTP(t, reg, "POST", "/modelsource", `{}`, 405,
		`{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#action_not_supported",
  "title": "The specified action (POST) is not supported for: /modelsource.",
  "subject": "/modelsource",
  "args": {
    "action": "POST"
  },
  "txid": "xxx",
  "source": ":registry:httpStuff:2569"
}
`)
	XHTTP(t, reg, "PATCH", "/modelsource", `{}`, 405,
		`{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#action_not_supported",
  "title": "The specified action (PATCH) is not supported for: /modelsource.",
  "subject": "/modelsource",
  "args": {
    "action": "PATCH"
  },
  "txid": "xxx",
  "source": ":registry:httpStuff:2569"
}
`)

	XHTTP(t, reg, "PATCH", "/?inline=modelsource", `{
  "modelsource": {"groups": { "foos": { "singular": "foo"}}}}
`, 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestHTTPModelSource",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 11,
  "createdat": "2025-05-29T21:12:41.262020774Z",
  "modifiedat": "2025-05-29T21:12:41.399898946Z",

  "modelsource": {
    "groups": {
      "foos": {
        "singular": "foo"
      }
    }
  },

  "foosurl": "http://localhost:8181/foos",
  "fooscount": 0
}
`)

	XHTTP(t, reg, "POST", "/", `{
  "modelsource": {}
}`, 400,
		`{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#groups_only",
  "title": "Attribute \"modelsource\" is invalid. Only Group types are allowed to be specified on this request: /.",
  "subject": "/",
  "args": {
    "name": "modelsource"
  },
  "txid": "xxx",
  "source": "e4e59b8a76c4:registry:httpStuff:1927"
}
`)
}

func TestHTTPSort(t *testing.T) {
	reg := NewRegistry("TestHTTPSort")
	defer PassDeleteReg(t, reg)

	XHTTP(t, reg, "PUT", "/", `{
  "modelsource": {
    "groups": {
      "dirs": {
        "singular": "dir",
        "attributes": {
          "mybool": { "type": "boolean" },
          "myfloat": { "type": "decimal" },
          "myint": { "type": "integer" },
          "mystr": { "type": "string" },
          "myobj": {
            "type": "object",
            "attributes": {
              "*": { "type": "any" }
            }
          },
          "*": { "type": "any" }
        },
        "resources": {
          "files": {
            "singular": "file",
            "attributes": {
              "mybool": { "type": "boolean" },
              "myfloat": { "type": "decimal" },
              "myint": { "type": "integer" },
              "mystr": { "type": "string" },
              "myobj": {
                "type": "object",
                "attributes": {
                  "*": { "type": "any" }
                }
              },
              "*": { "type": "any" }
            }
          }
        }
      }
    }
  },
  "dirs": {
    "d1": {
      "name": "d1",
      "myfloat": 3.1,
      "myany": "a string",
      "myobj": { "foo": "bar" },
      "files": {
        "f1": {
          "name": "d1-f1",
          "versionid": "v1",
          "versions": {
            "v1": { "name": "d1-f1-v1", "mybool": false },
            "v2": { "mybool": true },
            "v3": { "name": "d1-f1-v3", "description": "i'm d1-f1-v3" }
          }
        },
        "f2": {
          "name": "d1-f2",
          "versionid": "v2",
          "versions": {
            "v2": { "name": "d1-f2-v2" },
            "v1": { "name": "zzzzzzzz" },
            "v3": { "name": "d1-f2-v3" }
          }
        }
      }
    },
    "d2": {
      "name": "d2",
      "myfloat": 1.3,
      "myany": 123,
      "myobj": { "foo": "zzz" }
    },
    "d3": {
      "name": "D1"
    }
  }
}`, 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestHTTPSort",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 2,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z",

  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 3
}
`)

	XHTTP(t, reg, "GET", "/?sort=epoch", ``, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#sort_noncollection",
  "title": "Can't sort on a non-collection result set. Query path: /?sort=epoch.",
  "subject": "/?sort=epoch",
  "txid": "xxx",
  "source": "4a51b174cf4e:registry:info:735"
}
`)
	XHTTP(t, reg, "GET", "/dirs/d1?sort=epoch", ``, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#sort_noncollection",
  "title": "Can't sort on a non-collection result set. Query path: /dirs/d1?sort=epoch.",
  "subject": "/dirs/d1?sort=epoch",
  "txid": "xxx",
  "source": "4a51b174cf4e:registry:info:735"
}
`)
	XHTTP(t, reg, "GET", "/dirs/d1/files/f1?sort=epoch", ``, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#sort_noncollection",
  "title": "Can't sort on a non-collection result set. Query path: /dirs/d1/files/f1?sort=epoch.",
  "subject": "/dirs/d1/files/f1?sort=epoch",
  "txid": "xxx",
  "source": "4a51b174cf4e:registry:info:735"
}
`)
	XHTTP(t, reg, "GET", "/dirs/d1/files/f1$details?sort=epoch", ``, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#sort_noncollection",
  "title": "Can't sort on a non-collection result set. Query path: /dirs/d1/files/f1$details?sort=epoch.",
  "subject": "/dirs/d1/files/f1$details?sort=epoch",
  "txid": "xxx",
  "source": "4a51b174cf4e:registry:info:735"
}
`)
	XHTTP(t, reg, "GET", "/dirs/d1/files/f1/versions/v1?sort=epoch",
		``, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#sort_noncollection",
  "title": "Can't sort on a non-collection result set. Query path: /dirs/d1/files/f1/versions/v1?sort=epoch.",
  "subject": "/dirs/d1/files/f1/versions/v1?sort=epoch",
  "txid": "xxx",
  "source": "4a51b174cf4e:registry:info:735"
}
`)
	XHTTP(t, reg, "GET", "/dirs/d1/files/f1/versions/v1$details?sort=epoch",
		``, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#sort_noncollection",
  "title": "Can't sort on a non-collection result set. Query path: /dirs/d1/files/f1/versions/v1$details?sort=epoch.",
  "subject": "/dirs/d1/files/f1/versions/v1$details?sort=epoch",
  "txid": "xxx",
  "source": "4a51b174cf4e:registry:info:735"
}
`)

	// Notice that d3(D1) comes before d2(d2) - sort by name case insensitively
	// Notice that d1 comes before d3 - same 'name' so sort by id (insensitive)
	XHTTP(t, reg, "GET", "/dirs?sort=name", ``, 200, `{
  "d1": {
    "dirid": "d1",
    "self": "http://localhost:8181/dirs/d1",
    "xid": "/dirs/d1",
    "epoch": 1,
    "name": "d1",
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
    "myany": "a string",
    "myfloat": 3.1,
    "myobj": {
      "foo": "bar"
    },

    "filesurl": "http://localhost:8181/dirs/d1/files",
    "filescount": 2
  },
  "d3": {
    "dirid": "d3",
    "self": "http://localhost:8181/dirs/d3",
    "xid": "/dirs/d3",
    "epoch": 1,
    "name": "D1",
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",

    "filesurl": "http://localhost:8181/dirs/d3/files",
    "filescount": 0
  },
  "d2": {
    "dirid": "d2",
    "self": "http://localhost:8181/dirs/d2",
    "xid": "/dirs/d2",
    "epoch": 1,
    "name": "d2",
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
    "myany": 123,
    "myfloat": 1.3,
    "myobj": {
      "foo": "zzz"
    },

    "filesurl": "http://localhost:8181/dirs/d2/files",
    "filescount": 0
  }
}
`)

	XHTTP(t, reg, "GET", "/dirs?sort=name=desc", ``, 200, `{
  "d2": {
    "dirid": "d2",
    "self": "http://localhost:8181/dirs/d2",
    "xid": "/dirs/d2",
    "epoch": 1,
    "name": "d2",
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
    "myany": 123,
    "myfloat": 1.3,
    "myobj": {
      "foo": "zzz"
    },

    "filesurl": "http://localhost:8181/dirs/d2/files",
    "filescount": 0
  },
  "d1": {
    "dirid": "d1",
    "self": "http://localhost:8181/dirs/d1",
    "xid": "/dirs/d1",
    "epoch": 1,
    "name": "d1",
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
    "myany": "a string",
    "myfloat": 3.1,
    "myobj": {
      "foo": "bar"
    },

    "filesurl": "http://localhost:8181/dirs/d1/files",
    "filescount": 2
  },
  "d3": {
    "dirid": "d3",
    "self": "http://localhost:8181/dirs/d3",
    "xid": "/dirs/d3",
    "epoch": 1,
    "name": "D1",
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",

    "filesurl": "http://localhost:8181/dirs/d3/files",
    "filescount": 0
  }
}
`)

	XHTTP(t, reg, "GET", "/dirs?sort=myany", ``, 200, `{
  "d3": {
    "dirid": "d3",
    "self": "http://localhost:8181/dirs/d3",
    "xid": "/dirs/d3",
    "epoch": 1,
    "name": "D1",
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",

    "filesurl": "http://localhost:8181/dirs/d3/files",
    "filescount": 0
  },
  "d2": {
    "dirid": "d2",
    "self": "http://localhost:8181/dirs/d2",
    "xid": "/dirs/d2",
    "epoch": 1,
    "name": "d2",
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
    "myany": 123,
    "myfloat": 1.3,
    "myobj": {
      "foo": "zzz"
    },

    "filesurl": "http://localhost:8181/dirs/d2/files",
    "filescount": 0
  },
  "d1": {
    "dirid": "d1",
    "self": "http://localhost:8181/dirs/d1",
    "xid": "/dirs/d1",
    "epoch": 1,
    "name": "d1",
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
    "myany": "a string",
    "myfloat": 3.1,
    "myobj": {
      "foo": "bar"
    },

    "filesurl": "http://localhost:8181/dirs/d1/files",
    "filescount": 2
  }
}
`)

	XHTTP(t, reg, "GET", "/dirs?sort=myany=desc", ``, 200, `{
  "d1": {
    "dirid": "d1",
    "self": "http://localhost:8181/dirs/d1",
    "xid": "/dirs/d1",
    "epoch": 1,
    "name": "d1",
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
    "myany": "a string",
    "myfloat": 3.1,
    "myobj": {
      "foo": "bar"
    },

    "filesurl": "http://localhost:8181/dirs/d1/files",
    "filescount": 2
  },
  "d2": {
    "dirid": "d2",
    "self": "http://localhost:8181/dirs/d2",
    "xid": "/dirs/d2",
    "epoch": 1,
    "name": "d2",
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
    "myany": 123,
    "myfloat": 1.3,
    "myobj": {
      "foo": "zzz"
    },

    "filesurl": "http://localhost:8181/dirs/d2/files",
    "filescount": 0
  },
  "d3": {
    "dirid": "d3",
    "self": "http://localhost:8181/dirs/d3",
    "xid": "/dirs/d3",
    "epoch": 1,
    "name": "D1",
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",

    "filesurl": "http://localhost:8181/dirs/d3/files",
    "filescount": 0
  }
}
`)

	XHTTP(t, reg, "GET", "/dirs?sort=myfloat", ``, 200, `{
  "d3": {
    "dirid": "d3",
    "self": "http://localhost:8181/dirs/d3",
    "xid": "/dirs/d3",
    "epoch": 1,
    "name": "D1",
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",

    "filesurl": "http://localhost:8181/dirs/d3/files",
    "filescount": 0
  },
  "d2": {
    "dirid": "d2",
    "self": "http://localhost:8181/dirs/d2",
    "xid": "/dirs/d2",
    "epoch": 1,
    "name": "d2",
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
    "myany": 123,
    "myfloat": 1.3,
    "myobj": {
      "foo": "zzz"
    },

    "filesurl": "http://localhost:8181/dirs/d2/files",
    "filescount": 0
  },
  "d1": {
    "dirid": "d1",
    "self": "http://localhost:8181/dirs/d1",
    "xid": "/dirs/d1",
    "epoch": 1,
    "name": "d1",
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
    "myany": "a string",
    "myfloat": 3.1,
    "myobj": {
      "foo": "bar"
    },

    "filesurl": "http://localhost:8181/dirs/d1/files",
    "filescount": 2
  }
}
`)

	XHTTP(t, reg, "GET", "/dirs?sort=myfloat=asc", ``, 200, `{
  "d3": {
    "dirid": "d3",
    "self": "http://localhost:8181/dirs/d3",
    "xid": "/dirs/d3",
    "epoch": 1,
    "name": "D1",
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",

    "filesurl": "http://localhost:8181/dirs/d3/files",
    "filescount": 0
  },
  "d2": {
    "dirid": "d2",
    "self": "http://localhost:8181/dirs/d2",
    "xid": "/dirs/d2",
    "epoch": 1,
    "name": "d2",
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
    "myany": 123,
    "myfloat": 1.3,
    "myobj": {
      "foo": "zzz"
    },

    "filesurl": "http://localhost:8181/dirs/d2/files",
    "filescount": 0
  },
  "d1": {
    "dirid": "d1",
    "self": "http://localhost:8181/dirs/d1",
    "xid": "/dirs/d1",
    "epoch": 1,
    "name": "d1",
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
    "myany": "a string",
    "myfloat": 3.1,
    "myobj": {
      "foo": "bar"
    },

    "filesurl": "http://localhost:8181/dirs/d1/files",
    "filescount": 2
  }
}
`)

	XHTTP(t, reg, "GET", "/dirs?sort=myfloat=desc", ``, 200, `{
  "d1": {
    "dirid": "d1",
    "self": "http://localhost:8181/dirs/d1",
    "xid": "/dirs/d1",
    "epoch": 1,
    "name": "d1",
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
    "myany": "a string",
    "myfloat": 3.1,
    "myobj": {
      "foo": "bar"
    },

    "filesurl": "http://localhost:8181/dirs/d1/files",
    "filescount": 2
  },
  "d2": {
    "dirid": "d2",
    "self": "http://localhost:8181/dirs/d2",
    "xid": "/dirs/d2",
    "epoch": 1,
    "name": "d2",
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
    "myany": 123,
    "myfloat": 1.3,
    "myobj": {
      "foo": "zzz"
    },

    "filesurl": "http://localhost:8181/dirs/d2/files",
    "filescount": 0
  },
  "d3": {
    "dirid": "d3",
    "self": "http://localhost:8181/dirs/d3",
    "xid": "/dirs/d3",
    "epoch": 1,
    "name": "D1",
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",

    "filesurl": "http://localhost:8181/dirs/d3/files",
    "filescount": 0
  }
}
`)

	XHTTP(t, reg, "GET", "/dirs?sort=myobj.foo", ``, 200, `{
  "d3": {
    "dirid": "d3",
    "self": "http://localhost:8181/dirs/d3",
    "xid": "/dirs/d3",
    "epoch": 1,
    "name": "D1",
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",

    "filesurl": "http://localhost:8181/dirs/d3/files",
    "filescount": 0
  },
  "d1": {
    "dirid": "d1",
    "self": "http://localhost:8181/dirs/d1",
    "xid": "/dirs/d1",
    "epoch": 1,
    "name": "d1",
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
    "myany": "a string",
    "myfloat": 3.1,
    "myobj": {
      "foo": "bar"
    },

    "filesurl": "http://localhost:8181/dirs/d1/files",
    "filescount": 2
  },
  "d2": {
    "dirid": "d2",
    "self": "http://localhost:8181/dirs/d2",
    "xid": "/dirs/d2",
    "epoch": 1,
    "name": "d2",
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
    "myany": 123,
    "myfloat": 1.3,
    "myobj": {
      "foo": "zzz"
    },

    "filesurl": "http://localhost:8181/dirs/d2/files",
    "filescount": 0
  }
}
`)

	XHTTP(t, reg, "GET", "/dirs?sort=myobj.foo=desc", ``, 200, `{
  "d2": {
    "dirid": "d2",
    "self": "http://localhost:8181/dirs/d2",
    "xid": "/dirs/d2",
    "epoch": 1,
    "name": "d2",
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
    "myany": 123,
    "myfloat": 1.3,
    "myobj": {
      "foo": "zzz"
    },

    "filesurl": "http://localhost:8181/dirs/d2/files",
    "filescount": 0
  },
  "d1": {
    "dirid": "d1",
    "self": "http://localhost:8181/dirs/d1",
    "xid": "/dirs/d1",
    "epoch": 1,
    "name": "d1",
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
    "myany": "a string",
    "myfloat": 3.1,
    "myobj": {
      "foo": "bar"
    },

    "filesurl": "http://localhost:8181/dirs/d1/files",
    "filescount": 2
  },
  "d3": {
    "dirid": "d3",
    "self": "http://localhost:8181/dirs/d3",
    "xid": "/dirs/d3",
    "epoch": 1,
    "name": "D1",
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",

    "filesurl": "http://localhost:8181/dirs/d3/files",
    "filescount": 0
  }
}
`)

	XHTTP(t, reg, "GET", "/dirs/d1/files?sort=name", ``, 200, `{
  "f1": {
    "fileid": "f1",
    "versionid": "v3",
    "self": "http://localhost:8181/dirs/d1/files/f1$details",
    "xid": "/dirs/d1/files/f1",
    "epoch": 1,
    "name": "d1-f1-v3",
    "isdefault": true,
    "description": "i'm d1-f1-v3",
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
    "ancestorid": "v2",

    "documenturl": "http://localhost:8181/dirs/d1/files/f1",

    "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",

    "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
    "versionscount": 3
  },
  "f2": {
    "fileid": "f2",
    "versionid": "v3",
    "self": "http://localhost:8181/dirs/d1/files/f2$details",
    "xid": "/dirs/d1/files/f2",
    "epoch": 1,
    "name": "d1-f2-v3",
    "isdefault": true,
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
    "ancestorid": "v2",

    "documenturl": "http://localhost:8181/dirs/d1/files/f2",

    "metaurl": "http://localhost:8181/dirs/d1/files/f2/meta",

    "versionsurl": "http://localhost:8181/dirs/d1/files/f2/versions",
    "versionscount": 3
  }
}
`)

	XHTTP(t, reg, "GET", "/dirs/d1/files?sort=name=desc", ``, 200, `{
  "f2": {
    "fileid": "f2",
    "versionid": "v3",
    "self": "http://localhost:8181/dirs/d1/files/f2$details",
    "xid": "/dirs/d1/files/f2",
    "epoch": 1,
    "name": "d1-f2-v3",
    "isdefault": true,
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
    "ancestorid": "v2",

    "documenturl": "http://localhost:8181/dirs/d1/files/f2",

    "metaurl": "http://localhost:8181/dirs/d1/files/f2/meta",

    "versionsurl": "http://localhost:8181/dirs/d1/files/f2/versions",
    "versionscount": 3
  },
  "f1": {
    "fileid": "f1",
    "versionid": "v3",
    "self": "http://localhost:8181/dirs/d1/files/f1$details",
    "xid": "/dirs/d1/files/f1",
    "epoch": 1,
    "name": "d1-f1-v3",
    "isdefault": true,
    "description": "i'm d1-f1-v3",
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
    "ancestorid": "v2",

    "documenturl": "http://localhost:8181/dirs/d1/files/f1",

    "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",

    "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
    "versionscount": 3
  }
}
`)

	XHTTP(t, reg, "GET", "/dirs/d1/files?sort=description=desc", ``, 200, `{
  "f1": {
    "fileid": "f1",
    "versionid": "v3",
    "self": "http://localhost:8181/dirs/d1/files/f1$details",
    "xid": "/dirs/d1/files/f1",
    "epoch": 1,
    "name": "d1-f1-v3",
    "isdefault": true,
    "description": "i'm d1-f1-v3",
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
    "ancestorid": "v2",

    "documenturl": "http://localhost:8181/dirs/d1/files/f1",

    "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",

    "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
    "versionscount": 3
  },
  "f2": {
    "fileid": "f2",
    "versionid": "v3",
    "self": "http://localhost:8181/dirs/d1/files/f2$details",
    "xid": "/dirs/d1/files/f2",
    "epoch": 1,
    "name": "d1-f2-v3",
    "isdefault": true,
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
    "ancestorid": "v2",

    "documenturl": "http://localhost:8181/dirs/d1/files/f2",

    "metaurl": "http://localhost:8181/dirs/d1/files/f2/meta",

    "versionsurl": "http://localhost:8181/dirs/d1/files/f2/versions",
    "versionscount": 3
  }
}
`)

	XHTTP(t, reg, "GET", "/dirs/d1/files/f1/versions?sort=mybool", ``, 200, `{
  "v3": {
    "fileid": "f1",
    "versionid": "v3",
    "self": "http://localhost:8181/dirs/d1/files/f1/versions/v3$details",
    "xid": "/dirs/d1/files/f1/versions/v3",
    "epoch": 1,
    "name": "d1-f1-v3",
    "isdefault": true,
    "description": "i'm d1-f1-v3",
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
    "ancestorid": "v2",

    "documenturl": "http://localhost:8181/dirs/d1/files/f1/versions/v3"
  },
  "v1": {
    "fileid": "f1",
    "versionid": "v1",
    "self": "http://localhost:8181/dirs/d1/files/f1/versions/v1$details",
    "xid": "/dirs/d1/files/f1/versions/v1",
    "epoch": 1,
    "name": "d1-f1-v1",
    "isdefault": false,
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
    "ancestorid": "v1",
    "mybool": false,

    "documenturl": "http://localhost:8181/dirs/d1/files/f1/versions/v1"
  },
  "v2": {
    "fileid": "f1",
    "versionid": "v2",
    "self": "http://localhost:8181/dirs/d1/files/f1/versions/v2$details",
    "xid": "/dirs/d1/files/f1/versions/v2",
    "epoch": 1,
    "isdefault": false,
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
    "ancestorid": "v1",
    "mybool": true,

    "documenturl": "http://localhost:8181/dirs/d1/files/f1/versions/v2"
  }
}
`)

	XHTTP(t, reg, "GET", "/dirs/d1/files/f1/versions?sort=mybool=desc", ``, 200, `{
  "v2": {
    "fileid": "f1",
    "versionid": "v2",
    "self": "http://localhost:8181/dirs/d1/files/f1/versions/v2$details",
    "xid": "/dirs/d1/files/f1/versions/v2",
    "epoch": 1,
    "isdefault": false,
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
    "ancestorid": "v1",
    "mybool": true,

    "documenturl": "http://localhost:8181/dirs/d1/files/f1/versions/v2"
  },
  "v1": {
    "fileid": "f1",
    "versionid": "v1",
    "self": "http://localhost:8181/dirs/d1/files/f1/versions/v1$details",
    "xid": "/dirs/d1/files/f1/versions/v1",
    "epoch": 1,
    "name": "d1-f1-v1",
    "isdefault": false,
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
    "ancestorid": "v1",
    "mybool": false,

    "documenturl": "http://localhost:8181/dirs/d1/files/f1/versions/v1"
  },
  "v3": {
    "fileid": "f1",
    "versionid": "v3",
    "self": "http://localhost:8181/dirs/d1/files/f1/versions/v3$details",
    "xid": "/dirs/d1/files/f1/versions/v3",
    "epoch": 1,
    "name": "d1-f1-v3",
    "isdefault": true,
    "description": "i'm d1-f1-v3",
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
    "ancestorid": "v2",

    "documenturl": "http://localhost:8181/dirs/d1/files/f1/versions/v3"
  }
}
`)

	XHTTP(t, reg, "GET", "/dirs/d1/files/f1/versions?sort=ancestorid=desc", ``, 200, `{
  "v3": {
    "fileid": "f1",
    "versionid": "v3",
    "self": "http://localhost:8181/dirs/d1/files/f1/versions/v3$details",
    "xid": "/dirs/d1/files/f1/versions/v3",
    "epoch": 1,
    "name": "d1-f1-v3",
    "isdefault": true,
    "description": "i'm d1-f1-v3",
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
    "ancestorid": "v2",

    "documenturl": "http://localhost:8181/dirs/d1/files/f1/versions/v3"
  },
  "v1": {
    "fileid": "f1",
    "versionid": "v1",
    "self": "http://localhost:8181/dirs/d1/files/f1/versions/v1$details",
    "xid": "/dirs/d1/files/f1/versions/v1",
    "epoch": 1,
    "name": "d1-f1-v1",
    "isdefault": false,
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
    "ancestorid": "v1",
    "mybool": false,

    "documenturl": "http://localhost:8181/dirs/d1/files/f1/versions/v1"
  },
  "v2": {
    "fileid": "f1",
    "versionid": "v2",
    "self": "http://localhost:8181/dirs/d1/files/f1/versions/v2$details",
    "xid": "/dirs/d1/files/f1/versions/v2",
    "epoch": 1,
    "isdefault": false,
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
    "ancestorid": "v1",
    "mybool": true,

    "documenturl": "http://localhost:8181/dirs/d1/files/f1/versions/v2"
  }
}
`)

	// Sort + filter had issues at one point
	XHTTP(t, reg, "GET", "/dirs?sort=xid&filter=epoch", ``, 200, `{
  "d1": {
    "dirid": "d1",
    "self": "http://localhost:8181/dirs/d1",
    "xid": "/dirs/d1",
    "epoch": 1,
    "name": "d1",
    "createdat": "2026-07-08T19:29:40.277009584Z",
    "modifiedat": "2026-07-08T19:29:40.277009584Z",
    "myany": "a string",
    "myfloat": 3.1,
    "myobj": {
      "foo": "bar"
    },

    "filesurl": "http://localhost:8181/dirs/d1/files",
    "filescount": 2
  },
  "d2": {
    "dirid": "d2",
    "self": "http://localhost:8181/dirs/d2",
    "xid": "/dirs/d2",
    "epoch": 1,
    "name": "d2",
    "createdat": "2026-07-08T19:29:40.277009584Z",
    "modifiedat": "2026-07-08T19:29:40.277009584Z",
    "myany": 123,
    "myfloat": 1.3,
    "myobj": {
      "foo": "zzz"
    },

    "filesurl": "http://localhost:8181/dirs/d2/files?filter=excludeall",
    "filescount": 0
  },
  "d3": {
    "dirid": "d3",
    "self": "http://localhost:8181/dirs/d3",
    "xid": "/dirs/d3",
    "epoch": 1,
    "name": "D1",
    "createdat": "2026-07-08T19:29:40.277009584Z",
    "modifiedat": "2026-07-08T19:29:40.277009584Z",

    "filesurl": "http://localhost:8181/dirs/d3/files?filter=excludeall",
    "filescount": 0
  }
}
`)

}

func TestHTTPSortArray(t *testing.T) {
	reg := NewRegistry("TestHTTPSortArray")
	defer PassDeleteReg(t, reg)

	XHTTP(t, reg, "PUT", "/", `{
  "modelsource": {
    "groups": {
      "dirs": {
        "singular": "dir",
        "attributes": {
          "strs": {
            "type": "array",
            "item": {
              "type": "string"
            }
          }
        }
      }
    }
  },
  "dirs": {
    "d1": { "strs": [ "zzz", "bbb" ] },
    "d2": { "strs": [ "aaa", "bbb" ] }
  }
}
`, 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestHTTPSortArray",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 2,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z",

  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 2
}
`)

	XHTTP(t, reg, "GET", "/dirs?sort=strs[0]", "", 200, `{
  "d2": {
    "dirid": "d2",
    "self": "http://localhost:8181/dirs/d2",
    "xid": "/dirs/d2",
    "epoch": 1,
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
    "strs": [
      "aaa",
      "bbb"
    ]
  },
  "d1": {
    "dirid": "d1",
    "self": "http://localhost:8181/dirs/d1",
    "xid": "/dirs/d1",
    "epoch": 1,
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
    "strs": [
      "zzz",
      "bbb"
    ]
  }
}
`)

	XHTTP(t, reg, "GET", "/dirs?sort=strs[1]", "", 200, `{
  "d1": {
    "dirid": "d1",
    "self": "http://localhost:8181/dirs/d1",
    "xid": "/dirs/d1",
    "epoch": 1,
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
    "strs": [
      "zzz",
      "bbb"
    ]
  },
  "d2": {
    "dirid": "d2",
    "self": "http://localhost:8181/dirs/d2",
    "xid": "/dirs/d2",
    "epoch": 1,
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
    "strs": [
      "aaa",
      "bbb"
    ]
  }
}
`)

	XHTTP(t, reg, "GET", "/dirs?sort=strs[0]=desc", "", 200, `{
  "d1": {
    "dirid": "d1",
    "self": "http://localhost:8181/dirs/d1",
    "xid": "/dirs/d1",
    "epoch": 1,
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
    "strs": [
      "zzz",
      "bbb"
    ]
  },
  "d2": {
    "dirid": "d2",
    "self": "http://localhost:8181/dirs/d2",
    "xid": "/dirs/d2",
    "epoch": 1,
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
    "strs": [
      "aaa",
      "bbb"
    ]
  }
}
`)

	XHTTP(t, reg, "GET", "/dirs?sort", "", 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#bad_sort",
  "title": "For \"/dirs?sort\", an error was found in \"sort\" value (): missing \"sort\" attribute name.",
  "subject": "/dirs?sort",
  "args": {
    "error_detail": "missing \"sort\" attribute name",
    "value": ""
  },
  "txid": "7c47061875a04d80",
  "source": "415c7e40a01c:registry:info:520"
}
`)

	XHTTP(t, reg, "GET", "/dirs?sort=", "", 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#bad_sort",
  "title": "For \"/dirs?sort=\", an error was found in \"sort\" value (): missing \"sort\" attribute name.",
  "subject": "/dirs?sort=",
  "args": {
    "error_detail": "missing \"sort\" attribute name",
    "value": ""
  },
  "txid": "6d1276e2a9a84f02",
  "source": "415c7e40a01c:registry:info:520"
}
`)

	XHTTP(t, reg, "GET", "/dirs?sort=a..", "", 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#bad_sort",
  "title": "For \"/dirs?sort=a..\", an error was found in \"sort\" value (a..): bad attribute name(a..): Unexpected \".\" in \"a..\" at pos 3.",
  "subject": "/dirs?sort=a..",
  "args": {
    "error_detail": "bad attribute name(a..): Unexpected \".\" in \"a..\" at pos 3",
    "value": "a.."
  },
  "txid": "1ee1fdc32a164985",
  "source": "415c7e40a01c:registry:info:535"
}
`)

	XHTTP(t, reg, "GET", "/dirs?sort=strs[0]=foo", "", 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#bad_sort",
  "title": "For \"/dirs?sort=strs[0]=foo\", an error was found in \"sort\" value (strs[0]=foo): invalid \"sort\" order \"foo\".",
  "subject": "/dirs?sort=strs[0]=foo",
  "args": {
    "error_detail": "invalid \"sort\" order \"foo\"",
    "value": "strs[0]=foo"
  },
  "txid": "18e06377adc64c93",
  "source": "415c7e40a01c:registry:info:526"
}
`)

}

func TestHTTPJsonSchema(t *testing.T) {
	reg := NewRegistry("TestHTTPJsonSchema")
	defer PassDeleteReg(t, reg)

	XHTTP(t, reg, "PUT", "/", `{"$schema": "http://foo.com"}`,
		200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestHTTPJsonSchema",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 2,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z"
}
`)
	XHTTP(t, reg, "PUT", "/", `{"$schema": "http://foo.com", "name": "foo"}`,
		200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestHTTPJsonSchema",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 3,
  "name": "foo",
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z"
}
`)

	XHTTP(t, reg, "PATCH", "/", `{"$schema": "http://foo.com"}`,
		200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestHTTPJsonSchema",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 4,
  "name": "foo",
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z"
}
`)
	XHTTP(t, reg, "PATCH", "/", `{"$schema": "http://foo.com", "name": "zoo"}`,
		200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestHTTPJsonSchema",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 5,
  "name": "zoo",
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z"
}
`)

	XHTTP(t, reg, "PUT", "/capabilities", `{
        "$schema": "http://foo.com",
        "available": {
            "capabilities": { "mutable": true },
            "capabilitiesoffered": { "mutable": false },
            "export": { "mutable": false },
            "model": { "mutable": false },
            "modelsource": { "mutable": true }
        }
      }`,
		200, `{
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

	XHTTP(t, reg, "PATCH", "/capabilities", `{
        "$schema": "http://foo.com",
        "available": {
            "capabilities": { "mutable": true },
            "capabilitiesoffered": { "mutable": false },
            "export": { "mutable": false },
            "model": { "mutable": false },
            "modelsource": { "mutable": true }
        }
    }`,
		200, `{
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

	XHTTP(t, reg, "PUT", "/modelsource", `{"$schema": "http://foo.com"}`,
		200, `{
  "$schema": "http://foo.com"
}
`)
	XHTTP(t, reg, "PUT", "/modelsource",
		`{"$schema": "http://foo.com", "groups": {"dirs":{"singular":"dir","resources":{"files": {"singular": "file"}}}}}`, 200, `{
  "$schema": "http://foo.com",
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

	XHTTP(t, reg, "PUT", "/dirs/d1/files/f1/versions/v1$details", `{"$schema": "http://foo.com", "name":"v1"}`,
		201, `{
  "fileid": "f1",
  "versionid": "v1",
  "self": "http://localhost:8181/dirs/d1/files/f1/versions/v1$details",
  "xid": "/dirs/d1/files/f1/versions/v1",
  "epoch": 1,
  "name": "v1",
  "isdefault": true,
  "createdat": "2025-06-18T16:39:53.559486601Z",
  "modifiedat": "2025-06-18T16:39:53.559486601Z",
  "ancestorid": "v1",

  "documenturl": "http://localhost:8181/dirs/d1/files/f1/versions/v1"
}
`)

	XHTTP(t, reg, "PATCH", "/dirs/d1/files/f1/versions/v1$details", `{"$schema": "http://foo.com", "name":"v11"}`,
		200, `{
  "fileid": "f1",
  "versionid": "v1",
  "self": "http://localhost:8181/dirs/d1/files/f1/versions/v1$details",
  "xid": "/dirs/d1/files/f1/versions/v1",
  "epoch": 2,
  "name": "v11",
  "isdefault": true,
  "createdat": "2025-06-18T16:39:53.559486601Z",
  "modifiedat": "2025-06-18T16:39:53.559486602Z",
  "ancestorid": "v1",

  "documenturl": "http://localhost:8181/dirs/d1/files/f1/versions/v1"
}
`)

	XHTTP(t, reg, "POST", "/dirs/d1/files/f1/versions", `{"$schema": "http://foo.com", "v2": {}}`,
		200, `{
  "v2": {
    "fileid": "f1",
    "versionid": "v2",
    "self": "http://localhost:8181/dirs/d1/files/f1/versions/v2$details",
    "xid": "/dirs/d1/files/f1/versions/v2",
    "epoch": 1,
    "isdefault": true,
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
    "ancestorid": "v1",

    "documenturl": "http://localhost:8181/dirs/d1/files/f1/versions/v2"
  }
}
`)

	XHTTP(t, reg, "POST", "/dirs/d1/files/f1$details", `{"$schema": "http://foo.com"}`,
		201, `{
  "fileid": "f1",
  "versionid": "1",
  "self": "http://localhost:8181/dirs/d1/files/f1/versions/1$details",
  "xid": "/dirs/d1/files/f1/versions/1",
  "epoch": 1,
  "isdefault": true,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
  "ancestorid": "v2",

  "documenturl": "http://localhost:8181/dirs/d1/files/f1/versions/1"
}
`)

	XHTTP(t, reg, "PUT", "/dirs/d1/files/f1$details", `{"$schema": "http://foo.com", "name": "foo"}`,
		200, `{
  "fileid": "f1",
  "versionid": "1",
  "self": "http://localhost:8181/dirs/d1/files/f1$details",
  "xid": "/dirs/d1/files/f1",
  "epoch": 2,
  "name": "foo",
  "isdefault": true,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z",
  "ancestorid": "v2",

  "documenturl": "http://localhost:8181/dirs/d1/files/f1",

  "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
  "versionscount": 3
}
`)

	XHTTP(t, reg, "PATCH", "/dirs/d1/files/f1$details", `{"$schema": "http://foo.com", "name": "foo2"}`,
		200, `{
  "fileid": "f1",
  "versionid": "1",
  "self": "http://localhost:8181/dirs/d1/files/f1$details",
  "xid": "/dirs/d1/files/f1",
  "epoch": 3,
  "name": "foo2",
  "isdefault": true,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z",
  "ancestorid": "v2",

  "documenturl": "http://localhost:8181/dirs/d1/files/f1",

  "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
  "versionscount": 3
}
`)

	XHTTP(t, reg, "POST", "/dirs/d1/files", `{"$schema": "http://foo.com"}`,
		200, `{}
`)

	XHTTP(t, reg, "POST", "/dirs/d1/files", `{"$schema": "http://foo.com", "f2":{}}`,
		200, `{
  "f2": {
    "fileid": "f2",
    "versionid": "1",
    "self": "http://localhost:8181/dirs/d1/files/f2$details",
    "xid": "/dirs/d1/files/f2",
    "epoch": 1,
    "isdefault": true,
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
    "ancestorid": "1",

    "documenturl": "http://localhost:8181/dirs/d1/files/f2",

    "metaurl": "http://localhost:8181/dirs/d1/files/f2/meta",

    "versionsurl": "http://localhost:8181/dirs/d1/files/f2/versions",
    "versionscount": 1
  }
}
`)

	XHTTP(t, reg, "PUT", "/dirs/d1", `{"$schema": "http://foo.com"}`,
		200, `{
  "dirid": "d1",
  "self": "http://localhost:8181/dirs/d1",
  "xid": "/dirs/d1",
  "epoch": 3,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z",

  "filesurl": "http://localhost:8181/dirs/d1/files",
  "filescount": 2
}
`)

	XHTTP(t, reg, "PUT", "/dirs/d1", `{"$schema": "http://foo.com", "name":"d1"}`,
		200, `{
  "dirid": "d1",
  "self": "http://localhost:8181/dirs/d1",
  "xid": "/dirs/d1",
  "epoch": 4,
  "name": "d1",
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z",

  "filesurl": "http://localhost:8181/dirs/d1/files",
  "filescount": 2
}
`)

	XHTTP(t, reg, "PATCH", "/dirs/d1", `{"$schema": "http://foo.com", "name":"d11"}`,
		200, `{
  "dirid": "d1",
  "self": "http://localhost:8181/dirs/d1",
  "xid": "/dirs/d1",
  "epoch": 5,
  "name": "d11",
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z",

  "filesurl": "http://localhost:8181/dirs/d1/files",
  "filescount": 2
}
`)

	XHTTP(t, reg, "POST", "/dirs", `{"$schema": "http://foo.com"}`,
		200, `{}
`)

	XHTTP(t, reg, "POST", "/dirs", `{"$schema": "http://foo.com", "d2":{}}`,
		200, `{
  "d2": {
    "dirid": "d2",
    "self": "http://localhost:8181/dirs/d2",
    "xid": "/dirs/d2",
    "epoch": 1,
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",

    "filesurl": "http://localhost:8181/dirs/d2/files",
    "filescount": 0
  }
}
`)

}

func TestHTTPModelEnum(t *testing.T) {
	reg := NewRegistry("TestHTTPModelEnum")
	defer PassDeleteReg(t, reg)

	XHTTP(t, reg, "PUT", "/", `{
  "modelsource": {
    "groups": {
      "dirs": {
        "singular": "dir",
        "attributes": {
          "strs": {
            "type": "object",
            "enum": [ 1 ]
          }
        }
      }
    }
  }
}
`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: \"groups.dirs.strs\" is not a scalar so \"enum\" is not allowed.",
  "subject": "/model",
  "args": {
    "error_detail": "\"groups.dirs.strs\" is not a scalar so \"enum\" is not allowed"
  },
  "txid": "xxx",
  "source": "e4e59b8a76c4:registry:shared_model:2936"
}
`)

	XHTTP(t, reg, "PUT", "/", `{
  "modelsource": {
    "groups": {
      "dirs": {
        "singular": "dir",
        "attributes": {
          "strs": {
            "type": "integer",
            "enum": [ 1 ]
          }
        }
      }
    }
  }
  ,
  "dirs": {
    "d1": { "strs":  "2" }
  }
}
`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#invalid_attribute",
  "title": "The attribute \"strs\" for \"/dirs/d1\" is not valid: must be an integer.",
  "subject": "/dirs/d1",
  "args": {
    "error_detail": "must be an integer",
    "name": "strs"
  },
  "txid": "xxx",
  "source": "e4e59b8a76c4:registry:entity:2387"
}
`)

	// enum on wrong (old) spot
	XHTTP(t, reg, "PUT", "/", `{
  "modelsource": {
    "groups": {
      "dirs": {
        "singular": "dir",
        "attributes": {
          "strs": {
            "type": "array",
            "item": {
              "type": "integer"
            },
            "enum": [ "1" ]
          }
        }
      }
    }
  }
}
`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: \"groups.dirs.strs\" is not a scalar so \"enum\" is not allowed.",
  "subject": "/model",
  "args": {
    "error_detail": "\"groups.dirs.strs\" is not a scalar so \"enum\" is not allowed"
  },
  "txid": "70b4553379be45fc",
  "source": "6d9cf9acafe0:registry:shared_model:3562"
}
`)

	XHTTP(t, reg, "PUT", "/", `{
  "modelsource": {
    "groups": {
      "dirs": {
        "singular": "dir",
        "attributes": {
          "strs": {
            "type": "array",
            "item": {
              "type": "integer",
              "enum": [ "1" ]
            }
          }
        }
      }
    }
  }
}
`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: \"groups.dirs.strs.item\" enum value \"1\" must be of type \"integer\".",
  "subject": "/model",
  "args": {
    "error_detail": "\"groups.dirs.strs.item\" enum value \"1\" must be of type \"integer\""
  },
  "txid": "xxx",
  "source": "e4e59b8a76c4:registry:shared_model:2944"
}
`)

	XHTTP(t, reg, "PUT", "/", `{
  "modelsource": {
    "groups": {
      "dirs": {
        "singular": "dir",
        "attributes": {
          "strs": {
            "type": "array",
            "item": {
              "type": "integer",
              "enum": [ 1 ]
            }
          }
        }
      }
    }
  },
  "dirs": {
    "d1": { "strs": [ "abc" ] }
  }
}
`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#invalid_attribute",
  "title": "The attribute \"strs[0]\" for \"/dirs/d1\" is not valid: must be an integer.",
  "subject": "/dirs/d1",
  "args": {
    "error_detail": "must be an integer",
    "name": "strs[0]"
  },
  "txid": "xxx",
  "source": "e4e59b8a76c4:registry:entity:2387"
}
`)

	XHTTP(t, reg, "PUT", "/", `{
  "modelsource": {
    "groups": {
      "dirs": {
        "singular": "dir",
        "attributes": {
          "strs": {
            "type": "array",
            "item": {
              "type": "integer",
              "enum": [ 1 ]
            }
          }
        }
      }
    }
  },
  "dirs": {
    "d1": { "strs": 2 }
  }
}
`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#invalid_attribute",
  "title": "The attribute \"strs\" for \"/dirs/d1\" is not valid: must be an array.",
  "subject": "/dirs/d1",
  "args": {
    "error_detail": "must be an array",
    "name": "strs"
  },
  "txid": "xxx",
  "source": "e4e59b8a76c4:registry:entity:2324"
}
`)

	XHTTP(t, reg, "PUT", "/", `{
  "modelsource": {
    "groups": {
      "dirs": {
        "singular": "dir",
        "attributes": {
          "strs": {
            "type": "array",
            "item": {
              "type": "integer",
              "enum": [ 1 ],
              "strict": false
            }
          }
        }
      }
    }
  },
  "dirs": {
    "d1": { "strs": [ 2 ] }
  }
}
`, 200, `*`)

	XHTTP(t, reg, "PUT", "/", `{
  "modelsource": {
    "groups": {
      "dirs": {
        "singular": "dir",
        "attributes": {
          "strs": {
            "type": "array",
            "item": {
              "type": "integer",
              "enum": [ 1 ]
            }
          }
        }
      }
    }
  },
  "dirs": {
    "d1": { "strs": [ 2 ] }
  }
}
`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#invalid_attribute",
  "title": "The attribute \"strs[0]\" for \"/dirs/d1\" is not valid: value (2) must be one of the enum values: 1.",
  "subject": "/dirs/d1",
  "args": {
    "error_detail": "value (2) must be one of the enum values: 1",
    "name": "strs[0]"
  },
  "txid": "xxx",
  "source": "e4e59b8a76c4:registry:entity:2589"
}
`)

	XHTTP(t, reg, "PUT", "/", `{
  "modelsource": {
    "groups": {
      "dirs": {
        "singular": "dir",
        "attributes": {
          "strs": {
            "type": "array",
            "item": {
              "type": "integer",
              "enum": [ 2, 3 ]
            }
          }
        }
      }
    }
  },
  "dirs": {
    "d1": { "strs": [ 3, 2 ] }
  }
}
`, 200, `*`)

	XHTTP(t, reg, "PUT", "/", `{
  "modelsource": {
    "groups": {
      "dirs": {
        "singular": "dir",
        "attributes": {
          "strs": {
            "type": "array",
            "item": {
              "type": "string",
              "enum": { "1" : "2" }
            }
          }
        }
      }
    }
  },
  "dirs": {
    "d1": { "strs": [ "zzz", "bbb" ] },
    "d2": { "strs": [ "aaa", "bbb" ] }
  }
}
`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#parsing_data",
  "title": "There was an error parsing \"model\": path '.groups[\"dirs\"].attributes[\"strs\"].item.enum': expected \"slice\", got \"object\".",
  "subject": "model",
  "args": {
    "error_detail": "path '.groups[\"dirs\"].attributes[\"strs\"].item.enum': expected \"slice\", got \"object\""
  },
  "txid": "xxx",
  "source": "ea3e12b9fede:registry:shared_model:277"
}
`)

	// make sure empty enum is ok - strict=false
	XHTTP(t, reg, "PUT", "/", `{
  "modelsource": {
    "groups": {
      "dirs": {
        "singular": "dir",
        "attributes": {
          "ints": {
            "type": "integer",
            "enum": [],
            "strict": false
          }
        }
      }
    }
  },
  "dirs": {
    "d1": { "ints": 1 }
  }
}
`, 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestHTTPModelEnum",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 4,
  "createdat": "2026-06-09T16:56:01.827574966Z",
  "modifiedat": "2026-06-09T16:56:01.939136182Z",

  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 1
}
`)

	// make sure empty enum is ok - strict=true
	XHTTP(t, reg, "PUT", "/", `{
  "modelsource": {
    "groups": {
      "dirs": {
        "singular": "dir",
        "attributes": {
          "ints": {
            "type": "integer",
            "enum": [],
            "strict": true
          }
        }
      }
    }
  },
  "dirs": {
    "d1": { "ints": 1 }
  }
}
`, 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestHTTPModelEnum",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 5,
  "createdat": "2026-06-09T16:56:01.827574966Z",
  "modifiedat": "2026-06-09T16:56:01.939136182Z",

  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 1
}
`)

	// empty enum, strict is ignored so no check to ensure default is in enum
	XHTTP(t, reg, "PUT", "/", `{
  "modelsource": {
    "groups": {
      "dirs": {
        "singular": "dir",
        "attributes": {
          "ints": {
            "type": "integer",
            "enum": [],
            "strict": true,
            "required": true,
            "default": 2
          }
        }
      }
    }
  },
  "dirs": {
    "d1": { "ints": 1 }
  }
}
`, 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestHTTPModelEnum",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 6,
  "createdat": "2026-06-09T16:59:10.315187203Z",
  "modifiedat": "2026-06-09T16:59:10.496141617Z",

  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 1
}
`)

	// make sure default is within enum - pass
	XHTTP(t, reg, "PUT", "/", `{
  "modelsource": {
    "groups": {
      "dirs": {
        "singular": "dir",
        "attributes": {
          "ints": {
            "type": "integer",
            "enum": [ 3, 1, 2 ],
            "strict": true,
            "required": true,
            "default": 2
          }
        }
      }
    }
  },
  "dirs": {
    "d1": { "ints": 1 }
  }
}
`, 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestHTTPModelEnum",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 7,
  "createdat": "2026-06-09T16:59:28.679927193Z",
  "modifiedat": "2026-06-09T16:59:28.859396573Z",

  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 1
}
`)

	// make sure default is within enum - fail
	XHTTP(t, reg, "PUT", "/", `{
  "modelsource": {
    "groups": {
      "dirs": {
        "singular": "dir",
        "attributes": {
          "ints": {
            "type": "integer",
            "enum": [ 3, 1, 2 ],
            "strict": true,
            "required": true,
            "default": 5
          }
        }
      }
    }
  },
  "dirs": {
    "d1": { "ints": 3 }
  }
}
`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: \"groups.dirs.ints\" default value \"5\" must be one of the specified enum values (3, 1, 2) since \"strict\" is \"true\".",
  "subject": "/model",
  "args": {
    "error_detail": "\"groups.dirs.ints\" default value \"5\" must be one of the specified enum values (3, 1, 2) since \"strict\" is \"true\""
  },
  "txid": "xxx",
  "source": "08e2e2f5ead9:registry:shared_model:3354"
}
`)

	// same but do it with a spec defined attr - first pass (no enum)
	XHTTP(t, reg, "PUT", "/?inline=dirs.files.meta", `{
  "modelsource": {
    "groups": {
      "dirs": {
        "singular": "dir",
        "resources": {
          "files": {
            "singular": "file",
            "metaattributes": {
              "defaultversionsticky": {
                "type": "boolean",
                "required": true,
                "default": true
              }
            }
          }
        }
      }
    }
  },
  "dirs": {
    "d1": {
      "files": {
        "f1": {
          "meta": {
            "defaultversionsticky": true
          }
        }
      }
    }
  }
}
`, 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestHTTPModelEnum",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 8,
  "createdat": "2026-06-09T17:06:18.951828521Z",
  "modifiedat": "2026-06-09T17:06:19.160126764Z",

  "dirs": {
    "d1": {
      "dirid": "d1",
      "self": "http://localhost:8181/dirs/d1",
      "xid": "/dirs/d1",
      "epoch": 7,
      "createdat": "2026-06-09T17:06:18.996549746Z",
      "modifiedat": "2026-06-09T17:06:19.160126764Z",

      "files": {
        "f1": {
          "fileid": "f1",
          "versionid": "1",
          "self": "http://localhost:8181/dirs/d1/files/f1$details",
          "xid": "/dirs/d1/files/f1",
          "epoch": 1,
          "isdefault": true,
          "createdat": "2026-06-09T17:06:19.160126764Z",
          "modifiedat": "2026-06-09T17:06:19.160126764Z",
          "ancestorid": "1",

          "documenturl": "http://localhost:8181/dirs/d1/files/f1",

          "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",
          "meta": {
            "fileid": "f1",
            "self": "http://localhost:8181/dirs/d1/files/f1/meta",
            "xid": "/dirs/d1/files/f1/meta",
            "epoch": 1,
            "createdat": "2026-06-09T17:06:19.160126764Z",
            "modifiedat": "2026-06-09T17:06:19.160126764Z",
            "readonly": false,

            "defaultversionid": "1",
            "defaultversionurl": "http://localhost:8181/dirs/d1/files/f1/versions/1$details",
            "defaultversionsticky": true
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

	// same but do it with a spec defined attr - fail
	XHTTP(t, reg, "PUT", "/", `{
  "modelsource": {
    "groups": {
      "dirs": {
        "singular": "dir",
        "resources": {
          "files": {
            "singular": "file",
            "metaattributes": {
              "defaultversionsticky": {
                "enum": [ false ],
                "type": "boolean",
                "required": true,
                "default": true
              }
            }
          }
        }
      }
    }
  },
  "dirs": {
    "d1": {
      "files": {
        "f1": {
          "meta": {
            "defaultversionsticky": true
          }
        }
      }
    }
  }
}
`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: \"groups.dirs.resources.files.defaultversionsticky\" default value \"true\" must be one of the specified enum values (false) since \"strict\" is \"true\".",
  "subject": "/model",
  "args": {
    "error_detail": "\"groups.dirs.resources.files.defaultversionsticky\" default value \"true\" must be one of the specified enum values (false) since \"strict\" is \"true\""
  },
  "txid": "xxx",
  "source": "08e2e2f5ead9:registry:shared_model:3354"
}
`)

	// Not really a model test but for completeness - try to set sticky and fail
	XHTTP(t, reg, "PUT", "/", `{
  "modelsource": {
    "groups": {
      "dirs": {
        "singular": "dir",
        "resources": {
          "files": {
            "singular": "file",
            "metaattributes": {
              "defaultversionsticky": {
                "enum": [ false ],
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
      "files": {
        "f1": {
          "meta": {
            "defaultversionsticky": true
          }
        }
      }
    }
  }
}
`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#invalid_attribute",
  "title": "The attribute \"defaultversionsticky\" for \"/dirs/d1/files/f1/meta\" is not valid: value (true) must be one of the enum values: false.",
  "subject": "/dirs/d1/files/f1/meta",
  "args": {
    "error_detail": "value (true) must be one of the enum values: false",
    "name": "defaultversionsticky"
  },
  "txid": "xxx",
  "source": "08e2e2f5ead9:registry:entity:2919"
}
`)

	// Trying to set model.sticky to false should error on f1 since it's true
	XHTTP(t, reg, "PUT", "/", `{
  "modelsource": {
    "groups": {
      "dirs": {
        "singular": "dir",
        "resources": {
          "files": {
            "singular": "file",
            "metaattributes": {
              "defaultversionsticky": {
                "enum": [ false ],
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
}`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#invalid_attribute",
  "title": "The attribute \"defaultversionsticky\" for \"/dirs/d1/files/f1/meta\" is not valid: value (true) must be one of the enum values: false.",
  "subject": "/dirs/d1/files/f1/meta",
  "args": {
    "error_detail": "value (true) must be one of the enum values: false",
    "name": "defaultversionsticky"
  },
  "txid": "xxx",
  "source": "08e2e2f5ead9:registry:entity:2927"
}
`)

	// Remove data so tests start from scratch
	XHTTP(t, reg, "DELETE", "/dirs", ``, 204, ``)

	// Not really a model test but for completeness - let it default to false
	XHTTP(t, reg, "PUT", "/", `{
  "modelsource": {
    "groups": {
      "dirs": {
        "singular": "dir",
        "resources": {
          "files": {
            "singular": "file",
            "metaattributes": {
              "defaultversionsticky": {
                "enum": [ false ],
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
      "files": {
        "f1": {}
      }
    }
  }
}
`, 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestHTTPModelEnum",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 10,
  "createdat": "2026-06-09T17:18:12.673276374Z",
  "modifiedat": "2026-06-09T17:18:12.98922291Z",

  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 1
}
`)

	// Delete the "files" data first - the next model update below drops
	// the "files" Resource type entirely, and a model update is no longer
	// allowed to silently delete live entities of a removed type.
	XHTTP(t, reg, "DELETE", "/dirs/d1/files/f1", ``, 204, ``)

	// Verify enum for arrays
	XHTTP(t, reg, "PUT", "/", `{
  "modelsource": {
    "groups": {
      "dirs": {
        "singular": "dir",
        "attributes": {
          "strs": {
            "type": "array",
            "item": {
              "type": "integer",
              "enum": [ 1 ]
            }
          }
        }
      }
    }
  },
  "dirs": {
    "d1": {
      "strs": [ 3 ]
    }
  }
}
`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#invalid_attribute",
  "title": "The attribute \"strs[0]\" for \"/dirs/d1\" is not valid: value (3) must be one of the enum values: 1.",
  "subject": "/dirs/d1",
  "args": {
    "error_detail": "value (3) must be one of the enum values: 1",
    "name": "strs[0]"
  },
  "txid": "xxx",
  "source": "3ba414aa22c1:registry:entity:2929"
}
`)

	XHTTP(t, reg, "PUT", "/", `{
  "modelsource": {
    "groups": {
      "dirs": {
        "singular": "dir",
        "attributes": {
          "strs": {
            "type": "map",
            "item": {
              "type": "integer",
              "enum": [ 1 ]
            }
          }
        }
      }
    }
  },
  "dirs": {
    "d1": {
      "strs": {
        "s1": 66
      }
    }
  }
}
`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#invalid_attribute",
  "title": "The attribute \"strs.s1\" for \"/dirs/d1\" is not valid: value (66) must be one of the enum values: 1.",
  "subject": "/dirs/d1",
  "args": {
    "error_detail": "value (66) must be one of the enum values: 1",
    "name": "strs.s1"
  },
  "txid": "xxx",
  "source": "3ba414aa22c1:registry:entity:2936"
}
`)

}

func TestHTTPBinaryFlag(t *testing.T) {
	reg := NewRegistry("TestHTTPBinaryFlag")
	defer PassDeleteReg(t, reg)

	XHTTP(t, reg, "PUT", "/modelsource", MODEL_DIRS, 200, MODEL_DIRS+"\n")

	XHTTP(t, reg, "PUT", "/dirs/d1/files/f1$details?inline=file", `{
  "file": { "attr": "value" }
}`, 201, `{
  "fileid": "f1",
  "versionid": "1",
  "self": "http://localhost:8181/dirs/d1/files/f1$details",
  "xid": "/dirs/d1/files/f1",
  "epoch": 1,
  "isdefault": true,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
  "ancestorid": "1",
  "contenttype": "application/json",

  "file": {
    "attr": "value"
  },
  "documenturl": "http://localhost:8181/dirs/d1/files/f1",

  "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
  "versionscount": 1
}
`)

	XHTTP(t, reg, "GET", "/dirs/d1/files/f1$details?inline=file&binary", ``, 200, `{
  "fileid": "f1",
  "versionid": "1",
  "self": "http://localhost:8181/dirs/d1/files/f1$details",
  "xid": "/dirs/d1/files/f1",
  "epoch": 1,
  "isdefault": true,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
  "ancestorid": "1",
  "contenttype": "application/json",

  "filebase64": "ewogICJhdHRyIjogInZhbHVlIgp9",
  "documenturl": "http://localhost:8181/dirs/d1/files/f1",

  "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
  "versionscount": 1
}
`)

	XHTTP(t, reg, "GET", "/dirs/d1?inline=files.file&binary", ``, 200, `{
  "dirid": "d1",
  "self": "http://localhost:8181/dirs/d1",
  "xid": "/dirs/d1",
  "epoch": 1,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:01Z",

  "files": {
    "f1": {
      "fileid": "f1",
      "versionid": "1",
      "self": "http://localhost:8181/dirs/d1/files/f1$details",
      "xid": "/dirs/d1/files/f1",
      "epoch": 1,
      "isdefault": true,
      "createdat": "YYYY-MM-DDTHH:MM:01Z",
      "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
      "ancestorid": "1",
      "contenttype": "application/json",

      "filebase64": "ewogICJhdHRyIjogInZhbHVlIgp9",
      "documenturl": "http://localhost:8181/dirs/d1/files/f1",

      "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",

      "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
      "versionscount": 1
    }
  },
  "filesurl": "http://localhost:8181/dirs/d1/files",
  "filescount": 1
}
`)
}

func TestHTTPVersWithResLevel(t *testing.T) {
	reg := NewRegistry("TestHTTPVersWithResLevel")
	defer PassDeleteReg(t, reg)

	XHTTP(t, reg, "PUT", "/modelsource", MODEL_DIRS_NODOC, 200, MODEL_DIRS_NODOC+"\n")

	// baseline
	XHTTP(t, reg, "POST", "/dirs/d1/files/f1", `{}`, 201, `{
  "fileid": "f1",
  "versionid": "1",
  "self": "http://localhost:8181/dirs/d1/files/f1/versions/1",
  "xid": "/dirs/d1/files/f1/versions/1",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2025-12-03T17:53:46.352304439Z",
  "modifiedat": "2025-12-03T17:53:46.352304439Z",
  "ancestorid": "1"
}
`)

	XHTTP(t, reg, "POST", "/dirs/d1/files/f1", `{
      "meta": {},
      "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",
      "versions": { "v1": {}},
      "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
      "versionscount": 1
    }`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#unknown_attribute",
  "title": "An unknown attribute (meta) was specified for \"/dirs/d1/files/f1/versions/2\".",
  "detail": "Full list: meta,metaurl,versions,versionscount,versionsurl.",
  "subject": "/dirs/d1/files/f1/versions/2",
  "args": {
    "name": "meta"
  },
  "txid": "xxx",
  "source": "65b92b8c0e3b:registry:entity:2201"
}
`)

	XHTTP(t, reg, "POST", "/dirs/d1/files/f1", `{}`, 201, `{
  "fileid": "f1",
  "versionid": "2",
  "self": "http://localhost:8181/dirs/d1/files/f1/versions/2",
  "xid": "/dirs/d1/files/f1/versions/2",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2025-12-03T17:55:48.017636397Z",
  "modifiedat": "2025-12-03T17:55:48.017636397Z",
  "ancestorid": "1"
}
`)

	XHTTP(t, reg, "POST", "/dirs/d1/files/f1", `{
      "versionid": "2"
    }`, 200, `{
  "fileid": "f1",
  "versionid": "2",
  "self": "http://localhost:8181/dirs/d1/files/f1/versions/2",
  "xid": "/dirs/d1/files/f1/versions/2",
  "epoch": 2,
  "isdefault": true,
  "createdat": "2025-12-03T17:55:48.017636397Z",
  "modifiedat": "2025-12-03T17:55:48.017636399Z",
  "ancestorid": "1"
}
`)

	XHTTP(t, reg, "POST", "/dirs/d1/files/f1", `{
      "foo": "http://localhost:8181/dirs/d1/files/f1/meta"
    }`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#unknown_attribute",
  "title": "An unknown attribute (foo) was specified for \"/dirs/d1/files/f1/versions/3\".",
  "subject": "/dirs/d1/files/f1/versions/3",
  "args": {
    "name": "foo"
  },
  "txid": "xxx",
  "source": ":registry:entity:2198"
}
`)
}

func TestHTTPIgnore(t *testing.T) {
	reg := NewRegistry("TestHTTPIgnore")
	defer PassDeleteReg(t, reg)

	XHTTP(t, reg, "PUT", "/modelsource", MODEL_DIRS_NODOC, 200, MODEL_DIRS_NODOC+"\n")

	XHTTP(t, reg, "PUT", "/dirs/d1/files/f1", `{}`, 201, `*`)

	// capabilities, defaultversionid, defaultversionsticky, epoch, id
	// modelsource, readonly

	// Make sure things will fails w/o ?ignore
	XHTTP(t, reg, "PATCH", "/", `{"capabilities": 123}`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#capability_error",
  "title": "There was an error in the capabilities provided: error parsing data: path '': expected \"struct\", got \"number\".",
  "subject": "/capabilities",
  "args": {
    "error_detail": "error parsing data: path '': expected \"struct\", got \"number\""
  },
  "txid": "xxx",
  "source": "49e8ae95bbff:common:capabilities:458"
}
`)
	XHTTP(t, reg, "PATCH", "/", `{"modelsource": 123}`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: error parsing JSON: path '': expected \"map\", got \"number\".",
  "args": {
    "error_detail": "error parsing JSON: path '': expected \"map\", got \"number\""
  },
  "txid": "xxx",
  "source": ":common:utils:413"
}
`)

	XHTTP(t, reg, "PATCH", "/?ignore=capabilities", `{"capabilities": 123}`,
		200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestHTTPIgnore",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 4,
  "createdat": "2025-12-05T16:07:11.927880184Z",
  "modifiedat": "2025-12-05T16:07:12.001535569Z",

  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 1
}
`)
	XHTTP(t, reg, "PATCH", "/?ignore=modelsource", `{"modelsource": 123}`,
		200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestHTTPIgnore",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 5,
  "createdat": "2025-12-05T16:07:11.927880184Z",
  "modifiedat": "2025-12-05T16:07:12.001535569Z",

  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 1
}
`)

	// Make sure we don't ignore defaultversionid first
	XHTTP(t, reg, "PATCH", "/dirs/d1/files/f1",
		`{
           "meta": {
             "defaultversionid": "1"
           },
           "versions": {
             "v2": {}
           }
         }`,
		200, `{
  "fileid": "f1",
  "versionid": "1",
  "self": "http://localhost:8181/dirs/d1/files/f1",
  "xid": "/dirs/d1/files/f1",
  "epoch": 2,
  "isdefault": true,
  "createdat": "2025-12-05T16:13:41.780574738Z",
  "modifiedat": "2025-12-05T16:13:41.863143679Z",
  "ancestorid": "1",

  "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
  "versionscount": 2
}
`)

	// Now test it ignoring it (and make sure we don't ignore sticky)
	XHTTP(t, reg, "PATCH", "/dirs/d1/files/f1?inline=meta&ignore=defaultversionid",
		`{
           "meta": {
             "defaultversionid": "v2",
             "defaultversionsticky": false
           },
           "versions": {
             "v3": {}
           }
         }`,
		200, `{
  "fileid": "f1",
  "versionid": "v3",
  "self": "http://localhost:8181/dirs/d1/files/f1",
  "xid": "/dirs/d1/files/f1",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2025-12-05T16:20:10.050593114Z",
  "modifiedat": "2025-12-05T16:20:10.050593114Z",
  "ancestorid": "v2",

  "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",
  "meta": {
    "fileid": "f1",
    "self": "http://localhost:8181/dirs/d1/files/f1/meta",
    "xid": "/dirs/d1/files/f1/meta",
    "epoch": 3,
    "createdat": "YYYY-MM-DDTHH:MM:02Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
    "readonly": false,

    "defaultversionid": "v3",
    "defaultversionurl": "http://localhost:8181/dirs/d1/files/f1/versions/v3",
    "defaultversionsticky": false
  },

  "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
  "versionscount": 3
}
`)

	// Now test ignore defaultversionsticky
	XHTTP(t, reg, "PATCH", "/dirs/d1/files/f1?inline=meta&ignore=defaultversionsticky",
		`{
           "meta": {
             "defaultversionsticky": true
           },
           "versions": {"v4":{}}
         }`,
		200, `{
  "fileid": "f1",
  "versionid": "v4",
  "self": "http://localhost:8181/dirs/d1/files/f1",
  "xid": "/dirs/d1/files/f1",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2025-12-05T17:01:19.90283273Z",
  "modifiedat": "2025-12-05T17:01:19.90283273Z",
  "ancestorid": "v3",

  "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",
  "meta": {
    "fileid": "f1",
    "self": "http://localhost:8181/dirs/d1/files/f1/meta",
    "xid": "/dirs/d1/files/f1/meta",
    "epoch": 4,
    "createdat": "2025-12-05T17:01:19.742647723Z",
    "modifiedat": "2025-12-05T17:01:19.90283273Z",
    "readonly": false,

    "defaultversionid": "v4",
    "defaultversionurl": "http://localhost:8181/dirs/d1/files/f1/versions/v4",
    "defaultversionsticky": false
  },

  "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
  "versionscount": 4
}
`)

	// Now test ignore epoch
	XHTTP(t, reg, "PUT", "/dirs/d1/files/f1/versions/1", `{
      "epoch": 5
    }`,
		400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#mismatched_epoch",
  "title": "The specified epoch value (5) for \"/dirs/d1/files/f1/versions/1\" does not match its current value (3).",
  "subject": "/dirs/d1/files/f1/versions/1",
  "args": {
    "bad_epoch": "5",
    "epoch": "3"
  },
  "txid": "xxx",
  "source": ":registry:entity:1005"
}
`)

	XHTTP(t, reg, "PUT", "/dirs/d1/files/f1/versions/1?ignore=epoch", `{
      "epoch":5
    }`,
		200, `{
  "fileid": "f1",
  "versionid": "1",
  "self": "http://localhost:8181/dirs/d1/files/f1/versions/1",
  "xid": "/dirs/d1/files/f1/versions/1",
  "epoch": 4,
  "isdefault": false,
  "createdat": "2025-12-08T20:17:53.420127887Z",
  "modifiedat": "2025-12-08T20:17:53.616724998Z",
  "ancestorid": "1"
}
`)

	XHTTP(t, reg, "DELETE", "/dirs/d1/files/f1/versions/v4?epoch=99", ``,
		400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#mismatched_epoch",
  "title": "The specified epoch value (99) for \"/dirs/d1/files/f1/versions/v4\" does not match its current value (1).",
  "subject": "/dirs/d1/files/f1/versions/v4",
  "args": {
    "bad_epoch": "99",
    "epoch": "1"
  },
  "txid": "xxx",
  "source": ":registry:httpStuff:2854"
}
`)

	XHTTP(t, reg, "DELETE", "/dirs/d1/files/f1/versions/v3?epoch=99&ignore=epoch", ``,
		204, ``)

	// v3 (v4's ancestor) was just deleted, so v4 becomes a root, but it's
	// still the newest (createdat-wise) Version not referenced as anyone
	// else's ancestor, so it MUST remain the default version - not v2.
	XHTTP(t, reg, "GET", "/dirs/d1/files/f1?inline=meta", ``,
		200, `{
  "fileid": "f1",
  "versionid": "v4",
  "self": "http://localhost:8181/dirs/d1/files/f1",
  "xid": "/dirs/d1/files/f1",
  "epoch": 2,
  "isdefault": true,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z",
  "ancestorid": "v4",

  "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",
  "meta": {
    "fileid": "f1",
    "self": "http://localhost:8181/dirs/d1/files/f1/meta",
    "xid": "/dirs/d1/files/f1/meta",
    "epoch": 5,
    "createdat": "YYYY-MM-DDTHH:MM:03Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:02Z",
    "readonly": false,

    "defaultversionid": "v4",
    "defaultversionurl": "http://localhost:8181/dirs/d1/files/f1/versions/v4",
    "defaultversionsticky": false
  },

  "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
  "versionscount": 3
}
`)

	XHTTP(t, reg, "POST", "/dirs/d1/files/f1/versions", `{
       "v1": { "epoch": 97 },
       "v2": { "epoch": 99 }
    }`, // notice 'v1' is new
		400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#mismatched_epoch",
  "title": "The specified epoch value (99) for \"/dirs/d1/files/f1/versions/v2\" does not match its current value (1).",
  "subject": "/dirs/d1/files/f1/versions/v2",
  "args": {
    "bad_epoch": "99",
    "epoch": "1"
  },
  "txid": "xxx",
  "source": ":registry:entity:1005"
}
`)

	XHTTP(t, reg, "POST", "/dirs/d1/files/f1/versions", `{
       "1": { "epoch": 97 },
       "v2": { "epoch": 1 }
    }`,
		400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#mismatched_epoch",
  "title": "The specified epoch value (97) for \"/dirs/d1/files/f1/versions/1\" does not match its current value (4).",
  "subject": "/dirs/d1/files/f1/versions/1",
  "args": {
    "bad_epoch": "97",
    "epoch": "4"
  },
  "txid": "xxx",
  "source": ":registry:entity:1005"
}
`)

	XHTTP(t, reg, "POST", "/dirs/d1/files/f1/versions?ignore=epoch", `{
       "1": { "epoch": 97 },
       "v2": { "epoch": 1 }
    }`,
		200, `{
  "1": {
    "fileid": "f1",
    "versionid": "1",
    "self": "http://localhost:8181/dirs/d1/files/f1/versions/1",
    "xid": "/dirs/d1/files/f1/versions/1",
    "epoch": 5,
    "isdefault": false,
    "createdat": "2025-12-08T20:22:59.455521175Z",
    "modifiedat": "2025-12-08T20:22:59.702769064Z",
    "ancestorid": "1"
  },
  "v2": {
    "fileid": "f1",
    "versionid": "v2",
    "self": "http://localhost:8181/dirs/d1/files/f1/versions/v2",
    "xid": "/dirs/d1/files/f1/versions/v2",
    "epoch": 2,
    "isdefault": false,
    "createdat": "2025-12-08T20:22:59.538173885Z",
    "modifiedat": "2025-12-08T20:22:59.702769064Z",
    "ancestorid": "1"
  }
}
`)

	XHTTP(t, reg, "DELETE", "/dirs/d1/files/f1/versions", `{
      "1":{"epoch": 55},
      "v3":{"epoch": 2}
    }`,
		400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#mismatched_epoch",
  "title": "The specified epoch value (55) for \"/dirs/d1/files/f1/versions/1\" does not match its current value (5).",
  "subject": "/dirs/d1/files/f1/versions/1",
  "args": {
    "bad_epoch": "55",
    "epoch": "5"
  },
  "txid": "xxx",
  "source": ":registry:httpStuff:3131"
}
`)

	XHTTP(t, reg, "DELETE", "/dirs/d1/files/f1/versions?ignore=epoch", `{
      "1":{"epoch": 55},
      "v3":{"epoch": 2}
    }`,
		204, ``)

	XHTTP(t, reg, "PUT", "/dirs/d1/files/f1", `{
      "epoch": 5
    }`,
		400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#mismatched_epoch",
  "title": "The specified epoch value (5) for \"/dirs/d1/files/f1/versions/v4\" does not match its current value (2).",
  "subject": "/dirs/d1/files/f1/versions/v4",
  "args": {
    "bad_epoch": "5",
    "epoch": "2"
  },
  "txid": "xxx",
  "source": ":registry:entity:1005"
}
`)

	XHTTP(t, reg, "PUT", "/dirs/d1/files/f1?ignore=epoch", `{
      "epoch": 5
    }`,
		200, `{
  "fileid": "f1",
  "versionid": "v4",
  "self": "http://localhost:8181/dirs/d1/files/f1",
  "xid": "/dirs/d1/files/f1",
  "epoch": 3,
  "isdefault": true,
  "createdat": "2025-12-08T22:18:22.918241199Z",
  "modifiedat": "2025-12-08T22:18:22.990276877Z",
  "ancestorid": "v4",

  "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
  "versionscount": 2
}
`)

	XHTTP(t, reg, "PUT", "/dirs/d1/files/f3", `{}`, 201, "*")
	XHTTP(t, reg, "DELETE", "/dirs/d1/files/f3?epoch=55", ``,
		400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#mismatched_epoch",
  "title": "The specified epoch value (55) for \"/dirs/d1/files/f3/meta\" does not match its current value (1).",
  "subject": "/dirs/d1/files/f3/meta",
  "args": {
    "bad_epoch": "55",
    "epoch": "1"
  },
  "txid": "xxx",
  "source": ":registry:httpStuff:2811"
}
`)
	XHTTP(t, reg, "DELETE", "/dirs/d1/files/f3?epoch=55&ignore=epoch", ``,
		204, ``)

	XHTTP(t, reg, "POST", "/dirs/d1/files", `{
      "f1": { "epoch": 99 },
      "f2": { "epoch": 100 }
    }`,
		400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#mismatched_epoch",
  "title": "The specified epoch value (99) for \"/dirs/d1/files/f1/versions/v4\" does not match its current value (3).",
  "subject": "/dirs/d1/files/f1/versions/v4",
  "args": {
    "bad_epoch": "99",
    "epoch": "3"
  },
  "txid": "xxx",
  "source": ":registry:entity:1005"
}
`)

	XHTTP(t, reg, "POST", "/dirs/d1/files?ignore=epoch", `{
      "f1": { "epoch": 99 },
      "f2": { "epoch": 100 }
    }`,
		200, `{
  "f1": {
    "fileid": "f1",
    "versionid": "v4",
    "self": "http://localhost:8181/dirs/d1/files/f1",
    "xid": "/dirs/d1/files/f1",
    "epoch": 4,
    "isdefault": true,
    "createdat": "2025-12-08T22:20:35.236037978Z",
    "modifiedat": "2025-12-08T22:20:35.469669475Z",
    "ancestorid": "v4",

    "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",

    "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
    "versionscount": 2
  },
  "f2": {
    "fileid": "f2",
    "versionid": "1",
    "self": "http://localhost:8181/dirs/d1/files/f2",
    "xid": "/dirs/d1/files/f2",
    "epoch": 1,
    "isdefault": true,
    "createdat": "2025-12-08T22:20:35.469669475Z",
    "modifiedat": "2025-12-08T22:20:35.469669475Z",
    "ancestorid": "1",

    "metaurl": "http://localhost:8181/dirs/d1/files/f2/meta",

    "versionsurl": "http://localhost:8181/dirs/d1/files/f2/versions",
    "versionscount": 1
  }
}
`)

	XHTTP(t, reg, "PUT", "/dirs/d1/files/f3", `{}`, 201, "*")
	XHTTP(t, reg, "DELETE", "/dirs/d1/files", `{
      "f3": { "epoch": 55 }
    }`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#misplaced_epoch",
  "title": "The specified \"epoch\" value for \"/dirs/d1/files/f3\" needs to be within a \"meta\" entity.",
  "subject": "/dirs/d1/files/f3",
  "txid": "xxx",
  "source": ":registry:httpStuff:3052"
}
`)

	// Even if ignore, it's still bad
	XHTTP(t, reg, "DELETE", "/dirs/d1/files?ignore=epoch", `{
      "f3": { "epoch": 55 }
    }`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#misplaced_epoch",
  "title": "The specified \"epoch\" value for \"/dirs/d1/files/f3\" needs to be within a \"meta\" entity.",
  "subject": "/dirs/d1/files/f3",
  "txid": "xxx",
  "source": ":registry:httpStuff:3052"
}
`)

	XHTTP(t, reg, "DELETE", "/dirs/d1/files", `{
      "f3": { "meta": { "epoch": 55 } }
    }`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#mismatched_epoch",
  "title": "The specified epoch value (55) for \"/dirs/d1/files/f3/meta\" does not match its current value (1).",
  "subject": "/dirs/d1/files/f3/meta",
  "args": {
    "bad_epoch": "55",
    "epoch": "1"
  },
  "txid": "xxx",
  "source": ":registry:httpStuff:3045"
}
`)
	XHTTP(t, reg, "DELETE", "/dirs/d1/files?ignore=epoch", `{
      "f3": { "meta": { "epoch": 55 } }
    }`, 204, ``)

	XHTTP(t, reg, "POST", "/dirs/d1", `{
      "files": { "f1": { "epoch": 99 } }
    }
    `,
		400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#mismatched_epoch",
  "title": "The specified epoch value (99) for \"/dirs/d1/files/f1/versions/v4\" does not match its current value (4).",
  "subject": "/dirs/d1/files/f1/versions/v4",
  "args": {
    "bad_epoch": "99",
    "epoch": "4"
  },
  "txid": "xxx",
  "source": ":registry:entity:1005"
}
`)

	XHTTP(t, reg, "POST", "/dirs/d1?ignore=epoch", `{
      "files": { "f1": { "epoch": 99 } }
    }
    `,
		200, `{
  "files": {
    "f1": {
      "fileid": "f1",
      "versionid": "v4",
      "self": "http://localhost:8181/dirs/d1/files/f1",
      "xid": "/dirs/d1/files/f1",
      "epoch": 5,
      "isdefault": true,
      "createdat": "2025-12-08T22:21:30.042516157Z",
      "modifiedat": "2025-12-08T22:21:30.331699755Z",
      "ancestorid": "v4",

      "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",

      "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
      "versionscount": 2
    }
  }
}
`)

	XHTTP(t, reg, "PUT", "/dirs/d3", `{}`, 201, `*`)
	XHTTP(t, reg, "DELETE", "/dirs/d3?epoch=55", ``, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#mismatched_epoch",
  "title": "The specified epoch value (55) for \"/dirs/d3\" does not match its current value (1).",
  "subject": "/dirs/d3",
  "args": {
    "bad_epoch": "55",
    "epoch": "1"
  },
  "txid": "xxx",
  "source": ":registry:httpStuff:2762"
}
`)
	XHTTP(t, reg, "DELETE", "/dirs/d3?epoch=55&ignore=epoch", `{
      "epoch": 55
    }`, 204, ``)

	XHTTP(t, reg, "POST", "/dirs", `{
      "d1": { "epoch": 99 },
      "d2": { "epoch": 66 }
    }
    `,
		400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#mismatched_epoch",
  "title": "The specified epoch value (99) for \"/dirs/d1\" does not match its current value (6).",
  "subject": "/dirs/d1",
  "args": {
    "bad_epoch": "99",
    "epoch": "6"
  },
  "txid": "xxx",
  "source": ":registry:entity:1005"
}
`)

	XHTTP(t, reg, "POST", "/dirs?ignore=epoch", `{
      "d1": { "epoch": 99 },
      "d2": { "epoch": 66 }
    }
    `,
		200, `{
  "d1": {
    "dirid": "d1",
    "self": "http://localhost:8181/dirs/d1",
    "xid": "/dirs/d1",
    "epoch": 7,
    "createdat": "2025-12-08T22:31:21.035152366Z",
    "modifiedat": "2025-12-08T22:31:21.686598709Z",

    "filesurl": "http://localhost:8181/dirs/d1/files",
    "filescount": 2
  },
  "d2": {
    "dirid": "d2",
    "self": "http://localhost:8181/dirs/d2",
    "xid": "/dirs/d2",
    "epoch": 1,
    "createdat": "2025-12-08T22:31:21.686598709Z",
    "modifiedat": "2025-12-08T22:31:21.686598709Z",

    "filesurl": "http://localhost:8181/dirs/d2/files",
    "filescount": 0
  }
}
`)

	XHTTP(t, reg, "PUT", "/dirs/d3", `{}`, 201, `*`)
	XHTTP(t, reg, "DELETE", "/dirs", `{
      "d3": { "epoch": 55 },
      "d4": { "epoch": 5 }
    }`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#mismatched_epoch",
  "title": "The specified epoch value (55) for \"/dirs/d3\" does not match its current value (1).",
  "subject": "/dirs/d3",
  "args": {
    "bad_epoch": "55",
    "epoch": "1"
  },
  "txid": "xxx",
  "source": ":registry:httpStuff:2947"
}
`)
	XHTTP(t, reg, "DELETE", "/dirs?ignore=epoch", `{
      "d3": { "epoch": 55 },
      "d4": { "epoch": 5 }
    }`, 204, ``)

	XHTTP(t, reg, "PUT", "/", `{
      "epoch": 22,
      "dirs": {
        "d1": { "epoch": 99 }
      }
    }
    `,
		400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#mismatched_epoch",
  "title": "The specified epoch value (99) for \"/dirs/d1\" does not match its current value (7).",
  "subject": "/dirs/d1",
  "args": {
    "bad_epoch": "99",
    "epoch": "7"
  },
  "txid": "xxx",
  "source": ":registry:entity:1005"
}
`)

	XHTTP(t, reg, "PUT", "/?ignore=epoch", `{
      "epoch": 22,
      "dirs": {
        "d1": { "epoch": 99 }
      }
    }
    `,
		200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestHTTPIgnore",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 11,
  "createdat": "2025-12-08T20:36:43.903572833Z",
  "modifiedat": "2025-12-08T20:36:44.386384641Z",

  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 2
}
`)

	// Test setting sticky and adding a version - default=previous default
	/* TODO
		XHTTP(t, reg, "PATCH", "/dirs/d1/files/f1?inline=meta",
			`{
	           "meta": {
	             "defaultversionsticky": true
	           },
	           "versions": {"v5":{}}
	         }`,
			200, `{
	}
	`)
	*/

	// Test ignore=id

	// Registry - first fail, then ignore/pass
	XHTTP(t, reg, "PUT", "/", `{"registryid": "foo"}`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#mismatched_id",
  "title": "The specified \"registryid\" value (foo) for \"/\" needs to be \"TestHTTPIgnore\".",
  "subject": "/",
  "args": {
    "expected_id": "TestHTTPIgnore",
    "invalid_id": "foo",
    "singular": "registry"
  },
  "txid": "xxx",
  "source": "87d46e750ad4:registry:entity:882"
}
`)
	XHTTP(t, reg, "PUT", "/?ignore=id", `{"id": "foo"}`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#unknown_attribute",
  "title": "An unknown attribute (id) was specified for \"/\".",
  "subject": "/",
  "args": {
    "name": "id"
  },
  "txid": "xxx",
  "source": "87d46e750ad4:registry:entity:2260"
}
`)
	XHTTP(t, reg, "PUT", "/?ignore=id", `{"registryid": "foo"}`, 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestHTTPIgnore",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 12,
  "createdat": "2026-03-31T16:58:38.827310968Z",
  "modifiedat": "2026-03-31T16:58:39.594726599Z",

  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 2
}
`)

	// Group
	XHTTP(t, reg, "PUT", "/dirs/d1", `{"dirid": "foo"}`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#mismatched_id",
  "title": "The specified \"dirid\" value (foo) for \"/dirs/d1\" needs to be \"d1\".",
  "subject": "/dirs/d1",
  "args": {
    "expected_id": "d1",
    "invalid_id": "foo",
    "singular": "dir"
  },
  "txid": "xxx",
  "source": "87d46e750ad4:registry:entity:882"
}
`)

	XHTTP(t, reg, "PUT", "/dirs/d1?ignore=id", `{"dirid": "foo"}`, 200, `{
  "dirid": "d1",
  "self": "http://localhost:8181/dirs/d1",
  "xid": "/dirs/d1",
  "epoch": 9,
  "createdat": "2026-03-31T17:03:12.12563978Z",
  "modifiedat": "2026-03-31T17:03:12.951228087Z",

  "filesurl": "http://localhost:8181/dirs/d1/files",
  "filescount": 2
}
`)

	// Make sure we don't ignore nested IDs
	XHTTP(t, reg, "PUT", "/dirs/di?ignore=id", `{
  "dirid": "foo",
  "files": {
    "f1": { "fileid": "f2" }
  }
}`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#mismatched_id",
  "title": "The specified \"fileid\" value (f2) for \"/dirs/di/files/f1\" needs to be \"f1\".",
  "subject": "/dirs/di/files/f1",
  "args": {
    "expected_id": "f1",
    "invalid_id": "f2",
    "singular": "file"
  },
  "txid": "xxx",
  "source": "9c3e229728fc:registry:group:181"
}
`)

	// Resource
	XHTTP(t, reg, "PUT", "/dirs/d1/files/f1", `{"fileid": "foo"}`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#mismatched_id",
  "title": "The specified \"fileid\" value (foo) for \"/dirs/d1/files/f1\" needs to be \"f1\".",
  "subject": "/dirs/d1/files/f1",
  "args": {
    "expected_id": "f1",
    "invalid_id": "foo",
    "singular": "file"
  },
  "txid": "xxx",
  "source": "3e81f76ccc5d:registry:group:181"
}
`)

	XHTTP(t, reg, "PUT", "/dirs/d1/files/f1", `{"versionid": "foo"}`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#mismatched_id",
  "title": "The specified \"versionid\" value (foo) for \"/dirs/d1/files/f1\" needs to be \"v4\".",
  "detail": "Must match the \"defaultversionid\" value.",
  "subject": "/dirs/d1/files/f1",
  "args": {
    "expected_id": "v4",
    "invalid_id": "foo",
    "singular": "version"
  },
  "txid": "xxx",
  "source": "87d46e750ad4:registry:group:535"
}
`)

	XHTTP(t, reg, "PUT", "/dirs/d1/files/f1?ignore=id", `{"fileid": "f1"}`,
		200, `{
  "fileid": "f1",
  "versionid": "v4",
  "self": "http://localhost:8181/dirs/d1/files/f1",
  "xid": "/dirs/d1/files/f1",
  "epoch": 6,
  "isdefault": true,
  "createdat": "2026-03-31T17:06:21.790240035Z",
  "modifiedat": "2026-03-31T17:06:22.44021924Z",
  "ancestorid": "v4",

  "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
  "versionscount": 2
}
`)
	// Make sure we don't ignore nested IDs
	XHTTP(t, reg, "PUT", "/dirs/d1/files/f1?ignore=id", `{
  "fileid": "f1",
  "versions": {
    "v1": { "versionid": "vx" }
  }
}`,
		400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#mismatched_id",
  "title": "The specified \"versionid\" value (vx) for \"/dirs/d1/files/f1/versions/v1\" needs to be \"v1\".",
  "subject": "/dirs/d1/files/f1/versions/v1",
  "args": {
    "expected_id": "v1",
    "invalid_id": "vx",
    "singular": "version"
  },
  "txid": "xxx",
  "source": "9c3e229728fc:registry:entity:937"
}
`)
	XHTTP(t, reg, "PUT", "/dirs/d1/files/f1?ignore=id", `{"versionid": "v4"}`,
		200, `{
  "fileid": "f1",
  "versionid": "v4",
  "self": "http://localhost:8181/dirs/d1/files/f1",
  "xid": "/dirs/d1/files/f1",
  "epoch": 7,
  "isdefault": true,
  "createdat": "2026-03-31T17:06:21.790240035Z",
  "modifiedat": "2026-03-31T17:06:22.44021924Z",
  "ancestorid": "v4",

  "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
  "versionscount": 2
}
`)

	XHTTP(t, reg, "PUT", "/dirs/d1/files/f1/versions/v4",
		`{"fileid": "foo"}`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#mismatched_id",
  "title": "The specified \"fileid\" value (foo) for \"/dirs/d1/files/f1/versions/v4\" needs to be \"f1\".",
  "subject": "/dirs/d1/files/f1/versions/v4",
  "args": {
    "expected_id": "f1",
    "invalid_id": "foo",
    "singular": "file"
  },
  "txid": "xxx",
  "source": "87d46e750ad4:registry:entity:882"
}
`)
	XHTTP(t, reg, "PUT", "/dirs/d1/files/f1/versions/v4",
		`{"versionid": "foo"}`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#mismatched_id",
  "title": "The specified \"versionid\" value (foo) for \"/dirs/d1/files/f1/versions/v4\" needs to be \"v4\".",
  "subject": "/dirs/d1/files/f1/versions/v4",
  "args": {
    "expected_id": "v4",
    "invalid_id": "foo",
    "singular": "version"
  },
  "txid": "xxx",
  "source": "87d46e750ad4:registry:httpStuff:2581"
}
`)
	XHTTP(t, reg, "PUT", "/dirs/d1/files/f1/versions/v4?ignore=id",
		`{"fileid": "foo"}`, 200, `{
  "fileid": "f1",
  "versionid": "v4",
  "self": "http://localhost:8181/dirs/d1/files/f1/versions/v4",
  "xid": "/dirs/d1/files/f1/versions/v4",
  "epoch": 8,
  "isdefault": true,
  "createdat": "2026-03-31T17:14:20.660162882Z",
  "modifiedat": "2026-03-31T17:14:21.361552856Z",
  "ancestorid": "v4"
}
`)
	XHTTP(t, reg, "PUT", "/dirs/d1/files/f1/versions/v4?ignore=id",
		`{"versionid": "foo"}`, 200, `{
  "fileid": "f1",
  "versionid": "v4",
  "self": "http://localhost:8181/dirs/d1/files/f1/versions/v4",
  "xid": "/dirs/d1/files/f1/versions/v4",
  "epoch": 9,
  "isdefault": true,
  "createdat": "2026-03-31T17:14:20.660162882Z",
  "modifiedat": "2026-03-31T17:14:21.361552856Z",
  "ancestorid": "v4"
}
`)

	// Do create
	XHTTP(t, reg, "PUT", "/dirs/d99?ignore=id",
		`{"dirid": "foo"}`, 201, `{
  "dirid": "d99",
  "self": "http://localhost:8181/dirs/d99",
  "xid": "/dirs/d99",
  "epoch": 1,
  "createdat": "2026-03-31T17:30:08.965581484Z",
  "modifiedat": "2026-03-31T17:30:08.965581484Z",

  "filesurl": "http://localhost:8181/dirs/d99/files",
  "filescount": 0
}
`)
	XHTTP(t, reg, "PUT", "/dirs/d99/files/f99?ignore=id",
		`{"fileid": "foo"}`, 201, `{
  "fileid": "f99",
  "versionid": "1",
  "self": "http://localhost:8181/dirs/d99/files/f99",
  "xid": "/dirs/d99/files/f99",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2026-03-31T17:32:34.167348341Z",
  "modifiedat": "2026-03-31T17:32:34.167348341Z",
  "ancestorid": "1",

  "metaurl": "http://localhost:8181/dirs/d99/files/f99/meta",

  "versionsurl": "http://localhost:8181/dirs/d99/files/f99/versions",
  "versionscount": 1
}
`)
	XHTTP(t, reg, "PUT", "/dirs/d1/files/f99/versions/v98?ignore=id",
		`{"fileid": "foo", "versionid": "foo1"}`, 201, `{
  "fileid": "f99",
  "versionid": "v98",
  "self": "http://localhost:8181/dirs/d1/files/f99/versions/v98",
  "xid": "/dirs/d1/files/f99/versions/v98",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2026-03-31T17:32:56.885835954Z",
  "modifiedat": "2026-03-31T17:32:56.885835954Z",
  "ancestorid": "v98"
}
`)
	XHTTP(t, reg, "PUT", "/dirs/d1/files/f99/versions/v97?ignore=id",
		`{"fileid": "foo"}`, 201, `{
  "fileid": "f99",
  "versionid": "v97",
  "self": "http://localhost:8181/dirs/d1/files/f99/versions/v97",
  "xid": "/dirs/d1/files/f99/versions/v97",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2026-03-31T17:34:34.584043287Z",
  "modifiedat": "2026-03-31T17:34:34.584043287Z",
  "ancestorid": "v98"
}
`)
	XHTTP(t, reg, "PUT", "/dirs/d1/files/f99/versions/v96?ignore=id",
		`{"versionid": "foo"}`, 201, `{
  "fileid": "f99",
  "versionid": "v96",
  "self": "http://localhost:8181/dirs/d1/files/f99/versions/v96",
  "xid": "/dirs/d1/files/f99/versions/v96",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2026-03-31T17:35:03.319863555Z",
  "modifiedat": "2026-03-31T17:35:03.319863555Z",
  "ancestorid": "v97"
}
`)

	// Meta
	XHTTP(t, reg, "PUT", "/dirs/d1/files/f1/meta",
		`{"fileid": "foo"}`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#mismatched_id",
  "title": "The specified \"fileid\" value (foo) for \"/dirs/d1/files/f1/meta\" needs to be \"f1\".",
  "subject": "/dirs/d1/files/f1/meta",
  "args": {
    "expected_id": "f1",
    "invalid_id": "foo",
    "singular": "file"
  },
  "txid": "xxx",
  "source": "87d46e750ad4:registry:resource:529"
}
`)
	XHTTP(t, reg, "PUT", "/dirs/d1/files/f1/meta?ignore=id",
		`{"fileid": "foo"}`, 200, `{
  "fileid": "f1",
  "self": "http://localhost:8181/dirs/d1/files/f1/meta",
  "xid": "/dirs/d1/files/f1/meta",
  "epoch": 7,
  "createdat": "2026-03-31T18:35:56.386761865Z",
  "modifiedat": "2026-03-31T18:35:57.487348295Z",
  "readonly": false,

  "defaultversionid": "v4",
  "defaultversionurl": "http://localhost:8181/dirs/d1/files/f1/versions/v4",
  "defaultversionsticky": false
}
`)
	XHTTP(t, reg, "PUT", "/dirs/d1/files/f88/meta",
		`{"fileid": "foo"}`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#mismatched_id",
  "title": "The specified \"fileid\" value (foo) for \"/dirs/d1/files/f88/meta\" needs to be \"f88\".",
  "subject": "/dirs/d1/files/f88/meta",
  "args": {
    "expected_id": "f88",
    "invalid_id": "foo",
    "singular": "file"
  },
  "txid": "xxx",
  "source": "87d46e750ad4:registry:httpStuff:2370"
}
`)
	XHTTP(t, reg, "PUT", "/dirs/d1/files/f88/meta?ignore=id",
		`{"fileid": "foo"}`, 201, `{
  "fileid": "f88",
  "self": "http://localhost:8181/dirs/d1/files/f88/meta",
  "xid": "/dirs/d1/files/f88/meta",
  "epoch": 1,
  "createdat": "2026-03-31T18:38:41.438348538Z",
  "modifiedat": "2026-03-31T18:38:41.438348538Z",
  "readonly": false,

  "defaultversionid": "1",
  "defaultversionurl": "http://localhost:8181/dirs/d1/files/f88/versions/1",
  "defaultversionsticky": false
}
`)

	// Make sure these still fail
	XHTTP(t, reg, "POST", "/dirs/d1/files?ignore=id",
		`{"f1":{"fileid":"f2"}}`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#mismatched_id",
  "title": "The specified \"fileid\" value (f2) for \"/dirs/d1/files/f1\" needs to be \"f1\".",
  "subject": "/dirs/d1/files/f1",
  "args": {
    "expected_id": "f1",
    "invalid_id": "f2",
    "singular": "file"
  },
  "txid": "xxx",
  "source": "3e81f76ccc5d:registry:group:181"
}
`)
	XHTTP(t, reg, "POST", "/dirs/d1/files/?ignore=id",
		`{"f77":{"fileid":"f2"}}`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#mismatched_id",
  "title": "The specified \"fileid\" value (f2) for \"/dirs/d1/files/f77\" needs to be \"f77\".",
  "subject": "/dirs/d1/files/f77",
  "args": {
    "expected_id": "f77",
    "invalid_id": "f2",
    "singular": "file"
  },
  "txid": "xxx",
  "source": "3e81f76ccc5d:registry:group:181"
}
`)
}

func TestHTTPLinkHeader(t *testing.T) {
	reg := NewRegistry("TestHTTPLinkHeader")
	defer PassDeleteReg(t, reg)

	// Test Link header on registry root GET
	XCheckHTTP(t, reg, &HTTPTest{
		Name:       "Link header on registry root",
		URL:        "/",
		Method:     "GET",
		ReqHeaders: []string{},
		ReqBody:    "",

		Code: 200,
		ResHeaders: []string{
			"Link:<http://localhost:8181>;rel=xregistry-root",
			"xRegistry-txid: xxx",
		},
		ResBody: "*",
	})

	// Test Link header on error response
	XCheckHTTP(t, reg, &HTTPTest{
		Name:       "Link header on error",
		URL:        "/notfound",
		Method:     "GET",
		ReqHeaders: []string{},
		ReqBody:    "",

		Code: 404,
		ResHeaders: []string{
			"Link:<http://localhost:8181>;rel=xregistry-root",
			"xRegistry-txid: xxx",
		},
		ResBody: "*",
	})

	regCollectionSegment := reg.GetXRServerConfig().GetAsString("path.regcollection")

	// Test Link header with non-default registry (xreg- prefix)
	XCheckHTTP(t, reg, &HTTPTest{
		Name:       "Link header with xreg- prefix",
		URL:        "/" + regCollectionSegment + "/TestHTTPLinkHeader",
		Method:     "GET",
		ReqHeaders: []string{},
		ReqBody:    "",

		Code: 200,
		ResHeaders: []string{
			"Link:<http://localhost:8181/" + regCollectionSegment + "/TestHTTPLinkHeader>;rel=xregistry-root",
			"xRegistry-txid: xxx",
		},
		ResBody: "*",
	})

	// Test to ensure Link header doesn't appear twice in error cases
	res := XHTTP(t, reg, "GET", "/notfound", "", 404, "*")
	linkHeaders := res.Header.Values("Link")
	XCheck(t, len(linkHeaders) == 1,
		"Link header should appear exactly once, got %d occurrences: %v",
		len(linkHeaders), linkHeaders)
	XEqual(t, "Link header value",
		linkHeaders[0], "<http://localhost:8181>;rel=xregistry-root")
}

// Verifies GET /.xregistry - the small, extensible, cross-registry
// discovery document (see registry/httpStuff.go's
// HTTPGETXRegistryDiscovery).
func TestHTTPXRegistryDiscovery(t *testing.T) {
	reg1 := NewRegistry("TestHTTPXRegistryDiscovery1")
	defer PassDeleteReg(t, reg1)

	prefix := ""
	star := ""
	esc := ""

	defRegSegment := reg1.GetXRServerConfig().GetAsString("path.defaultreg")
	regCollectionSegment := reg1.GetXRServerConfig().GetAsString("path.regcollection")

	if os.Getenv("NO_DELETE_REGISTRY") != "" {
		prefix = `^(?s)^`
		star = ".*"
		esc = "\\"
	}

	// Plain (default registry) URL. reg1 is the default registry here
	// (NewRegistry() sets registry.DefaultRegistrySID to whichever Registry
	// was created/found most recently - see tests/utils_test.go), so the
	// bare host base URL (no "/xregs/<name>" suffix - it's just an alias
	// for whichever registry is currently the default) must show up too.
	XHTTP(t, reg1, "GET", "/.xregistry", ``, 200, prefix+`{
  "registries": `+esc+`[`+star+`
    "http://localhost:8181",`+star+`
    "http://localhost:8181/`+defRegSegment+`",`+star+`
    "http://localhost:8181/`+regCollectionSegment+`/TestHTTPXRegistryDiscovery1"`+star+`
  `+esc+`]
}
`)

	// Same, but via the "/xregs/<name>/.xregistry" prefixed form - the
	// returned URLs must still be built from the plain host base (no
	// doubled-up "/xregs/.../xregs/..." segment), regardless of which
	// registry's prefix the request itself came in through.
	XHTTP(t, reg1, "GET", "/"+regCollectionSegment+"/TestHTTPXRegistryDiscovery1/.xregistry", ``,
		200, prefix+`{
  "registries": `+esc+`[`+star+`
    "http://localhost:8181",`+star+`
    "http://localhost:8181/`+defRegSegment+`",`+star+`
    "http://localhost:8181/`+regCollectionSegment+`/TestHTTPXRegistryDiscovery1"`+star+`
  `+esc+`]
}
`)

	// Cross-registry: a second, unrelated Registry must show up too -
	// this endpoint enumerates every Registry the server/DB knows about,
	// not just the one the request happened to be routed through.
	// Creating reg2 also makes IT the new default registry (see
	// NewRegistry() above), but the bare host base URL is unconditionally
	// included regardless of which registry it currently aliases.
	reg2 := NewRegistry("TestHTTPXRegistryDiscovery2")
	defer PassDeleteReg(t, reg2)

	XHTTP(t, reg1, "GET", "/.xregistry", ``, 200, prefix+`{
  "registries": `+esc+`[`+star+`
    "http://localhost:8181",`+star+`
    "http://localhost:8181/`+defRegSegment+`",`+star+`
    "http://localhost:8181/`+regCollectionSegment+`/TestHTTPXRegistryDiscovery1",
    "http://localhost:8181/`+regCollectionSegment+`/TestHTTPXRegistryDiscovery2"`+star+`
  `+esc+`]
}
`)

	// Extra path segments aren't allowed under /.xregistry.
	XHTTP(t, reg1, "GET", "/.xregistry/foo", ``, 404,
		`{
  "type": "https://github.com/xregistry/spec/blob/main/core/http.md#api_not_found",
  "title": "The specified API is not supported: /.xregistry/foo.",
  "subject": "/.xregistry/foo",
  "txid": "xxx",
  "source": "xxx"
}
`)

	// Disabling the ".xregistry" capability must make the endpoint
	// unavailable, same as model/modelsource/capabilities/etc.
	XHTTP(t, reg1, "PUT", "/capabilities", `{
      "available":{
        "capabilities":{
          "mutable":true
        }
      }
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

	XHTTP(t, reg1, "GET", "/.xregistry", ``, 400,
		`{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#not_available",
  "title": "The requested data (/.xregistry) is not available.",
  "subject": "/.xregistry",
  "txid": "xxx",
  "source": "xxx"
}
`)

	// Now test discovery with --root app
	runRes := Run("../xrserver", "-vv", "-p", "8383", "--rootapp=xreg", "-r", "treg1")
	XNoErr(t, runRes.Error)
	defer runRes.Wait()
	defer runRes.Kill()

	XNoErr(t, WaitForURL("http://localhost:8383"))

	res, xErr := HttpDo(&HttpRequest{
		Verb: "GET",
		URL:  "http://localhost:8383/.xregistry",
	})
	XNoErr(t, xErr)
	XEqual(t, "", string(res.Body), `^(?m)"registries":(.|\n)*localhost:8383"(.|\n)*8383/xreg"(.|\n)*8383/xregs/treg1"`)

	res, xErr = HttpDo(&HttpRequest{
		Verb: "GET",
		URL:  "http://localhost:8383/xreg/.xregistry",
	})
	XNoErr(t, xErr)
	XEqual(t, "", string(res.Body), `^(?m)"registries":(.|\n)*localhost:8383"(.|\n)*8383/xreg"(.|\n)*8383/xregs/treg1"`)

	res, xErr = HttpDo(&HttpRequest{
		Verb: "GET",
		URL:  "http://localhost:8383/xregs/treg1/.xregistry",
	})
	XNoErr(t, xErr)
	XEqual(t, "", string(res.Body), `^(?m)"registries":(.|\n)*localhost:8383"(.|\n)*8383/xreg"(.|\n)*8383/xregs/treg1"`)

	runRes.Kill()
	runRes.Wait()

	// Now do it again when / = UI
	runRes = Run("../xrserver", "-vv", "-p", "8484", "--rootapp=ui", "-r", "treg1")
	XNoErr(t, runRes.Error)
	defer runRes.Wait()
	defer runRes.Kill()

	XNoErr(t, WaitForURL("http://localhost:8484"))

	// Even when /ui is the UI, .xregistry should still work
	res, xErr = HttpDo(&HttpRequest{
		Verb: "GET",
		URL:  "http://localhost:8484/.xregistry",
	})
	XNoErr(t, xErr)
	XEqual(t, "", string(res.Body), `^(?m)"registries":(.|\n)*8484/xreg"(.|\n)*8484/xregs/treg1"`)

	res, xErr = HttpDo(&HttpRequest{
		Verb: "GET",
		URL:  "http://localhost:8484/xreg/.xregistry",
	})
	XNoErr(t, xErr)
	XEqual(t, "", string(res.Body), `^(?m)"registries":(.|\n)*8484/xreg"(.|\n)*8484/xregs/treg1"`)

	res, xErr = HttpDo(&HttpRequest{
		Verb: "GET",
		URL:  "http://localhost:8484/xregs/treg1/.xregistry",
	})
	XNoErr(t, xErr)
	XEqual(t, "", string(res.Body), `^(?m)"registries":(.|\n)*8484/xreg"(.|\n)*8484/xregs/treg1"`)

	runRes.Kill()
	runRes.Wait()
}

func TestHTTPShortSelf(t *testing.T) {
	rName := "TestHTTPShortSelf"
	reg := NewRegistry(rName)
	defer PassDeleteReg(t, reg)

	regCollectionSegment :=
		reg.GetXRServerConfig().GetAsString("path.regcollection")

	XHTTP(t, reg, "PATCH", "/capabilities", `{"shortself":true}`, 200,
		`^(?s)^.*"shortself": true,`)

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
    }`, 200, "*")

	res := XHTTP(t, reg, "PUT", "/"+regCollectionSegment+"/"+rName+"/dirs/d1/files/f1/versions/v1$details", `{"file":"hello world","contenttype":null}`,
		201, `{
  "fileid": "f1",
  "versionid": "v1",
  "self": "http://localhost:8181/`+regCollectionSegment+"/"+rName+`/dirs/d1/files/f1/versions/v1$details",
  "shortself": "http://localhost:8181/r/2835eb5c12",
  "xid": "/dirs/d1/files/f1/versions/v1",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2026-07-20T14:21:03.640174927Z",
  "modifiedat": "2026-07-20T14:21:03.640174927Z",
  "ancestorid": "v1",

  "documenturl": "http://localhost:8181/xregs/TestHTTPShortSelf/dirs/d1/files/f1/versions/v1"
}
`)

	daMap := res.ToMap()
	oldBody := res.body
	ss := daMap["shortself"].(string)
	XHTTP(t, reg, "GET", ss+"$details", ``, 200, oldBody)
	XHTTP(t, reg, "GET", ss, ``, 200, "hello world")

	for _, daURL := range []string{
		"/",
		"/dirs/d1",
		"/dirs/d1/files/f1$details",
		"/dirs/d1/files/f1/versions/v1$details",
		"/dirs/d1/files/f1/meta",
	} {
		res = XHTTP(t, reg, "GET", "/"+regCollectionSegment+"/"+rName+daURL, ``, 200, `*`)
		ss := res.ToMap()["shortself"].(string)
		if strings.Contains(daURL, "$details") {
			ss += "$details"
		}
		t.Logf("%q -> %q", res.ToMap()["self"].(string), ss)
		XHTTP(t, reg, "GET", ss, ``, 200, res.body)

		// Just make sure URL is accepted in the write case
		XHTTP(t, reg, "PATCH", ss, `{}`, 200, "*")
	}

	// check http headers in $details cases
	for _, daURL := range []string{
		"/dirs/d1/files/f1",
		"/dirs/d1/files/f1/versions/v1",
	} {
		res = XHTTP(t, reg, "GET", "/"+regCollectionSegment+"/"+rName+daURL, ``, 200, `*`)
		ss := res.Header.Get("xregistry-shortself")
		t.Logf("ss: %q", ss)

		// Get $details version to check against
		res = XHTTP(t, reg, "GET", "/"+regCollectionSegment+"/"+rName+daURL+"$details", ``, 200, `*`)

		XHTTP(t, reg, "GET", ss+"$details", ``, 200, res.body)
	}

	// Make sure query params still work
	res = XHTTP(t, reg, "GET", "/dirs/d1/files/f1$details", "", 200, "*")
	ss = res.ToMap()["shortself"].(string)
	XHTTP(t, reg, "GET", ss+"$details?inline=meta", "", 200, `{
  "fileid": "f1",
  "versionid": "v1",
  "self": "http://localhost:8181/`+regCollectionSegment+`/TestHTTPShortSelf/dirs/d1/files/f1$details",
  "shortself": "http://localhost:8181/r/843008bf10",
  "xid": "/dirs/d1/files/f1",
  "epoch": 3,
  "isdefault": true,
  "createdat": "2026-07-21T18:20:58.654241468Z",
  "modifiedat": "2026-07-21T18:20:58.868468663Z",
  "ancestorid": "v1",

  "documenturl": "http://localhost:8181/xregs/TestHTTPShortSelf/dirs/d1/files/f1",

  "metaurl": "http://localhost:8181/`+regCollectionSegment+`/TestHTTPShortSelf/dirs/d1/files/f1/meta",
  "meta": {
    "fileid": "f1",
    "self": "http://localhost:8181/`+regCollectionSegment+`/TestHTTPShortSelf/dirs/d1/files/f1/meta",
    "shortself": "http://localhost:8181/r/88a9e32f11",
    "xid": "/dirs/d1/files/f1/meta",
    "epoch": 2,
    "createdat": "2026-07-21T18:20:58.654241468Z",
    "modifiedat": "2026-07-21T18:20:58.911011162Z",
    "readonly": false,

    "defaultversionid": "v1",
    "defaultversionurl": "http://localhost:8181/`+regCollectionSegment+`/TestHTTPShortSelf/dirs/d1/files/f1/versions/v1$details",
    "defaultversionsticky": false
  },

  "versionsurl": "http://localhost:8181/`+regCollectionSegment+`/TestHTTPShortSelf/dirs/d1/files/f1/versions",
  "versionscount": 1
}
`)

	// Again, this time make sure shortself is excluded from ?doc view
	XHTTP(t, reg, "GET", ss+"$details?inline&doc", "", 200, `{
  "fileid": "f1",
  "self": "#",
  "xid": "/dirs/d1/files/f1",

  "metaurl": "#/meta",
  "meta": {
    "fileid": "f1",
    "self": "#/meta",
    "xid": "/dirs/d1/files/f1/meta",
    "epoch": 2,
    "createdat": "2026-08-05T00:56:54.128524368Z",
    "modifiedat": "2026-08-05T00:56:54.277331398Z",
    "readonly": false,

    "defaultversionid": "v1",
    "defaultversionurl": "#/versions/v1",
    "defaultversionsticky": false
  },

  "versions": {
    "v1": {
      "fileid": "f1",
      "versionid": "v1",
      "self": "#/versions/v1",
      "xid": "/dirs/d1/files/f1/versions/v1",
      "epoch": 3,
      "isdefault": true,
      "createdat": "2026-08-05T00:56:54.128524368Z",
      "modifiedat": "2026-08-05T00:56:54.251990162Z",
      "ancestorid": "v1",

      "filebase64": "aGVsbG8gd29ybGQ="
    }
  },
  "versionsurl": "#/versions",
  "versionscount": 1
}
`)

	// Make sure shortself on Registry == self because it's actually shorts
	XHTTP(t, reg, "GET", "/", "", 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestHTTPShortSelf",
  "self": "http://localhost:8181/",
  "shortself": "http://localhost:8181/",
  "xid": "/",
  "epoch": 5,
  "createdat": "2026-08-05T00:57:16.271016581Z",
  "modifiedat": "2026-08-05T00:57:16.358804758Z",

  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 1
}
`)
}

func TestHTTPReadOnlyImmutable(t *testing.T) {
	// Basically ignore all of these attributes
	reg := NewRegistry("TestHTTPReadonlyImmutable")
	defer PassDeleteReg(t, reg)

	XHTTP(t, reg, "PUT", "/modelsource", MODEL_DIRS, 200, MODEL_DIRS+"\n")

	XHTTP(t, reg, "PUT", "/?inline", `{
      "specversion": "x.y",
      "self": "xxx",
      "shortself": "yyy",
      "xid": "zzz",
      "model": 124,

      "dirsurl": 124,
      "dirscount": "hello",
      "dirs": {
        "d1": {
          "self": 123,
          "shortself": 123,
          "xid": 123,

          "filesurl": 123,
          "filescount": "hi",
          "files": {
            "f1": {
              "versionid": "v1",
              "self": "123",
              "shortself": "123",
              "xid": 123,
              "isdefault": "hi",
              "formatvalidated": 123,
              "formatvalidatedreason": 123,
              "compatibilityvalidated": 123,
              "compatibilityvalidatedreason": 123,

              "metaurl": 123,
              "meta": {
                "self": 123,
                "shortself": 123,
                "xid": 123,
                "defaultversionurl": 123
              },

              "versionsurl": 123,
              "versionscount": "hi",
              "versions": {
                "v2": {
                  "self": 123,
                  "shortself": 123,
                  "xid": 234,
                  "isdefault": 1234,
                  "formatvalidated": 123,
                  "formatvalidatedreason": 123,
                  "compatibilityvalidated": 123,
                  "compatibilityvalidatedreason": 123
                }
              }
            }
          }
        }
      }
    }`, 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestHTTPReadonlyImmutable",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 3,
  "createdat": "2026-08-18T15:03:31.097818353Z",
  "modifiedat": "2026-08-18T15:03:31.121660147Z",

  "dirs": {
    "d1": {
      "dirid": "d1",
      "self": "http://localhost:8181/dirs/d1",
      "xid": "/dirs/d1",
      "epoch": 1,
      "createdat": "2026-08-18T15:03:31.121660147Z",
      "modifiedat": "2026-08-18T15:03:31.121660147Z",

      "files": {
        "f1": {
          "fileid": "f1",
          "versionid": "v2",
          "self": "http://localhost:8181/dirs/d1/files/f1$details",
          "xid": "/dirs/d1/files/f1",
          "epoch": 1,
          "isdefault": true,
          "createdat": "2026-08-18T15:03:31.121660147Z",
          "modifiedat": "2026-08-18T15:03:31.121660147Z",
          "ancestorid": "v1",

          "documenturl": "http://localhost:8181/dirs/d1/files/f1",

          "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",
          "meta": {
            "fileid": "f1",
            "self": "http://localhost:8181/dirs/d1/files/f1/meta",
            "xid": "/dirs/d1/files/f1/meta",
            "epoch": 1,
            "createdat": "2026-08-18T15:03:31.121660147Z",
            "modifiedat": "2026-08-18T15:03:31.121660147Z",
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
              "createdat": "2026-08-18T15:03:31.121660147Z",
              "modifiedat": "2026-08-18T15:03:31.121660147Z",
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
              "createdat": "2026-08-18T15:03:31.121660147Z",
              "modifiedat": "2026-08-18T15:03:31.121660147Z",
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
    }
  },
  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 1
}
`)

}

func TestHTTPAllow(t *testing.T) {
	reg := NewRegistry("TestHTTPAllow")
	defer PassDeleteReg(t, reg)

	XCheckHTTP(t, reg, &HTTPTest{
		URL:        "/",
		Method:     "DELETE",
		ReqHeaders: []string{},
		ReqBody:    "",

		Code: 405,
		ResHeaders: []string{
			"content-type: application/json; charset=utf-8",
			"allow: GET, OPTIONS, PATCH, POST, PUT",
			"xRegistry-txid: xxx",
		},
		ResBody: `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#action_not_supported",
  "title": "The specified action (DELETE) is not supported for: /.",
  "subject": "/",
  "args": {
    "action": "DELETE"
  },
  "txid": "ea079b7aba134773",
  "source": "550b564c0cbc:registry:httpStuff:2019"
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		URL:        "/",
		Method:     "XXX",
		ReqHeaders: []string{},
		ReqBody:    "",

		Code: 405,
		ResHeaders: []string{
			"content-type: application/json; charset=utf-8",
			"allow: GET, OPTIONS, PATCH, POST, PUT",
			"xRegistry-txid: xxx",
		},
		ResBody: `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#action_not_supported",
  "title": "The specified action (XXX) is not supported for: /.",
  "subject": "/",
  "args": {
    "action": "XXX"
  },
  "txid": "ea079b7aba134773",
  "source": "550b564c0cbc:registry:httpStuff:2019"
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		URL:        "/model",
		Method:     "POST",
		ReqHeaders: []string{},
		ReqBody:    "",

		Code: 405,
		ResHeaders: []string{
			"content-type: application/json; charset=utf-8",
			"allow: GET, OPTIONS",
			"xRegistry-txid: xxx",
		},
		ResBody: `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#action_not_supported",
  "title": "The specified action (POST) is not supported for: /model.",
  "detail": "Use \"/modelsource\" instead of \"/model\".",
  "subject": "/model",
  "args": {
    "action": "POST"
  },
  "txid": "ea079b7aba134773",
  "source": "550b564c0cbc:registry:httpStuff:2019"
}
`,
	})
}

func TestHTTPHeaderEncoding(t *testing.T) {
	reg := NewRegistry("TestHTTPHeaderEncoding")
	defer PassDeleteReg(t, reg)

	XHTTP(t, reg, "PUT", "/modelsource", MODEL_DIRS, 200, MODEL_DIRS+"\n")

	XCheckHTTP(t, reg, &HTTPTest{
		Name:   "PUT - encoded values and names",
		URL:    "/dirs/d1/files/f1",
		Method: "PUT",
		ReqHeaders: []string{
			"xRegistry-name: Euro %E2%82%AC   %F0%9F%98%80",
			`xRegistry-description: "  A   spacey,  %22string%22  "`,
			"xRegistry-labels.org%3Ateam: hr:dept1",
			"xRegistry-labels.pct: %25 is cool",
		},
		ReqBody:     "hello",
		Code:        201,
		HeaderMasks: []string{},
		ResHeaders: []string{
			"xRegistry-fileid: f1",
			"xRegistry-versionid: 1",
			"xRegistry-self: http://localhost:8181/dirs/d1/files/f1",
			"xRegistry-detailsurl: http://localhost:8181/dirs/d1/files/f1$details",
			"xRegistry-documenturl: http://localhost:8181/dirs/d1/files/f1",
			"xRegistry-xid: /dirs/d1/files/f1",
			"xRegistry-epoch: 1",
			"xRegistry-name: Euro %E2%82%AC   %F0%9F%98%80",
			"xRegistry-isdefault: true",
			`xRegistry-description: "%20%20A   spacey,  %22string%22%20%20"`,
			"xRegistry-labels.org%3Ateam: hr:dept1",
			"xRegistry-labels.pct: %25 is cool",
			"xRegistry-createdat: 2024-01-01T12:00:01Z",
			"xRegistry-modifiedat: 2024-01-01T12:00:01Z",
			"xRegistry-ancestorid: 1",
			"xRegistry-metaurl: http://localhost:8181/dirs/d1/files/f1/meta",
			"xRegistry-versionsurl: http://localhost:8181/dirs/d1/files/f1/versions",
			"xRegistry-versionscount: 1",
			"Location: http://localhost:8181/dirs/d1/files/f1",
			"Content-Location: http://localhost:8181/dirs/d1/files/f1/versions/1",
			"content-disposition: inline; filename=\"f1\"",
			"Content-Length: 5",
			"xRegistry-txid: xxx",
		},
		ResBody: `hello`,
	})

	XHTTP(t, reg, "GET", "/dirs/d1/files/f1$details", ``, 200, `{
  "fileid": "f1",
  "versionid": "1",
  "self": "http://localhost:8181/dirs/d1/files/f1$details",
  "xid": "/dirs/d1/files/f1",
  "epoch": 1,
  "name": "Euro €   😀",
  "isdefault": true,
  "description": "  A   spacey,  \"string\"  ",
  "labels": {
    "org:team": "hr:dept1",
    "pct": "% is cool"
  },
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
  "ancestorid": "1",

  "documenturl": "http://localhost:8181/dirs/d1/files/f1",

  "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
  "versionscount": 1
}
`)

	XCheckHTTP(t, reg, &HTTPTest{
		Name:   "Bad percent encoding in value",
		URL:    "/dirs/d1/files/f1",
		Method: "PUT",
		ReqHeaders: []string{
			"xRegistry-name: bad%G1",
		},
		ReqBody:     "",
		Code:        400,
		HeaderMasks: []string{},
		ResHeaders:  []string{},
		ResBody: `{
  "type": "https://github.com/xregistry/spec/blob/main/core/http.md#header_error",
  "title": "For \"/dirs/d1/files/f1\", there was an error processing HTTP header \"xRegistry-name\": invalid percent-encoding at \"%G1\".",
  "subject": "/dirs/d1/files/f1",
  "args": {
    "error_detail": "invalid percent-encoding at \"%G1\"",
    "name": "xRegistry-name"
  },
  "txid": "xxx",
  "source": "xxx"
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:   "Unterminated group",
		URL:    "/dirs/d1/files/f1",
		Method: "PUT",
		ReqHeaders: []string{
			`xRegistry-name: "oops`,
		},
		ReqBody:     "",
		Code:        400,
		HeaderMasks: []string{},
		ResHeaders:  []string{},
		ResBody: `{
  "type": "https://github.com/xregistry/spec/blob/main/core/http.md#header_error",
  "title": "For \"/dirs/d1/files/f1\", there was an error processing HTTP header \"xRegistry-name\": unterminated double-quote.",
  "subject": "/dirs/d1/files/f1",
  "args": {
    "error_detail": "unterminated double-quote",
    "name": "xRegistry-name"
  },
  "txid": "xxx",
  "source": "xxx"
}
`,
	})
}

// Tests the "documenturl" attribute and the "xRegistry-documenturl" and
// "xRegistry-detailsurl" HTTP headers:
// - hasdocument true/false
// - local content, fileurl and fileproxyurl
// - xref set/unset
// - ?doc (docview) set/unset
// - default and non-default Versions, collections, inlining and writes
func TestHTTPDocumentURL(t *testing.T) {
	reg := NewRegistry("TestHTTPDocumentURL")
	defer PassDeleteReg(t, reg)

	XHTTP(t, reg, "PUT", "/modelsource", `{
  "groups": {
    "dirs": {
      "singular": "dir",
      "resources": {
        "files": { "singular": "file" },
        "nofiles": { "singular": "nofile", "hasdocument": false }
      }
    }
  }
}`, 200, "*")

	XCheckHTTP(t, reg, &HTTPTest{
		Name:   "hasdoc=true: create w/ content",
		URL:    "/dirs/d1/files/f1",
		Method: "PUT",
		ReqHeaders: []string{
			"Content-Type: text/plain",
		},
		ReqBody: `hello`,
		Code:    201,
		ResHeaders: []string{
			"Content-Location: http://localhost:8181/dirs/d1/files/f1/versions/1",
			"Location: http://localhost:8181/dirs/d1/files/f1",
			"xRegistry-ancestorid: 1",
			"xRegistry-createdat: 2026-11-30T18:06:30.071284277Z",
			"xRegistry-detailsurl: http://localhost:8181/dirs/d1/files/f1$details",
			"xRegistry-documenturl: http://localhost:8181/dirs/d1/files/f1",
			"xRegistry-epoch: 1",
			"xRegistry-fileid: f1",
			"xRegistry-isdefault: true",
			"xRegistry-metaurl: http://localhost:8181/dirs/d1/files/f1/meta",
			"xRegistry-modifiedat: 2026-11-30T18:06:30.071284277Z",
			"xRegistry-self: http://localhost:8181/dirs/d1/files/f1",
			"xRegistry-versionid: 1",
			"xRegistry-versionscount: 1",
			"xRegistry-versionsurl: http://localhost:8181/dirs/d1/files/f1/versions",
			"xRegistry-xid: /dirs/d1/files/f1",
			"xRegistry-txid: xxx",
		},
		ResBody: `hello`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:   "hasdoc=true: GET content",
		URL:    "/dirs/d1/files/f1",
		Method: "GET",
		Code:   200,
		ResHeaders: []string{
			"Content-Location: http://localhost:8181/dirs/d1/files/f1/versions/1",
			"xRegistry-ancestorid: 1",
			"xRegistry-createdat: 2026-11-30T18:06:30.071284277Z",
			"xRegistry-detailsurl: http://localhost:8181/dirs/d1/files/f1$details",
			"xRegistry-documenturl: http://localhost:8181/dirs/d1/files/f1",
			"xRegistry-epoch: 1",
			"xRegistry-fileid: f1",
			"xRegistry-isdefault: true",
			"xRegistry-metaurl: http://localhost:8181/dirs/d1/files/f1/meta",
			"xRegistry-modifiedat: 2026-11-30T18:06:30.071284277Z",
			"xRegistry-self: http://localhost:8181/dirs/d1/files/f1",
			"xRegistry-versionid: 1",
			"xRegistry-versionscount: 1",
			"xRegistry-versionsurl: http://localhost:8181/dirs/d1/files/f1/versions",
			"xRegistry-xid: /dirs/d1/files/f1",
			"xRegistry-txid: xxx",
		},
		ResBody: `hello`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:       "hasdoc=true: GET $details",
		URL:        "/dirs/d1/files/f1$details",
		Method:     "GET",
		Code:       200,
		ResHeaders: []string{},
		ResBody: `{
  "fileid": "f1",
  "versionid": "1",
  "self": "http://localhost:8181/dirs/d1/files/f1$details",
  "xid": "/dirs/d1/files/f1",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2026-11-30T18:06:30.071284277Z",
  "modifiedat": "2026-11-30T18:06:30.071284277Z",
  "ancestorid": "1",
  "contenttype": "text/plain",

  "documenturl": "http://localhost:8181/dirs/d1/files/f1",

  "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
  "versionscount": 1
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:       "hasdoc=true: GET $details?doc",
		URL:        "/dirs/d1/files/f1$details?doc",
		Method:     "GET",
		Code:       200,
		ResHeaders: []string{},
		ResBody: `{
  "fileid": "f1",
  "self": "#",
  "xid": "/dirs/d1/files/f1",

  "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
  "versionscount": 1
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:       "hasdoc=true: GET content?doc",
		URL:        "/dirs/d1/files/f1?doc",
		Method:     "GET",
		Code:       200,
		ResHeaders: []string{},
		ResBody: `{
  "fileid": "f1",
  "self": "#",
  "xid": "/dirs/d1/files/f1",

  "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
  "versionscount": 1
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:   "hasdoc=true: GET version content",
		URL:    "/dirs/d1/files/f1/versions/1",
		Method: "GET",
		Code:   200,
		ResHeaders: []string{
			"Content-Location: http://localhost:8181/dirs/d1/files/f1/versions/1",
			"xRegistry-ancestorid: 1",
			"xRegistry-createdat: 2026-11-30T18:06:30.071284277Z",
			"xRegistry-detailsurl: http://localhost:8181/dirs/d1/files/f1/versions/1$details",
			"xRegistry-documenturl: http://localhost:8181/dirs/d1/files/f1/versions/1",
			"xRegistry-epoch: 1",
			"xRegistry-fileid: f1",
			"xRegistry-isdefault: true",
			"xRegistry-modifiedat: 2026-11-30T18:06:30.071284277Z",
			"xRegistry-self: http://localhost:8181/dirs/d1/files/f1/versions/1",
			"xRegistry-versionid: 1",
			"xRegistry-xid: /dirs/d1/files/f1/versions/1",
			"xRegistry-txid: xxx",
		},
		ResBody: `hello`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:       "hasdoc=true: GET version $details",
		URL:        "/dirs/d1/files/f1/versions/1$details",
		Method:     "GET",
		Code:       200,
		ResHeaders: []string{},
		ResBody: `{
  "fileid": "f1",
  "versionid": "1",
  "self": "http://localhost:8181/dirs/d1/files/f1/versions/1$details",
  "xid": "/dirs/d1/files/f1/versions/1",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2026-11-30T18:06:30.071284277Z",
  "modifiedat": "2026-11-30T18:06:30.071284277Z",
  "ancestorid": "1",
  "contenttype": "text/plain",

  "documenturl": "http://localhost:8181/dirs/d1/files/f1/versions/1"
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:       "hasdoc=true: GET meta (no doc attrs)",
		URL:        "/dirs/d1/files/f1/meta",
		Method:     "GET",
		Code:       200,
		ResHeaders: []string{},
		ResBody: `{
  "fileid": "f1",
  "self": "http://localhost:8181/dirs/d1/files/f1/meta",
  "xid": "/dirs/d1/files/f1/meta",
  "epoch": 1,
  "createdat": "2026-11-30T18:06:30.071284277Z",
  "modifiedat": "2026-11-30T18:06:30.071284277Z",
  "readonly": false,

  "defaultversionid": "1",
  "defaultversionurl": "http://localhost:8181/dirs/d1/files/f1/versions/1$details",
  "defaultversionsticky": false
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:   "hasdoc=true: create v2 (v1 no longer default)",
		URL:    "/dirs/d1/files/f1/versions/2",
		Method: "PUT",
		ReqHeaders: []string{
			"Content-Type: text/plain",
		},
		ReqBody: `world`,
		Code:    201,
		ResHeaders: []string{
			"Content-Location: http://localhost:8181/dirs/d1/files/f1/versions/2",
			"Location: http://localhost:8181/dirs/d1/files/f1/versions/2",
			"xRegistry-ancestorid: 1",
			"xRegistry-createdat: 2026-11-30T18:06:30.078039126Z",
			"xRegistry-detailsurl: http://localhost:8181/dirs/d1/files/f1/versions/2$details",
			"xRegistry-documenturl: http://localhost:8181/dirs/d1/files/f1/versions/2",
			"xRegistry-epoch: 1",
			"xRegistry-fileid: f1",
			"xRegistry-isdefault: true",
			"xRegistry-modifiedat: 2026-11-30T18:06:30.078039126Z",
			"xRegistry-self: http://localhost:8181/dirs/d1/files/f1/versions/2",
			"xRegistry-versionid: 2",
			"xRegistry-xid: /dirs/d1/files/f1/versions/2",
			"xRegistry-txid: xxx",
		},
		ResBody: `world`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:   "hasdoc=true: GET default is v2",
		URL:    "/dirs/d1/files/f1",
		Method: "GET",
		Code:   200,
		ResHeaders: []string{
			"Content-Location: http://localhost:8181/dirs/d1/files/f1/versions/2",
			"xRegistry-ancestorid: 1",
			"xRegistry-createdat: 2026-11-30T18:06:30.078039126Z",
			"xRegistry-detailsurl: http://localhost:8181/dirs/d1/files/f1$details",
			"xRegistry-documenturl: http://localhost:8181/dirs/d1/files/f1",
			"xRegistry-epoch: 1",
			"xRegistry-fileid: f1",
			"xRegistry-isdefault: true",
			"xRegistry-metaurl: http://localhost:8181/dirs/d1/files/f1/meta",
			"xRegistry-modifiedat: 2026-11-30T18:06:30.078039126Z",
			"xRegistry-self: http://localhost:8181/dirs/d1/files/f1",
			"xRegistry-versionid: 2",
			"xRegistry-versionscount: 2",
			"xRegistry-versionsurl: http://localhost:8181/dirs/d1/files/f1/versions",
			"xRegistry-xid: /dirs/d1/files/f1",
			"xRegistry-txid: xxx",
		},
		ResBody: `world`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:       "hasdoc=true: GET v1 $details not default",
		URL:        "/dirs/d1/files/f1/versions/1$details",
		Method:     "GET",
		Code:       200,
		ResHeaders: []string{},
		ResBody: `{
  "fileid": "f1",
  "versionid": "1",
  "self": "http://localhost:8181/dirs/d1/files/f1/versions/1$details",
  "xid": "/dirs/d1/files/f1/versions/1",
  "epoch": 1,
  "isdefault": false,
  "createdat": "2026-11-30T18:06:30.071284277Z",
  "modifiedat": "2026-11-30T18:06:30.071284277Z",
  "ancestorid": "1",
  "contenttype": "text/plain",

  "documenturl": "http://localhost:8181/dirs/d1/files/f1/versions/1"
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:       "hasdoc=true: GET versions collection",
		URL:        "/dirs/d1/files/f1/versions",
		Method:     "GET",
		Code:       200,
		ResHeaders: []string{},
		ResBody: `{
  "1": {
    "fileid": "f1",
    "versionid": "1",
    "self": "http://localhost:8181/dirs/d1/files/f1/versions/1$details",
    "xid": "/dirs/d1/files/f1/versions/1",
    "epoch": 1,
    "isdefault": false,
    "createdat": "2026-11-30T18:06:30.071284277Z",
    "modifiedat": "2026-11-30T18:06:30.071284277Z",
    "ancestorid": "1",
    "contenttype": "text/plain",

    "documenturl": "http://localhost:8181/dirs/d1/files/f1/versions/1"
  },
  "2": {
    "fileid": "f1",
    "versionid": "2",
    "self": "http://localhost:8181/dirs/d1/files/f1/versions/2$details",
    "xid": "/dirs/d1/files/f1/versions/2",
    "epoch": 1,
    "isdefault": true,
    "createdat": "2026-11-30T18:06:30.078039126Z",
    "modifiedat": "2026-11-30T18:06:30.078039126Z",
    "ancestorid": "1",
    "contenttype": "text/plain",

    "documenturl": "http://localhost:8181/dirs/d1/files/f1/versions/2"
  }
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:       "hasdoc=true: GET versions collection ?doc",
		URL:        "/dirs/d1/files/f1/versions?doc",
		Method:     "GET",
		Code:       200,
		ResHeaders: []string{},
		ResBody: `{
  "1": {
    "fileid": "f1",
    "versionid": "1",
    "self": "#/1",
    "xid": "/dirs/d1/files/f1/versions/1",
    "epoch": 1,
    "isdefault": false,
    "createdat": "2026-11-30T18:06:30.071284277Z",
    "modifiedat": "2026-11-30T18:06:30.071284277Z",
    "ancestorid": "1",
    "contenttype": "text/plain"
  },
  "2": {
    "fileid": "f1",
    "versionid": "2",
    "self": "#/2",
    "xid": "/dirs/d1/files/f1/versions/2",
    "epoch": 1,
    "isdefault": true,
    "createdat": "2026-11-30T18:06:30.078039126Z",
    "modifiedat": "2026-11-30T18:06:30.078039126Z",
    "ancestorid": "1",
    "contenttype": "text/plain"
  }
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:       "hasdoc=true: GET resources collection",
		URL:        "/dirs/d1/files",
		Method:     "GET",
		Code:       200,
		ResHeaders: []string{},
		ResBody: `{
  "f1": {
    "fileid": "f1",
    "versionid": "2",
    "self": "http://localhost:8181/dirs/d1/files/f1$details",
    "xid": "/dirs/d1/files/f1",
    "epoch": 1,
    "isdefault": true,
    "createdat": "2026-11-30T18:06:30.078039126Z",
    "modifiedat": "2026-11-30T18:06:30.078039126Z",
    "ancestorid": "1",
    "contenttype": "text/plain",

    "documenturl": "http://localhost:8181/dirs/d1/files/f1",

    "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",

    "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
    "versionscount": 2
  }
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:       "hasdoc=true: GET resources collection ?doc",
		URL:        "/dirs/d1/files?doc",
		Method:     "GET",
		Code:       200,
		ResHeaders: []string{},
		ResBody: `{
  "f1": {
    "fileid": "f1",
    "self": "#/f1",
    "xid": "/dirs/d1/files/f1",

    "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",

    "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
    "versionscount": 2
  }
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:   "hasdoc=true: create JSON content",
		URL:    "/dirs/d1/files/f2",
		Method: "PUT",
		ReqHeaders: []string{
			"Content-Type: application/json",
		},
		ReqBody: `{"a":1}`,
		Code:    201,
		ResHeaders: []string{
			"Content-Location: http://localhost:8181/dirs/d1/files/f2/versions/1",
			"Location: http://localhost:8181/dirs/d1/files/f2",
			"xRegistry-ancestorid: 1",
			"xRegistry-createdat: 2026-11-30T18:06:30.08230392Z",
			"xRegistry-detailsurl: http://localhost:8181/dirs/d1/files/f2$details",
			"xRegistry-documenturl: http://localhost:8181/dirs/d1/files/f2",
			"xRegistry-epoch: 1",
			"xRegistry-fileid: f2",
			"xRegistry-isdefault: true",
			"xRegistry-metaurl: http://localhost:8181/dirs/d1/files/f2/meta",
			"xRegistry-modifiedat: 2026-11-30T18:06:30.08230392Z",
			"xRegistry-self: http://localhost:8181/dirs/d1/files/f2",
			"xRegistry-versionid: 1",
			"xRegistry-versionscount: 1",
			"xRegistry-versionsurl: http://localhost:8181/dirs/d1/files/f2/versions",
			"xRegistry-xid: /dirs/d1/files/f2",
			"xRegistry-txid: xxx",
		},
		ResBody: `{"a":1}`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:       "hasdoc=true: GET $details?inline=file",
		URL:        "/dirs/d1/files/f2$details?inline=file",
		Method:     "GET",
		Code:       200,
		ResHeaders: []string{},
		ResBody: `{
  "fileid": "f2",
  "versionid": "1",
  "self": "http://localhost:8181/dirs/d1/files/f2$details",
  "xid": "/dirs/d1/files/f2",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2026-11-30T18:06:30.08230392Z",
  "modifiedat": "2026-11-30T18:06:30.08230392Z",
  "ancestorid": "1",
  "contenttype": "application/json",

  "file": {
    "a": 1
  },
  "documenturl": "http://localhost:8181/dirs/d1/files/f2",

  "metaurl": "http://localhost:8181/dirs/d1/files/f2/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/files/f2/versions",
  "versionscount": 1
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:       "hasdoc=true: GET $details?inline=file&doc",
		URL:        "/dirs/d1/files/f2$details?inline=file&doc",
		Method:     "GET",
		Code:       200,
		ResHeaders: []string{},
		ResBody: `{
  "fileid": "f2",
  "self": "#",
  "xid": "/dirs/d1/files/f2",

  "metaurl": "http://localhost:8181/dirs/d1/files/f2/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/files/f2/versions",
  "versionscount": 1
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:       "hasdoc=true: GET group ?inline=files.versions",
		URL:        "/dirs/d1?inline=files.versions",
		Method:     "GET",
		Code:       200,
		ResHeaders: []string{},
		ResBody: `{
  "dirid": "d1",
  "self": "http://localhost:8181/dirs/d1",
  "xid": "/dirs/d1",
  "epoch": 2,
  "createdat": "2026-11-30T18:06:30.071284277Z",
  "modifiedat": "2026-11-30T18:06:30.08230392Z",

  "files": {
    "f1": {
      "fileid": "f1",
      "versionid": "2",
      "self": "http://localhost:8181/dirs/d1/files/f1$details",
      "xid": "/dirs/d1/files/f1",
      "epoch": 1,
      "isdefault": true,
      "createdat": "2026-11-30T18:06:30.078039126Z",
      "modifiedat": "2026-11-30T18:06:30.078039126Z",
      "ancestorid": "1",
      "contenttype": "text/plain",

      "documenturl": "http://localhost:8181/dirs/d1/files/f1",

      "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",

      "versions": {
        "1": {
          "fileid": "f1",
          "versionid": "1",
          "self": "http://localhost:8181/dirs/d1/files/f1/versions/1$details",
          "xid": "/dirs/d1/files/f1/versions/1",
          "epoch": 1,
          "isdefault": false,
          "createdat": "2026-11-30T18:06:30.071284277Z",
          "modifiedat": "2026-11-30T18:06:30.071284277Z",
          "ancestorid": "1",
          "contenttype": "text/plain",

          "documenturl": "http://localhost:8181/dirs/d1/files/f1/versions/1"
        },
        "2": {
          "fileid": "f1",
          "versionid": "2",
          "self": "http://localhost:8181/dirs/d1/files/f1/versions/2$details",
          "xid": "/dirs/d1/files/f1/versions/2",
          "epoch": 1,
          "isdefault": true,
          "createdat": "2026-11-30T18:06:30.078039126Z",
          "modifiedat": "2026-11-30T18:06:30.078039126Z",
          "ancestorid": "1",
          "contenttype": "text/plain",

          "documenturl": "http://localhost:8181/dirs/d1/files/f1/versions/2"
        }
      },
      "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
      "versionscount": 2
    },
    "f2": {
      "fileid": "f2",
      "versionid": "1",
      "self": "http://localhost:8181/dirs/d1/files/f2$details",
      "xid": "/dirs/d1/files/f2",
      "epoch": 1,
      "isdefault": true,
      "createdat": "2026-11-30T18:06:30.08230392Z",
      "modifiedat": "2026-11-30T18:06:30.08230392Z",
      "ancestorid": "1",
      "contenttype": "application/json",

      "documenturl": "http://localhost:8181/dirs/d1/files/f2",

      "metaurl": "http://localhost:8181/dirs/d1/files/f2/meta",

      "versions": {
        "1": {
          "fileid": "f2",
          "versionid": "1",
          "self": "http://localhost:8181/dirs/d1/files/f2/versions/1$details",
          "xid": "/dirs/d1/files/f2/versions/1",
          "epoch": 1,
          "isdefault": true,
          "createdat": "2026-11-30T18:06:30.08230392Z",
          "modifiedat": "2026-11-30T18:06:30.08230392Z",
          "ancestorid": "1",
          "contenttype": "application/json",

          "documenturl": "http://localhost:8181/dirs/d1/files/f2/versions/1"
        }
      },
      "versionsurl": "http://localhost:8181/dirs/d1/files/f2/versions",
      "versionscount": 1
    }
  },
  "filesurl": "http://localhost:8181/dirs/d1/files",
  "filescount": 2,
  "nofilesurl": "http://localhost:8181/dirs/d1/nofiles",
  "nofilescount": 0
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:       "hasdoc=true: GET group ?inline=files.versions&doc",
		URL:        "/dirs/d1?inline=files.versions&doc",
		Method:     "GET",
		Code:       200,
		ResHeaders: []string{},
		ResBody: `{
  "dirid": "d1",
  "self": "#",
  "xid": "/dirs/d1",
  "epoch": 2,
  "createdat": "2026-11-30T18:06:30.071284277Z",
  "modifiedat": "2026-11-30T18:06:30.08230392Z",

  "files": {
    "f1": {
      "fileid": "f1",
      "self": "#/files/f1",
      "xid": "/dirs/d1/files/f1",

      "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",

      "versions": {
        "1": {
          "fileid": "f1",
          "versionid": "1",
          "self": "#/files/f1/versions/1",
          "xid": "/dirs/d1/files/f1/versions/1",
          "epoch": 1,
          "isdefault": false,
          "createdat": "2026-11-30T18:06:30.071284277Z",
          "modifiedat": "2026-11-30T18:06:30.071284277Z",
          "ancestorid": "1",
          "contenttype": "text/plain"
        },
        "2": {
          "fileid": "f1",
          "versionid": "2",
          "self": "#/files/f1/versions/2",
          "xid": "/dirs/d1/files/f1/versions/2",
          "epoch": 1,
          "isdefault": true,
          "createdat": "2026-11-30T18:06:30.078039126Z",
          "modifiedat": "2026-11-30T18:06:30.078039126Z",
          "ancestorid": "1",
          "contenttype": "text/plain"
        }
      },
      "versionsurl": "#/files/f1/versions",
      "versionscount": 2
    },
    "f2": {
      "fileid": "f2",
      "self": "#/files/f2",
      "xid": "/dirs/d1/files/f2",

      "metaurl": "http://localhost:8181/dirs/d1/files/f2/meta",

      "versions": {
        "1": {
          "fileid": "f2",
          "versionid": "1",
          "self": "#/files/f2/versions/1",
          "xid": "/dirs/d1/files/f2/versions/1",
          "epoch": 1,
          "isdefault": true,
          "createdat": "2026-11-30T18:06:30.08230392Z",
          "modifiedat": "2026-11-30T18:06:30.08230392Z",
          "ancestorid": "1",
          "contenttype": "application/json"
        }
      },
      "versionsurl": "#/files/f2/versions",
      "versionscount": 1
    }
  },
  "filesurl": "#/files",
  "filescount": 2,
  "nofilesurl": "http://localhost:8181/dirs/d1/nofiles",
  "nofilescount": 0
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:       "hasdoc=true: GET $details?inline=meta",
		URL:        "/dirs/d1/files/f2$details?inline=meta",
		Method:     "GET",
		Code:       200,
		ResHeaders: []string{},
		ResBody: `{
  "fileid": "f2",
  "versionid": "1",
  "self": "http://localhost:8181/dirs/d1/files/f2$details",
  "xid": "/dirs/d1/files/f2",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2026-11-30T18:06:30.08230392Z",
  "modifiedat": "2026-11-30T18:06:30.08230392Z",
  "ancestorid": "1",
  "contenttype": "application/json",

  "documenturl": "http://localhost:8181/dirs/d1/files/f2",

  "metaurl": "http://localhost:8181/dirs/d1/files/f2/meta",
  "meta": {
    "fileid": "f2",
    "self": "http://localhost:8181/dirs/d1/files/f2/meta",
    "xid": "/dirs/d1/files/f2/meta",
    "epoch": 1,
    "createdat": "2026-11-30T18:06:30.08230392Z",
    "modifiedat": "2026-11-30T18:06:30.08230392Z",
    "readonly": false,

    "defaultversionid": "1",
    "defaultversionurl": "http://localhost:8181/dirs/d1/files/f2/versions/1$details",
    "defaultversionsticky": false
  },

  "versionsurl": "http://localhost:8181/dirs/d1/files/f2/versions",
  "versionscount": 1
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:    "fileurl: create",
		URL:     "/dirs/d1/files/f3$details",
		Method:  "PUT",
		ReqBody: `{"fileurl":"http://example.com/f3"}`,
		Code:    201,
		ResHeaders: []string{
			"Location: http://localhost:8181/dirs/d1/files/f3$details",
			"xRegistry-txid: xxx",
		},
		ResBody: `{
  "fileid": "f3",
  "versionid": "1",
  "self": "http://localhost:8181/dirs/d1/files/f3$details",
  "xid": "/dirs/d1/files/f3",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2026-11-30T18:06:30.086517817Z",
  "modifiedat": "2026-11-30T18:06:30.086517817Z",
  "ancestorid": "1",

  "fileurl": "http://example.com/f3",
  "documenturl": "http://example.com/f3",

  "metaurl": "http://localhost:8181/dirs/d1/files/f3/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/files/f3/versions",
  "versionscount": 1
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:   "fileurl: GET content",
		URL:    "/dirs/d1/files/f3",
		Method: "GET",
		Code:   303,
		ResHeaders: []string{
			"Content-Location: http://localhost:8181/dirs/d1/files/f3/versions/1",
			"Location: http://example.com/f3",
			"xRegistry-ancestorid: 1",
			"xRegistry-createdat: 2026-11-30T18:06:30.086517817Z",
			"xRegistry-detailsurl: http://localhost:8181/dirs/d1/files/f3$details",
			"xRegistry-documenturl: http://example.com/f3",
			"xRegistry-epoch: 1",
			"xRegistry-fileid: f3",
			"xRegistry-fileurl: http://example.com/f3",
			"xRegistry-isdefault: true",
			"xRegistry-metaurl: http://localhost:8181/dirs/d1/files/f3/meta",
			"xRegistry-modifiedat: 2026-11-30T18:06:30.086517817Z",
			"xRegistry-self: http://localhost:8181/dirs/d1/files/f3",
			"xRegistry-versionid: 1",
			"xRegistry-versionscount: 1",
			"xRegistry-versionsurl: http://localhost:8181/dirs/d1/files/f3/versions",
			"xRegistry-xid: /dirs/d1/files/f3",
			"xRegistry-txid: xxx",
		},
		ResBody: ``,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:       "fileurl: GET $details",
		URL:        "/dirs/d1/files/f3$details",
		Method:     "GET",
		Code:       200,
		ResHeaders: []string{},
		ResBody: `{
  "fileid": "f3",
  "versionid": "1",
  "self": "http://localhost:8181/dirs/d1/files/f3$details",
  "xid": "/dirs/d1/files/f3",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2026-11-30T18:06:30.086517817Z",
  "modifiedat": "2026-11-30T18:06:30.086517817Z",
  "ancestorid": "1",

  "fileurl": "http://example.com/f3",
  "documenturl": "http://example.com/f3",

  "metaurl": "http://localhost:8181/dirs/d1/files/f3/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/files/f3/versions",
  "versionscount": 1
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:       "fileurl: GET $details?doc",
		URL:        "/dirs/d1/files/f3$details?doc",
		Method:     "GET",
		Code:       200,
		ResHeaders: []string{},
		ResBody: `{
  "fileid": "f3",
  "self": "#",
  "xid": "/dirs/d1/files/f3",

  "metaurl": "http://localhost:8181/dirs/d1/files/f3/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/files/f3/versions",
  "versionscount": 1
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:       "fileurl: GET content?doc",
		URL:        "/dirs/d1/files/f3?doc",
		Method:     "GET",
		Code:       200,
		ResHeaders: []string{},
		ResBody: `{
  "fileid": "f3",
  "self": "#",
  "xid": "/dirs/d1/files/f3",

  "metaurl": "http://localhost:8181/dirs/d1/files/f3/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/files/f3/versions",
  "versionscount": 1
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:       "fileurl: GET version $details",
		URL:        "/dirs/d1/files/f3/versions/1$details",
		Method:     "GET",
		Code:       200,
		ResHeaders: []string{},
		ResBody: `{
  "fileid": "f3",
  "versionid": "1",
  "self": "http://localhost:8181/dirs/d1/files/f3/versions/1$details",
  "xid": "/dirs/d1/files/f3/versions/1",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2026-11-30T18:06:30.086517817Z",
  "modifiedat": "2026-11-30T18:06:30.086517817Z",
  "ancestorid": "1",

  "fileurl": "http://example.com/f3",
  "documenturl": "http://example.com/f3"
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:    "fileproxyurl: create",
		URL:     "/dirs/d1/files/f4$details",
		Method:  "PUT",
		ReqBody: `{"fileproxyurl":"http://localhost:8282/EMPTY-Proxy"}`,
		Code:    201,
		ResHeaders: []string{
			"Location: http://localhost:8181/dirs/d1/files/f4$details",
			"xRegistry-txid: xxx",
		},
		ResBody: `{
  "fileid": "f4",
  "versionid": "1",
  "self": "http://localhost:8181/dirs/d1/files/f4$details",
  "xid": "/dirs/d1/files/f4",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2026-11-30T18:06:30.089030565Z",
  "modifiedat": "2026-11-30T18:06:30.089030565Z",
  "ancestorid": "1",

  "fileproxyurl": "http://localhost:8282/EMPTY-Proxy",
  "documenturl": "http://localhost:8181/dirs/d1/files/f4",

  "metaurl": "http://localhost:8181/dirs/d1/files/f4/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/files/f4/versions",
  "versionscount": 1
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:   "fileproxyurl: GET content",
		URL:    "/dirs/d1/files/f4",
		Method: "GET",
		Code:   200,
		ResHeaders: []string{
			"Content-Location: http://localhost:8181/dirs/d1/files/f4/versions/1",
			"xRegistry-ancestorid: 1",
			"xRegistry-createdat: 2026-11-30T18:06:30.089030565Z",
			"xRegistry-detailsurl: http://localhost:8181/dirs/d1/files/f4$details",
			"xRegistry-documenturl: http://localhost:8181/dirs/d1/files/f4",
			"xRegistry-epoch: 1",
			"xRegistry-fileid: f4",
			"xRegistry-fileproxyurl: http://localhost:8282/EMPTY-Proxy",
			"xRegistry-isdefault: true",
			"xRegistry-metaurl: http://localhost:8181/dirs/d1/files/f4/meta",
			"xRegistry-modifiedat: 2026-11-30T18:06:30.089030565Z",
			"xRegistry-self: http://localhost:8181/dirs/d1/files/f4",
			"xRegistry-versionid: 1",
			"xRegistry-versionscount: 1",
			"xRegistry-versionsurl: http://localhost:8181/dirs/d1/files/f4/versions",
			"xRegistry-xid: /dirs/d1/files/f4",
			"xRegistry-txid: xxx",
		},
		ResBody: `hello-Proxy
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:       "fileproxyurl: GET $details",
		URL:        "/dirs/d1/files/f4$details",
		Method:     "GET",
		Code:       200,
		ResHeaders: []string{},
		ResBody: `{
  "fileid": "f4",
  "versionid": "1",
  "self": "http://localhost:8181/dirs/d1/files/f4$details",
  "xid": "/dirs/d1/files/f4",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2026-11-30T18:06:30.089030565Z",
  "modifiedat": "2026-11-30T18:06:30.089030565Z",
  "ancestorid": "1",

  "fileproxyurl": "http://localhost:8282/EMPTY-Proxy",
  "documenturl": "http://localhost:8181/dirs/d1/files/f4",

  "metaurl": "http://localhost:8181/dirs/d1/files/f4/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/files/f4/versions",
  "versionscount": 1
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:       "fileproxyurl: GET $details?doc",
		URL:        "/dirs/d1/files/f4$details?doc",
		Method:     "GET",
		Code:       200,
		ResHeaders: []string{},
		ResBody: `{
  "fileid": "f4",
  "self": "#",
  "xid": "/dirs/d1/files/f4",

  "metaurl": "http://localhost:8181/dirs/d1/files/f4/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/files/f4/versions",
  "versionscount": 1
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:    "xref: create",
		URL:     "/dirs/d1/files/fx/meta",
		Method:  "PUT",
		ReqBody: `{"xref":"/dirs/d1/files/f1"}`,
		Code:    201,
		ResHeaders: []string{
			"Location: http://localhost:8181/dirs/d1/files/fx/meta",
			"xRegistry-txid: xxx",
		},
		ResBody: `{
  "fileid": "fx",
  "self": "http://localhost:8181/dirs/d1/files/fx/meta",
  "xid": "/dirs/d1/files/fx/meta",
  "xref": "/dirs/d1/files/f1",
  "epoch": 2,
  "createdat": "2026-11-30T18:06:30.071284277Z",
  "modifiedat": "2026-11-30T18:06:30.078039126Z",
  "readonly": false,

  "defaultversionid": "2",
  "defaultversionurl": "http://localhost:8181/dirs/d1/files/fx/versions/2$details",
  "defaultversionsticky": false
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:   "xref: GET content",
		URL:    "/dirs/d1/files/fx",
		Method: "GET",
		Code:   200,
		ResHeaders: []string{
			"Content-Location: http://localhost:8181/dirs/d1/files/fx/versions/2",
			"xRegistry-ancestorid: 1",
			"xRegistry-createdat: 2026-11-30T18:06:30.078039126Z",
			"xRegistry-detailsurl: http://localhost:8181/dirs/d1/files/fx$details",
			"xRegistry-documenturl: http://localhost:8181/dirs/d1/files/fx",
			"xRegistry-epoch: 1",
			"xRegistry-fileid: fx",
			"xRegistry-isdefault: true",
			"xRegistry-metaurl: http://localhost:8181/dirs/d1/files/fx/meta",
			"xRegistry-modifiedat: 2026-11-30T18:06:30.078039126Z",
			"xRegistry-self: http://localhost:8181/dirs/d1/files/fx",
			"xRegistry-versionid: 2",
			"xRegistry-versionscount: 2",
			"xRegistry-versionsurl: http://localhost:8181/dirs/d1/files/fx/versions",
			"xRegistry-xid: /dirs/d1/files/fx",
			"xRegistry-txid: xxx",
		},
		ResBody: `world`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:       "xref: GET $details",
		URL:        "/dirs/d1/files/fx$details",
		Method:     "GET",
		Code:       200,
		ResHeaders: []string{},
		ResBody: `{
  "fileid": "fx",
  "versionid": "2",
  "self": "http://localhost:8181/dirs/d1/files/fx$details",
  "xid": "/dirs/d1/files/fx",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2026-11-30T18:06:30.078039126Z",
  "modifiedat": "2026-11-30T18:06:30.078039126Z",
  "ancestorid": "1",
  "contenttype": "text/plain",

  "documenturl": "http://localhost:8181/dirs/d1/files/fx",

  "metaurl": "http://localhost:8181/dirs/d1/files/fx/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/files/fx/versions",
  "versionscount": 2
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:       "xref: GET $details?doc",
		URL:        "/dirs/d1/files/fx$details?doc",
		Method:     "GET",
		Code:       200,
		ResHeaders: []string{},
		ResBody: `{
  "fileid": "fx",
  "self": "#",
  "xid": "/dirs/d1/files/fx",

  "metaurl": "http://localhost:8181/dirs/d1/files/fx/meta"
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:       "xref: GET content?doc",
		URL:        "/dirs/d1/files/fx?doc",
		Method:     "GET",
		Code:       200,
		ResHeaders: []string{},
		ResBody: `{
  "fileid": "fx",
  "self": "#",
  "xid": "/dirs/d1/files/fx",

  "metaurl": "http://localhost:8181/dirs/d1/files/fx/meta"
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:       "xref: GET meta",
		URL:        "/dirs/d1/files/fx/meta",
		Method:     "GET",
		Code:       200,
		ResHeaders: []string{},
		ResBody: `{
  "fileid": "fx",
  "self": "http://localhost:8181/dirs/d1/files/fx/meta",
  "xid": "/dirs/d1/files/fx/meta",
  "xref": "/dirs/d1/files/f1",
  "epoch": 2,
  "createdat": "2026-11-30T18:06:30.071284277Z",
  "modifiedat": "2026-11-30T18:06:30.078039126Z",
  "readonly": false,

  "defaultversionid": "2",
  "defaultversionurl": "http://localhost:8181/dirs/d1/files/fx/versions/2$details",
  "defaultversionsticky": false
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:       "xref: GET versions",
		URL:        "/dirs/d1/files/fx/versions",
		Method:     "GET",
		Code:       200,
		ResHeaders: []string{},
		ResBody: `{
  "1": {
    "fileid": "fx",
    "versionid": "1",
    "self": "http://localhost:8181/dirs/d1/files/fx/versions/1$details",
    "xid": "/dirs/d1/files/fx/versions/1",
    "epoch": 1,
    "isdefault": false,
    "createdat": "2026-11-30T18:06:30.071284277Z",
    "modifiedat": "2026-11-30T18:06:30.071284277Z",
    "ancestorid": "1",
    "contenttype": "text/plain",

    "documenturl": "http://localhost:8181/dirs/d1/files/fx/versions/1"
  },
  "2": {
    "fileid": "fx",
    "versionid": "2",
    "self": "http://localhost:8181/dirs/d1/files/fx/versions/2$details",
    "xid": "/dirs/d1/files/fx/versions/2",
    "epoch": 1,
    "isdefault": true,
    "createdat": "2026-11-30T18:06:30.078039126Z",
    "modifiedat": "2026-11-30T18:06:30.078039126Z",
    "ancestorid": "1",
    "contenttype": "text/plain",

    "documenturl": "http://localhost:8181/dirs/d1/files/fx/versions/2"
  }
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:       "xref: GET version $details",
		URL:        "/dirs/d1/files/fx/versions/1$details",
		Method:     "GET",
		Code:       200,
		ResHeaders: []string{},
		ResBody: `{
  "fileid": "fx",
  "versionid": "1",
  "self": "http://localhost:8181/dirs/d1/files/fx/versions/1$details",
  "xid": "/dirs/d1/files/fx/versions/1",
  "epoch": 1,
  "isdefault": false,
  "createdat": "2026-11-30T18:06:30.071284277Z",
  "modifiedat": "2026-11-30T18:06:30.071284277Z",
  "ancestorid": "1",
  "contenttype": "text/plain",

  "documenturl": "http://localhost:8181/dirs/d1/files/fx/versions/1"
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:   "xref: GET version content",
		URL:    "/dirs/d1/files/fx/versions/1",
		Method: "GET",
		Code:   200,
		ResHeaders: []string{
			"Content-Location: http://localhost:8181/dirs/d1/files/fx/versions/1",
			"xRegistry-ancestorid: 1",
			"xRegistry-createdat: 2026-11-30T18:06:30.071284277Z",
			"xRegistry-detailsurl: http://localhost:8181/dirs/d1/files/fx/versions/1$details",
			"xRegistry-documenturl: http://localhost:8181/dirs/d1/files/fx/versions/1",
			"xRegistry-epoch: 1",
			"xRegistry-fileid: fx",
			"xRegistry-isdefault: false",
			"xRegistry-modifiedat: 2026-11-30T18:06:30.071284277Z",
			"xRegistry-self: http://localhost:8181/dirs/d1/files/fx/versions/1",
			"xRegistry-versionid: 1",
			"xRegistry-xid: /dirs/d1/files/fx/versions/1",
			"xRegistry-txid: xxx",
		},
		ResBody: `hello`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:       "xref: GET group ?inline=files",
		URL:        "/dirs/d1?inline=files",
		Method:     "GET",
		Code:       200,
		ResHeaders: []string{},
		ResBody: `{
  "dirid": "d1",
  "self": "http://localhost:8181/dirs/d1",
  "xid": "/dirs/d1",
  "epoch": 5,
  "createdat": "2026-11-30T18:06:30.071284277Z",
  "modifiedat": "2026-11-30T18:06:30.093808368Z",

  "files": {
    "f1": {
      "fileid": "f1",
      "versionid": "2",
      "self": "http://localhost:8181/dirs/d1/files/f1$details",
      "xid": "/dirs/d1/files/f1",
      "epoch": 1,
      "isdefault": true,
      "createdat": "2026-11-30T18:06:30.078039126Z",
      "modifiedat": "2026-11-30T18:06:30.078039126Z",
      "ancestorid": "1",
      "contenttype": "text/plain",

      "documenturl": "http://localhost:8181/dirs/d1/files/f1",

      "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",

      "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
      "versionscount": 2
    },
    "f2": {
      "fileid": "f2",
      "versionid": "1",
      "self": "http://localhost:8181/dirs/d1/files/f2$details",
      "xid": "/dirs/d1/files/f2",
      "epoch": 1,
      "isdefault": true,
      "createdat": "2026-11-30T18:06:30.08230392Z",
      "modifiedat": "2026-11-30T18:06:30.08230392Z",
      "ancestorid": "1",
      "contenttype": "application/json",

      "documenturl": "http://localhost:8181/dirs/d1/files/f2",

      "metaurl": "http://localhost:8181/dirs/d1/files/f2/meta",

      "versionsurl": "http://localhost:8181/dirs/d1/files/f2/versions",
      "versionscount": 1
    },
    "f3": {
      "fileid": "f3",
      "versionid": "1",
      "self": "http://localhost:8181/dirs/d1/files/f3$details",
      "xid": "/dirs/d1/files/f3",
      "epoch": 1,
      "isdefault": true,
      "createdat": "2026-11-30T18:06:30.086517817Z",
      "modifiedat": "2026-11-30T18:06:30.086517817Z",
      "ancestorid": "1",

      "fileurl": "http://example.com/f3",
      "documenturl": "http://example.com/f3",

      "metaurl": "http://localhost:8181/dirs/d1/files/f3/meta",

      "versionsurl": "http://localhost:8181/dirs/d1/files/f3/versions",
      "versionscount": 1
    },
    "f4": {
      "fileid": "f4",
      "versionid": "1",
      "self": "http://localhost:8181/dirs/d1/files/f4$details",
      "xid": "/dirs/d1/files/f4",
      "epoch": 1,
      "isdefault": true,
      "createdat": "2026-11-30T18:06:30.089030565Z",
      "modifiedat": "2026-11-30T18:06:30.089030565Z",
      "ancestorid": "1",

      "fileproxyurl": "http://localhost:8282/EMPTY-Proxy",
      "documenturl": "http://localhost:8181/dirs/d1/files/f4",

      "metaurl": "http://localhost:8181/dirs/d1/files/f4/meta",

      "versionsurl": "http://localhost:8181/dirs/d1/files/f4/versions",
      "versionscount": 1
    },
    "fx": {
      "fileid": "fx",
      "versionid": "2",
      "self": "http://localhost:8181/dirs/d1/files/fx$details",
      "xid": "/dirs/d1/files/fx",
      "epoch": 1,
      "isdefault": true,
      "createdat": "2026-11-30T18:06:30.078039126Z",
      "modifiedat": "2026-11-30T18:06:30.078039126Z",
      "ancestorid": "1",
      "contenttype": "text/plain",

      "documenturl": "http://localhost:8181/dirs/d1/files/fx",

      "metaurl": "http://localhost:8181/dirs/d1/files/fx/meta",

      "versionsurl": "http://localhost:8181/dirs/d1/files/fx/versions",
      "versionscount": 2
    }
  },
  "filesurl": "http://localhost:8181/dirs/d1/files",
  "filescount": 5,
  "nofilesurl": "http://localhost:8181/dirs/d1/nofiles",
  "nofilescount": 0
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:    "xref to fileurl: create",
		URL:     "/dirs/d1/files/fy/meta",
		Method:  "PUT",
		ReqBody: `{"xref":"/dirs/d1/files/f3"}`,
		Code:    201,
		ResHeaders: []string{
			"Location: http://localhost:8181/dirs/d1/files/fy/meta",
			"xRegistry-txid: xxx",
		},
		ResBody: `{
  "fileid": "fy",
  "self": "http://localhost:8181/dirs/d1/files/fy/meta",
  "xid": "/dirs/d1/files/fy/meta",
  "xref": "/dirs/d1/files/f3",
  "epoch": 1,
  "createdat": "2026-11-30T18:06:30.086517817Z",
  "modifiedat": "2026-11-30T18:06:30.086517817Z",
  "readonly": false,

  "defaultversionid": "1",
  "defaultversionurl": "http://localhost:8181/dirs/d1/files/fy/versions/1$details",
  "defaultversionsticky": false
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:   "xref to fileurl: GET content",
		URL:    "/dirs/d1/files/fy",
		Method: "GET",
		Code:   303,
		ResHeaders: []string{
			"Content-Location: http://localhost:8181/dirs/d1/files/fy/versions/1",
			"Location: http://example.com/f3",
			"xRegistry-ancestorid: 1",
			"xRegistry-createdat: 2026-11-30T18:06:30.086517817Z",
			"xRegistry-detailsurl: http://localhost:8181/dirs/d1/files/fy$details",
			"xRegistry-documenturl: http://example.com/f3",
			"xRegistry-epoch: 1",
			"xRegistry-fileid: fy",
			"xRegistry-fileurl: http://example.com/f3",
			"xRegistry-isdefault: true",
			"xRegistry-metaurl: http://localhost:8181/dirs/d1/files/fy/meta",
			"xRegistry-modifiedat: 2026-11-30T18:06:30.086517817Z",
			"xRegistry-self: http://localhost:8181/dirs/d1/files/fy",
			"xRegistry-versionid: 1",
			"xRegistry-versionscount: 1",
			"xRegistry-versionsurl: http://localhost:8181/dirs/d1/files/fy/versions",
			"xRegistry-xid: /dirs/d1/files/fy",
			"xRegistry-txid: xxx",
		},
		ResBody: ``,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:       "xref to fileurl: GET $details",
		URL:        "/dirs/d1/files/fy$details",
		Method:     "GET",
		Code:       200,
		ResHeaders: []string{},
		ResBody: `{
  "fileid": "fy",
  "versionid": "1",
  "self": "http://localhost:8181/dirs/d1/files/fy$details",
  "xid": "/dirs/d1/files/fy",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2026-11-30T18:06:30.086517817Z",
  "modifiedat": "2026-11-30T18:06:30.086517817Z",
  "ancestorid": "1",

  "fileurl": "http://example.com/f3",
  "documenturl": "http://example.com/f3",

  "metaurl": "http://localhost:8181/dirs/d1/files/fy/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/files/fy/versions",
  "versionscount": 1
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:       "xref removed: PUT meta w/o xref",
		URL:        "/dirs/d1/files/fx/meta",
		Method:     "PUT",
		ReqBody:    `{}`,
		Code:       200,
		ResHeaders: []string{},
		ResBody: `{
  "fileid": "fx",
  "self": "http://localhost:8181/dirs/d1/files/fx/meta",
  "xid": "/dirs/d1/files/fx/meta",
  "epoch": 2,
  "createdat": "2026-11-30T18:06:30.093808368Z",
  "modifiedat": "2026-11-30T18:06:30.102412445Z",
  "readonly": false,

  "defaultversionid": "3",
  "defaultversionurl": "http://localhost:8181/dirs/d1/files/fx/versions/3$details",
  "defaultversionsticky": false
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:       "xref removed: GET $details",
		URL:        "/dirs/d1/files/fx$details",
		Method:     "GET",
		Code:       200,
		ResHeaders: []string{},
		ResBody: `{
  "fileid": "fx",
  "versionid": "3",
  "self": "http://localhost:8181/dirs/d1/files/fx$details",
  "xid": "/dirs/d1/files/fx",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2026-11-30T18:06:30.102412445Z",
  "modifiedat": "2026-11-30T18:06:30.102412445Z",
  "ancestorid": "3",

  "documenturl": "http://localhost:8181/dirs/d1/files/fx",

  "metaurl": "http://localhost:8181/dirs/d1/files/fx/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/files/fx/versions",
  "versionscount": 1
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:    "hasdoc=false: create",
		URL:     "/dirs/d1/nofiles/n1",
		Method:  "PUT",
		ReqBody: `{"name":"n1"}`,
		Code:    201,
		ResHeaders: []string{
			"Location: http://localhost:8181/dirs/d1/nofiles/n1",
			"xRegistry-txid: xxx",
		},
		ResBody: `{
  "nofileid": "n1",
  "versionid": "1",
  "self": "http://localhost:8181/dirs/d1/nofiles/n1",
  "xid": "/dirs/d1/nofiles/n1",
  "epoch": 1,
  "name": "n1",
  "isdefault": true,
  "createdat": "2026-11-30T18:06:30.103400243Z",
  "modifiedat": "2026-11-30T18:06:30.103400243Z",
  "ancestorid": "1",

  "metaurl": "http://localhost:8181/dirs/d1/nofiles/n1/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/nofiles/n1/versions",
  "versionscount": 1
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:       "hasdoc=false: GET",
		URL:        "/dirs/d1/nofiles/n1",
		Method:     "GET",
		Code:       200,
		ResHeaders: []string{},
		ResBody: `{
  "nofileid": "n1",
  "versionid": "1",
  "self": "http://localhost:8181/dirs/d1/nofiles/n1",
  "xid": "/dirs/d1/nofiles/n1",
  "epoch": 1,
  "name": "n1",
  "isdefault": true,
  "createdat": "2026-11-30T18:06:30.103400243Z",
  "modifiedat": "2026-11-30T18:06:30.103400243Z",
  "ancestorid": "1",

  "metaurl": "http://localhost:8181/dirs/d1/nofiles/n1/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/nofiles/n1/versions",
  "versionscount": 1
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:       "hasdoc=false: GET $details",
		URL:        "/dirs/d1/nofiles/n1$details",
		Method:     "GET",
		Code:       200,
		ResHeaders: []string{},
		ResBody: `{
  "nofileid": "n1",
  "versionid": "1",
  "self": "http://localhost:8181/dirs/d1/nofiles/n1",
  "xid": "/dirs/d1/nofiles/n1",
  "epoch": 1,
  "name": "n1",
  "isdefault": true,
  "createdat": "2026-11-30T18:06:30.103400243Z",
  "modifiedat": "2026-11-30T18:06:30.103400243Z",
  "ancestorid": "1",

  "metaurl": "http://localhost:8181/dirs/d1/nofiles/n1/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/nofiles/n1/versions",
  "versionscount": 1
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:       "hasdoc=false: GET $details?doc",
		URL:        "/dirs/d1/nofiles/n1$details?doc",
		Method:     "GET",
		Code:       200,
		ResHeaders: []string{},
		ResBody: `{
  "nofileid": "n1",
  "self": "#",
  "xid": "/dirs/d1/nofiles/n1",

  "metaurl": "http://localhost:8181/dirs/d1/nofiles/n1/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/nofiles/n1/versions",
  "versionscount": 1
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:       "hasdoc=false: GET ?doc",
		URL:        "/dirs/d1/nofiles/n1?doc",
		Method:     "GET",
		Code:       200,
		ResHeaders: []string{},
		ResBody: `{
  "nofileid": "n1",
  "self": "#",
  "xid": "/dirs/d1/nofiles/n1",

  "metaurl": "http://localhost:8181/dirs/d1/nofiles/n1/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/nofiles/n1/versions",
  "versionscount": 1
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:       "hasdoc=false: GET version",
		URL:        "/dirs/d1/nofiles/n1/versions/1",
		Method:     "GET",
		Code:       200,
		ResHeaders: []string{},
		ResBody: `{
  "nofileid": "n1",
  "versionid": "1",
  "self": "http://localhost:8181/dirs/d1/nofiles/n1/versions/1",
  "xid": "/dirs/d1/nofiles/n1/versions/1",
  "epoch": 1,
  "name": "n1",
  "isdefault": true,
  "createdat": "2026-11-30T18:06:30.103400243Z",
  "modifiedat": "2026-11-30T18:06:30.103400243Z",
  "ancestorid": "1"
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:       "hasdoc=false: GET versions",
		URL:        "/dirs/d1/nofiles/n1/versions",
		Method:     "GET",
		Code:       200,
		ResHeaders: []string{},
		ResBody: `{
  "1": {
    "nofileid": "n1",
    "versionid": "1",
    "self": "http://localhost:8181/dirs/d1/nofiles/n1/versions/1",
    "xid": "/dirs/d1/nofiles/n1/versions/1",
    "epoch": 1,
    "name": "n1",
    "isdefault": true,
    "createdat": "2026-11-30T18:06:30.103400243Z",
    "modifiedat": "2026-11-30T18:06:30.103400243Z",
    "ancestorid": "1"
  }
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:    "hasdoc=false: xref create",
		URL:     "/dirs/d1/nofiles/nx/meta",
		Method:  "PUT",
		ReqBody: `{"xref":"/dirs/d1/nofiles/n1"}`,
		Code:    201,
		ResHeaders: []string{
			"Location: http://localhost:8181/dirs/d1/nofiles/nx/meta",
			"xRegistry-txid: xxx",
		},
		ResBody: `{
  "nofileid": "nx",
  "self": "http://localhost:8181/dirs/d1/nofiles/nx/meta",
  "xid": "/dirs/d1/nofiles/nx/meta",
  "xref": "/dirs/d1/nofiles/n1",
  "epoch": 1,
  "createdat": "2026-11-30T18:06:30.103400243Z",
  "modifiedat": "2026-11-30T18:06:30.103400243Z",
  "readonly": false,

  "defaultversionid": "1",
  "defaultversionurl": "http://localhost:8181/dirs/d1/nofiles/nx/versions/1",
  "defaultversionsticky": false
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:       "hasdoc=false: xref GET",
		URL:        "/dirs/d1/nofiles/nx",
		Method:     "GET",
		Code:       200,
		ResHeaders: []string{},
		ResBody: `{
  "nofileid": "nx",
  "versionid": "1",
  "self": "http://localhost:8181/dirs/d1/nofiles/nx",
  "xid": "/dirs/d1/nofiles/nx",
  "epoch": 1,
  "name": "n1",
  "isdefault": true,
  "createdat": "2026-11-30T18:06:30.103400243Z",
  "modifiedat": "2026-11-30T18:06:30.103400243Z",
  "ancestorid": "1",

  "metaurl": "http://localhost:8181/dirs/d1/nofiles/nx/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/nofiles/nx/versions",
  "versionscount": 1
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:       "hasdoc=false: xref GET $details",
		URL:        "/dirs/d1/nofiles/nx$details",
		Method:     "GET",
		Code:       200,
		ResHeaders: []string{},
		ResBody: `{
  "nofileid": "nx",
  "versionid": "1",
  "self": "http://localhost:8181/dirs/d1/nofiles/nx",
  "xid": "/dirs/d1/nofiles/nx",
  "epoch": 1,
  "name": "n1",
  "isdefault": true,
  "createdat": "2026-11-30T18:06:30.103400243Z",
  "modifiedat": "2026-11-30T18:06:30.103400243Z",
  "ancestorid": "1",

  "metaurl": "http://localhost:8181/dirs/d1/nofiles/nx/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/nofiles/nx/versions",
  "versionscount": 1
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:       "hasdoc=false: GET group ?inline=nofiles.versions",
		URL:        "/dirs/d1?inline=nofiles.versions",
		Method:     "GET",
		Code:       200,
		ResHeaders: []string{},
		ResBody: `{
  "dirid": "d1",
  "self": "http://localhost:8181/dirs/d1",
  "xid": "/dirs/d1",
  "epoch": 8,
  "createdat": "2026-11-30T18:06:30.071284277Z",
  "modifiedat": "2026-11-30T18:06:30.107513846Z",

  "filesurl": "http://localhost:8181/dirs/d1/files",
  "filescount": 6,
  "nofiles": {
    "n1": {
      "nofileid": "n1",
      "versionid": "1",
      "self": "http://localhost:8181/dirs/d1/nofiles/n1",
      "xid": "/dirs/d1/nofiles/n1",
      "epoch": 1,
      "name": "n1",
      "isdefault": true,
      "createdat": "2026-11-30T18:06:30.103400243Z",
      "modifiedat": "2026-11-30T18:06:30.103400243Z",
      "ancestorid": "1",

      "metaurl": "http://localhost:8181/dirs/d1/nofiles/n1/meta",

      "versions": {
        "1": {
          "nofileid": "n1",
          "versionid": "1",
          "self": "http://localhost:8181/dirs/d1/nofiles/n1/versions/1",
          "xid": "/dirs/d1/nofiles/n1/versions/1",
          "epoch": 1,
          "name": "n1",
          "isdefault": true,
          "createdat": "2026-11-30T18:06:30.103400243Z",
          "modifiedat": "2026-11-30T18:06:30.103400243Z",
          "ancestorid": "1"
        }
      },
      "versionsurl": "http://localhost:8181/dirs/d1/nofiles/n1/versions",
      "versionscount": 1
    },
    "nx": {
      "nofileid": "nx",
      "versionid": "1",
      "self": "http://localhost:8181/dirs/d1/nofiles/nx",
      "xid": "/dirs/d1/nofiles/nx",
      "epoch": 1,
      "name": "n1",
      "isdefault": true,
      "createdat": "2026-11-30T18:06:30.103400243Z",
      "modifiedat": "2026-11-30T18:06:30.103400243Z",
      "ancestorid": "1",

      "metaurl": "http://localhost:8181/dirs/d1/nofiles/nx/meta",

      "versions": {
        "1": {
          "nofileid": "nx",
          "versionid": "1",
          "self": "http://localhost:8181/dirs/d1/nofiles/nx/versions/1",
          "xid": "/dirs/d1/nofiles/nx/versions/1",
          "epoch": 1,
          "name": "n1",
          "isdefault": true,
          "createdat": "2026-11-30T18:06:30.103400243Z",
          "modifiedat": "2026-11-30T18:06:30.103400243Z",
          "ancestorid": "1"
        }
      },
      "versionsurl": "http://localhost:8181/dirs/d1/nofiles/nx/versions",
      "versionscount": 1
    }
  },
  "nofilesurl": "http://localhost:8181/dirs/d1/nofiles",
  "nofilescount": 2
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:   "readonly: documenturl header on PUT is ignored",
		URL:    "/dirs/d1/files/f5",
		Method: "PUT",
		ReqHeaders: []string{
			"xRegistry-documenturl: http://foo.com",
		},
		ReqBody: `x`,
		Code:    201,
		ResHeaders: []string{
			"Content-Location: http://localhost:8181/dirs/d1/files/f5/versions/1",
			"Location: http://localhost:8181/dirs/d1/files/f5",
			"xRegistry-ancestorid: 1",
			"xRegistry-createdat: 2026-11-30T18:06:30.110005237Z",
			"xRegistry-detailsurl: http://localhost:8181/dirs/d1/files/f5$details",
			"xRegistry-documenturl: http://localhost:8181/dirs/d1/files/f5",
			"xRegistry-epoch: 1",
			"xRegistry-fileid: f5",
			"xRegistry-isdefault: true",
			"xRegistry-metaurl: http://localhost:8181/dirs/d1/files/f5/meta",
			"xRegistry-modifiedat: 2026-11-30T18:06:30.110005237Z",
			"xRegistry-self: http://localhost:8181/dirs/d1/files/f5",
			"xRegistry-versionid: 1",
			"xRegistry-versionscount: 1",
			"xRegistry-versionsurl: http://localhost:8181/dirs/d1/files/f5/versions",
			"xRegistry-xid: /dirs/d1/files/f5",
			"xRegistry-txid: xxx",
		},
		ResBody: `x`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:   "readonly: detailsurl header on PUT is ignored",
		URL:    "/dirs/d1/files/f7",
		Method: "PUT",
		ReqHeaders: []string{
			"xRegistry-detailsurl: http://foo.com",
		},
		ReqBody: `x`,
		Code:    201,
		ResHeaders: []string{
			"Content-Location: http://localhost:8181/dirs/d1/files/f7/versions/1",
			"Location: http://localhost:8181/dirs/d1/files/f7",
			"xRegistry-ancestorid: 1",
			"xRegistry-createdat: 2026-11-30T18:06:30.110005237Z",
			"xRegistry-detailsurl: http://localhost:8181/dirs/d1/files/f7$details",
			"xRegistry-documenturl: http://localhost:8181/dirs/d1/files/f7",
			"xRegistry-epoch: 1",
			"xRegistry-fileid: f7",
			"xRegistry-isdefault: true",
			"xRegistry-metaurl: http://localhost:8181/dirs/d1/files/f7/meta",
			"xRegistry-modifiedat: 2026-11-30T18:06:30.110005237Z",
			"xRegistry-self: http://localhost:8181/dirs/d1/files/f7",
			"xRegistry-versionid: 1",
			"xRegistry-versionscount: 1",
			"xRegistry-versionsurl: http://localhost:8181/dirs/d1/files/f7/versions",
			"xRegistry-xid: /dirs/d1/files/f7",
			"xRegistry-txid: xxx",
		},
		ResBody: `x`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:       "readonly: $details body",
		URL:        "/dirs/d1/files/f5$details",
		Method:     "PUT",
		ReqBody:    `{"documenturl":"http://foo.com"}`,
		Code:       200,
		ResHeaders: []string{},
		ResBody: `{
  "fileid": "f5",
  "versionid": "1",
  "self": "http://localhost:8181/dirs/d1/files/f5$details",
  "xid": "/dirs/d1/files/f5",
  "epoch": 2,
  "isdefault": true,
  "createdat": "2026-11-30T18:06:30.110005237Z",
  "modifiedat": "2026-11-30T18:06:30.111745823Z",
  "ancestorid": "1",

  "documenturl": "http://localhost:8181/dirs/d1/files/f5",

  "metaurl": "http://localhost:8181/dirs/d1/files/f5/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/files/f5/versions",
  "versionscount": 1
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:       "update w/ PATCH keeps documenturl",
		URL:        "/dirs/d1/files/f1$details",
		Method:     "PATCH",
		ReqBody:    `{"name":"patched"}`,
		Code:       200,
		ResHeaders: []string{},
		ResBody: `{
  "fileid": "f1",
  "versionid": "2",
  "self": "http://localhost:8181/dirs/d1/files/f1$details",
  "xid": "/dirs/d1/files/f1",
  "epoch": 2,
  "name": "patched",
  "isdefault": true,
  "createdat": "2026-11-30T18:06:30.078039126Z",
  "modifiedat": "2026-11-30T18:06:30.113171131Z",
  "ancestorid": "1",
  "contenttype": "text/plain",

  "documenturl": "http://localhost:8181/dirs/d1/files/f1",

  "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
  "versionscount": 2
}
`,
	})
}

func TestHTTPTxIDHeader(t *testing.T) {
	reg := NewRegistry("TestHTTPTxIDHeader")
	defer PassDeleteReg(t, reg)

	XHTTP(t, reg, "PUT", "/modelsource", MODEL_DIRS, 200, "*")
	XHTTP(t, reg, "PUT", "/dirs/d1/files/f1$details", `{}`, 201, "*")

	seen := map[string]bool{}
	check := func(method, path string, code int, isErr bool) {
		t.Helper()
		res := XHTTP(t, reg, method, path, "", code, "*")
		txid := res.Header.Get(HEADER_TXID)
		XCheck(t, regexp.MustCompile(`^[0-9a-f]{16}$`).MatchString(txid),
			"%s %s: bad %s header: %q", method, path, HEADER_TXID, txid)
		XCheck(t, !seen[txid], "%s %s: txid %q was reused", method, path, txid)
		seen[txid] = true

		if isErr {
			// The error's txid must match the header
			errBody := map[string]any{}
			XNoErr(t, json.Unmarshal([]byte(res.body), &errBody))
			XEqual(t, path+" error txid", errBody["txid"], txid)
		}
	}

	// Successful GETs at each level
	check("GET", "/", 200, false)                            // registry
	check("GET", "/dirs/d1", 200, false)                     // group
	check("GET", "/dirs/d1/files/f1", 200, false)            // resource
	check("GET", "/dirs/d1/files/f1/meta", 200, false)       // meta
	check("GET", "/dirs/d1/files/f1/versions/1", 200, false) // version

	// Errors at each level
	check("GET", "/?filter=epoch=99", 404, true)               // registry
	check("GET", "/dirs/nope", 404, true)                      // group
	check("GET", "/dirs/d1/files/nope", 404, true)             // resource
	check("GET", "/dirs/d1/files/nope/meta", 404, true)        // meta
	check("GET", "/dirs/d1/files/f1/metax", 404, true)         // meta
	check("GET", "/dirs/d1/files/f1/meta/x", 404, true)        // meta
	check("GET", "/dirs/d1/files/f1/versions/nope", 404, true) // version
}

// Generate a throw-away self-signed cert for localhost (written to dir) so
// that we don't need to check a private key into the repo
func writeTestCert(t *testing.T, dir string) (certFile, keyFile string,
	pool *x509.CertPool) {

	t.Helper()

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	XNoErr(t, err)

	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "localhost"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(24 * time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		DNSNames:              []string{"localhost"},
		IPAddresses:           []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("::1")},
		IsCA:                  true,
		BasicConstraintsValid: true,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey,
		key)
	XNoErr(t, err)

	keyDER, err := x509.MarshalECPrivateKey(key)
	XNoErr(t, err)

	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY",
		Bytes: keyDER})

	certFile = filepath.Join(dir, "cert.pem")
	keyFile = filepath.Join(dir, "key.pem")
	XNoErr(t, os.WriteFile(certFile, certPEM, 0600))
	XNoErr(t, os.WriteFile(keyFile, keyPEM, 0600))

	pool = x509.NewCertPool()
	XCheck(t, pool.AppendCertsFromPEM(certPEM), "Bad cert")
	return
}

func TestHTTPSShortSelf(t *testing.T) {
	reg := NewRegistry("TestHTTPSShortSelf")
	defer PassDeleteReg(t, reg)

	XHTTP(t, reg, "PUT", "/modelsource", MODEL_DIRS, 200, MODEL_DIRS+"\n")
	XHTTP(t, reg, "PATCH", "/capabilities", `{"shortself":true}`, 200,
		`^(?s)^.*"shortself": true,`)
	XHTTP(t, reg, "POST", "/", `{"dirs":{"d1":{"files":{"f1":{}}}}}`, 200, "*")

	certFile, keyFile, pool := writeTestCert(t, t.TempDir())

	// XHTTP uses the default transport, so have it trust our cert
	tr := http.DefaultTransport.(*http.Transport)
	oldTLS := tr.TLSClientConfig
	tr.TLSClientConfig = &tls.Config{RootCAs: pool}
	defer func() {
		tr.TLSClientConfig = oldTLS
		tr.CloseIdleConnections()
	}()

	const port = 8383
	XCheck(t, !IsPortInUse(port), "Port %d is already in use", port)
	base := fmt.Sprintf("https://localhost:%d", port)

	for _, rootApp := range []string{"ui", "xreg"} {
		cfg := XRServerConfig.Clone()
		cfg.Set("rootapp", rootApp)
		cfg.Set("http.port", port)
		cfg.Set("http.tlscert", certFile)
		cfg.Set("http.tlskey", keyFile)
		cfg.Set("DefaultRegistrySID", reg.SID)
		server := xrhttp.NewServer(cfg).Start()

		// Wait for the server to be ready
		for i := 0; i < 100; i++ {
			if res, err := http.Get(base + "/.xregistry"); err == nil {
				res.Body.Close()
				break
			}
			time.Sleep(20 * time.Millisecond)
		}

		// Verifies the entity's shortself is https and that it's usable
		checkEntity := func(url string) {
			t.Helper()
			obj := XHTTP(t, reg, "GET", url, "", 200, "*").ToMap()

			ss, _ := obj["shortself"].(string)
			XCheck(t, strings.HasPrefix(ss, base+"/"),
				"%s (rootapp=%s): shortself should start with %q, got %q",
				url, rootApp, base+"/", ss)
			self, _ := obj["self"].(string)
			XCheck(t, strings.HasPrefix(self, base+"/"),
				"%s (rootapp=%s): self should start with %q, got %q",
				url, rootApp, base+"/", self)

			// Follow the shortself and make sure we get the same thing
			// (re-add "$details" if that's how we got here)
			_, suffix, _ := strings.Cut(url, "$")
			if suffix != "" {
				suffix = "$" + suffix
			}
			ssObj := XHTTP(t, reg, "GET", ss+suffix, "", 200, "*").ToMap()
			XCheck(t, ssObj["shortself"] == ss && ssObj["xid"] == obj["xid"],
				"%s (rootapp=%s): shortself %q returned the wrong entity",
				url, rootApp, ss)
		}

		// The UI
		res := XHTTP(t, reg, "GET", base+"/ui/", "", 200, "*")
		XCheck(t, strings.Contains(res.body, "<html"), "/ui/ isn't HTML")
		res = XHTTP(t, reg, "GET", base+"/ui", "", 301, "*")
		XCheck(t, res.Header.Get("Location") == "/ui/", "Bad /ui redirect")

		// "/" depends on the rootapp
		if rootApp == "ui" {
			res := XHTTP(t, reg, "GET", base+"/", "", 200, "*")
			XCheck(t, strings.Contains(res.body, "<html"), "/ isn't the UI")
		} else {
			checkEntity(base + "/")
		}

		// Default registry, and a specific one
		for _, regPath := range []string{"/xreg", "/xregs/" + reg.UID} {
			checkEntity(base + regPath)
			checkEntity(base + regPath + "/dirs/d1")
			checkEntity(base + regPath + "/dirs/d1/files/f1$details")
			checkEntity(base + regPath + "/dirs/d1/files/f1/meta")
			checkEntity(base + regPath + "/dirs/d1/files/f1/versions/1$details")
		}

		tr.CloseIdleConnections()
		server.Close()
	}
}

// The client-owned attributes of f1 (and x1), with all lines but the first
// indented by "ind" spaces (the first is expected to follow a "{" or similar)
func bareFileAttrs(ind int) string {
	s := `"name": "my file",
"description": "desc",
"labels": {
  "k": "v"
},
"contenttype": "text/plain",
"myext": "héllo"`
	return strings.ReplaceAll(s, "\n", "\n"+strings.Repeat(" ", ind))
}

// Indent all but the first line of a doc so it can be embedded in another
func bareIndent(s string, ind int) string {
	return strings.ReplaceAll(strings.TrimSpace(s), "\n",
		"\n"+strings.Repeat(" ", ind))
}

func TestHTTPBare(t *testing.T) {
	reg := NewRegistry("TestHTTPBare")
	defer PassDeleteReg(t, reg)

	XHTTP(t, reg, "PUT", "/modelsource", `{
  "attributes": { "*": { "type": "any" } },
  "groups": {
    "dirs": {
      "singular": "dir",
      "attributes": { "*": { "type": "any" } },
      "resources": {
        "files": {
          "singular": "file",
          "attributes": { "*": { "type": "any" } }
        }
      }
    }
  }
}`, 200, "*")
	XHTTP(t, reg, "PUT", "/", `{
  "name": "my reg", "myext": "reg ext"
}`, 200, "*")
	XHTTP(t, reg, "PUT", "/dirs/d1", `{
  "name": "my dir", "myext": 5
}`, 201, "*")
	XHTTP(t, reg, "PUT", "/dirs/d1/files/f1$details", `{
  "name": "my file", "description": "desc", "labels": {"k": "v"},
  "contenttype": "text/plain", "myext": "héllo", "file": "hi"
}`, 201, "*")
	XHTTP(t, reg, "PUT", "/dirs/d1/files/x1/meta",
		`{"xref":"/dirs/d1/files/f1"}`, 201, "*")

	// Timestamps get masked, so we just need distinct values wherever the
	// actual ones are distinct
	const t1, t2 = "2000-01-01T01:01:01Z", "2000-01-01T01:01:02Z"

	// GET url, check ALL xRegistry-* headers ("name:value", txid is always
	// checked) and the full body.
	get := func(url string, hdrs []string, body string) {
		t.Helper()
		XCheckHTTP(t, reg, &HTTPTest{
			Name:       url,
			URL:        url,
			Method:     "GET",
			Code:       200,
			ResHeaders: append([]string{"xRegistry-txid:xxx"}, hdrs...),
			ResBody:    body,
		})
	}
	body := func(url string) string {
		t.Helper()
		return XDoHTTP(t, reg, "GET", url, "").body
	}

	regHdrs := func(self, dirs string) []string {
		return []string{
			"xRegistry-specversion:1.0-rc4",
			"xRegistry-registryid:TestHTTPBare",
			"xRegistry-self:" + self,
			"xRegistry-xid:/",
			"xRegistry-xid:/",
			"xRegistry-epoch:4",
			"xRegistry-createdat:" + t1,
			"xRegistry-modifiedat:" + t2,
			"xRegistry-dirsurl:" + dirs,
		}
	}
	dirHdrs := func(self, files string) []string {
		return []string{
			"xRegistry-dirid:d1",
			"xRegistry-self:" + self,
			"xRegistry-xid:/dirs/d1",
			"xRegistry-epoch:3",
			"xRegistry-createdat:" + t1,
			"xRegistry-modifiedat:" + t2,
			"xRegistry-filesurl:" + files,
		}
	}
	// Meta - nothing client-owned, so the body is empty
	metaHdrs := func(id, self string) []string {
		return []string{
			"xRegistry-fileid:" + id,
			"xRegistry-epoch:1",
			"xRegistry-self:" + self,
			"xRegistry-xid:/dirs/d1/files/" + id + "/meta",
			"xRegistry-createdat:" + t1,
			"xRegistry-modifiedat:" + t1,
			"xRegistry-readonly:false",
			"xRegistry-defaultversionid:1",
			"xRegistry-defaultversionsticky:false",
			"xRegistry-defaultversionurl:http://localhost:8181/dirs/d1/" +
				"files/" + id + "/versions/1$details",
		}
	}

	// Registry
	get("/?bare", regHdrs("http://localhost:8181/", "http://localhost:8181/dirs"), `{
  "name": "my reg",
  "myext": "reg ext"
}
`)

	// Group collection - no headers
	get("/dirs?bare", nil, `{
  "d1": {
    "name": "my dir",
    "myext": 5
  }
}
`)

	// Group
	get("/dirs/d1?bare", dirHdrs("http://localhost:8181/dirs/d1",
		"http://localhost:8181/dirs/d1/files"), `{
  "name": "my dir",
  "myext": 5
}
`)

	// Resource collection and Version collection - no headers
	get("/dirs/d1/files?bare", nil, `{
  "f1": {
    `+bareFileAttrs(4)+`
  },
  "x1": {
    `+bareFileAttrs(4)+`
  }
}
`)
	get("/dirs/d1/files/f1/versions?bare", nil, `{
  "1": {
    `+bareFileAttrs(4)+`
  }
}
`)

	// Resource$details
	get("/dirs/d1/files/f1$details?bare", []string{
		"xRegistry-fileid:f1",
		"xRegistry-versionid:1",
		"xRegistry-isdefault:true",
		"xRegistry-ancestorid:1",
		"xRegistry-self:http://localhost:8181/dirs/d1/files/f1$details",
		"xRegistry-xid:/dirs/d1/files/f1",
		"xRegistry-epoch:1",
		"xRegistry-createdat:" + t1,
		"xRegistry-modifiedat:" + t1,
		"xRegistry-metaurl:http://localhost:8181/dirs/d1/files/f1/meta",
		"xRegistry-versionsurl:http://localhost:8181/dirs/d1/files/f1/versions",
		"xRegistry-documenturl:http://localhost:8181/dirs/d1/files/f1",
	}, `{
  `+bareFileAttrs(2)+`
}
`)

	// Version$details
	get("/dirs/d1/files/f1/versions/1$details?bare", []string{
		"xRegistry-fileid:f1",
		"xRegistry-versionid:1",
		"xRegistry-isdefault:true",
		"xRegistry-ancestorid:1",
		"xRegistry-self:http://localhost:8181/dirs/d1/files/f1/versions/1$details",
		"xRegistry-xid:/dirs/d1/files/f1/versions/1",
		"xRegistry-epoch:1",
		"xRegistry-createdat:" + t1,
		"xRegistry-modifiedat:" + t1,
		"xRegistry-documenturl:http://localhost:8181/dirs/d1/files/f1/versions/1",
	}, `{
  `+bareFileAttrs(2)+`
}
`)

	// Meta
	get("/dirs/d1/files/f1/meta?bare",
		metaHdrs("f1", "http://localhost:8181/dirs/d1/files/f1/meta"),
		"{\n}\n")

	// Meta of an xref'd Resource - xref is pruned, but it's a header
	get("/dirs/d1/files/x1/meta?bare",
		append(metaHdrs("x1", "http://localhost:8181/dirs/d1/files/x1/meta"),
			"xRegistry-xref:/dirs/d1/files/f1"),
		"{\n}\n")

	// Resource with a doc - body is the doc, headers are the normal ones
	get("/dirs/d1/files/f1?bare", []string{
		"xRegistry-fileid:f1", "xRegistry-versionid:1",
		"xRegistry-isdefault:true", "xRegistry-ancestorid:1",
		"xRegistry-self:http://localhost:8181/dirs/d1/files/f1",
		"xRegistry-xid:/dirs/d1/files/f1", "xRegistry-epoch:1",
		"xRegistry-createdat:" + t1, "xRegistry-modifiedat:" + t1,
		"xRegistry-name:my file", "xRegistry-description:desc",
		"xRegistry-labels.k:v",
		"xRegistry-detailsurl:http://localhost:8181/dirs/d1/files/f1$details",
		"xRegistry-metaurl:http://localhost:8181/dirs/d1/files/f1/meta",
		"xRegistry-versionsurl:http://localhost:8181/dirs/d1/files/f1/versions",
		"xRegistry-versionscount:1",
		"xRegistry-documenturl:http://localhost:8181/dirs/d1/files/f1",
	}, "hi")

	// Inline - the collection appears (but no url/count), its entities are
	// pruned, and only the top-most entity has headers
	get("/dirs/d1?bare&inline=files.meta",
		dirHdrs("http://localhost:8181/dirs/d1",
			"http://localhost:8181/dirs/d1/files"), `{
  "name": "my dir",
  "myext": 5,

  "files": {
    "f1": {
      `+bareFileAttrs(6)+`,
      "meta": {
      }
    },
    "x1": {
      `+bareFileAttrs(6)+`,
      "meta": {
      }
    }
  }
}
`)

	rootHdrs := regHdrs("http://localhost:8181/", "http://localhost:8181/dirs")
	get("/?bare&inline=dirs", rootHdrs, `{
  "name": "my reg",
  "myext": "reg ext",

  "dirs": {
    "d1": {
      "name": "my dir",
      "myext": 5
    }
  }
}
`)

	// Nested collections: attributes are removed at every level
	get("/?bare&inline=dirs.files.versions", rootHdrs, fmt.Sprintf(`{
  "name": "my reg",
  "myext": "reg ext",

  "dirs": {
    "d1": {
      "name": "my dir",
      "myext": 5,

      "files": {
        "f1": {
          %s,

          "versions": {
            "1": {
              %s
            }
          }
        },
        "x1": {
          %s,

          "versions": {
            "1": {
              %s
            }
          }
        }
      }
    }
  }
}
`, bareFileAttrs(10), bareFileAttrs(14), bareFileAttrs(10),
		bareFileAttrs(14)))

	get("/?bare&inline=dirs.files.meta", rootHdrs, fmt.Sprintf(`{
  "name": "my reg",
  "myext": "reg ext",

  "dirs": {
    "d1": {
      "name": "my dir",
      "myext": 5,

      "files": {
        "f1": {
          %s,
          "meta": {
          }
        },
        "x1": {
          %s,
          "meta": {
          }
        }
      }
    }
  }
}
`, bareFileAttrs(10), bareFileAttrs(10)))

	// inline=* - everything, except model, capabilities and modelsource
	get("/?bare&inline=*", rootHdrs, fmt.Sprintf(`{
  "name": "my reg",
  "myext": "reg ext",

  "dirs": {
    "d1": {
      "name": "my dir",
      "myext": 5,

      "files": {
        "f1": {
          %s,

          "file": "hi",
          "meta": {
          },

          "versions": {
            "1": {
              %s,

              "file": "hi"
            }
          }
        },
        "x1": {
          %s,

          "file": "hi",
          "meta": {
          },

          "versions": {
            "1": {
              %s,

              "file": "hi"
            }
          }
        }
      }
    }
  }
}
`, bareFileAttrs(10), bareFileAttrs(14), bareFileAttrs(10),
		bareFileAttrs(14)))

	// model, capabilities and modelsource can be inlined, and they are
	// not changed by bare
	caps := bareIndent(body("/capabilities"), 2)
	model := bareIndent(body("/model"), 2)
	msrc := bareIndent(body("/modelsource"), 2)

	get("/?bare&inline=capabilities,modelsource", rootHdrs, `{
  "name": "my reg",
  "myext": "reg ext",

  "capabilities": `+caps+`,
  "modelsource": `+msrc+`
}
`)
	get("/?bare&inline=model", rootHdrs, `{
  "name": "my reg",
  "myext": "reg ext",

  "model": `+model+`
}
`)
	get("/?bare&inline=model,capabilities,modelsource", rootHdrs, `{
  "name": "my reg",
  "myext": "reg ext",

  "capabilities": `+caps+`,
  "model": `+model+`,
  "modelsource": `+msrc+`
}
`)

	// /export - bare is applied to everything in it (and it's smaller)
	get("/export?bare", regHdrs("#", "#/dirs"), `{
  "name": "my reg",
  "myext": "reg ext",

  "capabilities": `+caps+`,
  "modelsource": `+msrc+`,

  "dirs": {
    "d1": {
      "name": "my dir",
      "myext": 5,

      "files": {
        "f1": {
          "meta": {
          },
          "versions": {
            "1": {
              `+bareFileAttrs(14)+`,

              "file": "hi"
            }
          }
        },
        "x1": {
          "meta": {
          }
        }
      }
    }
  }
}
`)
	full := body("/export")
	bare := body("/export?bare")
	XCheck(t, strings.Contains(full, `"epoch":`), "export should have epoch")
	XCheck(t, !strings.Contains(bare, `"epoch":`), "bare has epoch: %s", bare)
	XCheck(t, len(bare) < len(full), "bare export should be smaller")

	// ?doc reduces the set of attributes - and hence headers - and turns
	// some URLs into relative ones (only when what they point to is inlined)
	get("/?doc&bare", regHdrs("#", "http://localhost:8181/dirs"), `{
  "name": "my reg",
  "myext": "reg ext"
}
`)

	get("/dirs/d1?doc&bare&inline=files", dirHdrs("#", "#/files"), `{
  "name": "my dir",
  "myext": 5,

  "files": {
    "f1": {
    },
    "x1": {
    }
  }
}
`)

	// Default Version attributes are not on the Resource (nor are headers)
	get("/dirs/d1/files/f1?doc&bare", []string{
		"xRegistry-fileid:f1",
		"xRegistry-self:#",
		"xRegistry-xid:/dirs/d1/files/f1",
		"xRegistry-metaurl:http://localhost:8181/dirs/d1/files/f1/meta",
		"xRegistry-versionsurl:http://localhost:8181/dirs/d1/files/f1/versions",
	}, "{\n}\n")

	get("/dirs/d1/files/f1?doc&bare&inline=meta,versions", []string{
		"xRegistry-fileid:f1",
		"xRegistry-self:#",
		"xRegistry-xid:/dirs/d1/files/f1",
		"xRegistry-metaurl:#/meta",
		"xRegistry-versionsurl:#/versions",
	}, `{
  "meta": {
  },
  "versions": {
    "1": {
      `+bareFileAttrs(6)+`
    }
  }
}
`)

	// No documenturl, but versionid etc. are there
	get("/dirs/d1/files/f1/versions/1?doc&bare", []string{
		"xRegistry-fileid:f1", "xRegistry-versionid:1",
		"xRegistry-isdefault:true", "xRegistry-ancestorid:1",
		"xRegistry-self:#", "xRegistry-xid:/dirs/d1/files/f1/versions/1",
		"xRegistry-epoch:1", "xRegistry-createdat:" + t1,
		"xRegistry-modifiedat:" + t1,
	}, `{
  `+bareFileAttrs(2)+`
}
`)

	// defaultversionurl is absolute since the Version isn't in the response
	get("/dirs/d1/files/f1/meta?doc&bare", metaHdrs("f1", "#"), "{\n}\n")

	XHTTP(t, reg, "DELETE", "/dirs", "", 204, "")

	LoadFullRegistry(t, reg)

	XHTTP(t, reg, "GET", "/?inline=*", "", 200, `{
  "specversion": "1.0-rc4",
  "registryid": "TestHTTPBare",
  "self": "http://localhost:8181/",
  "shortself": "http://localhost:8181/",
  "xid": "/",
  "epoch": 6,
  "name": "regname",
  "description": "regdesc",
  "documentation": "urn://regdocs",
  "icon": "urn://regicon",
  "labels": {
    "reglabel": "foo"
  },
  "createdat": "2026-12-07T18:49:48.392416711Z",
  "modifiedat": "2026-12-07T18:49:48.431853738Z",
  "intext": 2,
  "regext": "hello",
  "roext": true,

  "dirs": {
    "d1": {
      "dirid": "d1",
      "self": "http://localhost:8181/dirs/d1",
      "shortself": "http://localhost:8181/dirs/d1",
      "xid": "/dirs/d1",
      "epoch": 1,
      "name": "myName",
      "description": "ddesc",
      "documentation": "urn://ddocs",
      "icon": "urn://dicon",
      "labels": {
        "dirlabel": "dfoo"
      },
      "createdat": "2026-12-07T18:49:48.431853738Z",
      "modifiedat": "2026-12-07T18:49:48.431853738Z",
      "deprecated": {},
      "constraints": {
        "files.name": {
          "equals": "name"
        }
      },
      "dirext": "dirhello",

      "files": {
        "f1": {
          "fileid": "f1",
          "versionid": "1",
          "self": "http://localhost:8181/dirs/d1/files/f1$details",
          "shortself": "http://localhost:8181/r/80dd878f937b42d9",
          "xid": "/dirs/d1/files/f1",
          "epoch": 1,
          "name": "myName",
          "isdefault": true,
          "description": "fdesc",
          "documentation": "urn://fdocs",
          "icon": "urn://ficon",
          "labels": {
            "filelabel": "ffoo"
          },
          "createdat": "2026-12-07T18:49:48.431853738Z",
          "modifiedat": "2026-12-07T18:49:48.431853738Z",
          "ancestorid": "1",
          "contenttype": "application/json",
          "format": "unknown",
          "formatvalidated": false,
          "formatvalidatedreason": "Unknown format",
          "compatibilityvalidated": false,
          "compatibilityvalidatedreason": "Unknown format",
          "fileext": "filehello",

          "file": "Hello world\n",
          "documenturl": "http://localhost:8181/dirs/d1/files/f1",

          "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",
          "meta": {
            "fileid": "f1",
            "self": "http://localhost:8181/dirs/d1/files/f1/meta",
            "shortself": "http://localhost:8181/r/ed5fca0fdf864fcf",
            "xid": "/dirs/d1/files/f1/meta",
            "epoch": 1,
            "labels": {
              "metalabel": "mfoo"
            },
            "createdat": "2026-12-07T18:49:48.431853738Z",
            "modifiedat": "2026-12-07T18:49:48.431853738Z",
            "readonly": false,
            "compatibility": "backward",
            "deprecated": {},
            "metaext": "metahello",

            "defaultversionid": "1",
            "defaultversionurl": "http://localhost:8181/dirs/d1/files/f1/versions/1$details",
            "defaultversionsticky": false
          },

          "versions": {
            "1": {
              "fileid": "f1",
              "versionid": "1",
              "self": "http://localhost:8181/dirs/d1/files/f1/versions/1$details",
              "shortself": "http://localhost:8181/r/b70d1e56049b4cf4",
              "xid": "/dirs/d1/files/f1/versions/1",
              "epoch": 1,
              "name": "myName",
              "isdefault": true,
              "description": "fdesc",
              "documentation": "urn://fdocs",
              "icon": "urn://ficon",
              "labels": {
                "filelabel": "ffoo"
              },
              "createdat": "2026-12-07T18:49:48.431853738Z",
              "modifiedat": "2026-12-07T18:49:48.431853738Z",
              "ancestorid": "1",
              "contenttype": "application/json",
              "format": "unknown",
              "formatvalidated": false,
              "formatvalidatedreason": "Unknown format",
              "compatibilityvalidated": false,
              "compatibilityvalidatedreason": "Unknown format",
              "fileext": "filehello",

              "file": "Hello world\n",
              "documenturl": "http://localhost:8181/dirs/d1/files/f1/versions/1"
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

	XCheckHTTP(t, reg, &HTTPTest{
		URL:    "/?bare&inline=*",
		Method: "GET",
		Code:   200,
		ResHeaders: []string{
			"access-control-allow-headers: Content-Type",
			"access-control-allow-methods: GET, OPTIONS, PATCH, POST, PUT",
			"access-control-allow-origin: *",
			"access-control-expose-headers: *, Link",
			"content-length: 1495",
			"content-type: application/json",
			"link: <http://localhost:8181>;rel=xregistry-root",
			"xRegistry-specversion: 1.0-rc4",
			"xRegistry-registryid: TestHTTPBare",
			"xRegistry-xid: /",
			"xRegistry-self: http://localhost:8181/",
			"xRegistry-shortself: http://localhost:8181/",
			"xRegistry-epoch: 6",
			"xRegistry-createdat: 2026-12-08T12:50:24.899430104Z",
			"xRegistry-modifiedat: 2026-12-08T12:50:24.938607631Z",
			"xRegistry-dirsurl: http://localhost:8181/dirs",
			"xRegistry-txid: xxx",
		},
		ResBody: `{
  "name": "regname",
  "description": "regdesc",
  "documentation": "urn://regdocs",
  "icon": "urn://regicon",
  "labels": {
    "reglabel": "foo"
  },
  "intext": 2,
  "regext": "hello",
  "roext": true,

  "dirs": {
    "d1": {
      "name": "myName",
      "description": "ddesc",
      "documentation": "urn://ddocs",
      "icon": "urn://dicon",
      "labels": {
        "dirlabel": "dfoo"
      },
      "dirext": "dirhello",

      "files": {
        "f1": {
          "name": "myName",
          "description": "fdesc",
          "documentation": "urn://fdocs",
          "icon": "urn://ficon",
          "labels": {
            "filelabel": "ffoo"
          },
          "contenttype": "application/json",
          "format": "unknown",
          "fileext": "filehello",

          "file": "Hello world\n",
          "meta": {
            "labels": {
              "metalabel": "mfoo"
            },
            "compatibility": "backward",
            "metaext": "metahello"
          },

          "versions": {
            "1": {
              "name": "myName",
              "description": "fdesc",
              "documentation": "urn://fdocs",
              "icon": "urn://ficon",
              "labels": {
                "filelabel": "ffoo"
              },
              "contenttype": "application/json",
              "format": "unknown",
              "fileext": "filehello",

              "file": "Hello world\n"
            }
          }
        }
      }
    }
  }
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		URL:    "/?bare",
		Method: "GET",
		Code:   200,
		ResHeaders: []string{
			"access-control-allow-headers: Content-Type",
			"access-control-allow-methods: GET, OPTIONS, PATCH, POST, PUT",
			"access-control-allow-origin: *",
			"access-control-expose-headers: *, Link",
			"content-type: application/json",
			"link: <http://localhost:8181>;rel=xregistry-root",
			"xRegistry-specversion: 1.0-rc4",
			"xRegistry-registryid: TestHTTPBare",
			"xRegistry-self: http://localhost:8181/",
			"xRegistry-shortself: http://localhost:8181/",
			"xRegistry-xid: /",
			"xRegistry-epoch: 6",
			"xRegistry-createdat: 2026-12-07T20:05:29.431853754Z",
			"xRegistry-modifiedat: 2026-12-07T20:05:29.46847791Z",
			"xRegistry-dirsurl: http://localhost:8181/dirs",
			"xRegistry-txid: xxx",
		},
		ResBody: `{
  "name": "regname",
  "description": "regdesc",
  "documentation": "urn://regdocs",
  "icon": "urn://regicon",
  "labels": {
    "reglabel": "foo"
  },
  "intext": 2,
  "regext": "hello",
  "roext": true
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		URL:    "/dirs/?bare",
		Method: "GET",
		Code:   200,
		ResHeaders: []string{
			"access-control-allow-headers: Content-Type",
			"access-control-allow-methods: DELETE, GET, OPTIONS, PATCH, POST",
			"access-control-allow-origin: *",
			"access-control-expose-headers: *, Link",
			"content-type: application/json",
			"link: <http://localhost:8181>;rel=xregistry-root",
			"xRegistry-txid: xxx",
		},
		ResBody: `{
  "d1": {
    "name": "myName",
    "description": "ddesc",
    "documentation": "urn://ddocs",
    "icon": "urn://dicon",
    "labels": {
      "dirlabel": "dfoo"
    },
    "dirext": "dirhello"
  }
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		URL:    "/dirs/d1?bare",
		Method: "GET",
		Code:   200,
		ResHeaders: []string{
			"access-control-allow-headers: Content-Type",
			"access-control-allow-methods: DELETE, GET, OPTIONS, PATCH, POST, PUT",
			"access-control-allow-origin: *",
			"access-control-expose-headers: *, Link",
			"content-type: application/json",
			"link: <http://localhost:8181>;rel=xregistry-root",
			"xRegistry-dirid: d1",
			"xRegistry-self: http://localhost:8181/dirs/d1",
			"xRegistry-shortself: http://localhost:8181/dirs/d1",
			"xRegistry-xid: /dirs/d1",
			"xRegistry-epoch: 1",
			"xRegistry-createdat: 2026-12-07T20:24:23.309420365Z",
			"xRegistry-modifiedat: 2026-12-07T20:24:23.309420365Z",
			"xRegistry-filesurl: http://localhost:8181/dirs/d1/files",
			"xRegistry-txid: xxx",
		},
		ResBody: `{
  "name": "myName",
  "description": "ddesc",
  "documentation": "urn://ddocs",
  "icon": "urn://dicon",
  "labels": {
    "dirlabel": "dfoo"
  },
  "dirext": "dirhello"
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		URL:    "/dirs/d1/files/f1?bare",
		Method: "GET",
		Code:   200,
		ResHeaders: []string{
			"access-control-allow-headers: Content-Type",
			"access-control-allow-methods: DELETE, GET, OPTIONS, PATCH, POST, PUT",
			"access-control-allow-origin: *",
			"access-control-expose-headers: *, Link",
			"content-type: application/json",
			"link: <http://localhost:8181>;rel=xregistry-root",
			"xRegistry-fileid: f1",
			"xRegistry-versionid: 1",
			"xRegistry-self: http://localhost:8181/dirs/d1/files/f1",
			"xRegistry-shortself: http://localhost:8181/dirs/d1/files/f1",
			"xRegistry-xid: /dirs/d1/files/f1",
			"xRegistry-epoch: 1",
			"xRegistry-name: myName",
			"xRegistry-isdefault: true",
			"xRegistry-description: fdesc",
			"xRegistry-documentation: urn://fdocs",
			"xRegistry-icon: urn://ficon",
			"xRegistry-createdat: 2026-12-07T20:27:01.970428773Z",
			"xRegistry-modifiedat: 2026-12-07T20:27:01.970428773Z",
			"xRegistry-fileext: filehello",
			"xRegistry-ancestorid: 1",
			"xRegistry-format: unknown",
			"xRegistry-formatvalidated: false",
			"xRegistry-formatvalidatedreason: Unknown format",
			"xRegistry-compatibilityvalidated: false",
			"xRegistry-compatibilityvalidatedreason: Unknown format",
			"xRegistry-detailsurl: http://localhost:8181/dirs/d1/files/f1$details",
			"xRegistry-documenturl: http://localhost:8181/dirs/d1/files/f1",
			"xRegistry-labels.filelabel: ffoo",
			"xRegistry-metaurl: http://localhost:8181/dirs/d1/files/f1/meta",
			"xRegistry-versionscount: 1",
			"xRegistry-versionsurl: http://localhost:8181/dirs/d1/files/f1/versions",
			"xRegistry-txid: xxx",
		},
		ResBody: "Hello world\n",
	})

	XCheckHTTP(t, reg, &HTTPTest{
		URL:    "/dirs/d1/files/f1$details?bare",
		Method: "GET",
		Code:   200,
		ResHeaders: []string{
			"access-control-allow-headers: Content-Type",
			"access-control-allow-methods: DELETE, GET, OPTIONS, PATCH, POST, PUT",
			"access-control-allow-origin: *",
			"access-control-expose-headers: *, Link",
			"content-type: application/json",
			"link: <http://localhost:8181>;rel=xregistry-root",
			"xRegistry-fileid: f1",
			"xRegistry-versionid: 1",
			"xRegistry-self: http://localhost:8181/dirs/d1/files/f1$details",
			"xRegistry-shortself: http://localhost:8181/dirs/d1/files/f1",
			"xRegistry-xid: /dirs/d1/files/f1",
			"xRegistry-epoch: 1",
			"xRegistry-isdefault: true",
			"xRegistry-createdat: 2026-12-07T20:27:01.970428773Z",
			"xRegistry-modifiedat: 2026-12-07T20:27:01.970428773Z",
			"xRegistry-ancestorid: 1",
			"xRegistry-formatvalidated: false",
			"xRegistry-formatvalidatedreason: Unknown format",
			"xRegistry-compatibilityvalidated: false",
			"xRegistry-compatibilityvalidatedreason: Unknown format",
			"xRegistry-documenturl: http://localhost:8181/dirs/d1/files/f1",
			"xRegistry-metaurl: http://localhost:8181/dirs/d1/files/f1/meta",
			"xRegistry-versionsurl: http://localhost:8181/dirs/d1/files/f1/versions",
			"xRegistry-txid: xxx",
		},
		ResBody: `{
  "name": "myName",
  "description": "fdesc",
  "documentation": "urn://fdocs",
  "icon": "urn://ficon",
  "labels": {
    "filelabel": "ffoo"
  },
  "contenttype": "application/json",
  "format": "unknown",
  "fileext": "filehello"
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		URL:    "/dirs/d1/files/f1/meta?bare",
		Method: "GET",
		Code:   200,
		ResHeaders: []string{
			"access-control-allow-headers: Content-Type",
			"access-control-allow-methods: GET, OPTIONS, PATCH, PUT",
			"access-control-allow-origin: *",
			"access-control-expose-headers: *, Link",
			"content-type: application/json",
			"link: <http://localhost:8181>;rel=xregistry-root",
			"xRegistry-fileid: f1",
			"xRegistry-self: http://localhost:8181/dirs/d1/files/f1/meta",
			"xRegistry-shortself: http://localhost:8181/r/b12937bec3094303",
			"xRegistry-xid: /dirs/d1/files/f1/meta",
			"xRegistry-epoch: 1",
			"xRegistry-createdat: 2026-12-07T20:27:01.970428773Z",
			"xRegistry-modifiedat: 2026-12-07T20:27:01.970428773Z",
			"xRegistry-defaultversionid: 1",
			"xRegistry-defaultversionsticky: false",
			"xRegistry-defaultversionurl: http://localhost:8181/dirs/d1/files/f1/versions/1$details",
			"xRegistry-readonly: false",
			"xRegistry-txid: xxx",
		},
		ResBody: `{
  "labels": {
    "metalabel": "mfoo"
  },
  "compatibility": "backward",
  "metaext": "metahello"
}
`,
	})

	XCheckHTTP(t, reg, &HTTPTest{
		URL:    "/dirs/d1/files/f1/versions/1?bare",
		Method: "GET",
		Code:   200,
		ResHeaders: []string{
			"access-control-allow-headers: Content-Type",
			"access-control-allow-methods: DELETE, GET, OPTIONS, PATCH, PUT",
			"access-control-allow-origin: *",
			"access-control-expose-headers: *, Link",
			"content-type: application/json",
			"link: <http://localhost:8181>;rel=xregistry-root",
			"xRegistry-fileid: f1",
			"xRegistry-versionid: 1",
			"xRegistry-self: http://localhost:8181/dirs/d1/files/f1/versions/1",
			"xRegistry-shortself: http://localhost:8181/dirs/d1/files/f1",
			"xRegistry-xid: /dirs/d1/files/f1/versions/1",
			"xRegistry-epoch: 1",
			"xRegistry-name: myName",
			"xRegistry-isdefault: true",
			"xRegistry-description: fdesc",
			"xRegistry-documentation: urn://fdocs",
			"xRegistry-icon: urn://ficon",
			"xRegistry-createdat: 2026-12-07T20:27:01.970428773Z",
			"xRegistry-modifiedat: 2026-12-07T20:27:01.970428773Z",
			"xRegistry-fileext: filehello",
			"xRegistry-ancestorid: 1",
			"xRegistry-format: unknown",
			"xRegistry-formatvalidated: false",
			"xRegistry-formatvalidatedreason: Unknown format",
			"xRegistry-compatibilityvalidated: false",
			"xRegistry-compatibilityvalidatedreason: Unknown format",
			"xRegistry-detailsurl: http://localhost:8181/dirs/d1/files/f1/versions/1$details",
			"xRegistry-documenturl: http://localhost:8181/dirs/d1/files/f1/versions/1",
			"xRegistry-labels.filelabel: ffoo",
			"xRegistry-txid: xxx",
		},
		ResBody: "Hello world\n",
	})

	XCheckHTTP(t, reg, &HTTPTest{
		URL:    "/dirs/d1/files/f1/versions/1$details?bare",
		Method: "GET",
		Code:   200,
		ResHeaders: []string{
			"access-control-allow-headers: Content-Type",
			"access-control-allow-methods: DELETE, GET, OPTIONS, PATCH, PUT",
			"access-control-allow-origin: *",
			"access-control-expose-headers: *, Link",
			"content-type: application/json",
			"link: <http://localhost:8181>;rel=xregistry-root",
			"xRegistry-fileid: f1",
			"xRegistry-versionid: 1",
			"xRegistry-self: http://localhost:8181/dirs/d1/files/f1/versions/1$details",
			"xRegistry-shortself: http://localhost:8181/r/2e67900f9ee74051",
			"xRegistry-xid: /dirs/d1/files/f1/versions/1",
			"xRegistry-epoch: 1",
			"xRegistry-isdefault: true",
			"xRegistry-createdat: 2026-12-07T20:27:01.970428773Z",
			"xRegistry-modifiedat: 2026-12-07T20:27:01.970428773Z",
			"xRegistry-ancestorid: 1",
			"xRegistry-formatvalidated: false",
			"xRegistry-formatvalidatedreason: Unknown format",
			"xRegistry-compatibilityvalidated: false",
			"xRegistry-compatibilityvalidatedreason: Unknown format",
			"xRegistry-documenturl: http://localhost:8181/dirs/d1/files/f1/versions/1",
			"xRegistry-txid: xxx",
		},
		ResBody: `{
  "name": "myName",
  "description": "fdesc",
  "documentation": "urn://fdocs",
  "icon": "urn://ficon",
  "labels": {
    "filelabel": "ffoo"
  },
  "contenttype": "application/json",
  "format": "unknown",
  "fileext": "filehello"
}
`,
	})
}

func boolFlagErr(t *testing.T, reg *registry.Registry, flag, url, val string) {
	t.Helper()
	msg := fmt.Sprintf("Invalid value for the \\\"%s\\\" flag (\\\"%s\\\"), "+
		"must be one of: true, false, 1, 0 or empty", flag, val)
	XCheckHTTP(t, reg, &HTTPTest{
		Name:       url,
		URL:        url,
		Method:     "GET",
		Code:       400,
		ResHeaders: []string{"*"},
		BodyMasks:  []string{"source"},
		ResBody: `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#bad_request",
  "title": "` + msg + `.",
  "subject": "` + url + `",
  "args": {
    "error_detail": "` + msg + `"
  },
  "txid": "xxx",
  "source": "xxx"
}
`,
	})
}

func TestHTTPBooleanFlags(t *testing.T) {
	reg := NewRegistry("TestHTTPBooleanFlags")
	defer PassDeleteReg(t, reg)

	XHTTP(t, reg, "PUT", "/modelsource", MODEL_DIRS, 200, "*")
	XHTTP(t, reg, "PUT", "/dirs/d1", `{}`, 201, "*")

	// On: bare, "=", true, 1 (any case), last one wins
	for _, q := range []string{"?bare", "?bare=", "?bare=true", "?bare=1",
		"?bare=TRUE", "?bare=false&bare=1", "?bare&bare"} {
		XHTTP(t, reg, "GET", "/dirs/d1"+q, "", 200, "{\n}\n")
	}

	// Off: same as not specified
	full := `{
  "dirid": "d1",
  "self": "http://localhost:8181/dirs/d1",
  "xid": "/dirs/d1",
  "epoch": 1,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:01Z",

  "filesurl": "http://localhost:8181/dirs/d1/files",
  "filescount": 0
}
`
	for _, q := range []string{"", "?bare=false", "?bare=0", "?bare=False",
		"?bare=1&bare=0"} {
		XHTTP(t, reg, "GET", "/dirs/d1"+q, "", 200, full)
	}

	// Errors - all boolean flags
	for _, f := range []string{"bare", "binary", "collections", "doc"} {
		for _, v := range []string{"yes", "2", "no", "x"} {
			boolFlagErr(t, reg, f, "/dirs/d1?"+f+"="+v, v)
		}
		boolFlagErr(t, reg, f, "/dirs/d1?"+f+"=true&"+f+"=x", "x")
	}

	// Non-boolean flags still accept values
	XHTTP(t, reg, "GET", "/dirs?inline=files&sort=dirid", "", 200, `{
  "d1": {
    "dirid": "d1",
    "self": "http://localhost:8181/dirs/d1",
    "xid": "/dirs/d1",
    "epoch": 1,
    "createdat": "YYYY-MM-DDTHH:MM:01Z",
    "modifiedat": "YYYY-MM-DDTHH:MM:01Z",

    "files": {},
    "filesurl": "http://localhost:8181/dirs/d1/files",
    "filescount": 0
  }
}
`)
}
