// Package importer reads lists, filters their items and adds the good ones to Radarr and Sonarr.
package importer

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/rs/zerolog"

	"github.com/lightglitch/seekerr/v2/internal/filter"
	"github.com/lightglitch/seekerr/v2/internal/lists"
	"github.com/lightglitch/seekerr/v2/internal/media"
	"github.com/lightglitch/seekerr/v2/internal/notify"
	"github.com/lightglitch/seekerr/v2/internal/store"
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

// preparer is a source that can get the ratings of many items with one call.
type preparer interface {
	Prepare(ctx context.Context, items []media.Item) error
}

// List is a list with its filters.
type List struct {
	lists.List
	Filters map[media.Type]*filter.Filter
	Target  media.Target
	Err     error // why it cannot be used, which does not stop the other lists

	Disabled bool // it only adds single titles that the user picks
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
	Backup   Ratings   // for what the first one does not give. It is optional
	Notifier interface {
		Send(ctx context.Context, event notify.Event) (delivered int, err error)
	}

	// Sent remembers messages, so that they are not repeated.
	Sent Sent
	// Saved has pointers to Sent and to the caches, which Store keeps for the next start.
	Saved map[string]any
	// Store is optional.
	Store interface {
		Load(parts map[string]any) error
		Save(parts map[string]any) error
		AddRun(run store.Run) error
	}
	// Progress is called when a list starts and after each item. It is optional.
	Progress func(list string, done, total int)

	restored bool // whether Saved was loaded
}

// Sent has what the user already knows.
type Sent struct {
	NearMisses map[media.Type]media.Index
	Problems   string          // of the last import
	Failures   map[string]bool // failed items, with the reason
}

// Options changes an import.
type Options struct {
	List       string // empty or "all" for every list
	DryRun     bool   // only tell what would happen
	NearMisses bool   // notify about items that only fail one check
	// Pick is a title that the user chose. Only this one is added, without checking the filter.
	Pick *media.Item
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
	existing media.Catalog
	excluded media.Index
}

var errStopped = errors.New("stopped before the end")

// Run imports the lists. The error is about lists and libraries that did not work. Problems with
// single items are only in the results.
func (i *Importer) Run(ctx context.Context, options Options) ([]Result, error) {
	selected := slices.DeleteFunc(slices.Clone(i.Lists), func(l List) bool { return l.Disabled })
	if options.List != "" && !strings.EqualFold(options.List, "all") {
		at := slices.IndexFunc(i.Lists, func(l List) bool { return strings.EqualFold(l.Name, options.List) })
		if at < 0 {
			return nil, fmt.Errorf("there is no list named %q", options.List)
		}
		selected = i.Lists[at : at+1]
		if selected[0].Disabled && options.Pick == nil {
			return nil, fmt.Errorf("the list %s is disabled", selected[0].Name)
		}
	}
	if len(selected) == 0 {
		i.Logger.Info().Msg("All lists are disabled, so there is nothing to import.")
		return nil, nil
	}

	i.restore()
	run := store.Run{Started: time.Now(), DryRun: options.DryRun, Single: options.Pick != nil}
	shelves, problems := i.connect(ctx, selected)
	var results []Result
	for _, list := range selected {
		found, err := i.runList(ctx, list, shelves, options)
		results = append(results, found...)
		if ctx.Err() != nil && err != nil {
			err = errStopped
		}
		run.Lists = append(run.Lists, record(list.Name, found, err))
		if err == nil {
			continue
		}
		if ctx.Err() != nil {
			problems = append(problems, errStopped)
			break
		}
		problems = append(problems, fmt.Errorf("list %s: %w", list.Name, err))
		if errors.Is(err, media.ErrRefused) {
			break // the other lists would fail too
		}
	}
	if options.Pick == nil { // the user sees the result of that
		i.sendNearMisses(ctx, options, results, shelves)
		i.sendSummary(ctx, options, notify.FinishAllFeeds, "", results)
		i.sendProblems(ctx, options, problems, results)
	}
	i.save(run, problems)
	return results, errors.Join(problems...)
}

// record prepares the results of a list for the history.
func record(name string, results []Result, err error) store.ListRun {
	list := store.ListRun{Name: name}
	if err != nil {
		list.Error = err.Error()
	}
	for _, r := range results {
		list.Items = append(list.Items, store.Item{
			Type: r.Item.Type, Title: r.Item.Title, Year: r.Item.Year, Imdb: r.Item.Imdb, Tmdb: r.Item.Tmdb, Tvdb: r.Item.Tvdb,
			Outcome: string(r.Outcome), Reason: r.Reason, Ratings: r.Item.Ratings,
			Poster: r.Item.About.Poster, Overview: r.Item.About.Overview, Genres: r.Item.Genre, Runtime: r.Item.Runtime,
		})
	}
	return list
}

// restore waits until the first import, because the importer before this one can still be saving.
func (i *Importer) restore() {
	if i.Store == nil || i.restored {
		return
	}
	i.restored = true
	if err := i.Store.Load(i.Saved); err != nil {
		i.Logger.Warn().Msg(err.Error())
	}
}

func (i *Importer) save(run store.Run, problems []error) {
	if i.Store == nil {
		return
	}
	run.Finished = time.Now()
	for _, problem := range problems {
		run.Problems = append(run.Problems, problem.Error())
	}
	if err := errors.Join(i.Store.Save(i.Saved), i.Store.AddRun(run)); err != nil {
		i.Logger.Warn().Err(err).Msg("The history and the data for the next start were not saved")
	}
}

func (i *Importer) progress(list string, done, total int) {
	if i.Progress != nil {
		i.Progress(list, done, total)
	}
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
	s := &shelf{library, media.Catalog{}, media.Index{}}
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
	i.progress(list.Name, 0, 0)
	if options.Pick != nil {
		return i.runItems(ctx, list, shelves, []media.Item{*options.Pick}, options)
	}
	i.send(ctx, options, notify.Event{Name: notify.StartFeed, List: list.Name})
	items, err := i.Reader.Read(ctx, list.List)
	if err != nil {
		return nil, err
	}
	results, err := i.runItems(ctx, list, shelves, items, options)
	if err == nil || errors.Is(err, errWaiting) {
		i.sendSummary(ctx, options, notify.FinishFeed, list.Name, results)
	}
	return results, err
}

func (i *Importer) runItems(ctx context.Context, list List, shelves map[media.Type]*shelf, items []media.Item, options Options) ([]Result, error) {
	i.Logger.Info().Str("list", list.Name).Int("items", len(items)).Msg("Processing list.")

	var results []Result
	var unknown error
	for n, item := range items {
		i.progress(list.Name, n, len(items))
		if n%prepared == 0 && options.Pick == nil {
			i.prepare(ctx, list, shelves, items[n:min(n+prepared, len(items))])
		}
		if shelves[item.Type] == nil {
			continue
		}
		result, err := i.runItem(ctx, list, shelves[item.Type], item, options)
		if errors.Is(err, errWaiting) {
			i.Logger.Info().Str("list", list.Name).Msgf("[WAITING] %s", item)
			unknown = cmp.Or(unknown, err)
			continue
		}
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
	return results, unknown
}

// runItem decides what to do with an item. An error stops the import.
func (i *Importer) runItem(ctx context.Context, list List, s *shelf, item media.Item, options Options) (Result, error) {
	j := &job{Importer: i, list: list, shelf: s, item: item, options: options}
	outcome, reason, err := j.run(ctx)
	switch {
	case err == nil:
	case ctx.Err() != nil || errors.Is(err, media.ErrRefused) || errors.Is(err, errWaiting):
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
	if j.options.Pick != nil {
		outcome, err = j.add(ctx)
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
	// The ratings need an ID, which feeds do not have, and rules for series can use what Sonarr knows.
	if j.item.Imdb == "" || j.item.Type == media.Series {
		if err := j.lookup(ctx); err != nil {
			return "", err
		}
	}
	return j.known(), nil
}

// known runs again after each step that can find a new ID.
func (j *job) known() Outcome {
	if found := j.shelf.existing.Find(j.item); found != nil {
		complete(&j.item, *found)
		// These are only to show, because the filters do not check what is in the library.
		anilist := j.item.Ratings.Anilist
		j.item.Ratings = found.Ratings
		j.item.Ratings.Anilist = anilist
		return Existing
	}
	if j.shelf.excluded.Has(j.item) {
		return Excluded
	}
	return ""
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
	// The rating services often have no runtime for new titles. Ask the library when that can make a difference.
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
	// Stopping in the middle would leave the user without knowing what was added.
	ctx = context.WithoutCancel(ctx)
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
	item.About.Overview = cmp.Or(found.About.Overview, item.About.Overview)
	item.About.Poster = cmp.Or(found.About.Poster, item.About.Poster)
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
	if i.Sent.NearMisses == nil {
		i.Sent.NearMisses = map[media.Type]media.Index{}
	}
	event := notify.Event{Name: notify.NearMisses}
	found := map[media.Type]media.Index{media.Movie: {}, media.Series: {}}
	for _, r := range results {
		// Another list can have other filters, and add it after all.
		if r.Outcome != NearMiss || i.Sent.NearMisses[r.Item.Type].Has(r.Item) || found[r.Item.Type].Has(r.Item) || shelves[r.Item.Type].existing.Find(r.Item) != nil {
			continue
		}
		found[r.Item.Type].Add(r.Item)
		event.Lines = append(event.Lines, notify.Line{Item: &r.Item, Text: r.Reason})
	}
	if len(event.Lines) == 0 || !i.send(ctx, options, event) {
		return
	}
	// The message has the first ones. The others are for the next import.
	for _, line := range event.Lines[:min(len(event.Lines), notify.MaxLines)] {
		if i.Sent.NearMisses[line.Item.Type] == nil {
			i.Sent.NearMisses[line.Item.Type] = media.Index{}
		}
		i.Sent.NearMisses[line.Item.Type].Add(*line.Item)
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
	if text != i.Sent.Problems {
		for _, problem := range problems {
			event.Lines = append(event.Lines, notify.Line{Text: problem.Error()})
		}
	}
	var failures []string
	for _, r := range results {
		failure := r.Item.String() + ": " + r.Reason
		if r.Outcome != Failed || i.Sent.Failures[failure] || slices.Contains(failures, failure) {
			continue
		}
		failures = append(failures, failure)
		event.Lines = append(event.Lines, notify.Line{Item: &r.Item, Text: r.Reason})
	}
	if (text == i.Sent.Problems && len(failures) == 0) || !i.send(ctx, options, event) {
		return
	}
	i.Sent.Problems = text
	if i.Sent.Failures == nil {
		i.Sent.Failures = map[string]bool{}
	}
	for _, failure := range failures {
		i.Sent.Failures[failure] = true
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
