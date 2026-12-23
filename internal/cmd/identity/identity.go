package identity

import (
	"github.com/spf13/cobra"

	"github.com/stackitcloud/stackit-cli/internal/cmd/identity/group"
	"github.com/stackitcloud/stackit-cli/internal/cmd/identity/user"
	"github.com/stackitcloud/stackit-cli/internal/pkg/args"
	"github.com/stackitcloud/stackit-cli/internal/pkg/types"
	"github.com/stackitcloud/stackit-cli/internal/pkg/utils"
)

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "identity",
		Short: "Provides functionality for STACKIT Identity",
		Long:  "Provides functionality for managing users, groups, and group memberships in STACKIT Identity.",
		Args:  args.NoArgs,
		Run:   utils.CmdHelp,
	}

	addSubcommands(cmd, params)

	return cmd
}

func addSubcommands(cmd *cobra.Command, params *types.CmdParams) {
	cmd.AddCommand(user.NewCmd(params))
	cmd.AddCommand(group.NewCmd(params))
}
