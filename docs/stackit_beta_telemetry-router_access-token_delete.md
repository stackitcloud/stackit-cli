## stackit beta telemetry-router access-token delete

Deletes a Telemetry Router access token

### Synopsis

Deletes a Telemetry Router access token.

```
stackit beta telemetry-router access-token delete ACCESS_TOKEN_ID [flags]
```

### Examples

```
  Delete access token with ID "xxx" for the Telemetry Router instance "yyy"
  $ stackit beta telemetry-router access-token delete xxx --instance-id yyy
```

### Options

```
  -h, --help[=true|false]    Help for "stackit beta telemetry-router access-token delete"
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

* [stackit beta telemetry-router access-token](./stackit_beta_telemetry-router_access-token.md)	 - Provides functionality for Telemetry Router access tokens

