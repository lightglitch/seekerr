// Package web serves the page and its API.
package web

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/lightglitch/seekerr/v2/internal/daemon"
	"github.com/lightglitch/seekerr/v2/internal/filter"
	"github.com/lightglitch/seekerr/v2/internal/importer"
	"github.com/lightglitch/seekerr/v2/internal/media"
	"github.com/lightglitch/seekerr/v2/internal/store"
)

// Server has what the API needs.
type Server struct {
	Daemon *daemon.Daemon
	Store  *store.DB // nil without a history
	App    App
	Hosts  []string // more names that the page may have
}

// App is what the page shows of the configuration. It must not have keys.
type App interface {
	Overview() Overview
	Connections(ctx context.Context) []Connection
	// Test connects to Radarr, Sonarr or a data service with changes that are not saved.
	Test(ctx context.Context, name string, changes map[string]any) (Connection, error)
	Settings() (*Settings, error)
	// Save changes settings by their path, and uses them from the next import on.
	Save(revision string, changes map[string]any) error
	// Upgrade gives old settings in the file their current names.
	Upgrade() error
}

// ErrChanged means that the file is not the one that the page shows.
var ErrChanged = errors.New("the configuration file changed in the meantime, reload the page")

// Settings is what the page can edit.
type Settings struct {
	Revision string            `json:"revision"`
	Problem  string            `json:"problem"` // when the file is not valid
	Values   map[string]any    `json:"values"`  // by path
	Locked   map[string]string `json:"locked"`  // path to environment variable
}

// Overview is the part of the configuration that needs no calls.
type Overview struct {
	Version  string   `json:"version"`
	Warnings []string `json:"warnings"`
	// Upgradable means that Upgrade solves some of the warnings.
	Upgradable bool     `json:"upgradable"`
	Setup      string   `json:"setup"`   // what is missing in the configuration before it can import
	Ratings    []string `json:"ratings"` // names of the services
	Lists      []List   `json:"lists"`
}

// List is a configured list.
type List struct {
	Name  string `json:"name"`
	Type  string `json:"type"`
	Media string `json:"media"`
	Error string `json:"error"`
	// Enabled lists are the ones that imports read.
	Enabled bool `json:"enabled"`
	// Minimums are the lowest scores that pass the filters now.
	Minimums map[media.Type]media.Ratings `json:"minimums"`
}

// Connection is the state of Radarr, Sonarr or a data service. Only the first two have more than an error.
type Connection struct {
	Name        string   `json:"name"`
	Error       string   `json:"error"`
	Version     string   `json:"version"`
	Profiles    []string `json:"profiles"`
	RootFolders []string `json:"rootFolders"`
}

// posters are the servers with the pictures that Radarr, Sonarr and OMDb know.
const posters = "https://image.tmdb.org https://artworks.thetvdb.com https://m.media-amazon.com"

// Handler returns the page and its API.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/status", s.status)
	mux.HandleFunc("GET /api/connections", func(w http.ResponseWriter, r *http.Request) { reply(w, s.App.Connections(r.Context())) })
	mux.HandleFunc("POST /api/connections/test", s.test)
	mux.HandleFunc("GET /api/runs", s.runs)
	mux.HandleFunc("DELETE /api/runs", s.clear)
	mux.HandleFunc("GET /api/items", s.items)
	mux.HandleFunc("POST /api/items/add", s.add)
	mux.HandleFunc("POST /api/import", s.start)
	mux.HandleFunc("POST /api/stop", func(w http.ResponseWriter, _ *http.Request) {
		s.Daemon.Stop()
		reply(w, nil)
	})
	mux.HandleFunc("GET /api/settings", s.settings)
	mux.HandleFunc("GET /api/schedule", schedule)
	mux.HandleFunc("POST /api/rules/check", checkRules)
	mux.HandleFunc("PATCH /api/settings", s.save)
	mux.HandleFunc("POST /api/settings/upgrade", s.upgrade)
	mux.HandleFunc("/api/", func(w http.ResponseWriter, _ *http.Request) { fail(w, http.StatusNotFound, "not found") })
	mux.Handle("/", page(files))
	// Other websites that the user visits must not use the API.
	return s.protect(http.NewCrossOriginProtection().Handler(mux))
}

func (s *Server) protect(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: "+posters+"; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		if !s.knownHost(r.Host) {
			fail(w, http.StatusForbidden, "this host name is not allowed, add it to web.hosts in the configuration")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// knownHost refuses names that a website could point to this server to read it (DNS rebinding).
// Addresses and names of a local network cannot be used for that.
func (s *Server) knownHost(host string) bool {
	if name, _, err := net.SplitHostPort(host); err == nil {
		host = name
	}
	host = strings.ToLower(strings.TrimSuffix(strings.Trim(host, "[]"), "."))
	return host != "" && (net.ParseIP(host) != nil || !strings.Contains(host, ".") || strings.HasSuffix(host, ".local") ||
		slices.ContainsFunc(s.Hosts, func(known string) bool { return strings.EqualFold(known, host) }))
}

// user is who signed in to the proxy in front of the page.
type user struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

// userOf reads the headers that proxies such as Tinyauth, Authelia and Authentik can add. Anybody
// can send them, so they are only good to show a name, and must never allow anything.
func userOf(r *http.Request) user {
	return user{Name: cmp.Or(r.Header.Get("Remote-Name"), r.Header.Get("Remote-User")), Email: r.Header.Get("Remote-Email")}
}

func (s *Server) status(w http.ResponseWriter, r *http.Request) {
	answer := struct {
		Overview
		Import  daemon.Status `json:"import"`
		History bool          `json:"history"`
		LastRun int64         `json:"lastRun"` // changes when there is a new import to show
		User    user          `json:"user"`
	}{s.App.Overview(), s.Daemon.Status(), s.Store != nil, 0, userOf(r)}
	if s.Store != nil {
		var err error
		if answer.LastRun, err = s.Store.LastRun(); err != nil {
			fail(w, http.StatusInternalServerError, err.Error())
			return
		}
	}
	reply(w, answer)
}

func (s *Server) settings(w http.ResponseWriter, _ *http.Request) {
	settings, err := s.App.Settings()
	if err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}
	reply(w, settings)
}

func (s *Server) save(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Revision string
		Changes  map[string]any
	}
	if !read(w, r, &request) {
		return
	}
	switch err := s.App.Save(request.Revision, request.Changes); {
	case errors.Is(err, ErrChanged):
		fail(w, http.StatusConflict, err.Error())
	case err != nil:
		fail(w, http.StatusUnprocessableEntity, err.Error())
	default:
		s.settings(w, r)
	}
}

func (s *Server) upgrade(w http.ResponseWriter, _ *http.Request) {
	if err := s.App.Upgrade(); err != nil {
		fail(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	reply(w, nil)
}

func (s *Server) test(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Name    string
		Changes map[string]any
	}
	if !read(w, r, &request) {
		return
	}
	connection, err := s.App.Test(r.Context(), request.Name, request.Changes)
	if err != nil {
		fail(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	reply(w, connection)
}

func (s *Server) runs(w http.ResponseWriter, _ *http.Request) {
	runs := []store.Run{}
	if s.Store != nil {
		found, err := s.Store.Runs()
		if err != nil {
			fail(w, http.StatusInternalServerError, err.Error())
			return
		}
		runs = append(runs, found...)
	}
	reply(w, runs)
}

// clear removes the history.
func (s *Server) clear(w http.ResponseWriter, _ *http.Request) {
	if s.Store != nil {
		if err := s.Store.Clear(); err != nil {
			fail(w, http.StatusInternalServerError, err.Error())
			return
		}
	}
	reply(w, nil)
}

func (s *Server) items(w http.ResponseWriter, r *http.Request) {
	form := r.URL.Query()
	number := func(name string) int {
		n, _ := strconv.Atoi(form.Get(name))
		return max(n, 0)
	}
	query := store.Query{
		Run: int64(number("run")), List: form.Get("list"), Outcome: form.Get("outcome"), Text: form.Get("text"),
		Type:  media.Type(form.Get("type")),
		Limit: min(max(number("limit"), 1), 200), Offset: number("offset"),
	}
	answer := struct {
		Total int          `json:"total"`
		Items []store.Item `json:"items"`
	}{Items: []store.Item{}}
	if s.Store != nil {
		found, total, err := s.Store.Items(query)
		if err != nil {
			fail(w, http.StatusInternalServerError, err.Error())
			return
		}
		answer.Total, answer.Items = total, append(answer.Items, found...)
	}
	reply(w, answer)
}

// add adds a near miss that the user wants after all.
func (s *Server) add(w http.ResponseWriter, r *http.Request) {
	var request struct{ ID int64 }
	if !read(w, r, &request) {
		return
	}
	var found []store.Item
	if s.Store != nil && request.ID > 0 {
		var err error
		if found, _, err = s.Store.Items(store.Query{ID: request.ID, Limit: 1}); err != nil {
			fail(w, http.StatusInternalServerError, err.Error())
			return
		}
	}
	if len(found) == 0 {
		fail(w, http.StatusNotFound, "this title is no longer in the history")
		return
	}
	i := found[0]
	if i.Outcome != string(importer.NearMiss) {
		fail(w, http.StatusUnprocessableEntity, "only near misses can be added")
		return
	}
	if !slices.ContainsFunc(s.App.Overview().Lists, func(l List) bool { return l.Name == i.List }) {
		fail(w, http.StatusUnprocessableEntity, fmt.Sprintf("the list %s no longer exists, so its settings are unknown", i.List))
		return
	}
	result, err := s.Daemon.Add(r.Context(), i.List, media.Item{
		Type: i.Type, Title: i.Title, Year: i.Year, Imdb: i.Imdb, Tmdb: i.Tmdb, Tvdb: i.Tvdb, Ratings: i.Ratings,
		Genre: i.Genres, Runtime: i.Runtime, About: media.About{Overview: i.Overview, Poster: i.Poster},
	})
	if err != nil {
		fail(w, http.StatusConflict, err.Error())
		return
	}
	reply(w, map[string]string{"outcome": string(result.Outcome), "reason": result.Reason})
}

// schedule tells when a schedule that is not saved would import.
func schedule(w http.ResponseWriter, r *http.Request) {
	times, err := daemon.Settings{Schedule: r.URL.Query().Get("cron")}.Check()
	if err != nil {
		fail(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	next := []time.Time{}
	for at := times.Next(time.Now()); !at.IsZero() && len(next) < 3; at = times.Next(at) {
		next = append(next, at)
	}
	reply(w, next)
}

// checkRules answers with the mistake of each rule, which is empty for the good ones.
func checkRules(w http.ResponseWriter, r *http.Request) {
	var request struct{ Rules []string }
	if !read(w, r, &request) {
		return
	}
	mistakes := make([]string, len(request.Rules))
	for i, rule := range request.Rules {
		mistakes[i] = filter.Mistake(rule)
	}
	reply(w, mistakes)
}

func (s *Server) start(w http.ResponseWriter, r *http.Request) {
	var request struct {
		List   string
		DryRun *bool
	}
	// A request that is not clear must not become an import.
	if !read(w, r, &request) {
		return
	}
	if request.DryRun == nil {
		fail(w, http.StatusBadRequest, "dryRun is missing")
		return
	}
	lists := s.App.Overview().Lists
	if request.List != "" {
		at := slices.IndexFunc(lists, func(l List) bool { return l.Name == request.List })
		if at < 0 {
			fail(w, http.StatusNotFound, "there is no list with that name")
			return
		}
		lists = lists[at : at+1]
	}
	if len(lists) > 0 && !slices.ContainsFunc(lists, func(l List) bool { return l.Enabled }) {
		problem := "all lists are disabled"
		if request.List != "" {
			problem = fmt.Sprintf("the list %s is disabled", request.List)
		}
		fail(w, http.StatusConflict, problem)
		return
	}
	// It is busy, or the configuration is not complete.
	if err := s.Daemon.Start(importer.Options{List: request.List, DryRun: *request.DryRun}); err != nil {
		fail(w, http.StatusConflict, err.Error())
		return
	}
	w.WriteHeader(http.StatusAccepted)
	reply(w, nil)
}

func read(w http.ResponseWriter, r *http.Request, into any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(into); err != nil {
		fail(w, http.StatusBadRequest, "the request is not valid: "+err.Error())
		return false
	}
	return true
}

func reply(w http.ResponseWriter, answer any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(answer)
}

func fail(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}

// page serves the built files, or a note when they are not in this build.
func page(files fs.FS) http.Handler {
	if files == nil {
		return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, "This seekerr was built without the web page. Use a release, the Docker image, or see the README.", http.StatusNotFound)
		})
	}
	server := http.FileServerFS(files)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// The names of the assets change with their content.
		cache := "no-cache"
		if strings.HasPrefix(r.URL.Path, "/assets/") {
			cache = "public, max-age=31536000, immutable"
		}
		w.Header().Set("Cache-Control", cache)
		server.ServeHTTP(w, r)
	})
}
