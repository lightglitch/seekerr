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
