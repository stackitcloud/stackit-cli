package describe

import (
	"context"
	"fmt"

	"github.com/stackitcloud/stackit-cli/internal/pkg/args"
	cliErr "github.com/stackitcloud/stackit-cli/internal/pkg/errors"
	"github.com/stackitcloud/stackit-cli/internal/pkg/examples"
	"github.com/stackitcloud/stackit-cli/internal/pkg/globalflags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/print"
	"github.com/stackitcloud/stackit-cli/internal/pkg/services/telemetrylink/client"
	"github.com/stackitcloud/stackit-cli/internal/pkg/tables"
	"github.com/stackitcloud/stackit-cli/internal/pkg/types"
	"github.com/stackitcloud/stackit-cli/internal/pkg/utils"

	"github.com/spf13/cobra"
	telemetrylink "github.com/stackitcloud/stackit-sdk-go/services/telemetrylink/v1api"
)

type inputModel struct {
	*globalflags.GlobalFlagModel
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "describe",
		Short: "Shows details of a Telemetry Link within the specified project",
		Long:  "Shows details of a Telemetry Link within the specified project.",
		Args:  args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`Get details of a Telemetry Link for the globally set project`,
				"$ stackit beta telemetry-link project describe"),
			examples.NewExample(
				`Get details of a Telemetry Link for the globally set project in JSON format`,
				"$ stackit beta telemetry-link project describe --output-format json"),
		),
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := context.Background()

			model, err := parseInput(params.Printer, cmd)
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
				return fmt.Errorf("describe Telemetry Link for project: %w", err)
			}

			return outputResult(params.Printer, model, resp)
		},
	}

	return cmd
}

func parseInput(p *print.Printer, cmd *cobra.Command) (*inputModel, error) {
	globalFlags := globalflags.Parse(p, cmd)
	if globalFlags.ProjectId == "" {
		return nil, &cliErr.ProjectIdError{}
	}

	model := inputModel{
		GlobalFlagModel: globalFlags,
	}

	p.DebugInputModel(model)

	return &model, nil
}

func buildRequest(ctx context.Context, model *inputModel, apiClient *telemetrylink.APIClient) telemetrylink.ApiGetProjectTelemetryLinkRequest {
	return apiClient.DefaultAPI.GetProjectTelemetryLink(ctx, model.ProjectId, model.Region)
}

func outputResult(p *print.Printer, model *inputModel, resp *telemetrylink.TelemetryLinkResponse) error {
	if resp == nil {
		return fmt.Errorf("received nil response, could not display details")
	}

	if model == nil || model.GlobalFlagModel == nil {
		return fmt.Errorf("input model is nil")
	}

	return p.OutputResult(model.OutputFormat, resp, func() error {
		table := tables.NewTable()
		table.AddRow("ID", resp.Id)
		table.AddSeparator()
		table.AddRow("NAME", resp.DisplayName)
		table.AddSeparator()
		table.AddRow("DESCRIPTION", utils.PtrString(resp.Description))
		table.AddSeparator()
		table.AddRow("TELEMETRY ROUTER ID", resp.TelemetryRouterId)
		table.AddSeparator()
		table.AddRow("STATUS", resp.Status)
		table.AddSeparator()
		table.AddRow("ENABLED", resp.Enabled)

		if len(resp.GetResourceLabels()) > 0 {
			table.AddSeparator()
			table.AddRow("LABELS", utils.JoinStringMap(resp.GetResourceLabels(), ": ", "\n"))
		}

		table.AddSeparator()

		err := table.Display(p)
		if err != nil {
			return fmt.Errorf("render table: %w", err)
		}

		return nil
	})
}
