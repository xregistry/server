package common

var GitCommit = ""

const SPECVERSION = "1.0-rc4"
const CORE_SPECURL = "https://github.com/xregistry/spec/blob/main/core/spec.md"
const HTTP_SPECURL = "https://github.com/xregistry/spec/blob/main/core/http.md"

const XREGISTER_HTTP_HEADER_PREFIX = "xRegistry-"

// HTTP response header carrying the id of the transaction for a request
const HEADER_TXID = XREGISTER_HTTP_HEADER_PREFIX + "txid"

// Model attribute default values
const STRICT = true
const MAXVERSIONS = 0
const SETVERSIONID = true
const HASDOCUMENT = true
const VERSIONMODE = "manual"
const SINGLEVERSIONROOT = false
const VALIDATEFORMAT = false
const VALIDATECOMPATIBILITY = false
const STRICTVALIDATION = false
const CONSISTENTFORMAT = false
const READONLY = false

// Attribute types
const ANY = "any"
const ARRAY = "array"
const BINARY = "binary"
const BOOLEAN = "boolean"
const DECIMAL = "decimal"
const INTEGER = "integer"
const MAP = "map"
const OBJECT = "object"
const XID = "xid"
const XIDTYPE = "xidtype"
const STRING = "string"
const STRINGTEMPLATE = "stringtemplate"
const TIMESTAMP = "timestamp"
const UINTEGER = "uinteger"
const URI = "uri"
const URIABSOLUTE = "uriabsolute"
const URIRELATIVE = "urirelative"
const URITEMPLATE = "uritemplate"
const URL = "url"
const URLABSOLUTE = "urlabsolute"
const URLRELATIVE = "urlrelative"

const IN_CHAR = '.'
const IN_STR = string(IN_CHAR)

const UX_IN = '.'

// If DB_IN changes then DefaultProps in init.sql needs to change too
const DB_IN = ','
const DB_INDEX = '#'

// Entity.Stuff keys
const STUFF_COMPAT_ALL_VERSIONS = "compat_all_versions"

const DOCVIEW_BASE = "#"

const (
	FILTER_PRESENT = iota + 1
	FILTER_ABSENT
	FILTER_EQUAL
	FILTER_NOT_EQUAL
	FILTER_LESS
	FILTER_LESS_EQUAL
	FILTER_GREATER
	FILTER_GREATER_EQUAL
)

const ANCESTORID_TBD = "$TBD"

// For entity.AccessMode
const (
	FOR_READ = iota + 1
	FOR_WRITE
)
