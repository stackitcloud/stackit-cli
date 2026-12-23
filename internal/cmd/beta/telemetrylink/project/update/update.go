package update

import (
	"context"
	"fmt"

	"github.com/stackitcloud/stackit-sdk-go/services/telemetrylink/v1api/wait"

	cliErr "github.com/stackitcloud/stackit-cli/internal/pkg/errors"
	"github.com/stackitcloud/stackit-cli/internal/pkg/projectname"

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

	DisplayName       *string
	Description       *string
	TelemetryRouterId *string
	AccessToken       *string
	Enabled           *bool
	Labels            *map[string]*string
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update",
		Short: "Updates a Telemetry Link within the specified project",
		Long:  "Updates a Telemetry Link within the specified project.",
		Args:  args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`Update a Telemetry Link with name "my-new-link" for the globally set project`,
				"$ stackit beta telemetry-link project update --display-name my-new-link"),
			examples.NewExample(
				`Update the labels of a Telemetry Link for the globally set project`,
				"$ stackit beta telemetry-link project update --labels env=prod,team=sre"),
			examples.NewExample(
				`Update a Telemetry Link with new access token for the globally set project`,
				"$ stackit beta telemetry-link project update --access-token @./token.txt"),
			examples.NewExample(
				`Update a Telemetry Link with new telemetry router ID "xxx" for the globally set project`,
				"$ stackit beta telemetry-link project update --telemetry-router-id xxx"),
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

			prompt := fmt.Sprintf("Are you sure you want to update the Telemetry Link for project %q?", projectLabel)

			err = params.Printer.PromptForConfirmation(prompt)
			if err != nil {
				return err
			}

			// Call API
			req := buildRequest(ctx, model, apiClient)

			resp, err := req.Execute()
			if err != nil {
				return fmt.Errorf("update Telemetry Link for project: %w", err)
			}

			if resp == nil {
				return fmt.Errorf("update Telemetry Link for project: empty response from API")
			}

			// Wait for async operation, if async mode not enabled
			if !model.Async {
				err := spinner.Run(params.Printer, "Updating Telemetry Link for project", func() error {
					_, err = wait.PartialUpdateProjectTelemetryLinkWaitHandler(ctx, apiClient.DefaultAPI, model.ProjectId, model.Region).WaitWithContext(ctx)
					return err
				})
				if err != nil {
					return fmt.Errorf("wait for Telemetry Link update: %w", err)
				}
			}

			return outputResult(params.Printer, model, model.Async, projectLabel, resp)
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
	cmd.Flags().StringToString(labelsFlag, nil, `Labels in key=value format, separated by commas. Replaces all existing labels. Example: --labels "key1=value1,key2=value2".`)

	accessToken := flags.SecretFlag(accessTokenFlag, params)
	cmd.Flags().Var(accessToken, accessTokenFlag, "The access token of the Telemetry Router instance. "+accessToken.Usage())
}

func parseInput(p *print.Printer, cmd *cobra.Command) (*inputModel, error) {
	globalFlags := globalflags.Parse(p, cmd)
	if globalFlags.ProjectId == "" {
		return nil, &cliErr.ProjectIdError{}
	}

	model := inputModel{
		GlobalFlagModel:   globalFlags,
		DisplayName:       flags.FlagToStringPointer(p, cmd, displayNameFlag),
		Description:       flags.FlagToStringPointer(p, cmd, descriptionFlag),
		Enabled:           flags.FlagToBoolPointer(p, cmd, enabledFlag),
		TelemetryRouterId: flags.FlagToStringPointer(p, cmd, telemetryRouterIdFlag),
		Labels:            flags.FlagToStringToStringPointerPointer(p, cmd, labelsFlag),
	}

	accessToken, err := flags.ResolveSecretFlag(p, cmd, accessTokenFlag)
	if err != nil {
		return nil, err
	}

	if accessToken != nil {
		model.AccessToken = accessToken
	}

	p.DebugInputModel(model)

	return &model, nil
}

func buildRequest(ctx context.Context, model *inputModel, apiClient *telemetrylink.APIClient) telemetrylink.ApiPartialUpdateProjectTelemetryLinkRequest {
	return apiClient.DefaultAPI.PartialUpdateProjectTelemetryLink(ctx, model.ProjectId, model.Region).PartialUpdateProjectTelemetryLinkPayload(
		telemetrylink.PartialUpdateProjectTelemetryLinkPayload{
			AccessToken:       model.AccessToken,
			Description:       model.Description,
			DisplayName:       model.DisplayName,
			Enabled:           model.Enabled,
			TelemetryRouterId: model.TelemetryRouterId,
			ResourceLabels:    model.Labels,
		})
}

func outputResult(p *print.Printer, model *inputModel, async bool, resourceLabel string, resp *telemetrylink.TelemetryLinkResponse) error {
	if resp == nil {
		return fmt.Errorf("response is nil")
	}

	if model == nil || model.GlobalFlagModel == nil {
		return fmt.Errorf("input model is nil")
	}

	return p.OutputResult(model.OutputFormat, resp, func() error {
		operationState := "Updated"
		if async {
			operationState = "Triggered update of"
		}

		p.Outputf("%s telemetry link for project %q. Link ID: %s\n", operationState, resourceLabel, resp.Id)

		return nil
	})
}
