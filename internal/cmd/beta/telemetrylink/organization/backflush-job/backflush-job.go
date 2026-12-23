package organization

import (
	"github.com/stackitcloud/stackit-cli/internal/cmd/beta/telemetrylink/organization/backflush-job/create"
	"github.com/stackitcloud/stackit-cli/internal/cmd/beta/telemetrylink/organization/backflush-job/describe"
	"github.com/stackitcloud/stackit-cli/internal/cmd/beta/telemetrylink/organization/backflush-job/list"
	"github.com/stackitcloud/stackit-cli/internal/pkg/args"
	"github.com/stackitcloud/stackit-cli/internal/pkg/types"
	"github.com/stackitcloud/stackit-cli/internal/pkg/utils"

	"github.com/spf13/cobra"
)

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "backflush-job",
		Short: "Provides functionality for backflush jobs for Telemetry Link within the organization",
		Long:  "Provides functionality for backflush jobs for Telemetry Link within the organization.",
		Args:  args.NoArgs,
		Run:   utils.CmdHelp,
	}
	addSubcommands(cmd, params)

	return cmd
}

func addSubcommands(cmd *cobra.Command, params *types.CmdParams) {
	cmd.AddCommand(create.NewCmd(params))
	cmd.AddCommand(list.NewCmd(params))
	cmd.AddCommand(describe.NewCmd(params))
}
