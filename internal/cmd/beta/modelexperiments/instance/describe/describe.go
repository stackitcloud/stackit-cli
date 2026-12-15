package describe

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/stackitcloud/stackit-cli/internal/pkg/args"
	cliErr "github.com/stackitcloud/stackit-cli/internal/pkg/errors"
	"github.com/stackitcloud/stackit-cli/internal/pkg/examples"
	"github.com/stackitcloud/stackit-cli/internal/pkg/globalflags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/print"
	"github.com/stackitcloud/stackit-cli/internal/pkg/services/modelexperiments/client"
	"github.com/stackitcloud/stackit-cli/internal/pkg/tables"
	"github.com/stackitcloud/stackit-cli/internal/pkg/types"
	"github.com/stackitcloud/stackit-cli/internal/pkg/utils"

	modelexperiments "github.com/stackitcloud/stackit-sdk-go/services/modelexperiments/v1api"
)

const (
	instanceIdArg = "INSTANCE_ID"
)

type inputModel struct {
	*globalflags.GlobalFlagModel
	InstanceId string
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   fmt.Sprintf("describe %s", instanceIdArg),
		Short: "Shows details of an AI Model Experiments instance",
		Long:  "Shows details of an AI Model Experiments instance in a STACKIT project.",
		Args:  args.SingleArg(instanceIdArg, utils.ValidateUUID),
		Example: examples.Build(
			examples.NewExample(
				`Show details of an AI Model Experiments instance with ID "xxx"`,
				`$ stackit beta model-experiments instance describe xxx`,
			),
			examples.NewExample(
				`Get details of an AI Model Experiments instance with ID "xxx" in JSON format`,
				`$ stackit beta model-experiments instance describe xxx --output-format json`,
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

			req := buildRequest(ctx, model, apiClient)

			resp, err := req.Execute()
			if err != nil {
				return fmt.Errorf("describe AI Model Experiments instance: %w", err)
			}

			return outputResult(params.Printer, model, resp)
		},
	}

	return cmd
}

func parseInput(p *print.Printer, cmd *cobra.Command, inputArgs []string) (*inputModel, error) {
	globalFlags := globalflags.Parse(p, cmd)

	if globalFlags.ProjectId == "" {
		return nil, &cliErr.ProjectIdError{}
	}

	model := inputModel{
		GlobalFlagModel: globalFlags,
		InstanceId:      inputArgs[0],
	}

	p.DebugInputModel(model)

	return &model, nil
}

func buildRequest(ctx context.Context, model *inputModel, apiClient *modelexperiments.APIClient) modelexperiments.ApiGetInstanceRequest {
	return apiClient.DefaultAPI.GetInstance(ctx, model.ProjectId, model.Region, model.InstanceId)
}

func outputResult(p *print.Printer, model *inputModel, resp *modelexperiments.GetInstanceResponse) error {
	return p.OutputResult(model.OutputFormat, resp, func() error {
		if resp == nil {
			return fmt.Errorf("response instance is nil")
		}

		table := tables.NewTable()
		table.AddRow("ID", resp.Instance.Id)
		table.AddSeparator()
		table.AddRow("NAME", resp.Instance.Name)
		table.AddSeparator()
		table.AddRow("REGION", utils.PtrString(resp.Instance.Region))
		table.AddSeparator()
		table.AddRow("STATUS", resp.Instance.State)
		table.AddSeparator()
		table.AddRow("DESCRIPTION", utils.PtrString(resp.Instance.Description))
		table.AddSeparator()
		table.AddRow("DELETED EXPERIMENT RETENTION", utils.PtrString(resp.Instance.DeletedExperimentRetention))
		table.AddSeparator()
		table.AddRow("ERROR MESSAGE", utils.PtrString(resp.Instance.ErrorMessage))
		table.AddSeparator()
		table.AddRow("ARTIFACT STORAGE NAME", utils.PtrString(resp.Instance.BucketName))
		table.AddSeparator()
		table.AddRow("URL", resp.Instance.Url)
		table.AddSeparator()

		labels := ""
		if resp.Instance.Labels != nil {
			labels = fmt.Sprint(*resp.Instance.Labels)
		}

		table.AddRow("LABELS", labels)
		table.AddSeparator()

		err := table.Display(p)
		if err != nil {
			return fmt.Errorf("render table: %w", err)
		}

		return nil
	})
}
