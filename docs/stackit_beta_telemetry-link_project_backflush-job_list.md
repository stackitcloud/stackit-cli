## stackit beta telemetry-link project backflush-job list

Lists all backflush jobs for the Telemetry Link of the specified project

### Synopsis

Lists all backflush jobs for the Telemetry Link of the specified project.

```
stackit beta telemetry-link project backflush-job list [flags]
```

### Examples

```
  Lists all backflush jobs of the Telemetry Link for the globally set project
  $ stackit beta telemetry-link project backflush-job list

  Lists all backflush jobs in JSON format
  $ stackit beta telemetry-link project backflush-job list --output-format json

  Lists up to 10 backflush jobs
  $ stackit beta telemetry-link project backflush-job list --limit 10
```

### Options

```
  -h, --help[=true|false]   Help for "stackit beta telemetry-link project backflush-job list"
      --limit int           Maximum number of entries to list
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

* [stackit beta telemetry-link project backflush-job](./stackit_beta_telemetry-link_project_backflush-job.md)	 - Provides functionality for backflush jobs for Telemetry Link within the project

