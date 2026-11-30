## stackit beta telemetry-router instance describe

Shows details of a Telemetry Router instance

### Synopsis

Shows details of a Telemetry Router instance

```
stackit beta telemetry-router instance describe INSTANCE_ID [flags]
```

### Examples

```
  Get details of a Telemetry Router instance with ID "xxx"
  $ stackit beta telemetry-router instance describe xxx

  Get details of a Telemetry Router instance with ID "xxx" in JSON format
  $ stackit beta telemetry-router instance describe xxx --output-format json
```

### Options

```
  -h, --help[=true|false]   Help for "stackit beta telemetry-router instance describe"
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

