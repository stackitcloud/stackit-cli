package update

import (
	"context"
	"fmt"

	"github.com/stackitcloud/stackit-sdk-go/services/telemetrylink/v1api/wait"

	rmUtils "github.com/stackitcloud/stackit-cli/internal/pkg/services/resourcemanager/utils"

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
	folderIdFlag          = "folder-id"
	descriptionFlag       = "description"
	telemetryRouterIdFlag = "telemetry-router-id"
	accessTokenFlag       = "access-token"
	enabledFlag           = "enabled"
	labelsFlag            = "labels"
)

type inputModel struct {
	*globalflags.GlobalFlagModel

	DisplayName       *string
	FolderId          string
	Description       *string
	TelemetryRouterId *string
	AccessToken       *string
	Enabled           *bool
	Labels            *map[string]*string
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update",
		Short: "Updates a Telemetry Link within the specified folder",
		Long:  "Updates a Telemetry Link within the specified folder.",
		Args:  args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`Update a Telemetry Link with name "my-new-link" for folder with ID "xxx"`,
				"$ stackit beta telemetry-link folder update --display-name my-new-link --folder-id xxx"),
			examples.NewExample(
				`Update the labels of a Telemetry Link for folder with ID "xxx"`,
				"$ stackit beta telemetry-link folder update --labels env=prod,team=sre --folder-id xxx"),
			examples.NewExample(
				`Update a Telemetry Link with new access token for folder with ID "xxx"`,
				"$ stackit beta telemetry-link folder update --folder-id xxx --access-token @./newtoken.txt"),
			examples.NewExample(
				`Update a Telemetry Link with new telemetry router ID "xxx" for folder with ID "yyy"`,
				"$ stackit beta telemetry-link folder update --folder-id yyy --telemetry-router-id xxx"),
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

			var folderLabel string

			rmApiClient, err := rmClient.ConfigureClient(params.Printer, params.CliVersion)
			if err != nil {
				params.Printer.Debug(print.ErrorLevel, "get folder name: %v", err)
			}

			folderLabel, err = rmUtils.GetFolderName(ctx, rmApiClient.DefaultAPI, model.FolderId)
			if err != nil {
				params.Printer.Debug(print.ErrorLevel, "get folder name: %v", err)

				folderLabel = model.FolderId
			}

			prompt := fmt.Sprintf("Are you sure you want to update the Telemetry Link for folder %q?", folderLabel)

			err = params.Printer.PromptForConfirmation(prompt)
			if err != nil {
				return err
			}

			// Call API
			req := buildRequest(ctx, model, apiClient)

			resp, err := req.Execute()
			if err != nil {
				return fmt.Errorf("update Telemetry Link for folder: %w", err)
			}

			if resp == nil {
				return fmt.Errorf("update Telemetry Link for folder: empty response from API")
			}

			// Wait for async operation, if async mode not enabled
			if !model.Async {
				err := spinner.Run(params.Printer, "Updating Telemetry Link for folder", func() error {
					_, err = wait.PartialUpdateFolderTelemetryLinkWaitHandler(ctx, apiClient.DefaultAPI, model.FolderId, model.Region).WaitWithContext(ctx)
					return err
				})
				if err != nil {
					return fmt.Errorf("wait for Telemetry Link update: %w", err)
				}
			}

			return outputResult(params.Printer, model, model.Async, folderLabel, resp)
		},
	}
	configureFlags(cmd, params)

	return cmd
}

func configureFlags(cmd *cobra.Command, params *types.CmdParams) {
	cmd.Flags().String(displayNameFlag, "", "The displayed name of the Telemetry Link resource")
	cmd.Flags().String(descriptionFlag, "", "The description of the Telemetry Link resource")
	cmd.Flags().Var(flags.UUIDFlag(), folderIdFlag, "STACKIT folder ID associated with the Telemetry Link resource")
	cmd.Flags().Var(flags.UUIDFlag(), telemetryRouterIdFlag, "The ID of the telemetry-router to route the telemetry data")
	cmd.Flags().Bool(enabledFlag, true, "Enable routing through the link to a telemetry router")
	cmd.Flags().StringToString(labelsFlag, nil, `Labels in key=value format, separated by commas. Replaces all existing labels. Example: --labels "key1=value1,key2=value2".`)

	accessToken := flags.SecretFlag(accessTokenFlag, params)
	cmd.Flags().Var(accessToken, accessTokenFlag, "The access token of the Telemetry Router instance. "+accessToken.Usage())

	err := flags.MarkFlagsRequired(cmd, folderIdFlag)
	cobra.CheckErr(err)
}

func parseInput(p *print.Printer, cmd *cobra.Command) (*inputModel, error) {
	globalFlags := globalflags.Parse(p, cmd)

	model := inputModel{
		GlobalFlagModel:   globalFlags,
		DisplayName:       flags.FlagToStringPointer(p, cmd, displayNameFlag),
		Description:       flags.FlagToStringPointer(p, cmd, descriptionFlag),
		Enabled:           flags.FlagToBoolPointer(p, cmd, enabledFlag),
		FolderId:          flags.FlagToStringValue(p, cmd, folderIdFlag),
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

func buildRequest(ctx context.Context, model *inputModel, apiClient *telemetrylink.APIClient) telemetrylink.ApiPartialUpdateFolderTelemetryLinkRequest {
	return apiClient.DefaultAPI.PartialUpdateFolderTelemetryLink(ctx, model.FolderId, model.Region).PartialUpdateFolderTelemetryLinkPayload(
		telemetrylink.PartialUpdateFolderTelemetryLinkPayload{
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

		p.Outputf("%s telemetry link for folder %q. Link ID: %s\n", operationState, resourceLabel, resp.Id)

		return nil
	})
}
