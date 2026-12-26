package lists

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/lightglitch/seekerr/v2/internal/httpx"
	"github.com/lightglitch/seekerr/v2/internal/media"
)

// trakt reads charts, watchlists and public lists from https://trakt.tv. The key is a client ID.
type trakt struct {
	url, key string
	http     *httpx.Client
}

var (
	traktURL   = regexp.MustCompile(`^https?://(?:www\.|app\.)?trakt\.tv/(users/[^/?#]+)/(?:(lists/[^/?#]+)|(watchlist))`)
	traktKinds = map[media.Type]string{media.Movie: "movies", media.Series: "shows"}
)

// path returns the API path of a list for a media type.
func (s *trakt) path(url string, t media.Type) (string, error) {
	kind := traktKinds[t]
	if m := traktURL.FindStringSubmatch(url); m != nil {
		if m[3] != "" {
			return m[1] + "/watchlist/" + kind, nil
		}
		return m[1] + "/" + m[2] + "/items/" + kind, nil
	}
	chart, ok := strings.CutPrefix(url, "trakt://")
	if !ok || chart == "" {
		return "", errors.New("url must look like trakt://trending or https://trakt.tv/users/name/lists/list-name")
	}
	// Version 1 had the kind in the address: trakt://movies/trending.
	if prefix, _, _ := strings.Cut(chart, "/"); prefix == "movies" || prefix == "shows" {
		if prefix != kind {
			return "", fmt.Errorf("%s only has %s, change media to match", url, prefix)
		}
		return chart, nil
	}
	return kind + "/" + chart, nil
}

func (s *trakt) check(list List) error {
	if s.key == "" {
		return errors.New("services.trakt.apiKey is missing, it is the client ID of a Trakt application")
	}
	for _, t := range list.Media {
		if _, err := s.path(list.URL, t); err != nil {
			return err
		}
	}
	return nil
}

type traktTitle struct {
	Title string
	Year  int
	IDs   struct {
		Imdb       string
		Tmdb, Tvdb int
	}
}

func (s *trakt) read(ctx context.Context, list List, add func(media.Item) bool) error {
	for _, t := range list.Media {
		path, err := s.path(list.URL, t)
		if err != nil {
			return err
		}
		if err := s.pages(ctx, path, t, list.Limit, add); err != nil {
			return err
		}
	}
	return nil
}

func (s *trakt) pages(ctx context.Context, path string, t media.Type, limit int, add func(media.Item) bool) error {
	count := 0
	for page := 1; page <= 50; page++ {
		// Most lists have the title inside "movie" or "show", but "popular" does not.
		var entries []struct {
			traktTitle
			Movie, Show *traktTitle
		}
		header, err := s.http.JSON(ctx, httpx.Request{
			URL:     s.url + path,
			Query:   map[string]string{"page": strconv.Itoa(page), "limit": "100"},
			Headers: map[string]string{"trakt-api-version": "2", "trakt-api-key": s.key},
		}, &entries)
		if err != nil {
			if httpx.IsStatus(err, 401, 403) {
				return fmt.Errorf("trakt refused access, check the API key and that the list is public: %w", err)
			}
			return err
		}
		for _, e := range entries {
			title := e.traktTitle
			if e.Movie != nil {
				title = *e.Movie
			} else if e.Show != nil {
				title = *e.Show
			}
			count++
			more := add(media.Item{Type: t, Title: title.Title, Year: title.Year, Imdb: title.IDs.Imdb, Tmdb: title.IDs.Tmdb, Tvdb: title.IDs.Tvdb})
			if !more || count == limit {
				return nil
			}
		}
		// Charts without pages, such as the box office, do not have this header.
		if len(entries) == 0 || page >= atoi(header.Get("X-Pagination-Page-Count")) {
			return nil
		}
	}
	return nil
}
