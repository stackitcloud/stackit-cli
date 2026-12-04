## stackit beta telemetry-router access-token list

Lists all Telemetry Router access tokens of an instance

### Synopsis

Lists all Telemetry Router access tokens of an instance.

```
stackit beta telemetry-router access-token list [flags]
```

### Examples

```
  Lists all access tokens of the Telemetry Router instance "xxx"
  $ stackit beta telemetry-router access-token list --instance-id xxx

  Lists all access tokens in JSON format
  $ stackit beta telemetry-router access-token list --instance-id xxx --output-format json

  Lists up to 10 access tokens
  $ stackit beta telemetry-router access-token list --instance-id xxx --limit 10
```

### Options

```
  -h, --help[=true|false]    Help for "stackit beta telemetry-router access-token list"
      --instance-id string   ID of the Telemetry Router instance
      --limit int            Maximum number of entries to list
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

