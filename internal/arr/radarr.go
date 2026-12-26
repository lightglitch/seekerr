package arr

import (
	"context"
	"net/http"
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
	_, warning, err = r.connect(ctx, r.cfg.Quality, r.cfg.RootFolder)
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

// Lookup finds a movie by ID.
func (r *Radarr) Lookup(ctx context.Context, item media.Item) (*media.Candidate, error) {
	endpoint, query := "movie/lookup/tmdb", map[string]string{"tmdbId": strconv.Itoa(item.Tmdb)}
	if item.Tmdb == 0 {
		if item.Imdb == "" {
			return nil, media.ErrNotFound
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

// Add adds a movie found by Lookup.
func (r *Radarr) Add(ctx context.Context, candidate *media.Candidate) error {
	return r.add(ctx, "movie", candidate, map[string]any{
		"minimumAvailability": r.cfg.MinimumAvailability,
		"monitored":           r.cfg.Monitored,
		"addOptions":          map[string]any{"searchForMovie": r.cfg.SearchForMovie},
	})
}
