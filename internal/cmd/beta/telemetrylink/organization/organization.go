package organization

import (
	backflushjob "github.com/stackitcloud/stackit-cli/internal/cmd/beta/telemetrylink/organization/backflush-job"
	"github.com/stackitcloud/stackit-cli/internal/cmd/beta/telemetrylink/organization/create"
	"github.com/stackitcloud/stackit-cli/internal/cmd/beta/telemetrylink/organization/delete"
	"github.com/stackitcloud/stackit-cli/internal/cmd/beta/telemetrylink/organization/describe"
	"github.com/stackitcloud/stackit-cli/internal/cmd/beta/telemetrylink/organization/update"
	"github.com/stackitcloud/stackit-cli/internal/pkg/args"
	"github.com/stackitcloud/stackit-cli/internal/pkg/types"
	"github.com/stackitcloud/stackit-cli/internal/pkg/utils"

	"github.com/spf13/cobra"
)

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "organization",
		Short: "Provides functionality for Telemetry Link within the organization",
		Long:  "Provides functionality for Telemetry Link within the organization.",
		Args:  args.NoArgs,
		Run:   utils.CmdHelp,
	}
	addSubcommands(cmd, params)

	return cmd
}

func addSubcommands(cmd *cobra.Command, params *types.CmdParams) {
	cmd.AddCommand(create.NewCmd(params))
	cmd.AddCommand(update.NewCmd(params))
	cmd.AddCommand(delete.NewCmd(params))
	cmd.AddCommand(describe.NewCmd(params))
	cmd.AddCommand(backflushjob.NewCmd(params))
}
