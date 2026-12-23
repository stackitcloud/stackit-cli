package create

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/stackitcloud/stackit-cli/internal/pkg/types"

	"github.com/stackitcloud/stackit-cli/internal/pkg/args"
	cliErr "github.com/stackitcloud/stackit-cli/internal/pkg/errors"
	"github.com/stackitcloud/stackit-cli/internal/pkg/examples"
	"github.com/stackitcloud/stackit-cli/internal/pkg/flags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/globalflags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/print"
	"github.com/stackitcloud/stackit-cli/internal/pkg/projectname"
	"github.com/stackitcloud/stackit-cli/internal/pkg/services/redis/client"
	redisUtils "github.com/stackitcloud/stackit-cli/internal/pkg/services/redis/utils"
	"github.com/stackitcloud/stackit-cli/internal/pkg/spinner"
	"github.com/stackitcloud/stackit-cli/internal/pkg/utils"

	"github.com/spf13/cobra"
	redis "github.com/stackitcloud/stackit-sdk-go/services/redis/v2api"
	"github.com/stackitcloud/stackit-sdk-go/services/redis/v2api/wait"
)

const (
	// Deprecated: Will be removed after 2027-08-31.
	instanceNameFlag = "name"
	// Deprecated: Will be removed after 2027-08-31.
	enableMonitoringFlag = "enable-monitoring"
	// Deprecated: Will be removed after 2027-08-31.
	graphiteFlag = "graphite"
	// Deprecated: Will be removed after 2027-08-31.
	metricsFrequencyFlag = "metrics-frequency"
	// Deprecated: Will be removed after 2027-08-31.
	metricsPrefixFlag = "metrics-prefix"
	// Deprecated: Will be removed after 2027-08-31.
	monitoringInstanceIdFlag = "monitoring-instance-id"
	// Deprecated: Will be removed after 2027-08-31.
	sgwAclFlag = "acl"
	// Deprecated: Will be removed after 2027-08-31.
	syslogFlag = "syslog"
	// Deprecated: Will be removed after 2027-08-31.
	planIdFlag   = "plan-id"
	planNameFlag = "plan-name" // Deprecated: Will be removed after 2027-02-28. Use --plan-id instead.
	versionFlag  = "version"   // Deprecated: Will be removed after 2027-02-28. Use --plan-id instead.
)

// Deprecated: Will be removed after 2027-08-31.
type inputModel struct {
	*globalflags.GlobalFlagModel
	PlanName string
	Version  string

	InstanceName         string
	EnableMonitoring     *bool
	Graphite             *string
	MetricsFrequency     *int32
	MetricsPrefix        *string
	MonitoringInstanceId *string
	SgwAcl               *[]string
	Syslog               []string
	PlanId               *string
}

// Deprecated: Will be removed after 2027-08-31.
func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:        "create",
		Short:      "Creates a Redis instance",
		Long:       "Creates a Redis instance.",
		Deprecated: "\nCommand `stackit redis instance create` is deprecated and will be removed after 2027-08-31. Please use `stackit valkey instance create` instead.",
		Args:       args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`Create a Redis instance with name "my-instance" and specify plan by ID`,
				"$ stackit redis instance create --name my-instance --plan-id xxx"),
			examples.NewExample(
				`Create a Redis instance with name "my-instance" and specify IP range which is allowed to access it`,
				"$ stackit redis instance create --name my-instance --plan-id xxx --acl 1.2.3.0/24"),
		),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.Background()

			model, err := parseInput(params.Printer, cmd, args)
			if err != nil {
				return err
			}

			// Configure API client
			apiClient, err := client.ConfigureClient(params.Printer, params.CliVersion)
			if err != nil {
				return err
			}

			projectLabel, err := projectname.GetProjectName(ctx, params.Printer, params.Clients.ResourcemanagerV0Client, cmd)
			if err != nil {
				params.Printer.Debug(print.ErrorLevel, "get project name: %v", err)

				projectLabel = model.ProjectId
			}

			prompt := fmt.Sprintf("Are you sure you want to create a Redis instance for project %q?", projectLabel)

			err = params.Printer.PromptForConfirmation(prompt)
			if err != nil {
				return err
			}

			// Call API
			req, err := buildRequest(ctx, model, apiClient.DefaultAPI)
			if err != nil {
				var dsaInvalidPlanError *cliErr.DSAInvalidPlanError
				if !errors.As(err, &dsaInvalidPlanError) {
					return fmt.Errorf("build Redis instance creation request: %w", err)
				}

				return err
			}

			resp, err := req.Execute()
			if err != nil {
				return fmt.Errorf("create Redis instance: %w", err)
			}

			instanceId := resp.InstanceId

			// Wait for async operation, if async mode not enabled
			if !model.Async {
				err := spinner.Run(params.Printer, "Creating instance", func() error {
					_, err = wait.CreateInstanceWaitHandler(ctx, apiClient.DefaultAPI, model.ProjectId, model.Region, instanceId).WaitWithContext(ctx)
					return err
				})
				if err != nil {
					return fmt.Errorf("wait for Redis instance creation: %w", err)
				}
			}

			return outputResult(params.Printer, model, projectLabel, instanceId, resp)
		},
	}
	configureFlags(cmd)

	return cmd
}

// Deprecated: Will be removed after 2027-08-31.
func configureFlags(cmd *cobra.Command) {
	cmd.Flags().StringP(instanceNameFlag, "n", "", "Instance name")
	cmd.Flags().Bool(enableMonitoringFlag, false, "Enable monitoring")
	cmd.Flags().String(graphiteFlag, "", "Graphite host")
	cmd.Flags().Int32(metricsFrequencyFlag, 0, "Metrics frequency")
	cmd.Flags().String(metricsPrefixFlag, "", "Metrics prefix")
	cmd.Flags().Var(flags.UUIDFlag(), monitoringInstanceIdFlag, "Monitoring instance ID")
	cmd.Flags().Var(flags.CIDRSliceFlag(), sgwAclFlag, "List of IP networks in CIDR notation which are allowed to access this instance")
	cmd.Flags().StringSlice(syslogFlag, []string{}, "Syslog")
	cmd.Flags().Var(flags.UUIDFlag(), planIdFlag, "Plan ID")
	cmd.Flags().String(planNameFlag, "", "Plan name")
	cmd.Flags().String(versionFlag, "", "Instance Redis version")

	err := flags.MarkFlagsRequired(cmd, instanceNameFlag)
	cobra.CheckErr(err)

	err = cmd.Flags().MarkDeprecated(planNameFlag, "Will be removed after 2027-02-28. Use the --plan-id flag instead.")
	cobra.CheckErr(err)
	err = cmd.Flags().MarkDeprecated(versionFlag, "Will be removed after 2027-02-28. Use the --plan-id flag instead.")
	cobra.CheckErr(err)
}

// Deprecated: Will be removed after 2027-08-31.
func parseInput(p *print.Printer, cmd *cobra.Command, _ []string) (*inputModel, error) {
	globalFlags := globalflags.Parse(p, cmd)
	if globalFlags.ProjectId == "" {
		return nil, &cliErr.ProjectIdError{}
	}

	planId := flags.FlagToStringPointer(p, cmd, planIdFlag)
	planName := flags.FlagToStringValue(p, cmd, planNameFlag)
	version := flags.FlagToStringValue(p, cmd, versionFlag)

	if planId == nil && (planName == "" || version == "") {
		return nil, &cliErr.DSAInputPlanError{
			Cmd: cmd,
		}
	}

	if planId != nil && (planName != "" || version != "") {
		return nil, &cliErr.DSAInputPlanError{
			Cmd: cmd,
		}
	}

	model := inputModel{
		GlobalFlagModel:      globalFlags,
		InstanceName:         flags.FlagToStringValue(p, cmd, instanceNameFlag),
		EnableMonitoring:     flags.FlagToBoolPointer(p, cmd, enableMonitoringFlag),
		MonitoringInstanceId: flags.FlagToStringPointer(p, cmd, monitoringInstanceIdFlag),
		Graphite:             flags.FlagToStringPointer(p, cmd, graphiteFlag),
		MetricsFrequency:     flags.FlagToInt32Pointer(p, cmd, metricsFrequencyFlag),
		MetricsPrefix:        flags.FlagToStringPointer(p, cmd, metricsPrefixFlag),
		SgwAcl:               flags.FlagToStringSlicePointer(p, cmd, sgwAclFlag),
		Syslog:               flags.FlagToStringSliceValue(p, cmd, syslogFlag),
		PlanId:               planId,
		PlanName:             planName,
		Version:              version,
	}

	p.DebugInputModel(model)

	return &model, nil
}

// Deprecated: Will be removed after 2027-08-31.
func buildRequest(ctx context.Context, model *inputModel, apiClient redis.DefaultAPI) (redis.ApiCreateInstanceRequest, error) {
	req := apiClient.CreateInstance(ctx, model.ProjectId, model.Region)

	var planId string

	if model.PlanId == nil {
		// Deprecated: resolving a plan by --plan-name/--version will be removed after 2027-02-28. Use --plan-id instead.
		offerings, err := apiClient.ListOfferings(ctx, model.ProjectId, model.Region).Execute()
		if err != nil {
			return req, fmt.Errorf("get Redis offerings: %w", err)
		}

		foundPlanId, err := redisUtils.LoadPlanId(model.PlanName, model.Version, offerings) //nolint:staticcheck // deprecated but still supported until 2027-02-28
		if err != nil {
			var dsaInvalidPlanError *cliErr.DSAInvalidPlanError
			if !errors.As(err, &dsaInvalidPlanError) {
				return req, fmt.Errorf("load plan ID: %w", err)
			}

			return req, err
		}

		planId = *foundPlanId
	} else {
		planId = *model.PlanId
	}

	var sgwAcl *string
	if model.SgwAcl != nil {
		sgwAcl = utils.Ptr(strings.Join(*model.SgwAcl, ","))
	}

	req = req.CreateInstancePayload(redis.CreateInstancePayload{
		InstanceName: model.InstanceName,
		Parameters: &redis.InstanceParameters{
			EnableMonitoring:     model.EnableMonitoring,
			Graphite:             model.Graphite,
			MonitoringInstanceId: model.MonitoringInstanceId,
			MetricsFrequency:     model.MetricsFrequency,
			MetricsPrefix:        model.MetricsPrefix,
			SgwAcl:               sgwAcl,
			Syslog:               model.Syslog,
		},
		PlanId: planId,
	})

	return req, nil
}

// Deprecated: Will be removed after 2027-08-31.
func outputResult(p *print.Printer, model *inputModel, projectLabel, instanceId string, resp *redis.CreateInstanceResponse) error {
	if model == nil {
		return fmt.Errorf("no model passed")
	}

	if model.GlobalFlagModel == nil {
		return fmt.Errorf("no global flags passed")
	}

	if resp == nil {
		return fmt.Errorf("no response defined")
	}

	return p.OutputResult(model.OutputFormat, resp, func() error {
		operationState := "Created"
		if model.Async {
			operationState = "Triggered creation of"
		}

		p.Outputf("%s instance for project %q. Instance ID: %s\n", operationState, projectLabel, instanceId)

		return nil
	})
}
