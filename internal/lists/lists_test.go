package lists

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lightglitch/seekerr/v2/internal/anilist"
	"github.com/lightglitch/seekerr/v2/internal/httpx"
	"github.com/lightglitch/seekerr/v2/internal/media"
)

var (
	movies = []media.Type{media.Movie}
	series = []media.Type{media.Series}
	both   = []media.Type{media.Movie, media.Series}
)

// serve starts a server that answers with the text of each path, and a reader that uses it.
func serve(t *testing.T, pages map[string]string) (*Reader, string) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.URL.Path
		if page := r.URL.Query().Get("page"); page != "" {
			key += "?" + page
		}
		body, ok := pages[key]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("X-Pagination-Page-Count", "2")
		_, _ = fmt.Fprint(w, body)
	}))
	t.Cleanup(server.Close)
	client := &httpx.Client{}
	anime := anilist.New(client)
	anime.URL, anime.MapURL, anime.Pause = server.URL+"/graphql", server.URL+"/ids", 0
	return &Reader{map[string]source{
		"anilist":    &aniList{anime},
		"imdb":       &imdb{client},
		"letterboxd": &letterboxd{url: server.URL + "/", http: client},
		"mdblist":    &mdblist{server.URL, client},
		"rss":        &rss{client, anime},
		"tmdb":       &tmdb{server.URL + "/", "key", client},
		"trakt":      &trakt{server.URL + "/", "key", client},
	}}, server.URL
}

func TestSources(t *testing.T) {
	csv := filepath.Join(t.TempDir(), "list.csv")
	text := "\ufeffPosition,Const,Title,Title Type,Year\n1,tt1,\"A, B\",Movie,2001\n2,tt2,C,TV Series,2002\n3,tt3,D,TV Episode,2003\n4,tt4,E,tvMiniSeries,2004\n"
	if err := os.WriteFile(csv, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	reader, url := serve(t, map[string]string{
		"/lists/me/top/json": `[{"id":1,"title":"A","tvdbid":5,"imdb_id":"tt1","mediatype":"movie","release_year":2001},
			{"id":1,"title":"B","tvdbid":6,"imdb_id":"tt2","mediatype":"show","release_year":2002}]`,
		"/trending/movie/week?1":          `{"total_pages":2,"results":[{"id":1,"title":"A","release_date":"2001-05-01"}]}`,
		"/trending/movie/week?2":          `{"total_pages":2,"results":[{"id":2,"title":"B","release_date":""}]}`,
		"/trending/tv/week?1":             `{"total_pages":1,"results":[{"id":1,"name":"C","first_air_date":"2003-01-01"}]}`,
		"/list/7?1":                       `{"items":[{"id":1,"media_type":"movie","title":"A"},{"id":2,"media_type":"tv","name":"B"}]}`,
		"/movies/popular?1":               `[{"title":"A","year":2001,"ids":{"imdb":"tt1","tmdb":1}}]`,
		"/movies/popular?2":               `[]`,
		"/users/me/lists/x/items/shows?1": `[{"rank":1,"show":{"title":"B","year":2002,"ids":{"tvdb":6}}}]`,
		"/users/me/lists/x/items/shows?2": `[{"rank":2,"show":{"title":"C","year":2003,"ids":{"tvdb":7}}}]`,
		"/feed":                           `<rss version="2.0"><channel><item><title>A.2001.1080p.BluRay</title></item><item><title>A.2001.720p.BluRay</title></item><item><title>B.S01E01.720p</title></item></channel></rss>`,
		"/ids":                            `[{"type":"TV","anilist_id":1,"tvdb_id":6}]`,
		// One answer for both queries.
		"/graphql": `{"data":{"Page":{"media":[{"id":1,"title":{"romaji":"A"},"format":"TV","startDate":{"year":2001}}]},
			"MediaListCollection":{"lists":[{"entries":[{"media":{"id":2,"title":{"romaji":"B"},"format":"MOVIE","startDate":{"year":2002}}}]}]}}}`,
		"/me/watchlist/":        `<div data-item-slug="a" data-item-name="A (2001)"></div><a class="next" href="#">x</a>`,
		"/me/watchlist/page/2/": `<div data-item-slug="b" data-item-name="B &amp; C (2002)"></div>`,
		"/me/list/empty/":       `<html></html>`,
		"/me/rss/": `<rss version="2.0" xmlns:letterboxd="https://letterboxd.com" xmlns:tmdb="https://themoviedb.org"><channel>
			<item><title>A list</title></item>
			<item><title>A, 2001</title><letterboxd:filmTitle>A</letterboxd:filmTitle><letterboxd:filmYear>2001</letterboxd:filmYear>
			<letterboxd:memberRating>4.5</letterboxd:memberRating><tmdb:movieId>1</tmdb:movieId></item></channel></rss>`,
	})
	tests := []struct {
		kind, url string
		media     []media.Type
		want      string
	}{
		{"mdblist", "https://mdblist.com/lists/me/top", movies, "movie A 2001 tt1 1 0"},
		{"mdblist", "https://mdblist.com/lists/me/top/", both, "movie A 2001 tt1 1 0|series B 2002 tt2 1 6"},
		{"tmdb", "tmdb://trending", both, "movie A 2001  1 0|movie B 0  2 0|series C 2003  1 0"},
		{"tmdb", "https://www.themoviedb.org/list/7-name", series, "series B 0  2 0"},
		{"trakt", "trakt://movies/popular", movies, "movie A 2001 tt1 1 0"},
		{"trakt", "https://trakt.tv/users/me/lists/x?sort=rank,asc", series, "series B 2002  0 6|series C 2003  0 7"},
		{"anilist", "anilist://trending", series, "series A 2001  0 6"},
		{"anilist", "https://anilist.co/user/me/animelist/Completed", both, "movie B 2002  0 0"},
		{"anilist", "https://anilist.co/user/me/", movies, "movie B 2002  0 0"},
		{"rss", url + "/feed", movies, "movie A 2001  0 0"},
		{"rss", url + "/feed", both, "movie A 2001  0 0|series B 0  0 0"},
		{"imdb", csv, movies, "movie A, B 2001 tt1 0 0"},
		{"imdb", csv, series, "series C 2002 tt2 0 0|series E 2004 tt4 0 0"},
		{"letterboxd", "https://letterboxd.com/me/watchlist/", movies, "movie A 2001  0 0|movie B & C 2002  0 0"},
		{"letterboxd", "https://letterboxd.com/me/", movies, "movie A 2001  1 0"},
	}
	for _, test := range tests {
		items, err := reader.Read(t.Context(), List{Type: test.kind, URL: test.url, Media: test.media, Limit: 10})
		if err != nil {
			t.Errorf("%s: %v", test.url, err)
		}
		var got []string
		for _, i := range items {
			got = append(got, fmt.Sprintf("%s %s %d %s %d %d", i.Type, i.Title, i.Year, i.Imdb, i.Tmdb, i.Tvdb))
		}
		if strings.Join(got, "|") != test.want {
			t.Errorf("%s %v\n got  %s\n want %s", test.url, test.media, strings.Join(got, "|"), test.want)
		}
	}

	limited, _ := reader.Read(t.Context(), List{Type: "tmdb", URL: "tmdb://trending", Media: both, Limit: 1})
	if len(limited) != 2 || limited[1].Type != media.Series {
		t.Errorf("the limit is per media type, got %v", limited)
	}
	diary, _ := reader.Read(t.Context(), List{Type: "letterboxd", URL: "https://letterboxd.com/me/", Media: movies, Limit: 1})
	if len(diary) != 1 || diary[0].UserRating != 4.5 {
		t.Errorf("the user rating is missing: %+v", diary)
	}
	if _, err := reader.Read(t.Context(), List{Type: "letterboxd", URL: "https://letterboxd.com/me/list/empty/", Media: movies, Limit: 1}); err == nil {
		t.Error("a page without movies must be an error")
	}
}

func TestCheck(t *testing.T) {
	reader := NewReader(Keys{Trakt: "key", Tmdb: "key"}, &httpx.Client{}, nil)
	for _, list := range []List{
		{Type: "torrent"},
		{Type: "mdblist", URL: "https://mdblist.com/lists/me/top", Media: series, Anime: true},
		{Type: "anilist", URL: "anilist://best", Media: series},
		{Type: "anilist", URL: "https://anilist.co/user/me/animelist/Favourites", Media: series},
		{Type: "anilist", URL: "https://anilist.co/anime/1", Media: series},
		{Type: "imdb", URL: "https://www.imdb.com/list/ls016522954/", Media: movies},
		{Type: "trakt", URL: "trakt://movies/trending", Media: series},
		{Type: "tmdb", URL: "tmdb://upcoming", Media: both},
		{Type: "letterboxd", URL: "https://letterboxd.com/me/", Media: series},
		{Type: "mdblist", URL: "https://example.com/lists/a/b", Media: movies},
		{Type: "rss", URL: "feed.xml", Media: movies},
	} {
		if reader.Check(list) == nil {
			t.Errorf("accepted %+v", list)
		}
	}
	if NewReader(Keys{}, &httpx.Client{}, nil).Check(List{Type: "tmdb", URL: "tmdb://trending", Media: movies}) == nil {
		t.Error("accepted a TMDB list without a key")
	}
}

func TestAnimeFeed(t *testing.T) {
	reader, url := serve(t, map[string]string{
		"/ids":     `[{"type":"TV","anilist_id":1,"tvdb_id":6}]`,
		"/graphql": `{"data":{"Page":{"media":[{"id":1,"title":{"romaji":"Ao no Hako","english":"Blue Box"},"format":"TV"}]}}}`,
		"/feed": `<rss version="2.0"><channel><item><title>[Erai-raws] Ao no Hako - 11 [1080p CR WEB-DL AVC AAC][MultiSub][C429C78D]</title></item>
			<item><title>[Erai-raws] Other - 12 [1080p CR WEB-DL AVC AAC][MultiSub][C429C78D]</title></item></channel></rss>`,
	})
	list := List{Type: "rss", URL: url + "/feed", Media: series, Limit: 10}
	for anime, want := range map[bool]int{false: 0, true: 6} {
		list.Anime = anime
		items, err := reader.Read(t.Context(), list)
		if err != nil || len(items) != 2 || items[0].Tvdb != want || items[1].Tvdb != 0 {
			t.Errorf("anime %t: got %+v, %v", anime, items, err)
		}
	}
	list.URL = url + "/PASSKEY/feed"
	if _, err := reader.Read(t.Context(), list); err == nil || strings.Contains(err.Error(), "PASSKEY") {
		t.Errorf("got %v", err)
	}
}
