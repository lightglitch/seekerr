package arr

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/lightglitch/seekerr/v2/internal/config"
	"github.com/lightglitch/seekerr/v2/internal/httpx"
	"github.com/lightglitch/seekerr/v2/internal/media"
)

func TestLookupsAreCached(t *testing.T) {
	calls, broken := 0, true
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls++
		if broken {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		_, _ = fmt.Fprint(w, `{"title":"A","year":2020,"tmdbId":1,"imdbId":"tt1"}`)
	}))
	defer server.Close()
	radarr := NewRadarr(config.Radarr{URL: server.URL, APIKey: "key"}, &httpx.Client{})
	item := media.Item{Type: media.Movie, Title: "A", Imdb: "tt1"}
	if _, err := radarr.Lookup(t.Context(), item); err == nil {
		t.Fatal("no error")
	}
	broken = false
	for range 2 {
		if _, err := radarr.Lookup(t.Context(), item); err != nil {
			t.Fatal(err)
		}
	}
	if calls != 2 {
		t.Errorf("made %d calls, want 2: failures must not be cached, answers must", calls)
	}
}

func TestSearchByTitle(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprint(w, `[{"title":"The Making of 'Hope'","year":2017,"tmdbId":1},
			{"title":"Hope","year":2013,"tmdbId":2},{"title":"Hope","year":2017,"tmdbId":3},
			{"title":"Spirited Away","originalTitle":"千と千尋の神隠し","year":2001,"tmdbId":4}]`)
	}))
	defer server.Close()
	radarr := NewRadarr(config.Radarr{URL: server.URL, APIKey: "key"}, &httpx.Client{})
	for _, test := range []struct {
		title      string
		year, want int
	}{
		{"Hope", 2017, 3},
		{"HOPE", 2014, 2}, // one year off
		{"Hope", 2020, 0},
		{"Hope", 0, 0}, // could be either
		{"Spirited Away", 0, 4},
		{"千と千尋の神隠し", 2001, 4},
		{"Making of Hope", 2017, 0},
	} {
		got := 0
		if found, err := radarr.Lookup(t.Context(), media.Item{Type: media.Movie, Title: test.title, Year: test.year}); err == nil {
			got = found.Tmdb
		}
		if got != test.want {
			t.Errorf("%s %d: got %d, want %d", test.title, test.year, got, test.want)
		}
	}
}

func TestSeriesByTitle(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprint(w, `[{"title":"Blue Box","year":2024,"tvdbId":1},{"title":"Dragon Ball Super","year":2015,"tvdbId":2},
			{"title":"Ghosts (2019)","year":2019,"tvdbId":3},{"title":"Ghosts (2021)","year":2021,"tvdbId":4}]`)
	}))
	defer server.Close()
	sonarr := NewSonarr(config.Sonarr{URL: server.URL, APIKey: "key"}, &httpx.Client{})
	for _, test := range []struct {
		item media.Item
		want int
	}{
		{media.Item{Title: "Ao no Hako", OtherTitle: "Blue Box"}, 1},
		{media.Item{Title: "Dragon Ball Super Beerus"}, 0},
		{media.Item{Title: "Ghosts", Year: 2021}, 4},
		{media.Item{Title: "Ghosts"}, 0}, // could be either
		{media.Item{Title: "Ghosts", OtherTitle: "Blue Box"}, 0},
		{media.Item{Tvdb: 3}, 3},
	} {
		got := 0
		if found, err := sonarr.Lookup(t.Context(), test.item); err == nil {
			got = found.Tvdb
		}
		if got != test.want {
			t.Errorf("%+v: got %d, want %d", test.item, got, test.want)
		}
	}
}
