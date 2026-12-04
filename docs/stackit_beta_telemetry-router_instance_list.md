## stackit beta telemetry-router instance list

Lists Telemetry Router instances

### Synopsis

Lists Telemetry Router instances within the project.

```
stackit beta telemetry-router instance list [flags]
```

### Examples

```
  List all Telemetry Router instances
  $ stackit beta telemetry-router instance list

  List the first 10 Telemetry Router instances
  $ stackit beta telemetry-router instance list --limit=10
```

### Options

```
  -h, --help[=true|false]   Help for "stackit beta telemetry-router instance list"
      --limit int           Limit the output to the first n elements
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

* [stackit beta telemetry-router instance](./stackit_beta_telemetry-router_instance.md)	 - Provides functionality for Telemetry Router instances

