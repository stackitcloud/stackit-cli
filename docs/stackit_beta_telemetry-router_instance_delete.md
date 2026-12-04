## stackit beta telemetry-router instance delete

Deletes the given Telemetry Router instance

### Synopsis

Deletes the given Telemetry Router instance.

```
stackit beta telemetry-router instance delete INSTANCE_ID [flags]
```

### Examples

```
  Delete a Telemetry Router instance with ID "xxx"
  $ stackit beta telemetry-router instance delete "xxx"
```

### Options

```
  -h, --help[=true|false]   Help for "stackit beta telemetry-router instance delete"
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

