// Package cli has the commands.
package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"runtime"
	"runtime/debug"
	"syscall"

	"github.com/spf13/cobra"
)

// Set when building a release.
var version, commit, date = "", "", ""

func versionNumber() string {
	v := version
	if v == "" {
		v = "dev"
		if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
			v = info.Main.Version
		}
	}
	return v
}

func versionText() string {
	text := fmt.Sprintf("seekerr %s %s/%s", versionNumber(), runtime.GOOS, runtime.GOARCH)
	if commit != "" {
		text += fmt.Sprintf(" (%s, %s)", commit, date)
	}
	return text
}

func newRoot() *cobra.Command {
	var path string
	root := &cobra.Command{
		Use:   "seekerr",
		Short: "Add good movies and series to Radarr and Sonarr from internet lists.",
		Long: `Add good movies and series to Radarr and Sonarr from internet lists.

Start with "seekerr init" to create a configuration, "seekerr check" to test it
and "seekerr import --dry-run" to see what would be added.`,
		SilenceUsage: true,
	}
	root.PersistentFlags().StringVar(&path, "config", "", "configuration file (default config/seekerr.yaml)")
	root.AddCommand(importCommand(&path), cronCommand(&path), checkCommand(&path), initCommand(&path), &cobra.Command{
		Use:   "version",
		Short: "Print the version.",
		Args:  cobra.NoArgs,
		Run:   func(cmd *cobra.Command, _ []string) { say(cmd.OutOrStdout(), "%s", versionText()) },
	})
	return root
}

// Execute runs the command line. Ctrl+C and "docker stop" end it cleanly.
func Execute() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := newRoot().ExecuteContext(ctx)
	stop()
	if err != nil {
		os.Exit(1)
	}
}

func say(w io.Writer, format string, args ...any) {
	_, _ = fmt.Fprintf(w, format+"\n", args...)
}
