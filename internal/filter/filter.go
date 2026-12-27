// Package filter decides which items are good enough to add.
package filter

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/file"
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
	MinAnilist        *int
	MinScores         *int // sites with a score
	MinRuntime        *int
	MinYear           *int
	MinUserRating     *float64
	Genres            []string
	ExcludeGenres     []string
	Exclude           []string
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

// Empty tells if no filter is set. A limit does not count.
func (c Config) Empty() bool {
	c.Limit = nil
	return reflect.ValueOf(c).IsZero()
}

// Minimums are the lowest scores that pass. Zero means that there is no minimum.
func (c Config) Minimums() media.Ratings {
	return media.Ratings{
		Imdb: value(c.MinImdb), RottenTomatoes: value(c.MinRottenTomatoes), Metacritic: value(c.MinMetacritic),
		Trakt: value(c.MinTrakt), Letterboxd: value(c.MinLetterboxd), Anilist: value(c.MinAnilist),
	}
}

func value[T int | float64](setting *T) T {
	if setting == nil {
		return 0
	}
	return *setting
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
	cfg     Config
	exclude []rule
}

// New checks a configuration. An invalid rule is an error, so that a typo never lets items through.
func New(cfg Config) (*Filter, error) {
	f := &Filter{cfg: cfg}
	for _, source := range cfg.Exclude {
		program, err := compile(source)
		if err != nil {
			return nil, fmt.Errorf("invalid filter rule %q: %w", source, err)
		}
		f.exclude = append(f.exclude, rule{source, program})
	}
	return f, nil
}

func compile(source string) (*vm.Program, error) {
	return expr.Compile(source, expr.Env(Env{}), expr.AsBool())
}

// Mistake explains in one line why a rule is not valid. It is empty when the rule is fine.
func Mistake(source string) string {
	_, err := compile(source)
	if err == nil {
		return ""
	}
	if where := (*file.Error)(nil); errors.As(err, &where) {
		return where.Message
	}
	message, _, _ := strings.Cut(err.Error(), "\n")
	return message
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

// NeedsMdblist tells if the filter uses scores that only MDBList has.
func (f *Filter) NeedsMdblist() bool {
	return value(f.cfg.MinTrakt) > 0 || value(f.cfg.MinLetterboxd) > 0 || value(f.cfg.MinScores) > 0 ||
		slices.ContainsFunc(f.cfg.Exclude, func(rule string) bool {
			return strings.Contains(rule, "Trakt") || strings.Contains(rule, "Letterboxd") || strings.Contains(rule, "Sites")
		})
}

// failure is a check that an item does not pass.
type failure struct {
	reason string // empty when it passes
	close  bool   // a score that is almost enough
}

// Reject returns the reason to reject an item, or nothing when it is good. A near miss passes every
// check but one score, which is at most 10% too low.
func (f *Filter) Reject(item media.Item) (reason string, nearMiss bool) {
	c, r := f.cfg, item.Ratings
	failures := []failure{
		below("IMDb votes %d is below %d", item.ImdbVotes, c.MinVotes),
		score("IMDb rating %.1f is below %.1f", r.Imdb, c.MinImdb),
		critics("Metacritic %d is below %d", r.Metacritic, c.MinMetacritic),
		critics("Rotten Tomatoes %d is below %d", r.RottenTomatoes, c.MinRottenTomatoes),
		critics("Trakt %d is below %d", r.Trakt, c.MinTrakt),
		critics("Letterboxd %.1f is below %.1f", r.Letterboxd, c.MinLetterboxd),
		critics("AniList %d is below %d", r.Anilist, c.MinAnilist),
		below("%d sites have a score, less than %d", r.Sites(), c.MinScores),
		below("runtime %d is below %d", item.Runtime, c.MinRuntime),
		below("year %d is below %d", item.Year, c.MinYear),
		score("user rating %.1f is below %.1f", item.UserRating, c.MinUserRating),
	}
	if len(c.Genres) > 0 && shared(c.Genres, item.Genre) == "" {
		failures = append(failures, failure{reason: "none of the wanted genres"})
	}
	if genre := shared(c.ExcludeGenres, item.Genre); genre != "" {
		failures = append(failures, failure{reason: "excluded genre " + genre})
	}
	failures = append(failures, failure{reason: match(f.exclude, item)})
	failures = slices.DeleteFunc(failures, func(f failure) bool { return f.reason == "" })
	if len(failures) == 0 {
		return "", false
	}
	return failures[0].reason, len(failures) == 1 && failures[0].close
}

func below[T int | float64](reason string, value T, minimum *T) failure {
	if minimum == nil || value >= *minimum {
		return failure{}
	}
	return failure{reason: fmt.Sprintf(reason, value, *minimum)}
}

func score[T int | float64](reason string, value T, minimum *T) failure {
	f := below(reason, value, minimum)
	f.close = f.reason != "" && float64(value) >= 0.9*float64(*minimum)
	return f
}

// critics is for scores that many titles do not have, so only a known score can be too low.
func critics[T int | float64](reason string, value T, minimum *T) failure {
	if value == 0 {
		return failure{}
	}
	return score(reason, value, minimum)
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
