package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rs/zerolog"

	"github.com/lightglitch/seekerr/v2/internal/anilist"
	"github.com/lightglitch/seekerr/v2/internal/config"
	"github.com/lightglitch/seekerr/v2/internal/httpx"
	"github.com/lightglitch/seekerr/v2/internal/importer"
	"github.com/lightglitch/seekerr/v2/internal/mdblist"
	"github.com/lightglitch/seekerr/v2/internal/notify"
	"github.com/lightglitch/seekerr/v2/internal/omdb"
	"github.com/lightglitch/seekerr/v2/internal/store"
)

// world fakes Radarr, Sonarr, OMDb, Slack and an RSS feed in one server.
type world struct {
	*httptest.Server
	feed      []string
	library   string            // answer of GET movie
	excluded  string            // answer of GET exclusions
	broken    map[string]int    // path to error status
	added     []map[string]any  // bodies of POST movie and series
	messages  []string          // bodies sent to Slack
	ratings   map[string]string // IMDb ID to IMDb rating
	omdbCalls int
	slow      time.Duration // of OMDb

	omdbRuntime, runtime string // minutes, in OMDb and Radarr
}

func newWorld(t *testing.T) *world {
	w := &world{library: "[]", excluded: "[]", broken: map[string]int{}, ratings: map[string]string{}, omdbRuntime: "100 min", runtime: "0"}
	w.Server = httptest.NewServer(w)
	t.Cleanup(w.Close)
	return w
}

// imdbID makes a stable ID: "Movie A" is tt65.
func imdbID(title string) string { return fmt.Sprintf("tt%d", title[len(title)-1]) }

func (w *world) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/")
	if status := w.broken[r.Method+" "+path]; status != 0 {
		rw.Header().Set("Content-Type", "text/html")
		rw.WriteHeader(status)
		_, _ = io.WriteString(rw, "<html>error</html>")
		return
	}
	q := r.URL.Query()
	reply := func(format string, args ...any) { _, _ = fmt.Fprintf(rw, format, args...) }
	if strings.Contains(path, "/api/v3/") && r.Header.Get("X-Api-Key") != "key" {
		rw.WriteHeader(http.StatusUnauthorized)
		return
	}
	switch path {
	case "feed":
		reply(`<rss version="2.0"><channel><title>x</title>`)
		for _, title := range w.feed {
			reply("<item><title>%s</title></item>", title)
		}
		reply(`</channel></rss>`)
	case "omdb":
		w.omdbCalls++
		time.Sleep(w.slow)
		id := q.Get("i")
		rating, ok := w.ratings[id]
		if !ok {
			rating = "8.0"
		}
		reply(`{"Response":"True","imdbID":%q,"Year":"2020","Runtime":%q,"Genre":"Drama, Crime","Language":"English, French","Plot":"The plot of OMDb.","Poster":"https://m.media-amazon.com/x.jpg","imdbVotes":"12,345",
			"Ratings":[{"Source":"Internet Movie Database","Value":"%s/10"},{"Source":"Metacritic","Value":"80/100"},{"Source":"Rotten Tomatoes","Value":"90%%"}]}`, id, w.omdbRuntime, rating)
	case "mdblist/imdb/movie/tt65", "mdblist/imdb/show/" + imdbID("Some Show"):
		reply(`{"ratings":[{"source":"imdb","value":1,"score":10},{"source":"trakt","value":79,"score":79},{"source":"letterboxd","value":4.1,"score":82}]}`)
	case "ids":
		reply(`[{"type":"TV","anilist_id":1,"tvdb_id":77}]`)
	case "anilist":
		reply(`{"data":{"Page":{"media":[{"id":1,"averageScore":74}]}}}`)
	case "slack":
		body, _ := io.ReadAll(r.Body)
		w.messages = append(w.messages, string(body))
		reply("ok")
	default:
		w.serveLibrary(rw, r, path)
	}
}

// serveLibrary answers as Radarr or Sonarr.
func (w *world) serveLibrary(rw http.ResponseWriter, r *http.Request, path string) {
	q := r.URL.Query()
	reply := func(format string, args ...any) { _, _ = fmt.Fprintf(rw, format, args...) }
	app, endpoint, _ := strings.Cut(path, "/api/v3/")
	switch {
	case endpoint == "system/status":
		reply(`{"appName":%q,"version":"5.1"}`, app)
	case endpoint == "qualityprofile":
		reply(`[{"id":3,"name":"Any"},{"id":4,"name":"HD"}]`)
	case endpoint == "rootfolder":
		reply(`[{"path":"/media"},{"path":"/anime/"}]`)
	case r.Method == http.MethodPost:
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		w.added = append(w.added, body)
		rw.WriteHeader(http.StatusCreated)
		reply(`{"id":1}`)
	case endpoint == "movie":
		reply("%s", w.library)
	case endpoint == "exclusions":
		reply("%s", w.excluded)
	case endpoint == "series", endpoint == "importlistexclusion":
		reply("[]")
	case endpoint == "movie/lookup":
		title := strings.TrimSuffix(q.Get("term"), " 2020")
		id := imdbID(title)
		reply(`[{"title":"The Making of %[1]s","year":2020,"tmdbId":1,"imdbId":"tt1"},
			{"title":%[1]q,"year":2020,"tmdbId":%[2]s,"imdbId":%[3]q,"runtime":%[4]s,"overview":"The story of %[1]s.",
				"images":[{"coverType":"fanart","remoteUrl":"https://image.tmdb.org/t/p/original/fanart.jpg"},{"coverType":"poster","remoteUrl":"https://image.tmdb.org/t/p/original/%[3]s.jpg"}]}]`, title, strings.TrimPrefix(id, "tt"), id, w.runtime)
	case endpoint == "movie/lookup/imdb":
		reply(`{"title":"Found","year":2020,"tmdbId":%s,"imdbId":%q,"images":[]}`, strings.TrimPrefix(q.Get("imdbId"), "tt"), q.Get("imdbId"))
	case endpoint == "series/lookup":
		title := q.Get("term")
		reply(`[{"title":"Wrong","year":1990,"tvdbId":1,"imdbId":"tt1"},
			{"title":%q,"year":2020,"tvdbId":77,"imdbId":%q,"status":"ended","network":"HBO","seasons":[{"seasonNumber":0},{"seasonNumber":1}]}]`, title, imdbID(title))
	default:
		http.NotFound(rw, r)
	}
}

// configure writes a configuration for the fake services, with extra importer settings.
func (w *world) configure(t *testing.T, importerSettings string) string {
	t.Helper()
	text := strings.ReplaceAll(`
services:
  http: { retry: 0 }
  radarr: { url: "URL/Radarr", apiKey: key, quality: hd, rootFolder: /media }
  sonarr: { url: "URL/Sonarr/", apiKey: key, quality: hd, rootFolder: /media/ }
  omdb: { apiKey: OMDBSECRET }
notifications:
  slack: { webhook: "URL/slack", events: [ADDED_MOVIE, ADDED_SERIES, REVISION_MOVIE] }
importer:
`+importerSettings, "URL", w.URL)
	path := filepath.Join(t.TempDir(), "seekerr.yaml")
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func (w *world) app(t *testing.T, importerSettings string) *importer.Importer {
	t.Helper()
	cfg, err := config.Load(w.configure(t, importerSettings))
	if err != nil {
		t.Fatal(err)
	}
	app, err := newApp(cfg, zerolog.Nop())
	if err != nil {
		t.Fatal(err)
	}
	app.Ratings[0].(*omdb.Client).URL = w.URL + "/omdb"
	return app
}

const feedList = `
  lists:
    feed: { type: rss, url: "URL/feed" }
`

func outcomes(results []importer.Result) string {
	var all []string
	for _, r := range results {
		all = append(all, r.List+":"+string(r.Outcome))
	}
	return strings.Join(all, " ")
}

func expect(t *testing.T, results []importer.Result, want string) {
	t.Helper()
	if got := outcomes(results); got != want {
		t.Errorf("got %q, want %q (%+v)", got, want, results)
	}
}

func TestEveryFeedItemIsProcessed(t *testing.T) {
	w := newWorld(t)
	w.feed = []string{"Movie A", "Movie.B.2020.1080p.BluRay.x264-GRP", "Movie C", "Movie C"}
	w.library = `[{"title":"Without IMDb ID","tmdbId":9}]`
	results, err := w.app(t, feedList).Run(t.Context(), importer.Options{})
	if err != nil {
		t.Fatal(err)
	}
	expect(t, results, "feed:added feed:added feed:added")
	first := w.added[0]
	if first["qualityProfileId"] != 4.0 || first["rootFolderPath"] != "/media" || first["monitored"] != true || first["tmdbId"] != 65.0 {
		t.Errorf("wrong movie sent to Radarr: %v", first)
	}
	if len(w.messages) != 3 {
		t.Errorf("sent %d messages, want 3", len(w.messages))
	}
}

func TestKnownMoviesAreNotAdded(t *testing.T) {
	w := newWorld(t)
	w.feed = []string{"Movie A", "Movie B", "Movie C"}
	w.library = `[{"title":"x","tmdbId":65,"imdbId":"tt65"}]`
	w.excluded = `[{"movieTitle":"y","tmdbId":66}]`
	results, _ := w.app(t, feedList).Run(t.Context(), importer.Options{})
	expect(t, results, "feed:existing feed:excluded feed:added")
}

func TestInvalidRuleStopsOnlyItsList(t *testing.T) {
	w := newWorld(t)
	w.feed = []string{"Movie A"}
	results, err := w.app(t, `
  lists:
    bad: { type: rss, url: "URL/feed", filter: { exclude: ["Yeer > 1"] } }
    good: { type: rss, url: "URL/feed", filter: { exclude: ["Year > 1"] } }
`).Run(t.Context(), importer.Options{})
	expect(t, results, "good:rejected")
	if err == nil || !strings.Contains(err.Error(), "Yeer") {
		t.Errorf("the typo was not reported: %v", err)
	}
}

func TestListFiltersAreIndependent(t *testing.T) {
	w := newWorld(t)
	w.feed = []string{"Movie A", "Movie B"}
	for range 20 { // map order is random
		results, _ := w.app(t, `
  filter: { minImdb: 9 }
  lists:
    a: { type: rss, url: "URL/feed", filter: { limit: 1, minImdb: 1 } }
    b: { type: rss, url: "URL/feed" }
`).Run(t.Context(), importer.Options{DryRun: true})
		expect(t, results, "a:would add b:existing b:rejected")
	}
}

func TestFailuresAreNotReportedAsAdded(t *testing.T) {
	for path, want := range map[string]string{
		"POST Radarr/api/v3/movie":       "feed:failed",
		"GET Radarr/api/v3/movie/lookup": "feed:failed",
		"GET omdb":                       "feed:failed",
		"GET Radarr/api/v3/movie":        "", // never import without knowing the library
		"GET feed":                       "",
	} {
		w := newWorld(t)
		w.feed = []string{"Movie A"}
		w.broken[path] = http.StatusBadGateway
		results, err := w.app(t, feedList).Run(t.Context(), importer.Options{})
		expect(t, results, want)
		if len(w.added)+len(w.messages) != 0 {
			t.Errorf("%s: something was added or sent", path)
		}
		if want == "" && err == nil {
			t.Errorf("%s: no error", path)
		}
	}
}

func TestErrorsHideKeys(t *testing.T) {
	w := newWorld(t)
	w.feed = []string{"Movie A"}
	app := w.app(t, feedList)
	app.Ratings[0].(*omdb.Client).URL = "http://127.0.0.1:1/"
	results, _ := app.Run(t.Context(), importer.Options{})
	if len(results) != 1 || results[0].Outcome != importer.Failed || strings.Contains(results[0].Reason, "OMDBSECRET") {
		t.Errorf("unexpected result: %+v", results)
	}
}

func TestDryRunChangesNothing(t *testing.T) {
	w := newWorld(t)
	w.feed = []string{"Movie A", "Movie A 2020 720p", "Some.Show.S01E01.720p"}
	results, err := w.app(t, feedList).Run(t.Context(), importer.Options{DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	expect(t, results, "feed:would add feed:existing")
	if len(w.added)+len(w.messages) != 0 {
		t.Error("the dry run changed something")
	}
}

func TestSeries(t *testing.T) {
	w := newWorld(t)
	w.feed = []string{"Some.Show.S01E01.720p.WEB", "Some.Show.S01E02.720p.WEB", "Movie A"}
	settings := `
  lists:
    feed: { type: rss, media: both, url: "URL/feed", filter: { exclude: ['Type == "series" && (Network != "HBO" || Seasons != 1 || Status != "ended")'] } }
`
	results, err := w.app(t, settings).Run(t.Context(), importer.Options{})
	if err != nil {
		t.Fatal(err)
	}
	expect(t, results, "feed:added feed:added")
	show := w.added[0]
	options, _ := show["addOptions"].(map[string]any)
	if show["tvdbId"] != 77.0 || show["seriesType"] != "standard" || options["monitor"] != "firstSeason" || options["searchForMissingEpisodes"] != false {
		t.Errorf("wrong series sent to Sonarr: %v", show)
	}
	if !strings.Contains(strings.Join(w.messages, ""), "Added series from feed") {
		t.Errorf("no message about the series: %v", w.messages)
	}
}

// TestRulesSeeTheDataOfEveryService runs each rule on what the services answer, not on made up items.
func TestRulesSeeTheDataOfEveryService(t *testing.T) {
	t.Setenv("SEEKERR_SERVICES_MDBLIST_APIKEY", "key")
	const movie, series = "Movie.A.2020.1080p.BluRay.x264-GRP", "Some.Show.S01E01.720p.WEB"
	for _, test := range []struct{ service, release, rule string }{
		{"feed", movie, `Type == "movie" && Title == "Movie A" && Year == 2020`},
		{"Radarr", movie, `Imdb == "tt65" && Tmdb == 65`},
		{"OMDb", movie, `Ratings.Imdb == 8.0`},
		{"OMDb", movie, `Ratings.Metacritic == 80`},
		{"OMDb", movie, `Ratings.RottenTomatoes == 90`},
		{"OMDb", movie, `CountRatings == 3 && ImdbVotes == 12345 && Runtime == 100`},
		{"OMDb", movie, `Genre == ["Drama", "Crime"] && Language == ["English", "French"]`},
		{"MDBList", movie, `Ratings.Trakt == 79`},
		{"MDBList", movie, `Ratings.Letterboxd == 4.1`},
		{"all", movie, `Ratings.Sites() == 5`},
		{"feed", series, `Type == "series" && Title == "Some Show"`},
		{"Sonarr", series, `Tvdb == 77 && Seasons == 1 && Status == "ended" && Network == "HBO"`},
		{"OMDb", series, `Ratings.Imdb == 8.0 && ImdbVotes == 12345`},
		{"MDBList", series, `Ratings.Trakt == 79 && Ratings.Letterboxd == 4.1`},
	} {
		for rule, want := range map[string]string{test.rule: "feed:rejected", "!(" + test.rule + ")": "feed:would add"} {
			w := newWorld(t)
			w.feed = []string{test.release}
			app := w.app(t, `
  lists:
    feed: { type: rss, media: both, url: "URL/feed", filter: { exclude: ['`+rule+`'] } }
`)
			app.Ratings[1].(*mdblist.Client).URL = w.URL + "/mdblist/"
			results, err := app.Run(t.Context(), importer.Options{DryRun: true})
			if err != nil {
				t.Fatal(err)
			}
			if got := outcomes(results); got != want {
				t.Errorf("%s, rule %s: got %q, want %q (%+v)", test.service, rule, got, want, results)
			}
		}
	}
}

func TestAnilistScores(t *testing.T) {
	for _, test := range []struct {
		status       int
		filter, want string
		wantAnilist  bool
	}{
		{0, "{ minAnilist: 74 }", "feed:added", true},
		{0, "{ minAnilist: 75 }", "feed:near miss", true},
		{0, "{ exclude: ['Ratings.Anilist == 74'] }", "feed:rejected", true},
		{http.StatusTooManyRequests, "{ minAnilist: 74 }", "feed:failed", true},
		{http.StatusTooManyRequests, "{ minImdb: 7 }", "feed:added", false},
	} {
		w := newWorld(t)
		w.feed = []string{"Some.Show.S01E01.720p.WEB"}
		if test.status != 0 {
			w.broken["POST anilist"] = test.status
		}
		app := w.app(t, `
  lists:
    feed: { type: rss, media: series, url: "URL/feed", filter: `+test.filter+` }
`)
		anime, ok := app.Ratings[len(app.Ratings)-1].(*anilist.Client)
		if ok != test.wantAnilist {
			t.Fatalf("%s: AniList is used: %t", test.filter, ok)
		}
		if ok {
			anime.URL, anime.MapURL, anime.Pause = w.URL+"/anilist", w.URL+"/ids", 0
		}
		results, err := app.Run(t.Context(), importer.Options{})
		if err != nil {
			t.Fatal(err)
		}
		expect(t, results, test.want)
	}
}

func TestMDBListFailureIsNotAnAddition(t *testing.T) {
	t.Setenv("SEEKERR_SERVICES_MDBLIST_APIKEY", "key")
	for status, want := range map[int]string{
		http.StatusBadGateway:      "feed:failed",
		http.StatusTooManyRequests: "", // the daily limit stops the import
		http.StatusNotFound:        "feed:added",
	} {
		w := newWorld(t)
		w.feed = []string{"Movie A"}
		w.broken["GET mdblist/imdb/movie/tt65"] = status
		app := w.app(t, feedList)
		app.Ratings[1].(*mdblist.Client).URL = w.URL + "/mdblist/"
		results, err := app.Run(t.Context(), importer.Options{})
		expect(t, results, want)
		if (err != nil) != (want == "") {
			t.Errorf("status %d: got error %v", status, err)
		}
	}
}

func TestListTargets(t *testing.T) {
	w := newWorld(t)
	w.feed = []string{"Some.Show.S01E01.720p", "Movie A"}
	results, err := w.app(t, `
  lists:
    a: { type: rss, media: series, url: "URL/feed", quality: any, rootFolder: /anime, monitor: ALL }
    b: { type: rss, url: "URL/feed", quality: Wrong }
    c: { type: rss, url: "URL/feed", rootFolder: /wrong }
    d: { type: rss, url: "URL/feed", quality: any }
`).Run(t.Context(), importer.Options{})
	expect(t, results, "a:added a:existing d:added")
	for _, want := range []string{`list b: Radarr has no quality profile "Wrong"`, `list c: Radarr does not have the root folder "/wrong"`} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s is missing from %v", want, err)
		}
	}
	show, movie := w.added[0], w.added[1]
	options, _ := show["addOptions"].(map[string]any)
	if show["qualityProfileId"] != 3.0 || show["rootFolderPath"] != "/anime" || options["monitor"] != "all" {
		t.Errorf("wrong series sent to Sonarr: %v", show)
	}
	if movie["qualityProfileId"] != 3.0 || movie["rootFolderPath"] != "/media" {
		t.Errorf("wrong movie sent to Radarr: %v", movie)
	}
}

func TestNearMissesAreSentOnce(t *testing.T) {
	w := newWorld(t)
	w.feed = []string{"Movie A", "Movie B", "Movie C"}
	w.ratings["tt65"], w.ratings["tt66"], w.ratings["tt67"] = "6.5", "3.0", "6.6"
	app := w.app(t, `
  lists:
    a: { type: rss, url: "URL/feed", filter: { minImdb: 7 } }
    b: { type: rss, url: "URL/feed", filter: { minImdb: 6.6 } }
`)
	results, _ := app.Run(t.Context(), importer.Options{NearMisses: true})
	expect(t, results, "a:near miss a:rejected a:near miss b:near miss b:rejected b:added")
	// Movie C was added by the other list.
	if len(w.messages) != 2 || strings.Count(w.messages[1], "Movie A") != 1 || strings.Contains(w.messages[1], "Movie C") {
		t.Errorf("wrong messages: %v", w.messages)
	}
	w.library = `[{"title":"Movie C","tmdbId":67}]`
	_, _ = app.Run(t.Context(), importer.Options{NearMisses: true})
	if len(w.messages) != 2 {
		t.Errorf("the near miss was sent again: %v", w.messages)
	}
	if w.omdbCalls != 3 {
		t.Errorf("made %d OMDb calls, the others must use the cache", w.omdbCalls)
	}
}

func TestProblemsAndSummaries(t *testing.T) {
	w := newWorld(t)
	app := w.app(t, feedList)
	notifier, err := notify.New(map[string]config.Webhook{"slack": {Webhook: w.URL + "/slack", Events: []string{"PROBLEMS", "FINISH_ALL_FEEDS"}}}, &httpx.Client{})
	if err != nil {
		t.Fatal(err)
	}
	app.Notifier = notifier
	step := func(want ...string) {
		t.Helper()
		w.messages = nil
		_, _ = app.Run(t.Context(), importer.Options{})
		if len(w.messages) != len(want) {
			t.Fatalf("got %v, want %v", w.messages, want)
		}
		for i := range want {
			if !strings.Contains(w.messages[i], want[i]) {
				t.Errorf("got %s, want %s", w.messages[i], want[i])
			}
		}
	}
	step() // an empty feed is not news
	w.broken["GET feed"] = http.StatusForbidden
	step("403 Forbidden")
	step() // still the same problem
	delete(w.broken, "GET feed")
	w.feed = []string{"Movie A"}
	step("added 1 movie and 0 series", "problems of the last import are solved")
	w.library = `[{"title":"Movie A","tmdbId":65}]`
	step()

	// Radarr refuses the additions.
	w.library = "[]"
	w.broken["POST Radarr/api/v3/movie"] = http.StatusBadRequest
	step("Movie A")
	step() // the same failure
	w.feed = []string{"Movie A", "Movie B"}
	step("Movie B")
	if strings.Contains(w.messages[0], "Movie A") {
		t.Errorf("a failure was sent again: %s", w.messages[0])
	}
}

func TestBrokenWebhookDoesNotRepeatTheOthers(t *testing.T) {
	w := newWorld(t)
	w.broken["GET feed"] = http.StatusForbidden
	w.broken["POST gotify"] = http.StatusBadGateway
	app := w.app(t, feedList)
	notifier, err := notify.New(map[string]config.Webhook{"slack": {Webhook: w.URL + "/slack"}, "gotify": {Webhook: w.URL + "/gotify"}}, &httpx.Client{})
	if err != nil {
		t.Fatal(err)
	}
	app.Notifier = notifier
	for range 2 {
		_, _ = app.Run(t.Context(), importer.Options{})
	}
	if got := strings.Count(strings.Join(w.messages, ""), "403 Forbidden"); got != 1 {
		t.Errorf("sent the problem %d times: %v", got, w.messages)
	}
}

func TestRestart(t *testing.T) {
	w := newWorld(t)
	w.feed = []string{"Movie A", "Movie B"}
	w.ratings[imdbID("Movie A")] = "6.8"
	cfg, err := config.Load(w.configure(t, "\n  nearMisses: true\n  filter: { minImdb: 7 }"+feedList))
	if err != nil {
		t.Fatal(err)
	}
	cfg.Notifications["slack"] = config.Webhook{Webhook: w.URL + "/slack", Events: []string{"NEAR_MISSES", "PROBLEMS"}}
	db, err := store.Open(store.Path(cfg.Path))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	w.broken["POST Radarr/api/v3/movie"] = http.StatusBadRequest
	for start, want := range []int{2, 0} { // the near miss and the failure
		app, err := newApp(cfg, zerolog.Nop())
		if err != nil {
			t.Fatal(err)
		}
		app.Ratings[0].(*omdb.Client).URL = w.URL + "/omdb"
		connectStore(app, db)
		w.messages = nil
		results, err := app.Run(t.Context(), importer.Options{NearMisses: true})
		if err != nil {
			t.Fatal(err)
		}
		expect(t, results, "feed:near miss feed:failed")
		if got := strings.Join(w.messages, "\n"); strings.Count(got, "Movie A")+strings.Count(got, "Movie B") < want || (want == 0 && strings.Contains(got, "Movie")) {
			t.Errorf("start %d: got %v", start, w.messages)
		}
	}
	if w.omdbCalls != 2 {
		t.Errorf("made %d OMDb calls, want 2", w.omdbCalls)
	}
	runs, err := db.Runs()
	if err != nil || len(runs) != 2 || runs[0].Lists[0].Counts["failed"] != 1 || runs[0].Lists[0].Counts["near miss"] != 1 {
		t.Errorf("wrong history: %+v, %v", runs, err)
	}
}

func TestUnknownRootFolder(t *testing.T) {
	t.Setenv("SEEKERR_SERVICES_RADARR_ROOTFOLDER", "/wrong")
	w := newWorld(t)
	w.feed = []string{"Movie A"}
	results, err := w.app(t, feedList).Run(t.Context(), importer.Options{})
	if err == nil || !strings.Contains(err.Error(), `Radarr does not have the root folder "/wrong"`) || len(results)+len(w.added) != 0 {
		t.Errorf("got %v and %v", results, err)
	}
}

func TestRuntimeOfTheLibrary(t *testing.T) {
	for runtime, want := range map[string]string{"100": "feed:would add", "10": "feed:rejected"} {
		w := newWorld(t)
		w.feed = []string{"Movie A"}
		w.omdbRuntime, w.runtime = "N/A", runtime
		results, _ := w.app(t, "\n  filter: { minRuntime: 60 }"+feedList).Run(t.Context(), importer.Options{DryRun: true})
		expect(t, results, want)
	}
}

func TestCheckNotifications(t *testing.T) {
	w := newWorld(t)
	cfg, err := config.Load(w.configure(t, feedList))
	if err != nil {
		t.Fatal(err)
	}
	app, err := newApp(cfg, zerolog.Nop())
	if err != nil {
		t.Fatal(err)
	}
	var reports []string
	report := func(name, _ string, err error) { reports = append(reports, fmt.Sprint(name, " ", err)) }
	checkNotifications(t.Context(), cfg, app, report)
	cfg.Notifications = nil
	checkNotifications(t.Context(), cfg, app, report)
	if len(w.messages) != 1 || strings.Join(reports, ", ") != "slack <nil>, notifications no service has a webhook" {
		t.Errorf("got %v and %v", reports, w.messages)
	}
}

func run(t *testing.T, args ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	root := newRoot()
	root.SetArgs(args)
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetIn(strings.NewReader(""))
	err := root.ExecuteContext(t.Context())
	return out.String(), err
}

func TestInitCreatesAValidConfiguration(t *testing.T) {
	w := newWorld(t)
	path := filepath.Join(t.TempDir(), "new", "seekerr.yaml")
	args := []string{
		"init", "--config", path, "--omdb-key", "it's", "--radarr-url", w.URL + "/Radarr", "--radarr-key", "key",
		"--sonarr-url", w.URL + "/Sonarr", "--sonarr-key", "key",
	}
	if out, err := run(t, args...); err != nil {
		t.Fatal(err, out)
	}
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Services.Radarr.Quality != "Any" || cfg.Services.Sonarr.RootFolder != "/media" || cfg.Services.Omdb.APIKey != "it's" || len(cfg.Importer.Lists) != 2 || len(cfg.Warnings) != 0 {
		t.Errorf("unexpected configuration: %+v", cfg)
	}
	app, err := newApp(cfg, zerolog.Nop())
	if err != nil {
		t.Fatal(err)
	}
	for _, list := range app.Lists {
		if list.Err != nil {
			t.Errorf("list %s: %v", list.Name, list.Err)
		}
	}
	if _, err := run(t, args...); err == nil {
		t.Error("init replaced a file without --force")
	}
}

func TestImportWithoutConfiguration(t *testing.T) {
	t.Chdir(t.TempDir())
	if _, err := run(t, "import"); err == nil || !strings.Contains(err.Error(), "seekerr init") {
		t.Errorf("unhelpful error: %v", err)
	}
}

func TestSampleConfigurationIsValid(t *testing.T) {
	cfg, err := config.Load("../../config/seekerr.sample.yaml")
	if err != nil {
		t.Fatal(err)
	}
	app, err := newApp(cfg, zerolog.Nop())
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Warnings) != 0 {
		t.Error(cfg.Warnings)
	}
	for _, list := range app.Lists {
		if list.Err != nil {
			t.Errorf("list %s: %v", list.Name, list.Err)
		}
	}
}
