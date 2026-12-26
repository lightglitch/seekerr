package cli

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/rs/zerolog"
	"github.com/spf13/cobra"

	"github.com/lightglitch/seekerr/v2/internal/config"
	"github.com/lightglitch/seekerr/v2/internal/importer"
	"github.com/lightglitch/seekerr/v2/internal/media"
	"github.com/lightglitch/seekerr/v2/internal/notify"
)

func checkCommand(path *string) *cobra.Command {
	var notifications bool
	cmd := &cobra.Command{
		Use:   "check",
		Short: "Test the configuration, services and lists without changing anything.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx, out := cmd.Context(), cmd.OutOrStdout()
			cfg, err := config.Load(*path)
			if err != nil {
				return err
			}
			app, err := newApp(cfg, zerolog.Nop())
			if err != nil {
				return err
			}
			say(out, "[ok]    configuration %s", cfg.Path)
			for _, warning := range cfg.Warnings {
				say(out, "[warn]  %s", warning)
			}
			failed := false
			report := func(name, detail string, err error) {
				if err != nil {
					failed = true
					say(out, "[error] %s: %v", name, err)
					return
				}
				say(out, "[ok]    %s%s", name, detail)
			}
			var connected []importer.Library
			for _, library := range app.Libraries {
				warning, err := library.Connect(ctx)
				report(library.Name(), "", err)
				if err == nil {
					connected = append(connected, library)
				}
				if warning != "" {
					say(out, "[warn]  %s", warning)
				}
			}
			checkRatings(ctx, app, report)
			if notifications {
				checkNotifications(ctx, cfg, app, report)
			}
			for _, list := range app.Lists {
				example, err := checkList(ctx, app, connected, list)
				if err == nil && example == "" {
					say(out, "[warn]  list %s is empty", list.Name)
					continue
				}
				report("list "+list.Name, ", such as "+example, err)
			}
			if failed {
				return errors.New("some checks failed")
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&notifications, "notify", false, "also send a test message to the notification services")
	return cmd
}

func checkNotifications(ctx context.Context, cfg *config.Config, app *importer.Importer, report func(name, detail string, err error)) {
	sent := false
	for _, service := range cfg.Notifications {
		sent = sent || service.Webhook != ""
	}
	if !sent {
		report("notifications", "", errors.New("no service has a webhook"))
		return
	}
	app.Notifier.(*notify.Notifier).Test(ctx, func(service string, err error) { report(service, ", sent a test message", err) })
}

func checkRatings(ctx context.Context, app *importer.Importer, report func(name, detail string, err error)) {
	known := media.Item{Type: media.Movie, Imdb: "tt0111161"}
	report("OMDb", "", app.Ratings[0].Enrich(ctx, &known))
	if len(app.Ratings) == 1 {
		return
	}
	err := app.Ratings[1].Enrich(ctx, &known)
	r := known.Ratings
	if err == nil && (r.Trakt == 0 || r.Letterboxd == 0) {
		err = errors.New("the Trakt or Letterboxd rating of a famous movie is missing")
	}
	report("MDBList", fmt.Sprintf(", such as Trakt %d and Letterboxd %.1f", r.Trakt, r.Letterboxd), err)
}

// checkList returns the first item of a list.
func checkList(ctx context.Context, app *importer.Importer, connected []importer.Library, list importer.List) (string, error) {
	if list.Err != nil {
		return "", list.Err
	}
	for _, library := range connected {
		if slices.Contains(list.Media, library.Media()) {
			if err := library.Check(list.Target); err != nil {
				return "", err
			}
		}
	}
	items, err := app.Reader.Read(ctx, list.List)
	if err != nil || len(items) == 0 {
		return "", err
	}
	return items[0].String(), nil
}
