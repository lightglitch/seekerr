// Package filter decides which items are good enough to add.
package filter

import (
	"cmp"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/vm"

	"github.com/lightglitch/seekerr/v2/internal/media"
)

// Config has the filter settings. Nil means "not set", so that a list can override single values.
type Config struct {
	Limit             *int
	MinImdb           *float64
	MinVotes          *int
	MinMetacritic     *int
	MinRottenTomatoes *int
	MinTrakt          *int
	MinLetterboxd     *float64
	MinScores         *int // sites with a score
	MinRuntime        *int
	MinYear           *int
	MinUserRating     *float64
	Genres            []string
	ExcludeGenres     []string
	Exclude           []string
	Revision          []string
}

// Merge returns a copy of base with the values that are set in override.
func Merge(base, override Config) Config {
	to, from := reflect.ValueOf(&base).Elem(), reflect.ValueOf(override)
	for i := range from.NumField() {
		if !from.Field(i).IsNil() {
			to.Field(i).Set(from.Field(i))
		}
	}
	return base
}

// Env is what rules can use: the fields of media.Item and Now().
type Env struct {
	media.Item
	Now func() time.Time
}

type rule struct {
	source  string
	program *vm.Program
}

// Filter is a checked configuration.
type Filter struct {
	cfg               Config
	exclude, revision []rule
}

// New checks a configuration. An invalid rule is an error, so that a typo never lets items through.
func New(cfg Config) (*Filter, error) {
	compile := func(sources []string) ([]rule, error) {
		var rules []rule
		for _, source := range sources {
			program, err := expr.Compile(source, expr.Env(Env{}), expr.AsBool())
			if err != nil {
				return nil, fmt.Errorf("invalid filter rule %q: %w", source, err)
			}
			rules = append(rules, rule{source, program})
		}
		return rules, nil
	}
	f := &Filter{cfg: cfg}
	var err error
	if f.exclude, err = compile(cfg.Exclude); err != nil {
		return nil, err
	}
	f.revision, err = compile(cfg.Revision)
	return f, err
}

// Limit is the number of items to take from a list.
func (f *Filter) Limit() int {
	switch {
	case f.cfg.Limit == nil:
		return 100
	case *f.cfg.Limit <= 0:
		return 1000
	}
	return *f.cfg.Limit
}

// Reject returns the reason to reject an item, or nothing when it is good.
func (f *Filter) Reject(item media.Item) string {
	c, r := f.cfg, item.Ratings
	reasons := []string{
		below("IMDb votes %d is below %d", item.ImdbVotes, c.MinVotes),
		below("IMDb rating %.1f is below %.1f", r.Imdb, c.MinImdb),
		critics("Metacritic %d is below %d", r.Metacritic, c.MinMetacritic),
		critics("Rotten Tomatoes %d is below %d", r.RottenTomatoes, c.MinRottenTomatoes),
		critics("Trakt %d is below %d", r.Trakt, c.MinTrakt),
		critics("Letterboxd %.1f is below %.1f", r.Letterboxd, c.MinLetterboxd),
		below("%d sites have a score, less than %d", r.Sites(), c.MinScores),
		below("runtime %d is below %d", item.Runtime, c.MinRuntime),
		below("year %d is below %d", item.Year, c.MinYear),
		below("user rating %.1f is below %.1f", item.UserRating, c.MinUserRating),
	}
	if len(c.Genres) > 0 && shared(c.Genres, item.Genre) == "" {
		reasons = append(reasons, "none of the wanted genres")
	}
	if genre := shared(c.ExcludeGenres, item.Genre); genre != "" {
		reasons = append(reasons, "excluded genre "+genre)
	}
	return cmp.Or(append(reasons, match(f.exclude, item))...)
}

func below[T int | float64](reason string, value T, minimum *T) string {
	if minimum == nil || value >= *minimum {
		return ""
	}
	return fmt.Sprintf(reason, value, *minimum)
}

// critics is for scores that many titles do not have, so only a known score can be too low.
func critics[T int | float64](reason string, value T, minimum *T) string {
	if value == 0 {
		return ""
	}
	return below(reason, value, minimum)
}

func shared(wanted, genres []string) string {
	for _, genre := range genres {
		if slices.ContainsFunc(wanted, func(w string) bool { return strings.EqualFold(w, genre) }) {
			return genre
		}
	}
	return ""
}

// match returns the first rule that applies. A rule that fails also applies, to be safe.
func match(rules []rule, item media.Item) string {
	env := Env{Item: item, Now: func() time.Time { return time.Now().UTC() }}
	for _, r := range rules {
		result, err := expr.Run(r.program, env)
		if err != nil {
			return fmt.Sprintf("rule failed: %s (%v)", r.source, err)
		}
		if result != false {
			return "rule: " + r.source
		}
	}
	return ""
}

// ForRevision reports whether a rejected item is still worth a notification.
func (f *Filter) ForRevision(item media.Item) bool {
	return len(f.revision) > 0 && match(f.revision, item) == ""
}
