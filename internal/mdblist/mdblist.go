// Package mdblist gets ratings from https://mdblist.com, which has the ones of many sites.
package mdblist

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/text/language"
	"golang.org/x/text/language/display"

	"github.com/lightglitch/seekerr/v2/internal/cache"
	"github.com/lightglitch/seekerr/v2/internal/httpx"
	"github.com/lightglitch/seekerr/v2/internal/media"
)

// Client gets ratings. It remembers answers for a day, because free keys have a daily limit.
type Client struct {
	URL     string
	key     string
	http    *httpx.Client
	Cache   cache.Cache[*answer] // nil when not found
	refusal cache.Refusal
}

type answer struct {
	Year        int
	Runtime     int // of all episodes together, for series
	Language    string
	Description string
	Poster      string
	Genres      []struct{ Title string }
	Ratings     []rating
}

// rating is the score of one site. Value has the scale of the site and Score is from 0 to 100.
type rating struct {
	Source       string
	Value, Score float64
	Votes        float64
}

// New creates a client.
func New(key string, client *httpx.Client) *Client {
	return &Client{URL: "https://api.mdblist.com/", key: key, http: client}
}

// Enrich adds the ratings to an item. It returns media.ErrNotFound when MDBList does not have it.
func (c *Client) Enrich(ctx context.Context, item *media.Item) error {
	kind := "movie"
	if item.Type == media.Series {
		kind = "show"
	}
	var path string
	switch {
	case item.Imdb != "":
		path = "imdb/" + kind + "/" + item.Imdb
	case item.Tmdb != 0:
		path = "tmdb/" + kind + "/" + strconv.Itoa(item.Tmdb)
	case item.Tvdb != 0:
		path = "tvdb/" + kind + "/" + strconv.Itoa(item.Tvdb)
	default:
		return media.ErrNotFound
	}
	a, err := c.get(ctx, path)
	if err != nil {
		return err
	}
	if a == nil {
		return media.ErrNotFound
	}
	a.apply(item)
	return nil
}

func (c *Client) get(ctx context.Context, path string) (*answer, error) {
	if a, ok := c.Cache.Get(path); ok {
		return a, nil
	}
	if err := c.refusal.Err(); err != nil {
		return nil, err
	}
	a := &answer{}
	_, err := c.http.JSON(ctx, httpx.Request{URL: c.URL + path, Query: map[string]string{"apikey": c.key}}, a)
	switch {
	case httpx.IsStatus(err, 401, 403, 429):
		return nil, c.refusal.Set(fmt.Errorf("MDBList %w: %w", media.ErrRefused, err))
	case httpx.IsStatus(err, 404):
		a = nil
	case err != nil:
		return nil, err
	}
	c.Cache.Put(path, a)
	return a, nil
}

func (a *answer) apply(item *media.Item) {
	item.Year = cmp.Or(item.Year, a.Year)
	if item.Type == media.Movie && a.Runtime > 0 {
		item.Runtime = a.Runtime
	}
	if genres := a.genres(); len(genres) > 0 {
		item.Genre = genres
	}
	if languages := languages(a.Language); len(languages) > 0 {
		item.Language = languages
	}
	item.About.Overview = cmp.Or(item.About.Overview, a.Description)
	if item.About.Poster == "" && strings.HasPrefix(a.Poster, "https://image.tmdb.org/") {
		item.About.Poster = a.Poster
	}
	for _, r := range a.Ratings {
		r.apply(item)
	}
	item.CountRatings = item.Ratings.Critics()
}

// omdbGenres has the names that OMDb gives to genres. Rules can use both.
var omdbGenres = map[string]string{
	"Science Fiction": "Sci-Fi", "Film Noir": "Film-Noir", "Game Show": "Game-Show",
	"Reality": "Reality-TV", "Reality TV": "Reality-TV", "Talk": "Talk-Show", "Talk Show": "Talk-Show",
}

func (a *answer) genres() []string {
	var names []string
	for _, genre := range a.Genres {
		for _, name := range []string{genre.Title, omdbGenres[genre.Title]} {
			if name != "" && !slices.Contains(names, name) {
				names = append(names, name)
			}
		}
	}
	return names
}

// languages turns the code of the original language into the names that OMDb uses.
func languages(code string) []string {
	switch code {
	case "", "xx", "und": // without dialogue, or not known
		return nil
	case "zh":
		return []string{"Chinese", "Mandarin"}
	case "cn": // only TMDB has this code
		return []string{"Chinese", "Cantonese"}
	case "no", "nb", "nn":
		return []string{"Norwegian"}
	}
	tag, err := language.Parse(code)
	if err != nil {
		return nil
	}
	if name := display.English.Languages().Name(tag); name != "" {
		return []string{name}
	}
	return nil
}

func (r rating) apply(item *media.Item) {
	if r.Score <= 0 {
		return
	}
	to := &item.Ratings
	switch r.Source {
	case "imdb":
		to.Imdb = r.Score / 10
		item.ImdbVotes = int(r.Votes)
	case "metacritic":
		to.Metacritic = int(r.Score)
	case "tomatoes":
		to.RottenTomatoes = int(r.Score)
	case "trakt":
		to.Trakt = int(r.Score)
	case "letterboxd":
		to.Letterboxd = r.Score / 20
		if r.Value > 0 && r.Value <= 5 { // more exact
			to.Letterboxd = r.Value
		}
	}
}
