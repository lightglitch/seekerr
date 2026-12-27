package lists

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/lightglitch/seekerr/v2/internal/httpx"
	"github.com/lightglitch/seekerr/v2/internal/media"
)

// tmdb reads charts and public lists from https://www.themoviedb.org. The key can be an API key or
// a read access token.
type tmdb struct {
	url, key string
	http     *httpx.Client
}

var (
	tmdbURL    = regexp.MustCompile(`^https?://(?:www\.)?themoviedb\.org/(list/\d+)`)
	tmdbCharts = map[media.Type]map[string]string{
		media.Movie: {
			"trending": "trending/movie/week", "popular": "movie/popular", "top_rated": "movie/top_rated",
			"now_playing": "movie/now_playing", "upcoming": "movie/upcoming",
		},
		media.Series: {
			"trending": "trending/tv/week", "popular": "tv/popular", "top_rated": "tv/top_rated",
			"on_the_air": "tv/on_the_air", "airing_today": "tv/airing_today",
		},
	}
)

func (s *tmdb) check(list List) error {
	if s.key == "" {
		return errors.New("services.tmdb.apiKey is missing, get a free key at https://www.themoviedb.org/settings/api")
	}
	if tmdbURL.MatchString(list.URL) {
		return nil
	}
	chart, ok := strings.CutPrefix(list.URL, "tmdb://")
	if !ok {
		return errors.New("url must look like tmdb://trending or https://www.themoviedb.org/list/123")
	}
	for _, t := range list.Media {
		if tmdbCharts[t][chart] == "" {
			return fmt.Errorf("TMDB has no %s chart %q, only: %s", t, chart, strings.Join(slices.Sorted(maps.Keys(tmdbCharts[t])), ", "))
		}
	}
	return nil
}

func (s *tmdb) read(ctx context.Context, list List, add func(media.Item) bool) error {
	if m := tmdbURL.FindStringSubmatch(list.URL); m != nil {
		return s.pages(ctx, m[1], "", 0, add)
	}
	for _, t := range list.Media {
		if err := s.pages(ctx, tmdbCharts[t][strings.TrimPrefix(list.URL, "tmdb://")], t, list.Limit, add); err != nil {
			return err
		}
	}
	return nil
}

// pages reads up to limit entries, or everything when limit is 0. The type is empty for lists with both.
func (s *tmdb) pages(ctx context.Context, path string, t media.Type, limit int, add func(media.Item) bool) error {
	request := httpx.Request{URL: s.url + path, Query: map[string]string{"api_key": s.key}}
	if strings.HasPrefix(s.key, "eyJ") { // a token
		request.Query, request.Headers = map[string]string{}, map[string]string{"Authorization": "Bearer " + s.key}
	}
	count := 0
	for page := 1; page <= 50; page++ {
		request.Query["page"] = strconv.Itoa(page)
		type entry struct {
			ID           int
			MediaType    string `json:"media_type"`
			Title, Name  string
			ReleaseDate  string `json:"release_date"`
			FirstAirDate string `json:"first_air_date"`
		}
		var result struct {
			Results, Items []entry // charts use the first name, lists the second
			TotalPages     int     `json:"total_pages"`
		}
		if _, err := s.http.JSON(ctx, request, &result); err != nil {
			if httpx.IsStatus(err, 401) {
				return errors.New("TMDB rejected the API key")
			}
			return err
		}
		for _, e := range append(result.Results, result.Items...) {
			item := media.Item{Type: media.Movie, Title: e.Title, Year: atoi(e.ReleaseDate), Tmdb: e.ID}
			if t == media.Series || (t == "" && e.MediaType == "tv") {
				item.Type, item.Title, item.Year = media.Series, e.Name, atoi(e.FirstAirDate)
			}
			count++
			if !add(item) || count == limit {
				return nil
			}
		}
		if page >= result.TotalPages {
			break
		}
	}
	return nil
}
