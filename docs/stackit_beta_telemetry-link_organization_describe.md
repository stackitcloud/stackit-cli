## stackit beta telemetry-link organization describe

Shows details of a Telemetry Link within the specified organization

### Synopsis

Shows details of a Telemetry Link within the specified organization.

```
stackit beta telemetry-link organization describe [flags]
```

### Examples

```
  Get details of a Telemetry Link for organization with ID "xxx"
  $ stackit beta telemetry-link organization describe --organization-id xxx

  Get details of a Telemetry Link for organization with ID "xxx" in JSON format
  $ stackit beta telemetry-link organization describe --organization-id xxx --output-format json
```

### Options

```
  -h, --help[=true|false]        Help for "stackit beta telemetry-link organization describe"
      --organization-id string   STACKIT organization ID associated with the Telemetry Link resource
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

