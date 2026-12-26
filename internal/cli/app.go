package cli

import (
	"cmp"
	"fmt"
	"io"
	"path/filepath"
	"slices"

	"github.com/rs/zerolog"
	"github.com/utahta/go-cronowriter"

	"github.com/lightglitch/seekerr/v2/internal/anilist"
	"github.com/lightglitch/seekerr/v2/internal/arr"
	"github.com/lightglitch/seekerr/v2/internal/config"
	"github.com/lightglitch/seekerr/v2/internal/filter"
	"github.com/lightglitch/seekerr/v2/internal/httpx"
	"github.com/lightglitch/seekerr/v2/internal/importer"
	"github.com/lightglitch/seekerr/v2/internal/lists"
	"github.com/lightglitch/seekerr/v2/internal/mdblist"
	"github.com/lightglitch/seekerr/v2/internal/media"
	"github.com/lightglitch/seekerr/v2/internal/notify"
	"github.com/lightglitch/seekerr/v2/internal/omdb"
)

// newApp connects all the parts.
func newApp(cfg *config.Config, log zerolog.Logger) (*importer.Importer, error) {
	h := cfg.Services.HTTP
	client := httpx.New(h.Timeout, h.Retry, h.RetryWaitTime, h.RetryMaxWaitTime, "seekerr (+https://github.com/lightglitch/seekerr)")
	notifier, err := notify.New(cfg.Notifications, client)
	if err != nil {
		return nil, err
	}
	anime := anilist.New(client)
	reader := lists.NewReader(lists.Keys{Trakt: cfg.Services.Trakt.APIKey, Tmdb: cfg.Services.Tmdb.APIKey}, client, anime)
	app := &importer.Importer{Logger: log, Reader: reader, Notifier: notifier}
	app.Ratings = []importer.Ratings{omdb.New(cfg.Services.Omdb.APIKey, client)}
	if key := cfg.Services.Mdblist.APIKey; key != "" {
		app.Ratings = append(app.Ratings, mdblist.New(key, client))
	}
	if cfg.Importer.NeedsAnilist() {
		app.Ratings = append(app.Ratings, anime)
	}
	if cfg.Services.Radarr.URL != "" {
		app.Libraries = append(app.Libraries, arr.NewRadarr(cfg.Services.Radarr, client))
	}
	if cfg.Services.Sonarr.URL != "" {
		app.Libraries = append(app.Libraries, arr.NewSonarr(cfg.Services.Sonarr, client))
	}

	for name, l := range cfg.Importer.Lists {
		list := importer.List{Filters: map[media.Type]*filter.Filter{}}
		list.List = lists.List{Name: name, Type: l.Type, URL: l.URL, Media: l.Types(), Anime: l.Anime, Dir: filepath.Dir(cfg.Path)}
		list.Target = media.Target{Quality: l.Quality, RootFolder: l.RootFolder, Monitor: l.Monitor}
		for _, t := range list.Media {
			f, err := filter.New(cfg.Importer.FilterFor(l, t))
			if err != nil {
				list.Err = cmp.Or(list.Err, err)
				continue
			}
			list.Filters[t] = f
			list.Limit = max(list.Limit, f.Limit())
			if !slices.ContainsFunc(app.Libraries, func(l importer.Library) bool { return l.Media() == t }) {
				list.Err = cmp.Or(list.Err, fmt.Errorf("it has %s items, but %s is not configured", t, map[media.Type]string{media.Movie: "Radarr", media.Series: "Sonarr"}[t]))
			}
		}
		list.Err = cmp.Or(list.Err, reader.Check(list.List))
		app.Lists = append(app.Lists, list)
	}
	slices.SortFunc(app.Lists, func(a, b importer.List) int { return cmp.Compare(a.Name, b.Name) })
	return app, nil
}

func newLogger(cfg config.Logger, console io.Writer) (zerolog.Logger, error) {
	level, err := zerolog.ParseLevel(cfg.Level)
	if err != nil {
		return zerolog.Nop(), fmt.Errorf("logger.level: %w", err)
	}
	if cfg.TimeFormat != "" {
		zerolog.TimeFieldFormat = cfg.TimeFormat
	}
	writers := []io.Writer{zerolog.ConsoleWriter{Out: console, TimeFormat: cfg.TimeFormat, NoColor: !cfg.Color}}
	if cfg.File != "" {
		file, err := cronowriter.New(cfg.File)
		if err != nil {
			return zerolog.Nop(), fmt.Errorf("logger.file: %w", err)
		}
		if cfg.Human {
			writers = append(writers, zerolog.ConsoleWriter{Out: file, TimeFormat: cfg.TimeFormat, NoColor: true})
		} else {
			writers = append(writers, file)
		}
	}
	return zerolog.New(zerolog.MultiLevelWriter(writers...)).Level(level).With().Timestamp().Logger(), nil
}

// start loads the configuration for the commands that import.
func start(path string, console io.Writer) (*config.Config, *importer.Importer, zerolog.Logger, error) {
	cfg, err := config.Load(path)
	if err != nil {
		return nil, nil, zerolog.Nop(), err
	}
	log, err := newLogger(cfg.Logger, console)
	if err != nil {
		return nil, nil, log, err
	}
	for _, warning := range cfg.Warnings {
		log.Warn().Msg(warning)
	}
	app, err := newApp(cfg, log)
	return cfg, app, log, err
}
