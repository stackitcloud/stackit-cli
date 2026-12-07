## stackit beta telemetry-router instance update

Updates a Telemetry Router instance

### Synopsis

Updates a Telemetry Router instance.

```
stackit beta telemetry-router instance update INSTANCE_ID [flags]
```

### Examples

```
  Update the display name of the Telemetry Router instance with ID "xxx"
  $ stackit beta telemetry-router instance update xxx --display-name new-name

  Update the description of the Telemetry Router instance with ID "xxx"
  $ stackit beta telemetry-router instance update xxx --description new-description

  Update the labels of the Telemetry Router instance with ID "xxx"
  $ stackit beta telemetry-router instance update xxx --labels "env=prod,team=sre"

  Replace the filter attributes of the Telemetry Router instance with ID "xxx" with a filter configuration sourced from a JSON file so it only routes telemetry data for HTTP GET or HEAD requests, matched at the resource level; use "stackit beta telemetry-router instance generate-filter --instance-id xxx" to generate a starting point from the instance's current filter
  $ stackit beta telemetry-router instance update xxx --filter @./filter.json
```

### Options

```
      --description string      Description
      --display-name string     Display name
      --filter string           Filter configuration as JSON, of the form {"attributes": [{"key": ..., "level": ..., "matcher": ..., "values": [...]}, ...], "disabled": ...}. Can be a JSON string or a file path, if prefixed with "@" (example: @./filter.json). Only the provided fields are updated: if "attributes" is set, it replaces any existing filter attributes on the instance; if "disabled" is set, it enables or disables the filter without changing its attributes (example: {"disabled": true}). Run "stackit beta telemetry-router instance generate-filter --instance-id <id>" to generate a starting point from the instance's current filter. Clearing all filter attributes is not supported; an empty "attributes" list leaves the existing attributes unchanged.
  -h, --help[=true|false]       Help for "stackit beta telemetry-router instance update"
      --labels stringToString   Labels in key=value format, separated by commas. Replaces all existing labels. Example: --labels "key1=value1,key2=value2". (default [])
```

### Options inherited from parent commands

```
  -y, --assume-yes[=true|false]   If set, skips all confirmation prompts
      --async[=true|false]        If set, runs the command asynchronously
  -o, --output-format string      Output format, (one of: [json, pretty, none, yaml])
  -p, --project-id string         Project ID
      --region string             Target region for region-specific requests
      --verbosity string          Verbosity of the CLI, (one of: [debug, info, warning, error]) (default "info")
```

### SEE ALSO

* [stackit beta telemetry-router instance](./stackit_beta_telemetry-router_instance.md)	 - Provides functionality for Telemetry Router instances

