package lists

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"

	"github.com/mmcdole/gofeed"

	"github.com/lightglitch/seekerr/v2/guessit"
	"github.com/lightglitch/seekerr/v2/internal/anilist"
	"github.com/lightglitch/seekerr/v2/internal/httpx"
	"github.com/lightglitch/seekerr/v2/internal/media"
)

// rss reads feeds of release names or titles.
type rss struct {
	http  *httpx.Client
	anime *anilist.Client
}

func (s *rss) check(list List) error {
	if !isWeb(list.URL) {
		return errors.New("url must start with http:// or https://")
	}
	return nil
}

func (s *rss) read(ctx context.Context, list List, add func(media.Item) bool) error {
	// Private feeds have a key in the address.
	_, body, err := s.http.Do(ctx, httpx.Request{URL: list.URL, Secret: true})
	if err != nil {
		return err
	}
	feed, err := gofeed.NewParser().Parse(bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("reading the feed: %w", err)
	}
	onlySeries := len(list.Media) == 1 && list.Media[0] == media.Series
	for _, entry := range feed.Items {
		guess := guessit.Parse(entry.Title)
		if guess.Title == "" {
			continue
		}
		item := media.Item{Type: media.Movie, Title: cmp.Or(guess.FullTitle, guess.Title), OtherTitle: guess.OtherTitle, Year: guess.Year}
		// A name without an episode looks like a movie, but a list of series knows better.
		if guess.Type == guessit.Episode || onlySeries {
			item.Type = media.Series
		}
		if list.Anime {
			if err := s.anime.Identify(ctx, &item); err != nil {
				return fmt.Errorf("looking for %s in AniList: %w", item, err)
			}
		}
		if !add(item) {
			return nil
		}
	}
	return nil
}
