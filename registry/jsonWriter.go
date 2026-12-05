package registry

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path"
	"strings"

	log "github.com/duglin/dlog"
	. "github.com/xregistry/server/common"
)

type JsonWriter struct {
	info        *RequestInfo
	writer      io.Writer
	Indent      string
	collXIDs    map[int]string   // [eType] XID path+/ to the root of Colls
	unusedColls map[int][]string // [eType][remaining coll names on this eType]

	iter    EntityIterator // results of DB query
	Entity  *Entity        // Current row in the DB results
	HasData bool

	// Save the defaultVersionID as we serialize the Versions collection
	seenDefaultVid string

	// we sometimes need to force an entity to be next, LIFO order
	cachedEntities [](*Entity)

	// Did we already add a space? (blank line)
	didCapModelSpace bool
}

func NewJsonWriter(info *RequestInfo, writer io.Writer, iter EntityIterator) *JsonWriter {
	return &JsonWriter{
		info:        info,
		writer:      writer,
		Indent:      "",
		collXIDs:    map[int]string{},
		unusedColls: map[int][]string{},
		iter:        iter,
		HasData:     false,
	}
}

func (jw *JsonWriter) Print(str string) {
	fmt.Fprint(jw.writer, str)
	jw.HasData = true
}

func (jw *JsonWriter) Printf(format string, args ...any) {
	fmt.Fprintf(jw.writer, format, args...)
	jw.HasData = true
}

func (jw *JsonWriter) OptPrintf(format string, args ...any) {
	if len(args) == 0 || args[len(args)-1].(string) != "" {
		jw.Printf(format, args...)
	}
}

func (jw *JsonWriter) doIndent() {
	jw.Indent += "  "
}

func (jw *JsonWriter) Outdent() {
	if l := len(jw.Indent); l > 1 {
		jw.Indent = jw.Indent[:l-2]
	} else {
		panic("Outdent!!!")
	}
}

func (jw *JsonWriter) NextEntity() (*Entity, *XRError) {
	// If we have a cached entity, return it instead
	var next *Entity
	var xErr *XRError

	if next = jw.Pop(); next == nil && jw.iter != nil {
		next, xErr = jw.iter.Next()
	}
	jw.Entity = next
	return jw.Entity, xErr
}

func (jw *JsonWriter) Push(e *Entity) {
	jw.cachedEntities = append([](*Entity){e}, jw.cachedEntities...)
}

func (jw *JsonWriter) Pop() *Entity {
	if len(jw.cachedEntities) == 0 {
		return nil
	}
	next := jw.cachedEntities[0]
	jw.cachedEntities = jw.cachedEntities[1:]
	return next
}

// This is called WriteCollectionHeaders because it doesn't just write
// the collection, it also writes the COLLECTIONSurl and COLLECTIONscount
// headers/attributes.
// WriteCollection will do the actual processing of the entities in there.
//
// Order note: the nested <COLLECTION>url's filter string (see
// FiltersRelativeToAbstractMasked in info.go) depends on the BIT_OR'd
// mask of all of this collection's direct children, and that's only
// fully known once we've finished walking them (either by writing them
// out, if inlined, or by skip-counting them, if not). So COLLECTIONurl/
// COLLECTIONcount are written AFTER the collection body (if any) -
// there's no need to buffer/peek ahead at all, since the walk we need
// to do anyway (to write the body, or to just count) already visits
// every direct child exactly once, in order.
func (jw *JsonWriter) WriteCollectionHeader(extra string) (string, *XRError) {
	myPlural := jw.Entity.Plural
	myAbstract := jw.Entity.Abstract
	baseURL := ""

	inlineCollection := jw.info.ShouldInline(jw.Entity.Abstract)
	docViewInline := jw.info.DoDocView() && inlineCollection

	if docViewInline {
		// remove GET's base path
		p := path.Dir(jw.Entity.XID)
		p = p[1+len(jw.info.Root):]
		if len(p) == 0 || p[0] != '/' {
			p = "/" + p
		}
		baseURL = DOCVIEW_BASE + JSONPointerEscape(p)
	} else {
		baseURL = jw.info.BaseURL + path.Dir(jw.Entity.XID)
	}

	count := 0
	mask := uint64(0)
	maskOK := false
	var xErr *XRError

	if inlineCollection {
		jw.Printf("%s\n%s%q: ", extra, jw.Indent, jw.Entity.Plural)
		count, mask, maskOK, xErr = jw.WriteCollection()
		if xErr != nil {
			return "", xErr
		}
		extra = ","
	} else {
		// If we're not inlining this collection then just skip over any
		// Entities in the result that are children, but count them (and
		// accumulate their filter-arm mask, if filtering) so we can still
		// show the correct PLURALurl/PLURALcount attributes.
		loopAbstract := "-"
		loopPlural := ""

		for jw.Entity != nil {
			if loopAbstract == "-" {
				loopAbstract = jw.Entity.Abstract
				loopPlural = jw.Entity.Plural
			}

			if strings.HasPrefix(jw.Entity.Abstract, loopAbstract+string(DB_IN)) {
				// Skip descendants that are not immediate children
				if _, xErr = jw.NextEntity(); xErr != nil {
					return "", xErr
				}
				continue
			}

			if strings.HasPrefix(loopAbstract, jw.Entity.Abstract+string(DB_IN)) ||
				jw.Entity.Plural != loopPlural {
				// Stop on a new parent or a new sibling collection
				break
			}

			if len(jw.info.Filters) != 0 {
				if val, ok := jw.Entity.GetStuff("filterMask"); ok {
					mask |= val.(uint64)
					maskOK = true
				}
			}

			if _, xErr = jw.NextEntity(); xErr != nil {
				return "", xErr
			}

			count++
		}
	}

	filterString := ""
	if len(jw.info.Filters) != 0 && !docViewInline {
		filterString = jw.info.FiltersRelativeToAbstractMasked(
			myAbstract, mask, maskOK)
	}

	if !jw.info.HasFlag("bare") {
		jw.Printf("%s\n%s\"%surl\": %q,\n", extra, jw.Indent, myPlural,
			baseURL+filterString)
		jw.Printf("%s\"%scount\": %d", jw.Indent, myPlural, count)
		extra = ","
	}

	return extra, nil
}

// WriteCollection writes out the "{ ...entities... }" body of a
// collection and, since it's already walking each direct child anyway,
// also accumulates (BIT_OR) each direct child's own "filterMask" (see
// GenerateFilterCTE in registry.go) into a single mask for the whole
// collection - so the caller can compute the correct nested
// <COLLECTION>url filter string without any separate look-ahead/peek
// pass. maskOK is true iff at least one child had a mask available
// (i.e. filtering is in play).
func (jw *JsonWriter) WriteCollection() (int, uint64, bool, *XRError) {
	jw.Printf("{")
	jw.doIndent()

	extra := ""
	myAbstract := "-"
	myPlural := ""
	count := 0
	mask := uint64(0)
	maskOK := false

	for jw.Entity != nil {
		if myAbstract == "-" {
			myAbstract = jw.Entity.Abstract
			myPlural = jw.Entity.Plural
		}

		if strings.HasPrefix(jw.Entity.Abstract, myAbstract+string(DB_IN)) {
			// Process a child
			if _, xErr := jw.NextEntity(); xErr != nil {
				return count, mask, maskOK, xErr
			}
			continue
		}

		if strings.HasPrefix(myAbstract, jw.Entity.Abstract+string(DB_IN)) ||
			jw.Entity.Plural != myPlural {
			// Stop on a new parent or a new sibling collection
			break
		}

		if jw.Entity.Type == ENTITY_VERSION && jw.Entity.Object["isdefault"] == true {
			jw.seenDefaultVid = jw.Entity.UID
		}

		if len(jw.info.Filters) != 0 {
			if val, ok := jw.Entity.GetStuff("filterMask"); ok {
				mask |= val.(uint64)
				maskOK = true
			}
		}

		jw.Printf("%s\n%s%q: ", extra, jw.Indent, jw.Entity.UID)
		if xErr := jw.WriteEntity(); xErr != nil {
			return count, mask, maskOK, xErr
		}

		count++
		extra = ","
	}

	jw.Outdent()
	if extra != "" {
		jw.Printf("\n%s", jw.Indent)
	}
	jw.Print("}")

	return count, mask, maskOK, nil
}

func (jw *JsonWriter) WriteEntity() *XRError {
	if log.IsFuncVerbose() {
		log.Printf("tx: %s WriteEntity: %v", jw.info.UUID, jw.Entity)
	}

	if jw.Entity == nil {
		jw.Printf("{}")
		return nil
	}

	// Is this entity a Resource and does it have a meta.xref value?
	hasXref := false

	extra := "" // stuff to go at end of line during next print - eg: ,
	myType := jw.Entity.Type
	myAbstract := jw.Entity.Abstract
	addSpace := false // Add space before next attribute?
	isFirst := true   // First attribute in entity? to skip leading blank line

	if log.IsFuncVerbose() {
		log.Printf("tx: %s eType: %d", jw.info.UUID, myType)
		log.Printf("tx: %s JW:\n%s", jw.info.UUID, ToJSON(jw))
		log.Printf("tx: %s JW.Obj:\n%s", jw.info.UUID, ToJSON(jw.Entity.Object))
		log.Printf("tx: %s JW.NObj:\n%s", jw.info.UUID,
			ToJSON(jw.Entity.NewObject))
	}

	jw.Printf("{")
	jw.doIndent()

	jsonIt := func(e *Entity, key string, val any, attr *Attribute) *XRError {
		log.VPrintf("WriteEntity", "tx: %s jsonIt: %q", jw.info.UUID, key)
		if key == "$space" {
			if !isFirst {
				addSpace = true
			}
			return nil
		}

		// Can't figure out how to do this via the props table
		if key == "capabilities" || key == "model" || key == "modelsource" {
			if !jw.didCapModelSpace {
				addSpace = true
				jw.didCapModelSpace = true
			}
		}

		// TODO see if we should skip all $ props
		if key == "$COLLECTIONS" {
			return nil
		}

		if attr != nil && attr.Internals != nil && attr.Internals.NeverSerialize {
			return nil
		}

		if key[0] == '#' || key[0] == '$' {
			// Skip all other internal attributes
			return nil
		}

		// "RESOURCE" has a special serialization func. It only consumes the
		// pending space if it actually writes something
		if e.Type == ENTITY_RESOURCE || e.Type == ENTITY_VERSION {
			rm := e.GetResourceModel()
			if rm.GetHasDocument() && key == rm.Singular {
				isFirst = false
				return SerializeResourceContents(jw, jw.Entity, &extra,
					&addSpace)
			}
		}

		// Skip spec r/o props when ?bare is used
		if jw.info.HasFlag("bare") && attr.ShouldBareHide() {
			return nil
		}

		if addSpace {
			jw.Printf("%s\n", extra)
			extra = ""
			addSpace = false
		}

		isFirst = false
		buf := []byte(nil)

		// not thrilled but gotta do it when you're picky
		if e.Type == ENTITY_META && key == "deprecated" {
			daMap, ok := val.(map[string]any)
			if ok {
				b := bytes.Buffer{}
				b.WriteString("{")

				keys := []string{"effective", "removal",
					"alternative", "documentation"}

				gotOne := false
				extra := "\n  " + jw.Indent
				for _, k := range keys {
					v, ok := daMap[k]
					if ok {
						b.WriteString(fmt.Sprintf("%s%q: %q", extra, k, v))
						extra = ",\n  " + jw.Indent
						gotOne = true
					}
				}

				sortedKeys := SortedKeys(daMap)
				for _, k := range sortedKeys {
					if ArrayContains(keys, k) {
						continue
					}
					v := daMap[k]
					if v != nil {
						b.WriteString(fmt.Sprintf("%s%q: %q", extra, k, v))
						extra = ",\n  " + jw.Indent
						gotOne = true
					}
				}
				if gotOne {
					b.WriteString("\n" + jw.Indent)
				}

				b.WriteString("}")
				buf = b.Bytes()
			}
		}

		if buf == nil {
			buf, _ = json.MarshalIndent(val, jw.Indent, "  ")
		}

		jw.Printf("%s\n%s%q: %s", extra, jw.Indent, key, string(buf))
		extra = ","
		return nil
	}

	var xErr *XRError

	// Skip serializing the root entity's attributes if ?collections is set
	// AND we're on the root entity of the response
	if !jw.info.HasFlag("collections") || jw.info.Root != jw.Entity.XID[1:] {
		xErr := jw.Entity.SerializeProps(jsonIt)
		if xErr != nil {
			panic(xErr)
		}
	}

	// Now show all of the nested collections
	if extra != "" && myType != ENTITY_RESOURCE {
		// Resources already added the \n before "metaurl"
		extra += "\n" // just because it looks nicer with a blank line
	}

	if jw.Entity.Type == ENTITY_RESOURCE {
		jw.seenDefaultVid = "" // just to be safe, clear it for each Resource
	}

	jw.LoadCollections(myType) // load the list of current collections
	if _, xErr := jw.NextEntity(); xErr != nil {
		return xErr
	}

	// If we need to delay the serialization of "meta" for later
	var cachedMeta *Entity

	// If next entity is 'meta' then skip it if we're not inlining it
	// Note, we're getting lucky that "meta" comes before "versions".
	// We really should fix this.
	if jw.Entity != nil && jw.Entity.Type == ENTITY_META {
		hasXref = !IsNil(jw.Entity.Get("xref"))

		p, _ := PropPathFromPath(jw.Entity.Abstract)
		if jw.info.ShouldInline(p.DB()) {
			verAbs := jw.Entity.Abstract[:len(jw.Entity.Abstract)-4] + "versions"
			versProp, _ := PropPathFromPath(verAbs)

			// If in doc view & there are filters & "versions" is inlined,
			// then we'll serialize "meta" after "versions" so we know if the
			// default Version was included or not. If not then the
			// defaultversionurl needs to be absolute, not relative
			if jw.info.DoDocView() && len(jw.info.Filters) > 0 && jw.info.ShouldInline(versProp.DB()) {
				cachedMeta = jw.Entity
				if _, xErr = jw.NextEntity(); xErr != nil {
					return xErr
				}
			} else {
				jw.Printf("%s\n%s%q: ", extra, jw.Indent, "meta")
				if xErr := jw.WriteEntity(); xErr != nil {
					return xErr
				}
				extra = ","
				// We don't need to call "jw.NextEntity()" because the
				// WriteEntity() call above would have already done it for us
			}
		} else {
			// Skip "meta" entity since we're not serialize/inlining it
			if _, xErr = jw.NextEntity(); xErr != nil {
				return xErr
			}
		}
	}

	// Loop thru all of this entity's children.
	// If we have more Entities to process, and the next one is a child
	// (based on its Abstract being a superset of this Entity's Abstract)
	// then it might be a child so Write it.
	// However, before we do, we need to Write all lower (alphabetically)
	// empty collections (WritePreCollections).
	// When done with all children, WritePostCollections will serialize all
	// empty collections that alphabetically come after the last child

	if myType == ENTITY_RESOURCE && addSpace {
		extra += "\n"
	}

	for jw.Entity != nil &&
		(myAbstract == "" ||
			strings.HasPrefix(jw.Entity.Abstract, myAbstract+string(DB_IN))) {

		extra = jw.WritePreCollections(hasXref, extra, jw.Entity.Plural, myType)

		if extra, xErr = jw.WriteCollectionHeader(extra); xErr != nil {
			return xErr
		}
	}
	extra = jw.WritePostCollections(hasXref, extra, myType)

	// After all of the collections, which should include "versions",
	// check to see if we need to serialize a cached "meta" sub-object.
	// If so, make sure to pass along the defaultVersionID (via info.Extras)
	// so that the getFn for defaultversionurl has access to it.
	if cachedMeta != nil {
		jw.Push(jw.Entity)
		jw.Entity = cachedMeta
		jw.info.Extras["seenDefaultVid"] = jw.seenDefaultVid

		if len(extra) > 0 && extra[len(extra)-1] == '\n' {
			extra = extra[:len(extra)-1]
		}
		jw.Printf("%s\n%s%q: ", extra, jw.Indent, "meta")
		if xErr := jw.WriteEntity(); xErr != nil {
			return xErr
		}
		extra = ","

		delete(jw.info.Extras, "seenDefaultVid")
		jw.seenDefaultVid = ""
	}

	// And finally done with this Entity
	jw.Outdent()
	jw.Printf("\n%s}", jw.Indent)

	return nil
}

func SerializeResourceContents(jw *JsonWriter, e *Entity, extra *string,
	addSpace *bool) *XRError {
	PanicIf(e.Type != ENTITY_RESOURCE && e.Type != ENTITY_VERSION, "Bad eType: %d", e.Type)
	// Add the "resource*" props
	_, rm := jw.Entity.GetModels()
	singular := rm.Singular

	// If RESOURCEurl is set then we should have used that, so return
	if !IsNil(jw.Entity.Object[singular+"url"]) {
		return nil
	}

	p2, _ := PropPathFromDB(jw.Entity.Abstract)
	p := p2.P(singular).DB()

	// Didn't ask to inline RESOURCE so return
	if !jw.info.ShouldInline(p) {
		return nil
	}

	data := []byte(nil)
	if val := jw.Entity.Get(singular); !IsNil(val) {
		var ok bool
		data, ok = val.([]byte)
		PanicIf(!ok, "Can't convert to []byte: %s", val)
	}

	if url := jw.Entity.GetAsString(singular + "proxyurl"); url != "" {
		resp, err := http.Get(url)
		if err != nil {
			data = []byte("GET error:" + err.Error())
		} else if resp.StatusCode/100 != 2 {
			data = []byte("GET error:" + resp.Status)
		} else {
			data, err = io.ReadAll(resp.Body)
			if err != nil {
				data = []byte("GET error:" + err.Error())
			}
		}
	}

	if data == nil {
		return nil
	}

	// We're going to write something so add the pending blank line, if any
	if *addSpace {
		*extra += "\n"
		*addSpace = false
	}

	ct := ""

	if jw.info.HasFlag("binary") {
		ct = "binary"
	} else {
		ct = jw.Entity.GetAsString("contenttype")
		ct = rm.MapContentType(ct)
	}

	// Try to write the body in either JSON (the current
	// raw bytes stored in the DB), or if not valid JSON then
	// base64 encode it.
	if ct == "json" {
		if json.Valid(data) {
			// Only write the data as raw JSON (with indents)
			// if it doesn't start with quotes. For that case
			// since we need to escape the quotes we're going to
			// need to escape things, and in those cases
			// we just base64 encode it (the 'else' clause)
			pretty := bytes.Buffer{}
			err := json.Indent(&pretty, data, jw.Indent, "  ")
			PanicIf(err != nil, "Bad JSON: %s", string(data))
			jw.Printf("%s\n%s%q: %s", *extra, jw.Indent,
				singular, pretty.String())
		} else {
			// Write as escaped string
			ct = "string"
		}
	}

	if ct == "string" {
		// Write as escaped string
		buf, err := json.Marshal(string(data))
		PanicIf(err != nil, "Can't serialize: %s", string(data))
		jw.Printf("%s\n%s%q: %s", *extra, jw.Indent,
			singular, string(buf))
	} else if ct == "binary" {
		str := base64.StdEncoding.EncodeToString(data)
		jw.Printf("%s\n%s\"%sbase64\": %q",
			*extra, jw.Indent, singular, str)
	}
	*extra = ","

	return nil
}

func (jw *JsonWriter) LoadCollections(eType int) {
	names := []string{}
	if eType == ENTITY_REGISTRY {
		if jw.info.Registry.Model != nil && jw.info.Registry.Model.Groups != nil {

			names = SortedKeys(jw.info.Registry.Model.Groups)
		}
	} else if eType == ENTITY_GROUP {
		gName, _ := strings.CutSuffix(jw.Entity.Abstract, IN_STR)
		names = SortedKeys(jw.info.Registry.Model.Groups[gName].Resources)
	} else if eType == ENTITY_RESOURCE {
		names = []string{"versions"}
	} else if eType == ENTITY_META {
		names = []string{}
	} else if eType == ENTITY_VERSION {
		names = []string{} // no children of versions
	} else {
		panic(fmt.Sprintf("Unknown eType: %d", eType))
	}
	jw.unusedColls[eType] = names

	p := jw.Entity.XID
	if p != "/" {
		p += "/"
	}
	jw.collXIDs[eType] = p
}

func (jw *JsonWriter) WritePreCollections(hasXref bool, extra string, plural string, eType int) string {
	for i, collName := range jw.unusedColls[eType] {
		if collName == plural {
			jw.unusedColls[eType] = jw.unusedColls[eType][i+1:]
			break
		}
		extra = jw.WriteEmptyCollection(hasXref, extra, eType, collName)
	}
	return extra
}

func (jw *JsonWriter) WritePostCollections(hasXref bool, extra string, eType int) string {
	for _, collName := range jw.unusedColls[eType] {
		extra = jw.WriteEmptyCollection(hasXref, extra, eType, collName)
	}

	delete(jw.collXIDs, eType)
	delete(jw.unusedColls, eType)
	return extra
}

func (jw *JsonWriter) WriteEmptyCollection(hasXref bool, extra string, eType int, collName string) string {
	// If we're doing a Resource that has a meta.xref, skip "versions"
	if hasXref && collName == "versions" {
		return extra
	}

	p := XID2Abstract(jw.collXIDs[eType] + collName)

	inlineCollection := jw.info.ShouldInline(p)
	baseURL := ""
	path := jw.collXIDs[eType]

	filterString := ""
	if len(jw.info.Filters) > 0 {
		filterString = "?filter=excludeall"
	}

	if !jw.info.DoDocView() || !inlineCollection {
		baseURL = jw.info.BaseURL
	} else {
		baseURL = DOCVIEW_BASE

		// remove GET's base path
		path = path[1+len(jw.info.Root):]
		if len(path) == 0 || path[0] != '/' {
			path = "/" + path
		}
		// filterString = jw.info.FiltersRelativeToAbstract(p)
		path = JSONPointerEscape(path)
	}

	if inlineCollection {
		jw.Printf("%s\n%s\"%s\": {},\n", extra, jw.Indent, collName)
		extra = ""
	} else {
		extra += "\n"
	}

	if !jw.info.HasFlag("bare") {
		jw.Printf("%s%s\"%surl\": \"%s%s%s%s\",\n", extra, jw.Indent,
			collName, baseURL, path, collName, filterString)

		jw.Printf("%s\"%scount\": 0", jw.Indent, collName)
		extra = ","
	}

	return extra
}

func XID2Abstract(xid string) string {
	parts := strings.Split(xid[1:], "/")
	addSlash := strings.HasSuffix(xid, "/")
	res := ""
	for i, part := range parts {
		if i%2 == 0 {
			if res != "" {
				res += string(DB_IN)
			}
			res += part
		}
	}
	if addSlash {
		res += string(DB_IN)
	}
	return res
}
