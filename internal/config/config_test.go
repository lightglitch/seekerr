package config

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lightglitch/seekerr/v2/internal/filter"
	"github.com/lightglitch/seekerr/v2/internal/media"
)

func load(t *testing.T, text string) (*Config, error) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "seekerr.yaml")
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return Load(path)
}

func TestVersion1FileStillWorks(t *testing.T) {
	c, err := Load("testdata/v1.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for name, list := range c.Importer.Lists {
		if list.Disabled() {
			t.Errorf("the list %s is disabled", name)
		}
	}
	if c.Services.HTTP.Timeout != 20*time.Second || c.Services.HTTP.Retry != 0 || c.Services.Radarr.Quality != "Bluray" {
		t.Errorf("settings were lost: %+v", c.Services)
	}
	if warnings := strings.Join(c.Warnings, "\n"); strings.Count(warnings, "no longer needed") != 2 || strings.Contains(warnings, "not a known") {
		t.Errorf("unexpected warnings:\n%s", warnings)
	}
	list := c.Importer.Lists["rarbg"]
	f, err := filter.New(c.Importer.FilterFor(list, media.Movie))
	if err != nil {
		t.Fatal(err)
	}
	good := media.Item{Type: media.Movie, Year: 2020, Runtime: 100, ImdbVotes: 5000, CountRatings: 3, Ratings: media.Ratings{Imdb: 7.5, Metacritic: 80}}
	if reason, _ := f.Reject(good); reason != "" {
		t.Errorf("rejected a good movie: %s", reason)
	}
	soSo := good
	soSo.Ratings.Imdb = 6.8
	if reason, _ := f.Reject(soSo); reason == "" {
		t.Error("accepted a movie below the limit")
	}
	if events := c.Notifications["slack"].Events; !slices.Contains(events, "NEAR_MISSES") || slices.Contains(events, "REVISION_MOVIE") {
		t.Errorf("the revision event was not upgraded: %v", events)
	}
}

const minimal = `
services:
  radarr: { url: "http://radarr", apiKey: file }
  omdb: { apiKey: key }
importer:
  lists:
    one:
      type: rss
      url: "http://feed"
`

func TestEnvironmentWins(t *testing.T) {
	t.Setenv("SEEKERR_SERVICES_RADARR_APIKEY", "environment")
	t.Setenv("SEEKERR_NOTIFICATIONS_SLACK_WEBHOOK", "http://slack")
	c, err := load(t, minimal)
	if err != nil {
		t.Fatal(err)
	}
	if c.Services.Radarr.APIKey != "environment" || c.Notifications["slack"].Webhook != "http://slack" {
		t.Errorf("environment variables were ignored: %+v", c)
	}
}

func TestPartialHTTPSettingsKeepDefaults(t *testing.T) {
	c, err := load(t, strings.Replace(minimal, "services:", "services:\n  resty: { retry: 5 }", 1))
	if err != nil {
		t.Fatal(err)
	}
	if c.Services.HTTP.Retry != 5 || c.Services.HTTP.Timeout != 20*time.Second {
		t.Errorf("unexpected HTTP settings: %+v", c.Services.HTTP)
	}
}

func TestProblemsAreReportedTogether(t *testing.T) {
	_, err := load(t, "cron: often\nservices:\n  sonarr: { url: x, monitor: some }\n")
	if err == nil {
		t.Fatal("no error")
	}
	for _, want := range []string{"cron", "both url and apiKey", "mdblist.apiKey", "sonarr.monitor", "at least one list"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("%q is missing from:\n%v", want, err)
		}
	}
}

func TestTypoIsReported(t *testing.T) {
	c, err := load(t, minimal+"  revison: true\n")
	if err != nil || len(c.Warnings) != 1 || !strings.Contains(c.Warnings[0], "importer.revison") {
		t.Errorf("got %v, %v", c.Warnings, err)
	}
}

func TestRatingsWithoutMDBList(t *testing.T) {
	text := minimal + "  filter: { minLetterboxd: 3.5, minScores: 2 }\n"
	c, err := load(t, text)
	if err != nil || len(c.Warnings) != 1 || !strings.Contains(c.Warnings[0], "services.mdblist.apiKey") {
		t.Errorf("got %v, %v", c.Warnings, err)
	}
	t.Setenv("SEEKERR_SERVICES_MDBLIST_APIKEY", "key")
	if c, err = load(t, text); err != nil || len(c.Warnings) != 0 || *c.Importer.Filter.MinScores != 2 {
		t.Errorf("got %v, %v", c.Warnings, err)
	}
}

func TestEveryFilterSettingCanBeInTheFile(t *testing.T) {
	const settings = `{ limit: 5, minImdb: 7.5, minVotes: 10, minMetacritic: 1, minRottenTomatoes: 2, minTrakt: 3, minLetterboxd: 3.5, minAnilist: 4,
      minScores: 4, minRuntime: 5, minYear: 6, minUserRating: 4.5, genres: [A], excludeGenres: [B], exclude: ["Year < 1"] }`
	t.Setenv("SEEKERR_SERVICES_MDBLIST_APIKEY", "key")
	c, err := load(t, minimal+"      filter: "+settings+"\n  filter: "+settings+"\n  seriesFilter: "+settings+"\n")
	if err != nil || len(c.Warnings) != 0 {
		t.Fatal(err, c.Warnings)
	}
	for name, f := range map[string]filter.Config{"filter": c.Importer.Filter, "seriesFilter": *c.Importer.SeriesFilter, "list": c.Importer.Lists["one"].Filter} {
		v := reflect.ValueOf(f)
		for i := range v.NumField() {
			if v.Field(i).IsNil() {
				t.Errorf("%s: %s was not read", name, v.Type().Field(i).Name)
			}
		}
		if *f.MinImdb != 7.5 || *f.MinLetterboxd != 3.5 || *f.MinTrakt != 3 || f.Exclude[0] != "Year < 1" {
			t.Errorf("%s: wrong values", name)
		}
	}
}

func TestRevisionBecomesNearMisses(t *testing.T) {
	c, err := load(t, minimal+"  revision: true\n  filter: { revision: [\"Year < 2\"] }\nnotifications:\n  slack: { webhook: x, events: [REVISION_MOVIE] }\n")
	if err != nil {
		t.Fatal(err)
	}
	if warnings := strings.Join(c.Warnings, "\n"); !c.Importer.NearMisses || strings.Count(warnings, "was replaced by") != 2 || len(c.Warnings) != 2 {
		t.Errorf("got %v, %v", c.Importer.NearMisses, c.Warnings)
	}
	c, err = load(t, minimal+"  nearMisses: true\nnotifications:\n  slack: { webhook: x, events: [ADDED_MOVIE] }\n")
	if err != nil || len(c.Warnings) != 1 || !strings.Contains(c.Warnings[0], "does nothing") {
		t.Errorf("got %v, %v", c.Warnings, err)
	}
}

func TestListTargets(t *testing.T) {
	target := func(settings string) error {
		_, err := load(t, minimal+"      "+strings.ReplaceAll(settings, "; ", "\n      ")+"\n")
		return err
	}
	for settings, want := range map[string]string{
		"quality: HD; rootFolder: /a":        "",
		"media: series; monitor: LASTSEASON": "",
		"media: both; monitor: all":          "",
		"media: both; quality: HD":           "make a list for each",
		"media: both; rootFolder: /a":        "make a list for each",
		"media: movie; monitor: all":         "only for series",
		"media: series; monitor: some":       "must be one of",
	} {
		if err := target(settings); (err == nil) != (want == "") || (err != nil && !strings.Contains(err.Error(), want)) {
			t.Errorf("%s: got %v, want %q", settings, err, want)
		}
	}
}

func TestDefaultFilter(t *testing.T) {
	for settings, want := range map[string]float64{
		"":                                  7,
		"  filter: { limit: 5 }\n":          7,
		"  filter: { minImdb: 0 }\n":        0, // everything, on purpose
		"  filter: { minMetacritic: 50 }\n": 0,
	} {
		c, err := load(t, minimal+settings)
		if err != nil {
			t.Fatal(err)
		}
		got := 0.0
		if f := c.Importer.FilterFor(c.Importer.Lists["one"], "movie"); f.MinImdb != nil {
			got = *f.MinImdb
		}
		if got != want {
			t.Errorf("%q: got %v, want %v", settings, got, want)
		}
	}
}

func TestMinimumAvailability(t *testing.T) {
	t.Setenv("SEEKERR_SERVICES_RADARR_MINIMUMAVAILABILITY", "preDB")
	if c, err := load(t, minimal); err != nil || len(c.Warnings) != 1 || c.Services.Radarr.MinimumAvailability != "released" {
		t.Errorf("got %+v, %v", c, err)
	}
	t.Setenv("SEEKERR_SERVICES_RADARR_MINIMUMAVAILABILITY", "soon")
	if _, err := load(t, minimal); err == nil {
		t.Error("accepted an unknown value")
	}
}
