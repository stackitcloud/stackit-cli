package delete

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
	"github.com/stackitcloud/stackit-cli/internal/pkg/utils"
)

const (
	groupIdArg = "GROUP_ID"

	organizationIdFlag = "organization-id"
)

type inputModel struct {
	*globalflags.GlobalFlagModel
	OrganizationId string
	GroupId        string
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   fmt.Sprintf("delete %s", groupIdArg),
		Short: "Deletes an Identity group",
		Long:  "Deletes a STACKIT Identity group within an organization.",
		Args:  args.SingleArg(groupIdArg, utils.ValidateUUID),
		Example: examples.Build(
			examples.NewExample(
				`Delete an Identity group`,
				`$ stackit identity group delete "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" --organization-id "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"`,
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

			prompt := fmt.Sprintf("Are you sure you want to delete the Identity group %q? (This cannot be undone)", model.GroupId)

			if err := params.Printer.PromptForConfirmation(prompt); err != nil {
				return err
			}

			req := buildRequest(ctx, model, apiClient.DefaultAPI)

			if err := req.Execute(); err != nil {
				return fmt.Errorf("delete identity group: %w", err)
			}

			params.Printer.Outputf("Deleted group %q\n", model.GroupId)

			return nil
		},
	}
	configureFlags(cmd)

	return cmd
}

func configureFlags(cmd *cobra.Command) {
	cmd.Flags().Var(flags.UUIDFlag(), organizationIdFlag, "Organization ID")

	err := flags.MarkFlagsRequired(cmd, organizationIdFlag)
	cobra.CheckErr(err)
}

func parseInput(p *print.Printer, cmd *cobra.Command, inputArgs []string) (*inputModel, error) {
	groupId := inputArgs[0]

	model := &inputModel{
		GlobalFlagModel: globalflags.Parse(p, cmd),
		OrganizationId:  flags.FlagToStringValue(p, cmd, organizationIdFlag),
		GroupId:         groupId,
	}

	p.DebugInputModel(model)

	return model, nil
}

func buildRequest(ctx context.Context, model *inputModel, apiClient identity.DefaultAPI) identity.ApiDeleteGroupRequest {
	return apiClient.DeleteGroup(ctx, model.OrganizationId, model.GroupId)
}
