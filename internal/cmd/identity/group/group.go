package group

import (
	"github.com/stackitcloud/stackit-cli/internal/cmd/identity/group/create"
	"github.com/stackitcloud/stackit-cli/internal/cmd/identity/group/delete"
	"github.com/stackitcloud/stackit-cli/internal/cmd/identity/group/describe"
	"github.com/stackitcloud/stackit-cli/internal/cmd/identity/group/list"
	"github.com/stackitcloud/stackit-cli/internal/cmd/identity/group/member"
	"github.com/stackitcloud/stackit-cli/internal/cmd/identity/group/update"
	"github.com/stackitcloud/stackit-cli/internal/pkg/args"
	"github.com/stackitcloud/stackit-cli/internal/pkg/types"
	"github.com/stackitcloud/stackit-cli/internal/pkg/utils"

	"github.com/spf13/cobra"
)

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "group",
		Short: "Provides functionality for STACKIT Identity groups",
		Long:  "Provides functionality for STACKIT Identity groups and group memberships.",
		Args:  args.NoArgs,
		Run:   utils.CmdHelp,
	}
	addSubcommands(cmd, params)

	return cmd
}

func addSubcommands(cmd *cobra.Command, params *types.CmdParams) {
	cmd.AddCommand(describe.NewCmd(params))
	cmd.AddCommand(list.NewCmd(params))
	cmd.AddCommand(create.NewCmd(params))
	cmd.AddCommand(update.NewCmd(params))
	cmd.AddCommand(delete.NewCmd(params))
	cmd.AddCommand(member.NewCmd(params))
}
