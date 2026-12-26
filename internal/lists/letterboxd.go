package lists

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/mmcdole/gofeed"

	"github.com/lightglitch/seekerr/v2/internal/httpx"
	"github.com/lightglitch/seekerr/v2/internal/media"
)

// letterboxd reads diaries from their public feed, and watchlists and lists from the website.
type letterboxd struct {
	url   string
	http  *httpx.Client
	pause time.Duration // between pages, to be polite
}

func newLetterboxd(client *httpx.Client) *letterboxd {
	return &letterboxd{"https://letterboxd.com/", client, time.Second}
}

var (
	letterboxdDiary = regexp.MustCompile(`^https?://(?:www\.)?letterboxd\.com/([^/?#]+)(?:/rss|/diary)?/?$`)
	letterboxdPages = regexp.MustCompile(`^https?://(?:www\.)?letterboxd\.com/([^/?#]+/(?:watchlist|list/[^/?#]+))/?$`)
	titleYear       = regexp.MustCompile(`^(.*) \((\d{4})\)$`)
)

func (s *letterboxd) check(list List) error {
	if len(list.Media) != 1 || list.Media[0] != media.Movie {
		return errors.New("letterboxd only has movies, set media to movie")
	}
	if !letterboxdDiary.MatchString(list.URL) && !letterboxdPages.MatchString(list.URL) {
		return errors.New("url must look like https://letterboxd.com/user/, .../user/watchlist/ or .../user/list/list-name/")
	}
	return nil
}

func (s *letterboxd) read(ctx context.Context, list List, add func(media.Item) bool) error {
	if m := letterboxdDiary.FindStringSubmatch(list.URL); m != nil {
		return s.diary(ctx, m[1], add)
	}
	return s.pages(ctx, letterboxdPages.FindStringSubmatch(list.URL)[1], add)
}

func (s *letterboxd) diary(ctx context.Context, user string, add func(media.Item) bool) error {
	_, body, err := s.http.Do(ctx, httpx.Request{URL: s.url + user + "/rss/"})
	if err != nil {
		return err
	}
	feed, err := gofeed.NewParser().Parse(bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("reading the feed: %w", err)
	}
	for _, entry := range feed.Items {
		value := func(space, name string) string {
			if found := entry.Extensions[space][name]; len(found) > 0 {
				return found[0].Value
			}
			return ""
		}
		id := atoi(value("tmdb", "movieId"))
		if id == 0 {
			continue // the feed also announces new lists
		}
		rating, _ := strconv.ParseFloat(value("letterboxd", "memberRating"), 64)
		item := media.Item{Type: media.Movie, Title: value("letterboxd", "filmTitle"), Year: atoi(value("letterboxd", "filmYear")), Tmdb: id, UserRating: rating}
		if !add(item) {
			return nil
		}
	}
	return nil
}

// pages reads the website, because there is no public API for lists. A redesign can break it.
func (s *letterboxd) pages(ctx context.Context, path string, add func(media.Item) bool) error {
	address := s.url + path + "/"
	for page := 1; page <= 40; page++ {
		target := address
		if page > 1 {
			target = fmt.Sprintf("%spage/%d/", address, page)
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(s.pause):
			}
		}
		_, body, err := s.http.Do(ctx, httpx.Request{URL: target})
		if httpx.IsStatus(err, 403) {
			return errors.New("letterboxd blocked the request, the diary of a user (https://letterboxd.com/user/) is more reliable")
		}
		if err != nil {
			return err
		}
		doc, err := goquery.NewDocumentFromReader(bytes.NewReader(body))
		if err != nil {
			return err
		}
		films := doc.Find("[data-item-slug][data-item-name]")
		if page == 1 && films.Length() == 0 {
			return errors.New("found no movies, the list is empty or the website changed")
		}
		for _, film := range films.EachIter() {
			item := media.Item{Type: media.Movie, Title: film.AttrOr("data-item-name", "")}
			if m := titleYear.FindStringSubmatch(item.Title); m != nil {
				item.Title, item.Year = m[1], atoi(m[2])
			}
			if !add(item) {
				return nil
			}
		}
		if doc.Find("a.next").Length() == 0 {
			return nil
		}
	}
	return nil
}
