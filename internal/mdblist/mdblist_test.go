package mdblist

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lightglitch/seekerr/v2/internal/httpx"
	"github.com/lightglitch/seekerr/v2/internal/media"
)

// serve starts a fake MDBList and returns its address.
func serve(t *testing.T, calls *int) string {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*calls++
		switch {
		case r.URL.Query().Get("apikey") != "key":
			w.WriteHeader(http.StatusUnauthorized)
		case r.URL.Path == "/imdb/movie/tt1", r.URL.Path == "/tmdb/show/2":
			_, _ = fmt.Fprint(w, `{"title":"A","ratings":[
				{"source":"imdb","value":8.1,"score":81,"votes":900},
				{"source":"metacritic","value":70,"score":70,"votes":20},
				{"source":"tomatoes","value":null,"score":null,"votes":null},
				{"source":"trakt","value":79,"score":79,"votes":50},
				{"source":"letterboxd","value":4.1,"score":82,"votes":60},
				{"source":"new site","value":1,"score":1}]}`)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	return server.URL + "/"
}

func TestEnrich(t *testing.T) {
	calls := 0
	client := New("key", &httpx.Client{})
	client.URL = serve(t, &calls)

	item := media.Item{Type: media.Movie, Imdb: "tt1", Ratings: media.Ratings{Anilist: 80}}
	for range 2 {
		if err := client.Enrich(t.Context(), &item); err != nil {
			t.Fatal(err)
		}
	}
	want := media.Ratings{Anilist: 80, Imdb: 8.1, Metacritic: 70, Trakt: 79, Letterboxd: 4.1}
	if item.Ratings != want || item.ImdbVotes != 900 || item.CountRatings != 2 {
		t.Errorf("got %+v", item)
	}
	if calls != 1 {
		t.Errorf("made %d calls, want 1", calls)
	}

	show := media.Item{Type: media.Series, Tmdb: 2}
	if err := client.Enrich(t.Context(), &show); err != nil || show.Ratings.Imdb != 8.1 || show.ImdbVotes != 900 {
		t.Errorf("got %+v, %v", show, err)
	}
	for _, missing := range []media.Item{{Type: media.Movie, Imdb: "tt9"}, {Type: media.Movie, Title: "A"}} {
		if err := client.Enrich(t.Context(), &missing); !errors.Is(err, media.ErrNotFound) {
			t.Errorf("got %v for %v", err, missing)
		}
	}
}

func TestPrepare(t *testing.T) {
	var calls []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		calls = append(calls, strings.TrimSpace(r.Method+" "+r.URL.Path+" "+string(body)))
		switch r.Method + r.URL.Path {
		case "POST/imdb/movie/": // in another order, and without tt3
			_, _ = fmt.Fprint(w, `[{"ids":{"imdb":"tt2","tmdb":2,"tvdb":null},"ratings":[{"source":"imdb","score":72}]},
				{"ids":{"imdb":"tt1","tmdb":1},"ratings":[{"source":"imdb","score":81}]}]`)
		case "POST/tvdb/show/":
			_, _ = fmt.Fprint(w, `[{"ids":{"imdb":"tt7","tmdb":5,"tvdb":77},"ratings":[{"source":"imdb","score":90}]}]`)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	client := New("key", &httpx.Client{})
	client.URL = server.URL + "/"

	items := []media.Item{
		{Type: media.Movie, Imdb: "tt1"}, {Type: media.Movie, Imdb: "tt2"}, {Type: media.Movie, Imdb: "tt1"},
		{Type: media.Movie, Imdb: "tt3"}, {Type: media.Movie, Title: "Without ID"}, {Type: media.Series, Tvdb: 77},
	}
	for range 2 { // the second time only asks for the one that is missing
		if err := client.Prepare(t.Context(), items); err != nil {
			t.Fatal(err)
		}
	}
	for n, want := range map[int]float64{0: 8.1, 1: 7.2, 5: 9} {
		if err := client.Enrich(t.Context(), &items[n]); err != nil || items[n].Ratings.Imdb != want {
			t.Errorf("got %v, %v for %+v, want %v", items[n].Ratings.Imdb, err, items[n], want)
		}
	}
	if err := client.Enrich(t.Context(), &items[3]); !errors.Is(err, media.ErrNotFound) {
		t.Errorf("got %v for the missing one", err)
	}
	want := []string{
		`POST /imdb/movie/ {"ids":["tt1","tt2","tt3"]}`, `POST /tvdb/show/ {"ids":[77]}`,
		`POST /imdb/movie/ {"ids":["tt3"]}`, `GET /imdb/movie/tt3`,
	}
	if !slices.Equal(calls, want) {
		t.Errorf("got the calls %q, want %q", calls, want)
	}
}

func TestRefusals(t *testing.T) {
	for _, test := range []struct {
		status            int
		body, wait, error string
		min, max          time.Duration
	}{
		{429, `{"error":"API rate limit exceeded!"}`, "0", "too many calls in a short time", 50 * time.Second, time.Minute},
		{429, `{"error":"API rate limit exceeded!"}`, "120", "too many calls in a short time", 110 * time.Second, 2 * time.Minute},
		{429, `{"error":"API rate limit exceeded!"}`, "9999", "too many calls in a short time", 4 * time.Minute, 5 * time.Minute},
		{429, `{"error":"Daily API limit exceeded!"}`, "0", "daily limit", 29 * time.Minute, 30 * time.Minute},
		{401, `{}`, "", "401", 29 * time.Minute, 30 * time.Minute},
	} {
		calls := 0
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			calls++
			w.Header().Set("Retry-After", test.wait)
			w.WriteHeader(test.status)
			_, _ = fmt.Fprint(w, test.body)
		}))
		client := New("key", &httpx.Client{})
		client.URL = server.URL + "/"
		item := media.Item{Type: media.Movie, Imdb: "tt1"}
		err := client.Prepare(t.Context(), []media.Item{item})
		if !errors.Is(err, media.ErrRefused) || !strings.Contains(err.Error(), test.error) {
			t.Errorf("got %v, want %q", err, test.error)
		}
		if err := client.Enrich(t.Context(), &item); !errors.Is(err, media.ErrRefused) || calls != 1 {
			t.Errorf("%s: got %v after %d calls", test.error, err, calls)
		}
		if left := time.Until(client.refusal.Until()); left < test.min || left > test.max {
			t.Errorf("%s: waits %v, want %v to %v", test.body, left, test.min, test.max)
		}
		server.Close()
	}
}

func TestWrongKey(t *testing.T) {
	calls := 0
	client := New("SECRET", &httpx.Client{})
	client.URL = serve(t, &calls)
	item := media.Item{Type: media.Movie, Imdb: "tt1"}
	if err := client.Enrich(t.Context(), &item); !errors.Is(err, media.ErrRefused) || strings.Contains(err.Error(), "SECRET") {
		t.Errorf("got %v", err)
	}
}

func TestLanguages(t *testing.T) {
	for code, want := range map[string]string{
		"ja": "Japanese", "en": "English", "pt": "Portuguese", "ko": "Korean", "nb": "Norwegian", "no": "Norwegian",
		"zh": "Chinese Mandarin", "cn": "Chinese Cantonese", "": "", "xx": "", "??": "",
	} {
		if got := strings.Join(languages(code), " "); got != want {
			t.Errorf("%q is %q, want %q", code, got, want)
		}
	}
}
