// Package media holds the movie and series types shared by the whole application.
package media

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
)

// Type tells movies and series apart. It is an alias so that filter rules can compare it to text.
type Type = string

const (
	Movie  Type = "movie"
	Series Type = "series"
)

// ErrNotFound means that a service does not know an item.
var ErrNotFound = errors.New("not found")

// ErrRefused means that a key is wrong or its daily limit was reached, so more calls are pointless.
var ErrRefused = errors.New("refused the request")

// Ratings has the scores used by filter rules. Zero means unknown.
type Ratings struct {
	RottenTomatoes int
	Imdb           float64
	Metacritic     int
	Trakt          int     // from 0 to 100, needs MDBList
	Letterboxd     float64 // from 0 to 5, needs MDBList
	Anilist        int     // from 0 to 100, only for anime
}

// Sites is the number of sites with a score. AniList does not count, because it only has anime.
func (r Ratings) Sites() int {
	count := 0
	for _, known := range []bool{r.Imdb > 0, r.RottenTomatoes > 0, r.Metacritic > 0, r.Trakt > 0, r.Letterboxd > 0} {
		if known {
			count++
		}
	}
	return count
}

// Critics is the number of scores that every service has, for Item.CountRatings.
func (r Ratings) Critics() int {
	return Ratings{Imdb: r.Imdb, RottenTomatoes: r.RottenTomatoes, Metacritic: r.Metacritic}.Sites()
}

// Item is a movie or series found in a list.
//
// Filter rules use these field names, so renaming one breaks the configuration of users.
type Item struct {
	Type         Type
	Title        string
	OtherTitle   string // a translation, only from feeds and AniList
	Year         int
	Imdb         string
	Tmdb         int
	Tvdb         int
	ImdbVotes    int
	Genre        []string
	Language     []string
	Runtime      int
	Ratings      Ratings
	CountRatings int
	// UserRating is the rating given by the owner of a Letterboxd diary, from 0.5 to 5.
	UserRating float64
	// Only for series.
	Seasons int
	Status  string
	Network string
	// About is only to show the item. It is not always known, so rules cannot use it.
	About About `expr:"-"`
}

// About describes an item to the user.
type About struct {
	Overview string
	Poster   string // address of the picture
}

func (i Item) String() string {
	if i.Year == 0 {
		return i.Title
	}
	return fmt.Sprintf("%s (%d)", i.Title, i.Year)
}

// Candidate is what Radarr or Sonarr knows about an item, ready to be added.
type Candidate struct {
	Item
	// Raw is the complete answer, which is sent back to add the item.
	Raw map[string]any
}

// Target is where a list puts its items. Empty values mean the ones of Radarr or Sonarr.
type Target struct {
	Quality    string
	RootFolder string
	Monitor    string // only for series
}

// Index finds items by any ID, or by title and year. Use one per media type, because TMDB numbers
// movies and series separately.
type Index map[string]bool

func keys(i Item) (keys []string) {
	if i.Imdb != "" {
		keys = append(keys, "imdb:"+i.Imdb)
	}
	if i.Tmdb != 0 {
		keys = append(keys, fmt.Sprint("tmdb:", i.Tmdb))
	}
	if i.Tvdb != 0 {
		keys = append(keys, fmt.Sprint("tvdb:", i.Tvdb))
	}
	// Two movies can share a title and year, so only trust those when there is no ID.
	if len(keys) == 0 && i.Title != "" {
		keys = append(keys, fmt.Sprint("title:", NormalizeTitle(i.Title), ":", i.Year))
	}
	return keys
}

// Add stores an item.
func (x Index) Add(i Item) {
	for _, key := range keys(i) {
		x[key] = true
	}
}

// Has reports whether an item with one of the same keys was added.
func (x Index) Has(i Item) bool {
	for _, key := range keys(i) {
		if x[key] {
			return true
		}
	}
	return false
}

// Catalog is an index that also returns the items.
type Catalog map[string]*Item

// Add stores an item.
func (c Catalog) Add(i Item) {
	for _, key := range keys(i) {
		c[key] = &i
	}
}

// Find returns an item with one of the same keys, or nil.
func (c Catalog) Find(i Item) *Item {
	for _, key := range keys(i) {
		if found := c[key]; found != nil {
			return found
		}
	}
	return nil
}

// NormalizeTitle ignores case, punctuation and spaces, to compare titles.
func NormalizeTitle(title string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, strings.ReplaceAll(title, "&", "and"))
}
