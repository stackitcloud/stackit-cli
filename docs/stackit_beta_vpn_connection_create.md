## stackit beta vpn connection create

Creates a VPN connection

### Synopsis

Creates a VPN connection.

```
stackit beta vpn connection create [flags]
```

### Examples

```
  Create a VPN connection
  $ stackit beta vpn connection create --gateway-id yyy --display-name my-connection --tunnel-1-remote-address 1.2.3.4 --tunnel-1-pre-shared-key @./tunnel-1-psk.txt --tunnel-1-phase-1-dh-groups modp2048 --tunnel-1-phase-1-encryption-algorithms aes256 --tunnel-1-phase-1-integrity-algorithms sha2_256 --tunnel-1-phase-2-encryption-algorithms aes256 --tunnel-1-phase-2-integrity-algorithms sha2_256 --tunnel-2-remote-address 5.6.7.8 --tunnel-2-pre-shared-key @./tunnel-2-psk.txt --tunnel-2-phase-1-dh-groups modp2048 --tunnel-2-phase-1-encryption-algorithms aes256 --tunnel-2-phase-1-integrity-algorithms sha2_256 --tunnel-2-phase-2-encryption-algorithms aes256 --tunnel-2-phase-2-integrity-algorithms sha2_256
```

### Options

```
      --display-name string                              Required: A user friendly name for the connection.
      --enabled[=true|false]                             Enable the connection (default true)
      --gateway-id string                                Required: Gateway ID
  -h, --help[=true|false]                                Help for "stackit beta vpn connection create"
      --labels stringToString                            Map of custom labels. Key and values must be a string with max 63 chars, start/end with alphanumeric. The key of a label follows the same rules as the LabelValue except that it cannot be empty. (example: foo=bar) (default [])
      --local-subnets strings                            Defaults to 0.0.0.0/0 for Route-based VPN configurations. Mandatory for Policy-based.
      --remote-subnets strings                           Defaults to 0.0.0.0/0 for Route-based VPN configurations. Mandatory for Policy-based.
      --static-routes strings                            Use this for route-based VPN.
      --tunnel-1-bgp-remote-asn int                      Tunnel 1 BGP Remote ASN.
                                                         ASN for private use (reserved by IANA), both 16Bit and 32Bit ranges are valid (RFC 6996).
      --tunnel-1-peering-local-address string            Tunnel 1 Peering Local Address.
                                                         The peering object defines the point-to-point IP configuration for the Tunnel Interface. These addresses serve as next-hop identifiers and are used for BGP peering sessions and can be used in Static Route-Based connectivity.
      --tunnel-1-peering-remote-address string           Tunnel 1 Peering Remote Address
      --tunnel-1-phase-1-dh-groups strings               Tunnel 1 Phase 1 DH Groups.
                                                         The Diffie-Hellman Group. Required, except if AEAD algorithms are selected. (multiple of: [modp1024, modp2048, ecp256, ecp384, modp2048s256]) (default [])
      --tunnel-1-phase-1-encryption-algorithms strings   Required: Tunnel 1 Phase 1 Encryption Algorithms (multiple of: [aes256, aes128gcm16, aes256gcm16]) (default [])
      --tunnel-1-phase-1-integrity-algorithms strings    Required: Tunnel 1 Phase 1 Integrity Algorithms (multiple of: [sha1, sha2_256, sha2_384, sha2_512]) (default [])
      --tunnel-1-phase-1-rekey-time int32                Tunnel 1 Phase 1 Rekey Time.
                                                         Time to schedule a IKE re-keying (in seconds).
      --tunnel-1-phase-2-dh-groups strings               Tunnel 1 Phase 2 DH Groups (multiple of: [modp1024, modp2048, ecp256, ecp384, modp2048s256]) (default [])
      --tunnel-1-phase-2-dpd-action string               Tunnel 1 Phase 2 DPD Action.
                                                         Action to perform for this CHILD_SA on DPD timeout. "clear": Closes the CHILD_SA and does not take further action. "restart": immediately tries to re-negotiate the CILD_SA under a fresh IKE_SA. (one of: [clear, restart])
      --tunnel-1-phase-2-encryption-algorithms strings   Required: Tunnel 1 Phase 2 Encryption Algorithms (multiple of: [aes256, aes128gcm16, aes256gcm16]) (default [])
      --tunnel-1-phase-2-integrity-algorithms strings    Required: Tunnel 1 Phase 2 Integrity Algorithms (multiple of: [sha1, sha2_256, sha2_384, sha2_512]) (default [])
      --tunnel-1-phase-2-rekey-time int32                Tunnel 1 Phase 2 Rekey Time.
                                                         Time to schedule a Child SA re-keying (in seconds).
      --tunnel-1-phase-2-start-action string             Tunnel 1 Phase 2 Start Action.
                                                         Action to perform after loading the connection configuration. "none": The connection will be loaded but needs to be manually initiated. "start": initiates the connection actively. (one of: [none, start])
      --tunnel-1-pre-shared-key secret                   Required: Tunnel-1-Pre-Shared-Key. Use @<file> to read from a file (example: @./secret.txt), or - to read from stdin (hidden input on a terminal). Literal values are not supported.
      --tunnel-1-remote-address string                   Tunnel 1 Remote Address
      --tunnel-2-bgp-remote-asn int                      Tunnel 2 BGP Remote ASN
      --tunnel-2-peering-local-address string            Tunnel 2 Peering Local Address.
                                                         The peering object defines the point-to-point IP configuration for the Tunnel Interface. These addresses serve as next-hop identifiers and are used for BGP peering sessions and can be used in Static Route-Based connectivity.
      --tunnel-2-peering-remote-address string           Tunnel 2 Peering Remote Address
      --tunnel-2-phase-1-dh-groups strings               Tunnel 2 Phase 1 DH Groups
                                                         The Diffie-Hellman Group. Required, except if AEAD algorithms are selected. (multiple of: [modp1024, modp2048, ecp256, ecp384, modp2048s256]) (default [])
      --tunnel-2-phase-1-encryption-algorithms strings   Required: Tunnel 2 Phase 1 Encryption Algorithms (multiple of: [aes256, aes128gcm16, aes256gcm16]) (default [])
      --tunnel-2-phase-1-integrity-algorithms strings    Required: Tunnel 2 Phase 1 Integrity Algorithms (multiple of: [sha1, sha2_256, sha2_384, sha2_512]) (default [])
      --tunnel-2-phase-1-rekey-time int32                Tunnel 2 Phase 1 Rekey Time.
                                                         Time to schedule a IKE re-keying (in seconds).
      --tunnel-2-phase-2-dh-groups strings               Tunnel 2 Phase 2 DH Groups (multiple of: [modp1024, modp2048, ecp256, ecp384, modp2048s256]) (default [])
      --tunnel-2-phase-2-dpd-action string               Tunnel 2 Phase 2 DPD Action.
                                                         Action to perform for this CHILD_SA on DPD timeout. "clear": Closes the CHILD_SA and does not take further action. "restart": immediately tries to re-negotiate the CILD_SA under a fresh IKE_SA. (one of: [clear, restart])
      --tunnel-2-phase-2-encryption-algorithms strings   Required: Tunnel 2 Phase 2 Encryption Algorithms (multiple of: [aes256, aes128gcm16, aes256gcm16]) (default [])
      --tunnel-2-phase-2-integrity-algorithms strings    Required: Tunnel 2 Phase 2 Integrity Algorithms (multiple of: [sha1, sha2_256, sha2_384, sha2_512]) (default [])
      --tunnel-2-phase-2-rekey-time int32                Tunnel 2 Phase 2 Rekey Time.
                                                         Time to schedule a Child SA re-keying (in seconds).
      --tunnel-2-phase-2-start-action string             Tunnel 2 Phase 2 Start Action.
                                                         Default: "start"
                                                         Enum: "none" "start"
                                                         Action to perform after loading the connection configuration. "none": The connection will be loaded but needs to be manually initiated. "start": initiates the connection actively. (one of: [none, start])
      --tunnel-2-pre-shared-key secret                   Required: Tunnel-2-Pre-Shared-Key. Use @<file> to read from a file (example: @./secret.txt), or - to read from stdin (hidden input on a terminal). Literal values are not supported.
      --tunnel-2-remote-address string                   Tunnel 2 Remote Address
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

