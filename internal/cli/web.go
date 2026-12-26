package cli

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/rs/zerolog"

	"github.com/lightglitch/seekerr/v2/internal/arr"
	"github.com/lightglitch/seekerr/v2/internal/config"
	"github.com/lightglitch/seekerr/v2/internal/daemon"
	"github.com/lightglitch/seekerr/v2/internal/web"
)

// serve runs the daemon and the web page until the context ends.
func serve(ctx context.Context, p *program, d *daemon.Daemon) error {
	listener, err := net.Listen("tcp", p.cfg.Web.Listen)
	if err != nil {
		return fmt.Errorf("web.listen: %w", err)
	}
	api := &web.Server{Daemon: d, Store: p.db, App: newWebApp(p.cfg), Hosts: p.cfg.Web.Hosts}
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
	mu       sync.Mutex
	cfg      *config.Config
	overview web.Overview
}

func newWebApp(cfg *config.Config) *webApp { return &webApp{cfg: cfg, overview: overview(cfg)} }

func (a *webApp) Overview() web.Overview {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.overview
}

func overview(cfg *config.Config) web.Overview {
	o := web.Overview{Version: versionNumber(), Warnings: append([]string{}, cfg.Warnings...), Ratings: []string{"OMDb"}, Lists: []web.List{}}
	if cfg.Services.Mdblist.APIKey != "" {
		o.Ratings = append(o.Ratings, "MDBList")
	}
	if cfg.Importer.NeedsAnilist() {
		o.Ratings = append(o.Ratings, "AniList")
	}
	app, err := newApp(cfg, zerolog.Nop())
	if err != nil { // it was fine when it started
		return o
	}
	for _, l := range app.Lists {
		list := web.List{Name: l.Name, Type: l.Type, Media: cfg.Importer.Lists[l.Name].Media}
		if l.Err != nil {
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
	app, err := newApp(cfg, zerolog.Nop())
	if err != nil {
		return []web.Connection{}
	}
	connections := make([]web.Connection, len(app.Libraries))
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
			connections[i] = c
		})
	}
	wait.Wait()
	return connections
}
