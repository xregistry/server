package tests

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	. "github.com/xregistry/server/common"
)

func TestSetAttributeNames(t *testing.T) {
	reg := NewRegistry("TestSetAttributeName")
	defer PassDeleteReg(t, reg)

	type test struct {
		name string
		msg  string
	}

	sixty := "a23456789012345678901234567890123456789012345678901234567890"

	tests := []test{
		{sixty + "12", ""},
		{sixty + "123", ""},
		{"_123", ""},
		{"_12_3", ""},
		{"_123_", ""},
		{"_123_", `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: attribute \"_123_\" already exists.",
  "subject": "/",
  "args": {
    "error_detail": "attribute \"_123_\" already exists"
  },
  "source": "e4e59b8a76c4:registry:shared_model:524"
}`},
		{"_", ""},
		{"__", ""},
		{"", `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#invalid_attribute",
  "title": "The attribute \"\" for \"/\" is not valid: \"\" must match: ^[a-z_][a-z_0-9]{0,62}$.",
  "subject": "/",
  "args": {
    "error_detail": "\"\" must match: ^[a-z_][a-z_0-9]{0,62}$",
    "name": ""
  },
  "source": "e4e59b8a76c4:registry:shared_model:53,registry:shared_model:531"
}`},
		{sixty + "1234", `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#invalid_attribute",
  "title": "The attribute \"a234567890123456789012345678901234567890123456789012345678901234\" for \"/\" is not valid: \"a234567890123456789012345678901234567890123456789012345678901234\" must match: ^[a-z_][a-z_0-9]{0,62}$.",
  "subject": "/",
  "args": {
    "error_detail": "\"a234567890123456789012345678901234567890123456789012345678901234\" must match: ^[a-z_][a-z_0-9]{0,62}$",
    "name": "a234567890123456789012345678901234567890123456789012345678901234"
  },
  "source": "e4e59b8a76c4:registry:shared_model:53,registry:shared_model:531"
}`},
		{"1234", `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#invalid_attribute",
  "title": "The attribute \"1234\" for \"/\" is not valid: \"1234\" must match: ^[a-z_][a-z_0-9]{0,62}$.",
  "subject": "/",
  "args": {
    "error_detail": "\"1234\" must match: ^[a-z_][a-z_0-9]{0,62}$",
    "name": "1234"
  },
  "source": "e4e59b8a76c4:registry:shared_model:53,registry:shared_model:531"
}`},
		{"A", `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#invalid_attribute",
  "title": "The attribute \"A\" for \"/\" is not valid: \"A\" must match: ^[a-z_][a-z_0-9]{0,62}$.",
  "subject": "/",
  "args": {
    "error_detail": "\"A\" must match: ^[a-z_][a-z_0-9]{0,62}$",
    "name": "A"
  },
  "source": "e4e59b8a76c4:registry:shared_model:53,registry:shared_model:531"
}`},
		{"aA", `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#invalid_attribute",
  "title": "The attribute \"aA\" for \"/\" is not valid: \"aA\" must match: ^[a-z_][a-z_0-9]{0,62}$.",
  "subject": "/",
  "args": {
    "error_detail": "\"aA\" must match: ^[a-z_][a-z_0-9]{0,62}$",
    "name": "aA"
  },
  "source": "e4e59b8a76c4:registry:shared_model:53,registry:shared_model:531"
}`},
		{"_A", `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#invalid_attribute",
  "title": "The attribute \"_A\" for \"/\" is not valid: \"_A\" must match: ^[a-z_][a-z_0-9]{0,62}$.",
  "subject": "/",
  "args": {
    "error_detail": "\"_A\" must match: ^[a-z_][a-z_0-9]{0,62}$",
    "name": "_A"
  },
  "source": "e4e59b8a76c4:registry:shared_model:53,registry:shared_model:531"
}`},
		{"_ _", `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#invalid_attribute",
  "title": "The attribute \"_ _\" for \"/\" is not valid: \"_ _\" must match: ^[a-z_][a-z_0-9]{0,62}$.",
  "subject": "/",
  "args": {
    "error_detail": "\"_ _\" must match: ^[a-z_][a-z_0-9]{0,62}$",
    "name": "_ _"
  },
  "source": "e4e59b8a76c4:registry:shared_model:53,registry:shared_model:531"
}`},
		{"#abc", `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#invalid_attribute",
  "title": "The attribute \"#abc\" for \"/\" is not valid: \"#abc\" must match: ^[a-z_][a-z_0-9]{0,62}$.",
  "subject": "/",
  "args": {
    "error_detail": "\"#abc\" must match: ^[a-z_][a-z_0-9]{0,62}$",
    "name": "#abc"
  },
  "source": "e4e59b8a76c4:registry:shared_model:53,registry:shared_model:531"
}`},
	}

	for _, test := range tests {
		t.Logf("test: %q", test.name)
		_, xErr := reg.Model.AddAttr(test.name, STRING)

		if test.msg == "" && xErr != nil {
			t.Fatalf("Name: %q failed: %s", test.name, xErr)
		}
		if test.msg != "" && (xErr == nil || xErr.ToJSON() != test.msg) {
			XCheckErr(t, xErr, test.msg)
		}

	}
	XNoErr(t, reg.SaveModel(true))
}

func TestSetResource(t *testing.T) {
	reg := NewRegistry("TestSetResource")
	defer PassDeleteReg(t, reg)

	model := `{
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
}`
	XHTTP(t, reg, "PUT", "/modelsource", model, 200, model+"\n")

	XHTTP(t, reg, "PUT", "/dirs/d1/files/f1/versions/v1$details", `{}`,
		201, `{
  "fileid": "f1",
  "versionid": "v1",
  "self": "http://localhost:8181/dirs/d1/files/f1/versions/v1$details",
  "xid": "/dirs/d1/files/f1/versions/v1",
  "epoch": 1,
  "isdefault": true,
  "createdat": "2024-01-01T12:00:00.00Z",
  "modifiedat": "2024-01-01T12:00:00.00Z",
  "ancestorid": "v1",

  "documenturl": "http://localhost:8181/dirs/d1/files/f1/versions/v1"
}
`)

	// Set a prop on the version, to make sure it appears on the resource/def
	XHTTP(t, reg, "PUT", "/dirs/d1/files/f1/versions/v1$details",
		`{"name": "myName"}`, 200, `{
  "fileid": "f1",
  "versionid": "v1",
  "self": "http://localhost:8181/dirs/d1/files/f1/versions/v1$details",
  "xid": "/dirs/d1/files/f1/versions/v1",
  "epoch": 2,
  "name": "myName",
  "isdefault": true,
  "createdat": "2024-01-01T12:00:00.00Z",
  "modifiedat": "2024-01-01T12:00:00.01Z",
  "ancestorid": "v1",

  "documenturl": "http://localhost:8181/dirs/d1/files/f1/versions/v1"
}
`)

	// Make sure it appears on the resource too
	XHTTP(t, reg, "GET", "/dirs/d1/files/f1$details", ``, 200, `{
  "fileid": "f1",
  "versionid": "v1",
  "self": "http://localhost:8181/dirs/d1/files/f1$details",
  "xid": "/dirs/d1/files/f1",
  "epoch": 2,
  "name": "myName",
  "isdefault": true,
  "createdat": "2024-01-01T12:00:00.00Z",
  "modifiedat": "2024-01-01T12:00:00.01Z",
  "ancestorid": "v1",

  "documenturl": "http://localhost:8181/dirs/d1/files/f1",

  "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
  "versionscount": 1
}
`)

	// Verify that nil and "" are treated differently
	XHTTP(t, reg, "PUT", "/dirs/d1/files/f1/versions/v1$details", `{
  "name": null
}`, 200, `{
  "fileid": "f1",
  "versionid": "v1",
  "self": "http://localhost:8181/dirs/d1/files/f1/versions/v1$details",
  "xid": "/dirs/d1/files/f1/versions/v1",
  "epoch": 3,
  "isdefault": true,
  "createdat": "2024-01-01T12:00:00.00Z",
  "modifiedat": "2024-01-01T12:00:00.01Z",
  "ancestorid": "v1",

  "documenturl": "http://localhost:8181/dirs/d1/files/f1/versions/v1"
}
`)

	XHTTP(t, reg, "PUT", "/dirs/d1/files/f1/versions/v1$details", `{
  "name": ""
}`, 200, `{
  "fileid": "f1",
  "versionid": "v1",
  "self": "http://localhost:8181/dirs/d1/files/f1/versions/v1$details",
  "xid": "/dirs/d1/files/f1/versions/v1",
  "epoch": 4,
  "name": "",
  "isdefault": true,
  "createdat": "2024-01-01T12:00:00.00Z",
  "modifiedat": "2024-01-01T12:00:00.01Z",
  "ancestorid": "v1",

  "documenturl": "http://localhost:8181/dirs/d1/files/f1/versions/v1"
}
`)
}

func TestSetVersion(t *testing.T) {
	reg := NewRegistry("TestSetVersion")
	defer PassDeleteReg(t, reg)

	XHTTP(t, reg, "PUT", "/modelsource", `{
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
}`, 200, `*`)

	XHTTP(t, reg, "PUT", "/dirs/d1/files/f1$details", `{
  "versionid": "v1"
}`, 201, `*`)

	// Make sure setting it directly on the version is seen by
	// resource.default and resource itself
	XHTTP(t, reg, "PUT", "/dirs/d1/files/f1/versions/v1$details", `{
  "name": "myName"
}`, 200, `*`)

	XHTTP(t, reg, "GET", "/dirs/d1/files/f1$details", ``, 200, `{
  "fileid": "f1",
  "versionid": "v1",
  "self": "http://localhost:8181/dirs/d1/files/f1",
  "xid": "/dirs/d1/files/f1",
  "epoch": 2,
  "name": "myName",
  "isdefault": true,
  "createdat": "2026-07-31T13:40:27.46166805Z",
  "modifiedat": "2026-07-31T13:40:28.46166805Z",
  "ancestorid": "v1",

  "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
  "versionscount": 1
}
`)

	// Make sure we can also still see it from the version itself
	XHTTP(t, reg, "GET", "/dirs/d1/files/f1/versions/v1", ``, 200, `{
  "fileid": "f1",
  "versionid": "v1",
  "self": "http://localhost:8181/dirs/d1/files/f1/versions/v1",
  "xid": "/dirs/d1/files/f1/versions/v1",
  "epoch": 2,
  "name": "myName",
  "isdefault": true,
  "createdat": "2026-07-31T13:40:27.46166805Z",
  "modifiedat": "2026-07-31T13:40:28.46166805Z",
  "ancestorid": "v1"
}
`)
}

func TestSetDots(t *testing.T) {
	reg := NewRegistry("TestSetDots")
	defer PassDeleteReg(t, reg)

	gm, _ := reg.Model.AddGroupModel("dirs", "dir")
	gm.AddResourceModel("files", "file", 0, true, true)
	reg.SaveModel(true)

	// check some dots in the prop names - and some labels stuff too
	dir, _ := reg.AddGroup("dirs", "d1")
	labels := NewPP().P("labels")

	XNoErr(t, reg.SaveAllAndCommit())
	dir.Refresh(FOR_WRITE)

	xErr := dir.SetSave(labels.UI(), "xxx")
	XCheck(t, xErr != nil, "labels=xxx should fail")

	// Nesting under labels should fail
	xErr = dir.SetSave(labels.P("xxx").P("yyy").UI(), "xy")
	XCheckErr(t, xErr, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#invalid_attribute",
  "title": "The attribute \"labels.xxx\" for \"/dirs/d1\" is not valid: must be a string.",
  "subject": "/dirs/d1",
  "args": {
    "error_detail": "must be a string",
    "name": "labels.xxx"
  },
  "source": "e4e59b8a76c4:registry:entity:2522"
}`)

	// dots are ok as tag names
	xErr = dir.SetSave(labels.P("abc.def").UI(), "ABC")
	XNoErr(t, xErr)
	XEqual(t, "", dir.Get(labels.P("abc.def").UI()), "ABC")

	XCheckGet(t, reg, "/dirs/d1", `{
  "dirid": "d1",
  "self": "http://localhost:8181/dirs/d1",
  "xid": "/dirs/d1",
  "epoch": 2,
  "labels": {
    "abc.def": "ABC"
  },
  "createdat": "2024-01-01T12:00:01Z",
  "modifiedat": "2024-01-01T12:00:02Z",

  "filesurl": "http://localhost:8181/dirs/d1/files",
  "filescount": 0
}
`)

	dir.Refresh(FOR_WRITE)

	xErr = dir.SetSave("labels", nil)
	XJSONCheck(t, xErr, nil)
	XCheckGet(t, reg, "/dirs/d1", `{
  "dirid": "d1",
  "self": "http://localhost:8181/dirs/d1",
  "xid": "/dirs/d1",
  "epoch": 3,
  "createdat": "2024-01-01T12:00:01Z",
  "modifiedat": "2024-01-01T12:00:02Z",

  "filesurl": "http://localhost:8181/dirs/d1/files",
  "filescount": 0
}
`)

	xErr = dir.SetSave(NewPP().P("labels").P("xxx/yyy").UI(), nil)
	XCheckErr(t, xErr, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#bad_request",
  "title": "Bad attribute path in \"/dirs/d1\": Unexpected \"/\" in \"labels.xxx/yyy\" at pos 11.",
  "subject": "/dirs/d1",
  "args": {
    "error_detail": "Bad attribute path in \"/dirs/d1\": Unexpected \"/\" in \"labels.xxx/yyy\" at pos 11"
  },
  "source": "e4e59b8a76c4:registry:entity:389"
}`)

	xErr = dir.SetSave(NewPP().P("labels").P("").P("abc").UI(), nil)
	XCheckErr(t, xErr, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#bad_request",
  "title": "Bad attribute path in \"/dirs/d1\": Unexpected \".\" in \"labels..abc\" at pos 8.",
  "subject": "/dirs/d1",
  "args": {
    "error_detail": "Bad attribute path in \"/dirs/d1\": Unexpected \".\" in \"labels..abc\" at pos 8"
  },
  "source": "e4e59b8a76c4:registry:entity:389"
}`)

	xErr = dir.SetSave(NewPP().P("labels").P("xxx.yyy").UI(), "xxx")
	XJSONCheck(t, xErr, nil)

	// these used to fail but not any more since we just ignore missing
	// attributes when trying to delete them (setting to nil).
	// This situation will really only happen for these internal APIs.
	// Via HTTP I think we would flag it.
	// For now just skip them - delete later on once we're sure this
	// is what we want
	/*
				xErr = dir.SetSave(NewPP().P("xxx.yyy").UI(), nil)
				XCheckErr(t, xErr, `{
					  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#unknown_attribute",
					  "title": "An unknown attribute (xxx) was specified for \"/dirs/d1\".",
					  "subject": "/dirs/d1",
					  "args": {
					    "name": "xxx"
					  },
		  "source": "186f71c5fb29:registry:entity:2192"
					}`)
				XCheck(t, xErr != nil, "xxx.yyy=nil should fail")
				xErr = dir.SetSave("xxx.", "xxx")
				XCheck(t, xErr != nil, "xxx.=xxx should fail")
				xErr = dir.SetSave(".xxx", "xxx")
				XCheck(t, xErr != nil, ".xxx=xxx should fail")
				xErr = dir.SetSave(".xxx.", "xxx")
				XCheck(t, xErr != nil, ".xxx.=xxx should fail")
	*/
}

func TestSetLabels(t *testing.T) {
	reg := NewRegistry("TestSetLabels")
	defer PassDeleteReg(t, reg)
	reg.SaveAllAndCommit()
	reg.Refresh(FOR_WRITE)

	gm, _ := reg.Model.AddGroupModel("dirs", "dir")
	gm.AddResourceModel("files", "file", 0, true, true)

	dir, _ := reg.AddGroup("dirs", "d1")
	file, _ := dir.AddResource("files", "f1", "v1")
	ver, _ := file.FindVersion("v1")
	ver2, _ := file.AddVersion("v2")

	reg.SaveAllAndCommit()
	reg.Refresh(FOR_WRITE)
	dir.Refresh(FOR_WRITE)
	file.Refresh(FOR_WRITE)
	ver.Refresh(FOR_WRITE)
	ver2.Refresh(FOR_WRITE)

	// /dirs/d1/f1/v1
	labels := NewPP().P("labels")
	err := reg.SetSave(labels.P("r2").UI(), "123.234")
	XNoErr(t, err)
	reg.Refresh(FOR_WRITE)
	// But it's a string here because labels is a map[string]string
	XEqual(t, "", reg.Get(labels.P("r2").UI()), "123.234")
	err = reg.SetSave("labels.r1", "foo")
	XNoErr(t, err)
	reg.Refresh(FOR_WRITE)
	XEqual(t, "", reg.Get(labels.P("r1").UI()), "foo")
	err = reg.SetSave(labels.P("r1").UI(), nil)
	XNoErr(t, err)
	reg.Refresh(FOR_WRITE)
	XEqual(t, "", reg.Get(labels.P("r1").UI()), nil)

	err = dir.SetSave(labels.P("d1").UI(), "bar")
	XNoErr(t, err)
	dir.Refresh(FOR_WRITE)
	XEqual(t, "", dir.Get(labels.P("d1").UI()), "bar")
	// test override
	err = dir.SetSave(labels.P("d1").UI(), "foo")
	XNoErr(t, err)
	dir.Refresh(FOR_WRITE)
	XEqual(t, "", dir.Get(labels.P("d1").UI()), "foo")
	err = dir.SetSave(labels.P("d1").UI(), nil)
	XNoErr(t, err)
	dir.Refresh(FOR_WRITE)
	XEqual(t, "", dir.Get(labels.P("d1").UI()), nil)

	err = file.SetSaveDefault(labels.P("f1").UI(), "foo")
	XNoErr(t, err)
	file.Refresh(FOR_WRITE)
	XEqual(t, "", file.Get(labels.P("f1").UI()), "foo")
	err = file.SetSaveDefault(labels.P("f1").UI(), nil)
	XNoErr(t, err)
	file.Refresh(FOR_WRITE)
	XEqual(t, "", file.Get(labels.P("f1").UI()), nil)

	// Set before we refresh to see if creating v2 causes issues
	// see comment below too
	err = ver.SetSave(labels.P("v1").UI(), "foo")
	XNoErr(t, err)
	ver.Refresh(FOR_WRITE)
	XEqual(t, "", ver.Get(labels.P("v1").UI()), "foo")
	err = ver.SetSave(labels.P("v1").UI(), nil)
	XNoErr(t, err)
	ver.Refresh(FOR_WRITE)
	XEqual(t, "", ver.Get(labels.P("v1").UI()), nil)

	dir.SetSave(labels.P("dd").UI(), "dd.foo")
	file.SetSaveDefault(labels.P("ff").UI(), "ff.bar")

	file.SetSaveDefault(labels.P("dd-ff").UI(), "dash")
	file.SetSaveDefault(labels.P("dd-ff-ff").UI(), "dashes")
	file.SetSaveDefault(labels.P("dd_ff").UI(), "under")
	file.SetSaveDefault(labels.P("dd.ff").UI(), "dot")

	ver2.Refresh(FOR_WRITE) // very important since ver2 is not stale
	err = ver.SetSave(labels.P("vv").UI(), 987.234)
	XCheckErr(t, err, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#invalid_attribute",
  "title": "The attribute \"labels.vv\" for \"/dirs/d1/files/f1/versions/v1\" is not valid: must be a string.",
  "subject": "/dirs/d1/files/f1/versions/v1",
  "args": {
    "error_detail": "must be a string",
    "name": "labels.vv"
  },
  "source": "e4e59b8a76c4:registry:entity:2522"
}`)
	// ver.Refresh(FOR_WRITE) // undo the change, otherwise next Set() will fail

	// Important test
	// We update v1(ver) after we created v2(ver2). At one point in time
	// this could cause both versions to be tagged as "default". Make sure
	// we don't have that situation. See comment above too
	err = ver.SetSave(labels.P("vv2").UI(), "v11")
	XNoErr(t, err)
	ver2.SetSave(labels.P("2nd").UI(), "3rd")

	XCheckGet(t, reg, "?inline", `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestSetLabels",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 5,
  "labels": {
    "r2": "123.234"
  },
  "createdat": "2024-01-01T12:00:01Z",
  "modifiedat": "2024-01-01T12:00:02Z",

  "dirs": {
    "d1": {
      "dirid": "d1",
      "self": "http://localhost:8181/dirs/d1",
      "xid": "/dirs/d1",
      "epoch": 5,
      "labels": {
        "dd": "dd.foo"
      },
      "createdat": "2024-01-01T12:00:03Z",
      "modifiedat": "2024-01-01T12:00:02Z",

      "files": {
        "f1": {
          "fileid": "f1",
          "versionid": "v2",
          "self": "http://localhost:8181/dirs/d1/files/f1$details",
          "xid": "/dirs/d1/files/f1",
          "epoch": 3,
          "isdefault": true,
          "labels": {
            "2nd": "3rd",
            "dd-ff": "dash",
            "dd-ff-ff": "dashes",
            "dd.ff": "dot",
            "dd_ff": "under",
            "ff": "ff.bar"
          },
          "createdat": "2024-01-01T12:00:03Z",
          "modifiedat": "2024-01-01T12:00:02Z",
          "ancestorid": "v1",

          "documenturl": "http://localhost:8181/dirs/d1/files/f1",

          "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",
          "meta": {
            "fileid": "f1",
            "self": "http://localhost:8181/dirs/d1/files/f1/meta",
            "xid": "/dirs/d1/files/f1/meta",
            "epoch": 1,
            "createdat": "2024-01-01T12:00:03Z",
            "modifiedat": "2024-01-01T12:00:03Z",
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
              "epoch": 4,
              "isdefault": false,
              "labels": {
                "vv2": "v11"
              },
              "createdat": "2024-01-01T12:00:03Z",
              "modifiedat": "2024-01-01T12:00:02Z",
              "ancestorid": "v1",

              "documenturl": "http://localhost:8181/dirs/d1/files/f1/versions/v1"
            },
            "v2": {
              "fileid": "f1",
              "versionid": "v2",
              "self": "http://localhost:8181/dirs/d1/files/f1/versions/v2$details",
              "xid": "/dirs/d1/files/f1/versions/v2",
              "epoch": 3,
              "isdefault": true,
              "labels": {
                "2nd": "3rd",
                "dd-ff": "dash",
                "dd-ff-ff": "dashes",
                "dd.ff": "dot",
                "dd_ff": "under",
                "ff": "ff.bar"
              },
              "createdat": "2024-01-01T12:00:03Z",
              "modifiedat": "2024-01-01T12:00:02Z",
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

	file.SetDefault(ver)
	XCheckGet(t, reg, "?inline", `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestSetLabels",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 5,
  "labels": {
    "r2": "123.234"
  },
  "createdat": "2024-01-01T12:00:01Z",
  "modifiedat": "2024-01-01T12:00:02Z",

  "dirs": {
    "d1": {
      "dirid": "d1",
      "self": "http://localhost:8181/dirs/d1",
      "xid": "/dirs/d1",
      "epoch": 5,
      "labels": {
        "dd": "dd.foo"
      },
      "createdat": "2024-01-01T12:00:03Z",
      "modifiedat": "2024-01-01T12:00:02Z",

      "files": {
        "f1": {
          "fileid": "f1",
          "versionid": "v1",
          "self": "http://localhost:8181/dirs/d1/files/f1$details",
          "xid": "/dirs/d1/files/f1",
          "epoch": 4,
          "isdefault": true,
          "labels": {
            "vv2": "v11"
          },
          "createdat": "2024-01-01T12:00:03Z",
          "modifiedat": "2024-01-01T12:00:02Z",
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

            "defaultversionid": "v1",
            "defaultversionurl": "http://localhost:8181/dirs/d1/files/f1/versions/v1$details",
            "defaultversionsticky": true
          },

          "versions": {
            "v1": {
              "fileid": "f1",
              "versionid": "v1",
              "self": "http://localhost:8181/dirs/d1/files/f1/versions/v1$details",
              "xid": "/dirs/d1/files/f1/versions/v1",
              "epoch": 4,
              "isdefault": true,
              "labels": {
                "vv2": "v11"
              },
              "createdat": "2024-01-01T12:00:03Z",
              "modifiedat": "2024-01-01T12:00:02Z",
              "ancestorid": "v1",

              "documenturl": "http://localhost:8181/dirs/d1/files/f1/versions/v1"
            },
            "v2": {
              "fileid": "f1",
              "versionid": "v2",
              "self": "http://localhost:8181/dirs/d1/files/f1/versions/v2$details",
              "xid": "/dirs/d1/files/f1/versions/v2",
              "epoch": 3,
              "isdefault": false,
              "labels": {
                "2nd": "3rd",
                "dd-ff": "dash",
                "dd-ff-ff": "dashes",
                "dd.ff": "dot",
                "dd_ff": "under",
                "ff": "ff.bar"
              },
              "createdat": "2024-01-01T12:00:03Z",
              "modifiedat": "2024-01-01T12:00:02Z",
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

// Set bad attr names via HTTP since using internal APIs (e.g. SetSave)
// won't catch it.
func TestSetNameUser(t *testing.T) {
	reg := NewRegistry("TestSetNameUser")
	defer PassDeleteReg(t, reg)

	model := `{
  "attributes": {
    "*": {
      "type": "any"
    },
    "mymap": {
      "type": "map",
      "item": {
        "type": "string"
      }
    }
  },
  "groups": {
    "dirs": {
      "plural": "dirs",
      "singular": "dir",
      "attributes": {
        "*": {
          "type": "any"
        },
        "mymap": {
          "type": "map",
          "item": {
            "type": "string"
          }
        }
      },
      "resources": {
        "files": {
          "plural": "files",
          "singular": "file",
          "attributes": {
            "*": {
              "type": "any"
            },
            "mymap": {
              "type": "map",
              "item": {
                "type": "string"
              }
            }
          },
          "metaattributes": {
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

	base := "http://localhost:8181"
	for _, test := range []struct {
		name string
		msg  string
	}{
		{"a", ""},
		{"", `{err`},
		{"#a", `{err`},
		{"$a", `{err`},
		{"a$a", `{err`},
		{"a$", `{err`},
		{"a.", `{err`},
	} {

		putFn := func(path string, name string, msg string) {
			body := bytes.NewBuffer([]byte(fmt.Sprintf(`{"%s":"hi"}`, name)))
			req, _ := http.NewRequest("PUT", base+path, body)
			t.Logf("  Path: %q", path)

			client := &http.Client{}

			resBody := []byte{}
			res, err := client.Do(req)
			XNoErr(t, err)
			if res != nil {
				resBody, _ = io.ReadAll(res.Body)
			}
			if msg == "" {
				if res.StatusCode/100 == 2 {
					return
				}
				t.Fatalf("%q should not have failed: %s", name, string(resBody))
			}
			if res.StatusCode == 200 {
				t.Logf("Body:\n%s", string(resBody))
				t.Fatalf("%q should have failed, but didn't", name)
			}

			if msg[0] == '{' {
				tmpPath, _, _ := strings.Cut(path, "$")
				xrErr := NewXRError("invalid_attribute", tmpPath,
					"name="+name,
					"error_detail=\""+name+"\" must match: ^[a-z_][a-z_0-9]{0,62}$")
				xrErr.TxID = "xxx"
				msg = xrErr.ToJSON() + "\n"
			}

			XEqual(t, "", string(resBody), msg)
		}
		t.Logf("Name: %q", test.name)

		putFn("/", test.name, test.msg)
		putFn("/dirs/d1", test.name, test.msg)
		putFn("/dirs/d1/files/f1$details", test.name, test.msg)
		putFn("/dirs/d1/files/f1/versions/v1$details", test.name, test.msg)
		putFn("/dirs/d1/files/f1/meta", test.name, test.msg)
	}

	XHTTP(t, reg, "PUT", "/", `{
		"ext": {
		}
	}`, 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestSetNameUser",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 5,
  "createdat": "2024-01-01T12:00:01Z",
  "modifiedat": "2024-01-01T12:00:02Z",
  "ext": {},

  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 1
}
`)

	XHTTP(t, reg, "PUT", "/", `{
		"ext": {
		  "foo": "bar"
		}
	}`, 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestSetNameUser",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 6,
  "createdat": "2024-01-01T12:00:01Z",
  "modifiedat": "2024-01-01T12:00:02Z",
  "ext": {
    "foo": "bar"
  },

  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 1
}
`)

	XHTTP(t, reg, "PUT", "/", `{"mymap":{":bar":"bar"}}`, 400,
		`{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: map key name \":bar\" in \"mymap\" must match: ^[a-z0-9][a-z0-9_.:\\-]{0,62}$.",
  "subject": "/",
  "args": {
    "error_detail": "map key name \":bar\" in \"mymap\" must match: ^[a-z0-9][a-z0-9_.:\\-]{0,62}$"
  },
  "txid": "xxx",
  "source": "e4e59b8a76c4:registry:shared_model:65,registry:entity:2287"
}
`)
	XHTTP(t, reg, "PUT", "/", `{"mymap":{"@bar":"bar"}}`, 400,
		`{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: map key name \"@bar\" in \"mymap\" must match: ^[a-z0-9][a-z0-9_.:\\-]{0,62}$.",
  "subject": "/",
  "args": {
    "error_detail": "map key name \"@bar\" in \"mymap\" must match: ^[a-z0-9][a-z0-9_.:\\-]{0,62}$"
  },
  "txid": "xxx",
  "source": "e4e59b8a76c4:registry:shared_model:65,registry:entity:2287"
}
`)
	// This is ok because "mymap" is under "ext" which is defined as "*"
	// and that allows ANYTHING as long as it's valid json
	XHTTP(t, reg, "PUT", "/", `{"ext":{"mymap":{"@bar":"bar"}}}`, 200, `*`)

	XHTTP(t, reg, "PUT", "/dirs/d1", `{"mymap":{"@bar":"bar"}}`, 400,
		`{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: map key name \"@bar\" in \"mymap\" must match: ^[a-z0-9][a-z0-9_.:\\-]{0,62}$.",
  "subject": "/dirs/d1",
  "args": {
    "error_detail": "map key name \"@bar\" in \"mymap\" must match: ^[a-z0-9][a-z0-9_.:\\-]{0,62}$"
  },
  "txid": "xxx",
  "source": "e4e59b8a76c4:registry:shared_model:65,registry:entity:2287"
}
`)
	// This is ok because "mymap" is under "ext" which is defined as "*"
	// and that allows ANYTHING as long as it's valid json
	XHTTP(t, reg, "PUT", "/dirs/d1",
		`{"ext":{"mymap":{"@bar":"bar"}}}`, 200, `*`)

	XHTTP(t, reg, "PUT", "/dirs/d1/files/f1$details",
		`{"mymap":{"@bar":"bar"}}`, 400,
		`{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: map key name \"@bar\" in \"mymap\" must match: ^[a-z0-9][a-z0-9_.:\\-]{0,62}$.",
  "subject": "/dirs/d1/files/f1/versions/v1",
  "args": {
    "error_detail": "map key name \"@bar\" in \"mymap\" must match: ^[a-z0-9][a-z0-9_.:\\-]{0,62}$"
  },
  "txid": "xxx",
  "source": "e4e59b8a76c4:registry:shared_model:65,registry:entity:2287"
}
`)
	// This is ok because "mymap" is under "ext" which is defined as "*"
	// and that allows ANYTHING as long as it's valid json
	XHTTP(t, reg, "PUT", "/dirs/d1/files/f1",
		`{"ext":{"mymap":{"@bar":"bar"}}}`, 200, `*`)

}
