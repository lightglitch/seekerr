// Package importer reads lists, filters their items and adds the good ones to Radarr and Sonarr.
package importer

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/rs/zerolog"

	"github.com/lightglitch/seekerr/v2/internal/filter"
	"github.com/lightglitch/seekerr/v2/internal/lists"
	"github.com/lightglitch/seekerr/v2/internal/media"
	"github.com/lightglitch/seekerr/v2/internal/notify"
)

// Library is Radarr or Sonarr.
type Library interface {
	Name() string
	Media() media.Type
	Connect(ctx context.Context) (warning string, err error)
	Existing(ctx context.Context) ([]media.Item, error)
	Excluded(ctx context.Context) ([]media.Item, error)
	Lookup(ctx context.Context, item media.Item) (*media.Candidate, error)
	Add(ctx context.Context, candidate *media.Candidate) error
}

// Ratings is a source of ratings.
type Ratings interface {
	Enrich(ctx context.Context, item *media.Item) error
}

// List is a list with its filters.
type List struct {
	lists.List
	Filters map[media.Type]*filter.Filter
	Err     error // why it cannot be used, which does not stop the other lists
}

// Importer has everything an import needs.
type Importer struct {
	Logger    zerolog.Logger
	Libraries []Library
	Lists     []List
	Reader    interface {
		Read(ctx context.Context, list lists.List) ([]media.Item, error)
	}
	Ratings  []Ratings // each one adds to the ones before
	Notifier interface {
		Send(ctx context.Context, event notify.Event) error
	}

	// revised has the revision items already sent, so that cron does not repeat them.
	revised map[string]bool
}

// Options changes an import.
type Options struct {
	List     string // empty or "all" for every list
	DryRun   bool   // only tell what would happen
	Revision bool   // notify about rejected items that match the revision rules
}

// Outcome is what happened to an item.
type Outcome string

const (
	Added    Outcome = "added"
	WouldAdd Outcome = "would add"
	Existing Outcome = "existing"
	Excluded Outcome = "excluded"
	Rejected Outcome = "rejected"
	Revision Outcome = "revision"
	Failed   Outcome = "failed"
)

// Result is the outcome of one item.
type Result struct {
	List    string
	Item    media.Item
	Outcome Outcome
	Reason  string
}

// shelf is the content of a library during an import.
type shelf struct {
	Library
	existing, excluded media.Index
}

// Run imports the lists. The error is about lists and libraries that did not work. Problems with
// single items are only in the results.
func (i *Importer) Run(ctx context.Context, options Options) ([]Result, error) {
	selected := i.Lists
	if options.List != "" && !strings.EqualFold(options.List, "all") {
		at := slices.IndexFunc(i.Lists, func(l List) bool { return strings.EqualFold(l.Name, options.List) })
		if at < 0 {
			return nil, fmt.Errorf("there is no list named %q", options.List)
		}
		selected = i.Lists[at : at+1]
	}

	shelves, problems := i.connect(ctx, selected)
	var results []Result
	for _, list := range selected {
		found, err := i.runList(ctx, list, shelves, options)
		results = append(results, found...)
		if err == nil {
			continue
		}
		problems = append(problems, fmt.Errorf("list %s: %w", list.Name, err))
		if ctx.Err() != nil || errors.Is(err, media.ErrRefused) {
			break // the other lists would fail too
		}
	}
	i.send(ctx, options, summary(notify.FinishAllFeeds, "", results))
	return results, errors.Join(problems...)
}

// connect loads the libraries that the lists need. A library that does not load is left out,
// because seekerr would try to add what it already has.
func (i *Importer) connect(ctx context.Context, selected []List) (map[media.Type]*shelf, []error) {
	shelves := map[media.Type]*shelf{}
	var problems []error
	for _, library := range i.Libraries {
		if !slices.ContainsFunc(selected, func(l List) bool { return slices.Contains(l.Media, library.Media()) }) {
			continue
		}
		s, err := i.load(ctx, library)
		if err != nil {
			problems = append(problems, fmt.Errorf("%s: %w", library.Name(), err))
			continue
		}
		shelves[library.Media()] = s
	}
	return shelves, problems
}

func (i *Importer) load(ctx context.Context, library Library) (*shelf, error) {
	warning, err := library.Connect(ctx)
	if err != nil {
		return nil, err
	}
	if warning != "" {
		i.Logger.Warn().Msg(warning)
	}
	existing, err := library.Existing(ctx)
	if err != nil {
		return nil, err
	}
	excluded, err := library.Excluded(ctx)
	if err != nil {
		return nil, err
	}
	s := &shelf{library, media.Index{}, media.Index{}}
	for _, item := range existing {
		s.existing.Add(item)
	}
	for _, item := range excluded {
		s.excluded.Add(item)
	}
	i.Logger.Info().Int("existing", len(existing)).Int("excluded", len(excluded)).Msgf("Connected to %s.", library.Name())
	return s, nil
}

func (i *Importer) runList(ctx context.Context, list List, shelves map[media.Type]*shelf, options Options) ([]Result, error) {
	if list.Err != nil {
		return nil, list.Err
	}
	if !slices.ContainsFunc(list.Media, func(t media.Type) bool { return shelves[t] != nil }) {
		return nil, errors.New("skipped, because its library is not available")
	}
	i.send(ctx, options, notify.Event{Name: notify.StartFeed, List: list.Name})
	items, err := i.Reader.Read(ctx, list.List)
	if err != nil {
		return nil, err
	}
	i.Logger.Info().Str("list", list.Name).Int("items", len(items)).Msg("Processing list.")

	var results []Result
	for _, item := range items {
		if shelves[item.Type] == nil {
			continue
		}
		result, err := i.runItem(ctx, list, shelves[item.Type], item, options)
		if err != nil {
			return results, err
		}
		results = append(results, result)
		event := i.Logger.Info()
		if result.Outcome == Failed {
			event = i.Logger.Warn()
		}
		if result.Reason != "" {
			event.Str("reason", result.Reason)
		}
		event.Str("list", list.Name).Msgf("[%s] %s", strings.ToUpper(string(result.Outcome)), result.Item)
	}
	i.send(ctx, options, summary(notify.FinishFeed, list.Name, results))
	return results, nil
}

// runItem decides what to do with an item. An error stops the import.
func (i *Importer) runItem(ctx context.Context, list List, s *shelf, item media.Item, options Options) (Result, error) {
	j := &job{Importer: i, list: list, shelf: s, item: item, options: options}
	outcome, reason, err := j.run(ctx)
	switch {
	case err == nil:
	case ctx.Err() != nil || errors.Is(err, media.ErrRefused):
		return Result{}, err
	case errors.Is(err, media.ErrNotFound): // feeds have shows, box sets and misread names
		outcome, reason = Rejected, "no clear match in "+s.Name()
	default:
		outcome, reason = Failed, err.Error()
	}
	return Result{list.Name, j.item, outcome, reason}, nil
}

// job is the work for one item.
type job struct {
	*Importer
	list      List
	shelf     *shelf
	item      media.Item
	options   Options
	candidate *media.Candidate // what the library found
}

func (j *job) run(ctx context.Context) (outcome Outcome, reason string, err error) {
	if outcome, err := j.identify(ctx); outcome != "" || err != nil {
		return outcome, "", err
	}
	if err := j.rate(ctx); err != nil {
		return "", "", err
	}
	if reason := j.list.Filters[j.item.Type].Reject(j.item); reason != "" {
		return j.reject(ctx), reason, nil
	}
	outcome, err = j.add(ctx)
	return outcome, "", err
}

// identify finds the IDs of the item, and stops when the library already knows it.
func (j *job) identify(ctx context.Context) (Outcome, error) {
	if outcome := j.known(); outcome != "" {
		return outcome, nil
	}
	// OMDb needs the IMDb ID, which feeds do not have, and rules for series can use what Sonarr knows.
	if j.item.Imdb == "" || j.item.Type == media.Series {
		if err := j.lookup(ctx); err != nil {
			return "", err
		}
	}
	return j.known(), nil
}

// known runs again after each step that can find a new ID.
func (j *job) known() Outcome {
	if j.shelf.existing.Has(j.item) {
		return Existing
	}
	if j.shelf.excluded.Has(j.item) {
		return Excluded
	}
	return ""
}

func (j *job) rate(ctx context.Context) error {
	for _, ratings := range j.Ratings {
		// The filter decides about items without ratings.
		if err := ratings.Enrich(ctx, &j.item); err != nil && !errors.Is(err, media.ErrNotFound) {
			return err
		}
	}
	return nil
}

func (j *job) lookup(ctx context.Context) error {
	if j.candidate != nil {
		return nil
	}
	found, err := j.shelf.Lookup(ctx, j.item)
	if err != nil {
		return fmt.Errorf("looking in %s: %w", j.shelf.Name(), err)
	}
	j.candidate = found
	complete(&j.item, found.Item)
	return nil
}

// reject notifies about items for revision, once.
func (j *job) reject(ctx context.Context) Outcome {
	if !j.options.Revision || !j.list.Filters[j.item.Type].ForRevision(j.item) {
		return Rejected
	}
	key := string(j.item.Type) + j.item.String()
	if !j.options.DryRun && !j.revised[key] && j.lookup(ctx) == nil {
		if j.revised == nil {
			j.revised = map[string]bool{}
		}
		j.revised[key] = true
		j.send(ctx, j.options, itemEvent(notify.RevisionMovie, notify.RevisionSeries, j.list.Name, j.item, j.candidate))
	}
	return Revision
}

func (j *job) add(ctx context.Context) (Outcome, error) {
	if err := j.lookup(ctx); err != nil {
		return "", err
	}
	if outcome := j.known(); outcome != "" {
		return outcome, nil
	}
	if j.options.DryRun {
		j.shelf.existing.Add(j.item)
		return WouldAdd, nil
	}
	if err := j.shelf.Add(ctx, j.candidate); err != nil {
		return "", err
	}
	j.shelf.existing.Add(j.item)
	j.send(ctx, j.options, itemEvent(notify.AddedMovie, notify.AddedSeries, j.list.Name, j.item, j.candidate))
	return Added, nil
}

// complete fills in what a library knows about an item. Its IDs are the ones that count.
func complete(item *media.Item, found media.Item) {
	if found.Imdb != "" {
		item.Imdb = found.Imdb
	}
	if found.Tmdb != 0 {
		item.Tmdb = found.Tmdb
	}
	if found.Tvdb != 0 {
		item.Tvdb = found.Tvdb
	}
	if item.Year == 0 {
		item.Year = found.Year
	}
	if len(item.Genre) == 0 {
		item.Genre = found.Genre
	}
	if found.Seasons != 0 {
		item.Seasons = found.Seasons
	}
	item.Status, item.Network = found.Status, found.Network
}

func itemEvent(movie, series, list string, item media.Item, candidate *media.Candidate) notify.Event {
	shown := *candidate
	shown.Ratings = item.Ratings
	event := notify.Event{Name: movie, List: list, Item: &shown}
	if item.Type == media.Series {
		event.Name = series
	}
	return event
}

func summary(name, list string, results []Result) notify.Event {
	event := notify.Event{Name: name, List: list}
	for _, result := range results {
		switch {
		case result.Outcome == Failed:
			event.Failed++
		case result.Outcome == Added && result.Item.Type == media.Movie:
			event.Movies++
		case result.Outcome == Added:
			event.Series++
		}
	}
	return event
}

func (i *Importer) send(ctx context.Context, options Options, event notify.Event) {
	if options.DryRun {
		return
	}
	if err := i.Notifier.Send(ctx, event); err != nil {
		i.Logger.Error().Err(err).Msg("Notification failed")
	}
}
