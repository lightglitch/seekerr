package cli

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/robfig/cron/v3"
	"github.com/spf13/cobra"

	"github.com/lightglitch/seekerr/v2/internal/importer"
)

func importCommand(path *string) *cobra.Command {
	var options importer.Options
	cmd := &cobra.Command{
		Use:   "import",
		Short: "Import the lists once.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, app, _, err := start(*path, cmd.ErrOrStderr())
			if err != nil {
				return err
			}
			if !cmd.Flags().Changed("revision") {
				options.Revision = cfg.Importer.Revision
			}
			results, err := app.Run(cmd.Context(), options)
			if options.DryRun {
				printResults(cmd.OutOrStdout(), results)
			}
			return err
		},
	}
	cmd.Flags().StringVarP(&options.List, "list", "l", "all", "name of the list to import")
	cmd.Flags().BoolVarP(&options.DryRun, "dry-run", "n", false, "show what would be added, without changing or sending anything")
	cmd.Flags().BoolVarP(&options.Revision, "revision", "r", false, "notify about rejected items that match the revision rules")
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
	say(w, "\nDry run, nothing was changed: %d of %d would be added.", count[importer.WouldAdd], len(results))
}

func cronCommand(path *string) *cobra.Command {
	var schedule string
	cmd := &cobra.Command{
		Use:   "cron",
		Short: "Keep running and import the lists on a schedule.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, app, log, err := start(*path, cmd.ErrOrStderr())
			if err != nil {
				return err
			}
			if schedule == "" {
				schedule = cfg.Cron
			}
			times, err := cron.ParseStandard(schedule)
			if err != nil {
				return fmt.Errorf("invalid schedule: %w", err)
			}
			ctx := cmd.Context()
			for {
				// Waiting here, after the import, means that two imports never run together.
				next := times.Next(time.Now())
				if next.IsZero() {
					return fmt.Errorf("the schedule %q never happens", schedule)
				}
				log.Info().Msgf("Next import at %s.", next.Format(time.DateTime))
				select {
				case <-ctx.Done():
					log.Info().Msg("Stopped.")
					return nil
				case <-time.After(time.Until(next)):
				}
				if _, err := app.Run(ctx, importer.Options{Revision: cfg.Importer.Revision}); err != nil {
					for _, line := range strings.Split(err.Error(), "\n") {
						log.Error().Msg(line)
					}
				}
			}
		},
	}
	cmd.Flags().StringVarP(&schedule, "schedule", "s", "", "use this schedule instead of the configured one")
	return cmd
}
