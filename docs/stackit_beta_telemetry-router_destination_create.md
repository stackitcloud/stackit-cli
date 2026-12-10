## stackit beta telemetry-router destination create

Creates a Telemetry Router destination

### Synopsis

Creates a destination for a Telemetry Router instance.
The payload can be provided as a JSON string or a file path prefixed with "@".
The "config" field is a discriminated union: exactly one of "openTelemetry" or "s3" must be set, matching the "configType".

```
stackit beta telemetry-router destination create [flags]
```

### Examples

```
  Create a destination on Telemetry Router instance "xxx" using an API payload sourced from the file "./payload.json"
  $ stackit beta telemetry-router destination create --payload @./payload.json --instance-id xxx

  Create a destination on Telemetry Router instance "xxx" using an API payload provided as a JSON string
  $ stackit beta telemetry-router destination create --payload "{...}" --instance-id xxx

  Generate a payload with default values, and adapt it with custom values for the different configuration options
  $ stackit beta telemetry-router destination generate-payload --config-type s3 --file-path ./payload.json
  <Modify payload in file, if needed>
  $ stackit beta telemetry-router destination create --payload @./payload.json --instance-id xxx
```

### Options

```
  -h, --help[=true|false]    Help for "stackit beta telemetry-router destination create"
      --instance-id string   ID of the Telemetry Router instance
      --payload string       Request payload (JSON). Can be a string or a file path, if prefixed with "@". Example: @./payload.json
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

