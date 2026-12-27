package anilist

import (
	"context"
	"errors"
	"regexp"

	"github.com/lightglitch/seekerr/v2/internal/media"
)

var (
	seasonSuffix = regexp.MustCompile(`(?i)[\s:.,-]*\b(?:season \d+|(?:\d+(?:st|nd|rd|th)|first|second|third|fourth|final) (?:season|cour)|part \d+)\s*$`)
	// Both spellings of the same Japanese word are common.
	particle = regexp.MustCompile(`(?i)\bwo\b`)
)

func normalize(title string) string {
	return media.NormalizeTitle(particle.ReplaceAllString(title, "o"))
}

func withoutSeason(title string) string {
	for {
		shorter := seasonSuffix.ReplaceAllString(title, "")
		if shorter == title || normalize(shorter) == "" {
			return title
		}
		title = shorter
	}
}

// Identify adds IDs to an anime that only has a title, which can be Japanese. It leaves the item
// as it is when the title is not clear.
func (c *Client) Identify(ctx context.Context, item *media.Item) error {
	ids, err := c.mapping(ctx)
	if err != nil {
		return err
	}
	for _, title := range []string{item.Title, item.OtherTitle} {
		if title == "" {
			continue
		}
		id, err := c.search(ctx, ids, title, *item)
		if err != nil {
			return err
		}
		if id != 0 {
			ids.identify(id, item)
			return nil
		}
	}
	return nil
}

// search finds an entry by title. A title without a season can be any season, because all of them
// belong to the same series.
func (c *Client) search(ctx context.Context, ids *mapping, title string, item media.Item) (int, error) {
	key := item.Type + " " + normalize(title)
	if item.Year != 0 {
		key += item.String()
	}
	if id, ok := c.Titles.Get(key); ok {
		return id, nil
	}
	id := 0
	short := withoutSeason(title)
	terms := []string{title}
	if short != title {
		terms = append(terms, short)
	}
	for _, term := range terms {
		entries, err := c.find(ctx, term)
		if err != nil {
			return 0, err
		}
		if short != title { // "Fruits Basket 2nd Season" is clear, but "Fruits Basket" is not
			id = ids.only(entries, item, func(name string) bool { return normalize(name) == normalize(title) })
		}
		if id == 0 {
			id = ids.only(entries, item, func(name string) bool { return normalize(withoutSeason(name)) == normalize(short) })
		}
		if id != 0 {
			break
		}
	}
	c.Titles.Put(key, id)
	return id, nil
}

// Test makes one small call, to see if AniList works.
func (c *Client) Test(ctx context.Context) error {
	entries, err := c.find(ctx, "Cowboy Bebop")
	if err == nil && len(entries) == 0 {
		err = errors.New("AniList does not know a famous anime")
	}
	return err
}

func (c *Client) find(ctx context.Context, title string) ([]entry, error) {
	var answer struct{ Page struct{ Media []entry } }
	err := c.query(ctx, "query($title:String){Page(perPage:15){media(search:$title,type:ANIME,isAdult:false){"+fields+" synonyms}}}", map[string]any{"title": title}, &answer)
	return answer.Page.Media, err
}

// only returns an entry when all the ones that match are the same series or movie.
func (m *mapping) only(entries []entry, item media.Item, match func(name string) bool) int {
	id, first := 0, media.Item{}
	for _, e := range entries {
		if kind(e.Format) != item.Type || !matches(e, match) {
			continue
		}
		if item.Year != 0 && e.StartDate.Year != item.Year {
			continue
		}
		known := media.Item{Type: item.Type}
		m.identify(e.ID, &known)
		if known.Tvdb == 0 && known.Tmdb == 0 && known.Imdb == "" {
			if withoutSeason(e.Title.Romaji) != e.Title.Romaji {
				continue // an announced season has no IDs yet, and the ones before it are enough
			}
			known.Tvdb = -e.ID // not in the mapping, so not the same as any other
		}
		if id != 0 && (known.Tvdb != first.Tvdb || known.Tmdb != first.Tmdb || known.Imdb != first.Imdb) {
			return 0
		}
		if id == 0 {
			id, first = e.ID, known
		}
	}
	return id
}

func matches(e entry, match func(string) bool) bool {
	for _, name := range append([]string{e.Title.Romaji, e.Title.English}, e.Synonyms...) {
		if name != "" && match(name) {
			return true
		}
	}
	return false
}
