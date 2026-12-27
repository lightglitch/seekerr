package mdblist

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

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
