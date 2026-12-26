package cli

import (
	"fmt"
	"runtime"
	"runtime/debug"

	"github.com/spf13/cobra"
)

// Variables set by GoReleaser ldflags at build time.
var (
	Version = "dev"
	Commit  = "none"
	Date    = "unknown"
)
var shortVersion bool


// versionString returns the full version information printed by both the
// version subcommand and the root --version/-v flag, so the two can never
// disagree.
func versionString() string {
		coreVersion := "unknown"
		if buildInfo, ok := debug.ReadBuildInfo(); ok {
			for _, dep := range buildInfo.Deps {
				if dep.Path == "github.com/catnet-io/engine" {
					coreVersion = dep.Version
					break
				}
			}
		}
		return fmt.Sprintf("catnet/%s (%s/%s) %s\ncommit: %s  built: %s\nengine/%s\n", Version, runtime.GOOS, runtime.GOARCH, runtime.Version(), Commit, Date, coreVersion)
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print version information",
	Run: func(cmd *cobra.Command, args []string) {
		out := cmd.OutOrStdout()
		if shortVersion {
			fmt.Fprintln(out, Version)
			return
		}

		fmt.Fprint(out, versionString())
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
	versionCmd.Flags().BoolVar(&shortVersion, "short", false, "Print only the version number")
		// Setting rootCmd.Version makes cobra add a root-local --version/-v flag
		// (subcommands such as scan do not inherit it). The template calls
		// versionString so the flag prints exactly what catnet version prints,
		// rather than cobra's default line.
		rootCmd.Version = Version
		cobra.AddTemplateFunc("catnetVersionString", versionString)
		rootCmd.SetVersionTemplate("{{catnetVersionString}}")
}
