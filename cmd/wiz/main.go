package main

import (
	"context"
	"fmt"
	"os"
	"runtime/debug"

	"github.com/spf13/cobra"
)

var (
	info    debug.BuildInfo
	Version string
)

func main() {
	if err := rootCmd.ExecuteContext(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

}

var rootCmd = &cobra.Command{
	Use:   "wiz",
	Short: "Manage your worktrees.",
	Long:  `Wiz is used to manage your git worktrees efficiently.`,
	Run: func(cmd *cobra.Command, args []string) {
	},
}

func init() {
	setVersion()
	rootCmd.Version = info.Main.Version
	rootCmd.AddCommand(cloneCmd)
	rootCmd.AddCommand(addCmd)

}

func setVersion() {
	if i, ok := debug.ReadBuildInfo(); ok {
		if i.Main.Version != "(devel)" {
			info = *i
		} else {
			info = debug.BuildInfo{
				Main: debug.Module{
					Version: Version,
				},
			}
		}
	}
}
