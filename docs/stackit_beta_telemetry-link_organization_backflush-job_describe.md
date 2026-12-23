## stackit beta telemetry-link organization backflush-job describe

Shows details of a backflush job for the Telemetry Link of the specified organization

### Synopsis

Shows details of a backflush job for the Telemetry Link of the specified organization.

```
stackit beta telemetry-link organization backflush-job describe BACKFLUSH_JOB_ID [flags]
```

### Examples

```
  Show details of a backflush job with ID "xxx" of the Telemetry Link for the organization with ID "yyy"
  $ stackit beta telemetry-link organization backflush-job describe xxx --organization-id yyy

  Show details of a backflush job with ID "xxx" for the organization with ID "yyy" in JSON format
  $ stackit beta telemetry-link organization backflush-job describe xxx --organization-id yyy --output-format json
```

### Options

```
  -h, --help[=true|false]        Help for "stackit beta telemetry-link organization backflush-job describe"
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

