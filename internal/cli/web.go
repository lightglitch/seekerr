package cli

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/rs/zerolog"

	"github.com/lightglitch/seekerr/v2/internal/arr"
	"github.com/lightglitch/seekerr/v2/internal/config"
	"github.com/lightglitch/seekerr/v2/internal/daemon"
	"github.com/lightglitch/seekerr/v2/internal/httpx"
	"github.com/lightglitch/seekerr/v2/internal/importer"
	"github.com/lightglitch/seekerr/v2/internal/lists"
	"github.com/lightglitch/seekerr/v2/internal/mdblist"
	"github.com/lightglitch/seekerr/v2/internal/media"
	"github.com/lightglitch/seekerr/v2/internal/omdb"
	"github.com/lightglitch/seekerr/v2/internal/web"
)

// serve runs the daemon and the web page until the context ends.
func serve(ctx context.Context, p *program, d *daemon.Daemon) error {
	listener, err := net.Listen("tcp", p.cfg.Web.Listen)
	if err != nil {
		return fmt.Errorf("web.listen: %w", err)
	}
	api := &web.Server{Daemon: d, Store: p.db, App: newWebApp(p, d), Hosts: p.cfg.Web.Hosts}
	server := &http.Server{Handler: api.Handler(), ReadHeaderTimeout: 10 * time.Second, ReadTimeout: time.Minute, IdleTimeout: 2 * time.Minute}
	p.log.Info().Msgf("The web page is on %s. It has no sign-in, so keep it in your network.", listener.Addr())
	var wait sync.WaitGroup
	wait.Go(func() {
		if err := server.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
			p.log.Error().Err(err).Msg("The web page stopped")
		}
	})
	err = d.Run(ctx)
	end, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if server.Shutdown(end) != nil {
		_ = server.Close()
	}
	wait.Wait()
	return err
}

// webApp tells the page about the configuration.
type webApp struct {
	program *program
	daemon  *daemon.Daemon
	salt    []byte
	saving  sync.Mutex

	mu       sync.Mutex // for everything below
	cfg      *config.Config
	overview web.Overview
}

func newWebApp(p *program, d *daemon.Daemon) *webApp {
	a := &webApp{program: p, daemon: d, salt: []byte(rand.Text()), cfg: p.cfg, overview: overview(p.cfg)}
	a.overview.Setup = p.problem
	return a
}

func (a *webApp) Overview() web.Overview {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.overview
}

func overview(cfg *config.Config) web.Overview {
	o := web.Overview{Version: versionNumber(), Warnings: append([]string{}, cfg.Warnings...), Ratings: []string{}, Lists: []web.List{}}
	if cfg.Services.Mdblist.APIKey != "" {
		o.Ratings = append(o.Ratings, "MDBList")
	}
	if cfg.Services.Omdb.APIKey != "" {
		o.Ratings = append(o.Ratings, "OMDb")
	}
	if cfg.Importer.NeedsAnilist() {
		o.Ratings = append(o.Ratings, "AniList")
	}
	if file, err := os.ReadFile(cfg.Path); err == nil && editable(cfg.Path) {
		o.Upgradable = cfg.Upgradable(file)
	}
	app, err := newApp(cfg, zerolog.Nop())
	if err != nil { // it was fine when it started
		return o
	}
	for _, l := range app.Lists {
		settings := cfg.Importer.Lists[l.Name]
		list := web.List{Name: l.Name, Type: l.Type, Media: settings.Media, Enabled: !l.Disabled, Minimums: map[media.Type]media.Ratings{}}
		for t := range l.Filters {
			list.Minimums[t] = cfg.Importer.FilterFor(settings, t).Minimums()
		}
		if l.Err != nil && !l.Disabled {
			list.Error = l.Err.Error()
		}
		o.Lists = append(o.Lists, list)
	}
	return o
}

// Connections uses its own clients, because the daemon can be using the others.
func (a *webApp) Connections(ctx context.Context) []web.Connection {
	a.mu.Lock()
	cfg := a.cfg
	a.mu.Unlock()
	return connections(ctx, cfg)
}

const testTimeout = 10 * time.Second

// testable has the services that Test knows, with the part of the settings that it can change.
var testable = map[string]string{
	"Radarr": "services.radarr.", "Sonarr": "services.sonarr.", "MDBList": "services.mdblist.", "OMDb": "services.omdb.",
	"AniList": "services.anilist.", "TMDB": "services.tmdb.", "Trakt": "services.trakt.",
}

// Test makes the same checks as Save. So a new address needs the key again, and nobody can use this
// to send the saved key to another server.
func (a *webApp) Test(ctx context.Context, name string, changes map[string]any) (web.Connection, error) {
	part, ok := testable[name]
	if !ok {
		return web.Connection{}, errors.New("there is no test for this service")
	}
	for path := range changes {
		if !strings.HasPrefix(path, part) {
			return web.Connection{}, fmt.Errorf("%s does not belong to %s", path, name)
		}
	}
	file, cfg, err := a.load()
	if cfg == nil {
		return web.Connection{}, err
	}
	if len(changes) > 0 {
		_, cfg, err = cfg.Edit(file, changes)
	}
	if cfg == nil {
		return web.Connection{}, err
	}
	// Mistakes in other settings do not matter here, such as during the first setup.
	if err := complete(cfg, name); err != nil {
		return web.Connection{}, err
	}
	// The user is waiting, so a wrong address must fail soon.
	cfg.Services.HTTP.Retry = 0
	ctx, cancel := context.WithTimeout(ctx, testTimeout)
	defer cancel()
	if name != "Radarr" && name != "Sonarr" {
		return a.testData(ctx, cfg, name)
	}
	for _, connection := range connections(ctx, cfg) {
		if connection.Name == name {
			return connection, nil
		}
	}
	return web.Connection{}, fmt.Errorf("%s has no address", name)
}

// complete tells what a service needs before it can be tested.
func complete(cfg *config.Config, name string) error {
	s := cfg.Services
	switch name {
	case "Radarr":
		if s.Radarr.URL == "" || s.Radarr.APIKey == "" {
			return errors.New("enter the address and the API key first")
		}
	case "Sonarr":
		if s.Sonarr.URL == "" || s.Sonarr.APIKey == "" {
			return errors.New("enter the address and the API key first")
		}
	case "AniList": // it has no key
	default:
		if map[string]string{"MDBList": s.Mdblist.APIKey, "OMDb": s.Omdb.APIKey, "TMDB": s.Tmdb.APIKey, "Trakt": s.Trakt.APIKey}[name] == "" {
			return errors.New("enter the key first")
		}
	}
	return nil
}

// testData makes one small call to a data service. It has its own clients, so it always asks the
// service, also when an import remembers the answer or was refused.
func (a *webApp) testData(ctx context.Context, cfg *config.Config, name string) (web.Connection, error) {
	app, err := newApp(cfg, zerolog.Nop())
	if err != nil {
		return web.Connection{}, err
	}
	if a.program.adjust != nil {
		a.program.adjust(app)
	}
	switch name {
	case "MDBList", "OMDb":
		err = testRatings(ctx, app, name)
	default:
		err = app.Reader.(*lists.Reader).Test(ctx, strings.ToLower(name))
	}
	c := web.Connection{Name: name, Profiles: []string{}, RootFolders: []string{}}
	switch {
	case err == nil:
	case httpx.IsStatus(err, 401, 403), strings.Contains(strings.ToLower(err.Error()), "invalid api key"):
		c.Error = name + " rejected the API key"
	default:
		c.Error = err.Error()
	}
	return c, nil
}

func testRatings(ctx context.Context, app *importer.Importer, name string) error {
	for _, ratings := range append(slices.Clone(app.Ratings), app.Backup) {
		found := ""
		switch ratings.(type) {
		case *mdblist.Client:
			found = "MDBList"
		case *omdb.Client:
			found = "OMDb"
		}
		if found == name {
			movie := media.Item{Type: media.Movie, Imdb: "tt0111161"}
			err := ratings.Enrich(ctx, &movie)
			if err == nil && movie.Ratings.Imdb == 0 {
				err = errors.New("the rating of a famous movie is missing")
			}
			return err
		}
	}
	return fmt.Errorf("%s has no key", name)
}

func connections(ctx context.Context, cfg *config.Config) []web.Connection {
	app, err := newApp(cfg, zerolog.Nop())
	if err != nil {
		return []web.Connection{}
	}
	found := make([]web.Connection, len(app.Libraries))
	var wait sync.WaitGroup
	for i, library := range app.Libraries {
		wait.Go(func() {
			c := web.Connection{Name: library.Name(), Profiles: []string{}, RootFolders: []string{}}
			o, err := library.(interface {
				Options(context.Context) (*arr.Options, error)
			}).Options(ctx)
			if err == nil {
				// The choices also help when the current ones are wrong.
				c.Version = o.Version
				c.Profiles = append(c.Profiles, o.Profiles...)
				c.RootFolders = append(c.RootFolders, o.RootFolders...)
				err = library.Connect(ctx)
			}
			if err != nil {
				c.Error = err.Error()
			}
			found[i] = c
		})
	}
	wait.Wait()
	return found
}

// revision identifies the content of the file. The salt makes it useless for guessing keys.
func (a *webApp) revision(file []byte) string {
	mac := hmac.New(sha256.New, a.salt)
	mac.Write(file)
	return hex.EncodeToString(mac.Sum(nil))
}

func editable(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	return ext == ".yaml" || ext == ".yml"
}

// load reads the file again, because the user can also edit it.
func (a *webApp) load() (file []byte, cfg *config.Config, err error) {
	path := a.program.cfg.Path
	if !editable(path) {
		return nil, nil, errors.New("only YAML files can be edited here")
	}
	if file, err = os.ReadFile(path); err != nil {
		return nil, nil, err
	}
	cfg, err = config.Parse(path, file)
	return file, cfg, err
}

func (a *webApp) Settings() (*web.Settings, error) {
	file, cfg, err := a.load()
	if cfg == nil {
		return nil, err
	}
	settings := &web.Settings{Revision: a.revision(file), Values: cfg.Values(), Locked: config.Locked()}
	if err != nil {
		settings.Problem = err.Error()
	}
	return settings, nil
}

func (a *webApp) Save(revision string, changes map[string]any) error {
	a.saving.Lock()
	defer a.saving.Unlock()
	file, cfg, err := a.load()
	if cfg == nil {
		return err
	}
	if revision != a.revision(file) {
		return web.ErrChanged
	}
	edited, now, err := cfg.Edit(file, changes)
	if err != nil {
		return err
	}
	return a.use(cfg, file, now, edited, changes)
}

func (a *webApp) Upgrade() error {
	a.saving.Lock()
	defer a.saving.Unlock()
	file, cfg, err := a.load()
	if err != nil {
		return err
	}
	edited, now, err := cfg.Upgrade(file)
	if err != nil {
		return err
	}
	return a.use(cfg, file, now, edited, nil)
}

// use writes the new file, and changes the daemon to its settings.
func (a *webApp) use(cfg *config.Config, file []byte, now *config.Config, edited []byte, changes map[string]any) error {
	app, err := newApp(now, a.program.log)
	if err != nil {
		return err
	}
	if a.program.adjust != nil {
		a.program.adjust(app)
	}
	if err := checkLists(app, overview(cfg), changes); err != nil {
		return err
	}
	if _, err := (daemon.Settings{Schedule: now.Cron}).Check(); err != nil {
		return err
	}
	connectStore(app, a.program.db)
	if !bytes.Equal(file, edited) { // the backup would lose the file from before
		if err := write(cfg.Path, file, edited); err != nil {
			return err
		}
	}
	if err := a.daemon.Replace(app, a.program.settings(now)); err != nil {
		return err
	}
	a.program.log.Info().Msg("The settings were changed on the web page.")
	a.mu.Lock()
	defer a.mu.Unlock()
	a.cfg, a.overview = now, overview(now)
	return nil
}

// checkLists refuses new mistakes in lists. The ones from before do not stop other changes, and
// the ones of disabled lists do no harm.
func checkLists(app *importer.Importer, before web.Overview, changes map[string]any) error {
	for _, list := range app.Lists {
		changed := false
		for path := range changes {
			changed = changed || strings.HasPrefix(path, "importer.lists."+list.Name+".")
		}
		worked := !slices.ContainsFunc(before.Lists, func(l web.List) bool { return l.Name == list.Name && l.Error != "" })
		if list.Err != nil && !list.Disabled && (changed || worked) {
			return fmt.Errorf("list %s: %w", list.Name, list.Err)
		}
		if changed && strings.EqualFold(list.Type, "imdb") && !filepath.IsLocal(list.URL) {
			return fmt.Errorf("list %s: the file must be next to the configuration", list.Name)
		}
	}
	return nil
}

// write keeps the owner and the permissions of the file, and works when only this file is mounted
// in Docker. The backup has the content from before.
func write(path string, before, after []byte) error {
	if err := os.WriteFile(path+".bak", before, 0o600); err != nil {
		return fmt.Errorf("the backup failed, so nothing was changed: %w", err)
	}
	if err := os.WriteFile(path, after, 0o600); err != nil {
		return fmt.Errorf("saving failed, and %s.bak has the settings from before: %w", filepath.Base(path), err)
	}
	return nil
}
