## stackit beta telemetry-link folder update

Updates a Telemetry Link within the specified folder

### Synopsis

Updates a Telemetry Link within the specified folder.

```
stackit beta telemetry-link folder update [flags]
```

### Examples

```
  Update a Telemetry Link with name "my-new-link" for folder with ID "xxx"
  $ stackit beta telemetry-link folder update --display-name my-new-link --folder-id xxx

  Update the labels of a Telemetry Link for folder with ID "xxx"
  $ stackit beta telemetry-link folder update --labels env=prod,team=sre --folder-id xxx

  Update a Telemetry Link with new access token for folder with ID "xxx"
  $ stackit beta telemetry-link folder update --folder-id xxx --access-token @./newtoken.txt

  Update a Telemetry Link with new telemetry router ID "xxx" for folder with ID "yyy"
  $ stackit beta telemetry-link folder update --folder-id yyy --telemetry-router-id xxx
```

### Options

```
      --access-token secret          The access token of the Telemetry Router instance. Access-Token. Use @<file> to read from a file (example: @./secret.txt), or - to read from stdin (hidden input on a terminal). Literal values are not supported.
      --description string           The description of the Telemetry Link resource
      --display-name string          The displayed name of the Telemetry Link resource
      --enabled[=true|false]         Enable routing through the link to a telemetry router (default true)
      --folder-id string             STACKIT folder ID associated with the Telemetry Link resource
  -h, --help[=true|false]            Help for "stackit beta telemetry-link folder update"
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

* [stackit beta telemetry-link folder](./stackit_beta_telemetry-link_folder.md)	 - Provides functionality for Telemetry Link within the folder

