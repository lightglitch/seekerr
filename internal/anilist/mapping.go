package anilist

import (
	"context"
	"fmt"
	"time"

	"github.com/lightglitch/seekerr/v2/internal/httpx"
	"github.com/lightglitch/seekerr/v2/internal/media"
)

// mapping connects the IDs of AniList to the ones of other sites.
type mapping struct {
	byID    map[int]link
	series  map[int]int // TVDB ID to the first season
	movies  map[string]int
	err     error
	expires time.Time
}

// link is an entry of the mapping.
type link struct {
	Type      string
	AnilistID int      `json:"anilist_id"`
	TvdbID    int      `json:"tvdb_id"`
	ImdbID    []string `json:"imdb_id"`
	TmdbID    struct {
		Movie []int
	} `json:"themoviedb_id"`
	// Season is missing when TheTVDB numbers all episodes together. Season 0 has the specials.
	Season struct{ Tvdb *int }
	Offset struct{ Tvdb int } `json:"episode_offset"`
}

// first tells if a link is the start of a series.
func (l link) first() bool {
	return (l.Season.Tvdb == nil || *l.Season.Tvdb == 1) && l.Offset.Tvdb == 0
}

func (l link) special() bool { return l.Season.Tvdb != nil && *l.Season.Tvdb == 0 }

// mapping downloads the IDs once a day. When that fails, the old ones are still good.
func (c *Client) mapping(ctx context.Context) (*mapping, error) {
	if c.ids != nil && time.Now().Before(c.ids.expires) {
		return c.ids, c.ids.err
	}
	var links []link
	_, err := c.http.JSON(ctx, httpx.Request{URL: c.MapURL}, &links)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if err == nil && len(links) == 0 {
		err = fmt.Errorf("the list is empty")
	}
	if err != nil {
		if c.ids == nil {
			c.ids = &mapping{}
		}
		if c.ids.byID == nil {
			c.ids.err = fmt.Errorf("reading the IDs of anime: %w", err)
		}
		c.ids.expires = time.Now().Add(10 * time.Minute) // not again for every item
		return c.ids, c.ids.err
	}
	c.ids = newMapping(links)
	return c.ids, nil
}

func newMapping(links []link) *mapping {
	m := &mapping{byID: map[int]link{}, series: map[int]int{}, movies: map[string]int{}, expires: time.Now().Add(24 * time.Hour)}
	starts := map[int][]link{}
	for _, l := range links {
		if l.AnilistID == 0 {
			continue
		}
		m.byID[l.AnilistID] = l
		switch {
		case l.Type == "MOVIE":
			for _, key := range l.movieKeys() {
				m.movies[key] = l.AnilistID
			}
		case (l.Type == "TV" || l.Type == "ONA") && l.TvdbID != 0 && l.first():
			starts[l.TvdbID] = append(starts[l.TvdbID], l)
		}
	}
	for tvdb, found := range starts {
		if len(found) == 1 { // choosing one of several would be a guess
			m.series[tvdb] = found[0].AnilistID
		}
	}
	return m
}

// movieKeys is empty when an entry has several movies, because then the IDs are not clear.
func (l link) movieKeys() (keys []string) {
	if len(l.ImdbID) == 1 {
		keys = append(keys, l.ImdbID[0])
	}
	if len(l.TmdbID.Movie) == 1 {
		keys = append(keys, fmt.Sprint(l.TmdbID.Movie[0]))
	}
	return keys
}

// identify adds the IDs to an item of AniList.
func (m *mapping) identify(id int, item *media.Item) {
	l, ok := m.byID[id]
	switch {
	case !ok:
	case item.Type == media.Movie && l.Type == "MOVIE":
		if len(l.ImdbID) == 1 {
			item.Imdb = l.ImdbID[0]
		}
		if len(l.TmdbID.Movie) == 1 {
			item.Tmdb = l.TmdbID.Movie[0]
		}
	case item.Type == media.Series && l.TvdbID != 0 && !l.special():
		item.Tvdb = l.TvdbID
		if !l.first() {
			item.Year = 0 // it is the year of a later season, Sonarr knows the first one
		}
	}
}

// find returns the ID of AniList, or 0.
func (m *mapping) find(item media.Item) int {
	if item.Type == media.Series {
		return m.series[item.Tvdb]
	}
	if id := m.movies[item.Imdb]; id != 0 {
		return id
	}
	return m.movies[fmt.Sprint(item.Tmdb)]
}
