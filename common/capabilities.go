package common

import (
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"slices"
	"sort"
	"strings"

	log "github.com/duglin/dlog"
)

type Capabilities struct {
	// THESE MUST NOT HAVE "omitempty" on them
	Available        map[string]*AvailableObject `json:"available"`
	Compatibilities  map[string][]string         `json:"compatibilities"`
	Flags            []string                    `json:"flags"`
	Formats          []string                    `json:"formats"`
	Ignores          []string                    `json:"ignores"`
	MaxVersionsLimit int                         `json:"maxversionslimit"`
	Pagination       bool                        `json:"pagination"`
	ShortSelf        bool                        `json:"shortself"`
	SpecVersions     []string                    `json:"specversions"`
	VersionModes     []string                    `json:"versionmodes"`
}

type AvailableObject struct {
	Mutable bool `json:"mutable"`
}

type OfferedCapability struct {
	Type          string                        `json:"type,omitempty"`
	Enum          []any                         `json:"enum,omitempty"`
	Min           any                           `json:"min,omitempty"`
	Max           any                           `json:"max,omitempty"`
	Documentation string                        `json:"documentation,omitempty"`
	Attributes    map[string]*OfferedCapability `json:"attributes,omitempty"`
	Item          *OfferedItem                  `json:"item,omitempty"`
}

type OfferedItem struct {
	Type       string                        `json:"type,omitempty"`
	Attributes map[string]*OfferedCapability `json:"attributes,omitempty"`
	Item       *OfferedItem                  `json:"item,omitempty"`
}

type Offered struct {
	Available        OfferedCapability `json:"available,omitempty"`
	Compatibilities  OfferedCapability `json:"compatibilities,omitempty"`
	Flags            OfferedCapability `json:"flags,omitempty"`
	Formats          OfferedCapability `json:"formats,omitempty"`
	Ignores          OfferedCapability `json:"ignores,omitempty"`
	MaxVersionsLimit OfferedCapability `json:"maxversionslimit,omitempty"`
	Pagination       OfferedCapability `json:"pagination,omitempty"`
	ShortSelf        OfferedCapability `json:"shortself,omitempty"`
	SpecVersions     OfferedCapability `json:"specversions,omitempty"`
	VersionModes     OfferedCapability `json:"versionmodes,omitempty"`
}

var SupportedAvailable = map[string]*AvailableObject{
	".xregistry": &AvailableObject{
		Mutable: false,
	},
	"capabilities": &AvailableObject{
		Mutable: true,
	},
	"capabilitiesoffered": &AvailableObject{
		Mutable: false,
	},
	"entities": &AvailableObject{
		Mutable: true,
	},
	"export": &AvailableObject{
		Mutable: false,
	},
	"model": &AvailableObject{
		Mutable: false,
	},
	"modelsource": &AvailableObject{
		Mutable: true,
	},
}

var SupportedCompatibilities = map[string][]string{}

var SupportedFlags = ArrayToLower([]string{
	"bare", "binary", "collections", "doc", "epoch", "filter", "ignore",
	"inline", "limit", "offset", "setdefaultversionid", "sort", "specversion"})

// Flags that don't take a value: ?flag, ?flag=, ?flag=true and ?flag=1 mean
// "on", while ?flag=false and ?flag=0 mean "off" (same as not specifying it).
var BooleanFlags = []string{"bare", "binary", "collections", "doc"}

var SupportedFormats = []string{}

var SupportedIgnores = ArrayToLower([]string{
	"capabilities", "defaultversionid", "defaultversionsticky", "epoch", "id",
	"modelsource", "readonly"})

var SupportedSpecVersions = ArrayToLower([]string{"1.0-rc4", SPECVERSION})

var SupportedVersionModes = ArrayToLower([]string{
	"manual", "createdat", "modifiedat", "semver"})

var DefaultCapabilities = &Capabilities{
	Available:       SupportedAvailable,
	Compatibilities: SupportedCompatibilities,
	Flags:           SupportedFlags,
	Formats:         SupportedFormats,
	Ignores:         SupportedIgnores,
	Pagination:      true,
	ShortSelf:       false,
	SpecVersions:    SupportedSpecVersions,
	VersionModes:    SupportedVersionModes,
}

func AddSupportedFormat(format string, compats []string) {
	PanicIf(format == "", "Can't be empty")

	SupportedFormats = append(SupportedFormats, format)
	sort.Strings(SupportedFormats)
	DefaultCapabilities.Formats = SupportedFormats

	if len(compats) != 0 {
		sort.Strings(compats)
		SupportedCompatibilities[format] = compats
	}

	Must(DefaultCapabilities.Validate())
	Must(GetOffered().Validate())
}

func init() {
	sort.Strings(SupportedFlags)
	sort.Strings(SupportedFormats)
	sort.Strings(SupportedIgnores)
	sort.Strings(SupportedSpecVersions)
	sort.Strings(SupportedVersionModes)

	for _, compats := range SupportedCompatibilities {
		sort.Strings(compats)
	}

	Must(DefaultCapabilities.Validate())
}

func String2AnySlice(strs []string) []any {
	res := make([]any, len(strs))

	for i, v := range strs {
		res[i] = v
	}

	return res
}

func GetOffered() *Offered {
	offered := &Offered{
		Available: OfferedCapability{
			Type: "object",
			Attributes: map[string]*OfferedCapability{
				"capabilities": &OfferedCapability{
					Type: "object",
					Attributes: map[string]*OfferedCapability{
						"mutable": {Type: "boolean"}},
				},
				"capabilitiesoffered": &OfferedCapability{
					Type: "object",
					Attributes: map[string]*OfferedCapability{
						"mutable": {Type: "boolean"}},
				},
				"entities": &OfferedCapability{
					Type: "object",
					Attributes: map[string]*OfferedCapability{
						"mutable": {Type: "boolean"}},
				},
				"export": &OfferedCapability{
					Type: "object",
					Attributes: map[string]*OfferedCapability{
						"mutable": {Type: "boolean", Enum: []any{false}}},
				},
				"model": &OfferedCapability{
					Type: "object",
					Attributes: map[string]*OfferedCapability{
						"mutable": {Type: "boolean", Enum: []any{false}}},
				},
				"modelsource": &OfferedCapability{
					Type: "object",
					Attributes: map[string]*OfferedCapability{
						"mutable": {Type: "boolean"}},
				},
				".xregistry": &OfferedCapability{
					Type: "object",
					Attributes: map[string]*OfferedCapability{
						"mutable": {Type: "boolean", Enum: []any{false}}},
				},
			},
		},
		Compatibilities: OfferedCapability{}, // Do it below
		Flags: OfferedCapability{
			Type: "array",
			Item: &OfferedItem{
				Type: "string",
			},
			Enum: String2AnySlice(SupportedFlags),
		},
		Formats: OfferedCapability{
			Type: "array",
			Item: &OfferedItem{
				Type: "string",
			},
			Enum: String2AnySlice(SupportedFormats),
		},
		Ignores: OfferedCapability{
			Type: "array",
			Item: &OfferedItem{
				Type: "string",
			},
			Enum: String2AnySlice(SupportedIgnores),
		},
		MaxVersionsLimit: OfferedCapability{
			Type: "uinteger",
			Min:  0,
		},
		Pagination: OfferedCapability{
			Type: "boolean",
		},
		ShortSelf: OfferedCapability{
			Type: "boolean",
		},
		SpecVersions: OfferedCapability{
			Type: "array",
			Item: &OfferedItem{
				Type: "string",
			},
			Enum: String2AnySlice(SupportedSpecVersions),
		},
		VersionModes: OfferedCapability{
			Type: "array",
			Item: &OfferedItem{
				Type: "string",
			},
			Enum: String2AnySlice(SupportedVersionModes),
		},
	}

	// Dynamically create the Compatibility offering
	offered.Compatibilities.Type = "object"
	for format, list := range SupportedCompatibilities {
		if offered.Compatibilities.Attributes == nil {
			offered.Compatibilities.Attributes = map[string]*OfferedCapability{}
		}
		offered.Compatibilities.Attributes[format] = &OfferedCapability{
			Type: "array",
			Enum: String2AnySlice(list),
			Item: &OfferedItem{
				Type: "string",
			},
		}
	}

	return offered
}

func ArrayToLower(arr []string) []string {
	for i, s := range arr {
		arr[i] = strings.ToLower(s)
	}
	sort.Strings(arr)
	arr = slices.Compact(arr) // remove dups
	return arr
}

func CleanArray(arr []string, full []string, text string) ([]string, *XRError) {
	// Make a copy so we can tweak it
	arr = slices.Clone(arr)

	// Lowercase everything and look for "*"
	for i, s := range arr {
		s = strings.ToLower(s)

		arr[i] = s
		if s == "*" {
			if len(arr) != 1 {
				return nil, NewXRError("capability_wildcard", "/capabilities",
					"field="+text)
			}
			return slices.Clone(full), nil
		}

	}

	sort.Strings(arr)         // sort 'em
	arr = slices.Compact(arr) // remove dups
	if len(arr) == 0 {
		arr = []string{}
	}

	// Now look for valid values
	ai, fi := len(arr)-1, len(full)-1
	for ai >= 0 && fi >= 0 {
		as, fs := arr[ai], full[fi]
		if as == fs {
			ai--
		} else if as > fs {
			return nil, NewXRError("capability_value", "/capabilities",
				"value="+as,
				"field="+text,
				"list="+strings.Join(full, ","))
		}
		fi--
	}
	if ai < 0 {
		return arr, nil
	}
	return nil, NewXRError("capability_error", "/capabilities",
		"error_detail="+
			fmt.Sprintf(`unknown %q value: %q`, text, arr[ai]))
}

func (c *Capabilities) Validate() *XRError {
	var xErr *XRError

	for avail, availObj := range c.Available {
		supportedAvailObj, ok := SupportedAvailable[avail]
		if !ok {
			extra := ""
			if _, ok = SupportedAvailable[strings.ToLower(avail)]; ok {
				extra = ". Wrong case, try: " + strings.ToLower(avail)
			}
			return NewXRError("capability_error", "/capabilities",
				fmt.Sprintf("error_detail=Unknown \"available\" value: %s%s",
					avail, extra))
		}
		if supportedAvailObj.Mutable == false && availObj.Mutable == true {
			return NewXRError("capability_error", "/capabilities",
				fmt.Sprintf("error_detail=\"available\" value %q is not "+
					"allowed to be mutable", avail))
		}
	}

	if c.Available == nil {
		c.Available = map[string]*AvailableObject{}
	}
	if _, ok := c.Available["entities"]; !ok {
		c.Available["entities"] = &AvailableObject{
			Mutable: true,
		}
	}

	if c.Compatibilities == nil {
		c.Compatibilities = map[string][]string{}
	}
	for format, compats := range c.Compatibilities {
		if !ArrayContainsAnyCase(c.Formats, format) {
			return NewXRError("capability_value", "/capabilities",
				"field=compatibilities",
				"value="+format,
				"list="+strings.Join(c.Formats, ","))
		}

		c.Compatibilities[format], xErr =
			CleanArray(compats, SupportedCompatibilities[format],
				fmt.Sprintf("compatibilities[%s]", format))
		if xErr != nil {
			return xErr
		}
	}

	c.Flags, xErr = CleanArray(c.Flags, SupportedFlags, "flags")
	if xErr != nil {
		return xErr
	}

	// Add/remove pagination flags as appropriate
	if c.PaginationEnabled() {
		c.Flags = append(c.Flags, "limit", "offset")
		sort.Strings(c.Flags)
		c.Flags = slices.Compact(c.Flags)
	} else {
		for i := 0; i < len(c.Flags); i++ {
			if c.Flags[i] == "limit" || c.Flags[i] == "offset" {
				c.Flags = append(c.Flags[:i], c.Flags[i+1:]...)
				i = i - 1
			}
		}
	}

	c.Formats, xErr = CleanArray(c.Formats, SupportedFormats, "formats")
	if xErr != nil {
		return xErr
	}
	for _, format := range c.Formats {
		if !ArrayContainsAnyCase(c.Formats, format) {
			return NewXRError("capability_value", "/capabilities",
				"name=compatibilities",
				"value="+format,
				"list="+strings.Join(c.Formats, ","))
		}
	}

	c.Ignores, xErr = CleanArray(c.Ignores, SupportedIgnores, "ignores")
	if xErr != nil {
		return xErr
	}

	offered := GetOffered()
	if xErr = offered.MaxVersionsLimit.CheckRange("maxversionslimit",
		c.MaxVersionsLimit); xErr != nil {
		return xErr
	}

	if c.SpecVersions == nil {
		c.SpecVersions = []string{SPECVERSION}
	}

	// Validate specversions using normalized comparison
	// (patch level is ignored), but preserve the original
	// (lowercased) values for storage/display.
	hasCurrentSpecVersion := false
	for i, sv := range c.SpecVersions {
		c.SpecVersions[i] = strings.ToLower(sv)
		norm := NormalizeSpecVersion(sv)
		if !ArrayContains(SupportedSpecVersions, norm) {
			return NewXRError("capability_value", "/capabilities",
				"value="+strings.ToLower(sv),
				"field=specversions",
				"list="+strings.Join(SupportedSpecVersions, ","))
		}
		if norm == NormalizeSpecVersion(SPECVERSION) {
			hasCurrentSpecVersion = true
		}
	}
	sort.Strings(c.SpecVersions)
	c.SpecVersions = slices.Compact(c.SpecVersions)
	if !hasCurrentSpecVersion {
		return NewXRError("capability_missing_value", "/capabilities",
			"name="+"specversions",
			"value="+SPECVERSION)
	}

	if c.VersionModes == nil {
		c.VersionModes = []string{VERSIONMODE}
	}

	c.VersionModes, xErr = CleanArray(c.VersionModes, SupportedVersionModes,
		"versionmodes")
	if xErr != nil {
		return xErr
	}

	if !ArrayContainsAnyCase(c.VersionModes, VERSIONMODE) {
		return NewXRError("capability_missing_value", "/capabilities",
			"name=versionmodes",
			"value="+VERSIONMODE)
	}

	return nil
}

func ParseCapabilities(buf []byte) (*Capabilities, *XRError) {
	defer log.Trace()()

	cap := Capabilities{}

	err := Unmarshal(buf, &cap)
	if err != nil {
		if strings.HasPrefix(err.Error(), "unknown field ") {
			field, _, _ := strings.Cut(err.Error()[15:], "\"")
			return nil, NewXRError("capability_unknown", "/capabilities",
				"field="+field)
		}
		return nil, NewXRError("capability_error", "/capabilities",
			"error_detail="+fmt.Sprintf("error parsing data: %s", err))
	}
	return &cap, nil
}

func (c *Capabilities) SetAvailable(data string, mutable bool) {
	if c.Available == nil {
		c.Available = map[string]*AvailableObject{}
	}
	c.Available[data] = &AvailableObject{
		Mutable: mutable,
	}
}

// Is the data GET-able
func (c *Capabilities) IsAvailable(str string) bool {
	// Always available - even if the real list is empty
	if str == "*" {
		return true
	}

	if c.Available == nil {
		return false
	}

	_, ok := c.Available[str]
	return ok
}

// Is the data GET-able and mutable
func (c *Capabilities) IsAvailableMutable(str string) bool {
	if c.Available == nil {
		return false
	}

	avail, ok := c.Available[str]
	return ok && avail.Mutable
}

func (c *Capabilities) FlagEnabled(str string) bool {
	return ArrayContains(c.Flags, str)
}

func (c *Capabilities) IgnoresEnabled(str string) bool {
	return ArrayContains(c.Ignores, str)
}

func (c *Capabilities) PaginationEnabled() bool {
	return c.Pagination
}

func (c *Capabilities) ShortSelfEnabled() bool {
	return c.ShortSelf
}

// NormalizeSpecVersion strips any patch-level version component for comparison
// per spec: only major.minor is compared; any suffix after the first "-" is
// preserved as-is. Input is lowercased. Examples:
//
//	"1.0.1-rc2" -> "1.0-rc2"
//	"1.0.5"     -> "1.0"
//	"1.0-rc2"   -> "1.0-rc2"
//	"1.0-RC2"   -> "1.0-rc2"
func NormalizeSpecVersion(sv string) string {
	sv = strings.ToLower(sv)
	base, suffix, hasSuffix := strings.Cut(sv, "-")
	parts := strings.SplitN(base, ".", 3)
	if len(parts) >= 2 {
		base = parts[0] + "." + parts[1]
	}
	if hasSuffix {
		return base + "-" + suffix
	}
	return base
}

func (c *Capabilities) SpecVersionEnabled(str string) bool {
	norm := NormalizeSpecVersion(str)
	for _, sv := range c.SpecVersions {
		if NormalizeSpecVersion(sv) == norm {
			return true
		}
	}
	return false
}

func (c *Capabilities) VersionModeEnabled(str string) bool {
	return ArrayContainsAnyCase(c.VersionModes, strings.ToLower(str))
}

func (c *Capabilities) FormatEnabled(str string) bool {
	return ArrayContainsAnyCase(c.Formats, str)
}

func (c *Capabilities) CompatibilityEnabled(format, compat string) bool {
	compatibilities, ok := c.Compatibilities[format]
	return ok && ArrayContainsAnyCase(compatibilities, compat)
}

func (c *Capabilities) Clone() *Capabilities {
	buf, _ := json.Marshal(c)
	newCaps := (*Capabilities)(nil)
	json.Unmarshal(buf, &newCaps)
	return newCaps
}

// effectiveType is the type min/max apply to: "item.type" for array/map
func (o *OfferedCapability) effectiveType() string {
	if (o.Type == "array" || o.Type == "map") && o.Item != nil {
		return o.Item.Type
	}
	return o.Type
}

func isNumericType(t string) bool {
	return t == "integer" || t == "uinteger" || t == "decimal"
}

// toNumber converts a Go/JSON numeric value into a float64
func toNumber(val any) (float64, bool) {
	switch v := val.(type) {
	case int:
		return float64(v), true
	case int8:
		return float64(v), true
	case int16:
		return float64(v), true
	case int32:
		return float64(v), true
	case int64:
		return float64(v), true
	case uint:
		return float64(v), true
	case uint8:
		return float64(v), true
	case uint16:
		return float64(v), true
	case uint32:
		return float64(v), true
	case uint64:
		return float64(v), true
	case float32:
		return float64(v), true
	case float64:
		return v, true
	case json.Number:
		f, err := v.Float64()
		return f, err == nil
	}
	return 0, false
}

// numberMatchesType checks that val is a number valid for the numeric type t
func numberMatchesType(val any, t string) bool {
	f, ok := toNumber(val)
	if !ok {
		return false
	}
	switch t {
	case "integer":
		return f == math.Trunc(f)
	case "uinteger":
		return f == math.Trunc(f) && f >= 0
	}
	return t == "decimal"
}

// Validate verifies the definition of an offered capability (recursively).
// In particular, "min"/"max" must only be used with numeric types, be of that
// same type, and min must not be greater than max.
func (o *OfferedCapability) Validate(name string) *XRError {
	t := o.effectiveType()

	for _, mm := range []struct {
		field string
		val   any
	}{{"min", o.Min}, {"max", o.Max}} {
		if mm.val == nil {
			continue
		}
		if !isNumericType(t) {
			return NewXRError("capability_error", "/capabilitiesoffered",
				fmt.Sprintf("error_detail=%q for %q is only allowed on "+
					"numeric types, not %q", mm.field, name, t))
		}
		if !numberMatchesType(mm.val, t) {
			return NewXRError("capability_error", "/capabilitiesoffered",
				fmt.Sprintf("error_detail=%q for %q (%v) must be of "+
					"type %q", mm.field, name, mm.val, t))
		}
	}

	if o.Min != nil && o.Max != nil {
		min, _ := toNumber(o.Min)
		max, _ := toNumber(o.Max)
		if min > max {
			return NewXRError("capability_error", "/capabilitiesoffered",
				fmt.Sprintf("error_detail=\"min\" (%v) for %q must not be "+
					"greater than \"max\" (%v)", o.Min, name, o.Max))
		}
	}

	for _, k := range SortedKeys(o.Attributes) {
		if xErr := o.Attributes[k].Validate(name + "." + k); xErr != nil {
			return xErr
		}
	}
	return nil
}

// CheckRange verifies that val (a number, or a slice/map of numbers) is
// within the inclusive "min"/"max" range, if any.
func (o *OfferedCapability) CheckRange(name string, val any) *XRError {
	if o.Min == nil && o.Max == nil {
		return nil
	}

	rv := reflect.ValueOf(val)
	switch rv.Kind() {
	case reflect.Slice, reflect.Array:
		for i := 0; i < rv.Len(); i++ {
			if xErr := o.CheckRange(name, rv.Index(i).Interface()); xErr != nil {
				return xErr
			}
		}
		return nil
	case reflect.Map:
		for _, k := range rv.MapKeys() {
			if xErr := o.CheckRange(name, rv.MapIndex(k).Interface()); xErr != nil {
				return xErr
			}
		}
		return nil
	}

	f, ok := toNumber(val)
	if !ok {
		return NewXRError("capability_error", "/capabilities",
			fmt.Sprintf("error_detail=%q must be a number, not %v", name, val))
	}

	bad := false
	list := []string{}
	if o.Min != nil {
		min, _ := toNumber(o.Min)
		bad = bad || f < min
		list = append(list, fmt.Sprintf(">= %v", o.Min))
	}
	if o.Max != nil {
		max, _ := toNumber(o.Max)
		bad = bad || f > max
		list = append(list, fmt.Sprintf("<= %v", o.Max))
	}
	if bad {
		return NewXRError("capability_value", "/capabilities",
			fmt.Sprintf("value=%v", val),
			"field="+name,
			"list="+strings.Join(list, ", "))
	}
	return nil
}

func (o *Offered) Validate() *XRError {
	for name, oc := range map[string]*OfferedCapability{
		"available":        &o.Available,
		"compatibilities":  &o.Compatibilities,
		"flags":            &o.Flags,
		"formats":          &o.Formats,
		"ignores":          &o.Ignores,
		"maxversionslimit": &o.MaxVersionsLimit,
		"pagination":       &o.Pagination,
		"shortself":        &o.ShortSelf,
		"specversions":     &o.SpecVersions,
		"versionmodes":     &o.VersionModes,
	} {
		if xErr := oc.Validate(name); xErr != nil {
			return xErr
		}
	}
	return nil
}
