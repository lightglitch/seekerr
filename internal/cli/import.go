package cli

import (
	"io"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/lightglitch/seekerr/v2/internal/daemon"
	"github.com/lightglitch/seekerr/v2/internal/importer"
)

func importCommand(path *string) *cobra.Command {
	var options importer.Options
	cmd := &cobra.Command{
		Use:   "import",
		Short: "Import the lists once.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			p, err := start(*path, cmd.ErrOrStderr())
			if err != nil {
				return err
			}
			defer p.close()
			if !cmd.Flags().Changed("near-misses") && !cmd.Flags().Changed("revision") {
				options.NearMisses = p.cfg.Importer.NearMisses
			}
			results, err := p.app.Run(cmd.Context(), options)
			if options.DryRun {
				printResults(cmd.OutOrStdout(), results)
			}
			return err
		},
	}
	cmd.Flags().StringVarP(&options.List, "list", "l", "all", "name of the list to import")
	cmd.Flags().BoolVarP(&options.DryRun, "dry-run", "n", false, "show what would be added, without changing or sending anything")
	cmd.Flags().BoolVar(&options.NearMisses, "near-misses", false, "notify about items that only fail one filter")
	cmd.Flags().BoolVarP(&options.NearMisses, "revision", "r", false, "")
	_ = cmd.Flags().MarkDeprecated("revision", "use --near-misses")
	return cmd
}

func printResults(w io.Writer, results []importer.Result) {
	table := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	say(table, "\nRESULT\tLIST\tTYPE\tTITLE\tREASON")
	count := map[importer.Outcome]int{}
	for _, r := range results {
		count[r.Outcome]++
		say(table, "%s\t%s\t%s\t%s\t%s", r.Outcome, r.List, r.Item.Type, r.Item, r.Reason)
	}
	_ = table.Flush()
	say(w, "\nDry run, nothing was changed: %d of %d would be added, and %d are near misses.", count[importer.WouldAdd], len(results), count[importer.NearMiss])
}

func cronCommand(path *string) *cobra.Command {
	var schedule string
	cmd := &cobra.Command{
		Use:   "cron",
		Short: "Keep running and import the lists on a schedule. It also has the web page.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			p, err := startSetup(*path, cmd.ErrOrStderr())
			if err != nil {
				return err
			}
			defer p.close()
			p.schedule = schedule
			settings := p.settings(p.cfg)
			if p.problem != "" {
				settings.Paused = "finish the configuration first"
			}
			d, err := daemon.New(p.app, p.log, settings)
			if err != nil {
				return err
			}
			if !p.cfg.Web.Enabled {
				return d.Run(cmd.Context())
			}
			return serve(cmd.Context(), p, d)
		},
	}
	cmd.Flags().StringVarP(&schedule, "schedule", "s", "", "use this schedule instead of the configured one")
	return cmd
}
