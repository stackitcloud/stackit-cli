## stackit beta cdn distribution update

Update a CDN distribution

### Synopsis

Update a CDN distribution by its ID, allowing replacement of its regions.

```
stackit beta cdn distribution update [flags]
```

### Examples

```
  update a CDN distribution with ID "xxx" to not use optimizer
  $ stackit beta cdn distribution update xxx --optimizer=false
```

### Options

```
      --blocked-countries strings                                Comma-separated list of ISO 3166-1 alpha-2 country codes to block (e.g., 'US,DE,FR')
      --blocked-ips strings                                      Comma-separated list of IPv4 addresses to block (e.g., '10.0.0.8,127.0.0.1')
      --bucket[=true|false]                                      Use Object Storage backend
      --bucket-credentials-access-key-id string                  Access Key ID for Object Storage backend
      --bucket-password secret                                   Bucket-Password. Use @<file> to read from a file (example: @./secret.txt), or - to read from stdin (hidden input on a terminal). Literal values are not supported.
      --bucket-region string                                     Region for Object Storage backend
      --bucket-url string                                        Bucket URL for Object Storage backend
      --cache-key-headers strings                                Comma-separated list of HTTP request header names that participate in the cache key
      --cache-query-string-vary[=true|false]                     Vary the cache by the request query string
      --cache-query-string-vary-parameters strings               Comma-separated allowlist of query-string parameter names that participate in the cache key when query-string vary is enabled
      --default-cache-duration string                            ISO8601 duration string for default cache duration (e.g., 'PT1H30M' for 1 hour and 30 minutes)
      --forward-host-header[=true|false]                         Forward the 'Host' header to the origin
  -h, --help[=true|false]                                        Help for "stackit beta cdn distribution update"
      --http[=true|false]                                        Use HTTP backend
      --http-geofencing stringArray                              Geofencing rules for HTTP backend in the format 'https://example.com US,DE'. URL and countries have to be quoted. Repeatable.
      --http-origin-request-headers strings                      Origin request headers for HTTP backend in the format 'HeaderName: HeaderValue', repeatable. WARNING: do not store sensitive values in the headers!
      --http-origin-url string                                   Origin URL for HTTP backend
      --labels stringToString                                    Labels are key-value string pairs which can be attached to a distribution. E.g. '--labels key1=value1,key2=value2,...' (default [])
      --labels-to-remove strings                                 Comma-separated list of label keys to remove
      --loki[=true|false]                                        Enable Loki log sink for the CDN distribution
      --loki-password secret                                     Loki-Password. Use @<file> to read from a file (example: @./secret.txt), or - to read from stdin (hidden input on a terminal). Literal values are not supported.
      --loki-push-url string                                     Push URL for log sink
      --loki-username string                                     Username for log sink
      --monthly-limit-bytes int                                  Monthly limit in bytes for the CDN distribution
      --optimizer[=true|false]                                   Enable optimizer for the CDN distribution (paid feature).
      --redirects string                                         Redirect configuration (JSON). Can be a string or a file path, if prefixed with "@" (example: @./redirects.json).
      --regions strings                                          Regions in which content should be cached, (multiple of: [EU, US, AF, SA, ASIA]) (default [])
      --remove-cache-key-headers[=true|false]                    Clear the cache key headers list
      --remove-cache-query-string-vary-parameters[=true|false]   Clear the query-string vary parameters allowlist
      --remove-default-cache-duration[=true|false]               Unset the default cache duration
      --remove-log-sink[=true|false]                             Remove the log sink configuration
      --remove-monthly-limit-bytes[=true|false]                  Unset the monthly limit in bytes
      --remove-redirects[=true|false]                            Remove all redirect rules
      --strip-response-cookies[=true|false]                      Prevent origin-level cookies from being forwarded to the end user
      --tls-enable-1-0[=true|false]                              Allow connections using TLS 1.0 (discouraged for security reasons)
      --tls-enable-1-1[=true|false]                              Allow connections using TLS 1.1 (discouraged for security reasons)
      --waf string                                               WAF configuration patch (JSON). Can be a string or a file path, if prefixed with "@" (example: @./waf.json).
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

* [stackit beta cdn distribution](./stackit_beta_cdn_distribution.md)	 - Manage CDN distributions

