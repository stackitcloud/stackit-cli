## stackit beta telemetry-link organization backflush-job create

Creates a backflush job for the Telemetry Link of the specified organization

### Synopsis

Creates a backflush job for the Telemetry Link of the specified organization.

```
stackit beta telemetry-link organization backflush-job create [flags]
```

### Examples

```
  Create a backflush job with the display name "job-1" for the Telemetry Link for the organization with ID "xxx"
  $ stackit beta telemetry-link organization backflush-job create --organization-id xxx --display-name job-1

  Create a backflush job with a description for the organization with ID "xxx"
  $ stackit beta telemetry-link organization backflush-job create --organization-id xxx --display-name job-1 --description "Backflush job for organization"
```

### Options

```
      --description string       Description of the backflush job
      --display-name string      Display name of the backflush job
  -h, --help[=true|false]        Help for "stackit beta telemetry-link organization backflush-job create"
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

* [stackit beta telemetry-link organization backflush-job](./stackit_beta_telemetry-link_organization_backflush-job.md)	 - Provides functionality for backflush jobs for Telemetry Link within the organization

