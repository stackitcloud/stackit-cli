## stackit beta vpn connection list

Lists all VPN connections of a gateway

### Synopsis

Lists all VPN connections of a gateway.

```
stackit beta vpn connection list [flags]
```

### Examples

```
  List all VPN connections of a gateway
  $ stackit beta vpn connection list --gateway-id xxx

  List all VPN connections of a gateway with specific labels
  $ stackit beta vpn connection list --gateway-id xxx --label-selector key1=value1,key2=value2

  List up to 4 VPN connections of a gateway
  $ stackit beta vpn connection list --gateway-id xxx --limit 4
```

### Options

```
      --gateway-id string               Gateway ID
  -h, --help[=true|false]               Help for "stackit beta vpn connection list"
      --label-selector stringToString   Filter connections by labels in key=value format, separated by commas (default [])
      --limit int                       Maximum number of entries to list (client-side truncation)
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

* [stackit beta vpn connection](./stackit_beta_vpn_connection.md)	 - Provides functionality for VPN connections

