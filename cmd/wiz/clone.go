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
			cmd.PrintErrln("repo url not provided")
		}

		repo := args[0]

		dst := "."
		if len(args) > 1 {
			dst = args[1]
		}

		uri, err := giturls.Parse(repo)
		if err != nil {
			cmd.PrintErrln(err)
		}

		if !validURL(uri) {
			cmd.PrintErrln("invalid url")
		}

		ref, err := git.Parse(uri)
		if err != nil {
			cmd.PrintErrln(err)
		}

		err = git.Setup(ref, dst)
		if err != nil {
			cmd.PrintErrln(err)
		}
	},
}

func validURL(uri *url.URL) bool {
	return uri.Host == "github.com"
}
