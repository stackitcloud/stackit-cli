package create

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
	identity "github.com/stackitcloud/stackit-sdk-go/services/identity/v1api"

	"github.com/stackitcloud/stackit-cli/internal/pkg/args"
	"github.com/stackitcloud/stackit-cli/internal/pkg/examples"
	"github.com/stackitcloud/stackit-cli/internal/pkg/flags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/globalflags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/print"
	"github.com/stackitcloud/stackit-cli/internal/pkg/services/identity/client"
	"github.com/stackitcloud/stackit-cli/internal/pkg/types"
)

const (
	organizationIdFlag = "organization-id"
	displayNameFlag    = "display-name"
	descriptionFlag    = "description"
)

type inputModel struct {
	*globalflags.GlobalFlagModel
	OrganizationId string
	DisplayName    string
	Description    *string
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Creates an Identity group",
		Long:  "Creates a STACKIT Identity group within an organization.",
		Args:  args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`Create an Identity group with display name "developers"`,
				`$ stackit identity group create --organization-id "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" --display-name "developers"`,
			),
			examples.NewExample(
				`Create an Identity group with display name and description`,
				`$ stackit identity group create --organization-id "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" --display-name "developers" --description "Core engineering team"`,
			),
			examples.NewExample(
				`Create an Identity group and output the result in JSON format`,
				`$ stackit identity group create --organization-id "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" --display-name "developers" --output-format json`,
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

			prompt := fmt.Sprintf("Are you sure you want to create the Identity group %q?", model.DisplayName)
			if err := params.Printer.PromptForConfirmation(prompt); err != nil {
				return err
			}

			req := buildRequest(ctx, model, apiClient.DefaultAPI)

			resp, err := req.Execute()
			if err != nil {
				return fmt.Errorf("create identity group: %w", err)
			}

			return outputResult(params.Printer, model.OutputFormat, model.DisplayName, resp)
		},
	}
	configureFlags(cmd)

	return cmd
}

func configureFlags(cmd *cobra.Command) {
	cmd.Flags().Var(flags.UUIDFlag(), organizationIdFlag, "Organization ID")
	cmd.Flags().String(displayNameFlag, "", "Display name of the group")
	cmd.Flags().String(descriptionFlag, "", "Description of the group")

	err := flags.MarkFlagsRequired(cmd, organizationIdFlag, displayNameFlag)
	cobra.CheckErr(err)
}

func parseInput(p *print.Printer, cmd *cobra.Command, _ []string) (*inputModel, error) {
	model := &inputModel{
		GlobalFlagModel: globalflags.Parse(p, cmd),
		OrganizationId:  flags.FlagToStringValue(p, cmd, organizationIdFlag),
		DisplayName:     flags.FlagToStringValue(p, cmd, displayNameFlag),
		Description:     flags.FlagToStringPointer(p, cmd, descriptionFlag),
	}

	p.DebugInputModel(model)

	return model, nil
}

func buildRequest(ctx context.Context, model *inputModel, apiClient identity.DefaultAPI) identity.ApiCreateGroupRequest {
	return apiClient.CreateGroup(ctx, model.OrganizationId).CreateGroupPayload(createPayload(model))
}

func createPayload(model *inputModel) identity.CreateGroupPayload {
	var payload identity.CreateGroupPayload
	payload.SetDisplayName(model.DisplayName)

	if model.Description != nil {
		payload.SetDescription(*model.Description)
	}

	return payload
}

func outputResult(p *print.Printer, outputFormat, displayName string, resp *identity.CreateGroupResponse) error {
	if resp == nil {
		return fmt.Errorf("create group response is nil")
	}

	return p.OutputResult(outputFormat, resp, func() error {
		p.Outputf("Created group %q with ID %q\n", displayName, resp.GetId())
		return nil
	})
}
