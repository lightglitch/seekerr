package arr

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/lightglitch/seekerr/v2/internal/config"
	"github.com/lightglitch/seekerr/v2/internal/httpx"
	"github.com/lightglitch/seekerr/v2/internal/media"
)

// Sonarr is a series library. It needs Sonarr 4.
type Sonarr struct {
	client
	cfg config.Sonarr
}

// NewSonarr creates a client.
func NewSonarr(cfg config.Sonarr, http *httpx.Client) *Sonarr {
	return &Sonarr{newClient("Sonarr", cfg.URL, cfg.APIKey, http), cfg}
}

// Media is always media.Series.
func (s *Sonarr) Media() media.Type { return media.Series }

// Connect checks the settings. The warning is a problem that may not matter.
func (s *Sonarr) Connect(ctx context.Context) (string, error) {
	options, warning, err := s.connect(ctx, media.Target{Quality: s.cfg.Quality, RootFolder: s.cfg.RootFolder})
	if err != nil {
		return "", err
	}
	major, _, _ := strings.Cut(options.Version, ".")
	if n, err := strconv.Atoi(major); err == nil && n < 4 {
		return "", fmt.Errorf("version %s of Sonarr is too old, seekerr needs version 4", options.Version)
	}
	return warning, nil
}

// Existing returns the series in the library.
func (s *Sonarr) Existing(ctx context.Context) ([]media.Item, error) {
	return s.library(ctx, "series", media.Series)
}

// Excluded returns the series that the user does not want.
func (s *Sonarr) Excluded(ctx context.Context) ([]media.Item, error) {
	return s.library(ctx, "importlistexclusion", media.Series)
}

// Lookup finds a series by any ID, or else by its exact title.
func (s *Sonarr) Lookup(ctx context.Context, item media.Item) (*media.Candidate, error) {
	type search struct {
		term  string
		match func(media.Item) bool
	}
	var searches []search
	if item.Tvdb != 0 {
		searches = append(searches, search{fmt.Sprint("tvdb:", item.Tvdb), func(r media.Item) bool { return r.Tvdb == item.Tvdb }})
	}
	if item.Imdb != "" {
		searches = append(searches, search{"imdb:" + item.Imdb, func(r media.Item) bool { return r.Imdb == item.Imdb }})
	}
	if item.Tmdb != 0 {
		searches = append(searches, search{fmt.Sprint("tmdb:", item.Tmdb), func(r media.Item) bool { return r.Tmdb == item.Tmdb }})
	}
	for _, title := range []string{item.Title, item.OtherTitle} {
		if title != "" {
			searches = append(searches, search{title, func(r media.Item) bool { return sameSeries(r, title, item.Year) }})
		}
	}
	for _, search := range searches {
		found, err := s.search(ctx, search.term, search.match)
		if err != nil {
			return nil, err
		}
		if len(found) == 1 {
			return found[0], nil
		}
		if len(found) > 1 { // choosing one would be a guess
			return nil, media.ErrNotFound
		}
	}
	return nil, media.ErrNotFound
}

func sameSeries(found media.Item, title string, year int) bool {
	// Sonarr adds the year to titles that are not unique: "Battlestar Galactica (2003)".
	name := strings.TrimSuffix(found.Title, fmt.Sprintf(" (%d)", found.Year))
	return media.NormalizeTitle(name) == media.NormalizeTitle(title) && (year == 0 || year == found.Year)
}

// search returns the results that match. An ID that Sonarr does not know can become a title search,
// so the results need this check.
func (s *Sonarr) search(ctx context.Context, term string, match func(media.Item) bool) ([]*media.Candidate, error) {
	answer, err := s.lookup(ctx, "series/lookup", map[string]string{"term": term})
	if err != nil {
		return nil, err
	}
	var results []json.RawMessage
	if err := json.Unmarshal(answer, &results); err != nil {
		return nil, err
	}
	var found []*media.Candidate
	for _, data := range results {
		candidate, err := decode(data, media.Series)
		if err != nil {
			return nil, err
		}
		if candidate.Tvdb != 0 && match(candidate.Item) {
			found = append(found, candidate)
		}
	}
	return found, nil
}

// Add adds a series found by Lookup.
func (s *Sonarr) Add(ctx context.Context, candidate *media.Candidate, target media.Target) error {
	monitor := cmp.Or(target.Monitor, s.cfg.Monitor)
	return s.add(ctx, "series", candidate, target, map[string]any{
		"seriesType":   strings.ToLower(s.cfg.SeriesType),
		"seasonFolder": s.cfg.SeasonFolder,
		"monitored":    monitor != "none",
		"addOptions":   map[string]any{"monitor": monitor, "searchForMissingEpisodes": s.cfg.SearchForMissing},
	})
}
