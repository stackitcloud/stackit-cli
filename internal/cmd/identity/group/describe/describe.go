package describe

import (
	"context"
	"fmt"
	"strconv"

	"github.com/stackitcloud/stackit-cli/internal/pkg/args"
	"github.com/stackitcloud/stackit-cli/internal/pkg/examples"
	"github.com/stackitcloud/stackit-cli/internal/pkg/flags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/globalflags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/print"
	"github.com/stackitcloud/stackit-cli/internal/pkg/services/identity/client"
	"github.com/stackitcloud/stackit-cli/internal/pkg/tables"
	"github.com/stackitcloud/stackit-cli/internal/pkg/types"
	"github.com/stackitcloud/stackit-cli/internal/pkg/utils"

	"github.com/spf13/cobra"
	identity "github.com/stackitcloud/stackit-sdk-go/services/identity/v1api"
)

const (
	groupIdArg         = "GROUP_ID"
	organizationIdFlag = "organization-id"
)

type inputModel struct {
	*globalflags.GlobalFlagModel
	OrganizationId string
	GroupId        string
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   fmt.Sprintf("describe %s", groupIdArg),
		Short: "Shows details of a group",
		Long:  "Shows details of a specific group by its ID within an organization.",
		Args:  args.SingleArg(groupIdArg, utils.ValidateUUID),
		Example: examples.Build(
			examples.NewExample(
				`Get details of an Identity group`,
				`$ stackit identity group describe yyy --organization-id xxx`,
			),
			examples.NewExample(
				`Get details of an Identity group in JSON format`,
				`$ stackit identity group describe "yyyyyyyy-yyyy-yyyy-yyyy-yyyyyyyyyyyy" --organization-id "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" --output-format json`,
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

			req := buildRequest(ctx, model, apiClient.DefaultAPI)

			resp, err := req.Execute()
			if err != nil {
				return fmt.Errorf("get identity group: %w", err)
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
	groupId := inputArgs[0]
	globalFlags := globalflags.Parse(p, cmd)

	model := inputModel{
		GlobalFlagModel: globalFlags,
		OrganizationId:  flags.FlagToStringValue(p, cmd, organizationIdFlag),
		GroupId:         groupId,
	}

	p.DebugInputModel(model)

	return &model, nil
}

func buildRequest(ctx context.Context, model *inputModel, apiClient identity.DefaultAPI) identity.ApiGetGroupRequest {
	return apiClient.GetGroup(ctx, model.OrganizationId, model.GroupId)
}

func outputResult(p *print.Printer, outputFormat string, group *identity.Group) error {
	if group == nil {
		return fmt.Errorf("group response is empty")
	}

	return p.OutputResult(outputFormat, group, func() error {
		table := tables.NewTable()
		table.AddRow("ID", group.GetId())
		table.AddSeparator()
		table.AddRow("DISPLAY NAME", group.GetDisplayName())
		table.AddSeparator()

		if desc := group.GetDescription(); desc != "" {
			table.AddRow("DESCRIPTION", desc)
			table.AddSeparator()
		}

		table.AddRow("ORIGIN", string(group.GetOrigin()))
		table.AddSeparator()
		table.AddRow("TOP LEVEL", strconv.FormatBool(group.GetIsTopLevel()))
		table.AddSeparator()
		table.AddRow("CREATED AT", group.GetCreatedAt())

		if err := table.Display(p); err != nil {
			return fmt.Errorf("render table: %w", err)
		}

		return nil
	})
}
