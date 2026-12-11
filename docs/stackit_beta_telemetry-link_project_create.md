## stackit beta telemetry-link project create

Creates a Telemetry Link within the specified project

### Synopsis

Creates a Telemetry Link within the specified project.

```
stackit beta telemetry-link project create [flags]
```

### Examples

```
  Create a Telemetry Link with name "my-link" for the globally set project and for telemetry router with ID "xxx", reading the access token from stdin
  $ stackit beta telemetry-link project create --display-name my-link --telemetry-router-id xxx --access-token -

  Create a Telemetry Link with name "my-link" for the project with ID "xxx" and for telemetry router with ID "yyy". --project-id explicitly sets the project within Telemetry Link will be created
  $ stackit beta telemetry-link project create --display-name my-link --project-id xxx --telemetry-router-id yyy --access-token @./token.txt

  Create a Telemetry Link with name "my-link" for the globally set project and for telemetry router with ID "xxx", and labels
  $ stackit beta telemetry-link project create --display-name my-link --telemetry-router-id xxx --labels env=prod,team=sre --access-token @./token.txt

  Create a Telemetry Link with name "my-link" for the globally set project and for telemetry router with ID "xxx", and disable routing
  $ stackit beta telemetry-link project create --display-name my-link --telemetry-router-id xxx --enabled=false --access-token @./token.txt
```

### Options

```
      --access-token secret          The access token of the Telemetry Router instance. Access-Token. Use @<file> to read from a file (example: @./secret.txt), or - to read from stdin (hidden input on a terminal). Literal values are not supported.
      --description string           The description of the Telemetry Link resource
      --display-name string          The displayed name of the Telemetry Link resource
      --enabled[=true|false]         Enable routing through the link to a telemetry router (default true)
  -h, --help[=true|false]            Help for "stackit beta telemetry-link project create"
      --labels stringToString        Labels in key=value format, separated by commas. Example: --labels key1=value1,key2=value2. (default [])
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

* [stackit beta telemetry-link project](./stackit_beta_telemetry-link_project.md)	 - Provides functionality for Telemetry Link within the project

