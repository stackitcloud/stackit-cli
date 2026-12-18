package create

import (
	"context"
	"fmt"

	"github.com/stackitcloud/stackit-sdk-go/services/telemetrylink/v1api/wait"

	"github.com/stackitcloud/stackit-cli/internal/pkg/projectname"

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
)

const (
	displayNameFlag       = "display-name"
	descriptionFlag       = "description"
	telemetryRouterIdFlag = "telemetry-router-id"
	accessTokenFlag       = "access-token"
	enabledFlag           = "enabled"
	labelsFlag            = "labels"
)

type inputModel struct {
	*globalflags.GlobalFlagModel

	DisplayName       string
	Description       *string
	TelemetryRouterId string
	AccessToken       string
	Enabled           *bool
	Labels            *map[string]string
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Creates a Telemetry Link within the specified project",
		Long:  "Creates a Telemetry Link within the specified project.",
		Args:  args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`Create a Telemetry Link with name "my-link" for the globally set project and for telemetry router with ID "xxx", reading the access token from stdin`,
				"$ stackit beta telemetry-link project create --display-name my-link --telemetry-router-id xxx --access-token -"),
			examples.NewExample(
				`Create a Telemetry Link with name "my-link" for the project with ID "xxx" and for telemetry router with ID "yyy". --project-id explicitly sets the project within Telemetry Link will be created`,
				"$ stackit beta telemetry-link project create --display-name my-link --project-id xxx --telemetry-router-id yyy --access-token @./token.txt"),
			examples.NewExample(
				`Create a Telemetry Link with name "my-link" for the globally set project and for telemetry router with ID "xxx", and labels`,
				"$ stackit beta telemetry-link project create --display-name my-link --telemetry-router-id xxx --labels env=prod,team=sre --access-token @./token.txt"),
			examples.NewExample(
				`Create a Telemetry Link with name "my-link" for the globally set project and for telemetry router with ID "xxx", and disable routing`,
				"$ stackit beta telemetry-link project create --display-name my-link --telemetry-router-id xxx --enabled=false --access-token @./token.txt"),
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

			projectLabel, err := projectname.GetProjectName(ctx, params.Printer, params.Clients.ResourcemanagerV0Client, cmd)
			if err != nil {
				params.Printer.Debug(print.ErrorLevel, "get project name: %v", err)

				projectLabel = model.ProjectId
			}

			prompt := fmt.Sprintf("Are you sure you want to create a Telemetry Link for project %q?", projectLabel)

			err = params.Printer.PromptForConfirmation(prompt)
			if err != nil {
				return err
			}

			// Call API
			req := buildRequest(ctx, model, apiClient)

			resp, err := req.Execute()
			if err != nil {
				return fmt.Errorf("create Telemetry Link for project: %w", err)
			}

			if resp == nil {
				return fmt.Errorf("create Telemetry Link for project: empty response from API")
			}

			// Wait for async operation, if async mode not enabled
			if !model.Async {
				err := spinner.Run(params.Printer, "Creating Telemetry Link for project", func() error {
					_, err = wait.CreateProjectTelemetryLinkWaitHandler(ctx, apiClient.DefaultAPI, model.ProjectId, model.Region).WaitWithContext(ctx)
					return err
				})
				if err != nil {
					return fmt.Errorf("wait for Telemetry Link creation: %w", err)
				}
			}

			return outputResult(params.Printer, model, projectLabel, resp)
		},
	}
	configureFlags(cmd, params)

	return cmd
}

func configureFlags(cmd *cobra.Command, params *types.CmdParams) {
	cmd.Flags().String(displayNameFlag, "", "The displayed name of the Telemetry Link resource")
	cmd.Flags().String(descriptionFlag, "", "The description of the Telemetry Link resource")
	cmd.Flags().Var(flags.UUIDFlag(), telemetryRouterIdFlag, "The ID of the telemetry-router to route the telemetry data")
	cmd.Flags().Bool(enabledFlag, true, "Enable routing through the link to a telemetry router")
	cmd.Flags().StringToString(labelsFlag, nil, `Labels in key=value format, separated by commas. Example: --labels key1=value1,key2=value2.`)

	accessToken := flags.SecretFlag(accessTokenFlag, params)
	cmd.Flags().Var(accessToken, accessTokenFlag, "The access token of the Telemetry Router instance. "+accessToken.Usage())

	err := flags.MarkFlagsRequired(cmd, accessTokenFlag, displayNameFlag, telemetryRouterIdFlag)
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

func buildRequest(ctx context.Context, model *inputModel, apiClient *telemetrylink.APIClient) telemetrylink.ApiCreateOrUpdateProjectTelemetryLinkRequest {
	return apiClient.DefaultAPI.CreateOrUpdateProjectTelemetryLink(ctx, model.ProjectId, model.Region).CreateOrUpdateProjectTelemetryLinkPayload(
		telemetrylink.CreateOrUpdateProjectTelemetryLinkPayload{
			AccessToken:       model.AccessToken,
			Description:       model.Description,
			DisplayName:       model.DisplayName,
			Enabled:           model.Enabled,
			TelemetryRouterId: model.TelemetryRouterId,
			ResourceLabels:    model.Labels,
		})
}

func outputResult(p *print.Printer, model *inputModel, projectLabel string, resp *telemetrylink.TelemetryLinkResponse) error {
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

		p.Outputf("%s telemetry link for project %q. Link ID: %s\n", operationState, projectLabel, resp.Id)

		return nil
	})
}
