package create

import (
	"context"
	"fmt"

	"github.com/stackitcloud/stackit-sdk-go/services/telemetrylink/v1api/wait"

	rmUtils "github.com/stackitcloud/stackit-cli/internal/pkg/services/resourcemanager/utils"

	cliErr "github.com/stackitcloud/stackit-cli/internal/pkg/errors"

	"github.com/stackitcloud/stackit-cli/internal/pkg/args"
	"github.com/stackitcloud/stackit-cli/internal/pkg/examples"
	"github.com/stackitcloud/stackit-cli/internal/pkg/flags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/globalflags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/print"
	"github.com/stackitcloud/stackit-cli/internal/pkg/services/telemetrylink/client"
	"github.com/stackitcloud/stackit-cli/internal/pkg/spinner"
	"github.com/stackitcloud/stackit-cli/internal/pkg/types"

	"github.com/spf13/cobra"
	telemetrylink "github.com/stackitcloud/stackit-sdk-go/services/telemetrylink/v1api"

	rmClient "github.com/stackitcloud/stackit-cli/internal/pkg/services/resourcemanager/client"
)

const (
	displayNameFlag       = "display-name"
	organizationIdFlag    = "organization-id"
	descriptionFlag       = "description"
	telemetryRouterIdFlag = "telemetry-router-id"
	accessTokenFlag       = "access-token"
	enabledFlag           = "enabled"
	labelsFlag            = "labels"
)

type inputModel struct {
	*globalflags.GlobalFlagModel

	DisplayName       string
	OrganizationId    string
	Description       *string
	TelemetryRouterId string
	AccessToken       string
	Enabled           *bool
	Labels            *map[string]string
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Creates a Telemetry Link within the specified organization",
		Long:  "Creates a Telemetry Link within the specified organization.",
		Args:  args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`Create a Telemetry Link with name "my-link" for organization with ID "xxx" and for telemetry router with ID "yyy", reading the access token from stdin`,
				"$ stackit beta telemetry-link organization create --display-name my-link --organization-id xxx --telemetry-router-id yyy --access-token -"),
			examples.NewExample(
				`Create a Telemetry Link with name "my-link" for organization with ID "xxx" and for telemetry router with ID "yyy", and labels`,
				"$ stackit beta telemetry-link organization create --display-name my-link --organization-id xxx --telemetry-router-id yyy --labels env=prod,team=sre --access-token @./token.txt"),
			examples.NewExample(
				`Create a Telemetry Link with name "my-link" for organization with ID "xxx" and for telemetry router with ID "yyy", and disable routing`,
				"$ stackit beta telemetry-link organization create --display-name my-link --organization-id xxx --telemetry-router-id yyy --enabled=false --access-token @./token.txt"),
		),
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := context.Background()

			model, err := parseInput(params.Printer, cmd)
			if err != nil {
				return err
			}

			// Configure API client
			apiClient, err := client.ConfigureClient(params.Printer, params.CliVersion)
			if err != nil {
				return err
			}

			var organizationLabel string

			rmApiClient, err := rmClient.ConfigureClient(params.Printer, params.CliVersion)
			if err != nil {
				params.Printer.Debug(print.ErrorLevel, "get organization name: %v", err)
			}

			organizationLabel, err = rmUtils.GetOrganizationName(ctx, rmApiClient.DefaultAPI, model.OrganizationId)
			if err != nil {
				params.Printer.Debug(print.ErrorLevel, "get organization name: %v", err)

				organizationLabel = model.OrganizationId
			}

			prompt := fmt.Sprintf("Are you sure you want to create a Telemetry Link for organization %q?", organizationLabel)

			err = params.Printer.PromptForConfirmation(prompt)
			if err != nil {
				return err
			}

			// Call API
			req := buildRequest(ctx, model, apiClient)

			resp, err := req.Execute()
			if err != nil {
				return fmt.Errorf("create Telemetry Link for organization: %w", err)
			}

			if resp == nil {
				return fmt.Errorf("create Telemetry Link for organization: empty response from API")
			}

			// Wait for async operation, if async mode not enabled
			if !model.Async {
				err := spinner.Run(params.Printer, "Creating Telemetry Link for organization", func() error {
					_, err = wait.CreateOrganizationTelemetryLinkWaitHandler(ctx, apiClient.DefaultAPI, model.OrganizationId, model.Region).WaitWithContext(ctx)
					return err
				})
				if err != nil {
					return fmt.Errorf("wait for Telemetry Link creation: %w", err)
				}
			}

			return outputResult(params.Printer, model, organizationLabel, resp)
		},
	}
	configureFlags(cmd, params)

	return cmd
}

func configureFlags(cmd *cobra.Command, params *types.CmdParams) {
	cmd.Flags().String(displayNameFlag, "", "The displayed name of the Telemetry Link resource")
	cmd.Flags().String(descriptionFlag, "", "The description of the Telemetry Link resource")
	cmd.Flags().Var(flags.UUIDFlag(), organizationIdFlag, "STACKIT organization ID associated with the Telemetry Link resource")
	cmd.Flags().Var(flags.UUIDFlag(), telemetryRouterIdFlag, "The ID of the telemetry-router to route the telemetry data")
	cmd.Flags().Bool(enabledFlag, true, "Enable routing through the link to a telemetry router")
	cmd.Flags().StringToString(labelsFlag, nil, `Labels in key=value format, separated by commas. Example: --labels key1=value1,key2=value2.`)

	accessToken := flags.SecretFlag(accessTokenFlag, params)
	cmd.Flags().Var(accessToken, accessTokenFlag, "The access token of the Telemetry Router instance. "+accessToken.Usage())

	err := flags.MarkFlagsRequired(cmd, accessTokenFlag, displayNameFlag, telemetryRouterIdFlag, organizationIdFlag)
	cobra.CheckErr(err)
}

func parseInput(p *print.Printer, cmd *cobra.Command) (*inputModel, error) {
	globalFlags := globalflags.Parse(p, cmd)
	if globalFlags.ProjectId == "" {
		return nil, &cliErr.ProjectIdError{}
	}

	model := inputModel{
		GlobalFlagModel:   globalFlags,
		DisplayName:       flags.FlagToStringValue(p, cmd, displayNameFlag),
		Description:       flags.FlagToStringPointer(p, cmd, descriptionFlag),
		Enabled:           flags.FlagToBoolPointer(p, cmd, enabledFlag),
		OrganizationId:    flags.FlagToStringValue(p, cmd, organizationIdFlag),
		TelemetryRouterId: flags.FlagToStringValue(p, cmd, telemetryRouterIdFlag),
		Labels:            flags.FlagToStringToStringPointer(p, cmd, labelsFlag),
	}

	accessToken, err := flags.ResolveSecretFlag(p, cmd, accessTokenFlag)
	if err != nil {
		return nil, err
	}

	if accessToken != nil {
		model.AccessToken = *accessToken
	}

	p.DebugInputModel(model)

	return &model, nil
}

func buildRequest(ctx context.Context, model *inputModel, apiClient *telemetrylink.APIClient) telemetrylink.ApiCreateOrUpdateOrganizationTelemetryLinkRequest {
	return apiClient.DefaultAPI.CreateOrUpdateOrganizationTelemetryLink(ctx, model.OrganizationId, model.Region).CreateOrUpdateOrganizationTelemetryLinkPayload(
		telemetrylink.CreateOrUpdateOrganizationTelemetryLinkPayload{
			AccessToken:       model.AccessToken,
			Description:       model.Description,
			DisplayName:       model.DisplayName,
			Enabled:           model.Enabled,
			TelemetryRouterId: model.TelemetryRouterId,
			ResourceLabels:    model.Labels,
		})
}

func outputResult(p *print.Printer, model *inputModel, organizationLabel string, resp *telemetrylink.TelemetryLinkResponse) error {
	if resp == nil {
		return fmt.Errorf("response is nil")
	}

	if model == nil || model.GlobalFlagModel == nil {
		return fmt.Errorf("input model is nil")
	}

	return p.OutputResult(model.OutputFormat, resp, func() error {
		operationState := "Created"
		if model.Async {
			operationState = "Triggered creation of"
		}

		p.Outputf("%s telemetry link for organization %q. Link ID: %s\n", operationState, organizationLabel, resp.Id)

		return nil
	})
}
