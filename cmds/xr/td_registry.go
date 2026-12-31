package main

import (
	"net/url"
	"regexp"

	. "github.com/xregistry/server/common"
	"github.com/xregistry/server/registry"
)

func (ctests *CTests) Sniff(td *TD) {
	reg := td.GetRegistry()
	td.Log("Server URL: %s", reg.GetServerURL())

	td.HTTPGetJSON("/")
}

func (ctests *CTests) Model(td *TD) {
	td.DependsOn(ctests.Sniff)
	reg := td.GetRegistry()

	res := td.HTTPGetJSON("/model")
	if res == nil {
		return
	}

	nTD := td.NewTD("Parsing model MUST work")
	model, xErr := registry.ParseModel(res.Body, (*registry.Registry)(reg))
	nTD.NoErrorStop(xErr)

	nTD = td.NewTD("Verifying model MUST work")
	nTD.NoError(model.Verify())
}

func (ctests *CTests) Capabilities(td *TD) {
	// td.DependsOn(ctests.Model)
	reg := td.GetRegistry()

	nTD := td.NewTD("Retrieving capabilities")
	_, xErr := (*registry.Registry)(reg).GetCapabilities()
	nTD.NoError(xErr)

	if reg.Capabilities == nil {
		td.Msg("No capabilities found - skipping")
		td.Skip()
		return
	}

	td.Must(reg.Capabilities.IsAvailable("capabilities"),
		"capabilities.available MUST include \"capabilities\"")
	td.Must(reg.Capabilities.IsAvailable("entities"),
		"capabilities.available MUST include \"entities\"")
	td.Must(reg.Capabilities.IsAvailable("model"),
		"capabilities.available MUST include \"model\"")
	td.Must(!reg.Capabilities.IsAvailableMutable("model"),
		"capabilities.available.entities MUST NOT be \"mutable\"")

	// If capabilities is 'available' then it must be available via both
	// the /capabilities API and /?inline=capabilities API, if ?inline is
	// supported

	// Load from /capabilities first
	res1 := td.HTTPGetJSON("/capabilities")
	if res1 == nil {
		return
	}

	nTD = td.NewTD("Parsing capabilities MUST work")
	_, xErr = ParseCapabilities(res1.Body)
	nTD.NoError(xErr)

	// Load from / and make sure 'capabilities' isn't there w/o ?inline
	res2 := td.HTTPGetJSON("/")
	if res2 == nil {
		return
	}
	_, ok := td.GetObjProp(res2.JSON, "capabilities")
	td.MustEqual(ok, false, "'GET /' MUST NOT include 'capabilities' attribute")

	// If ?inline is supported then make sure it's the same capabilities
	// td.Msg("Testing ?inline=capabilities")
	nTD = td.NewTD("Testing ?inline=capabilities")
	if reg.Capabilities.FlagEnabled("inline") {
		// Load from / and look for "capabilities" attribute
		inlineRes := nTD.HTTPGetJSON("/?inline=capabilities")
		if inlineRes == nil {
			return
		}

		nTD.ObjMustExist(inlineRes.JSON, "capabilities")

		// Both capabilities MUST be the same JSON
		// We may need to do a sorted-json-diff instead at some point
		// res1.JSON["foo"] = "foo"
		nTD.ObjReqMustEq(inlineRes.JSON, "capabilities", res1.JSON,
			"/capabilities MUST = ?inline=capabilities")
	} else {
		nTD.Msg("?inline not supported")
		nTD.Skip()
	}

	nTD = td.NewTD("Parsing Capabilities MUST work")
	_, xErr = ParseCapabilities(res1.Body) // caps, xErr := ...
	nTD.NoError(xErr)

	// if td.Config.Capabilities == nil {
	// td.Config.Capabilities = caps
	// }

	// if xErr == nil {
	// td.Config.Capabilities = caps
	// }

	// Can't validate when on the client
	// nTD = td.NewTD("Capabilities MUST validate")
	// nTD.NoError(caps.Validate(), "Capabilities MUST validate")
}

func (ctests *CTests) Registry(td *TD) {
	td.DependsOn(ctests.Model)
	td.DependsOn(ctests.Capabilities)
	reg := td.GetRegistry()

	// Get the root so we can check its attributes
	res := td.HTTPGetJSON("/")
	if res == nil {
		return
	}

	td.Log("Root: %s", string(res.Body))
	td.ObjReqMustGt(res.JSON, "specversion", "1.0")
	td.ObjReqMustNe(res.JSON, "registryid", "")
	td.ObjReqMustNe(res.JSON, "self", "")
	reg.SetStuff("self", MustString(res.JSON["self"]))

	_, xErr := (*registry.Registry)(reg).GetCapabilities()
	td.NoErrorStop(xErr, "Retrieving capabilities MUST work")

	if reg.Capabilities == nil {
		td.Skip("\"shortself\" - Capabilities not available")
	} else {
		if reg.Capabilities.ShortSelf {
			td.ObjReqMustNe(res.JSON, "shortself", "")
		} else {
			td.ObjMustNotExist(res.JSON, "shortself")
		}
	}

	td.ObjReqMustEq(res.JSON, "xid", "/")
	td.ObjReqMustGe(res.JSON, "epoch", 0)
	td.ObjMayExist(res.JSON, "name", "")
	td.ObjMayExist(res.JSON, "description", "")
	td.ObjMayExist(res.JSON, "documentation", "")
	td.ObjOptMustNe(res.JSON, "icon", "")
	td.ObjMayExist(res.JSON, "labels")
	td.ObjReqMustEq(res.JSON, "createdat", "ts")
	td.ObjReqMustEq(res.JSON, "modifiedat", "ts")

	td.ObjMustNotExist(res.JSON, "capabilities")
	td.ObjMustNotExist(res.JSON, "model")
	td.ObjMustNotExist(res.JSON, "modelsource")

	self := res.JSON["self"].(string)

	_, xErr = (*registry.Registry)(reg).GetModel()
	td.NoErrorStop(xErr, "Retrieving the model MUST work")

	for _, name := range SortedKeys(reg.Model.Groups) {
		gm := reg.Model.Groups[name]
		td.ObjMustExist(res.JSON, gm.Plural+"count", 0)
		td.ObjReqMustEq(res.JSON, gm.Plural+"url", MakeURL(self, gm.Plural))
	}
}

var reSingularID = regexp.MustCompile(`^[a-zA-Z0-9_][a-zA-Z0-9-\._~:@]{0,127}$`)

func (ctests *CTests) Groups(td *TD) {
	td.DependsOn(ctests.Model)
	td.DependsOn(ctests.Capabilities)
	td.DependsOn(ctests.Registry) // sets the registry's "self" for URL checks
	reg := td.GetRegistry()

	_, xErr := (*registry.Registry)(reg).GetModel()
	td.NoErrorStop(xErr, "Retrieving the model MUST work")

	if len(reg.Model.Groups) == 0 {
		td.Msg("No Group Types defined - skipping")
		td.Skip()
		return
	}

	groupPaths := map[string]string{}

	for _, groupType := range SortedKeys(reg.Model.Groups) {
		gm := reg.Model.Groups[groupType]
		gmPath := "/" + gm.Plural
		gmRes := td.HTTPGetJSON(gmPath)
		if gmRes == nil {
			continue
		}

		nTD := td.NewTD("GroupType: %s", groupType)
		nTD.Log(gmPath + ":" + ToJSON(gmRes.JSON))

		if len(gmRes.JSON) == 0 {
			nTD.Msg("No Group instances defined - skipping")
			nTD.Skip()
			continue
		}

		for _, id := range SortedKeys(gmRes.JSON) {
			v := gmRes.JSON[id]
			nTD.Must(reSingularID.MatchString(id), "%q MUST match %q", id,
				reSingularID)
			nTD.Must(!IsNil(v), "Value of %q MUST NOT be nil", id)

			gTD := nTD.NewTD("Group: %s", id)
			gPath := gmPath + "/" + id

			gRes := gTD.HTTPGetJSON(gPath)
			if gRes == nil {
				continue
			}

			gTD.ObjReqMustEq(gRes.JSON, gm.Singular+"id", id)
			gTD.ObjReqMustEq(gRes.JSON, "self",
				MakeURL(reg.GetStuffAsString("self"),
					gm.Plural, MustString(gRes.JSON[gm.Singular+"id"])))
			gTD.ObjReqMustEq(gRes.JSON, "xid",
				MakeURL("/", gm.Plural,
					MustString(gRes.JSON[gm.Singular+"id"])))
			gTD.ObjReqMustGe(gRes.JSON, "epoch", 0)
			gTD.ObjMayExist(gRes.JSON, "name", "")
			gTD.ObjMayExist(gRes.JSON, "description", "")
			gTD.ObjMayExist(gRes.JSON, "documentation", "")
			gTD.ObjOptMustNe(gRes.JSON, "icon", "")
			gTD.ObjMayExist(gRes.JSON, "labels")
			gTD.ObjReqMustEq(gRes.JSON, "createdat", "ts")
			gTD.ObjReqMustEq(gRes.JSON, "modifiedat", "ts")

			groupPaths[groupType] = gPath
			break
		}
	}

	reg.SetStuff("groupPaths", groupPaths)
}

func (ctests *CTests) Filter(td *TD) {
	td.DependsOn(ctests.Capabilities)
	reg := td.GetRegistry()

	if reg.Capabilities == nil {
		td.Msg("No capabilities found - skipping")
		td.Skip()
		return
	}

	if !reg.Capabilities.FlagEnabled("filter") {
		td.Msg("?filter not supported - skipping")
		td.Skip()
		return
	}

	td.DependsOn(ctests.Groups)

	groupPathsAny, ok := reg.GetStuff("groupPaths")
	if !ok {
		td.Msg("No eligible Group Types found - skipping")
		td.Skip()
		return
	}
	groupPaths, ok := groupPathsAny.(map[string]string)
	PanicIf(!ok, "reg.stuff.groupPaths != map[string]string")

	if len(groupPaths) == 0 {
		td.Msg("No eligible Group Types found - skipping")
		td.Skip()
		return
	}

	xid, err := ParseXid(groupPaths[SortedKeys(groupPaths)[0]])
	PanicIf(err != nil, "reg.stuff.groupPaths has an invalid XID: %s", err)

	gm := reg.Model.Groups[xid.Group]
	filterAttr := gm.Singular + "id"
	collectionPath := "/" + xid.Group
	matchID := xid.GroupID
	if matchID == "null" {
		matchID = "NULL"
	}

	matchPath := collectionPath + "?filter=" + filterAttr + "=" +
		url.QueryEscape(matchID)
	matchRes := td.HTTPGetJSON(matchPath)
	if matchRes != nil {
		td.MustEqual([]string{xid.GroupID}, SortedKeys(matchRes.JSON),
			"'GET %s' MUST return exactly Group %q", matchPath, xid.GroupID)
		td.Must(!IsNil(matchRes.JSON[xid.GroupID]),
			"'GET %s' Group %q MUST NOT be nil", matchPath, xid.GroupID)
	}

	absentPath := collectionPath + "?filter=" + filterAttr + "=null"
	absentRes := td.HTTPGetJSON(absentPath)
	if absentRes != nil {
		td.MustEqual(0, len(absentRes.JSON),
			"'GET %s' MUST return an empty collection", absentPath)
	}
}

func (ctests *CTests) Resources(td *TD) {
	td.DependsOn(ctests.Groups)
	reg := td.GetRegistry()

	groupPathsAny, ok := reg.GetStuff("groupPaths")
	if !ok {
		td.Msg("No eligible Group Types found - skipping")
		td.Skip()
		return
	}
	groupPaths, ok := groupPathsAny.(map[string]string)
	PanicIf(!ok, "reg.stuff.groupPaths(%v) != map[string]string", groupPathsAny)

	if len(groupPaths) == 0 {
		td.Msg("No eligible Group Types found - skipping")
		td.Skip()
		return
	}

	typesWithData := 0
	for _, groupType := range SortedKeys(groupPaths) {
		groupPath := groupPaths[groupType]
		gm := reg.Model.Groups[groupType]

		gTD := td.NewTD("Group Type: %s", groupType)

		if len(gm.Resources) == 0 {
			gTD.Msg("No Resource Types defined - skipping")
			gTD.Skip()
			continue
		}

		for _, k := range SortedKeys(gm.Resources) {
			rm := gm.Resources[k]

			rtTD := gTD.NewTD("Resource Type: %s", rm.Plural)

			rPath := groupPath + "/" + rm.Plural
			rmRes := rtTD.HTTPGetJSON(rPath)
			if rmRes == nil {
				continue
			}

			rtTD.Log(rPath + ":" + ToJSON(rmRes.JSON))

			if len(rmRes.JSON) == 0 {
				rtTD.Msg("No Resource instances defined - skipping")
				rtTD.Skip()
				continue
			}

			typesWithData++
			for _, k := range SortedKeys(rmRes.JSON) {
				v := rmRes.JSON[k]
				rtTD.Must(reSingularID.MatchString(k), "%q MUST match %q", k,
					reSingularID)
				rtTD.Must(!IsNil(v), "Value of %q MUST NOT be nil", k)

				rTD := rtTD.NewTD("Resource: %s", k)
				// TODO conditional $details - check xReg http headers
				rPath := rPath + "/" + k + "$details"

				rRes := rTD.HTTPGetJSON(rPath)
				if rRes == nil {
					break
				}

				rTD.ObjReqMustEq(rRes.JSON, rm.Singular+"id", k)
				// Conditional $details
				rTD.ObjReqMustGe(rRes.JSON, "self",
					MakeURL(reg.GetStuffAsString("self"),
						groupPath, rm.Plural,
						MustString(rRes.JSON[rm.Singular+"id"])))
				rTD.ObjReqMustEq(rRes.JSON, "xid",
					MakeURL(groupPath, rm.Plural,
						MustString(rRes.JSON[rm.Singular+"id"])))
				rTD.ObjReqMustGe(rRes.JSON, "epoch", 0)
				rTD.ObjMayExist(rRes.JSON, "name", "")
				rTD.ObjMayExist(rRes.JSON, "description", "")
				rTD.ObjMayExist(rRes.JSON, "documentation", "")
				rTD.ObjOptMustNe(rRes.JSON, "icon", "")
				rTD.ObjMayExist(rRes.JSON, "labels")
				rTD.ObjReqMustEq(rRes.JSON, "createdat", "ts")
				rTD.ObjReqMustEq(rRes.JSON, "modifiedat", "ts")

				// Stop after one
				break
			}
		}
	}

	if typesWithData == 0 {
		td.Msg("No instances found - skipping")
		td.Skip()
	}
}
