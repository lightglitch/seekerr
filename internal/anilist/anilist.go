// Package anilist gets anime and their scores from https://anilist.co. It needs no key.
//
// AniList has its own IDs, and an entry for each season. The mapping of
// https://github.com/Fribb/anime-lists tells which series or movie they belong to.
package anilist

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/lightglitch/seekerr/v2/internal/httpx"
	"github.com/lightglitch/seekerr/v2/internal/media"
)

// Client calls AniList. It remembers scores for a day.
type Client struct {
	URL    string
	MapURL string
	Pause  time.Duration // between calls, because AniList allows 30 per minute

	http   *httpx.Client
	last   time.Time
	ids    *mapping
	scores map[int]score
	titles map[string]found
}

type score struct {
	value   int
	expires time.Time
}

// New creates a client.
func New(client *httpx.Client) *Client {
	return &Client{
		URL:    "https://graphql.anilist.co",
		MapURL: "https://raw.githubusercontent.com/Fribb/anime-lists/master/anime-list-mini.json",
		Pause:  2100 * time.Millisecond,
		http:   client, scores: map[int]score{}, titles: map[string]found{},
	}
}

// entry is a season or movie.
type entry struct {
	ID           int
	Title        struct{ Romaji, English string }
	Format       string
	StartDate    struct{ Year int }
	AverageScore int
	IsAdult      bool
	Synonyms     []string
}

const fields = "id title{romaji english} format startDate{year} averageScore isAdult"

var formats = map[media.Type][]string{media.Series: {"TV", "TV_SHORT", "ONA"}, media.Movie: {"MOVIE"}}

func (c *Client) query(ctx context.Context, query string, variables map[string]any, out any) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(time.Until(c.last.Add(c.Pause))):
	}
	answer := struct{ Data any }{out}
	_, err := c.http.JSON(ctx, httpx.Request{Method: "POST", URL: c.URL, Body: map[string]any{"query": query, "variables": variables}}, &answer)
	c.last = time.Now()
	return err
}

// Charts are the names that Chart accepts.
var Charts = []string{"airing", "popular", "top_rated", "trending"}

// Chart passes up to limit entries of a chart to add, until it returns false.
func (c *Client) Chart(ctx context.Context, name string, t media.Type, limit int, add func(media.Item) bool) error {
	variables := map[string]any{"formats": formats[t]}
	switch name {
	case "airing":
		variables["sort"], variables["status"] = "POPULARITY_DESC", "RELEASING"
	case "popular":
		variables["sort"] = "POPULARITY_DESC"
	case "top_rated":
		variables["sort"] = "SCORE_DESC"
	default:
		variables["sort"] = "TRENDING_DESC"
	}
	count := 0
	for page := 1; ; page++ {
		variables["page"] = page
		var answer struct {
			Page struct {
				PageInfo struct{ HasNextPage bool }
				Media    []entry
			}
		}
		err := c.query(ctx, `query($page:Int,$sort:[MediaSort],$formats:[MediaFormat],$status:MediaStatus){
			Page(page:$page,perPage:50){pageInfo{hasNextPage} media(type:ANIME,isAdult:false,sort:$sort,format_in:$formats,status:$status){`+fields+`}}}`, variables, &answer)
		if err != nil {
			return err
		}
		for _, e := range answer.Page.Media {
			item, err := c.item(ctx, e)
			if err != nil {
				return err
			}
			count++
			if !add(item) || count == limit {
				return nil
			}
		}
		if !answer.Page.PageInfo.HasNextPage || len(answer.Page.Media) == 0 {
			return nil
		}
	}
}

// Statuses are the lists that every user has, by the name in the address.
var Statuses = map[string]string{
	"planning": "PLANNING", "watching": "CURRENT", "completed": "COMPLETED", "rewatching": "REPEATING", "paused": "PAUSED", "dropped": "DROPPED",
}

// User passes a list of a user to add, newest first, until it returns false.
func (c *Client) User(ctx context.Context, user, status string, add func(media.Item) bool) error {
	for chunk := 1; ; chunk++ {
		var answer struct {
			MediaListCollection struct {
				HasNextChunk bool
				Lists        []struct{ Entries []struct{ Media entry } }
			}
		}
		err := c.query(ctx, `query($user:String,$status:MediaListStatus,$chunk:Int){
			MediaListCollection(userName:$user,type:ANIME,status:$status,sort:ADDED_TIME_DESC,chunk:$chunk,perChunk:500){
			hasNextChunk lists{entries{media{`+fields+`}}}}}`, map[string]any{"user": user, "status": status, "chunk": chunk}, &answer)
		if httpx.IsStatus(err, 404) {
			return fmt.Errorf("AniList has no user %q, or the profile is private", user)
		}
		if err != nil {
			return err
		}
		for _, list := range answer.MediaListCollection.Lists {
			for _, e := range list.Entries {
				if e.Media.IsAdult || kind(e.Media.Format) == "" {
					continue
				}
				item, err := c.item(ctx, e.Media)
				if err != nil {
					return err
				}
				if !add(item) {
					return nil
				}
			}
		}
		if !answer.MediaListCollection.HasNextChunk {
			return nil
		}
	}
}

// kind is empty for specials, music videos and so on.
func kind(format string) media.Type {
	for t, names := range formats {
		if strings.Contains(" "+strings.Join(names, " ")+" ", " "+format+" ") && format != "" {
			return t
		}
	}
	return ""
}

func (c *Client) item(ctx context.Context, e entry) (media.Item, error) {
	ids, err := c.mapping(ctx)
	if err != nil {
		return media.Item{}, err
	}
	item := media.Item{Type: kind(e.Format), Title: e.Title.English, OtherTitle: e.Title.Romaji, Year: e.StartDate.Year}
	if item.Title == "" {
		item.Title, item.OtherTitle = e.Title.Romaji, ""
	}
	item.Ratings.Anilist = e.AverageScore
	ids.identify(e.ID, &item)
	return item, nil
}

// Enrich adds the score to an anime. The one of a series is for its first season, unless the item
// comes from a list of AniList. It returns media.ErrNotFound for everything else.
func (c *Client) Enrich(ctx context.Context, item *media.Item) error {
	if item.Ratings.Anilist != 0 {
		return nil
	}
	ids, err := c.mapping(ctx)
	if err != nil {
		return err
	}
	id := ids.find(*item)
	if id == 0 {
		return media.ErrNotFound
	}
	hit, ok := c.scores[id]
	if !ok || time.Now().After(hit.expires) {
		var answer struct{ Page struct{ Media []entry } }
		if err := c.query(ctx, "query($id:Int){Page(perPage:1){media(id:$id){"+fields+"}}}", map[string]any{"id": id}, &answer); err != nil {
			return err
		}
		hit = score{expires: time.Now().Add(24 * time.Hour)}
		if len(answer.Page.Media) > 0 {
			hit.value = answer.Page.Media[0].AverageScore
		}
		c.scores[id] = hit
	}
	item.Ratings.Anilist = hit.value
	return nil
}
