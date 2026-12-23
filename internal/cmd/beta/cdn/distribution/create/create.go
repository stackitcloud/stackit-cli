package create

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
	cdn "github.com/stackitcloud/stackit-sdk-go/services/cdn/v1api"

	"github.com/stackitcloud/stackit-cli/internal/pkg/args"
	"github.com/stackitcloud/stackit-cli/internal/pkg/errors"
	"github.com/stackitcloud/stackit-cli/internal/pkg/examples"
	"github.com/stackitcloud/stackit-cli/internal/pkg/flags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/globalflags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/print"
	"github.com/stackitcloud/stackit-cli/internal/pkg/projectname"
	"github.com/stackitcloud/stackit-cli/internal/pkg/services/cdn/client"
	cdnUtils "github.com/stackitcloud/stackit-cli/internal/pkg/services/cdn/utils"
	"github.com/stackitcloud/stackit-cli/internal/pkg/types"
)

const (
	flagHTTP                           = "http"
	flagHTTPOriginURL                  = "http-origin-url"
	flagHTTPGeofencing                 = "http-geofencing"
	flagHTTPOriginRequestHeaders       = "http-origin-request-headers"
	flagBucket                         = "bucket"
	flagBucketURL                      = "bucket-url"
	flagBucketCredentialsAccessKeyID   = "bucket-credentials-access-key-id" //nolint:gosec // linter false positive
	flagBucketPassword                 = "bucket-password"
	flagBucketRegion                   = "bucket-region"
	flagBlockedCountries               = "blocked-countries"
	flagBlockedIPs                     = "blocked-ips"
	flagCacheKeyHeaders                = "cache-key-headers"
	flagCacheQueryStringVary           = "cache-query-string-vary"
	flagCacheQueryStringVaryParameters = "cache-query-string-vary-parameters"
	flagDefaultCacheDuration           = "default-cache-duration"
	flagForwardHostHeader              = "forward-host-header"
	flagLabels                         = "labels"
	flagLoki                           = "loki"
	flagLokiUsername                   = "loki-username"
	flagLokiPassword                   = "loki-password"
	flagLokiPushURL                    = "loki-push-url"
	flagMonthlyLimitBytes              = "monthly-limit-bytes"
	flagOptimizer                      = "optimizer"
	flagRedirects                      = "redirects"
	flagStripResponseCookies           = "strip-response-cookies"
	flagTLSEnable10                    = "tls-enable-1-0"
	flagTLSEnable11                    = "tls-enable-1-1"
	flagWAF                            = "waf"
)

var (
	flagRegion = flags.StringEnumSliceFlag(
		"regions",
		cdn.AllowedRegionEnumValues,
		"Regions in which content should be cached, multiple values accepted,",
	)
	httpChildFlags   = []string{flagHTTPOriginURL, flagHTTPOriginRequestHeaders, flagHTTPGeofencing}
	bucketChildFlags = []string{flagBucketURL, flagBucketCredentialsAccessKeyID, flagBucketPassword, flagBucketRegion}
	lokiChildFlags   = []string{flagLokiUsername, flagLokiPassword, flagLokiPushURL}
)

type httpInputModel struct {
	OriginURL            string
	Geofencing           *map[string][]string
	OriginRequestHeaders *map[string]string
}

type bucketInputModel struct {
	URL         string
	AccessKeyID string
	Password    string
	Region      string
}

type lokiInputModel struct {
	Username string
	Password string
	PushURL  string
}

type inputModel struct {
	*globalflags.GlobalFlagModel
	Regions              []cdn.Region
	HTTP                 *httpInputModel
	Bucket               *bucketInputModel
	BlockedCountries     []string
	BlockedIPs           []string
	CacheConfig          *cdn.CacheConfigCreate
	DefaultCacheDuration string
	ForwardHostHeader    *bool
	Labels               *map[string]string
	MonthlyLimitBytes    *int64
	Loki                 *lokiInputModel
	Optimizer            bool
	Redirects            *cdn.RedirectConfig
	StripResponseCookies *bool
	TLS                  *cdn.TlsConfig
	WAF                  *cdn.WafConfig
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a CDN distribution",
		Long:  "Create a CDN distribution for a given originUrl in multiple regions.",
		Args:  args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`Create a CDN distribution with an HTTP backend`,
				`$ stackit beta cdn distribution create --http  --http-origin-url https://example.com \
--regions AF,EU`,
			),
			examples.NewExample(
				`Create a CDN distribution with an Object Storage backend`,
				`$ stackit beta cdn distribution create --bucket --bucket-url https://bucket.example.com \
--bucket-credentials-access-key-id yyyy --bucket-password - --bucket-region EU \
--regions AF,EU`,
			),
			examples.NewExample(
				`Create a CDN distribution passing the password via stdin`,
				`$ cat secret.txt | stackit beta cdn distribution create -y --project-id xxx \
--bucket --bucket-url https://bucket.example.com --bucket-credentials-access-key-id yyyy --bucket-password - --bucket-region EU \
--regions AF,EU`,
			),
			examples.NewExample(
				`Create a CDN distribution with WAF and redirect configurations from JSON files`,
				`$ stackit beta cdn distribution create --http --http-origin-url https://example.com \
--regions EU --waf @./waf.json --redirects @./redirects.json`,
			),
		),
		PreRun: func(cmd *cobra.Command, _ []string) {
			httpEnabled := flags.FlagToBoolValue(params.Printer, cmd, flagHTTP)
			bucketEnabled := flags.FlagToBoolValue(params.Printer, cmd, flagBucket)
			// either flagHTTP or flagBucket must be set, depending on which we mark other flags as required
			if httpEnabled && !bucketEnabled {
				err := cmd.MarkFlagRequired(flagHTTPOriginURL)
				cobra.CheckErr(err)
			} else if bucketEnabled && !httpEnabled {
				err := flags.MarkFlagsRequired(cmd, flagBucketURL, flagBucketCredentialsAccessKeyID, flagBucketRegion)
				cobra.CheckErr(err)
			}
			// if user uses loki, mark related flags as required
			if flags.FlagToBoolValue(params.Printer, cmd, flagLoki) {
				err := flags.MarkFlagsRequired(cmd, flagLokiUsername, flagLokiPushURL)
				cobra.CheckErr(err)
			}
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.Background()

			model, err := parseInput(params.Printer, cmd, args)
			if err != nil {
				return err
			}

			apiClient, err := client.ConfigureClient(params.Printer, params.CliVersion)
			if err != nil {
				return err
			}

			projectLabel, err := projectname.GetProjectName(ctx, params.Printer, params.Clients.ResourcemanagerV0Client, cmd)
			if err != nil {
				params.Printer.Debug(print.ErrorLevel, "get project name: %v", err)

				projectLabel = model.ProjectId
			}

			prompt := fmt.Sprintf("Are you sure you want to create a CDN distribution for project %q?", projectLabel)

			err = params.Printer.PromptForConfirmation(prompt)
			if err != nil {
				return err
			}

			req := buildRequest(ctx, model, apiClient)

			resp, err := req.Execute()
			if err != nil {
				return fmt.Errorf("create CDN distribution: %w", err)
			}

			return outputResult(params.Printer, model.OutputFormat, projectLabel, resp)
		},
	}
	configureFlags(cmd, params)

	return cmd
}

func configureFlags(cmd *cobra.Command, params *types.CmdParams) {
	flagRegion.Register(cmd)
	cmd.Flags().Bool(flagHTTP, false, "Use HTTP backend")
	cmd.Flags().String(flagHTTPOriginURL, "", "Origin URL for HTTP backend")
	cmd.Flags().StringSlice(flagHTTPOriginRequestHeaders, []string{}, "Origin request headers for HTTP backend in the format 'HeaderName: HeaderValue', repeatable. WARNING: do not store sensitive values in the headers!")
	cmd.Flags().StringArray(flagHTTPGeofencing, []string{}, "Geofencing rules for HTTP backend in the format 'https://example.com US,DE'. URL and countries have to be quoted. Repeatable.")
	cmd.Flags().Bool(flagBucket, false, "Use Object Storage backend")
	cmd.Flags().String(flagBucketURL, "", "Bucket URL for Object Storage backend")
	cmd.Flags().String(flagBucketCredentialsAccessKeyID, "", "Access Key ID for Object Storage backend")

	bucketPassword := flags.SecretFlag(flagBucketPassword, params)
	cmd.Flags().Var(bucketPassword, flagBucketPassword, bucketPassword.Usage())
	cmd.Flags().String(flagBucketRegion, "", "Region for Object Storage backend")
	cmd.Flags().StringSlice(flagBlockedCountries, []string{}, "Comma-separated list of ISO 3166-1 alpha-2 country codes to block (e.g., 'US,DE,FR')")
	cmd.Flags().StringSlice(flagBlockedIPs, []string{}, "Comma-separated list of IPv4 addresses to block (e.g., '10.0.0.8,127.0.0.1')")
	cmd.Flags().StringSlice(flagCacheKeyHeaders, []string{}, "Comma-separated list of HTTP request header names that participate in the cache key")
	cmd.Flags().Bool(flagCacheQueryStringVary, false, "Vary the cache by the request query string")
	cmd.Flags().StringSlice(flagCacheQueryStringVaryParameters, []string{}, "Comma-separated allowlist of query-string parameter names that participate in the cache key when query-string vary is enabled")
	cmd.Flags().String(flagDefaultCacheDuration, "", "ISO8601 duration string for default cache duration (e.g., 'PT1H30M' for 1 hour and 30 minutes)")
	cmd.Flags().Bool(flagForwardHostHeader, false, "Forward the 'Host' header to the origin")
	cmd.Flags().StringToString(flagLabels, nil, "Labels are key-value string pairs which can be attached to a distribution. E.g. '--labels key1=value1,key2=value2,...'")
	cmd.Flags().Bool(flagLoki, false, "Enable Loki log sink for the CDN distribution")
	cmd.Flags().String(flagLokiUsername, "", "Username for log sink")

	lokiPassword := flags.SecretFlag(flagLokiPassword, params)
	cmd.Flags().Var(lokiPassword, flagLokiPassword, lokiPassword.Usage())
	cmd.Flags().String(flagLokiPushURL, "", "Push URL for log sink")
	cmd.Flags().Int64(flagMonthlyLimitBytes, 0, "Monthly limit in bytes for the CDN distribution")
	cmd.Flags().Bool(flagOptimizer, false, "Enable optimizer for the CDN distribution (paid feature).")

	cmd.Flags().Var(flags.ReadFromFileFlag(), flagRedirects, `Redirect configuration (JSON). Can be a string or a file path, if prefixed with "@" (example: @./redirects.json).`)
	cmd.Flags().Bool(flagStripResponseCookies, false, "Prevent origin-level cookies from being forwarded to the end user")
	cmd.Flags().Bool(flagTLSEnable10, false, "Allow connections using TLS 1.0 (discouraged for security reasons)")
	cmd.Flags().Bool(flagTLSEnable11, false, "Allow connections using TLS 1.1 (discouraged for security reasons)")
	cmd.Flags().Var(flags.ReadFromFileFlag(), flagWAF, `WAF configuration (JSON, requires "mode", "type", and "enabledRuleIds"). Can be a string or a file path, if prefixed with "@" (example: @./waf.json).`)
	cmd.MarkFlagsMutuallyExclusive(flagHTTP, flagBucket)
	cmd.MarkFlagsOneRequired(flagHTTP, flagBucket)

	for _, h := range append([]string{flagHTTP}, httpChildFlags...) {
		for _, b := range append([]string{flagBucket}, bucketChildFlags...) {
			cmd.MarkFlagsMutuallyExclusive(h, b)
		}
	}

	err := flags.MarkFlagsRequired(cmd, flagRegion.Name())
	cobra.CheckErr(err)
}

func validateParentFlags(p *print.Printer, cmd *cobra.Command) error {
	groups := []struct {
		parent   string
		children []string
	}{
		{flagHTTP, httpChildFlags},
		{flagBucket, bucketChildFlags},
		{flagLoki, lokiChildFlags},
	}

	for _, g := range groups {
		if flags.FlagToBoolValue(p, cmd, g.parent) {
			continue
		}

		for _, child := range g.children {
			if cmd.Flags().Changed(child) {
				return &errors.DependingFlagIsMissing{MissingFlag: g.parent, SetFlag: child}
			}
		}
	}

	return nil
}

func parseInput(p *print.Printer, cmd *cobra.Command, _ []string) (*inputModel, error) {
	globalFlags := globalflags.Parse(p, cmd)
	if globalFlags.ProjectId == "" {
		return nil, &errors.ProjectIdError{}
	}

	if err := validateParentFlags(p, cmd); err != nil {
		return nil, err
	}

	if !flags.FlagToBoolValue(p, cmd, flagHTTP) && !flags.FlagToBoolValue(p, cmd, flagBucket) {
		return nil, &errors.RequiredMutuallyExclusiveFlagsError{Flags: []string{"--" + flagHTTP, "--" + flagBucket}}
	}

	var http *httpInputModel
	if flags.FlagToBoolValue(p, cmd, flagHTTP) {
		originURL := flags.FlagToStringValue(p, cmd, flagHTTPOriginURL)

		var geofencing *map[string][]string

		geofencingInput := flags.FlagToStringArrayValue(p, cmd, flagHTTPGeofencing)
		if geofencingInput != nil {
			geofencing = cdnUtils.ParseGeofencing(p, geofencingInput)
		}

		var originRequestHeaders *map[string]string

		originRequestHeadersInput := flags.FlagToStringSliceValue(p, cmd, flagHTTPOriginRequestHeaders)
		if originRequestHeadersInput != nil {
			originRequestHeaders = cdnUtils.ParseOriginRequestHeaders(p, originRequestHeadersInput)
		}

		http = &httpInputModel{
			OriginURL:            originURL,
			Geofencing:           geofencing,
			OriginRequestHeaders: originRequestHeaders,
		}
	}

	var bucket *bucketInputModel
	if flags.FlagToBoolValue(p, cmd, flagBucket) {
		bucketURL := flags.FlagToStringValue(p, cmd, flagBucketURL)
		accessKeyID := flags.FlagToStringValue(p, cmd, flagBucketCredentialsAccessKeyID)
		region := flags.FlagToStringValue(p, cmd, flagBucketRegion)

		password, err := flags.ResolveSecretFlagWithAutoPrompt(p, cmd, flagBucketPassword) //nolint:staticcheck // Deprecated: preserve automatic prompting until 2027-04 (STACKITCLI-549).
		if err != nil {
			return nil, err
		}

		if password == nil || *password == "" {
			return nil, fmt.Errorf("--%s must not be empty", flagBucketPassword)
		}

		bucket = &bucketInputModel{
			URL:         bucketURL,
			AccessKeyID: accessKeyID,
			Password:    *password,
			Region:      region,
		}
	}

	blockedCountries := flags.FlagToStringSliceValue(p, cmd, flagBlockedCountries)
	blockedIPs := flags.FlagToStringSliceValue(p, cmd, flagBlockedIPs)
	cacheDuration := flags.FlagToStringValue(p, cmd, flagDefaultCacheDuration)
	forwardHostHeader := flags.FlagToBoolPointer(p, cmd, flagForwardHostHeader)
	labels := flags.FlagToStringToStringPointer(p, cmd, flagLabels)
	monthlyLimit := flags.FlagToInt64Pointer(p, cmd, flagMonthlyLimitBytes)
	stripResponseCookies := flags.FlagToBoolPointer(p, cmd, flagStripResponseCookies)

	cacheKeyHeaders := flags.FlagToStringSlicePointer(p, cmd, flagCacheKeyHeaders)
	cacheQueryStringVary := flags.FlagToBoolPointer(p, cmd, flagCacheQueryStringVary)
	cacheQueryStringVaryParams := flags.FlagToStringSlicePointer(p, cmd, flagCacheQueryStringVaryParameters)

	var cacheConfig *cdn.CacheConfigCreate
	if cacheKeyHeaders != nil || cacheQueryStringVary != nil || cacheQueryStringVaryParams != nil {
		cacheConfig = &cdn.CacheConfigCreate{
			QueryStringVaryEnabled: cacheQueryStringVary,
		}
		if cacheKeyHeaders != nil {
			cacheConfig.CacheKeyHeaders = *cacheKeyHeaders
		}

		if cacheQueryStringVaryParams != nil {
			cacheConfig.QueryStringVaryParameters = *cacheQueryStringVaryParams
		}
	}

	tlsEnable10 := flags.FlagToBoolPointer(p, cmd, flagTLSEnable10)
	tlsEnable11 := flags.FlagToBoolPointer(p, cmd, flagTLSEnable11)

	var tlsConfig *cdn.TlsConfig
	if tlsEnable10 != nil || tlsEnable11 != nil {
		tlsConfig = &cdn.TlsConfig{
			EnableTls10: tlsEnable10 != nil && *tlsEnable10,
			EnableTls11: tlsEnable11 != nil && *tlsEnable11,
		}
	}

	redirects, err := cdnUtils.ParseJSONFlag[cdn.RedirectConfig](p, cmd, flagRedirects)
	if err != nil {
		return nil, err
	}

	waf, err := cdnUtils.ParseJSONFlag[cdn.WafConfig](p, cmd, flagWAF)
	if err != nil {
		return nil, err
	}

	var loki *lokiInputModel
	if flags.FlagToBoolValue(p, cmd, flagLoki) {
		loki = &lokiInputModel{
			Username: flags.FlagToStringValue(p, cmd, flagLokiUsername),
			PushURL:  flags.FlagToStringValue(p, cmd, flagLokiPushURL),
		}

		password, err := flags.ResolveSecretFlagWithAutoPrompt(p, cmd, flagLokiPassword) //nolint:staticcheck // Deprecated: preserve automatic prompting until 2027-04 (STACKITCLI-549).
		if err != nil {
			return nil, err
		}

		if password == nil || *password == "" {
			return nil, fmt.Errorf("--%s must not be empty", flagLokiPassword)
		}

		loki.Password = *password
	}

	optimizer := flags.FlagToBoolValue(p, cmd, flagOptimizer)

	model := inputModel{
		GlobalFlagModel:      globalFlags,
		Regions:              flagRegion.Get(),
		HTTP:                 http,
		Bucket:               bucket,
		BlockedCountries:     blockedCountries,
		BlockedIPs:           blockedIPs,
		CacheConfig:          cacheConfig,
		DefaultCacheDuration: cacheDuration,
		ForwardHostHeader:    forwardHostHeader,
		Labels:               labels,
		MonthlyLimitBytes:    monthlyLimit,
		Loki:                 loki,
		Optimizer:            optimizer,
		Redirects:            redirects,
		StripResponseCookies: stripResponseCookies,
		TLS:                  tlsConfig,
		WAF:                  waf,
	}

	return &model, nil
}

func buildRequest(ctx context.Context, model *inputModel, apiClient *cdn.APIClient) cdn.ApiCreateDistributionRequest {
	req := apiClient.DefaultAPI.CreateDistribution(ctx, model.ProjectId)

	var backend cdn.CreateDistributionPayloadBackend
	if model.HTTP != nil {
		backend = cdn.CreateDistributionPayloadBackend{
			HttpBackendCreate: &cdn.HttpBackendCreate{
				Geofencing:           model.HTTP.Geofencing,
				OriginRequestHeaders: model.HTTP.OriginRequestHeaders,
				OriginUrl:            model.HTTP.OriginURL,
				Type:                 "http",
			},
		}
	} else {
		backend = cdn.CreateDistributionPayloadBackend{
			BucketBackendCreate: &cdn.BucketBackendCreate{
				BucketUrl: model.Bucket.URL,
				Credentials: *cdn.NewBucketCredentials(
					model.Bucket.AccessKeyID,
					model.Bucket.Password,
				),
				Region: model.Bucket.Region,
				Type:   "bucket",
			},
		}
	}

	payload := cdn.NewCreateDistributionPayload(
		backend,
		model.Regions,
	)
	if len(model.BlockedCountries) > 0 {
		payload.BlockedCountries = model.BlockedCountries
	}

	if len(model.BlockedIPs) > 0 {
		payload.BlockedIps = model.BlockedIPs
	}

	if model.DefaultCacheDuration != "" {
		payload.DefaultCacheDuration = new(model.DefaultCacheDuration)
	}

	payload.CacheConfig = model.CacheConfig
	payload.ForwardHostHeader = model.ForwardHostHeader
	payload.Labels = model.Labels
	payload.Redirects = model.Redirects
	payload.StripResponseCookies = model.StripResponseCookies
	payload.Tls = model.TLS
	payload.Waf = model.WAF

	if model.Loki != nil {
		payload.LogSink = &cdn.CreateDistributionPayloadLogSink{
			LokiLogSinkCreate: &cdn.LokiLogSinkCreate{
				Credentials: cdn.LokiLogSinkCredentials{
					Password: model.Loki.Password,
					Username: model.Loki.Username,
				},
				PushUrl: model.Loki.PushURL,
				Type:    "loki",
			},
		}
	}

	payload.MonthlyLimitBytes = model.MonthlyLimitBytes
	if model.Optimizer {
		payload.Optimizer = &cdn.Optimizer{
			Enabled: true,
		}
	}

	return req.CreateDistributionPayload(*payload)
}

func outputResult(p *print.Printer, outputFormat, projectLabel string, resp *cdn.CreateDistributionResponse) error {
	if resp == nil {
		return fmt.Errorf("create distribution response is nil")
	}

	return p.OutputResult(outputFormat, resp, func() error {
		p.Outputf("Created CDN distribution for %q. ID: %s\n", projectLabel, resp.Distribution.Id)
		return nil
	})
}
