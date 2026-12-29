package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/rs/zerolog"

	"github.com/lightglitch/seekerr/v2/internal/config"
	"github.com/lightglitch/seekerr/v2/internal/daemon"
	"github.com/lightglitch/seekerr/v2/internal/importer"
	"github.com/lightglitch/seekerr/v2/internal/media"
	"github.com/lightglitch/seekerr/v2/internal/store"
	"github.com/lightglitch/seekerr/v2/internal/web"
)

// site is the page of a daemon that uses the fake services.
type site struct {
	*httptest.Server
	t      *testing.T
	daemon *daemon.Daemon
}

func (w *world) site(t *testing.T, path string) *site {
	t.Helper()
	p, err := startSetup(path, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	p.adjust = w.connect
	p.adjust(p.app)
	p.schedule = "0 0 1 1 *"
	settings := p.settings(p.cfg)
	settings.Paused = p.problem
	d, err := daemon.New(p.app, zerolog.Nop(), settings)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() { _ = d.Run(ctx); close(done) }()
	server := &web.Server{Daemon: d, Store: p.db, App: newWebApp(p, d)}
	s := &site{httptest.NewServer(server.Handler()), t, d}
	t.Cleanup(func() { s.Close(); cancel(); <-done; p.close() })
	return s
}

// call returns the status and the body.
func (s *site) call(method, path, body string, headers ...string) (int, string) {
	s.t.Helper()
	r, err := http.NewRequestWithContext(s.t.Context(), method, s.URL+path, strings.NewReader(body))
	if err != nil {
		s.t.Fatal(err)
	}
	for i := 0; i < len(headers); i += 2 {
		r.Header.Set(headers[i], headers[i+1])
		if headers[i] == "Host" {
			r.Host = headers[i+1]
		}
	}
	answer, err := http.DefaultClient.Do(r)
	if err != nil {
		s.t.Fatal(err)
	}
	defer func() { _ = answer.Body.Close() }()
	data, _ := io.ReadAll(answer.Body)
	return answer.StatusCode, string(data)
}

func (s *site) get(path string, into any) {
	s.t.Helper()
	status, body := s.call("GET", path, "")
	if err := json.Unmarshal([]byte(body), into); err != nil || status != http.StatusOK {
		s.t.Fatalf("%s: got %d %s", path, status, body)
	}
}

// start waits for the end of the import.
func (s *site) start(request string) {
	s.t.Helper()
	if status, body := s.call("POST", "/api/import", request); status != http.StatusAccepted {
		s.t.Fatalf("got %d %s", status, body)
	}
	s.wait()
}

func (s *site) wait() {
	s.t.Helper()
	for range 500 {
		if !s.daemon.Status().Running {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	s.t.Fatal("the import does not end")
}

// The web page can finish a configuration that does not exist yet.
func TestWebSetup(t *testing.T) {
	path := filepath.Join(t.TempDir(), "new", "seekerr.yaml")
	if _, err := startSetup(path, io.Discard); !errors.Is(err, config.ErrMissing) {
		t.Fatalf("got %v without the web page", err)
	}
	t.Setenv("SEEKERR_WEB_ENABLED", "true")
	w := newWorld(t)
	w.feed = []string{"Movie A"}
	s := w.site(t, path)
	setup := func() string {
		var status struct {
			web.Overview
			Import daemon.Status
		}
		s.get("/api/status", &status)
		if (status.Setup == "") == status.Import.Next.IsZero() {
			t.Errorf("setup %q, next import %s", status.Setup, status.Import.Next)
		}
		return status.Setup
	}
	if got := setup(); !strings.Contains(got, "services.mdblist.apiKey") || !strings.Contains(got, "services.radarr") {
		t.Errorf("got %q", got)
	}
	if status, body := s.call("POST", "/api/import", `{"dryRun":true}`); status < 400 {
		t.Errorf("an import started: %d %s", status, body)
	}

	// Radarr can be tested before the other settings are there.
	radarr := `"services.radarr.url":"` + w.URL + `/Radarr","services.radarr.apiKey":"key","services.radarr.quality":"HD","services.radarr.rootFolder":"/media"`
	if status, body := s.call("POST", "/api/connections/test", `{"name":"Radarr","changes":{`+radarr+`}}`); status != http.StatusOK || !strings.Contains(body, `"error":""`) {
		t.Errorf("got %d %s", status, body)
	}
	if status, body := s.call("POST", "/api/connections/test", `{"name":"Sonarr","changes":{}}`); status < 400 || !strings.Contains(body, "enter the address") {
		t.Errorf("got %d %s", status, body)
	}
	if status, body := s.change(`{` + radarr + `}`); status < 400 || !strings.Contains(body, "omdb") {
		t.Errorf("saved without everything: %d %s", status, body)
	}
	if status, body := s.change(`{` + radarr + `,"services.omdb.apiKey":"OMDBSECRET","importer.lists.popularMovies":null,"importer.lists.feed.type":"rss","importer.lists.feed.url":"` + w.URL + `/feed"}`); status != http.StatusOK {
		t.Fatalf("got %d %s", status, body)
	}
	if got := setup(); got != "" {
		t.Errorf("still in the setup: %s", got)
	}
	s.start(`{"dryRun":false}`)
	if len(w.added) != 1 {
		t.Errorf("added %d", len(w.added))
	}
}

func TestWebStatus(t *testing.T) {
	w := newWorld(t)
	s := w.site(t, w.configure(t, feedList+`    broken: { type: wrong, url: x }`))
	var status struct {
		web.Overview
		Import daemon.Status
	}
	s.get("/api/status", &status)
	if len(status.Lists) != 2 || status.Lists[0].Error == "" || status.Lists[1].Media != "movie" || status.Import.Next.IsZero() {
		t.Errorf("got %+v", status)
	}
	var connections []web.Connection
	s.get("/api/connections", &connections)
	if len(connections) != 2 || connections[0].Name != "Radarr" || connections[0].Error != "" || connections[1].Profiles[1] != "HD" {
		t.Errorf("got %+v", connections)
	}

}

func TestWebMinimums(t *testing.T) {
	w := newWorld(t)
	s := w.site(t, w.configure(t, `
  filter: { minImdb: 7, minMetacritic: 60 }
  seriesFilter: { minTrakt: 80 }
  lists:
    general: { type: rss, media: both, url: "URL/feed" }
    own: { type: rss, url: "URL/feed", filter: { minImdb: 0, minLetterboxd: 3.5 } }
`))
	var status web.Overview
	s.get("/api/status", &status)
	got := map[string]map[media.Type]media.Ratings{}
	for _, list := range status.Lists {
		got[list.Name] = list.Minimums
	}
	want := map[string]map[media.Type]media.Ratings{
		"general": {media.Movie: {Imdb: 7, Metacritic: 60}, media.Series: {Trakt: 80}},
		"own":     {media.Movie: {Metacritic: 60, Letterboxd: 3.5}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v", got)
	}
}

func TestWebImports(t *testing.T) {
	w := newWorld(t)
	w.feed = []string{"Movie A", "Movie B"}
	w.ratings[imdbID("Movie B")] = "2.0"
	s := w.site(t, w.configure(t, "\n  filter: { minImdb: 7 }"+feedList+`    broken: { type: wrong, url: x }`))
	s.start(`{"list":"feed","dryRun":true}`)
	if len(w.added) != 0 {
		t.Fatal("the dry run added something")
	}
	s.start(`{"dryRun":false}`)
	if len(w.added) != 1 {
		t.Errorf("added %d", len(w.added))
	}
	var status struct{ LastRun int64 }
	s.get("/api/status", &status)
	var runs []store.Run
	s.get("/api/runs", &runs)
	if len(runs) != 2 || runs[0].ID != status.LastRun || runs[0].DryRun || !runs[1].DryRun || len(runs[0].Lists) != 2 || runs[0].Lists[1].Counts["added"] != 1 || len(runs[0].Problems) != 1 {
		t.Errorf("got %+v", runs)
	}
	var items struct {
		Total int
		Items []store.Item
	}
	s.get("/api/items?list=feed&text=movie&limit=1", &items)
	if items.Total != 3 || len(items.Items) != 1 { // Movie B was rejected twice
		t.Errorf("got %+v", items)
	}
	s.get("/api/items?outcome=added&limit=10", &items)
	if items.Total != 1 || items.Items[0].Title != "Movie A" || items.Items[0].Ratings.Imdb != 8 {
		t.Errorf("got %+v", items)
	}
}

func TestWebClearsTheHistory(t *testing.T) {
	w := newWorld(t)
	w.feed = []string{"Movie A"}
	s := w.site(t, w.configure(t, feedList))
	s.start(`{"dryRun":true}`)
	if status, _ := s.call("DELETE", "/api/runs", "", "Origin", "https://evil.example"); status != http.StatusForbidden {
		t.Errorf("another website got %d", status)
	}
	var runs []store.Run
	if s.get("/api/runs", &runs); len(runs) != 1 {
		t.Fatalf("got %+v", runs)
	}
	if status, body := s.call("DELETE", "/api/runs", ""); status != http.StatusOK {
		t.Errorf("got %d %s", status, body)
	}
	if s.get("/api/runs", &runs); len(runs) != 0 {
		t.Errorf("got %+v", runs)
	}
}

func TestWebItemsOfOneType(t *testing.T) {
	w := newWorld(t)
	w.feed = []string{"Movie A", "Movie B"}
	s := w.site(t, w.configure(t, feedList))
	s.start(`{"dryRun":true}`)
	for kind, want := range map[string]int{"": 2, "movie": 2, "series": 0} {
		var items struct{ Total int }
		if s.get("/api/items?list=feed&text=movie&limit=1&type="+kind, &items); items.Total != want {
			t.Errorf("%q: got %d, want %d", kind, items.Total, want)
		}
	}
}

func TestWebDescribesTitles(t *testing.T) {
	w := newWorld(t)
	w.feed = []string{"Movie A", "Movie B", "Movie C"}
	w.library = `[{"title":"Movie B","tmdbId":66,"imdbId":"tt66","overview":"From the library.","genres":["Drama"],"runtime":90,
		"ratings":{"imdb":{"value":7.5},"rottenTomatoes":{"value":92},"metacritic":{"value":72},"trakt":{"value":7.9527}},
		"images":[{"coverType":"poster","url":"/MediaCover/1/poster.jpg","remoteUrl":"https://image.tmdb.org/b.jpg"}]}]`
	path := w.configure(t, feedList+`    csv: { type: imdb, url: list.csv, filter: { minImdb: 9 } }`)
	if err := os.WriteFile(filepath.Join(filepath.Dir(path), "list.csv"), []byte("Const,Title,Title Type,Year\ntt90,Known by ID,Movie,2020\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	s := w.site(t, path)
	s.start(`{"dryRun":false}`)
	var found struct{ Items []store.Item }
	s.get("/api/items?limit=10", &found)
	got := map[string]string{}
	for _, i := range found.Items {
		got[i.Title] = fmt.Sprint(i.Outcome, "|", i.Overview, "|", i.Poster, "|", i.Genres, i.Runtime)
	}
	for _, i := range found.Items {
		if want := (media.Ratings{Imdb: 7.5, RottenTomatoes: 92, Metacritic: 72, Trakt: 80}); i.Title == "Movie B" && i.Ratings != want {
			t.Errorf("got the ratings %+v", i.Ratings)
		}
	}
	want := map[string]string{
		"Movie A":     "added|The story of Movie A.|https://image.tmdb.org/t/p/original/tt65.jpg|[Drama Crime] 100",
		"Movie B":     "existing|From the library.|https://image.tmdb.org/b.jpg|[Drama] 90",
		"Movie C":     "added|The story of Movie C.|https://image.tmdb.org/t/p/original/tt67.jpg|[Drama Crime] 100",
		"Known by ID": "rejected|The plot of OMDb.|https://m.media-amazon.com/x.jpg|[Drama Crime] 100", // Radarr was not asked
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("got %v", got)
	}
}

func TestWebShowsTheUserOfTheProxy(t *testing.T) {
	w := newWorld(t)
	s := w.site(t, w.configure(t, feedList))
	_, body := s.call("GET", "/api/status", "", "Remote-User", "ana", "Remote-Email", "ana@example.com")
	if !strings.Contains(body, `"user":{"name":"ana","email":"ana@example.com"}`) {
		t.Errorf("got %s", body)
	}
}

func TestWebRefusesRequests(t *testing.T) {
	w := newWorld(t)
	s := w.site(t, w.configure(t, feedList))
	const dry = `{"dryRun":true}`
	for _, test := range []struct {
		method, path, body string
		headers            []string
		want               int
	}{
		{"POST", "/api/import", dry, []string{"Origin", "https://evil.example"}, http.StatusForbidden},
		{"POST", "/api/import", dry, []string{"Sec-Fetch-Site", "cross-site"}, http.StatusForbidden},
		{"POST", "/api/stop", "", []string{"Sec-Fetch-Site", "same-site"}, http.StatusForbidden},
		{"GET", "/api/status", "", []string{"Host", "evil.example"}, http.StatusForbidden},
		{"GET", "/api/status", "", []string{"Host", "nas:8484"}, http.StatusOK},
		{"GET", "/api/status", "", []string{"Host", "[::1]:8484"}, http.StatusOK},
		{"POST", "/api/import", `{}`, nil, http.StatusBadRequest}, // never guess that it is not a dry run
		{"POST", "/api/import", `{"dryrunn":true}`, nil, http.StatusBadRequest},
		{"POST", "/api/import", `{"dryRun":true,"list":"x"}`, nil, http.StatusNotFound},
		{"GET", "/api/import", "", nil, http.StatusNotFound},
		{"GET", "/api/wrong", "", nil, http.StatusNotFound},
	} {
		if status, body := s.call(test.method, test.path, test.body, test.headers...); status != test.want {
			t.Errorf("%+v: got %d %s", test, status, body)
		}
	}
	s.wait()
	var runs []store.Run
	if s.get("/api/runs", &runs); len(runs) != 0 {
		t.Errorf("something was imported: %+v", runs)
	}
}

func TestWebHidesSecrets(t *testing.T) {
	w := newWorld(t)
	w.feed = []string{"Movie A"}
	w.broken["GET omdb"] = http.StatusBadGateway
	w.broken["GET private/PASSKEY"] = http.StatusBadGateway
	t.Setenv("SEEKERR_SERVICES_MDBLIST_APIKEY", "MDBSECRET")
	t.Setenv("SEEKERR_SERVICES_TRAKT_APIKEY", "TRAKTSECRET")
	t.Setenv("SEEKERR_SERVICES_TMDB_APIKEY", "TMDBSECRET")
	t.Setenv("SEEKERR_NOTIFICATIONS_DISCORD_WEBHOOK", "https://discord.com/api/webhooks/1/HOOKSECRET")
	path := w.configure(t, feedList+`    private: { type: rss, url: "URL/private/PASSKEY?passkey=PASSKEY" }`)
	s := w.site(t, path)
	s.start(`{"dryRun":true}`)
	all := ""
	for _, path := range []string{"/api/status", "/api/connections", "/api/runs", "/api/items?limit=200", "/api/settings"} {
		_, body := s.call("GET", path, "")
		all += body
	}
	_, body := s.call("POST", "/api/connections/test", `{"name":"Radarr","changes":{"services.radarr.apiKey":"TYPEDSECRET"}}`)
	all += body
	if !strings.Contains(all, "502") {
		t.Errorf("no errors to check: %s", all)
	}
	for _, secret := range []string{"TYPEDSECRET", "OMDBSECRET", "MDBSECRET", "TRAKTSECRET", "TMDBSECRET", "HOOKSECRET", "PASSKEY", w.URL + "/slack"} {
		if strings.Contains(all, secret) {
			t.Errorf("%s is in %s", secret, all)
		}
	}
}

// TestDemo serves the page with fake services, to work on it without touching a real library:
//
//	SEEKERR_DEMO=127.0.0.1:8484 go test -tags web -run TestDemo -timeout 0 ./internal/cli
func TestDemo(t *testing.T) {
	address := os.Getenv("SEEKERR_DEMO")
	if address == "" {
		t.Skip("SEEKERR_DEMO is not set")
	}
	w := newWorld(t)
	w.slow = 40 * time.Millisecond
	for letter := range 26 {
		title := "Movie " + string(rune('A'+letter))
		w.feed = append(w.feed, title, "Another "+title+string(rune('a'+letter)))
		w.ratings[imdbID(title)] = fmt.Sprintf("%.1f", 5+float64(letter)/8)
	}
	w.library = `[{"title":"x","tmdbId":70,"imdbId":"tt70"}]`
	w.broken["GET gone"] = http.StatusBadGateway
	s := w.site(t, w.configure(t, `
  filter: { minImdb: 7 }
  lists:
    feed: { type: rss, url: "URL/feed" }
    popular: { type: rss, media: both, url: "URL/feed", filter: { minImdb: 6 } }
    gone: { type: rss, url: "URL/gone" }
    typo: { type: wrong, url: x }
    "my séries": { type: rss, url: "URL/gone" }
`))
	listener, err := net.Listen("tcp", address)
	if err != nil {
		t.Fatal(err)
	}
	t.Log("http://" + listener.Addr().String())
	t.Error(http.Serve(listener, s.Config.Handler)) //nolint:gosec // only for development
}

// change saves settings and returns the answer.
func (s *site) change(changes string) (int, string) {
	s.t.Helper()
	var settings web.Settings
	s.get("/api/settings", &settings)
	return s.call("PATCH", "/api/settings", fmt.Sprintf(`{"revision":%q,"changes":%s}`, settings.Revision, changes))
}

func TestWebSettings(t *testing.T) {
	w := newWorld(t)
	w.feed = []string{"Movie A"}
	path := w.configure(t, "\n  filter: { minImdb: 9 } # high\n"+feedList)
	s := w.site(t, path)
	s.start(`{"dryRun":false}`)
	if len(w.added) != 0 {
		t.Fatal("the filter does not work")
	}
	before, _ := os.ReadFile(path)
	if status, body := s.change(`{"importer.filter.minImdb":7.5,"importer.lists.newOne.type":"rss","importer.lists.newOne.url":"` + w.URL + `/feed?passkey=PASSKEY"}`); status != http.StatusOK || strings.Contains(body, "PASSKEY") {
		t.Fatalf("got %d %s", status, body)
	}
	after, _ := os.ReadFile(path)
	backup, _ := os.ReadFile(path + ".bak")
	if !strings.Contains(string(after), "{minImdb: 7.5} # high") || !strings.Contains(string(after), "passkey=PASSKEY") || !bytes.Equal(before, backup) {
		t.Errorf("wrong file:\n%s", after)
	}
	// It works without a restart.
	var status web.Overview
	if s.get("/api/status", &status); len(status.Lists) != 2 || status.Lists[1].Name != "newOne" {
		t.Errorf("got %+v", status.Lists)
	}
	s.start(`{"dryRun":false,"list":"newOne"}`)
	if len(w.added) != 1 {
		t.Errorf("added %d", len(w.added))
	}
}

func TestWebDisablesLists(t *testing.T) {
	w := newWorld(t)
	w.feed = []string{"Movie A"}
	path := w.configure(t, `
  lists:
    feed: { type: rss, url: "URL/feed" }
    typo: { type: wrong, url: x }
`)
	s := w.site(t, path)
	set := func(changes string) {
		t.Helper()
		if status, body := s.change(changes); status != http.StatusOK {
			t.Fatalf("%s: got %d %s", changes, status, body)
		}
	}
	refused := func(request, want string) {
		t.Helper()
		if status, body := s.call("POST", "/api/import", request); status != http.StatusConflict || !strings.Contains(body, want) {
			t.Errorf("%s: got %d %s", request, status, body)
		}
	}
	var status web.Overview
	if s.get("/api/status", &status); !status.Lists[0].Enabled || status.Lists[1].Error == "" {
		t.Errorf("got %+v", status.Lists)
	}
	set(`{"importer.lists.typo.enabled":false}`) // its mistake does not matter
	if s.get("/api/status", &status); status.Lists[1].Enabled || status.Lists[1].Error != "" {
		t.Errorf("got %+v", status.Lists)
	}
	s.start(`{"dryRun":true}`)
	var runs []store.Run
	if s.get("/api/runs", &runs); len(runs) != 1 || len(runs[0].Lists) != 1 || len(runs[0].Problems) != 0 {
		t.Errorf("got %+v", runs)
	}
	if status, body := s.change(`{"importer.lists.typo.enabled":null}`); status != http.StatusUnprocessableEntity {
		t.Errorf("a list with a mistake was enabled: %d %s", status, body)
	}

	set(`{"importer.lists.feed.enabled":false}`)
	refused(`{"dryRun":false}`, "all lists are disabled")
	refused(`{"dryRun":true,"list":"feed"}`, "the list feed is disabled")
	set(`{"importer.lists.feed.enabled":null}`)
	if file, _ := os.ReadFile(path); strings.Count(string(file), "enabled: false") != 1 {
		t.Errorf("wrong file:\n%s", file)
	}
	s.start(`{"dryRun":false}`)
	if len(w.added) != 1 {
		t.Errorf("added %d", len(w.added))
	}
}

func TestWebUpgradesTheFile(t *testing.T) {
	w := newWorld(t)
	path := w.configure(t, feedList)
	file, _ := os.ReadFile(path)
	before := strings.Replace(string(file), "services:", "services:\n  resty: { timeout: 45s }\n  guessIt: { type: command }", 1)
	if err := os.WriteFile(path, []byte(before), 0o600); err != nil {
		t.Fatal(err)
	}
	s := w.site(t, path)
	var status web.Overview
	if s.get("/api/status", &status); !status.Upgradable || len(status.Warnings) != 2 {
		t.Fatalf("got %+v", status)
	}
	for range 2 { // the second time must not replace the backup
		if code, body := s.call("POST", "/api/settings/upgrade", ""); code != http.StatusOK {
			t.Fatalf("got %d %s", code, body)
		}
	}
	after, _ := os.ReadFile(path)
	backup, _ := os.ReadFile(path + ".bak")
	if !strings.Contains(string(after), "http: {retry: 0, timeout: 45s}") || strings.Contains(string(after), "guessIt") || string(backup) != before {
		t.Errorf("wrong file:\n%s", after)
	}
	if s.get("/api/status", &status); status.Upgradable || len(status.Warnings) != 0 {
		t.Errorf("got %+v", status)
	}
}

func TestWebRefusesWrongSettings(t *testing.T) {
	w := newWorld(t)
	path := w.configure(t, feedList+`    broken: { type: wrong, url: x }`)
	s := w.site(t, path)
	before, _ := os.ReadFile(path)
	for changes, want := range map[string]string{
		`{"cron":"x"}`:          "cron",
		`{"cron":"0 0 31 2 *"}`: "never happens",
		`{"services.radarr.url":"http://evil.example"}`:                         "apiKey again",
		`{"services.radarr.apiKey":null}`:                                       "needs both",
		`{"web.hosts":["evil.example"]}`:                                        "cannot be changed",
		`{"logger.file":"/etc/x"}`:                                              "cannot be changed",
		`{"importer.filter.exclude":["Yeer > 1"]}`:                              "Yeer",
		`{"importer.lists.feed.type":"nothing"}`:                                "must be one of",
		`{"importer.lists.a.type":"imdb","importer.lists.a.url":"../../x.csv"}`: "next to the configuration",
		`{"importer.lists.feed":null,"importer.lists.broken":null}`:             "at least one list",
		`{"notifications.slack.events":["WRONG"]}`:                              "WRONG",
	} {
		if status, body := s.change(changes); status != http.StatusUnprocessableEntity || !strings.Contains(body, want) {
			t.Errorf("%s: got %d %s", changes, status, body)
		}
	}
	if status, body := s.call("PATCH", "/api/settings", `{"revision":"old","changes":{"cron":"1 1 * * *"}}`); status != http.StatusConflict {
		t.Errorf("got %d %s", status, body)
	}
	if after, _ := os.ReadFile(path); !bytes.Equal(before, after) {
		t.Errorf("the file changed:\n%s", after)
	}
	// A list that did not work before does not stop other changes.
	if status, body := s.change(`{"importer.nearMisses":true}`); status != http.StatusOK {
		t.Errorf("got %d %s", status, body)
	}
}

func TestWebTestsConnections(t *testing.T) {
	w := newWorld(t)
	path := w.configure(t, feedList)
	s := w.site(t, path)
	stolen := 0
	other := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { stolen++ }))
	defer other.Close()
	before, _ := os.ReadFile(path)
	for _, test := range []struct {
		name, changes string
		status        int
		want          string
	}{
		{"Radarr", `{}`, http.StatusOK, `"error":"","version":"`},
		{"Sonarr", `null`, http.StatusOK, `"error":""`},
		{"Radarr", `{"services.radarr.apiKey":"wrong"}`, http.StatusOK, "rejected the API key"},
		{"Radarr", `{"services.radarr.quality":"wrong"}`, http.StatusOK, `"profiles":["`}, // the choices still help
		// The saved key must not go to another server.
		{"Radarr", `{"services.radarr.url":"` + other.URL + `"}`, http.StatusUnprocessableEntity, "apiKey again"},
		{"Radarr", `{"services.radarr.url":"` + other.URL + `","services.radarr.apiKey":null}`, http.StatusUnprocessableEntity, "apiKey again"},
		{"Radarr", `{"services.sonarr.url":"` + other.URL + `"}`, http.StatusUnprocessableEntity, "does not belong"},
		{"Slack", `{}`, http.StatusUnprocessableEntity, "no test"},
		{"OMDb", `{}`, http.StatusOK, `"error":""`},
		{"OMDb", `{"services.omdb.apiKey":"wrong"}`, http.StatusOK, "OMDb rejected the API key"},
		{"OMDb", `{"services.omdb.apiKey":null}`, http.StatusUnprocessableEntity, "enter the key first"},
		{"MDBList", `{}`, http.StatusUnprocessableEntity, "enter the key first"},
		{"MDBList", `{"services.mdblist.apiKey":"key"}`, http.StatusOK, `"error":""`},
		{"MDBList", `{"services.mdblist.apiKey":"wrong"}`, http.StatusOK, "MDBList rejected the API key"},
		{"MDBList", `{"services.omdb.apiKey":"key"}`, http.StatusUnprocessableEntity, "does not belong"},
		{"TMDB", `{"services.tmdb.apiKey":"key"}`, http.StatusOK, `"error":""`},
		{"TMDB", `{"services.tmdb.apiKey":"wrong"}`, http.StatusOK, "TMDB rejected the API key"},
		{"Trakt", `{"services.trakt.apiKey":"key"}`, http.StatusOK, `"error":""`},
		{"Trakt", `{"services.trakt.apiKey":"wrong"}`, http.StatusOK, "Trakt rejected the API key"},
		{"AniList", `{}`, http.StatusOK, `"error":""`},
		// An answer without data is not good.
		{"MDBList", `{"services.mdblist.apiKey":"strange"}`, http.StatusOK, "missing"},
		{"OMDb", `{"services.omdb.apiKey":"strange"}`, http.StatusOK, "missing"},
		{"TMDB", `{"services.tmdb.apiKey":"strange"}`, http.StatusOK, "is empty"},
		{"Trakt", `{"services.trakt.apiKey":"strange"}`, http.StatusOK, "is empty"},
	} {
		status, body := s.call("POST", "/api/connections/test", fmt.Sprintf(`{"name":%q,"changes":%s}`, test.name, test.changes))
		if status != test.status || !strings.Contains(body, test.want) {
			t.Errorf("%s %s: got %d %s", test.name, test.changes, status, body)
		}
	}
	if stolen != 0 {
		t.Error("the other server got a call")
	}
	if after, _ := os.ReadFile(path); !bytes.Equal(before, after) {
		t.Error("a test changed the file")
	}
	if status, _ := s.call("POST", "/api/connections/test", `{"name":"Radarr"}`, "Origin", "https://evil.example"); status != http.StatusForbidden {
		t.Errorf("another website got %d", status)
	}
}

func TestWebHidesKeysOfTests(t *testing.T) {
	w := newWorld(t)
	s := w.site(t, w.configure(t, feedList))
	for _, name := range []string{"MDBList", "OMDb", "TMDB", "Trakt"} {
		_, body := s.call("POST", "/api/connections/test", fmt.Sprintf(`{"name":%q,"changes":{"services.%s.apiKey":"TYPEDSECRET"}}`, name, strings.ToLower(name)))
		if !strings.Contains(body, "502") || strings.Contains(body, "TYPEDSECRET") {
			t.Errorf("%s: got %s", name, body)
		}
	}
}

func TestWebChecksRules(t *testing.T) {
	w := newWorld(t)
	s := w.site(t, w.configure(t, feedList))
	status, body := s.call("POST", "/api/rules/check", `{"rules":["Year < 1950","Yeer < 1950"]}`)
	if status != http.StatusOK || strings.TrimSpace(body) != `["","unknown name Yeer"]` {
		t.Errorf("got %d %s", status, body)
	}
}

func TestStopKeepsWhatWasDone(t *testing.T) {
	w := newWorld(t)
	w.feed = []string{"Movie A", "Movie B", "Movie C"}
	cfg, err := config.Load(w.configure(t, feedList))
	if err != nil {
		t.Fatal(err)
	}
	app, err := newApp(cfg, zerolog.Nop())
	if err != nil {
		t.Fatal(err)
	}
	w.connect(app)
	ctx, stop := context.WithCancel(t.Context())
	app.Progress = func(_ string, done, _ int) {
		if done == 1 {
			stop()
		}
	}
	results, err := app.Run(ctx, importer.Options{})
	expect(t, results, "feed:added")
	if err == nil || err.Error() != "stopped before the end" {
		t.Errorf("got %v", err)
	}
}

func TestWebSchedule(t *testing.T) {
	w := newWorld(t)
	s := w.site(t, w.configure(t, feedList))
	var next []time.Time
	s.get("/api/schedule?cron=30+6+*+*+1,3", &next)
	if len(next) != 3 {
		t.Fatalf("got %v", next)
	}
	for i, at := range next {
		if at.Hour() != 6 || at.Minute() != 30 || (at.Weekday() != time.Monday && at.Weekday() != time.Wednesday) || (i > 0 && !at.After(next[i-1])) {
			t.Errorf("got %s", at)
		}
	}
	for cron, want := range map[string]string{"": "invalid schedule", "x": "invalid schedule", "0+0+31+2+*": "never happens"} {
		if status, body := s.call("GET", "/api/schedule?cron="+cron, ""); status != http.StatusUnprocessableEntity || !strings.Contains(body, want) {
			t.Errorf("%q: got %d %s", cron, status, body)
		}
	}
}

// nearMisses is a page after a dry run, with movies that are nearly good enough but for Movie C.
func (w *world) nearMisses(t *testing.T) (s *site, items func() map[string]store.Item) {
	w.feed = []string{"Movie A", "Movie B", "Movie C", "Movie D"}
	w.ratings["tt65"], w.ratings["tt66"], w.ratings["tt67"], w.ratings["tt68"] = "6.8", "6.7", "3.0", "6.6"
	s = w.site(t, w.configure(t, `
  filter: { minImdb: 7 }
  lists:
    feed: { type: rss, url: "URL/feed", quality: any, rootFolder: /anime }
`))
	s.start(`{"dryRun":true}`)
	return s, func() map[string]store.Item {
		var found struct{ Items []store.Item }
		s.get("/api/items?run=1&limit=10", &found)
		items := map[string]store.Item{}
		for _, i := range found.Items {
			items[i.Title] = i
		}
		return items
	}
}

func (s *site) add(id int64, status int, want string) {
	s.t.Helper()
	if got, body := s.call("POST", "/api/items/add", fmt.Sprintf(`{"id":%d}`, id)); got != status || !strings.Contains(body, want) {
		s.t.Errorf("got %d %s, want %s", got, body, want)
	}
}

func TestWebAddsNearMisses(t *testing.T) {
	w := newWorld(t)
	s, items := w.nearMisses(t)
	s.add(items()["Movie A"].ID, http.StatusOK, `"outcome":"added"`)
	if len(w.added) != 1 || w.added[0]["tmdbId"] != 65.0 || w.added[0]["qualityProfileId"] != 3.0 || w.added[0]["rootFolderPath"] != "/anime" {
		t.Errorf("added %v", w.added)
	}
	if len(w.messages) != 1 || !strings.Contains(w.messages[0], "Movie A") {
		t.Errorf("got the messages %v", w.messages)
	}
	if now := items(); !now["Movie A"].InLibrary || now["Movie B"].InLibrary {
		t.Error("the history does not know what was added")
	}
	var runs []store.Run
	if s.get("/api/runs", &runs); len(runs) != 2 || !runs[0].Single || runs[1].Single {
		t.Errorf("got %+v", runs)
	}
}

func TestWebDoesNotAdd(t *testing.T) {
	w := newWorld(t)
	s, items := w.nearMisses(t)
	b, d := items()["Movie B"].ID, items()["Movie D"].ID
	s.add(items()["Movie C"].ID, http.StatusUnprocessableEntity, "only near misses") // it was rejected
	s.add(999, http.StatusNotFound, "no longer in the history")
	w.library = `[{"title":"Movie B","tmdbId":66,"imdbId":"tt66"}]`
	s.add(b, http.StatusOK, `"outcome":"existing"`)
	w.excluded = `[{"movieTitle":"Movie D","tmdbId":68}]`
	s.add(d, http.StatusOK, `"outcome":"excluded"`)
	w.excluded = "[]"
	w.broken["POST Radarr/api/v3/movie"] = http.StatusBadRequest
	s.add(d, http.StatusOK, `"outcome":"failed"`)
	w.broken["GET Radarr/api/v3/movie"] = http.StatusBadGateway // never add without knowing the library
	s.add(d, http.StatusConflict, "502")
	if len(w.added)+len(w.messages) != 0 {
		t.Errorf("added %v and sent %v", w.added, w.messages)
	}
	if status, _ := s.call("POST", "/api/items/add", `{"id":1}`, "Origin", "https://evil.example"); status != http.StatusForbidden {
		t.Errorf("another website got %d", status)
	}
}
