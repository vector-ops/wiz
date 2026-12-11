package main

import (
	"github.com/spf13/cobra"
	"github.com/vector-ops/wiz/internal/git"
)

var rmCmd = &cobra.Command{
	Use:     "remote",
	Aliases: []string{"rm"},
	Short:   "Remove a worktree",
	Long:    "Remove a worktree using worktree path",
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) < 1 {
			cmd.PrintErrln("failed to remove worktree: need worktree path")
		}

		p := args[0]

		_, err := git.RemoveWorktree(p)
		if err != nil {
			cmd.PrintErrf("failed to remove worktree: %v\n", err)
		}
	},
}
