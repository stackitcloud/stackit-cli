## stackit beta telemetry-link organization create

Creates a Telemetry Link within the specified organization

### Synopsis

Creates a Telemetry Link within the specified organization.

```
stackit beta telemetry-link organization create [flags]
```

### Examples

```
  Create a Telemetry Link with name "my-link" for organization with ID "xxx" and for telemetry router with ID "yyy", reading the access token from stdin
  $ stackit beta telemetry-link organization create --display-name my-link --organization-id xxx --telemetry-router-id yyy --access-token -

  Create a Telemetry Link with name "my-link" for organization with ID "xxx" and for telemetry router with ID "yyy", and labels
  $ stackit beta telemetry-link organization create --display-name my-link --organization-id xxx --telemetry-router-id yyy --labels env=prod,team=sre --access-token @./token.txt

  Create a Telemetry Link with name "my-link" for organization with ID "xxx" and for telemetry router with ID "yyy", and disable routing
  $ stackit beta telemetry-link organization create --display-name my-link --organization-id xxx --telemetry-router-id yyy --enabled=false --access-token @./token.txt
```

### Options

```
      --access-token secret          The access token of the Telemetry Router instance. Access-Token. Use @<file> to read from a file (example: @./secret.txt), or - to read from stdin (hidden input on a terminal). Literal values are not supported.
      --description string           The description of the Telemetry Link resource
      --display-name string          The displayed name of the Telemetry Link resource
      --enabled[=true|false]         Enable routing through the link to a telemetry router (default true)
  -h, --help[=true|false]            Help for "stackit beta telemetry-link organization create"
      --labels stringToString        Labels in key=value format, separated by commas. Example: --labels key1=value1,key2=value2. (default [])
      --organization-id string       STACKIT organization ID associated with the Telemetry Link resource
      --telemetry-router-id string   The ID of the telemetry-router to route the telemetry data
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

* [stackit beta telemetry-link organization](./stackit_beta_telemetry-link_organization.md)	 - Provides functionality for Telemetry Link within the organization

