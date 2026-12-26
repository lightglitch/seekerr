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
	if item.Title != "" {
		searches = append(searches, search{item.Title, func(r media.Item) bool {
			// Sonarr adds the year to titles that are not unique: "Battlestar Galactica (2003)".
			title := strings.TrimSuffix(r.Title, fmt.Sprintf(" (%d)", r.Year))
			return media.NormalizeTitle(title) == media.NormalizeTitle(item.Title) && (item.Year == 0 || item.Year == r.Year)
		}})
	}
	for _, search := range searches {
		answer, err := s.lookup(ctx, "series/lookup", map[string]string{"term": search.term})
		if err != nil {
			return nil, err
		}
		var results []json.RawMessage
		if err := json.Unmarshal(answer, &results); err != nil {
			return nil, err
		}
		for _, data := range results {
			candidate, err := decode(data, media.Series)
			if err != nil {
				return nil, err
			}
			// An ID that Sonarr does not know can become a title search, so check the result.
			if candidate.Tvdb != 0 && search.match(candidate.Item) {
				return candidate, nil
			}
		}
	}
	return nil, media.ErrNotFound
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
