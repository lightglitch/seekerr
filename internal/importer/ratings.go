package importer

import (
	"cmp"
	"context"
	"errors"
	"fmt"

	"github.com/lightglitch/seekerr/v2/internal/media"
)

// errWaiting is for items that cannot be judged now, because a service refused to give their
// ratings. The next import tries them again.
var errWaiting = errors.New("some titles wait for the next import")

func waiting(err error) error {
	// Without the refusal as a cause, which would stop the import.
	return fmt.Errorf("%w, because %v", errWaiting, err)
}

func (j *job) rate(ctx context.Context) error {
	for n, ratings := range j.Ratings {
		err := ratings.Enrich(ctx, &j.item)
		if n == 0 && j.Backup != nil {
			err = j.askBackup(ctx, err)
		}
		// The filter decides about items without ratings.
		if err != nil && !errors.Is(err, media.ErrNotFound) {
			return err
		}
	}
	return nil
}

// askBackup asks the backup when the first service refused, does not know the item or misses
// something important. A score that is unknown because of an error must never end in an addition.
func (j *job) askBackup(ctx context.Context, first error) error {
	refused := errors.Is(first, media.ErrRefused)
	switch {
	case refused && j.list.Filters[j.item.Type].NeedsMdblist():
		return waiting(first)
	case first != nil && !refused && !errors.Is(first, media.ErrNotFound):
		return first
	case first == nil && rated(j.item):
		return nil
	}
	found := media.Item{Type: j.item.Type, Imdb: j.item.Imdb}
	err := j.Backup.Enrich(ctx, &found)
	switch {
	case err == nil:
		merge(&j.item, found)
		return nil
	case refused && errors.Is(err, media.ErrRefused):
		return errors.Join(first, err)
	case refused && errors.Is(err, media.ErrNotFound):
		return waiting(first)
	case errors.Is(err, media.ErrRefused):
		return waiting(err)
	}
	return err
}

// rated tells if an item has what most filters check.
func rated(item media.Item) bool {
	return item.Ratings.Imdb > 0 && len(item.Genre) > 0 && len(item.Language) > 0
}

// merge fills in what the item does not have.
func merge(item *media.Item, found media.Item) {
	to, from := &item.Ratings, found.Ratings
	to.Imdb = cmp.Or(to.Imdb, from.Imdb)
	to.Metacritic = cmp.Or(to.Metacritic, from.Metacritic)
	to.RottenTomatoes = cmp.Or(to.RottenTomatoes, from.RottenTomatoes)
	item.CountRatings = to.Critics()
	item.ImdbVotes = cmp.Or(item.ImdbVotes, found.ImdbVotes)
	item.Year = cmp.Or(item.Year, found.Year)
	item.Runtime = cmp.Or(item.Runtime, found.Runtime)
	item.Seasons = cmp.Or(item.Seasons, found.Seasons)
	if len(item.Genre) == 0 {
		item.Genre = found.Genre
	}
	if len(item.Language) == 0 {
		item.Language = found.Language
	}
	item.About.Overview = cmp.Or(item.About.Overview, found.About.Overview)
	item.About.Poster = cmp.Or(item.About.Poster, found.About.Poster)
}

// prepared is how many items get their ratings together. More would leave the progress still.
const prepared = 50

// prepare saves calls to the services that can rate many items at once. Problems do not matter
// here, because each item then finds them again.
func (i *Importer) prepare(ctx context.Context, list List, shelves map[media.Type]*shelf, items []media.Item) {
	if len(i.Ratings) == 0 {
		return
	}
	service, ok := i.Ratings[0].(preparer)
	if !ok {
		return
	}
	var unknown []media.Item
	for _, item := range items {
		if shelves[item.Type] == nil {
			continue
		}
		j := &job{Importer: i, list: list, shelf: shelves[item.Type], item: item}
		outcome, err := j.identify(ctx)
		if err != nil && !errors.Is(err, media.ErrNotFound) {
			break // such as when Radarr is down, which can be slow for each item
		}
		if err == nil && outcome == "" {
			unknown = append(unknown, j.item)
		}
	}
	if err := service.Prepare(ctx, unknown); err != nil {
		i.Logger.Debug().Err(err).Msg("The ratings of many titles did not come together")
	}
}
