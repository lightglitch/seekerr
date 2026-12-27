// Package mdblist gets ratings from https://mdblist.com, which has the ones of many sites.
package mdblist

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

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

// maxBatch is how many titles MDBList accepts in a call.
const maxBatch = 200

// address returns the best ID of an item, and the part of the API that it belongs to.
func address(item media.Item) (group, id string) {
	kind := "movie"
	if item.Type == media.Series {
		kind = "show"
	}
	switch {
	case item.Imdb != "":
		return "imdb/" + kind + "/", item.Imdb
	case item.Tmdb != 0:
		return "tmdb/" + kind + "/", strconv.Itoa(item.Tmdb)
	case item.Tvdb != 0:
		return "tvdb/" + kind + "/", strconv.Itoa(item.Tvdb)
	}
	return "", ""
}

// Prepare gets the ratings of many items with few calls, because MDBList has a daily limit and also
// refuses many calls in a short time. Enrich then has them.
func (c *Client) Prepare(ctx context.Context, items []media.Item) error {
	wanted := map[string][]string{} // IDs by group
	for _, item := range items {
		group, id := address(item)
		if _, known := c.Cache.Get(group + id); id != "" && !known && !slices.Contains(wanted[group], id) {
			wanted[group] = append(wanted[group], id)
		}
	}
	for _, group := range slices.Sorted(maps.Keys(wanted)) {
		for ids := range slices.Chunk(wanted[group], maxBatch) {
			if err := c.batch(ctx, group, ids); err != nil {
				return err
			}
		}
	}
	return nil
}

func (c *Client) batch(ctx context.Context, group string, ids []string) error {
	if err := c.refusal.Err(); err != nil {
		return err
	}
	var body struct {
		IDs []any `json:"ids"`
	}
	for _, id := range ids {
		if number, err := strconv.Atoi(id); err == nil {
			body.IDs = append(body.IDs, number)
		} else {
			body.IDs = append(body.IDs, id)
		}
	}
	var answers []struct {
		answer
		IDs struct {
			Imdb       string
			Tmdb, Tvdb int
		}
	}
	request := httpx.Request{Method: http.MethodPost, URL: c.URL + group, Query: map[string]string{"apikey": c.key}, Body: body}
	if _, err := c.http.JSON(ctx, request, &answers); err != nil {
		return c.check(err)
	}
	found := map[string]*answer{}
	kind := strings.SplitN(group, "/", 2)[1]
	for _, a := range answers {
		for _, path := range []string{"imdb/" + kind + a.IDs.Imdb, "tmdb/" + kind + strconv.Itoa(a.IDs.Tmdb), "tvdb/" + kind + strconv.Itoa(a.IDs.Tvdb)} {
			found[path] = &a.answer
		}
		// Radarr or Sonarr can add this ID to the item, which then has the first place.
		if a.IDs.Imdb != "" {
			c.Cache.Put("imdb/"+kind+a.IDs.Imdb, &a.answer)
		}
	}
	for _, id := range ids {
		// Enrich asks for the missing ones again, because only a 404 says that MDBList does not know a title.
		if a := found[group+id]; a != nil {
			c.Cache.Put(group+id, a)
		}
	}
	return nil
}

// check finds out if MDBList refused, and for how long.
func (c *Client) check(err error) error {
	var status *httpx.StatusError
	switch {
	case !httpx.IsStatus(err, 401, 403, 429) || !errors.As(err, &status):
		return err
	case status.Code != 429:
		return c.refusal.Set(fmt.Errorf("MDBList %w: %w", media.ErrRefused, err), cache.Pause)
	case strings.Contains(strings.ToLower(string(status.Body)), "daily"):
		return c.refusal.Set(fmt.Errorf("MDBList %w: its daily limit is reached", media.ErrRefused), cache.Pause)
	}
	wait := min(max(status.RetryAfter, time.Minute), 5*time.Minute)
	return c.refusal.Set(fmt.Errorf("MDBList %w: too many calls in a short time", media.ErrRefused), wait)
}

// Enrich adds the ratings to an item. It returns media.ErrNotFound when MDBList does not have it.
func (c *Client) Enrich(ctx context.Context, item *media.Item) error {
	group, id := address(*item)
	if id == "" {
		return media.ErrNotFound
	}
	a, err := c.get(ctx, group+id)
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
	case httpx.IsStatus(err, 404):
		a = nil
	case err != nil:
		return nil, c.check(err)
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
