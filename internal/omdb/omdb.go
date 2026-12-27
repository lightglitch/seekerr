// Package omdb gets ratings from https://www.omdbapi.com.
package omdb

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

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

// New creates a client.
func New(key string, client *httpx.Client) *Client {
	return &Client{URL: "https://www.omdbapi.com/", key: key, http: client}
}

type answer struct {
	Year, Runtime, Genre, Language, Plot, Poster, Response, Error string

	ImdbVotes    string
	TotalSeasons string
	Ratings      []struct{ Source, Value string }
}

// Enrich adds the ratings to an item. It returns media.ErrNotFound when OMDb does not have it, or
// when the item has no IMDb ID: searching by title often finds something else with a similar name.
func (c *Client) Enrich(ctx context.Context, item *media.Item) error {
	if item.Imdb == "" {
		return media.ErrNotFound
	}
	query := map[string]string{"type": item.Type, "i": item.Imdb}
	a, err := c.get(ctx, query)
	if err != nil {
		return err
	}
	if a == nil {
		return media.ErrNotFound
	}
	a.apply(item)
	return nil
}

func (c *Client) get(ctx context.Context, query map[string]string) (*answer, error) {
	key := fmt.Sprint(query) // maps print in order
	if a, ok := c.Cache.Get(key); ok {
		return a, nil
	}
	if err := c.refusal.Err(); err != nil {
		return nil, err
	}
	query["apikey"] = c.key

	a := &answer{}
	_, err := c.http.JSON(ctx, httpx.Request{URL: c.URL, Query: query}, a)
	if httpx.IsStatus(err, 401, 403) {
		var status *httpx.StatusError
		errors.As(err, &status)
		_ = json.Unmarshal(status.Body, a)
		return nil, c.refusal.Set(fmt.Errorf("OMDb %w: %s", media.ErrRefused, a.Error), cache.Pause)
	}
	if err != nil {
		return nil, err
	}
	if a.Response == "False" {
		message := strings.ToLower(a.Error)
		switch {
		case strings.Contains(message, "limit"), strings.Contains(message, "api key"):
			return nil, c.refusal.Set(fmt.Errorf("OMDb %w: %s", media.ErrRefused, a.Error), cache.Pause)
		case strings.Contains(message, "not found"), strings.Contains(message, "incorrect imdb id"):
			a = nil
		default:
			return nil, fmt.Errorf("OMDb: %s", a.Error)
		}
	}
	c.Cache.Put(key, a)
	return a, nil
}

func (a *answer) apply(item *media.Item) {
	if item.Year == 0 && len(a.Year) >= 4 { // series have "2008–2013"
		item.Year = number(a.Year[:4])
	}
	item.ImdbVotes = number(a.ImdbVotes)
	if runtime := number(strings.TrimSuffix(a.Runtime, " min")); runtime > 0 {
		item.Runtime = runtime
	}
	item.Genre, item.Language = split(a.Genre), split(a.Language)
	if item.Seasons == 0 {
		item.Seasons = number(a.TotalSeasons)
	}
	if item.About.Overview == "" && a.Plot != "N/A" {
		item.About.Overview = a.Plot
	}
	if item.About.Poster == "" && strings.HasPrefix(a.Poster, "https://") {
		item.About.Poster = a.Poster
	}
	item.CountRatings = len(a.Ratings)
	for _, rating := range a.Ratings {
		value, _, _ := strings.Cut(strings.TrimSuffix(rating.Value, "%"), "/")
		switch rating.Source {
		case "Internet Movie Database":
			item.Ratings.Imdb, _ = strconv.ParseFloat(value, 64)
		case "Metacritic":
			item.Ratings.Metacritic = number(value)
		case "Rotten Tomatoes":
			item.Ratings.RottenTomatoes = number(value)
		}
	}
}

// number reads "1,234". Unknown values are "N/A", which gives 0.
func number(s string) int {
	n, _ := strconv.Atoi(strings.ReplaceAll(s, ",", ""))
	return n
}

func split(s string) []string {
	if s == "" || s == "N/A" {
		return nil
	}
	return strings.Split(s, ", ")
}
