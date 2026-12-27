// Package arr adds movies to Radarr and series to Sonarr. Both have nearly the same API.
package arr

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"slices"
	"strings"

	"github.com/lightglitch/seekerr/v2/internal/cache"
	"github.com/lightglitch/seekerr/v2/internal/httpx"
	"github.com/lightglitch/seekerr/v2/internal/media"
)

// client has what Radarr and Sonarr share.
type client struct {
	name string
	url  string
	key  string
	http *httpx.Client

	// Lookups are slow and rejected items come back in every import, so answers are kept for a day.
	lookups cache.Cache[json.RawMessage]

	// Set by connect.
	options  *Options
	defaults media.Target
}

func newClient(name, url, key string, http *httpx.Client) client {
	return client{name: name, url: strings.TrimRight(strings.TrimSpace(url), "/"), key: key, http: http}
}

// Name is "Radarr" or "Sonarr".
func (c *client) Name() string { return c.name }

func (c *client) call(ctx context.Context, method, endpoint string, query map[string]string, body, out any) error {
	_, err := c.http.JSON(ctx, httpx.Request{
		Method: method, URL: c.url + "/api/v3/" + endpoint, Query: query,
		Headers: map[string]string{"X-Api-Key": c.key}, Body: body,
	}, out)
	var status *httpx.StatusError
	if !errors.As(err, &status) {
		return err
	}
	if status.Code == http.StatusUnauthorized {
		return fmt.Errorf("%s rejected the API key", c.name)
	}
	var details []struct {
		ErrorMessage string `json:"errorMessage"`
	}
	if json.Unmarshal(status.Body, &details) == nil && len(details) > 0 {
		return fmt.Errorf("%s: %s", c.name, details[0].ErrorMessage)
	}
	return err
}

func (c *client) get(ctx context.Context, endpoint string, query map[string]string, out any) error {
	return c.call(ctx, http.MethodGet, endpoint, query, nil, out)
}

func (c *client) lookup(ctx context.Context, endpoint string, query map[string]string) (json.RawMessage, error) {
	key := fmt.Sprint(endpoint, query)
	if data, ok := c.lookups.Get(key); ok {
		return data, nil
	}
	var data json.RawMessage
	if err := c.get(ctx, endpoint, query, &data); err != nil {
		return nil, err
	}
	c.lookups.Put(key, data)
	return data, nil
}

// Options are the choices that the user has.
type Options struct {
	Version     string
	Profiles    []string
	RootFolders []string

	profileIDs []int
}

// Options also checks the URL and API key.
func (c *client) Options(ctx context.Context) (*Options, error) {
	var status struct{ AppName, Version string }
	if err := c.get(ctx, "system/status", nil, &status); err != nil {
		return nil, err
	}
	if status.Version == "" || (status.AppName != "" && !strings.EqualFold(status.AppName, c.name)) {
		return nil, fmt.Errorf("the URL does not belong to %s", c.name)
	}
	var profiles []struct {
		ID   int
		Name string
	}
	var folders []struct{ Path string }
	if err := errors.Join(c.get(ctx, "qualityprofile", nil, &profiles), c.get(ctx, "rootfolder", nil, &folders)); err != nil {
		return nil, err
	}
	options := &Options{Version: status.Version}
	for _, p := range profiles {
		options.Profiles = append(options.Profiles, p.Name)
		options.profileIDs = append(options.profileIDs, p.ID)
	}
	for _, f := range folders {
		options.RootFolders = append(options.RootFolders, f.Path)
	}
	return options, nil
}

// connect reads the options and checks the default quality profile and root folder. Radarr and
// Sonarr refuse every addition to an unknown folder.
func (c *client) connect(ctx context.Context, defaults media.Target) (options *Options, err error) {
	c.options = nil
	if options, err = c.Options(ctx); err != nil {
		return nil, err
	}
	if _, err := options.profile(c.name, defaults.Quality); err != nil {
		return nil, err
	}
	if defaults.RootFolder == "" {
		if len(options.RootFolders) != 1 {
			return nil, fmt.Errorf("set the rootFolder of %s to one of: %s", c.name, strings.Join(options.RootFolders, ", "))
		}
		defaults.RootFolder = options.RootFolders[0]
	} else if err := options.folder(c.name, defaults.RootFolder); err != nil {
		return nil, err
	}
	c.options, c.defaults = options, defaults
	return options, nil
}

func (o *Options) profile(name, quality string) (int, error) {
	i := slices.IndexFunc(o.Profiles, func(p string) bool { return strings.EqualFold(p, quality) })
	if i < 0 {
		return 0, fmt.Errorf("%s has no quality profile %q, choose one of: %s", name, quality, strings.Join(o.Profiles, ", "))
	}
	return o.profileIDs[i], nil
}

func (o *Options) folder(name, path string) error {
	same := func(folder string) bool {
		a, b := strings.TrimRight(folder, `/\`), strings.TrimRight(path, `/\`)
		return a == b || (strings.Contains(a, `\`) && strings.EqualFold(a, b)) // Windows ignores case
	}
	if slices.ContainsFunc(o.RootFolders, same) {
		return nil
	}
	return fmt.Errorf("%s does not have the root folder %q, only: %s", name, path, strings.Join(o.RootFolders, ", "))
}

// Check finds mistakes in the settings of a list. It needs a connection.
func (c *client) Check(target media.Target) error {
	if c.options == nil {
		return fmt.Errorf("not connected to %s", c.name)
	}
	if target.Quality != "" {
		if _, err := c.options.profile(c.name, target.Quality); err != nil {
			return err
		}
	}
	if target.RootFolder != "" {
		return c.options.folder(c.name, target.RootFolder)
	}
	return nil
}

// add sends a lookup result back, with the settings on top.
func (c *client) add(ctx context.Context, endpoint string, candidate *media.Candidate, target media.Target, settings map[string]any) error {
	if c.options == nil {
		return fmt.Errorf("not connected to %s", c.name)
	}
	profileID, err := c.options.profile(c.name, cmp.Or(target.Quality, c.defaults.Quality))
	if err != nil {
		return err
	}
	body := map[string]any{}
	for key, value := range candidate.Raw {
		body[key] = value
	}
	for key, value := range settings {
		body[key] = value
	}
	body["qualityProfileId"], body["rootFolderPath"] = profileID, cmp.Or(target.RootFolder, c.defaults.RootFolder)

	var added struct{ ID int }
	if err := c.call(ctx, http.MethodPost, endpoint, nil, body, &added); err != nil {
		return err
	}
	if added.ID == 0 {
		return fmt.Errorf("%s did not confirm the addition", c.name)
	}
	return nil
}

// resource is a movie or series, as both APIs describe it.
type resource struct {
	Title    string
	Year     int
	Overview string
	ImdbID   string
	TmdbID   int
	TvdbID   int
	Genres   []string
	Status   string
	Network  string
	Runtime  int
	Seasons  []struct{ SeasonNumber int }
	Images   []struct{ CoverType, RemoteURL string }
	Ratings  struct {
		Value                                   float64 // Sonarr only has the one of IMDb
		Imdb, RottenTomatoes, Metacritic, Trakt struct{ Value float64 }
	}
}

func (r resource) item(t media.Type) media.Item {
	item := media.Item{
		Type: t, Title: r.Title, Year: r.Year, Imdb: r.ImdbID, Tmdb: r.TmdbID, Tvdb: r.TvdbID,
		Genre: r.Genres, Runtime: r.Runtime, Status: r.Status, Network: r.Network,
	}
	for _, season := range r.Seasons {
		if season.SeasonNumber > 0 { // 0 has the specials
			item.Seasons++
		}
	}
	item.About.Overview = r.Overview
	for _, image := range r.Images {
		if image.CoverType == "poster" && strings.HasPrefix(image.RemoteURL, "http") {
			item.About.Poster = image.RemoteURL
			break
		}
	}
	return item
}

// ratings are only used for what is in the library. New items get theirs from the rating services.
func (r resource) ratings() media.Ratings {
	return media.Ratings{
		Imdb:           cmp.Or(r.Ratings.Imdb.Value, r.Ratings.Value),
		RottenTomatoes: int(math.Round(r.Ratings.RottenTomatoes.Value)),
		Metacritic:     int(math.Round(r.Ratings.Metacritic.Value)),
		Trakt:          int(math.Round(r.Ratings.Trakt.Value * 10)), // Radarr has it from 0 to 10
	}
}

func decode(data json.RawMessage, t media.Type) (*media.Candidate, error) {
	var r resource
	candidate := &media.Candidate{}
	if err := errors.Join(json.Unmarshal(data, &r), json.Unmarshal(data, &candidate.Raw)); err != nil {
		return nil, err
	}
	candidate.Item = r.item(t)
	return candidate, nil
}

func (c *client) library(ctx context.Context, endpoint string, t media.Type) ([]media.Item, error) {
	var resources []resource
	if err := c.get(ctx, endpoint, nil, &resources); err != nil {
		return nil, err
	}
	items := make([]media.Item, 0, len(resources))
	for _, r := range resources {
		item := r.item(t)
		item.Ratings = r.ratings()
		items = append(items, item)
	}
	return items, nil
}
