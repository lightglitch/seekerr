package anilist

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/lightglitch/seekerr/v2/internal/httpx"
	"github.com/lightglitch/seekerr/v2/internal/media"
)

const ids = `[
	{"type":"TV","anilist_id":1,"tvdb_id":10,"season":{"tvdb":1}},
	{"type":"TV","anilist_id":2,"tvdb_id":10,"season":{"tvdb":2}},
	{"type":"TV","anilist_id":3,"tvdb_id":10,"season":{"tvdb":1},"episode_offset":{"tvdb":12}},
	{"type":"OVA","anilist_id":4,"tvdb_id":10,"season":{"tvdb":0}},
	{"type":"TV","anilist_id":5,"tvdb_id":50},
	{"type":"TV","anilist_id":6,"tvdb_id":60},{"type":"TV","anilist_id":7,"tvdb_id":60},
	{"type":"MOVIE","anilist_id":8,"tvdb_id":10,"imdb_id":["tt8"],"themoviedb_id":{"movie":[80]},"season":{"tvdb":0}},
	{"type":"MOVIE","anilist_id":9,"imdb_id":["tt9","tt99"],"themoviedb_id":{"movie":[90,99]}},
	{"type":"ONA","anilist_id":11,"tvdb_id":110,"season":{"tvdb":0}},
	{"type":"TV","anidb_id":12,"tvdb_id":120}]`

// site fakes AniList and the mapping.
type site struct {
	calls, maps int
	status      int // of AniList, when not 200
	mapStatus   int
	answers     []string // for each call, the last one repeats
	variables   []map[string]any
}

func (s *site) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/map" {
		s.maps++
		if s.mapStatus != 0 {
			w.WriteHeader(s.mapStatus)
		}
		_, _ = fmt.Fprint(w, ids)
		return
	}
	var body struct{ Variables map[string]any }
	_ = json.NewDecoder(r.Body).Decode(&body)
	s.variables = append(s.variables, body.Variables)
	s.calls++
	if s.status != 0 {
		w.WriteHeader(s.status)
		_, _ = fmt.Fprint(w, `{"errors":[{"message":"x"}],"data":null}`)
		return
	}
	_, _ = fmt.Fprint(w, s.answers[min(s.calls, len(s.answers))-1])
}

func (s *site) client(t *testing.T) *Client {
	server := httptest.NewServer(s)
	t.Cleanup(server.Close)
	c := New(&httpx.Client{})
	c.URL, c.MapURL, c.Pause = server.URL, server.URL+"/map", 0
	return c
}

func anime(id int, romaji, english, format string, year, score int) string {
	return fmt.Sprintf(`{"id":%d,"title":{"romaji":%q,"english":%s},"format":%q,"startDate":{"year":%d},"averageScore":%d,"isAdult":false}`, id, romaji, english, format, year, score)
}

func page(more bool, media ...string) string {
	return fmt.Sprintf(`{"data":{"Page":{"pageInfo":{"hasNextPage":%t},"media":[%s]}}}`, more, strings.Join(media, ","))
}

// describe collects items as text.
func describe(items *[]string) func(media.Item) bool {
	return func(i media.Item) bool {
		*items = append(*items, fmt.Sprintf("%s %s/%s %d %s %d %d %d", i.Type, i.Title, i.OtherTitle, i.Year, i.Imdb, i.Tmdb, i.Tvdb, i.Ratings.Anilist))
		return true
	}
}

func TestChart(t *testing.T) {
	s := &site{answers: []string{
		page(true, anime(1, "Ao", `"Blue"`, "TV", 2020, 81), anime(2, "Ao 2", `"Blue Season 2"`, "TV", 2023, 85), anime(5, "Long", "null", "TV", 1999, 0)),
		page(false, anime(11, "Special", "null", "ONA", 2001, 60), anime(404, "New", "null", "TV", 2026, 70), anime(5, "Not read", "null", "TV", 1999, 1)),
	}}
	var got []string
	if err := s.client(t).Chart(t.Context(), "airing", media.Series, 5, describe(&got)); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"series Blue/Ao 2020  0 10 81",
		"series Blue Season 2/Ao 2 0  0 10 85", // the year is of another season
		"series Long/ 1999  0 50 0",
		"series Special/ 2001  0 0 60", // specials do not identify a series
		"series New/ 2026  0 0 70",
	}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("got  %q\nwant %q", got, want)
	}
	if s.maps != 1 || s.calls != 2 || s.variables[0]["status"] != "RELEASING" || s.variables[1]["page"] != 2.0 {
		t.Errorf("wrong calls: %d %d %v", s.maps, s.calls, s.variables)
	}

	s = &site{answers: []string{page(false, anime(8, "Film", "null", "MOVIE", 2001, 90), anime(9, "Two", "null", "MOVIE", 2002, 80))}}
	got = nil
	if err := s.client(t).Chart(t.Context(), "popular", media.Movie, 5, describe(&got)); err != nil {
		t.Fatal(err)
	}
	if strings.Join(got, "|") != "movie Film/ 2001 tt8 80 0 90|movie Two/ 2002  0 0 80" {
		t.Errorf("got %q", got)
	}
}

func TestUser(t *testing.T) {
	list := func(more bool, entries ...string) string {
		return fmt.Sprintf(`{"data":{"MediaListCollection":{"hasNextChunk":%t,"lists":[{"entries":[{"media":%s}]}]}}}`, more, strings.Join(entries, `},{"media":`))
	}
	s := &site{answers: []string{
		list(true, anime(1, "Ao", "null", "TV", 2020, 81), anime(4, "Extra", "null", "OVA", 2020, 81)),
		list(false, strings.Replace(anime(5, "Adult", "null", "TV", 2020, 81), "false", "true", 1), anime(8, "Film", "null", "MOVIE", 2001, 90)),
	}}
	var got []string
	if err := s.client(t).User(t.Context(), "me", "PLANNING", describe(&got)); err != nil {
		t.Fatal(err)
	}
	if strings.Join(got, "|") != "series Ao/ 2020  0 10 81|movie Film/ 2001 tt8 80 0 90" {
		t.Errorf("got %q", got)
	}
	s = &site{status: http.StatusNotFound}
	if err := s.client(t).User(t.Context(), "me", "PLANNING", describe(&got)); err == nil || !strings.Contains(err.Error(), `no user "me"`) {
		t.Errorf("got %v", err)
	}
}

func TestEnrich(t *testing.T) {
	s := &site{answers: []string{page(false, anime(1, "Ao", "null", "TV", 2020, 81))}}
	c := s.client(t)
	for range 2 {
		for _, item := range []media.Item{{Type: media.Series, Tvdb: 10}, {Type: media.Movie, Imdb: "tt8"}, {Type: media.Movie, Tmdb: 80}} {
			if err := c.Enrich(t.Context(), &item); err != nil || item.Ratings.Anilist != 81 {
				t.Errorf("got %+v, %v", item, err)
			}
		}
	}
	if s.calls != 2 || s.variables[0]["id"] != 1.0 || s.variables[1]["id"] != 8.0 {
		t.Errorf("wrong calls: %d %v", s.calls, s.variables)
	}
	for _, item := range []media.Item{
		{Type: media.Series, Tvdb: 60}, // two entries
		{Type: media.Series, Tvdb: 120},
		{Type: media.Series, Title: "Ao"},
		{Type: media.Movie, Imdb: "tt99"},
		{Type: media.Movie, Tvdb: 10},
	} {
		if err := c.Enrich(t.Context(), &item); !errors.Is(err, media.ErrNotFound) {
			t.Errorf("got %v for %+v", err, item)
		}
	}
	known := media.Item{Type: media.Series, Tvdb: 10, Ratings: media.Ratings{Anilist: 70}}
	if err := c.Enrich(t.Context(), &known); err != nil || known.Ratings.Anilist != 70 || s.calls != 2 {
		t.Errorf("the score of a list must stay: %+v, %v", known, err)
	}
}

// A failure must not look like an anime without a score, because that passes the filter.
func TestFailures(t *testing.T) {
	item := media.Item{Type: media.Series, Tvdb: 10}
	s := &site{status: http.StatusTooManyRequests}
	if err := s.client(t).Enrich(t.Context(), &item); err == nil || errors.Is(err, media.ErrNotFound) || errors.Is(err, media.ErrRefused) {
		t.Errorf("got %v", err)
	}
	s = &site{mapStatus: http.StatusBadGateway}
	c := s.client(t)
	for range 3 {
		if err := c.Enrich(t.Context(), &item); err == nil || errors.Is(err, media.ErrNotFound) {
			t.Errorf("got %v", err)
		}
	}
	if s.maps != 1 {
		t.Errorf("read the mapping %d times, want 1", s.maps)
	}
}

func TestIdentify(t *testing.T) {
	blue, second := anime(1, "Ao wo Hako", `"Blue Box"`, "TV", 2020, 0), anime(2, "Ao wo Hako Season 2", "null", "TV", 2023, 0)
	announced, remake := anime(400, "Ao wo Hako 3rd Season", "null", "TV", 0, 0), anime(5, "Ao wo Hako", "null", "TV", 2024, 0)
	film := anime(8, "Ao wo Hako", "null", "MOVIE", 2001, 0)
	for name, test := range map[string]struct {
		item    media.Item
		answers []string
		tvdb    int
	}{
		"title":                {media.Item{Title: "Ao o Hako"}, []string{page(false, blue, second, film)}, 10},
		"announced season":     {media.Item{Title: "Ao wo Hako"}, []string{page(false, blue, announced)}, 10},
		"other season name":    {media.Item{Title: "Ao wo Hako 2nd Season"}, []string{page(false), page(false, blue, second)}, 10},
		"exact season":         {media.Item{Title: "Ao wo Hako Season 2"}, []string{page(false, second, remake)}, 10},
		"translation":          {media.Item{Title: "Unknown", OtherTitle: "Blue Box"}, []string{page(false), page(false, blue)}, 10},
		"remake":               {media.Item{Title: "Ao wo Hako"}, []string{page(false, blue, remake)}, 0},
		"remake with the year": {media.Item{Title: "Ao wo Hako", Year: 2024}, []string{page(false, blue, remake)}, 50},
		"similar title":        {media.Item{Title: "Ao wo"}, []string{page(false, blue)}, 0},
	} {
		s := &site{answers: test.answers}
		c := s.client(t)
		for range 2 {
			item := test.item
			item.Type = media.Series
			if err := c.Identify(t.Context(), &item); err != nil || item.Tvdb != test.tvdb || item.Title != test.item.Title {
				t.Errorf("%s: got %+v, %v", name, item, err)
			}
		}
		if s.calls != len(test.answers) {
			t.Errorf("%s: made %d calls, want %d", name, s.calls, len(test.answers))
		}
	}
	s := &site{status: http.StatusTooManyRequests}
	if err := s.client(t).Identify(t.Context(), &media.Item{Type: media.Series, Title: "A"}); err == nil {
		t.Error("a failure must not look like an unknown title")
	}
}
