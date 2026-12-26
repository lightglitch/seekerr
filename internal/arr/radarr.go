package arr

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strconv"

	"github.com/lightglitch/seekerr/v2/internal/config"
	"github.com/lightglitch/seekerr/v2/internal/httpx"
	"github.com/lightglitch/seekerr/v2/internal/media"
)

// Radarr is a movie library.
type Radarr struct {
	client
	cfg config.Radarr
}

// NewRadarr creates a client.
func NewRadarr(cfg config.Radarr, http *httpx.Client) *Radarr {
	return &Radarr{newClient("Radarr", cfg.URL, cfg.APIKey, http), cfg}
}

// Media is always media.Movie.
func (r *Radarr) Media() media.Type { return media.Movie }

// Connect checks the settings. The warning is a problem that may not matter.
func (r *Radarr) Connect(ctx context.Context) (warning string, err error) {
	_, warning, err = r.connect(ctx, media.Target{Quality: r.cfg.Quality, RootFolder: r.cfg.RootFolder})
	return warning, err
}

// Existing returns the movies in the library.
func (r *Radarr) Existing(ctx context.Context) ([]media.Item, error) {
	return r.library(ctx, "movie", media.Movie)
}

// Excluded returns the movies that the user does not want.
func (r *Radarr) Excluded(ctx context.Context) ([]media.Item, error) {
	return r.library(ctx, "exclusions", media.Movie)
}

// Lookup finds a movie by ID, or else by its exact title.
func (r *Radarr) Lookup(ctx context.Context, item media.Item) (*media.Candidate, error) {
	endpoint, query := "movie/lookup/tmdb", map[string]string{"tmdbId": strconv.Itoa(item.Tmdb)}
	if item.Tmdb == 0 {
		if item.Imdb == "" {
			found, err := r.search(ctx, item)
			if errors.Is(err, media.ErrNotFound) && item.OtherTitle != "" {
				item.Title = item.OtherTitle
				return r.search(ctx, item)
			}
			return found, err
		}
		endpoint, query = "movie/lookup/imdb", map[string]string{"imdbId": item.Imdb}
	}
	data, err := r.lookup(ctx, endpoint, query)
	if err != nil {
		if httpx.IsStatus(err, http.StatusNotFound) {
			return nil, media.ErrNotFound
		}
		return nil, err
	}
	candidate, err := decode(data, media.Movie)
	if err == nil && candidate.Tmdb == 0 {
		return nil, media.ErrNotFound
	}
	return candidate, err
}

// search finds a movie by title. Sites do not always agree on the year, so it can be one off.
func (r *Radarr) search(ctx context.Context, item media.Item) (*media.Candidate, error) {
	term := item.Title
	if item.Year != 0 {
		term += " " + strconv.Itoa(item.Year)
	}
	data, err := r.lookup(ctx, "movie/lookup", map[string]string{"term": term})
	if err != nil {
		return nil, err
	}
	var results []json.RawMessage
	if err := json.Unmarshal(data, &results); err != nil {
		return nil, err
	}
	var exact, near []*media.Candidate
	title := media.NormalizeTitle(item.Title)
	for _, result := range results {
		found, err := decode(result, media.Movie)
		if err != nil {
			return nil, err
		}
		original, _ := found.Raw["originalTitle"].(string)
		if found.Tmdb == 0 || (media.NormalizeTitle(found.Title) != title && media.NormalizeTitle(original) != title) {
			continue
		}
		switch found.Year - item.Year {
		case 0:
			exact = append(exact, found)
		case -1, 1:
			near = append(near, found)
		default:
			if item.Year == 0 {
				exact = append(exact, found)
			}
		}
	}
	// Without a year, several movies with the same title are only a guess.
	if matches := slices.Concat(exact, near); len(matches) == 1 || (len(matches) > 1 && item.Year != 0) {
		return matches[0], nil
	}
	return nil, media.ErrNotFound
}

// Add adds a movie found by Lookup.
func (r *Radarr) Add(ctx context.Context, candidate *media.Candidate, target media.Target) error {
	return r.add(ctx, "movie", candidate, target, map[string]any{
		"minimumAvailability": r.cfg.MinimumAvailability,
		"monitored":           r.cfg.Monitored,
		"addOptions":          map[string]any{"searchForMovie": r.cfg.SearchForMovie},
	})
}
