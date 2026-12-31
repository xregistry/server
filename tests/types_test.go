package tests

import (
	"reflect"
	"strings"
	"testing"

	. "github.com/xregistry/server/common"
	"github.com/xregistry/server/registry"
)

func TestTypesBasic(t *testing.T) {
	reg := NewRegistry("TestTypesBasic")
	defer PassDeleteReg(t, reg)

	reg.Model.AddAttr("regbool1", BOOLEAN)
	reg.Model.AddAttr("regbool2", BOOLEAN)
	reg.Model.AddAttr("regdec1", DECIMAL)
	reg.Model.AddAttr("regdec2", DECIMAL)
	reg.Model.AddAttr("regdec3", DECIMAL)
	reg.Model.AddAttr("regdec4", DECIMAL)
	reg.Model.AddAttr("regint1", INTEGER)
	reg.Model.AddAttr("regint2", INTEGER)
	reg.Model.AddAttr("regint3", INTEGER)
	reg.Model.AddAttr("regstring1", STRING)
	reg.Model.AddAttr("regstring2", STRING)
	reg.Model.AddAttr("reguint1", UINTEGER)
	reg.Model.AddAttr("reguint2", UINTEGER)
	reg.Model.AddAttr("regtime1", TIMESTAMP)

	reg.Model.AddAttr("reganyarrayint", ANY)
	reg.Model.AddAttr("reganyarrayobj", ANY)
	reg.Model.AddAttr("reganyint", ANY)
	reg.Model.AddAttr("reganystr", ANY)
	reg.Model.AddAttr("reganyobj", ANY)

	reg.Model.AddAttrArray("regarrayarrayint",
		registry.NewItemArray(registry.NewItemType(INTEGER)))

	reg.Model.AddAttrArray("regarrayint", registry.NewItemType(INTEGER))
	reg.Model.AddAttrMap("regmapint", registry.NewItemType(INTEGER))
	reg.Model.AddAttrMap("regmapstring", registry.NewItemType(STRING))

	attr, err := reg.Model.AddAttrObj("regobj")
	XNoErr(t, err)
	attr.AddAttr("objbool", BOOLEAN)
	attr.AddAttr("objint", INTEGER)
	attr2, _ := attr.AddAttrObj("objobj")
	attr2.AddAttr("ooint", INTEGER)
	attr.AddAttr("objstr", STRING)

	gm, _ := reg.Model.AddGroupModel("dirs", "dir")
	gm.AddAttr("dirbool1", BOOLEAN)
	gm.AddAttr("dirbool2", BOOLEAN)
	gm.AddAttr("dirdec1", DECIMAL)
	gm.AddAttr("dirdec2", DECIMAL)
	gm.AddAttr("dirdec3", DECIMAL)
	gm.AddAttr("dirdec4", DECIMAL)
	gm.AddAttr("dirint1", INTEGER)
	gm.AddAttr("dirint2", INTEGER)
	gm.AddAttr("dirint3", INTEGER)
	gm.AddAttr("dirstring1", STRING)
	gm.AddAttr("dirstring2", STRING)

	gm.AddAttr("diranyarray", ANY)
	gm.AddAttr("diranymap", ANY)
	gm.AddAttr("diranyobj", ANY)
	gm.AddAttrArray("dirarrayint", registry.NewItemType(INTEGER))
	gm.AddAttrMap("dirmapint", registry.NewItemType(INTEGER))
	attr, _ = gm.AddAttrObj("dirobj")
	attr.AddAttr("*", ANY)

	rm, _ := gm.AddResourceModel("files", "file", 0, true, true)
	rm.AddAttr("filebool1", BOOLEAN)
	rm.AddAttr("filebool2", BOOLEAN)
	rm.AddAttr("filedec1", DECIMAL)
	rm.AddAttr("filedec2", DECIMAL)
	rm.AddAttr("filedec3", DECIMAL)
	rm.AddAttr("filedec4", DECIMAL)
	rm.AddAttr("fileint1", INTEGER)
	rm.AddAttr("fileint2", INTEGER)
	rm.AddAttr("fileint3", INTEGER)
	rm.AddAttr("filestring1", STRING)
	rm.AddAttr("filestring2", STRING)

	rm.AddAttr("xid1", XID)
	rm.AddAttr("xid2", XID)
	rm.AddAttr("xid3", XID)
	rm.AddAttr("xidtype1", XIDTYPE)
	rm.AddAttr("xidtype2", XIDTYPE)

	XNoErr(t, reg.SaveModel(true))

	/* no longer required
	_, err = reg.Model.AddAttrXID("regptr_group", "")
	XCheckErr(t, err, `"model.regptr_group" must have a "target" value since "type" is "xid"`)
	*/

	_, err = reg.Model.AddAttrXID("regptr_group", "qwe")
	XCheckErr(t, err, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: \"regptr_group\" \"target\" must be of the form: /GROUPS[/RESOURCES[/versions | \\[/versions\\] ]].",
  "subject": "/model",
  "args": {
    "error_detail": "\"regptr_group\" \"target\" must be of the form: /GROUPS[/RESOURCES[/versions | \\[/versions\\] ]]"
  },
  "source": "e4e59b8a76c4:registry:shared_model:2872"
}`)

	_, err = reg.Model.AddAttrXID("regptr_group", "qwe/")
	XCheckErr(t, err, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: \"regptr_group\" \"target\" must be of the form: /GROUPS[/RESOURCES[/versions | \\[/versions\\] ]].",
  "subject": "/model",
  "args": {
    "error_detail": "\"regptr_group\" \"target\" must be of the form: /GROUPS[/RESOURCES[/versions | \\[/versions\\] ]]"
  },
  "source": "e4e59b8a76c4:registry:shared_model:2872"
}`)

	_, err = reg.Model.AddAttrXID("regptr_group", " /")
	XCheckErr(t, err, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: \"regptr_group\" \"target\" must be of the form: /GROUPS[/RESOURCES[/versions | \\[/versions\\] ]].",
  "subject": "/model",
  "args": {
    "error_detail": "\"regptr_group\" \"target\" must be of the form: /GROUPS[/RESOURCES[/versions | \\[/versions\\] ]]"
  },
  "source": "e4e59b8a76c4:registry:shared_model:2872"
}`)

	_, err = reg.Model.AddAttrXID("regptr_reg", "/")
	XCheckErr(t, err, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: \"regptr_reg\" \"target\" must be of the form: /GROUPS[/RESOURCES[/versions | \\[/versions\\] ]].",
  "subject": "/model",
  "args": {
    "error_detail": "\"regptr_reg\" \"target\" must be of the form: /GROUPS[/RESOURCES[/versions | \\[/versions\\] ]]"
  },
  "source": "e4e59b8a76c4:registry:shared_model:2872"
}`)

	_, err = reg.Model.AddAttrXID("regptr_group", "/xxxs")
	XCheckErr(t, err, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: \"regptr_group\" has an unknown Group type: \"xxxs\".",
  "subject": "/model",
  "args": {
    "error_detail": "\"regptr_group\" has an unknown Group type: \"xxxs\""
  },
  "source": "e4e59b8a76c4:registry:shared_model:2881"
}`)

	_, err = reg.Model.AddAttrXID("regptr_group", "/xxxs/")
	XCheckErr(t, err, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: \"regptr_group\" \"target\" must be of the form: /GROUPS[/RESOURCES[/versions | \\[/versions\\] ]].",
  "subject": "/model",
  "args": {
    "error_detail": "\"regptr_group\" \"target\" must be of the form: /GROUPS[/RESOURCES[/versions | \\[/versions\\] ]]"
  },
  "source": "e4e59b8a76c4:registry:shared_model:2872"
}`)

	_, err = reg.Model.AddAttrXID("regptr_group", "/dirs")
	XCheckErr(t, err, ``)

	_, err = reg.Model.AddAttrXID("regptr_res", "/dirs/?")
	XCheckErr(t, err, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: \"regptr_res\" has an unknown Resource type: \"?\".",
  "subject": "/model",
  "args": {
    "error_detail": "\"regptr_res\" has an unknown Resource type: \"?\""
  },
  "source": "e4e59b8a76c4:registry:shared_model:2888"
}`)

	_, err = reg.Model.AddAttrXID("regptr_res", "/dirs/file")
	XCheckErr(t, err, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: \"regptr_res\" has an unknown Resource type: \"file\".",
  "subject": "/model",
  "args": {
    "error_detail": "\"regptr_res\" has an unknown Resource type: \"file\""
  },
  "source": "e4e59b8a76c4:registry:shared_model:2888"
}`)

	_, err = reg.Model.AddAttrXID("regptr_res", "/dirs/files")
	XNoErr(t, err)
	XNoErr(t, reg.SaveModel(true))

	_, err = reg.Model.AddAttrXID("regptr_ver", "/dirs/files/")
	XCheckErr(t, err, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: \"regptr_ver\" \"target\" must be of the form: /GROUPS[/RESOURCES[/versions | \\[/versions\\] ]].",
  "subject": "/model",
  "args": {
    "error_detail": "\"regptr_ver\" \"target\" must be of the form: /GROUPS[/RESOURCES[/versions | \\[/versions\\] ]]"
  },
  "source": "e4e59b8a76c4:registry:shared_model:2872"
}`)

	_, err = reg.Model.AddAttrXID("regptr_ver", "/dirs/files/asd")
	XCheckErr(t, err, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: \"regptr_ver\" \"target\" must be of the form: /GROUPS[/RESOURCES[/versions | \\[/versions\\] ]].",
  "subject": "/model",
  "args": {
    "error_detail": "\"regptr_ver\" \"target\" must be of the form: /GROUPS[/RESOURCES[/versions | \\[/versions\\] ]]"
  },
  "source": "e4e59b8a76c4:registry:shared_model:2872"
}`)

	_, err = reg.Model.AddAttrXID("regptr_ver", "/dirs/files/asd?")
	XCheckErr(t, err, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: \"regptr_ver\" \"target\" must be of the form: /GROUPS[/RESOURCES[/versions | \\[/versions\\] ]].",
  "subject": "/model",
  "args": {
    "error_detail": "\"regptr_ver\" \"target\" must be of the form: /GROUPS[/RESOURCES[/versions | \\[/versions\\] ]]"
  },
  "source": "e4e59b8a76c4:registry:shared_model:2872"
}`)

	_, err = reg.Model.AddAttrXID("regptr_ver", "/dirs/files/versions")
	XNoErr(t, err)
	err = reg.SaveModel(true)
	XCheckErr(t, err, ``)

	_, err = reg.Model.AddAttrXID("regptr_res_ver", "/dirs/files/versions?asd")
	XCheckErr(t, err, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: \"regptr_res_ver\" \"target\" must be of the form: /GROUPS[/RESOURCES[/versions | \\[/versions\\] ]].",
  "subject": "/model",
  "args": {
    "error_detail": "\"regptr_res_ver\" \"target\" must be of the form: /GROUPS[/RESOURCES[/versions | \\[/versions\\] ]]"
  },
  "source": "e4e59b8a76c4:registry:shared_model:2872"
}`)

	_, err = reg.Model.AddAttrXID("regptr_res_ver", "/dirs/files/versions?/")
	XCheckErr(t, err, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: \"regptr_res_ver\" \"target\" must be of the form: /GROUPS[/RESOURCES[/versions | \\[/versions\\] ]].",
  "subject": "/model",
  "args": {
    "error_detail": "\"regptr_res_ver\" \"target\" must be of the form: /GROUPS[/RESOURCES[/versions | \\[/versions\\] ]]"
  },
  "source": "e4e59b8a76c4:registry:shared_model:2872"
}`)

	_, err = reg.Model.AddAttrXID("regptr_res_ver", "/dirs/files[/versions]")
	XNoErr(t, err)

	_, err = reg.Model.AddAttrXID("regptr_res_ver2", "/dirs/files[/versions]")
	XNoErr(t, err)

	// Model is fully defined, so save it
	XNoErr(t, reg.SaveModel(true))

	dir, _ := reg.AddGroup("dirs", "d1")
	file, _ := dir.AddResource("files", "f1", "v1")
	ver, _ := file.FindVersion("v1")

	dir2, _ := reg.AddGroup("dirs", "dir2")

	reg.SaveAllAndCommit()

	// /dirs/d1/f1/v1

	type Prop struct {
		Name     string
		Value    any
		ExpValue any
		ErrMsg   string
	}

	type Test struct {
		Entity registry.EntitySetter // any //  *registry.Entity
		Props  []Prop
	}

	tests := []Test{
		Test{reg, []Prop{
			{"registryid", 66, nil, `The attribute "registryid" for "/" is not valid: must be a string.`},
			{"registryid", "*", nil, `The attribute "registryid" for "/" is not valid: value "*" must match: ^[a-zA-Z0-9_][a-zA-Z0-9_.\-~:@]{0,127}$.`},

			{"regarrayarrayint[1][1]", 66, nil, `The attribute "regarrayarrayint[1][0]" for "/" is not valid: must be an integer.`},
			{"regarrayint[0]", 1, nil, ""},
			{"regarrayint[2]", 3, nil, `The attribute "regarrayint[1]" for "/" is not valid: must be an integer.`},
			{"regarrayint[1]", 2, nil, ""},
			{"regarrayint[2]", 3, nil, ""},

			{"regbool1", true, nil, ""},
			{"regbool2", false, nil, ""},
			{"regdec1", 123.5, nil, ""},
			{"regdec2", -123.5, nil, ""},
			{"regdec3", 124.0, nil, ""},
			{"regdec4", 0.0, nil, ""},
			{"regint1", 123, nil, ""},
			{"regint2", -123, nil, ""},
			{"regint3", 0, nil, ""},
			{"regmapint.k1", 123, nil, ""},
			{"regmapint.k2", 234, nil, ""},
			{"regmapstring.k1", "v1", nil, ""},
			{"regmapstring.k2", "v2", nil, ""},
			{"regstring1", "str1", nil, ""},
			{"regstring2", "", nil, ""},
			{"regtime1", "2006-01-02T15:04:05Z", nil, ""},
			{"reguint1", 0, nil, ""},
			{"reguint2", 333, nil, ""},

			{"reganyarrayint[2]", 5, nil, ""},
			{"reganyarrayobj[2].int1", 55, nil, ""},
			{"reganyarrayobj[2].myobj.int2", 555, nil, ""},
			{"reganyarrayobj[0]", -5, nil, ""},
			{"reganyint", 123, nil, ""},
			{"reganyobj.int", 345, nil, ""},
			{"reganyobj.str", "substr", nil, ""},
			{"reganystr", "mystr", nil, ""},
			{"regobj.objbool", true, nil, ""},
			{"regobj.objint", 345, nil, ""},
			{"regobj.objobj.ooint", 999, nil, ""},
			{"regobj['objobj'].ooint", 999, nil, ""},
			{`regobj['objobj']["ooint"]`, 999, nil, ""},
			{"regobj.objstr", "in1", nil, ""},

			{"reganyobj.nestobj.int", 123, nil, ""},

			// Syntax checking
			// {"MiXeD", 123,nil, ""},
			{"regarrayint[~abc]", 123, nil,
				`Bad attribute path in "/": Unexpected "~" in "regarrayint[~abc]" at pos 13.`},
			{"regarrayint['~abc']", 123, nil,
				`Bad attribute path in "/": Unexpected "~" in "regarrayint['~abc']" at pos 14.`},
			{"regmapstring.~abc", 123, nil,
				`Bad attribute path in "/": Unexpected "~" in "regmapstring.~abc" at pos 14.`},
			{"regmapstring[~abc]", 123, nil,
				`Bad attribute path in "/": Unexpected "~" in "regmapstring[~abc]" at pos 14.`},
			{"regmapstring['~abc']", 123, nil,
				`Bad attribute path in "/": Unexpected "~" in "regmapstring['~abc']" at pos 15.`},

			// Type checking
			{"epoch", -123, nil,
				`The attribute "epoch" for "/" is not valid: must be a uinteger.`},
			{"regobj[1]", "", nil,
				`The attribute "regobj[1]" for "/" is not valid: attribute "regobj[1]" isn't an array.`}, // Not an array
			{"regobj", []any{}, nil,
				`The attribute "regobj" for "/" is not valid: must be a map[string] or object.`}, // Not an array
			{"reganyobj2.str", "substr", nil,
				`An unknown attribute (reganyobj2) was specified for "/".`}, // unknown attr
			{"regarrayarrayint[0][0]", "abc", nil,
				`The attribute "regarrayarrayint[0][0]" for "/" is not valid: must be an integer.`}, // bad type
			{"regarrayint[2]", "abc", nil,
				`The attribute "regarrayint[2]" for "/" is not valid: must be an integer.`}, // bad type
			{"regbool1", "123", nil,
				`The attribute "regbool1" for "/" is not valid: must be a boolean.`}, // bad type
			{"regdec1", "123", nil,
				`The attribute "regdec1" for "/" is not valid: must be a decimal.`}, // bad type
			{"regint1", "123", nil,
				`The attribute "regint1" for "/" is not valid: must be an integer.`}, // bad type
			{"regmapint", "123", nil,
				`The attribute "regmapint" for "/" is not valid: must be a map.`}, // must be empty
			{"regmapint.k1", "123", nil,
				`The attribute "regmapint.k1" for "/" is not valid: must be an integer.`}, // bad type
			{"regmapstring.k1", 123, nil,
				`The attribute "regmapstring.k1" for "/" is not valid: must be a string.`}, // bad type
			{"regstring1", 123, nil,
				`The attribute "regstring1" for "/" is not valid: must be a string.`}, // bad type
			{"regtime1", "not a time", nil,
				`The attribute "regtime1" for "/" is not valid: is a malformed timestamp.`}, // bad format
			{"reguint1", -1, nil,
				`The attribute "reguint1" for "/" is not valid: must be a uinteger.`}, // bad uint
			{"unknown_int", 123, nil,
				`An unknown attribute (unknown_int) was specified for "/".`}, // unknown attr
			{"unknown_str", "error", nil,
				`An unknown attribute (unknown_str) was specified for "/".`}, // unknown attr

			{"regptr_group", "", nil, `The attribute "regptr_group" for "/" is not valid: must be an xid, not empty.`},
			{"regptr_group", "/", nil, `The attribute "regptr_group" for "/" is not valid: must match "/dirs" target.`},
			{"regptr_group", "/xxx", nil, `The attribute "regptr_group" for "/" is not valid: must match "/dirs" target.`},
			{"regptr_group", "/dirs", nil, `The attribute "regptr_group" for "/" is not valid: must match "/dirs" target, "/dirs" is missing "dirid".`},
			{"regptr_group", "/dirs2", nil, `The attribute "regptr_group" for "/" is not valid: must match "/dirs" target.`},
			{"regptr_group", "/dirs", nil, `The attribute "regptr_group" for "/" is not valid: must match "/dirs" target, "/dirs" is missing "dirid".`},
			{"regptr_group", "/dirs/*", nil, `The attribute "regptr_group" for "/" is not valid: the "dir" ID is not valid: value "*" must match: ^[a-zA-Z0-9_][a-zA-Z0-9_.\-~:@]{0,127}$.`},
			{"regptr_group", "/dirs/id/", nil, `The attribute "regptr_group" for "/" is not valid: must match "/dirs" target, extra stuff after "id".`},
			{"regptr_group", "/dirs/id/extra", nil, `The attribute "regptr_group" for "/" is not valid: must match "/dirs" target, extra stuff after "id".`},
			{"regptr_group", "/dirs/id/extra/", nil, `The attribute "regptr_group" for "/" is not valid: must match "/dirs" target, extra stuff after "id".`},
			{"regptr_group", "/dirs/d1", nil, ``},

			{"regptr_res", "/dirs/d1", nil, `The attribute "regptr_res" for "/" is not valid: must match "/dirs/files" target, "/dirs/d1" is missing "files".`},
			{"regptr_res", "/dirs/d1/", nil, `The attribute "regptr_res" for "/" is not valid: must match "/dirs/files" target, "/dirs/d1/" is missing "files".`},
			{"regptr_res", "/dirs/d1/fff", nil, `The attribute "regptr_res" for "/" is not valid: must match "/dirs/files" target, "/dirs/d1/fff" is missing "files".`},
			{"regptr_res", "/dirs/d1/fff/", nil, `The attribute "regptr_res" for "/" is not valid: must match "/dirs/files" target, "/dirs/d1/fff/" is missing "files".`},
			{"regptr_res", "/dirs/d1/fff/f2", nil, `The attribute "regptr_res" for "/" is not valid: must match "/dirs/files" target, "/dirs/d1/fff/f2" is missing "files".`},
			{"regptr_res", "/dirs/*/files/f2", nil, `The attribute "regptr_res" for "/" is not valid: the "dir" ID is not valid: value "*" must match: ^[a-zA-Z0-9_][a-zA-Z0-9_.\-~:@]{0,127}$.`},
			{"regptr_res", "/dirs/d1/files", nil, `The attribute "regptr_res" for "/" is not valid: must match "/dirs/files" target, "/dirs/d1/files" is missing "fileid".`},
			{"regptr_res", "/dirs/d1/files/", nil, `The attribute "regptr_res" for "/" is not valid: must match "/dirs/files" target, "/dirs/d1/files/" is missing "fileid".`},
			{"regptr_res", "/dirs/d1/files/*", nil, `The attribute "regptr_res" for "/" is not valid: the "file" ID is not valid: value "*" must match: ^[a-zA-Z0-9_][a-zA-Z0-9_.\-~:@]{0,127}$.`},
			{"regptr_res", "/dirs/d1/files/f2/versions", nil, `The attribute "regptr_res" for "/" is not valid: must match "/dirs/files" target, extra stuff after "f2".`},
			{"regptr_res", "/dirs/d1/files/f2/versions/v1", nil, `The attribute "regptr_res" for "/" is not valid: must match "/dirs/files" target, extra stuff after "f2".`},
			{"regptr_res", "/dirs/d1/files/f2", nil, ``},

			{"regptr_ver", "/", nil, `The attribute "regptr_ver" for "/" is not valid: must match "/dirs/files/versions" target.`},
			{"regptr_ver", "/dirs/d1/files/f2", nil, `The attribute "regptr_ver" for "/" is not valid: must match "/dirs/files/versions" target, "/dirs/d1/files/f2" is missing "versions".`},
			{"regptr_ver", "/dirs/d1/files/f2/vvv", nil, `The attribute "regptr_ver" for "/" is not valid: must match "/dirs/files/versions" target, "/dirs/d1/files/f2/vvv" is missing "versions".`},
			{"regptr_ver", "/dirs/d1/files/f2/versions", nil, `The attribute "regptr_ver" for "/" is not valid: must match "/dirs/files/versions" target, "/dirs/d1/files/f2/versions" is missing a "version" ID.`},
			{"regptr_ver", "/dirs/d1/files/f2/versions/", nil, `The attribute "regptr_ver" for "/" is not valid: must match "/dirs/files/versions" target, "/dirs/d1/files/f2/versions/" is missing a "version" ID.`},
			{"regptr_ver", "/dirs/d1/files/f2/versions/v2/", nil, `The attribute "regptr_ver" for "/" is not valid: must match "/dirs/files/versions" target, too long.`},
			{"regptr_ver", "/dirs/d1/files/f2/versions/v2/xx", nil, `The attribute "regptr_ver" for "/" is not valid: must match "/dirs/files/versions" target, too long.`},
			{"regptr_ver", "/dirs/d1/files/f2/versions/v2?", nil, `The attribute "regptr_ver" for "/" is not valid: the "version" ID is not valid: value "v2?" must match: ^[a-zA-Z0-9_][a-zA-Z0-9_.\-~:@]{0,127}$.`},
			{"regptr_ver", "/dirs/d1/files/f2/versions/v2", nil, ``},

			{"regptr_res_ver", "/dirs/d1/files/", nil, `The attribute "regptr_res_ver" for "/" is not valid: must match "/dirs/files[/versions]" target, "/dirs/d1/files/" is missing "fileid".`},
			{"regptr_res_ver", "/dirs/d1/files//", nil, `The attribute "regptr_res_ver" for "/" is not valid: must match "/dirs/files[/versions]" target, "/dirs/d1/files//" is missing "fileid".`},
			{"regptr_res_ver", "/dirs/d1/files/f2/", nil, `The attribute "regptr_res_ver" for "/" is not valid: must match "/dirs/files[/versions]" target, "/dirs/d1/files/f2/" is missing "versions".`},
			{"regptr_res_ver", "/dirs/d1/files/f2/vers", nil, `The attribute "regptr_res_ver" for "/" is not valid: must match "/dirs/files[/versions]" target, "/dirs/d1/files/f2/vers" is missing "versions".`},
			{"regptr_res_ver", "/dirs/d1/files/f2/vers/v1", nil, `The attribute "regptr_res_ver" for "/" is not valid: must match "/dirs/files[/versions]" target, "/dirs/d1/files/f2/vers/v1" is missing "versions".`},
			{"regptr_res_ver", "/dirs/d1/files/f*/vers/v1", nil, `The attribute "regptr_res_ver" for "/" is not valid: the "file" ID is not valid: value "f*" must match: ^[a-zA-Z0-9_][a-zA-Z0-9_.\-~:@]{0,127}$.`},
			{"regptr_res_ver", "/dirs/d1/files/f2", nil, ``},

			{"regptr_res_ver2", "/dirs/d1/files/f2/versions", nil, `The attribute "regptr_res_ver2" for "/" is not valid: must match "/dirs/files[/versions]" target, "/dirs/d1/files/f2/versions" is missing a "version" ID.`},
			{"regptr_res_ver2", "/dirs/d1/files/f2/versions/", nil, `The attribute "regptr_res_ver2" for "/" is not valid: must match "/dirs/files[/versions]" target, "/dirs/d1/files/f2/versions/" is missing a "version" ID.`},
			{"regptr_res_ver2", "/dirs/d1/files/f2/versions//v2", nil, `The attribute "regptr_res_ver2" for "/" is not valid: must match "/dirs/files[/versions]" target, "/dirs/d1/files/f2/versions//v2" is missing a "version" ID.`},
			{"regptr_res_ver2", "/dirs/d1/files/f2/versions/v2/", nil, `The attribute "regptr_res_ver2" for "/" is not valid: must match "/dirs/files[/versions]" target, too long.`},
			{"regptr_res_ver2", "/dirs/d1/files/f2/versions/v*", nil, `The attribute "regptr_res_ver2" for "/" is not valid: the "version" ID is not valid: value "v*" must match: ^[a-zA-Z0-9_][a-zA-Z0-9_.\-~:@]{0,127}$.`},
			{"regptr_res_ver2", "/dirs/d1/files/f2/versions/v2", nil, ``},
		}},
		Test{dir, []Prop{
			{"dirid", 66, nil, `The attribute "dirid" for "/dirs/d1" is not valid: must be a string.`},
			{"dirid", "*", nil, `The attribute "dirid" for "/dirs/d1" is not valid: value "*" must match: ^[a-zA-Z0-9_][a-zA-Z0-9_.\-~:@]{0,127}$.`},

			{"dirstring1", "str2", nil, ""},
			{"dirstring2", "", nil, ""},
			{"dirint1", 234, nil, ""},
			{"dirint2", -234, nil, ""},
			{"dirint3", 0, nil, ""},
			{"dirbool1", true, nil, ""},
			{"dirbool2", false, nil, ""},
			{"dirdec1", 234.5, nil, ""},
			{"dirdec2", -234.5, nil, ""},
			{"dirdec3", 235.0, nil, ""},
			{"dirdec4", 0.0, nil, ""},
		}},
		Test{dir2, []Prop{
			{"diranyarray", []any{}, nil, ""},
			{"diranymap", map[string]any{}, nil, ""},
			{"diranyobj", struct{}{}, map[string]any{}, ""},
			{"dirarrayint", []int{}, []any{}, ""},
			{"dirmapint", map[string]any{}, nil, ""},
			{"dirobj", struct{}{}, map[string]any{}, ""},
		}},
		Test{file, []Prop{
			{"fileid", 66, nil, `The attribute "fileid" for "/dirs/d1/files/f1/versions/v1" is not valid: must be a string.`},
			{"fileid", "*", nil, `The attribute "fileid" for "/dirs/d1/files/f1/versions/v1" is not valid: value "*" must match: ^[a-zA-Z0-9_][a-zA-Z0-9_.\-~:@]{0,127}$.`},
			{"versionid", 66, nil, `The attribute "versionid" for "/dirs/d1/files/f1/versions/v1" is not valid: must be a string.`},
			{"versionid", "*", nil, `The attribute "versionid" for "/dirs/d1/files/f1/versions/v1" is not valid: value "*" must match: ^[a-zA-Z0-9_][a-zA-Z0-9_.\-~:@]{0,127}$.`},

			{"filestring1", "str3", nil, ""},
			{"filestring2", "", nil, ""},
			{"fileint1", 345, nil, ""},
			{"fileint2", -345, nil, ""},
			{"fileint3", 0, nil, ""},
			{"filebool1", true, nil, ""},
			{"filebool2", false, nil, ""},
			{"filedec1", 345.5, nil, ""},
			{"filedec2", -345.5, nil, ""},
			{"filedec3", 346.0, nil, ""},
			{"filedec4", 0.0, nil, ""},

			{"xid1", "", nil,
				`The attribute "xid1" for "/dirs/d1/files/f1/versions/v1" is not valid: value () isn't a valid xid, can't be an empty string.`},
			{"xid1", "//", nil,
				`The attribute "xid1" for "/dirs/d1/files/f1/versions/v1" is not valid: value (//) isn't a valid xid, "//" has an empty part at position 1.`},
			{"xid1", "/dirs/d1/files/f1/versions/v1/xxx", nil,
				`The attribute "xid1" for "/dirs/d1/files/f1/versions/v1" is not valid: value (/dirs/d1/files/f1/versions/v1/xxx) isn't a valid xid, XID(/dirs/d1/files/f1/versions/v1/xxx) is too long.`},
			{"xid1", "/DIRS", nil,
				`The attribute "xid1" for "/dirs/d1/files/f1/versions/v1" is not valid: value (/DIRS) references an unknown Group type "DIRS".`},
			{"xid1", "/DIRS/d1", nil,
				`The attribute "xid1" for "/dirs/d1/files/f1/versions/v1" is not valid: value (/DIRS/d1) references an unknown Group type "DIRS".`},
			{"xid1", "/dirs/d1/FILES", nil,
				`The attribute "xid1" for "/dirs/d1/files/f1/versions/v1" is not valid: value (/dirs/d1/FILES) references an unknown Resource type "FILES".`},
			{"xid1", "/dirs/d1/FILES/f1", nil,
				`The attribute "xid1" for "/dirs/d1/files/f1/versions/v1" is not valid: value (/dirs/d1/FILES/f1) references an unknown Resource type "FILES".`},
			{"xid1", "/dirs/d1/files/f1/VERSIONS", nil,
				`The attribute "xid1" for "/dirs/d1/files/f1/versions/v1" is not valid: value (/dirs/d1/files/f1/VERSIONS) isn't a valid xid, "/dirs/d1/files/f1/VERSIONS" has "VERSIONS" at position 5, needs to be either "versions" or "meta".`},
			{"xid1", "/dirs/d1/files/f1/VERSIONS/v1", nil,
				`The attribute "xid1" for "/dirs/d1/files/f1/versions/v1" is not valid: value (/dirs/d1/files/f1/VERSIONS/v1) isn't a valid xid, "/dirs/d1/files/f1/VERSIONS/v1" has "VERSIONS" at position 5, needs to be either "versions" or "meta".`},
			{"xid1", "/dirs/d1/files/f1/VERSIONS/v1/xxx", nil,
				`The attribute "xid1" for "/dirs/d1/files/f1/versions/v1" is not valid: value (/dirs/d1/files/f1/VERSIONS/v1/xxx) isn't a valid xid, "/dirs/d1/files/f1/VERSIONS/v1/xxx" has "VERSIONS" at position 5, needs to be either "versions" or "meta".`},
			{"xid1", "/dirs/d1/files/f1/META", nil,
				`The attribute "xid1" for "/dirs/d1/files/f1/versions/v1" is not valid: value (/dirs/d1/files/f1/META) isn't a valid xid, "/dirs/d1/files/f1/META" has "META" at position 5, needs to be either "versions" or "meta".`},
			{"xid1", "/dirs/d1/files/f1/META/xxx", nil,
				`The attribute "xid1" for "/dirs/d1/files/f1/versions/v1" is not valid: value (/dirs/d1/files/f1/META/xxx) isn't a valid xid, "/dirs/d1/files/f1/META/xxx" has "META" at position 5, needs to be either "versions" or "meta".`},
			{"xid1", "/dirs/d1/files/f1/meta/xxx", nil,
				`The attribute "xid1" for "/dirs/d1/files/f1/versions/v1" is not valid: value (/dirs/d1/files/f1/meta/xxx) isn't a valid xid, XID(/dirs/d1/files/f1/meta/xxx) is too long.`},
			{"xid1", "/dirs/d1/files/f1/meta", nil, ""},
			{"xid2", "/dirs/d1/files/f1/versions", nil, ""},
			{"xid3", "/dirs/d1/files/f1/versions/v1", nil, ""},

			{"xidtype1", "", nil,
				`The attribute "xidtype1" for "/dirs/d1/files/f1/versions/v1" is not valid: value () isn't a valid xidtype, can't be an empty string.`},
			{"xidtype1", "//", nil,
				`The attribute "xidtype1" for "/dirs/d1/files/f1/versions/v1" is not valid: value (//) isn't a valid xidtype, "//" has an empty part at position 1.`},
			{"xidtype1", "/dirs/files/versions/xxx", nil,
				`The attribute "xidtype1" for "/dirs/d1/files/f1/versions/v1" is not valid: value (/dirs/files/versions/xxx) isn't a valid xidtype, XIDType(/dirs/files/versions/xxx) is too long.`},
			{"xidtype1", "/DIRS", nil,
				`The attribute "xidtype1" for "/dirs/d1/files/f1/versions/v1" is not valid: value (/DIRS) references an unknown Group type "DIRS".`},
			{"xidtype1", "/DIRS/FILES", nil,
				`The attribute "xidtype1" for "/dirs/d1/files/f1/versions/v1" is not valid: value (/DIRS/FILES) references an unknown Group type "DIRS".`},
			{"xidtype1", "/dirs/FILES", nil,
				`The attribute "xidtype1" for "/dirs/d1/files/f1/versions/v1" is not valid: value (/dirs/FILES) references an unknown Resource type "FILES".`},
			{"xidtype1", "/dirs/files/xxx", nil,
				`The attribute "xidtype1" for "/dirs/d1/files/f1/versions/v1" is not valid: value (/dirs/files/xxx) isn't a valid xidtype, "/dirs/files/xxx" has "xxx" at position 3, needs to be either "versions" or "meta".`},
			{"xidtype1", "/dirs/files/meta/xxx", nil,
				`The attribute "xidtype1" for "/dirs/d1/files/f1/versions/v1" is not valid: value (/dirs/files/meta/xxx) isn't a valid xidtype, XIDType(/dirs/files/meta/xxx) is too long.`},
			{"xidtype1", "/dirs/files/META", nil,
				`The attribute "xidtype1" for "/dirs/d1/files/f1/versions/v1" is not valid: value (/dirs/files/META) isn't a valid xidtype, "/dirs/files/META" has "META" at position 3, needs to be either "versions" or "meta".`},
			{"xidtype1", "/dirs/files/VERSIONS", nil,
				`The attribute "xidtype1" for "/dirs/d1/files/f1/versions/v1" is not valid: value (/dirs/files/VERSIONS) isn't a valid xidtype, "/dirs/files/VERSIONS" has "VERSIONS" at position 3, needs to be either "versions" or "meta".`},
			{"xidtype1", "/dirs/files/meta", nil, ``},
			{"xidtype2", "/dirs/files/versions", nil, ``},
		}},
		Test{ver, []Prop{
			{"versionid", 66, nil,
				`The attribute "versionid" for "/dirs/d1/files/f1/versions/v1" is not valid: must be a string.`},
			{"versionid", "*", nil,
				`The attribute "versionid" for "/dirs/d1/files/f1/versions/v1" is not valid: value "*" must match: ^[a-zA-Z0-9_][a-zA-Z0-9_.\-~:@]{0,127}$.`},

			{"filestring1", "str4", nil, ""},
			{"filestring2", "", nil, ""},
			{"fileint1", 456, nil, ""},
			{"fileint2", -456, nil, ""},
			{"fileint3", 0, nil, ""},
			{"filebool1", true, nil, ""},
			{"filebool2", false, nil, ""},
			{"filedec1", 456.5, nil, ""},
			{"filedec2", -456.5, nil, ""},
			{"filedec3", 457.0, nil, ""},
			{"filedec4", 0.0, nil, ""},
		}},
	}

	for _, test := range tests {
		// var entity *registry.Entity
		eField := reflect.ValueOf(test.Entity).Elem().FieldByName("Entity")
		if !eField.IsValid() {
			panic("help me")
		}
		// entity = eField.Addr().Interface().(*registry.Entity)
		setter := test.Entity

		for _, prop := range test.Props {
			t.Logf("Test: %s  val:%v", prop.Name, prop.Value)

			// Note that for Resources this will set them on the default Version
			xErr := setter.SetSave(prop.Name, prop.Value)
			if xErr != nil {
				// t.Logf("xerr: %s", xErr)

				// XEqual(t, "eType", xErr.Type,
				// Type2Error["invalid_attribute"].Type)
				// XEqual(t, "eSubject", xErr.Subject, "")
				if !strings.HasSuffix(xErr.GetTitle(), prop.ErrMsg) {
					t.Errorf("Exp: %s", prop.ErrMsg)
					t.Errorf("Got: %s", xErr.GetTitle())
					t.Errorf("Source: %s", xErr.Source)
					t.FailNow()
				}
			}
			if xErr == nil && prop.ErrMsg != "" {
				t.Logf("Test: %s  val:%v", prop.Name, prop.Value)
				t.Errorf("Setting (%q=%v) was supposed to fail:\nExp: %s",
					prop.Name, prop.Value, prop.ErrMsg)
				t.FailNow()
			}
			if xErr != nil {
				// entity.Refresh(FOR_WRITE)
			}
		}

		// entity.Refresh(FOR_WRITE) // and then re-get props from DB

		for _, prop := range test.Props {
			if prop.ErrMsg != "" {
				continue
			}
			got := setter.Get(prop.Name) // test.Entity.Get(prop.Name)
			expected := prop.ExpValue
			if expected == nil {
				expected = prop.Value
			}
			if !reflect.DeepEqual(got, expected) {
				// if got != expected
				t.Logf("%s  val: %v", prop.Name, prop.Value)
				t.Errorf("%T) %s: got %v(%T), expected %v(%T)\n",
					test.Entity, prop.Name, got, got, prop.Value, prop.Value)
				t.FailNow()
			}
		}
	}

	XCheckGet(t, reg, "?inline", `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestTypesBasic",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 8,
  "createdat": "2024-01-01T12:00:01Z",
  "modifiedat": "2024-01-01T12:00:02Z",
  "reganyarrayint": [
    null,
    null,
    5
  ],
  "reganyarrayobj": [
    -5,
    null,
    {
      "int1": 55,
      "myobj": {
        "int2": 555
      }
    }
  ],
  "reganyint": 123,
  "reganyobj": {
    "int": 345,
    "nestobj": {
      "int": 123
    },
    "str": "substr"
  },
  "reganystr": "mystr",
  "regarrayint": [
    1,
    2,
    3
  ],
  "regbool1": true,
  "regbool2": false,
  "regdec1": 123.5,
  "regdec2": -123.5,
  "regdec3": 124,
  "regdec4": 0,
  "regint1": 123,
  "regint2": -123,
  "regint3": 0,
  "regmapint": {
    "k1": 123,
    "k2": 234
  },
  "regmapstring": {
    "k1": "v1",
    "k2": "v2"
  },
  "regobj": {
    "objbool": true,
    "objint": 345,
    "objobj": {
      "ooint": 999
    },
    "objstr": "in1"
  },
  "regptr_group": "/dirs/d1",
  "regptr_res": "/dirs/d1/files/f2",
  "regptr_res_ver": "/dirs/d1/files/f2",
  "regptr_res_ver2": "/dirs/d1/files/f2/versions/v2",
  "regptr_ver": "/dirs/d1/files/f2/versions/v2",
  "regstring1": "str1",
  "regstring2": "",
  "regtime1": "2006-01-02T15:04:05Z",
  "reguint1": 0,
  "reguint2": 333,

  "dirs": {
    "d1": {
      "dirid": "d1",
      "self": "http://localhost:8181/dirs/d1",
      "xid": "/dirs/d1",
      "epoch": 2,
      "createdat": "2024-01-01T12:00:04Z",
      "modifiedat": "2024-01-01T12:00:02Z",
      "dirbool1": true,
      "dirbool2": false,
      "dirdec1": 234.5,
      "dirdec2": -234.5,
      "dirdec3": 235,
      "dirdec4": 0,
      "dirint1": 234,
      "dirint2": -234,
      "dirint3": 0,
      "dirstring1": "str2",
      "dirstring2": "",

      "files": {
        "f1": {
          "fileid": "f1",
          "versionid": "v1",
          "self": "http://localhost:8181/dirs/d1/files/f1$details",
          "xid": "/dirs/d1/files/f1",
          "epoch": 5,
          "isdefault": true,
          "createdat": "2024-01-01T12:00:04Z",
          "modifiedat": "2024-01-01T12:00:02Z",
          "ancestorid": "v1",
          "filebool1": true,
          "filebool2": false,
          "filedec1": 456.5,
          "filedec2": -456.5,
          "filedec3": 457,
          "filedec4": 0,
          "fileint1": 456,
          "fileint2": -456,
          "fileint3": 0,
          "filestring1": "str4",
          "filestring2": "",
          "xid1": "/dirs/d1/files/f1/meta",
          "xid2": "/dirs/d1/files/f1/versions",
          "xid3": "/dirs/d1/files/f1/versions/v1",
          "xidtype1": "/dirs/files/meta",
          "xidtype2": "/dirs/files/versions",

          "documenturl": "http://localhost:8181/dirs/d1/files/f1",

          "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",
          "meta": {
            "fileid": "f1",
            "self": "http://localhost:8181/dirs/d1/files/f1/meta",
            "xid": "/dirs/d1/files/f1/meta",
            "epoch": 1,
            "createdat": "2024-01-01T12:00:04Z",
            "modifiedat": "2024-01-01T12:00:04Z",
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
              "epoch": 5,
              "isdefault": true,
              "createdat": "2024-01-01T12:00:04Z",
              "modifiedat": "2024-01-01T12:00:02Z",
              "ancestorid": "v1",
              "filebool1": true,
              "filebool2": false,
              "filedec1": 456.5,
              "filedec2": -456.5,
              "filedec3": 457,
              "filedec4": 0,
              "fileint1": 456,
              "fileint2": -456,
              "fileint3": 0,
              "filestring1": "str4",
              "filestring2": "",
              "xid1": "/dirs/d1/files/f1/meta",
              "xid2": "/dirs/d1/files/f1/versions",
              "xid3": "/dirs/d1/files/f1/versions/v1",
              "xidtype1": "/dirs/files/meta",
              "xidtype2": "/dirs/files/versions",

              "documenturl": "http://localhost:8181/dirs/d1/files/f1/versions/v1"
            }
          },
          "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
          "versionscount": 1
        }
      },
      "filesurl": "http://localhost:8181/dirs/d1/files",
      "filescount": 1
    },
    "dir2": {
      "dirid": "dir2",
      "self": "http://localhost:8181/dirs/dir2",
      "xid": "/dirs/dir2",
      "epoch": 1,
      "createdat": "2024-01-01T12:00:04Z",
      "modifiedat": "2024-01-01T12:00:04Z",
      "diranyarray": [],
      "diranymap": {},
      "diranyobj": {},
      "dirarrayint": [],
      "dirmapint": {},
      "dirobj": {},

      "files": {},
      "filesurl": "http://localhost:8181/dirs/dir2/files",
      "filescount": 0
    }
  },
  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 2
}
`)

	// Clear everything
	XHTTP(t, reg, "PUT", "/", "{}", 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestTypesBasic",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 9,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z",

  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 2
}
`)

	reg.Refresh(FOR_WRITE)

	// Make sure deleting an array item from missing array is a no-op
	err = reg.SetSave("regarrayint[0]", nil)
	XCheck(t, err == nil, "set regarrayint[0]=nil: %s", err)
	XHTTP(t, reg, "GET", "/", "", 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestTypesBasic",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 10,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z",

  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 2
}
`)

	// Make sure deleting a map item from missing map is a no-op
	err = reg.SetSave("regmapstring.key", nil)
	XCheck(t, err == nil, "set regmapstring.key=nil: %s", err)
	XHTTP(t, reg, "GET", "/", "", 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestTypesBasic",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 10,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z",

  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 2
}
`)

	// Clear everything in group
	XHTTP(t, reg, "PUT", "/dirs/d1", `{}`, 200, `{
  "dirid": "d1",
  "self": "http://localhost:8181/dirs/d1",
  "xid": "/dirs/d1",
  "epoch": 3,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z",

  "filesurl": "http://localhost:8181/dirs/d1/files",
  "filescount": 1
}
`)

	dir.Refresh(FOR_WRITE)

	// Make sure deleting an array item from missing array is a no-op
	err = dir.SetSave("dirarrayint[0]", nil)
	XCheck(t, err == nil, "set dirarrayint[0]=nil: %s", err)
	XHTTP(t, reg, "GET", "/dirs/d1", "", 200, `{
  "dirid": "d1",
  "self": "http://localhost:8181/dirs/d1",
  "xid": "/dirs/d1",
  "epoch": 4,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z",

  "filesurl": "http://localhost:8181/dirs/d1/files",
  "filescount": 1
}
`)

	// Make sure deleting a map item from missing map is a no-op
	err = dir.SetSave("dirmapint.key", nil)
	XCheck(t, err == nil, "set dirmapint.key=nil: %s", err)
	XHTTP(t, reg, "GET", "/dirs/d1", "", 200, `{
  "dirid": "d1",
  "self": "http://localhost:8181/dirs/d1",
  "xid": "/dirs/d1",
  "epoch": 4,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z",

  "filesurl": "http://localhost:8181/dirs/d1/files",
  "filescount": 1
}
`)

	// Clear everything in resource
	XHTTP(t, reg, "PUT", "/dirs/d1/files/f1$details", `{}`, 200, `{
  "fileid": "f1",
  "versionid": "v1",
  "self": "http://localhost:8181/dirs/d1/files/f1$details",
  "xid": "/dirs/d1/files/f1",
  "epoch": 6,
  "isdefault": true,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z",
  "ancestorid": "v1",

  "documenturl": "http://localhost:8181/dirs/d1/files/f1",

  "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
  "versionscount": 1
}
`)

	file.Refresh(FOR_WRITE)

	// Make sure deleting a string field from a missing/cleared resource is a no-op
	err = file.SetSave("filestring1", nil)
	XCheck(t, err == nil, "set filestring1=nil: %s", err)
	XHTTP(t, reg, "GET", "/dirs/d1/files/f1$details", "", 200, `{
  "fileid": "f1",
  "versionid": "v1",
  "self": "http://localhost:8181/dirs/d1/files/f1$details",
  "xid": "/dirs/d1/files/f1",
  "epoch": 7,
  "isdefault": true,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z",
  "ancestorid": "v1",

  "documenturl": "http://localhost:8181/dirs/d1/files/f1",

  "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
  "versionscount": 1
}
`)

	ver.Refresh(FOR_WRITE)

	// Make sure deleting an integer field from a missing/cleared version is a no-op
	err = ver.SetSave("fileint1", nil)
	XCheck(t, err == nil, "set versionid=nil: %s", err)
	XHTTP(t, reg, "GET", "/dirs/d1/files/f1/versions/v1$details", "", 200, `{
  "fileid": "f1",
  "versionid": "v1",
  "self": "http://localhost:8181/dirs/d1/files/f1/versions/v1$details",
  "xid": "/dirs/d1/files/f1/versions/v1",
  "epoch": 8,
  "isdefault": true,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z",
  "ancestorid": "v1",

  "documenturl": "http://localhost:8181/dirs/d1/files/f1/versions/v1"
}
`)
}

func TestTypesWildcardBool(t *testing.T) {
	reg := NewRegistry("TestTypesWildcardBool")
	defer PassDeleteReg(t, reg)

	reg.Model.AddAttr("*", BOOLEAN)

	gm, err := reg.Model.AddGroupModel("dirs", "dir")
	XNoErr(t, err)
	_, err = gm.AddResourceModel("files", "file", 0, true, true)
	XNoErr(t, err)
	XNoErr(t, reg.Model.VerifyAndSave(true))

	dir, err := reg.AddGroup("dirs", "d1")
	XNoErr(t, err)
	_, err = dir.AddResource("files", "f1", "v1")
	XNoErr(t, err)

	err = reg.SetSave("bogus", "foo")
	XCheckErr(t, err, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#invalid_attribute",
  "title": "The attribute \"bogus\" for \"/\" is not valid: must be a boolean.",
  "subject": "/",
  "args": {
    "error_detail": "must be a boolean",
    "name": "bogus"
  },
  "source": "e4e59b8a76c4:registry:entity:2369"
}`)

	err = reg.SetSave("ext1", true)
	XCheck(t, err == nil, "set ext1: %s", err)
	reg.Refresh(FOR_WRITE)
	val := reg.Get("ext1")
	XCheck(t, val == true, "get ext1: %v", val)

	err = reg.SetSave("ext1", false)
	XCheck(t, err == nil, "set ext1-2: %s", err)
	reg.Refresh(FOR_WRITE)
	XCheck(t, reg.Get("ext1") == false, "get ext1-2: %v", val)
}

func TestTypesWildcardAny(t *testing.T) {
	reg := NewRegistry("TestTypesWildcardAny")
	defer PassDeleteReg(t, reg)

	reg.Model.AddAttr("*", ANY)
	XNoErr(t, reg.Model.VerifyAndSave(true))

	// Make sure we can set the same attr to two different types
	err := reg.SetSave("ext1", 5.5)
	XCheck(t, err == nil, "set ext1: %s", err)
	reg.Refresh(FOR_WRITE)
	val := reg.Get("ext1")
	XCheck(t, val == 5.5, "get ext1: %v", val)

	err = reg.SetSave("ext1", "foo")
	XCheck(t, err == nil, "set ext2: %s", err)
	reg.Refresh(FOR_WRITE)
	val = reg.Get("ext1")
	XCheck(t, val == "foo", "get ext2: %v", val)

	// Make sure we add one of a different type
	err = reg.SetSave("ext2", true)
	XCheck(t, err == nil, "set ext3 %s", err)
	reg.Refresh(FOR_WRITE)
	val = reg.Get("ext2")
	XCheck(t, val == true, "get ext3: %v", val)
}

func TestTypesWildcard2Layers(t *testing.T) {
	reg := NewRegistry("TestTypesWildcardAny")
	defer PassDeleteReg(t, reg)

	_, err := reg.Model.AddAttribute(&registry.Attribute{
		Name: "obj",
		Type: OBJECT,
		Attributes: map[string]*registry.Attribute{
			"map": {
				Name: "map",
				Type: MAP,
				Item: &registry.Item{Type: INTEGER},
			},
			"*": {
				Name: "*",
				Type: ANY,
			},
		},
	})
	XCheck(t, err == nil, "")
	XNoErr(t, reg.Model.VerifyAndSave(true))

	err = reg.SetSave("obj.map.k1", 5)
	XCheck(t, err == nil, "set foo.k1: %s", err)
	reg.Refresh(FOR_WRITE)
	val := reg.Get("obj.map.k1")
	XCheck(t, val == 5, "get foo.k1: %v", val)

	err = reg.SetSave("obj.map.foo.k1.k2", 5)
	XCheckErr(t, err, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#invalid_attribute",
  "title": "The attribute \"obj.map.foo\" for \"/\" is not valid: must be an integer.",
  "subject": "/",
  "args": {
    "error_detail": "must be an integer",
    "name": "obj.map.foo"
  },
  "source": "e4e59b8a76c4:registry:entity:2388"
}`)
	// reg.Refresh(FOR_WRITE) // clear bad data

	err = reg.SetSave("obj.myany.foo.k1.k2", 5)
	XCheck(t, err == nil, "set obj.myany.foo.k1.k2: %s", err)
	reg.Refresh(FOR_WRITE)
	val = reg.Get("obj.myany.foo.k1.k2")
	XCheck(t, val == 5, "set obj.myany.foo.k1.k2: %v", val)
	val = reg.Get("obj.myany.bogus.k1.k2")
	XCheck(t, val == nil, "set obj.myany.bogus.k1.k2: %v", val)

}

func TestTypesNameCharSet(t *testing.T) {
	reg := NewRegistry("TestTypesNameCharSet")
	defer PassDeleteReg(t, reg)

	_, err := reg.Model.AddAttribute(&registry.Attribute{
		Name: "obj1",
		Type: OBJECT,
		Attributes: map[string]*registry.Attribute{
			"attr1-": {
				Name: "attr1-",
				Type: STRING,
			},
		},
	})
	XCheckErr(t, err, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#invalid_attribute",
  "title": "The attribute \"attr1-\" for \"/model\" is not valid: \"attr1-\" in \"obj1\" must match: ^[a-z_][a-z_0-9]{0,62}$.",
  "subject": "/model",
  "args": {
    "error_detail": "\"attr1-\" in \"obj1\" must match: ^[a-z_][a-z_0-9]{0,62}$",
    "name": "attr1-"
  },
  "source": "e4e59b8a76c4:registry:shared_model:53,registry:shared_model:2834"
}`)

	_, err = reg.Model.AddAttribute(&registry.Attribute{
		Name:        "obj1",
		Type:        OBJECT,
		NameCharSet: "sTRICt", // weird casing
		Attributes: map[string]*registry.Attribute{
			"attr1-": {
				Name: "attr1-",
				Type: STRING,
			},
		},
	})
	XCheckErr(t, err, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#invalid_attribute",
  "title": "The attribute \"attr1-\" for \"/model\" is not valid: \"attr1-\" in \"obj1\" must match: ^[a-z_][a-z_0-9]{0,62}$.",
  "subject": "/model",
  "args": {
    "error_detail": "\"attr1-\" in \"obj1\" must match: ^[a-z_][a-z_0-9]{0,62}$",
    "name": "attr1-"
  },
  "source": "e4e59b8a76c4:registry:shared_model:53,registry:shared_model:2834"
}`)

	_, err = reg.Model.AddAttribute(&registry.Attribute{
		Name: "obj1",
		Type: OBJECT,
		Attributes: map[string]*registry.Attribute{
			"attr1": {
				Name: "attr1",
				Type: STRING,
				IfValues: registry.IfValues{
					"a1": &registry.IfValue{
						SiblingAttributes: registry.Attributes{
							"another-": &registry.Attribute{
								Name: "another-",
								Type: STRING,
							},
						},
					},
				},
			},
		},
	})
	XCheckErr(t, err, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#invalid_attribute",
  "title": "The attribute \"another-\" for \"/model\" is not valid: \"another-\" in \"obj1.attr1.ifvalues.a1\" must match: ^[a-z_][a-z_0-9]{0,62}$.",
  "subject": "/model",
  "args": {
    "error_detail": "\"another-\" in \"obj1.attr1.ifvalues.a1\" must match: ^[a-z_][a-z_0-9]{0,62}$",
    "name": "another-"
  },
  "source": "e4e59b8a76c4:registry:shared_model:53,registry:shared_model:2834"
}`)

	_, err = reg.Model.AddAttribute(&registry.Attribute{
		Name:        "obj1",
		Type:        OBJECT,
		NameCharSet: "extended",
		Attributes: map[string]*registry.Attribute{
			"attr space": {
				Name: "attr space",
				Type: STRING,
			},
		},
	})
	XCheckErr(t, err, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: map key name \"attr space\" in \"obj1\" must match: ^[a-z0-9][a-z0-9_.:\\-]{0,62}$.",
  "subject": "/model",
  "args": {
    "error_detail": "map key name \"attr space\" in \"obj1\" must match: ^[a-z0-9][a-z0-9_.:\\-]{0,62}$"
  },
  "source": "e4e59b8a76c4:registry:shared_model:65"
}`)

	_, err = reg.Model.AddAttribute(&registry.Attribute{
		Name: "astring",
		Type: STRING,
		IfValues: registry.IfValues{
			"a1": &registry.IfValue{
				SiblingAttributes: registry.Attributes{
					"bad-": &registry.Attribute{
						Type: STRING,
					},
				},
			},
		},
	})
	XCheckErr(t, err, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#invalid_attribute",
  "title": "The attribute \"bad-\" for \"/model\" is not valid: \"bad-\" in \"astring.ifvalues.a1\" must match: ^[a-z_][a-z_0-9]{0,62}$.",
  "subject": "/model",
  "args": {
    "error_detail": "\"bad-\" in \"astring.ifvalues.a1\" must match: ^[a-z_][a-z_0-9]{0,62}$",
    "name": "bad-"
  },
  "source": "e4e59b8a76c4:registry:shared_model:53,registry:shared_model:2834"
}`)

	_, err = reg.Model.AddAttribute(&registry.Attribute{
		Name: "astring",
		Type: OBJECT,
		Attributes: map[string]*registry.Attribute{
			"attr1": {
				Type: STRING,
				IfValues: registry.IfValues{
					"a1": &registry.IfValue{
						SiblingAttributes: registry.Attributes{
							"bad-": &registry.Attribute{
								Type: STRING,
							},
						},
					},
				},
			},
		},
	})
	XCheckErr(t, err, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#invalid_attribute",
  "title": "The attribute \"bad-\" for \"/model\" is not valid: \"bad-\" in \"astring.attr1.ifvalues.a1\" must match: ^[a-z_][a-z_0-9]{0,62}$.",
  "subject": "/model",
  "args": {
    "error_detail": "\"bad-\" in \"astring.attr1.ifvalues.a1\" must match: ^[a-z_][a-z_0-9]{0,62}$",
    "name": "bad-"
  },
  "source": "e4e59b8a76c4:registry:shared_model:53,registry:shared_model:2834"
}`)

	_, err = reg.Model.AddAttribute(&registry.Attribute{
		Name:        "astring",
		Type:        OBJECT,
		NameCharSet: "extended",
		Attributes: map[string]*registry.Attribute{
			"attr1": {
				Type: STRING,
				IfValues: registry.IfValues{
					"a1-": &registry.IfValue{
						SiblingAttributes: registry.Attributes{
							"good-": &registry.Attribute{
								Type: STRING,
							},
						},
					},
				},
			},
		},
	})
	XNoErr(t, err)

	_, err = reg.Model.AddAttribute(&registry.Attribute{
		Name:        "obj1",
		Type:        OBJECT,
		NameCharSet: "extended",
		Attributes: map[string]*registry.Attribute{
			"attr1-": {
				Name: "attr1-",
				Type: STRING,
				IfValues: registry.IfValues{
					"a1": &registry.IfValue{
						SiblingAttributes: registry.Attributes{
							"another-": &registry.Attribute{
								Name: "another-",
								Type: STRING,
							},
						},
					},
				},
			},
			"attr1-id": {
				Name: "attr1-id",
				Type: STRING,
			},
			"*": {
				Name: "*",
				Type: INTEGER,
			},
		},
	})
	XNoErr(t, err)
	XNoErr(t, reg.SaveModel(true))

	err = reg.SetSave("obj1.attr1-", "a1")
	XCheck(t, err == nil, "set foo.attr1-: %s", err)
	err = reg.SetSave("obj1.attr1-id", "a1-id")
	XCheck(t, err == nil, "set foo.attr1-id: %s", err)
	err = reg.SetSave("obj1.foo-bar", 5)
	XCheck(t, err == nil, "set foo.foo-bar: %s", err)

	reg.Refresh(FOR_WRITE)

	val := reg.Get("obj1.attr1-")
	XCheck(t, val == "a1", "set obj1.attr1-: %v", val)
	val = reg.Get("obj1.attr1-id")
	XCheck(t, val == "a1-id", "set obj1.attr1-id: %v", val)
	val = reg.Get("obj1.foo-bar")
	XCheck(t, val == 5, "set obj1.foo-bar: %v", val)

	XHTTP(t, reg, "GET", "/model", ``, 200, `{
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
    "astring": {
      "name": "astring",
      "type": "object",
      "namecharset": "extended",
      "attributes": {
        "attr1": {
          "name": "attr1",
          "type": "string",
          "ifvalues": {
            "a1-": {
              "siblingattributes": {
                "good-": {
                  "name": "good-",
                  "type": "string"
                }
              }
            }
          }
        }
      }
    },
    "obj1": {
      "name": "obj1",
      "type": "object",
      "namecharset": "extended",
      "attributes": {
        "attr1-": {
          "name": "attr1-",
          "type": "string",
          "ifvalues": {
            "a1": {
              "siblingattributes": {
                "another-": {
                  "name": "another-",
                  "type": "string"
                }
              }
            }
          }
        },
        "attr1-id": {
          "name": "attr1-id",
          "type": "string"
        },
        "*": {
          "name": "*",
          "type": "integer"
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

func TestTypesNameCharSet2(t *testing.T) {
	reg := NewRegistry("TestTypesNameCharSet2")
	defer PassDeleteReg(t, reg)

	// Test outside of ifvalue first - good
	src := `{
  "attributes": {
    "top": {
      "type": "array",
      "item": {
        "type": "object",
        "namecharset": "extended",
        "attributes": {
          "abc.def": {
            "type": "string"
          }
        }
      }
    }
  }
}
`
	XHTTP(t, reg, "PUT", "/modelsource", src, 200, src)

	// outside again, bad - missing "extended"
	src = `{
  "attributes": {
    "top": {
      "type": "array",
      "item": {
        "type": "object",
        "attributes": {
          "abc.def": {
            "type": "string"
          }
        }
      }
    }
  }
}
`
	XHTTP(t, reg, "PUT", "/modelsource", src, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#invalid_attribute",
  "title": "The attribute \"abc.def\" for \"/model\" is not valid: \"abc.def\" in \"top.item\" must match: ^[a-z_][a-z_0-9]{0,62}$.",
  "subject": "/model",
  "args": {
    "error_detail": "\"abc.def\" in \"top.item\" must match: ^[a-z_][a-z_0-9]{0,62}$",
    "name": "abc.def"
  },
  "txid": "eae16a134faf42c9",
  "source": "4e29b6b32118:registry:shared_model:48,registry:shared_model:3344"
}
`)

	// outside again, bad - missing "extended", using "strict"
	src = `{
  "attributes": {
    "top": {
      "type": "array",
      "item": {
        "type": "object",
        "namecharset": "strict",
        "attributes": {
          "abc.def": {
            "type": "string"
          }
        }
      }
    }
  }
}
`
	XHTTP(t, reg, "PUT", "/modelsource", src, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#invalid_attribute",
  "title": "The attribute \"abc.def\" for \"/model\" is not valid: \"abc.def\" in \"top.item\" must match: ^[a-z_][a-z_0-9]{0,62}$.",
  "subject": "/model",
  "args": {
    "error_detail": "\"abc.def\" in \"top.item\" must match: ^[a-z_][a-z_0-9]{0,62}$",
    "name": "abc.def"
  },
  "txid": "eae16a134faf42c9",
  "source": "4e29b6b32118:registry:shared_model:48,registry:shared_model:3344"
}
`)

	// test in ifvalues - good
	src = `{
  "attributes": {
    "name": {
      "type": "string",
      "ifvalues": {
        "hi": {
          "siblingattributes": {
            "arr": {
              "type": "array",
              "item": {
                "type": "object",
                "namecharset": "extended",
                "attributes": {
                  "xyz.zyx": {
                    "type": "string"
                  }
                }
              }
            }
          }
        }
      }
    }
  }
}
`
	XHTTP(t, reg, "PUT", "/modelsource", src, 200, src)

	// test in ifvalues - bad, missing 'extended', use 'strict'
	src = `{
  "attributes": {
    "name": {
      "type": "string",
      "ifvalues": {
        "hi": {
          "siblingattributes": {
            "arr": {
              "type": "array",
              "item": {
                "type": "object",
                "namecharset": "strict",
                "attributes": {
                  "xyz.zyx": {
                    "type": "string"
                  }
                }
              }
            }
          }
        }
      }
    }
  }
}
`
	XHTTP(t, reg, "PUT", "/modelsource", src, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#invalid_attribute",
  "title": "The attribute \"xyz.zyx\" for \"/model\" is not valid: \"xyz.zyx\" in \"name.ifvalues.hi.arr.item\" must match: ^[a-z_][a-z_0-9]{0,62}$.",
  "subject": "/model",
  "args": {
    "error_detail": "\"xyz.zyx\" in \"name.ifvalues.hi.arr.item\" must match: ^[a-z_][a-z_0-9]{0,62}$",
    "name": "xyz.zyx"
  },
  "txid": "def1d8d83ecb4783",
  "source": "4e29b6b32118:registry:shared_model:48,registry:shared_model:3344"
}
`)

	// test in ifvalues - bad, missing 'extended', missing
	src = `{
  "attributes": {
    "name": {
      "type": "string",
      "ifvalues": {
        "hi": {
          "siblingattributes": {
            "arr": {
              "type": "array",
              "item": {
                "type": "object",
                "attributes": {
                  "xyz.zyx": {
                    "type": "string"
                  }
                }
              }
            }
          }
        }
      }
    }
  }
}
`
	XHTTP(t, reg, "PUT", "/modelsource", src, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#invalid_attribute",
  "title": "The attribute \"xyz.zyx\" for \"/model\" is not valid: \"xyz.zyx\" in \"name.ifvalues.hi.arr.item\" must match: ^[a-z_][a-z_0-9]{0,62}$.",
  "subject": "/model",
  "args": {
    "error_detail": "\"xyz.zyx\" in \"name.ifvalues.hi.arr.item\" must match: ^[a-z_][a-z_0-9]{0,62}$",
    "name": "xyz.zyx"
  },
  "txid": "def1d8d83ecb4783",
  "source": "4e29b6b32118:registry:shared_model:48,registry:shared_model:3344"
}
`)

	// test both at the same time - good
	src = `{
  "attributes": {
    "top": {
      "type": "array",
      "item": {
        "type": "object",
        "namecharset": "extended",
        "attributes": {
          "abc.def": {
            "type": "string"
          },
          "*": {
            "type": "any"
          }
        }
      }
    },
    "name": {
      "type": "string",
      "ifvalues": {
        "hi": {
          "siblingattributes": {
            "arr": {
              "type": "array",
              "item": {
                "type": "object",
                "namecharset": "extended",
                "attributes": {
                  "xyz.zyx": {
                    "type": "string"
                  },
                  "*": {
                    "type": "any"
                  }
                }
              }
            }
          }
        }
      }
    }
  }
}
`
	XHTTP(t, reg, "PUT", "/modelsource", src, 200, src)

	// Now test run-time dat
	XHTTP(t, reg, "PUT", "/", `{
  "top": [ { "abc.def": "hi", "aaa.qqq": "123" } ],
  "name": "hi",
  "arr": [ {"xyz.zyx": "aa", "qqq.qwe": "321" } ]
}`, 200, `*`)

	// again - bad 'top'
	src = `{
  "attributes": {
    "top": {
      "type": "array",
      "item": {
        "type": "object",
        "attributes": {
          "*": {
            "type": "any"
          }
        }
      }
    },
    "name": {
      "type": "string",
      "ifvalues": {
        "hi": {
          "siblingattributes": {
            "arr": {
              "type": "array",
              "item": {
                "type": "object",
                "attributes": {
                  "*": {
                    "type": "any"
                  }
                }
              }
            }
          }
        }
      }
    }
  }
}
`
	XHTTP(t, reg, "PUT", "/", `{}`, 200, `*`) // delete all first
	XHTTP(t, reg, "PUT", "/modelsource", src, 200, src)

	// Now test run-time dat
	XHTTP(t, reg, "PUT", "/", `{
  "top": [ { "abc.def": "hi" } ]
}`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#invalid_attribute",
  "title": "The attribute \"abc.def\" for \"/\" is not valid: \"abc.def\" in \"top[0]\" must match: ^[a-z_][a-z_0-9]{0,62}$.",
  "subject": "/",
  "args": {
    "error_detail": "\"abc.def\" in \"top[0]\" must match: ^[a-z_][a-z_0-9]{0,62}$",
    "name": "abc.def"
  },
  "txid": "c54bd9f605ed412f",
  "source": "4e29b6b32118:registry:shared_model:48,registry:entity:3082"
}
`)

	XHTTP(t, reg, "PUT", "/", `{
  "name": "hi",
  "arr": [ { "abc.def": "hi" } ]
}`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#invalid_attribute",
  "title": "The attribute \"abc.def\" for \"/\" is not valid: \"abc.def\" in \"arr[0]\" must match: ^[a-z_][a-z_0-9]{0,62}$.",
  "subject": "/",
  "args": {
    "error_detail": "\"abc.def\" in \"arr[0]\" must match: ^[a-z_][a-z_0-9]{0,62}$",
    "name": "abc.def"
  },
  "txid": "c54bd9f605ed412f",
  "source": "4e29b6b32118:registry:shared_model:48,registry:entity:3082"
}
`)

}

func TestTypesBinary(t *testing.T) {
	reg := NewRegistry("TestTypesBinary")
	defer PassDeleteReg(t, reg)

	model := `{
  "attributes": {
    "regbin": {
      "type": "binary"
    },
    "regmapbin": {
      "type": "map",
      "item": {
        "type": "binary"
      }
    }
  },
  "groups": {
    "dirs": {
      "singular": "dir",
      "resources": {
        "files": {
          "singular": "file",
          "attributes": {
            "filebin": {
              "type": "binary"
            }
          }
        }
      }
    }
  }
}
`
	XHTTP(t, reg, "PUT", "/modelsource", model, 200, model)

	XHTTP(t, reg, "PATCH", "/", `{"regbin":"aGVsbG8="}`, 200, `{
  "specversion": "`+SPECVERSION+`4",
  "registryid": "TestTypesBinary",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 3,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z",
  "regbin": "aGVsbG8=",

  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 0
}
`)
	XHTTP(t, reg, "GET", "/?filter=regbin=aGVsbG8=", ``, 200, `{
  "specversion": "`+SPECVERSION+`4",
  "registryid": "TestTypesBinary",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 3,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z",
  "regbin": "aGVsbG8=",

  "dirsurl": "http://localhost:8181/dirs?filter=excludeall",
  "dirscount": 0
}
`)
	XHTTP(t, reg, "PATCH", "/", `{"regmapbin":{"k":"AA=="}}`, 200, `{
  "specversion": "`+SPECVERSION+`4",
  "registryid": "TestTypesBinary",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 4,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z",
  "regbin": "aGVsbG8=",
  "regmapbin": {
    "k": "AA=="
  },

  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 0
}
`)
	XHTTP(t, reg, "PATCH", "/", `{"regbin":""}`, 200, `{
  "specversion": "`+SPECVERSION+`4",
  "registryid": "TestTypesBinary",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 5,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z",
  "regbin": "",
  "regmapbin": {
    "k": "AA=="
  },

  "dirsurl": "http://localhost:8181/dirs",
  "dirscount": 0
}
`)

	XHTTP(t, reg, "PATCH", "/", `{"regbin":"hello!"}`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#invalid_attribute",
  "title": "The attribute \"regbin\" for \"/\" is not valid: is not valid base64: illegal base64 data at input byte 5.",
  "subject": "/",
  "args": {
    "error_detail": "is not valid base64: illegal base64 data at input byte 5",
    "name": "regbin"
  },
  "txid": "xxx",
  "source": "xxx"
}
`)
	XHTTP(t, reg, "PATCH", "/", `{"regbin":"aGVsbG8"}`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#invalid_attribute",
  "title": "The attribute \"regbin\" for \"/\" is not valid: is not valid base64: illegal base64 data at input byte 4.",
  "subject": "/",
  "args": {
    "error_detail": "is not valid base64: illegal base64 data at input byte 4",
    "name": "regbin"
  },
  "txid": "xxx",
  "source": "xxx"
}
`)
	XHTTP(t, reg, "PATCH", "/", `{"regbin":"aGVsbG9="}`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#invalid_attribute",
  "title": "The attribute \"regbin\" for \"/\" is not valid: is not valid base64: illegal base64 data at input byte 7.",
  "subject": "/",
  "args": {
    "error_detail": "is not valid base64: illegal base64 data at input byte 7",
    "name": "regbin"
  },
  "txid": "xxx",
  "source": "xxx"
}
`)
	XHTTP(t, reg, "PATCH", "/", `{"regbin":5}`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#invalid_attribute",
  "title": "The attribute \"regbin\" for \"/\" is not valid: must be a base64 encoded string.",
  "subject": "/",
  "args": {
    "error_detail": "must be a base64 encoded string",
    "name": "regbin"
  },
  "txid": "xxx",
  "source": "xxx"
}
`)
	XHTTP(t, reg, "PATCH", "/", `{"regmapbin":{"k":"!"}}`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#invalid_attribute",
  "title": "The attribute \"regmapbin.k\" for \"/\" is not valid: is not valid base64: illegal base64 data at input byte 0.",
  "subject": "/",
  "args": {
    "error_detail": "is not valid base64: illegal base64 data at input byte 0",
    "name": "regmapbin.k"
  },
  "txid": "xxx",
  "source": "xxx"
}
`)

	// Resource with both a binary attribute and a document
	XCheckHTTP(t, reg, &HTTPTest{
		Name:       "PUT res w/doc and binary attr",
		URL:        "/dirs/d1/files/f1",
		Method:     "PUT",
		ReqHeaders: []string{"xRegistry-filebin: AAEC/w=="},
		ReqBody:    "hello doc",
		Code:       201,
		ResHeaders: []string{
			"xRegistry-fileid: f1",
			"xRegistry-versionid: 1",
			"xRegistry-self: http://localhost:8181/dirs/d1/files/f1",
			"xRegistry-detailsurl: http://localhost:8181/dirs/d1/files/f1$details",
			"xRegistry-documenturl: http://localhost:8181/dirs/d1/files/f1",
			"xRegistry-xid: /dirs/d1/files/f1",
			"xRegistry-epoch: 1",
			"xRegistry-isdefault: true",
			"xRegistry-createdat: 2024-01-01T12:00:01Z",
			"xRegistry-modifiedat: 2024-01-01T12:00:01Z",
			"xRegistry-ancestorid: 1",
			"xRegistry-filebin: AAEC/w==",
			"xRegistry-metaurl: http://localhost:8181/dirs/d1/files/f1/meta",
			"xRegistry-versionsurl: http://localhost:8181/dirs/d1/files/f1/versions",
			"xRegistry-versionscount: 1",
			"Content-Location: http://localhost:8181/dirs/d1/files/f1/versions/1",
			"Content-Disposition: inline; filename=\"f1\"",
			"Location: http://localhost:8181/dirs/d1/files/f1",
			"xRegistry-txid: xxx",
		},
		ResBody: "hello doc",
	})

	XCheckHTTP(t, reg, &HTTPTest{
		Name:   "GET doc - binary attr is a header",
		URL:    "/dirs/d1/files/f1",
		Method: "GET",
		Code:   200,
		ResHeaders: []string{
			"xRegistry-fileid: f1",
			"xRegistry-versionid: 1",
			"xRegistry-self: http://localhost:8181/dirs/d1/files/f1",
			"xRegistry-detailsurl: http://localhost:8181/dirs/d1/files/f1$details",
			"xRegistry-documenturl: http://localhost:8181/dirs/d1/files/f1",
			"xRegistry-xid: /dirs/d1/files/f1",
			"xRegistry-epoch: 1",
			"xRegistry-isdefault: true",
			"xRegistry-createdat: 2024-01-01T12:00:01Z",
			"xRegistry-modifiedat: 2024-01-01T12:00:01Z",
			"xRegistry-ancestorid: 1",
			"xRegistry-filebin: AAEC/w==",
			"xRegistry-metaurl: http://localhost:8181/dirs/d1/files/f1/meta",
			"xRegistry-versionsurl: http://localhost:8181/dirs/d1/files/f1/versions",
			"xRegistry-versionscount: 1",
			"Content-Location: http://localhost:8181/dirs/d1/files/f1/versions/1",
			"Content-Disposition: inline; filename=\"f1\"",
			"xRegistry-txid: xxx",
		},
		ResBody: "hello doc",
	})

	XHTTP(t, reg, "GET", "/dirs/d1/files/f1$details", ``, 200, `{
  "fileid": "f1",
  "versionid": "1",
  "self": "http://localhost:8181/dirs/d1/files/f1$details",
  "xid": "/dirs/d1/files/f1",
  "epoch": 1,
  "isdefault": true,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:01Z",
  "ancestorid": "1",
  "filebin": "AAEC/w==",

  "documenturl": "http://localhost:8181/dirs/d1/files/f1",

  "metaurl": "http://localhost:8181/dirs/d1/files/f1/meta",

  "versionsurl": "http://localhost:8181/dirs/d1/files/f1/versions",
  "versionscount": 1
}
`)

	// Now try to change the model to have bad enum/default values
	XHTTP(t, reg, "PUT", "/modelsource", `{
  "attributes": {
    "regbin": {
      "type": "binary",
      "enum": [ "aGVsbG8=", "not base64!" ]
    }
  }
}`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: \"regbin\" enum value \"not base64!\" must be of type \"binary\".",
  "subject": "/model",
  "args": {
    "error_detail": "\"regbin\" enum value \"not base64!\" must be of type \"binary\""
  },
  "txid": "xxx",
  "source": "xxx"
}
`)

	XHTTP(t, reg, "PUT", "/modelsource", `{
  "attributes": {
    "regbin": {
      "type": "binary",
      "required": true,
      "default": "aGVsbG9="
    }
  }
}`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: \"regbin\" \"default\" value must be of type \"binary\".",
  "subject": "/model",
  "args": {
    "error_detail": "\"regbin\" \"default\" value must be of type \"binary\""
  },
  "txid": "xxx",
  "source": "xxx"
}
`)
	// The failed updates must not have changed the model
	XHTTP(t, reg, "GET", "/modelsource", ``, 200, model)
}

func TestTypesBinaryModel(t *testing.T) {
	reg := NewRegistry("TestTypesBinaryModel")
	defer PassDeleteReg(t, reg)

	XHTTP(t, reg, "PUT", "/modelsource", `{
  "attributes": {
    "bin": {
      "type": "binary",
      "enum": [ "aGVsbG8=", "bad!" ]
    }
  }
}`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: \"bin\" enum value \"bad!\" must be of type \"binary\".",
  "subject": "/model",
  "args": {
    "error_detail": "\"bin\" enum value \"bad!\" must be of type \"binary\""
  },
  "txid": "xxx",
  "source": "xxx"
}
`)

	XHTTP(t, reg, "PUT", "/modelsource", `{
  "attributes": {
    "bin": {
      "type": "binary",
      "required": true,
      "default": "aGVsbG8"
    }
  }
}`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: \"bin\" \"default\" value must be of type \"binary\".",
  "subject": "/model",
  "args": {
    "error_detail": "\"bin\" \"default\" value must be of type \"binary\""
  },
  "txid": "xxx",
  "source": "xxx"
}
`)

	XHTTP(t, reg, "PUT", "/modelsource", `{
  "attributes": {
    "bin": {
      "type": "map",
      "item": {
        "type": "binary",
        "enum": [ "AA==", "AA" ]
      }
    }
  }
}`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#model_error",
  "title": "There was an error in the model definition provided: \"bin.item\" enum value \"AA\" must be of type \"binary\".",
  "subject": "/model",
  "args": {
    "error_detail": "\"bin.item\" enum value \"AA\" must be of type \"binary\""
  },
  "txid": "xxx",
  "source": "xxx"
}
`)

	model := `{
  "attributes": {
    "bin": {
      "type": "binary",
      "enum": [
        "aGVsbG8=",
        "AA=="
      ],
      "strict": true,
      "default": "aGVsbG8=",
      "required": true
    }
  }
}
`
	XHTTP(t, reg, "PUT", "/modelsource", model, 200, `{
  "attributes": {
    "bin": {
      "type": "binary",
      "enum": [
        "aGVsbG8=",
        "AA=="
      ],
      "strict": true,
      "default": "aGVsbG8=",
      "required": true
    }
  }
}
`)

	// Default is applied when the attribute isn't specified
	XHTTP(t, reg, "GET", "/", ``, 200, `{
  "specversion": "`+SPECVERSION+`",
  "registryid": "TestTypesBinaryModel",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 2,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z",
  "bin": "aGVsbG8="
}
`)

	// Value in the enum
	XHTTP(t, reg, "PATCH", "/", `{"bin":"AA=="}`, 200, `{
  "specversion": "`+SPECVERSION+`4",
  "registryid": "TestTypesBinaryModel",
  "self": "http://localhost:8181/",
  "xid": "/",
  "epoch": 3,
  "createdat": "YYYY-MM-DDTHH:MM:01Z",
  "modifiedat": "YYYY-MM-DDTHH:MM:02Z",
  "bin": "AA=="
}
`)

	// Valid base64 but not in the enum
	XHTTP(t, reg, "PATCH", "/", `{"bin":"AAEC/w=="}`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#invalid_attribute",
  "title": "The attribute \"bin\" for \"/\" is not valid: value (AAEC/w==) must be one of the enum values: aGVsbG8=, AA==.",
  "subject": "/",
  "args": {
    "error_detail": "value (AAEC/w==) must be one of the enum values: aGVsbG8=, AA==",
    "name": "bin"
  },
  "txid": "xxx",
  "source": "xxx"
}
`)

	// Not base64
	XHTTP(t, reg, "PATCH", "/", `{"bin":"nope!"}`, 400, `{
  "type": "https://github.com/xregistry/spec/blob/main/core/spec.md#invalid_attribute",
  "title": "The attribute \"bin\" for \"/\" is not valid: is not valid base64: illegal base64 data at input byte 4.",
  "subject": "/",
  "args": {
    "error_detail": "is not valid base64: illegal base64 data at input byte 4",
    "name": "bin"
  },
  "txid": "xxx",
  "source": "xxx"
}
`)
}
