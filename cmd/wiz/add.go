package main

import (
	"github.com/spf13/cobra"
	"github.com/vector-ops/wiz/internal/git"
)

var addCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a worktree",
	Long:  "Add a worktree to the setup",
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) < 2 {
			cmd.PrintErrln("failed to add worktree: need destination and branch name")
		}

		dst := args[0]

		branch := args[1]

		base := ""
		if len(args) > 2 {
			base = args[0]
		}

		_, err := git.CreateWorktree(base, ".", dst, branch)
		if err != nil {
			cmd.PrintErrf("failed to add worktree: %v\n", err)
		}
	},
}
