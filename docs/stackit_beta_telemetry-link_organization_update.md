## stackit beta telemetry-link organization update

Updates a Telemetry Link within the specified organization

### Synopsis

Updates a Telemetry Link within the specified organization.

```
stackit beta telemetry-link organization update [flags]
```

### Examples

```
  Update a Telemetry Link with name "my-new-link" for organization with ID "xxx"
  $ stackit beta telemetry-link organization update --display-name my-new-link --organization-id xxx

  Update the labels of a Telemetry Link for organization with ID "xxx"
  $ stackit beta telemetry-link organization update --labels env=prod,team=sre --organization-id xxx

  Update a Telemetry Link with new access token for organization with ID "xxx"
  $ stackit beta telemetry-link organization update --organization-id xxx --access-token @./token.txt

  Update a Telemetry Link with new telemetry router ID "xxx" for organization with ID "yyy"
  $ stackit beta telemetry-link organization update --organization-id yyy --telemetry-router-id xxx
```

### Options

```
      --access-token secret          The access token of the Telemetry Router instance. Access-Token. Use @<file> to read from a file (example: @./secret.txt), or - to read from stdin (hidden input on a terminal). Literal values are not supported.
      --description string           The description of the Telemetry Link resource
      --display-name string          The displayed name of the Telemetry Link resource
      --enabled[=true|false]         Enable routing through the link to a telemetry router (default true)
  -h, --help[=true|false]            Help for "stackit beta telemetry-link organization update"
      --labels stringToString        Labels in key=value format, separated by commas. Replaces all existing labels. Example: --labels "key1=value1,key2=value2". (default [])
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

