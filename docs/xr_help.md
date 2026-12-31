# xr (xRegistry CLI)

##  `xr` Command Summary

The `xr` CLI lets you interact with an xRegistry server:

The `.xr` config file (default location: $HOME) supports:

```
cacert: FILE            # PEM CA cert to trust (in addition to system CAs)
header.NAME: STRING     # Define an HTTP header to use on requests
insecure: true|false    # Don't verify the server's TLS certificate
rawjson: true|false     # Turn off the JSON pretty-print logic
server.alias.NAME.cacert: FILE         # Server-specific CA cert
server.alias.NAME.header.NAME: STRING  # Server-specific HTTP header/value
server.alias.NAME.insecure: true|false # Server-specific "don't verify TLS"
server.alias.NAME: URL                 # Define a server alias and its URL
server.url: URL         # HTTP URL of the xRegistry server (see -s flag)
```

<!-- XR HELP START -->
```yaml
xr [command]
  # Global flags:
      --cacert string      CA cert file (PEM) to trust for HTTPS
      --config string      Config file ($HOME/.xr)
      --cset stringArray   Override configFile property: --cset NAME[:VALUE]
      --errjson            Print errors as json
  -?, --help               Help for xr
      --help-all           Help for all commands
      --insecure           Don't verify the server's TLS certificate
  -s, --server string      xRegistry server URL
  -v, --verbose            Be chatty
      --version            Print command version string

xr conform [URL...]
  # xRegistry Conformance Tester
      --allow-mutations    Authorize mutation tests
      --cacert string      CA cert file (PEM) to trust for HTTPS
      --config string      Config file ($HOME/.xr)
      --cset stringArray   Override configFile property: --cset NAME[:VALUE]
  -d, --depth int          Console depth (0=all) (default 2)
      --errjson            Print errors as json
      --failfast           Stop on first failure
  -?, --help               Help for xr
      --insecure           Don't verify the server's TLS certificate
  -l, --logs               Show logs even on success
      --nowrap             Don't wrap output
  -o, --output string      Output format (text*, json)
  -r, --run strings        Run tests by name, case-insensitive (see --tests)
  -s, --server string      xRegistry server URL
      --skips              Show SKIPs in console
      --stats              Show full stats on all tests
      --tests              List the available tests (for --run)
      --tree               Show the test hierarchy
  -v, --verbose            Be chatty
      --version            Print command version string
      --warns              Show WARNs in console

xr create XID
  # Create a new entity in the registry
      --cacert string        CA cert file (PEM) to trust for HTTPS
      --config string        Config file ($HOME/.xr)
      --cset stringArray     Override configFile property: --cset NAME[:VALUE]
  -d, --data string          Data, @FILE, @URL, @-(stdin)
      --del stringArray      Delete an attribute: --del NAME
  -m, --details              Data is resource metadata
      --errjson              Print errors as json
  -f, --force                Force an 'update' if exist, no pre-flight checks
  -?, --help                 Help for xr
      --ignore stringArray   Skip certain checks
      --insecure             Don't verify the server's TLS certificate
  -o, --output string        Output format (none*, json) when xReg metadata
  -r, --replace              Replace entire entity (all attributes)
  -s, --server string        xRegistry server URL
      --set stringArray      Set an attribute: --set NAME[=(VALUE | "STRING")]
  -v, --verbose              Be chatty
      --version              Print command version string

xr delete XID...
  # Delete an entity from the registry
      --cacert string      CA cert file (PEM) to trust for HTTPS
      --config string      Config file ($HOME/.xr)
      --cset stringArray   Override configFile property: --cset NAME[:VALUE]
  -d, --data string        Data(json), @FILE, @URL, @-(stdin)
      --errjson            Print errors as json
  -f, --force              Don't error if doesn't exist
  -?, --help               Help for xr
      --insecure           Don't verify the server's TLS certificate
  -s, --server string      xRegistry server URL
  -v, --verbose            Be chatty
      --version            Print command version string

xr download DIR [XID...]
  # Download entities from registry as individual files
  -a, --all                       Download all data (e.g. export, model)
      --cacert string             CA cert file (PEM) to trust for HTTPS
  -c, --capabilities              Modify capabilities for static site
      --config string             Config file ($HOME/.xr)
      --cset stringArray          Override configFile property: --cset
                                  NAME[:VALUE]
      --errjson                   Print errors as json
  -?, --help                      Help for xr
      --import                    Create '/import.json' based on /export
  -i, --index string              Directory index file name (index.html*)
      --insecure                  Don't verify the server's TLS certificate
      --md2html                   Generate HTML files for MD files
      --md2html-css-link string   CSS stylesheet 'link' to add in md2html files
      --md2html-header string     HTML to add in <head> (data,@FILE,@URL,@-)
      --md2html-html string       HTML to add after <head> (data,@FILE,@URL,@-)
      --md2html-no-style          Do not add default styling to html files
      --min                       Minimize the data (e.g. no collection json)
      --nodiff strings            No-diff attrs: *,epoch,createdat,modifiedat
  -p, --parallel int              Number of items to download in parallel (10*)
  -s, --server string             xRegistry server URL
  -u, --url string                Host/path to update xRegistry paths
  -v, --verbose                   Be chatty
      --version                   Print command version string

xr get [XID]
  # Retrieve entities from the registry
      --cacert string        CA cert file (PEM) to trust for HTTPS
      --config string        Config file ($HOME/.xr)
      --cset stringArray     Override configFile property: --cset NAME[:VALUE]
  -m, --details              Show resource metadata
      --doc                  Retieve document view of entities
      --errjson              Print errors as json
  -f, --filter stringArray   Filter: expr[,expr]
  -?, --help                 Help for xr
  -i, --inline stringArray   Inline entities: *, ...
      --insecure             Don't verify the server's TLS certificate
      --min                  Minimize the data (e.g. no *url attributes)
  -o, --output string        Output format: json*, table
  -s, --server string        xRegistry server URL
  -v, --verbose              Be chatty
      --version              Print command version string

xr import [XID]
  # Import entities into the registry
      --cacert string      CA cert file (PEM) to trust for HTTPS
      --config string      Config file ($HOME/.xr)
      --cset stringArray   Override configFile property: --cset NAME[:VALUE]
  -d, --data string        Data(json), @FILE, @URL, @-(stdin)
      --errjson            Print errors as json
  -?, --help               Help for xr
      --insecure           Don't verify the server's TLS certificate
  -s, --server string      xRegistry server URL
  -v, --verbose            Be chatty
      --version            Print command version string

xr model [command]
  # Manage a regsitry's model
      --cacert string      CA cert file (PEM) to trust for HTTPS
      --config string      Config file ($HOME/.xr)
      --cset stringArray   Override configFile property: --cset NAME[:VALUE]
      --errjson            Print errors as json
  -?, --help               Help for xr
      --insecure           Don't verify the server's TLS certificate
  -s, --server string      xRegistry server URL
  -v, --verbose            Be chatty
      --version            Print command version string

xr model get
  # Retrieve details about the registry's model
  -a, --all                Include default attributes
      --cacert string      CA cert file (PEM) to trust for HTTPS
      --config string      Config file ($HOME/.xr)
      --cset stringArray   Override configFile property: --cset NAME[:VALUE]
      --errjson            Print errors as json
  -?, --help               Help for xr
      --insecure           Don't verify the server's TLS certificate
  -o, --output string      Output format: table*, json
  -s, --server string      xRegistry server URL
  -v, --verbose            Be chatty
      --version            Print command version string

xr model group [command]
  # Model Group operations
      --cacert string      CA cert file (PEM) to trust for HTTPS
      --config string      Config file ($HOME/.xr)
      --cset stringArray   Override configFile property: --cset NAME[:VALUE]
      --errjson            Print errors as json
  -?, --help               Help for xr
      --insecure           Don't verify the server's TLS certificate
  -s, --server string      xRegistry server URL
  -v, --verbose            Be chatty
      --version            Print command version string

xr model group create PLURAL:SINGULAR...
  # Create a new Model Group type
  -a, --all                Include default attributes in output
      --cacert string      CA cert file (PEM) to trust for HTTPS
      --config string      Config file ($HOME/.xr)
      --cset stringArray   Override configFile property: --cset NAME[:VALUE]
      --errjson            Print errors as json
  -?, --help               Help for xr
      --insecure           Don't verify the server's TLS certificate
  -o, --output string      Output format: none*, table, json
  -r, --resources          Show Resource types in output
  -s, --server string      xRegistry server URL
  -v, --verbose            Be chatty
      --version            Print command version string

xr model group delete PLURAL...
  # Delete a Model Group type
      --cacert string      CA cert file (PEM) to trust for HTTPS
      --config string      Config file ($HOME/.xr)
      --cset stringArray   Override configFile property: --cset NAME[:VALUE]
      --errjson            Print errors as json
  -f, --force              Ignore a "not found" error
  -?, --help               Help for xr
      --insecure           Don't verify the server's TLS certificate
  -s, --server string      xRegistry server URL
  -v, --verbose            Be chatty
      --version            Print command version string

xr model group get PLURAL
  # Retrieve details about a Model Group type
  -a, --all                Include default attributes
      --cacert string      CA cert file (PEM) to trust for HTTPS
      --config string      Config file ($HOME/.xr)
      --cset stringArray   Override configFile property: --cset NAME[:VALUE]
      --errjson            Print errors as json
  -?, --help               Help for xr
      --insecure           Don't verify the server's TLS certificate
  -o, --output string      Output format: table*, json
  -s, --server string      xRegistry server URL
  -v, --verbose            Be chatty
      --version            Print command version string

xr model group list
  # List the Group types defined in the model
      --cacert string      CA cert file (PEM) to trust for HTTPS
      --config string      Config file ($HOME/.xr)
      --cset stringArray   Override configFile property: --cset NAME[:VALUE]
      --errjson            Print errors as json
  -?, --help               Help for xr
      --insecure           Don't verify the server's TLS certificate
  -o, --output string      Output format: table*, json
  -s, --server string      xRegistry server URL
  -v, --verbose            Be chatty
      --version            Print command version string

xr model normalize [- | FILE]
  # Parse and resolve 'includes' in an xRegistry model document
      --cacert string      CA cert file (PEM) to trust for HTTPS
      --config string      Config file ($HOME/.xr)
      --cset stringArray   Override configFile property: --cset NAME[:VALUE]
      --errjson            Print errors as json
  -?, --help               Help for xr
      --insecure           Don't verify the server's TLS certificate
  -s, --server string      xRegistry server URL
  -v, --verbose            Be chatty
      --version            Print command version string

xr model resource [command]
  # Model Resource operations
      --cacert string      CA cert file (PEM) to trust for HTTPS
      --config string      Config file ($HOME/.xr)
      --cset stringArray   Override configFile property: --cset NAME[:VALUE]
      --errjson            Print errors as json
  -?, --help               Help for xr
      --insecure           Don't verify the server's TLS certificate
  -s, --server string      xRegistry server URL
  -v, --verbose            Be chatty
      --version            Print command version string

xr model resource create PLURAL:SINGULAR...
  # Create a new Model Resource type
  -a, --all                        Include default attributes in output
      --cacert string              CA cert file (PEM) to trust for HTTPS
      --config string              Config file ($HOME/.xr)
      --cset stringArray           Override configFile property: --cset
                                   NAME[:VALUE]
      --description string         Description text
      --docs string                Documenations URL
      --errjson                    Print errors as json
  -f, --force                      Force an 'update' if exist
  -g, --group string               Group plural name (create with ":SINGULAR")
      --has-doc                    Supports domain doc (true*)
  -?, --help                       Help for xr
      --icon string                Icon URL
      --insecure                   Don't verify the server's TLS certificate
      --label stringArray          NAME[=VALUE)]
      --max-versions int           Max versions allowed (0=unlimited*)
      --model-compat-with string   URI of model
      --model-version string       Model version string
      --no-has-doc                 Doesn't support domain doc
      --no-set-version-id          VersionID is not settable
      --no-single-version-root     Allow multiple verson roots (true*)
      --no-strict-validation       Disable strict validation (true*)
      --no-validate-compat         Disable compatibility validation (true*)
      --no-validate-format         Disable format validation (true*)
  -o, --output string              Output format: none*, table, json
  -s, --server string              xRegistry server URL
      --set-version-id             Version ID is settable (true*)
      --single-version-root        Restrict to single root
      --strict-validation          Enforce strict validation
      --type-map stringArray       NAME[=VALUE)]
      --validate-compat            Enable compatibility validation
      --validate-format            Enable format validation
  -v, --verbose                    Be chatty
      --version                    Print command version string
      --version-mode string        Versioning algorithm

xr model resource delete PLURAL...
  # Delete a Model Resource type
      --cacert string      CA cert file (PEM) to trust for HTTPS
      --config string      Config file ($HOME/.xr)
      --cset stringArray   Override configFile property: --cset NAME[:VALUE]
      --errjson            Print errors as json
  -f, --force              Ignore a "not found" error
  -g, --group string       Group type name
  -?, --help               Help for xr
      --insecure           Don't verify the server's TLS certificate
  -s, --server string      xRegistry server URL
  -v, --verbose            Be chatty
      --version            Print command version string

xr model resource get PLURAL
  # Retrieve details about a Model Resource type
  -a, --all                Include default attributes
      --cacert string      CA cert file (PEM) to trust for HTTPS
      --config string      Config file ($HOME/.xr)
      --cset stringArray   Override configFile property: --cset NAME[:VALUE]
      --errjson            Print errors as json
  -g, --group string       Group type plural name
  -?, --help               Help for xr
      --insecure           Don't verify the server's TLS certificate
  -o, --output string      Output format: table*, json
  -s, --server string      xRegistry server URL
  -v, --verbose            Be chatty
      --version            Print command version string

xr model resource list
  # List the Resource types in a Group type
      --cacert string      CA cert file (PEM) to trust for HTTPS
      --config string      Config file ($HOME/.xr)
      --cset stringArray   Override configFile property: --cset NAME[:VALUE]
      --errjson            Print errors as json
  -g, --group string       Group type plural name
  -?, --help               Help for xr
      --insecure           Don't verify the server's TLS certificate
  -o, --output string      Output format: table*, json
  -s, --server string      xRegistry server URL
  -v, --verbose            Be chatty
      --version            Print command version string

xr model resource update PLURAL...
  # Update a Model Resource type
  -a, --all                        Include default attributes in output
      --cacert string              CA cert file (PEM) to trust for HTTPS
      --config string              Config file ($HOME/.xr)
      --cset stringArray           Override configFile property: --cset
                                   NAME[:VALUE]
      --description string         Description text
      --docs string                Documenations URL
      --errjson                    Print errors as json
  -f, --force                      Force a 'create' if missing
  -g, --group string               Group plural name (create with ":SINGULAR")
      --has-doc                    Supports domain doc (true*)
  -?, --help                       Help for xr
      --icon string                Icon URL
      --insecure                   Don't verify the server's TLS certificate
      --label stringArray          NAME[=VALUE)]
      --max-versions int           Max versions allowed (0=unlimited*)
      --model-compat-with string   URI of model
      --model-version string       Model version string
      --no-has-doc                 Doesn't support domain doc
      --no-set-version-id          VersionID is not settable
      --no-single-version-root     Allow multiple verson roots (true*)
      --no-strict-validation       Disable strict validation (true*)
      --no-validate-compat         Disable compatibility validation (true*)
      --no-validate-format         Disable format validation (true*)
  -o, --output string              Output format: none*, table, json
  -s, --server string              xRegistry server URL
      --set-version-id             Version ID is settable (true*)
      --single-version-root        Restrict to single root
      --strict-validation          Enforce strict validation
      --type-map stringArray       NAME[=VALUE)]
      --validate-compat            Enable compatibility validation
      --validate-format            Enable format validation
  -v, --verbose                    Be chatty
      --version                    Print command version string
      --version-mode string        Versioning algorithm

xr model resource upsert PLURAL:SINGULAR...
  # UPdate, or inSERT as appropriate, a Model Resource type
  -a, --all                        Include default attributes in output
      --cacert string              CA cert file (PEM) to trust for HTTPS
      --config string              Config file ($HOME/.xr)
      --cset stringArray           Override configFile property: --cset
                                   NAME[:VALUE]
      --description string         Description text
      --docs string                Documenations URL
      --errjson                    Print errors as json
  -g, --group string               Group plural name (create with ":SINGULAR")
      --has-doc                    Supports domain doc (true*)
  -?, --help                       Help for xr
      --icon string                Icon URL
      --insecure                   Don't verify the server's TLS certificate
      --label stringArray          NAME[=VALUE)]
      --max-versions int           Max versions allowed (0=unlimited*)
      --model-compat-with string   URI of model
      --model-version string       Model version string
      --no-has-doc                 Doesn't support domain doc
      --no-set-version-id          VersionID is not settable
      --no-single-version-root     Allow multiple verson roots (true*)
      --no-strict-validation       Disable strict validation (true*)
      --no-validate-compat         Disable compatibility validation (true*)
      --no-validate-format         Disable format validation (true*)
  -o, --output string              Output format: none*, table, json
  -s, --server string              xRegistry server URL
      --set-version-id             Version ID is settable (true*)
      --single-version-root        Restrict to single root
      --strict-validation          Enforce strict validation
      --type-map stringArray       NAME[=VALUE)]
      --validate-compat            Enable compatibility validation
      --validate-format            Enable format validation
  -v, --verbose                    Be chatty
      --version                    Print command version string
      --version-mode string        Versioning algorithm

xr model update [- | FILE | -d]
  # Update the registry's model
      --cacert string      CA cert file (PEM) to trust for HTTPS
      --config string      Config file ($HOME/.xr)
      --cset stringArray   Override configFile property: --cset NAME[:VALUE]
  -d, --data string        Data(json), @FILE, @URL, @-(stdin)
      --errjson            Print errors as json
  -?, --help               Help for xr
      --insecure           Don't verify the server's TLS certificate
  -s, --server string      xRegistry server URL
  -v, --verbose            Be chatty
      --version            Print command version string

xr model verify [- | FILE...]
  # Parse and verify xRegistry model documents
      --cacert string      CA cert file (PEM) to trust for HTTPS
      --config string      Config file ($HOME/.xr)
      --cset stringArray   Override configFile property: --cset NAME[:VALUE]
      --errjson            Print errors as json
      --full-model         Generate full model definition
  -?, --help               Help for xr
      --insecure           Don't verify the server's TLS certificate
  -s, --server string      xRegistry server URL
      --skip-target        Skip 'target' verification for 'xid' attributes
  -v, --verbose            Be chatty
      --version            Print command version string

xr serve DIR
  # Run an HTTP file server for a directory
  -a, --address string     address:port of listener (0.0.0.0:8080*)
      --cacert string      CA cert file (PEM) to trust for HTTPS
      --config string      Config file ($HOME/.xr)
  -c, --cors               Send CORS header with '*' value
      --cset stringArray   Override configFile property: --cset NAME[:VALUE]
      --errjson            Print errors as json
  -?, --help               Help for xr
      --insecure           Don't verify the server's TLS certificate
  -s, --server string      xRegistry server URL
  -v, --verbose            Be chatty
      --version            Print command version string

xr update XID
  # Update an entity in the registry
      --cacert string        CA cert file (PEM) to trust for HTTPS
      --config string        Config file ($HOME/.xr)
      --cset stringArray     Override configFile property: --cset NAME[:VALUE]
  -d, --data string          Data, @FILE, @URL, @-(stdin)
      --del stringArray      Delete an attribute
  -m, --details              Data is resource metadata
      --errjson              Print errors as json
  -f, --force                Force a 'create' if missing, no pre-flight checks
  -?, --help                 Help for xr
      --ignore stringArray   Skip certain checks
      --insecure             Don't verify the server's TLS certificate
  -o, --output string        Output format (none*, json) when xReg metadata
  -r, --replace              Replace entire entity (all attributes)
  -s, --server string        xRegistry server URL
      --set stringArray      Set an attribute: --set NAME[=(VALUE | "STRING")]
  -v, --verbose              Be chatty
      --version              Print command version string

xr upsert XID
  # UPdate, or inSERT as appropriate, an entity in the registry
      --cacert string        CA cert file (PEM) to trust for HTTPS
      --config string        Config file ($HOME/.xr)
      --cset stringArray     Override configFile property: --cset NAME[:VALUE]
  -d, --data string          Data, @FILE, @URL, @-(stdin)
      --del stringArray      Delete an attribute
  -m, --details              Data is resource metadata
      --errjson              Print errors as json
  -f, --force                Skip pre-flight checks
  -?, --help                 Help for xr
      --ignore stringArray   Skip certain checks
      --insecure             Don't verify the server's TLS certificate
  -o, --output string        Output format (none*, json) when xReg metadata
  -r, --replace              Replace entire entity (all attributes)
  -s, --server string        xRegistry server URL
      --set stringArray      Set an attribute: --set NAME[=(VALUE | "STRING")]
  -v, --verbose              Be chatty
      --version              Print command version string
```
<!-- XR HELP END -->

## Example Commands

```yaml
# Create a new endpoint group
xr create /endpoints/test1 -d '{"name": "Test Endpoint"}'

# Get all endpoints
xr get /endpoints -o human

# Update an entity
xr update /endpoints/test1 -d '{"description": "Updated description"}'
xr set /endpoints/test1 description="Updated description" name="Test1"

# Delete an entity
xr delete /endpoints/test1

# Import registry contents from a file
xr import / -d @myregistry.json

# Download a registry to static files
xr download ./export-dir
```

## `xr` Command Environment Variables

The following environment variables can be set in the environment in which
the `xr` command is executed:

| Env Var    | Value |
| ---------- | ----- |
| XR_CACERT  | PEM CA cert file to trust (in addition to system CAs) for HTTPS |
| XR_INSECURE | If true, don't verify the server's TLS certificate |
| XR_SERVER  | Location of the xRegistry API server (localhost:8080*) |

## `xr` Configuration File

- Found in `$HOME/.xrconfig`
- Syntax:
```
# Comment
NAME: VALUE
```
