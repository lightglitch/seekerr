// Package omdb gets ratings from https://www.omdbapi.com.
package omdb

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/lightglitch/seekerr/v2/internal/httpx"
	"github.com/lightglitch/seekerr/v2/internal/media"
)

// ErrRefused means that the key is wrong or its daily limit was reached, so more calls are pointless.
var ErrRefused = errors.New("OMDb refused the request")

// Client gets ratings. It remembers answers for a day, because free keys have a daily limit.
type Client struct {
	URL   string
	key   string
	http  *httpx.Client
	cache map[string]cached
}

type cached struct {
	answer  *answer // nil when not found
	expires time.Time
}

// New creates a client.
func New(key string, client *httpx.Client) *Client {
	return &Client{URL: "https://www.omdbapi.com/", key: key, http: client, cache: map[string]cached{}}
}

type answer struct {
	Year, Runtime, Genre, Language, Response, Error string

	ImdbVotes    string
	ImdbID       string
	TotalSeasons string
	Ratings      []struct{ Source, Value string }
}

// Enrich adds the ratings to an item, found by IMDb ID or else by title and year. It returns
// media.ErrNotFound when OMDb does not have it.
func (c *Client) Enrich(ctx context.Context, item *media.Item) error {
	query := map[string]string{"type": string(item.Type)}
	if item.Imdb != "" {
		query["i"] = item.Imdb
	} else {
		query["t"] = item.Title
		if item.Year != 0 {
			query["y"] = strconv.Itoa(item.Year)
		}
	}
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
	if hit, ok := c.cache[key]; ok && time.Now().Before(hit.expires) {
		return hit.answer, nil
	}
	query["apikey"] = c.key

	a := &answer{}
	_, err := c.http.JSON(ctx, httpx.Request{URL: c.URL, Query: query}, a)
	if httpx.IsStatus(err, 401, 403) {
		var status *httpx.StatusError
		errors.As(err, &status)
		_ = json.Unmarshal(status.Body, a)
		return nil, fmt.Errorf("%w: %s", ErrRefused, a.Error)
	}
	if err != nil {
		return nil, err
	}
	if a.Response == "False" {
		message := strings.ToLower(a.Error)
		switch {
		case strings.Contains(message, "limit"), strings.Contains(message, "api key"):
			return nil, fmt.Errorf("%w: %s", ErrRefused, a.Error)
		case strings.Contains(message, "not found"), strings.Contains(message, "incorrect imdb id"):
			a = nil
		default:
			return nil, fmt.Errorf("OMDb: %s", a.Error)
		}
	}
	c.cache[key] = cached{a, time.Now().Add(24 * time.Hour)}
	return a, nil
}

func (a *answer) apply(item *media.Item) {
	if item.Imdb == "" {
		item.Imdb = a.ImdbID
	}
	if item.Year == 0 && len(a.Year) >= 4 { // series have "2008–2013"
		item.Year = number(a.Year[:4])
	}
	item.ImdbVotes = number(a.ImdbVotes)
	item.Runtime = number(strings.TrimSuffix(a.Runtime, " min"))
	item.Genre, item.Language = split(a.Genre), split(a.Language)
	if item.Seasons == 0 {
		item.Seasons = number(a.TotalSeasons)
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
