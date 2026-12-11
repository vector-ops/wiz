package main

import (
	"net/url"

	"github.com/spf13/cobra"
	"github.com/vector-ops/wiz/internal/git"
	giturls "github.com/whilp/git-urls"
)

var cloneCmd = &cobra.Command{
	Use:   "clone",
	Short: "Clone a git repository",
	Long:  "Clone a git repository with base worktree setup",
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) < 1 {
			cmd.PrintErrln("worktree setup failed: repository url not provided")
		}

		repo := args[0]

		if len(args) < 2 {
			cmd.PrintErrln("worktree setup failed: destination folder is not provided")
		}
		dst := args[1]

		uri, err := giturls.Parse(repo)
		if err != nil {
			cmd.PrintErrln(err)
		}

		if !validURL(uri) {
			cmd.PrintErrln("failed to parse url: invalid host")
		}

		ref, err := git.Parse(uri)
		if err != nil {
			cmd.PrintErrf("failed to parse url: %v\n", err)
		}

		err = git.SetupWorktree(ref, dst)
		if err != nil {
			cmd.PrintErrf("worktree setup failed: %v\n", err)
		}
	},
}

func validURL(uri *url.URL) bool {
	return uri.Host == "github.com"
}
