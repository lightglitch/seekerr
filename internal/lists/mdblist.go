package lists

import (
	"context"
	"errors"
	"regexp"
	"strconv"

	"github.com/lightglitch/seekerr/v2/internal/httpx"
	"github.com/lightglitch/seekerr/v2/internal/media"
)

// mdblist reads public lists from https://mdblist.com, which need no API key.
type mdblist struct {
	url  string
	http *httpx.Client
}

var mdblistURL = regexp.MustCompile(`^https?://(?:www\.)?mdblist\.com(/lists/[^/?#]+/[^/?#]+)`)

func (s *mdblist) check(list List) error {
	if !mdblistURL.MatchString(list.URL) {
		return errors.New("url must look like https://mdblist.com/lists/user/list-name")
	}
	return nil
}

func (s *mdblist) read(ctx context.Context, list List, add func(media.Item) bool) error {
	const size = 500
	path := mdblistURL.FindStringSubmatch(list.URL)[1]
	for offset := 0; offset < 20*size; offset += size {
		var entries []struct {
			ID          int // of TMDB
			TvdbID      int
			ImdbID      string `json:"imdb_id"`
			Title       string
			MediaType   string
			ReleaseYear int `json:"release_year"`
		}
		_, err := s.http.JSON(ctx, httpx.Request{
			URL:   s.url + path + "/json",
			Query: map[string]string{"limit": strconv.Itoa(size), "offset": strconv.Itoa(offset)},
		}, &entries)
		if err != nil {
			return err
		}
		for _, e := range entries {
			item := media.Item{Type: media.Movie, Title: e.Title, Year: e.ReleaseYear, Imdb: e.ImdbID, Tmdb: e.ID}
			if e.MediaType == "show" {
				item.Type, item.Tvdb = media.Series, e.TvdbID
			}
			if !add(item) {
				return nil
			}
		}
		if len(entries) < size {
			return nil
		}
	}
	return nil
}
