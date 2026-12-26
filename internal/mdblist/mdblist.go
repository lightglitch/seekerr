// Package mdblist gets the ratings of more sites from https://mdblist.com. It is optional.
package mdblist

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/lightglitch/seekerr/v2/internal/httpx"
	"github.com/lightglitch/seekerr/v2/internal/media"
)

// Client gets ratings. It remembers answers for a day, because free keys have a daily limit.
type Client struct {
	URL   string
	key   string
	http  *httpx.Client
	cache map[string]cached
}

type cached struct {
	ratings []rating // nil when not found
	expires time.Time
}

// rating is the score of one site. Value has the scale of the site and Score is from 0 to 100.
type rating struct {
	Source       string
	Value, Score float64
	Votes        float64
}

// New creates a client.
func New(key string, client *httpx.Client) *Client {
	return &Client{URL: "https://api.mdblist.com/", key: key, http: client, cache: map[string]cached{}}
}

// Enrich adds the Trakt and Letterboxd ratings to an item, and the other ones when they are
// missing. It returns media.ErrNotFound when MDBList does not have the item.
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
	ratings, err := c.get(ctx, path)
	if err != nil {
		return err
	}
	if ratings == nil {
		return media.ErrNotFound
	}
	for _, r := range ratings {
		r.apply(item)
	}
	return nil
}

func (c *Client) get(ctx context.Context, path string) ([]rating, error) {
	if hit, ok := c.cache[path]; ok && time.Now().Before(hit.expires) {
		return hit.ratings, nil
	}
	answer := struct{ Ratings []rating }{Ratings: []rating{}}
	_, err := c.http.JSON(ctx, httpx.Request{URL: c.URL + path, Query: map[string]string{"apikey": c.key}}, &answer)
	switch {
	case httpx.IsStatus(err, 401, 403, 429):
		return nil, fmt.Errorf("MDBList %w: %w", media.ErrRefused, err)
	case httpx.IsStatus(err, 404):
		answer.Ratings = nil
	case err != nil:
		return nil, err
	}
	c.cache[path] = cached{answer.Ratings, time.Now().Add(24 * time.Hour)}
	return answer.Ratings, nil
}

func (r rating) apply(item *media.Item) {
	to := &item.Ratings
	switch r.Source {
	case "trakt":
		to.Trakt = int(r.Score)
	case "letterboxd":
		to.Letterboxd = r.Score / 20
		if r.Value > 0 && r.Value <= 5 { // more exact
			to.Letterboxd = r.Value
		}
	case "imdb":
		if to.Imdb == 0 {
			to.Imdb = r.Score / 10
		}
		if item.ImdbVotes == 0 {
			item.ImdbVotes = int(r.Votes)
		}
	case "metacritic":
		if to.Metacritic == 0 {
			to.Metacritic = int(r.Score)
		}
	case "tomatoes":
		if to.RottenTomatoes == 0 {
			to.RottenTomatoes = int(r.Score)
		}
	}
}
