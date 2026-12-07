## stackit beta telemetry-router access-token create

Creates a Telemetry Router access token

### Synopsis

Creates a Telemetry Router access token.

```
stackit beta telemetry-router access-token create [flags]
```

### Examples

```
  Create an access token with the display name "access-token-1" for the Telemetry Router instance "xxx"
  $ stackit beta telemetry-router access-token create --display-name access-token-1 --instance-id xxx

  Create an access token with a description
  $ stackit beta telemetry-router access-token create --display-name access-token-1 --instance-id xxx --description "Access token for service"

  Create an access token which expires in 30 days
  $ stackit beta telemetry-router access-token create --display-name access-token-1 --instance-id xxx --ttl 30
```

### Options

```
      --description string    Description of the access token
      --display-name string   Display name for the access token
  -h, --help[=true|false]     Help for "stackit beta telemetry-router access-token create"
      --instance-id string    ID of the Telemetry Router instance
      --ttl int32             Time-to-live (TTL) in days for the access token. If not set, the token will not expire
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

