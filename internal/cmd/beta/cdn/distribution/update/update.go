package update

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
	"github.com/stackitcloud/stackit-cli/internal/pkg/utils"
)

const (
	argDistributionID                = "DISTRIBUTION_ID"
	flagHTTP                         = "http"
	flagHTTPOriginURL                = "http-origin-url"
	flagHTTPGeofencing               = "http-geofencing"
	flagHTTPOriginRequestHeaders     = "http-origin-request-headers"
	flagBucket                       = "bucket"
	flagBucketURL                    = "bucket-url"
	flagBucketCredentialsAccessKeyID = "bucket-credentials-access-key-id" //nolint:gosec // linter false positive
	flagBucketPassword               = "bucket-password"
	flagBucketRegion                 = "bucket-region"
	flagBlockedCountries             = "blocked-countries"
	flagBlockedIPs                   = "blocked-ips"
	flagDefaultCacheDuration         = "default-cache-duration"
	flagLoki                         = "loki"
	flagLokiUsername                 = "loki-username"
	flagLokiPassword                 = "loki-password"
	flagLokiPushURL                  = "loki-push-url"
	flagMonthlyLimitBytes            = "monthly-limit-bytes"
	flagOptimizer                    = "optimizer"
)

var (
	flagRegions = flags.StringEnumSliceFlag(
		"regions",
		cdn.AllowedRegionEnumValues,
		"Regions in which content should be cached,",
	)
	httpChildFlags   = []string{flagHTTPOriginURL, flagHTTPOriginRequestHeaders, flagHTTPGeofencing}
	bucketChildFlags = []string{flagBucketURL, flagBucketCredentialsAccessKeyID, flagBucketPassword, flagBucketRegion}
	lokiChildFlags   = []string{flagLokiUsername, flagLokiPassword, flagLokiPushURL}
)

type bucketInputModel struct {
	URL         string
	AccessKeyID string
	Password    string
	Region      string
}

type httpInputModel struct {
	Geofencing           *map[string][]string
	OriginRequestHeaders *map[string]string
	OriginURL            string
}

type lokiInputModel struct {
	Password string
	Username string
	PushURL  string
}

type inputModel struct {
	*globalflags.GlobalFlagModel
	DistributionID       string
	Regions              []cdn.Region
	Bucket               *bucketInputModel
	HTTP                 *httpInputModel
	BlockedCountries     []string
	BlockedIPs           []string
	DefaultCacheDuration string
	MonthlyLimitBytes    *int64
	Loki                 *lokiInputModel
	Optimizer            *bool
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update",
		Short: "Update a CDN distribution",
		Long:  "Update a CDN distribution by its ID, allowing replacement of its regions.",
		Args:  args.SingleArg(argDistributionID, utils.ValidateUUID),
		Example: examples.Build(
			examples.NewExample(
				`update a CDN distribution with ID "xxx" to not use optimizer`,
				`$ stackit beta cdn distribution update xxx --optimizer=false`,
			),
		),
		RunE: func(cmd *cobra.Command, inputArgs []string) error {
			ctx := context.Background()

			model, err := parseInput(params.Printer, cmd, inputArgs)
			if err != nil {
				return err
			}

			apiClient, err := client.ConfigureClient(params.Printer, params.CliVersion)
			if err != nil {
				return err
			}

			projectLabel, err := projectname.GetProjectName(ctx, params.Printer, params.CliVersion, cmd)
			if err != nil {
				params.Printer.Debug(print.ErrorLevel, "get project name: %v", err)

				projectLabel = model.ProjectId
			}

			prompt := fmt.Sprintf("Are you sure you want to update a CDN distribution for project %q?", projectLabel)

			err = params.Printer.PromptForConfirmation(prompt)
			if err != nil {
				return err
			}

			req := buildRequest(ctx, apiClient, model)

			resp, err := req.Execute()
			if err != nil {
				return fmt.Errorf("update CDN distribution: %w", err)
			}

			return outputResult(params.Printer, model.OutputFormat, projectLabel, resp)
		},
	}
	configureFlags(cmd, params)

	return cmd
}

func configureFlags(cmd *cobra.Command, params *types.CmdParams) {
	flagRegions.Register(cmd)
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
	cmd.Flags().String(flagDefaultCacheDuration, "", "ISO8601 duration string for default cache duration (e.g., 'PT1H30M' for 1 hour and 30 minutes)")
	cmd.Flags().Bool(flagLoki, false, "Enable Loki log sink for the CDN distribution")
	cmd.Flags().String(flagLokiUsername, "", "Username for log sink")

	lokiPassword := flags.SecretFlag(flagLokiPassword, params)
	cmd.Flags().Var(lokiPassword, flagLokiPassword, lokiPassword.Usage())
	cmd.Flags().String(flagLokiPushURL, "", "Push URL for log sink")
	cmd.Flags().Int64(flagMonthlyLimitBytes, 0, "Monthly limit in bytes for the CDN distribution")
	cmd.Flags().Bool(flagOptimizer, false, "Enable optimizer for the CDN distribution (paid feature).")

	for _, h := range append([]string{flagHTTP}, httpChildFlags...) {
		for _, b := range append([]string{flagBucket}, bucketChildFlags...) {
			cmd.MarkFlagsMutuallyExclusive(h, b)
		}
	}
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

func parseInput(p *print.Printer, cmd *cobra.Command, inputArgs []string) (*inputModel, error) {
	globalFlags := globalflags.Parse(p, cmd)
	if globalFlags.ProjectId == "" {
		return nil, &errors.ProjectIdError{}
	}

	distributionID := inputArgs[0]

	regions := flagRegions.Get()

	if err := validateParentFlags(p, cmd); err != nil {
		return nil, err
	}

	// Reject passwords that would otherwise be silently omitted from the API payload,
	// before resolving secrets or reading stdin.
	if cmd.Flags().Changed(flagBucketPassword) && flags.FlagToStringValue(p, cmd, flagBucketCredentialsAccessKeyID) == "" {
		return nil, fmt.Errorf("--%s requires a non-empty --%s", flagBucketPassword, flagBucketCredentialsAccessKeyID)
	}

	if cmd.Flags().Changed(flagLokiPassword) && flags.FlagToStringValue(p, cmd, flagLokiUsername) == "" {
		return nil, fmt.Errorf("--%s requires a non-empty --%s", flagLokiPassword, flagLokiUsername)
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
		bucket = &bucketInputModel{
			URL:         bucketURL,
			AccessKeyID: accessKeyID,
			Region:      region,
		}
		// Only credential replacements need a password. Other bucket patches must not read stdin.
		if accessKeyID != "" {
			password, err := flags.ResolveSecretFlagWithAutoPrompt(p, cmd, flagBucketPassword) //nolint:staticcheck // Deprecated: preserve automatic prompting until 2027-04 (STACKITCLI-549).
			if err != nil {
				return nil, err
			}

			if password == nil || *password == "" {
				return nil, fmt.Errorf("--%s must not be empty", flagBucketPassword)
			}

			bucket.Password = *password
		}
	}

	blockedCountries := flags.FlagToStringSliceValue(p, cmd, flagBlockedCountries)
	blockedIPs := flags.FlagToStringSliceValue(p, cmd, flagBlockedIPs)
	cacheDuration := flags.FlagToStringValue(p, cmd, flagDefaultCacheDuration)
	monthlyLimit := flags.FlagToInt64Pointer(p, cmd, flagMonthlyLimitBytes)

	var loki *lokiInputModel
	if flags.FlagToBoolValue(p, cmd, flagLoki) {
		loki = &lokiInputModel{
			Username: flags.FlagToStringValue(p, cmd, flagLokiUsername),
			PushURL:  flags.FlagToStringValue(p, cmd, flagLokiPushURL),
		}
		// A push URL patch does not replace credentials unless a username is set.
		if loki.Username != "" {
			password, err := flags.ResolveSecretFlagWithAutoPrompt(p, cmd, flagLokiPassword) //nolint:staticcheck // Deprecated: preserve automatic prompting until 2027-04 (STACKITCLI-549).
			if err != nil {
				return nil, err
			}

			if password == nil || *password == "" {
				return nil, fmt.Errorf("--%s must not be empty", flagLokiPassword)
			}

			loki.Password = *password
		}
	}

	var optimizer *bool
	if cmd.Flags().Changed(flagOptimizer) {
		o := flags.FlagToBoolValue(p, cmd, flagOptimizer)
		optimizer = &o
	}

	model := inputModel{
		GlobalFlagModel:      globalFlags,
		DistributionID:       distributionID,
		Regions:              regions,
		HTTP:                 http,
		Bucket:               bucket,
		BlockedCountries:     blockedCountries,
		BlockedIPs:           blockedIPs,
		DefaultCacheDuration: cacheDuration,
		MonthlyLimitBytes:    monthlyLimit,
		Loki:                 loki,
		Optimizer:            optimizer,
	}

	p.DebugInputModel(model)

	return &model, nil
}

func buildRequest(ctx context.Context, apiClient *cdn.APIClient, model *inputModel) cdn.ApiPatchDistributionRequest {
	req := apiClient.DefaultAPI.PatchDistribution(ctx, model.ProjectId, model.DistributionID)
	payload := cdn.NewPatchDistributionPayload()
	cfg := &cdn.ConfigPatch{}

	payload.Config = cfg
	if len(model.Regions) > 0 {
		cfg.Regions = model.Regions
	}

	if model.Bucket != nil {
		bucket := &cdn.BucketBackendPatch{
			Type: "bucket",
		}

		cfg.Backend = &cdn.ConfigPatchBackend{
			BucketBackendPatch: bucket,
		}
		if model.Bucket.URL != "" {
			bucket.BucketUrl = utils.Ptr(model.Bucket.URL)
		}

		if model.Bucket.AccessKeyID != "" {
			bucket.Credentials = cdn.NewBucketCredentials(
				model.Bucket.AccessKeyID,
				model.Bucket.Password,
			)
		}

		if model.Bucket.Region != "" {
			bucket.Region = utils.Ptr(model.Bucket.Region)
		}
	} else if model.HTTP != nil {
		http := &cdn.HttpBackendPatch{
			Type: "http",
		}

		cfg.Backend = &cdn.ConfigPatchBackend{
			HttpBackendPatch: http,
		}
		if model.HTTP.OriginRequestHeaders != nil {
			http.OriginRequestHeaders = model.HTTP.OriginRequestHeaders
		}

		if model.HTTP.Geofencing != nil {
			http.Geofencing = model.HTTP.Geofencing
		}

		if model.HTTP.OriginURL != "" {
			http.OriginUrl = utils.Ptr(model.HTTP.OriginURL)
		}
	}

	if len(model.BlockedCountries) > 0 {
		cfg.BlockedCountries = model.BlockedCountries
	}

	if len(model.BlockedIPs) > 0 {
		cfg.BlockedIps = model.BlockedIPs
	}

	if model.DefaultCacheDuration != "" {
		cfg.DefaultCacheDuration = *cdn.NewNullableString(&model.DefaultCacheDuration)
	}

	if model.MonthlyLimitBytes != nil && *model.MonthlyLimitBytes > 0 {
		cfg.MonthlyLimitBytes = *cdn.NewNullableInt64(model.MonthlyLimitBytes)
	}

	if model.Loki != nil {
		loki := &cdn.LokiLogSinkPatch{}
		logSink := cdn.LokiLogSinkPatchAsConfigPatchLogSink(loki)
		cfg.LogSink = *cdn.NewNullableConfigPatchLogSink(&logSink)

		if model.Loki.PushURL != "" {
			loki.PushUrl = utils.Ptr(model.Loki.PushURL)
		}

		if model.Loki.Username != "" {
			loki.Credentials = cdn.NewLokiLogSinkCredentials(
				model.Loki.Password,
				model.Loki.Username,
			)
		}
	}

	if model.Optimizer != nil {
		cfg.Optimizer = &cdn.OptimizerPatch{
			Enabled: model.Optimizer,
		}
	}

	req = req.PatchDistributionPayload(*payload)

	return req
}

func outputResult(p *print.Printer, outputFormat, projectLabel string, resp *cdn.PatchDistributionResponse) error {
	if resp == nil {
		return fmt.Errorf("update distribution response is empty")
	}

	return p.OutputResult(outputFormat, resp, func() error {
		p.Outputf("Updated CDN distribution for %q. ID: %s\n", projectLabel, resp.Distribution.Id)
		return nil
	})
}
