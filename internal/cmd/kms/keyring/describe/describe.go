package describe

import (
	"context"
	"fmt"

	"github.com/stackitcloud/stackit-cli/internal/pkg/types"

	"github.com/spf13/cobra"
	kms "github.com/stackitcloud/stackit-sdk-go/services/kms/v1api"

	"github.com/stackitcloud/stackit-cli/internal/pkg/args"
	"github.com/stackitcloud/stackit-cli/internal/pkg/errors"
	"github.com/stackitcloud/stackit-cli/internal/pkg/examples"
	"github.com/stackitcloud/stackit-cli/internal/pkg/globalflags"
	"github.com/stackitcloud/stackit-cli/internal/pkg/print"
	"github.com/stackitcloud/stackit-cli/internal/pkg/services/kms/client"
	"github.com/stackitcloud/stackit-cli/internal/pkg/tables"
	"github.com/stackitcloud/stackit-cli/internal/pkg/utils"
)

const (
	argKeyRingID = "KEYRING_ID"
)

type inputModel struct {
	*globalflags.GlobalFlagModel
	KeyRingID string
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   fmt.Sprintf("describe %s", argKeyRingID),
		Short: "Describe a KMS key ring",
		Long:  "Describe a KMS key ring",
		Args:  args.SingleArg(argKeyRingID, utils.ValidateUUID),
		Example: examples.Build(
			examples.NewExample(
				`Describe a KMS key ring with ID xxx`,
				`$ stackit kms keyring describe xxx`,
			),
		),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.Background()

			model, err := parseInput(params, cmd, args)
			if err != nil {
				return err
			}

			apiClient, err := client.ConfigureClient(params)
			if err != nil {
				return err
			}

			req := buildRequest(ctx, model, apiClient)

			resp, err := req.Execute()
			if err != nil {
				return fmt.Errorf("get key ring: %w", err)
			}

			return outputResult(params.Printer, model.OutputFormat, resp)
		},
	}

	return cmd
}

func parseInput(params *types.CmdParams, cmd *cobra.Command, inputArgs []string) (*inputModel, error) {
	p := params.Printer

	globalFlags := globalflags.ParseWithViper(p, cmd, params.Viper)
	if globalFlags.ProjectId == "" {
		return nil, &errors.ProjectIdError{}
	}

	model := &inputModel{
		GlobalFlagModel: globalFlags,
		KeyRingID:       inputArgs[0],
	}
	p.DebugInputModel(model)

	return model, nil
}

func buildRequest(ctx context.Context, model *inputModel, apiClient *kms.APIClient) kms.ApiGetKeyRingRequest {
	return apiClient.DefaultAPI.GetKeyRing(ctx, model.ProjectId, model.Region, model.KeyRingID)
}

func outputResult(p *print.Printer, outputFormat string, keyRing *kms.KeyRing) error {
	if keyRing == nil {
		return fmt.Errorf("key ring response is empty")
	}

	return p.OutputResult(outputFormat, keyRing, func() error {
		table := tables.NewTable()
		table.AddRow("ID", keyRing.Id)
		table.AddSeparator()
		table.AddRow("DISPLAY NAME", keyRing.DisplayName)
		table.AddSeparator()
		table.AddRow("CREATED AT", keyRing.CreatedAt)
		table.AddSeparator()
		table.AddRow("STATE", keyRing.State)
		table.AddSeparator()
		table.AddRow("DESCRIPTION", utils.PtrString(keyRing.Description))

		err := table.Display(p)
		if err != nil {
			return fmt.Errorf("display table: %w", err)
		}

		return nil
	})
}
