// Package config loads and checks the configuration file and environment variables.
package config

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/go-viper/mapstructure/v2"
	"github.com/robfig/cron/v3"
	"github.com/spf13/viper"
	"go.yaml.in/yaml/v3"

	"github.com/lightglitch/seekerr/v2/internal/filter"
	"github.com/lightglitch/seekerr/v2/internal/media"
)

// Config is the whole configuration.
type Config struct {
	Cron          string
	Logger        Logger
	Services      Services
	Notifications map[string]Webhook
	Importer      Importer
	Web           Web

	Path     string   `mapstructure:"-"` // the file that was read
	Warnings []string `mapstructure:"-"` // old and unknown settings
}

type Logger struct {
	Level, TimeFormat, File string
	Color, Human            bool
}

// Web is the page to follow imports.
type Web struct {
	Enabled bool
	Listen  string
	Hosts   []string // names of a proxy in front of it
}

type Services struct {
	HTTP                       HTTP
	Radarr                     Radarr
	Sonarr                     Sonarr
	Omdb, Mdblist, Trakt, Tmdb struct{ APIKey string }
}

type HTTP struct {
	Timeout, RetryWaitTime, RetryMaxWaitTime time.Duration
	Retry                                    int
}

type Radarr struct {
	URL, APIKey, RootFolder, Quality, MinimumAvailability string
	Monitored, SearchForMovie                             bool
}

type Sonarr struct {
	URL, APIKey, RootFolder, Quality, SeriesType, Monitor string
	SeasonFolder, SearchForMissing                        bool
}

type Webhook struct {
	Webhook string
	Events  []string
}

type Importer struct {
	NearMisses   bool
	Filter       filter.Config
	SeriesFilter *filter.Config
	Lists        map[string]List
}

type List struct {
	Type, URL, Media string
	Enabled          *bool // without it, the list is enabled
	Anime            bool  // a feed with Japanese titles
	Filter           filter.Config

	// These replace the settings of Radarr or Sonarr.
	Quality, RootFolder, Monitor string
}

// Every setting that can come from an environment variable needs a default, even an empty one.
var defaults = map[string]any{
	"cron":              "25 */2 * * *", // not on the hour, when the search of Sonarr is often too busy
	"logger.level":      "info",
	"logger.timeFormat": "",
	"logger.file":       "",
	"logger.color":      true,
	"logger.human":      true,

	"services.http.timeout":          "20s",
	"services.http.retry":            2,
	"services.http.retryWaitTime":    "1s",
	"services.http.retryMaxWaitTime": "10s",

	"services.radarr.url":                 "",
	"services.radarr.apiKey":              "",
	"services.radarr.rootFolder":          "",
	"services.radarr.quality":             "",
	"services.radarr.minimumAvailability": "released",
	"services.radarr.monitored":           true,
	"services.radarr.searchForMovie":      false,

	"services.sonarr.url":              "",
	"services.sonarr.apiKey":           "",
	"services.sonarr.rootFolder":       "",
	"services.sonarr.quality":          "",
	"services.sonarr.seriesType":       "standard",
	"services.sonarr.monitor":          "firstSeason",
	"services.sonarr.seasonFolder":     true,
	"services.sonarr.searchForMissing": false,

	"services.omdb.apiKey":    "",
	"services.mdblist.apiKey": "",
	"services.trakt.apiKey":   "",
	"services.tmdb.apiKey":    "",

	"notifications.discord.webhook":  "",
	"notifications.gotify.webhook":   "",
	"notifications.slack.webhook":    "",
	"notifications.telegram.webhook": "",
	"importer.nearMisses":            false,

	"web.enabled": false,
	"web.listen":  ":8484",
	"web.hosts":   []string{},
}

// DefaultPath is where a new configuration goes.
func DefaultPath() string {
	dir := os.Getenv("SEEKERR_CONFIG_PATH")
	if dir == "" {
		dir = "config"
	}
	return filepath.Join(dir, "seekerr.yaml")
}

// ErrMissing means that there is no configuration file yet.
var ErrMissing = errors.New("there is no configuration file, create one with \"seekerr init\"")

// Load reads the configuration. One with mistakes comes with the error. Without a path it looks in the usual folders.
func Load(path string) (*Config, error) {
	v := viper.New()
	if path != "" {
		v.SetConfigFile(path)
	} else {
		v.SetConfigName("seekerr")
		v.AddConfigPath("config")
		if dir := os.Getenv("SEEKERR_CONFIG_PATH"); dir != "" {
			v.AddConfigPath(dir)
		}
	}
	if err := v.ReadInConfig(); err != nil {
		var notFound viper.ConfigFileNotFoundError
		if errors.As(err, &notFound) || errors.Is(err, os.ErrNotExist) {
			return nil, ErrMissing
		}
		return nil, fmt.Errorf("reading the configuration: %w", err)
	}
	data, err := os.ReadFile(v.ConfigFileUsed())
	if err != nil {
		return nil, fmt.Errorf("reading the configuration: %w", err)
	}
	return decode(v, v.ConfigFileUsed(), data)
}

// Parse reads the content of a YAML configuration that belongs to a path.
func Parse(path string, data []byte) (*Config, error) {
	v := viper.New()
	v.SetConfigType("yaml")
	if err := v.ReadConfig(bytes.NewReader(data)); err != nil {
		return nil, fmt.Errorf("reading the configuration: %w", err)
	}
	return decode(v, path, data)
}

func decode(v *viper.Viper, path string, data []byte) (*Config, error) {
	c := &Config{Path: path}
	file := v.AllSettings()
	for key, value := range defaults {
		v.SetDefault(key, value)
	}
	c.upgrade(v, file)
	v.SetEnvPrefix("SEEKERR")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	var meta mapstructure.Metadata
	if err := v.Unmarshal(c, func(d *mapstructure.DecoderConfig) { d.Metadata = &meta }); err != nil {
		return nil, fmt.Errorf("reading the configuration: %w", err)
	}
	for _, key := range meta.Unused {
		key = strings.ToLower(key)
		switch {
		case key == "services.resty", key == "logger.time_format": // see upgrade
		case strings.HasSuffix(key, ".guessit"):
			c.warn("%q is no longer needed, seekerr reads release names itself", key)
		case strings.HasSuffix(key, ".revision"):
			c.warn("%q was replaced by \"importer.nearMisses\", which needs no rules", key)
		default:
			c.warn("%q is not a known setting, check the spelling", key)
		}
	}
	c.restoreNames(data)
	c.upgradeEvents()
	c.warnMissingRatings()
	slices.Sort(c.Warnings)
	return c, c.validate()
}

// restoreNames gives lists the names that they have in the file, because viper makes them lower case.
func (c *Config) restoreNames(data []byte) {
	var file map[string]yaml.Node
	if yaml.Unmarshal(data, &file) != nil { // JSON and TOML files keep the lower case
		return
	}
	for section, node := range file {
		var importer map[string]yaml.Node
		if !strings.EqualFold(section, "importer") || node.Decode(&importer) != nil {
			continue
		}
		for key, node := range importer {
			var lists map[string]yaml.Node
			if !strings.EqualFold(key, "lists") || node.Decode(&lists) != nil {
				continue
			}
			for name := range lists {
				if list, ok := c.Importer.Lists[strings.ToLower(name)]; ok {
					delete(c.Importer.Lists, strings.ToLower(name))
					c.Importer.Lists[name] = list
				}
			}
		}
	}
}

func (c *Config) warn(format string, args ...any) {
	c.Warnings = append(c.Warnings, fmt.Sprintf(format, args...))
}

// nearMisses is the name of the event in the notify package, which uses this one.
const nearMisses = "NEAR_MISSES"

// upgradeEvents reads the revision events of version 1.
func (c *Config) upgradeEvents() {
	heard := false
	for name, service := range c.Notifications {
		var events []string
		for _, event := range service.Events {
			event = strings.ToUpper(strings.TrimSpace(event))
			if event == "REVISION_MOVIE" {
				event = nearMisses
			}
			if !slices.Contains(events, event) {
				events = append(events, event)
			}
		}
		service.Events = events
		c.Notifications[name] = service
		heard = heard || (service.Webhook != "" && (len(events) == 0 || slices.Contains(events, nearMisses)))
	}
	if c.Importer.NearMisses && !heard {
		c.warn("importer.nearMisses does nothing without a notification service that has the NEAR_MISSES event")
	}
}

// warnMissingRatings finds filters that do nothing, because only MDBList has these ratings.
func (c *Config) warnMissingRatings() {
	if c.Services.Mdblist.APIKey != "" {
		return
	}
	if slices.ContainsFunc(c.Importer.filters(), func(f filter.Config) bool { return f.MinTrakt != nil || f.MinLetterboxd != nil }) {
		c.warn("minTrakt and minLetterboxd do nothing without services.mdblist.apiKey")
	}
}

// filters returns the ones that imports use.
func (i Importer) filters() []filter.Config {
	filters := []filter.Config{i.Filter}
	if i.SeriesFilter != nil {
		filters = append(filters, *i.SeriesFilter)
	}
	for _, list := range i.Lists {
		if !list.Disabled() {
			filters = append(filters, list.Filter)
		}
	}
	return filters
}

// NeedsAnilist tells if a filter uses the scores of AniList, which are slow to get.
func (i Importer) NeedsAnilist() bool {
	return slices.ContainsFunc(i.filters(), func(f filter.Config) bool {
		return f.MinAnilist != nil || slices.ContainsFunc(f.Exclude, func(rule string) bool { return strings.Contains(rule, "Anilist") })
	})
}

// upgrade reads version 1 settings that have a new name. They become defaults, so new names win.
func (c *Config) upgrade(v *viper.Viper, file map[string]any) {
	section := func(name string) map[string]any {
		values, _ := file[name].(map[string]any)
		return values
	}
	if old, ok := section("services")["resty"].(map[string]any); ok {
		c.warn("\"services.resty\" is now \"services.http\"")
		for key, value := range old {
			if key != "debug" {
				v.SetDefault("services.http."+key, value)
			}
		}
	}
	if old, ok := section("importer")["revision"]; ok {
		v.SetDefault("importer.nearMisses", old)
	}
	if old, ok := section("logger")["time_format"]; ok {
		c.warn("\"logger.time_format\" is now \"logger.timeFormat\"")
		v.SetDefault("logger.timeFormat", old)
	}
}

// monitors are the choices of Sonarr.
var monitors = []string{"all", "future", "missing", "existing", "firstSeason", "lastSeason", "pilot", "recent", "none"}

func (c *Config) validate() error {
	var problems []string
	check := func(ok bool, format string, args ...any) {
		if !ok {
			problems = append(problems, "  - "+fmt.Sprintf(format, args...))
		}
	}
	oneOf := func(name string, value *string, allowed ...string) {
		i := slices.IndexFunc(allowed, func(a string) bool { return strings.EqualFold(a, *value) })
		if check(i >= 0, "%s is %q, but must be one of: %s", name, *value, strings.Join(allowed, ", ")); i >= 0 {
			*value = allowed[i]
		}
	}
	s := &c.Services
	_, err := cron.ParseStandard(c.Cron)
	check(err == nil, "cron: %v", err)
	check(s.HTTP.Timeout > 0, "services.http.timeout must be more than zero, such as 20s")
	check((s.Radarr.URL == "") == (s.Radarr.APIKey == ""), "services.radarr needs both url and apiKey")
	check((s.Sonarr.URL == "") == (s.Sonarr.APIKey == ""), "services.sonarr needs both url and apiKey")
	check(s.Radarr.URL != "" || s.Sonarr.URL != "", "configure services.radarr, services.sonarr or both")
	check(s.Mdblist.APIKey+s.Omdb.APIKey != "", "services.mdblist.apiKey is missing, get a free key at https://mdblist.com/preferences/#api (or set services.omdb.apiKey)")
	if strings.EqualFold(s.Radarr.MinimumAvailability, "preDB") {
		c.warn("Radarr no longer has the minimumAvailability \"preDB\", so seekerr uses \"released\"")
		s.Radarr.MinimumAvailability = "released"
	}
	oneOf("services.radarr.minimumAvailability", &s.Radarr.MinimumAvailability, "announced", "inCinemas", "released", "tba")
	oneOf("services.sonarr.seriesType", &s.Sonarr.SeriesType, "standard", "daily", "anime")
	oneOf("services.sonarr.monitor", &s.Sonarr.Monitor, monitors...)
	check(len(c.Importer.Lists) > 0, "importer.lists needs at least one list")
	for name, list := range c.Importer.Lists {
		if list.Media == "" {
			list.Media = "movie"
		}
		oneOf("importer.lists."+name+".media", &list.Media, "movie", "series", "both")
		check(list.Media != "both" || list.Quality+list.RootFolder == "", "importer.lists.%s has movies and series, so make a list for each to set quality or rootFolder", name)
		if list.Monitor != "" {
			check(list.Media != "movie", "importer.lists.%s.monitor is only for series", name)
			oneOf("importer.lists."+name+".monitor", &list.Monitor, monitors...)
		}
		c.Importer.Lists[name] = list
	}
	if len(problems) == 0 {
		return nil
	}
	slices.Sort(problems)
	return fmt.Errorf("problems in %s:\n%s", c.Path, strings.Join(problems, "\n"))
}

// Disabled tells if imports skip the list.
func (l List) Disabled() bool { return l.Enabled != nil && !*l.Enabled }

// Types returns the media types of a list.
func (l List) Types() []media.Type {
	if l.Media == "both" {
		return []media.Type{media.Movie, media.Series}
	}
	return []media.Type{media.Type(l.Media)}
}

// FilterFor returns the filter of a list for a media type. Series do not use the movie filter,
// because they rarely have critic scores.
func (i Importer) FilterFor(list List, t media.Type) filter.Config {
	base := i.Filter
	if t == media.Series {
		base = filter.Config{}
		if i.SeriesFilter != nil {
			base = *i.SeriesFilter
		}
	}
	// Without any filter, everything in the lists would be added.
	if base.Empty() {
		rating, votes := 7.0, 1000
		base.MinImdb, base.MinVotes = &rating, &votes
	}
	return filter.Merge(base, list.Filter)
}
