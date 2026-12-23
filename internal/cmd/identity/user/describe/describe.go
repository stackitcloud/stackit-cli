package describe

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
	"github.com/stackitcloud/stackit-cli/internal/pkg/tables"
	"github.com/stackitcloud/stackit-cli/internal/pkg/types"
	"github.com/stackitcloud/stackit-cli/internal/pkg/utils"
)

const (
	userIdArg          = "USER_ID"
	organizationIdFlag = "organization-id"
)

type inputModel struct {
	*globalflags.GlobalFlagModel
	OrganizationId string
	UserId         string
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   fmt.Sprintf("describe %s", userIdArg),
		Short: "Shows details of an Identity user",
		Long:  "Shows details of a specific STACKIT Identity user by ID within an organization.",
		Args:  args.SingleArg(userIdArg, utils.ValidateUUID),
		Example: examples.Build(
			examples.NewExample(
				`Get details of an Identity user`,
				`$ stackit identity user describe "yyyyyyyy-yyyy-yyyy-yyyy-yyyyyyyyyyyy" --organization-id "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"`,
			),
			examples.NewExample(
				`Get details of an Identity user in JSON format`,
				`$ stackit identity user describe "yyyyyyyy-yyyy-yyyy-yyyy-yyyyyyyyyyyy" --organization-id "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" --output-format json`,
			),
		),
		RunE: func(cmd *cobra.Command, cmdArgs []string) error {
			ctx := context.Background()

			model, err := parseInput(params.Printer, cmd, cmdArgs)
			if err != nil {
				return err
			}

			apiClient, err := client.ConfigureClient(params.Printer, params.CliVersion)
			if err != nil {
				return err
			}

			req := buildRequest(ctx, model, apiClient.DefaultAPI)

			resp, err := req.Execute()
			if err != nil {
				return fmt.Errorf("get identity user: %w", err)
			}

			return outputResult(params.Printer, model.OutputFormat, resp)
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
	userId := inputArgs[0]
	globalFlags := globalflags.Parse(p, cmd)

	model := &inputModel{
		GlobalFlagModel: globalFlags,
		OrganizationId:  flags.FlagToStringValue(p, cmd, organizationIdFlag),
		UserId:          userId,
	}

	p.DebugInputModel(model)

	return model, nil
}

func buildRequest(ctx context.Context, model *inputModel, apiClient identity.DefaultAPI) identity.ApiGetUserRequest {
	return apiClient.GetUser(ctx, model.OrganizationId, model.UserId)
}

func outputResult(p *print.Printer, outputFormat string, user *identity.User) error {
	if user == nil {
		return fmt.Errorf("user response is empty")
	}

	return p.OutputResult(outputFormat, user, func() error {
		table := tables.NewTable()
		table.AddRow("ID", user.GetId())
		table.AddSeparator()
		table.AddRow("DISPLAY NAME", user.GetDisplayName())
		table.AddSeparator()
		table.AddRow("EMAIL", user.GetEmail())
		table.AddSeparator()
		table.AddRow("ORIGIN", string(user.GetOrigin()))

		if err := table.Display(p); err != nil {
			return fmt.Errorf("render table: %w", err)
		}

		return nil
	})
}
