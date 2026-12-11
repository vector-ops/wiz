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
	Short: "TUI to manage worktrees.",
	Long:  `Wiz is a TUI used to manage your git worktrees efficiently.`,
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	setVersion()
	rootCmd.Version = info.Main.Version
	rootCmd.AddCommand(cloneCmd)
	rootCmd.AddCommand(addCmd)
	rootCmd.AddCommand(versionCmd)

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
