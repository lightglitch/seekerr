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
	Connect(ctx context.Context) error
	Existing(ctx context.Context) ([]media.Item, error)
	Excluded(ctx context.Context) ([]media.Item, error)
	Lookup(ctx context.Context, item media.Item) (*media.Candidate, error)
	Check(target media.Target) error
	Add(ctx context.Context, candidate *media.Candidate, target media.Target) error
}

// Ratings is a source of ratings.
type Ratings interface {
	Enrich(ctx context.Context, item *media.Item) error
}

// List is a list with its filters.
type List struct {
	lists.List
	Filters map[media.Type]*filter.Filter
	Target  media.Target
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
		Send(ctx context.Context, event notify.Event) (delivered int, err error)
	}

	// told has the near misses already sent, so that cron does not repeat them.
	told media.Index
	// problems has the ones of the last import, for the same reason.
	problems string
	// failures has the failed items already sent, with the reason.
	failures map[string]bool
}

// Options changes an import.
type Options struct {
	List       string // empty or "all" for every list
	DryRun     bool   // only tell what would happen
	NearMisses bool   // notify about items that only fail one check
}

// Outcome is what happened to an item.
type Outcome string

const (
	Added    Outcome = "added"
	WouldAdd Outcome = "would add"
	Existing Outcome = "existing"
	Excluded Outcome = "excluded"
	Rejected Outcome = "rejected"
	NearMiss Outcome = "near miss"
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
	i.sendNearMisses(ctx, options, results, shelves)
	i.sendSummary(ctx, options, notify.FinishAllFeeds, "", results)
	i.sendProblems(ctx, options, problems, results)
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
	if err := library.Connect(ctx); err != nil {
		return nil, err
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
	for _, t := range list.Media {
		if shelves[t] == nil {
			continue
		}
		if err := shelves[t].Check(list.Target); err != nil {
			return nil, err
		}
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
	i.sendSummary(ctx, options, notify.FinishFeed, list.Name, results)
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
	reason, nearMiss, err := j.reject(ctx)
	switch {
	case err != nil:
		return "", "", err
	case nearMiss:
		return NearMiss, reason, nil
	case reason != "":
		return Rejected, reason, nil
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

func (j *job) reject(ctx context.Context) (reason string, nearMiss bool, err error) {
	f := j.list.Filters[j.item.Type]
	reason, nearMiss = f.Reject(j.item)
	if reason == "" || j.item.Runtime != 0 {
		return reason, nearMiss, nil
	}
	// OMDb often has no runtime for new titles. Ask the library when that can make a difference.
	usual := j.item
	usual.Runtime = 120
	if other, close := f.Reject(usual); other != "" && !close {
		return reason, nearMiss, nil
	}
	if err := j.lookup(ctx); err != nil {
		return "", false, err
	}
	reason, nearMiss = f.Reject(j.item)
	return reason, nearMiss, nil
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
	if err := j.shelf.Add(ctx, j.candidate, j.list.Target); err != nil {
		return "", err
	}
	j.shelf.existing.Add(j.item)
	j.send(ctx, j.options, addedEvent(j.list.Name, j.item, j.candidate))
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
	if item.Runtime == 0 {
		item.Runtime = found.Runtime
	}
	if len(item.Genre) == 0 {
		item.Genre = found.Genre
	}
	if found.Seasons != 0 {
		item.Seasons = found.Seasons
	}
	item.Status, item.Network = found.Status, found.Network
}

func addedEvent(list string, item media.Item, candidate *media.Candidate) notify.Event {
	shown := *candidate
	shown.Item = item // it has the ratings
	shown.Title, shown.Year = candidate.Title, candidate.Year
	event := notify.Event{Name: notify.AddedMovie, List: list, Item: &shown}
	if item.Type == media.Series {
		event.Name = notify.AddedSeries
	}
	return event
}

// sendNearMisses sends the new near misses in one message.
func (i *Importer) sendNearMisses(ctx context.Context, options Options, results []Result, shelves map[media.Type]*shelf) {
	if !options.NearMisses || options.DryRun {
		return
	}
	if i.told == nil {
		i.told = media.Index{}
	}
	event := notify.Event{Name: notify.NearMisses}
	found := media.Index{}
	for _, r := range results {
		// Another list can have other filters, and add it after all.
		if r.Outcome != NearMiss || i.told.Has(r.Item) || found.Has(r.Item) || shelves[r.Item.Type].existing.Has(r.Item) {
			continue
		}
		found.Add(r.Item)
		event.Lines = append(event.Lines, notify.Line{Item: &r.Item, Text: r.Reason})
	}
	if len(event.Lines) == 0 || !i.send(ctx, options, event) {
		return
	}
	// The message has the first ones. The others are for the next import.
	for _, line := range event.Lines[:min(len(event.Lines), notify.MaxLines)] {
		i.told.Add(*line.Item)
	}
}

// sendSummary tells what was added, if anything.
func (i *Importer) sendSummary(ctx context.Context, options Options, name, list string, results []Result) {
	event := notify.Event{Name: name, List: list}
	for _, r := range results {
		switch {
		case r.Outcome == Failed:
			event.Failed++
			continue
		case r.Outcome != Added:
			continue
		case r.Item.Type == media.Movie:
			event.Movies++
		default:
			event.Series++
		}
		event.Lines = append(event.Lines, notify.Line{Item: &r.Item})
	}
	if event.Movies+event.Series > 0 {
		i.send(ctx, options, event)
	}
}

// sendProblems tells about lists and services that do not work, when that changes, and about items
// that failed, once.
func (i *Importer) sendProblems(ctx context.Context, options Options, problems []error, results []Result) {
	if ctx.Err() != nil { // when stopping, the only problem is that
		return
	}
	event := notify.Event{Name: notify.Problems}
	text := ""
	for _, problem := range problems {
		text += problem.Error() + "\n"
	}
	if text != i.problems {
		for _, problem := range problems {
			event.Lines = append(event.Lines, notify.Line{Text: problem.Error()})
		}
	}
	var failures []string
	for _, r := range results {
		failure := r.Item.String() + ": " + r.Reason
		if r.Outcome != Failed || i.failures[failure] || slices.Contains(failures, failure) {
			continue
		}
		failures = append(failures, failure)
		event.Lines = append(event.Lines, notify.Line{Item: &r.Item, Text: r.Reason})
	}
	if (text == i.problems && len(failures) == 0) || !i.send(ctx, options, event) {
		return
	}
	i.problems = text
	if i.failures == nil {
		i.failures = map[string]bool{}
	}
	for _, failure := range failures {
		i.failures[failure] = true
	}
}

// send reports whether the event was sent. One service is enough, because sending it again would
// repeat it on the ones that work.
func (i *Importer) send(ctx context.Context, options Options, event notify.Event) bool {
	if options.DryRun {
		return false
	}
	delivered, err := i.Notifier.Send(ctx, event)
	if err != nil {
		i.Logger.Error().Err(err).Msg("Notification failed")
	}
	return err == nil || delivered > 0
}
