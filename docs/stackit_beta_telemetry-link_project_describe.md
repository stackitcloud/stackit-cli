## stackit beta telemetry-link project describe

Shows details of a Telemetry Link within the specified project

### Synopsis

Shows details of a Telemetry Link within the specified project.

```
stackit beta telemetry-link project describe [flags]
```

### Examples

```
  Get details of a Telemetry Link for the globally set project
  $ stackit beta telemetry-link project describe

  Get details of a Telemetry Link for the globally set project in JSON format
  $ stackit beta telemetry-link project describe --output-format json
```

### Options

```
  -h, --help[=true|false]   Help for "stackit beta telemetry-link project describe"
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

