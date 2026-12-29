package cli

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"

	"github.com/rs/zerolog"
	"github.com/utahta/go-cronowriter"

	"github.com/lightglitch/seekerr/v2/internal/anilist"
	"github.com/lightglitch/seekerr/v2/internal/arr"
	"github.com/lightglitch/seekerr/v2/internal/config"
	"github.com/lightglitch/seekerr/v2/internal/daemon"
	"github.com/lightglitch/seekerr/v2/internal/filter"
	"github.com/lightglitch/seekerr/v2/internal/httpx"
	"github.com/lightglitch/seekerr/v2/internal/importer"
	"github.com/lightglitch/seekerr/v2/internal/lists"
	"github.com/lightglitch/seekerr/v2/internal/mdblist"
	"github.com/lightglitch/seekerr/v2/internal/media"
	"github.com/lightglitch/seekerr/v2/internal/notify"
	"github.com/lightglitch/seekerr/v2/internal/omdb"
	"github.com/lightglitch/seekerr/v2/internal/store"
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
	if key := cfg.Services.Mdblist.APIKey; key != "" {
		app.Ratings = append(app.Ratings, mdblist.New(key, client))
	}
	if key := cfg.Services.Omdb.APIKey; key != "" {
		if backup := omdb.New(key, client); len(app.Ratings) == 0 {
			app.Ratings = append(app.Ratings, backup)
		} else {
			app.Backup = backup
		}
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
		list := importer.List{Filters: map[media.Type]*filter.Filter{}, Disabled: l.Disabled()}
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
	app.Saved = saved(app, anime)
	slices.SortFunc(app.Lists, func(a, b importer.List) int { return cmp.Compare(a.Name, b.Name) })
	return app, nil
}

// saved lists what is kept between restarts.
func saved(app *importer.Importer, anime *anilist.Client) map[string]any {
	parts := map[string]any{"sent": &app.Sent, "anilist scores": &anime.Scores, "anilist titles": &anime.Titles}
	for _, ratings := range append(slices.Clone(app.Ratings), app.Backup) {
		switch r := ratings.(type) {
		case *omdb.Client:
			parts["omdb"] = &r.Cache
		case *mdblist.Client:
			parts["mdblist"] = &r.Cache
		}
	}
	return parts
}

// connectStore keeps a missing database out of the importer.
func connectStore(app *importer.Importer, db *store.DB) {
	if db != nil {
		app.Store = db
	}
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

// program is what the commands that import need.
type program struct {
	cfg *config.Config
	app *importer.Importer
	log zerolog.Logger
	db  *store.DB // nil when it does not open

	problem  string                   // mistakes in the configuration, which only the web page can fix
	schedule string                   // replaces the configured one
	adjust   func(*importer.Importer) // for tests, to use fake services
}

func (p *program) settings(cfg *config.Config) daemon.Settings {
	return daemon.Settings{Schedule: cmp.Or(p.schedule, cfg.Cron), NearMisses: cfg.Importer.NearMisses}
}

func start(path string, console io.Writer) (*program, error) {
	cfg, err := config.Load(path)
	if err != nil {
		return nil, err
	}
	return startWith(cfg, console)
}

// startSetup also accepts a configuration that is missing or has mistakes when the web page is on,
// because the user can finish it there. Until then, nothing is imported.
func startSetup(path string, console io.Writer) (*program, error) {
	cfg, err := config.Load(path)
	if on, _ := strconv.ParseBool(os.Getenv("SEEKERR_WEB_ENABLED")); on && errors.Is(err, config.ErrMissing) {
		path = cmp.Or(path, config.DefaultPath())
		if err := createConfig(path, starterData{}); err != nil {
			return nil, err
		}
		cfg, err = config.Load(path)
	}
	if err != nil && (cfg == nil || !cfg.Web.Enabled) {
		return nil, err
	}
	p, failed := startWith(cfg, console)
	if failed != nil {
		return nil, errors.Join(err, failed)
	}
	if err != nil {
		p.problem = err.Error()
		p.log.Warn().Msg("Open the web page to finish the configuration. Nothing is imported until then.")
	}
	return p, nil
}

func startWith(cfg *config.Config, console io.Writer) (*program, error) {
	log, err := newLogger(cfg.Logger, console)
	if err != nil {
		return nil, err
	}
	for _, warning := range cfg.Warnings {
		log.Warn().Msg(warning)
	}
	app, err := newApp(cfg, log)
	if err != nil {
		return nil, err
	}
	db, err := store.Open(store.Path(cfg.Path))
	if err != nil {
		log.Warn().Err(err).Msg("There is no history, and a restart forgets the ratings")
	}
	connectStore(app, db)
	return &program{cfg: cfg, app: app, log: log, db: db}, nil
}

func (p *program) close() {
	if p.db != nil {
		_ = p.db.Close()
	}
}
