## stackit beta telemetry-link project update

Updates a Telemetry Link within the specified project

### Synopsis

Updates a Telemetry Link within the specified project.

```
stackit beta telemetry-link project update [flags]
```

### Examples

```
  Update a Telemetry Link with name "my-new-link" for the globally set project
  $ stackit beta telemetry-link project update --display-name my-new-link

  Update the labels of a Telemetry Link for the globally set project
  $ stackit beta telemetry-link project update --labels env=prod,team=sre

  Update a Telemetry Link with new access token for the globally set project
  $ stackit beta telemetry-link project update --access-token @./token.txt

  Update a Telemetry Link with new telemetry router ID "xxx" for the globally set project
  $ stackit beta telemetry-link project update --telemetry-router-id xxx
```

### Options

```
      --access-token secret          The access token of the Telemetry Router instance. Access-Token. Use @<file> to read from a file (example: @./secret.txt), or - to read from stdin (hidden input on a terminal). Literal values are not supported.
      --description string           The description of the Telemetry Link resource
      --display-name string          The displayed name of the Telemetry Link resource
      --enabled[=true|false]         Enable routing through the link to a telemetry router (default true)
  -h, --help[=true|false]            Help for "stackit beta telemetry-link project update"
      --labels stringToString        Labels in key=value format, separated by commas. Replaces all existing labels. Example: --labels "key1=value1,key2=value2". (default [])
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

