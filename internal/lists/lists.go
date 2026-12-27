// Package lists reads movies and series from list sites. Each site has its own file.
package lists

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/lightglitch/seekerr/v2/internal/anilist"
	"github.com/lightglitch/seekerr/v2/internal/httpx"
	"github.com/lightglitch/seekerr/v2/internal/media"
)

// List is a list to read.
type List struct {
	Name  string
	Type  string // a key of the source table below
	URL   string
	Media []media.Type
	Limit int    // most items per media type
	Anime bool   // look for the titles of a feed in AniList
	Dir   string // folder of the configuration file, for relative paths
}

// source reads one kind of list.
type source interface {
	// check finds mistakes without using the network.
	check(List) error
	// read passes items to add until it returns false.
	read(ctx context.Context, list List, add func(media.Item) bool) error
}

// Reader reads every kind of list.
type Reader struct{ sources map[string]source }

// Keys has the API keys that some sites need.
type Keys struct{ Trakt, Tmdb string }

// NewReader creates a reader.
func NewReader(keys Keys, client *httpx.Client, anime *anilist.Client) *Reader {
	return &Reader{map[string]source{
		"anilist":    &aniList{anime},
		"imdb":       &imdb{client},
		"letterboxd": newLetterboxd(client),
		"mdblist":    &mdblist{"https://mdblist.com", client},
		"rss":        &rss{client, anime},
		"tmdb":       &tmdb{"https://api.themoviedb.org/3/", keys.Tmdb, client},
		"trakt":      &trakt{"https://api.trakt.tv/", keys.Trakt, client},
	}}
}

// Test makes one small call to a site, to see if it works and accepts the key.
func (r *Reader) Test(ctx context.Context, site string) error {
	if site == "anilist" {
		return r.sources[site].(*aniList).client.Test(ctx) // reading a list also downloads the big table of IDs
	}
	items, err := r.Read(ctx, List{Name: "test", Type: site, URL: site + "://trending", Media: []media.Type{media.Movie}, Limit: 1})
	if err == nil && len(items) == 0 {
		err = errors.New("the list of popular titles is empty")
	}
	return err
}

// UseServer replaces the servers of the sites that Test knows, for tests.
func (r *Reader) UseServer(url string) {
	r.sources["anilist"].(*aniList).client.URL = url + "/anilist"
	r.sources["tmdb"].(*tmdb).url = url + "/tmdb/"
	r.sources["trakt"].(*trakt).url = url + "/trakt/"
}

// Check finds mistakes in the settings of a list.
func (r *Reader) Check(list List) error {
	s, ok := r.sources[strings.ToLower(list.Type)]
	if !ok {
		return fmt.Errorf("type is %q, but must be one of: %s", list.Type, strings.Join(slices.Sorted(maps.Keys(r.sources)), ", "))
	}
	if list.Anime && !strings.EqualFold(list.Type, "rss") {
		return errors.New("anime is only for lists of type rss")
	}
	return s.check(list)
}

// Read returns the items of a list with the wanted media types, up to the limit of each.
func (r *Reader) Read(ctx context.Context, list List) ([]media.Item, error) {
	if err := r.Check(list); err != nil {
		return nil, err
	}
	var items []media.Item
	room := map[media.Type]int{}
	for _, t := range list.Media {
		room[t] = list.Limit
	}
	seen := map[media.Type]media.Index{media.Movie: {}, media.Series: {}}
	err := r.sources[strings.ToLower(list.Type)].read(ctx, list, func(item media.Item) bool {
		if room[item.Type] > 0 && !seen[item.Type].Has(item) {
			seen[item.Type].Add(item)
			room[item.Type]--
			items = append(items, item)
		}
		return room[media.Movie]+room[media.Series] > 0
	})
	return items, err
}

func atoi(s string) int {
	n := 0
	_, _ = fmt.Sscanf(s, "%d", &n)
	return n
}
