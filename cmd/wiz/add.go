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
			cmd.PrintErrln("repo url not provided")
		}

		dst := args[0]

		branch := args[1]

		_, err := git.Create("", ".", dst, branch)
		if err != nil {
			cmd.PrintErrln(err)
		}
	},
}
