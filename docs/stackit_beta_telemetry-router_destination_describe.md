## stackit beta telemetry-router destination describe

Shows details of a Telemetry Router destination

### Synopsis

Shows details of a Telemetry Router destination.

```
stackit beta telemetry-router destination describe DESTINATION_ID [flags]
```

### Examples

```
  Show details of a Telemetry Router destination with ID "xxx"
  $ stackit beta telemetry-router destination describe xxx --instance-id yyy

  Show details of a Telemetry Router destination with ID "xxx" in JSON format
  $ stackit beta telemetry-router destination describe xxx --instance-id yyy --output-format json
```

### Options

```
  -h, --help[=true|false]    Help for "stackit beta telemetry-router destination describe"
      --instance-id string   ID of the Telemetry Router instance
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

* [stackit beta telemetry-router destination](./stackit_beta_telemetry-router_destination.md)	 - Provides functionality for Telemetry Router destinations

