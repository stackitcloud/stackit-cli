package describe

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/spf13/cobra"
	sdkUtils "github.com/stackitcloud/stackit-sdk-go/core/utils"
	cdn "github.com/stackitcloud/stackit-sdk-go/services/cdn/v1api"

	"github.com/stackitcloud/stackit-cli/internal/pkg/args"
	"github.com/stackitcloud/stackit-cli/internal/pkg/errors"
	"github.com/stackitcloud/stackit-cli/internal/pkg/examples"
	"github.com/stackitcloud/stackit-cli/internal/pkg/flags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/globalflags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/print"
	"github.com/stackitcloud/stackit-cli/internal/pkg/services/cdn/client"
	"github.com/stackitcloud/stackit-cli/internal/pkg/tables"
	"github.com/stackitcloud/stackit-cli/internal/pkg/types"
	"github.com/stackitcloud/stackit-cli/internal/pkg/utils"
)

const distributionIDArg = "DISTRIBUTION_ID_ARG"
const flagWithWaf = "with-waf"

type inputModel struct {
	*globalflags.GlobalFlagModel
	DistributionID string
	WithWAF        bool
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "describe",
		Short: "Describe a CDN distribution",
		Long:  "Describe a CDN distribution by its ID.",
		Args:  args.SingleArg(distributionIDArg, utils.ValidateUUID),
		Example: examples.Build(
			examples.NewExample(
				`Get details of a CDN distribution with ID "xxx"`,
				`$ stackit beta cdn distribution describe xxx`,
			),
			examples.NewExample(
				`Get details of a CDN, including WAF details, for ID "xxx"`,
				`$ stackit beta cdn distribution describe xxx --with-waf`,
			),
		),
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

			req := buildRequest(ctx, model, apiClient)

			resp, err := req.Execute()
			if err != nil {
				return fmt.Errorf("read distribution: %w", err)
			}

			return outputResult(params.Printer, model.OutputFormat, resp)
		},
	}
	configureFlags(cmd)

	return cmd
}

func configureFlags(cmd *cobra.Command) {
	cmd.Flags().Bool(flagWithWaf, false, "Include WAF details in the distribution description")
}

func parseInput(p *print.Printer, cmd *cobra.Command, inputArgs []string) (*inputModel, error) {
	globalFlags := globalflags.Parse(p, cmd)
	if globalFlags.ProjectId == "" {
		return nil, &errors.ProjectIdError{}
	}

	model := &inputModel{
		GlobalFlagModel: globalFlags,
		DistributionID:  inputArgs[0],
		WithWAF:         flags.FlagToBoolValue(p, cmd, flagWithWaf),
	}
	p.DebugInputModel(model)

	return model, nil
}

func buildRequest(ctx context.Context, model *inputModel, apiClient *cdn.APIClient) cdn.ApiGetDistributionRequest {
	return apiClient.DefaultAPI.GetDistribution(ctx, model.ProjectId, model.DistributionID).WithWafStatus(model.WithWAF)
}

func outputResult(p *print.Printer, outputFormat string, distribution *cdn.GetDistributionResponse) error {
	if distribution == nil {
		return fmt.Errorf("distribution response is empty")
	}

	return p.OutputResult(outputFormat, distribution, func() error {
		d := distribution.Distribution

		var content []tables.Table

		content = append(content, buildDistributionTable(&d))

		if d.Config.Redirects != nil && len(d.Config.Redirects.Rules) > 0 {
			content = append(content, buildRedirectsTable(d.Config.Redirects))
		}

		if d.Waf != nil || hasWAFConfigDetails(&d.Config.Waf) {
			content = append(content, buildWAFTable(&d))
		}

		err := tables.DisplayTables(p, content)
		if err != nil {
			return fmt.Errorf("display table: %w", err)
		}

		return nil
	})
}

func buildDistributionTable(d *cdn.Distribution) tables.Table {
	regions := strings.Join(sdkUtils.EnumSliceToStringSlice(d.Config.Regions), ", ")

	defaultCacheDuration := ""
	if d.Config.DefaultCacheDuration.IsSet() && d.Config.DefaultCacheDuration.Get() != nil {
		defaultCacheDuration = *d.Config.DefaultCacheDuration.Get()
	}

	logSinkPushUrl := ""
	if d.Config.LogSink != nil && d.Config.LogSink.LokiLogSink != nil && d.Config.LogSink.LokiLogSink.PushUrl != "" {
		logSinkPushUrl = d.Config.LogSink.LokiLogSink.PushUrl
	}

	monthlyLimitBytes := ""
	if d.Config.MonthlyLimitBytes.IsSet() && d.Config.MonthlyLimitBytes.Get() != nil {
		monthlyLimitBytes = fmt.Sprintf("%d", *d.Config.MonthlyLimitBytes.Get())
	}

	optimizerEnabled := ""
	if d.Config.Optimizer != nil {
		optimizerEnabled = fmt.Sprintf("%t", d.Config.Optimizer.Enabled)
	}

	table := tables.NewTable()
	table.SetTitle("Distribution")
	table.AddRow("ID", d.Id)
	table.AddSeparator()
	table.AddRow("STATUS", d.Status)
	table.AddSeparator()
	table.AddRow("REGIONS", regions)
	table.AddSeparator()
	table.AddRow("CREATED AT", d.CreatedAt)
	table.AddSeparator()
	table.AddRow("UPDATED AT", d.UpdatedAt)
	table.AddSeparator()
	table.AddRow("PROJECT ID", d.ProjectId)
	table.AddSeparator()

	if len(d.Errors) > 0 {
		var errorDescriptions []string
		for _, err := range d.Errors {
			errorDescriptions = append(errorDescriptions, err.En)
		}

		table.AddRow("ERRORS", strings.Join(errorDescriptions, "\n"))
		table.AddSeparator()
	}

	if d.Config.Backend.BucketBackend != nil {
		b := d.Config.Backend.BucketBackend

		table.AddRow("BACKEND TYPE", "BUCKET")
		table.AddSeparator()
		table.AddRow("BUCKET URL", b.BucketUrl)
		table.AddSeparator()
		table.AddRow("BUCKET REGION", b.Region)
		table.AddSeparator()
	} else if d.Config.Backend.HttpBackend != nil {
		h := d.Config.Backend.HttpBackend

		var geofencing []string
		if h.Geofencing != nil {
			for k, v := range h.Geofencing {
				geofencing = append(geofencing, fmt.Sprintf("%s: %s", k, strings.Join(v, ", ")))
			}
		}

		slices.Sort(geofencing)
		table.AddRow("BACKEND TYPE", "HTTP")
		table.AddSeparator()
		table.AddRow("HTTP ORIGIN URL", h.OriginUrl)
		table.AddSeparator()

		if h.OriginRequestHeaders != nil {
			table.AddRow("HTTP ORIGIN REQUEST HEADERS", utils.JoinStringMap(h.OriginRequestHeaders, ": ", ", "))
			table.AddSeparator()
		}

		table.AddRow("HTTP GEOFENCING PROPERTIES", strings.Join(geofencing, "\n"))
		table.AddSeparator()
	}

	table.AddRow("BLOCKED COUNTRIES", strings.Join(d.Config.BlockedCountries, ", "))
	table.AddSeparator()
	table.AddRow("BLOCKED IPS", strings.Join(d.Config.BlockedIps, ", "))
	table.AddSeparator()

	if len(d.Config.CacheConfig.CacheKeyHeaders) > 0 {
		table.AddRow("CACHE KEY HEADERS", strings.Join(d.Config.CacheConfig.CacheKeyHeaders, ", "))
		table.AddSeparator()
	}

	table.AddRow("QUERY STRING VARY ENABLED", d.Config.CacheConfig.QueryStringVaryEnabled)
	table.AddSeparator()

	if len(d.Config.CacheConfig.QueryStringVaryParameters) > 0 {
		table.AddRow("QUERY STRING VARY PARAMETERS", strings.Join(d.Config.CacheConfig.QueryStringVaryParameters, ", "))
		table.AddSeparator()
	}

	table.AddRow("DEFAULT CACHE DURATION", defaultCacheDuration)
	table.AddSeparator()
	table.AddRow("FORWARD HOST HEADER", d.Config.ForwardHostHeader)
	table.AddSeparator()

	if d.Config.Labels != nil && len(*d.Config.Labels) > 0 {
		table.AddRow("LABELS", utils.JoinStringMap(*d.Config.Labels, "=", ", "))
		table.AddSeparator()
	}

	table.AddRow("LOG SINK PUSH URL", logSinkPushUrl)
	table.AddSeparator()
	table.AddRow("MONTHLY LIMIT (BYTES)", monthlyLimitBytes)
	table.AddSeparator()
	table.AddRow("OPTIMIZER ENABLED", optimizerEnabled)
	table.AddSeparator()
	table.AddRow("STRIP RESPONSE COOKIES", d.Config.StripResponseCookies)
	table.AddSeparator()
	table.AddRow("TLS 1.0 ENABLED", d.Config.Tls.EnableTls10)
	table.AddSeparator()
	table.AddRow("TLS 1.1 ENABLED", d.Config.Tls.EnableTls11)
	table.AddSeparator()

	if d.Config.Waf.Mode != "" {
		table.AddRow("WAF MODE", d.Config.Waf.Mode)
		table.AddSeparator()
	}

	if d.Config.Waf.Type != "" {
		table.AddRow("WAF TYPE", d.Config.Waf.Type)
		table.AddSeparator()
	}

	if d.Config.Waf.ParanoiaLevel != nil {
		table.AddRow("WAF PARANOIA LEVEL", *d.Config.Waf.ParanoiaLevel)
		table.AddSeparator()
	}

	return table
}

func buildRedirectsTable(redirects *cdn.RedirectConfig) tables.Table {
	table := tables.NewTable()
	table.SetTitle("Redirects")
	table.SetHeader("TARGET URL", "STATUS CODE", "ENABLED", "DESCRIPTION", "MATCH CONDITION", "MATCHERS")

	for _, rule := range redirects.Rules {
		enabled := true
		if rule.Enabled != nil {
			enabled = *rule.Enabled
		}

		description := ""
		if rule.Description != nil {
			description = *rule.Description
		}

		matchCondition := cdn.MATCHCONDITION_ANY
		if rule.RuleMatchCondition != nil {
			matchCondition = *rule.RuleMatchCondition
		}

		var matchers []string
		for _, m := range rule.Matchers {
			matchers = append(matchers, strings.Join(m.Values, ", "))
		}

		table.AddRow(rule.TargetUrl, rule.StatusCode, enabled, description, matchCondition, strings.Join(matchers, "; "))
	}

	return table
}

func hasWAFConfigDetails(waf *cdn.WafConfig) bool {
	return len(waf.AllowedHttpMethods) > 0 ||
		len(waf.AllowedHttpVersions) > 0 ||
		len(waf.AllowedRequestContentTypes) > 0 ||
		len(waf.EnabledRuleCollectionIds) > 0 ||
		len(waf.DisabledRuleCollectionIds) > 0 ||
		len(waf.LogOnlyRuleCollectionIds) > 0 ||
		len(waf.EnabledRuleGroupIds) > 0 ||
		len(waf.DisabledRuleGroupIds) > 0 ||
		len(waf.LogOnlyRuleGroupIds) > 0 ||
		len(waf.EnabledRuleIds) > 0 ||
		len(waf.DisabledRuleIds) > 0 ||
		len(waf.LogOnlyRuleIds) > 0
}

func buildWAFTable(d *cdn.Distribution) tables.Table {
	table := tables.NewTable()
	table.SetTitle("WAF")

	addSliceRow := func(label string, values []string) {
		if len(values) > 0 {
			table.AddRow(label, strings.Join(values, ", "))
			table.AddSeparator()
		}
	}

	wafCfg := &d.Config.Waf
	addSliceRow("ALLOWED HTTP METHODS", wafCfg.AllowedHttpMethods)
	addSliceRow("ALLOWED HTTP VERSIONS", wafCfg.AllowedHttpVersions)
	addSliceRow("ALLOWED REQUEST CONTENT TYPES", wafCfg.AllowedRequestContentTypes)
	addSliceRow("ENABLED RULE COLLECTIONS", wafCfg.EnabledRuleCollectionIds)
	addSliceRow("DISABLED RULE COLLECTIONS", wafCfg.DisabledRuleCollectionIds)
	addSliceRow("LOG-ONLY RULE COLLECTIONS", wafCfg.LogOnlyRuleCollectionIds)
	addSliceRow("ENABLED RULE GROUPS", wafCfg.EnabledRuleGroupIds)
	addSliceRow("DISABLED RULE GROUPS", wafCfg.DisabledRuleGroupIds)
	addSliceRow("LOG-ONLY RULE GROUPS", wafCfg.LogOnlyRuleGroupIds)
	addSliceRow("CONFIGURED ENABLED RULES", wafCfg.EnabledRuleIds)
	addSliceRow("CONFIGURED DISABLED RULES", wafCfg.DisabledRuleIds)
	addSliceRow("CONFIGURED LOG-ONLY RULES", wafCfg.LogOnlyRuleIds)

	if d.Waf != nil {
		disabled := make([]string, 0, len(d.Waf.DisabledRules))
		for _, rule := range d.Waf.DisabledRules {
			disabled = append(disabled, rule.Id)
		}

		addSliceRow("DISABLED RULE IDS", disabled)

		enabled := make([]string, 0, len(d.Waf.EnabledRules))
		for _, rule := range d.Waf.EnabledRules {
			enabled = append(enabled, rule.Id)
		}

		addSliceRow("ENABLED RULE IDS", enabled)

		logOnly := make([]string, 0, len(d.Waf.LogOnlyRules))
		for _, rule := range d.Waf.LogOnlyRules {
			logOnly = append(logOnly, rule.Id)
		}

		addSliceRow("LOG-ONLY RULE IDS", logOnly)
	}

	return table
}
