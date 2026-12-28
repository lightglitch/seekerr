package store

import (
	"database/sql"
	"encoding/json"
	"strings"
	"time"

	"github.com/lightglitch/seekerr/v2/internal/media"
)

// LastRun returns the ID of the newest import, or 0.
func (s *DB) LastRun() (id int64, err error) {
	err = s.db.QueryRow("SELECT COALESCE(MAX(id), 0) FROM runs").Scan(&id)
	return id, err
}

// Runs returns the imports, newest first.
func (s *DB) Runs() ([]Run, error) {
	runs, err := collect(s.db, func(scan func(...any) error) (r Run, err error) {
		var started, finished int64
		var problems []byte
		if err := scan(&r.ID, &started, &finished, &r.DryRun, &problems, &r.Single); err != nil {
			return r, err
		}
		r.Started, r.Finished = time.UnixMilli(started), time.UnixMilli(finished)
		return r, json.Unmarshal(problems, &r.Problems)
	}, "SELECT id, started, finished, dry_run, problems, single FROM runs ORDER BY id DESC")
	if err != nil {
		return nil, err
	}
	type count struct {
		run                  int64
		list, error, outcome string
		items                int
	}
	counts, err := collect(s.db, func(scan func(...any) error) (c count, err error) {
		return c, scan(&c.run, &c.list, &c.error, &c.outcome, &c.items)
	}, `SELECT lists.run, lists.name, lists.error, COALESCE(items.outcome, ''), COUNT(items.id)
		FROM lists LEFT JOIN items ON items.run = lists.run AND items.list = lists.name
		GROUP BY lists.run, lists.name, items.outcome ORDER BY lists.run DESC, lists.name`)
	if err != nil {
		return nil, err
	}
	at := map[int64]int{}
	for i := range runs {
		at[runs[i].ID] = i
	}
	for _, c := range counts {
		i, ok := at[c.run]
		if !ok { // added in the meantime
			continue
		}
		run := &runs[i]
		if n := len(run.Lists); n == 0 || run.Lists[n-1].Name != c.list {
			run.Lists = append(run.Lists, ListRun{Name: c.list, Error: c.error, Counts: map[string]int{}})
		}
		if c.outcome != "" {
			run.Lists[len(run.Lists)-1].Counts[c.outcome] = c.items
		}
	}
	return runs, nil
}

// Query selects items. Empty fields match everything.
type Query struct {
	ID, Run             int64
	List, Outcome, Text string
	Type                media.Type
	Limit, Offset       int
}

// Items returns the items of the history, from the newest import to the oldest, and how many there are.
// Every import judges the same titles again, so a title is there once for each list and outcome.
func (s *DB) Items(q Query) (items []Item, total int, err error) {
	const found = `WITH found AS (
		SELECT MAX(id) AS newest, COUNT(DISTINCT run) AS times, MIN(run) AS first FROM items
		WHERE (?1 = 0 OR run = ?1) AND (?2 = '' OR list = ?2) AND (?3 = '' OR outcome = ?3)
			AND (?4 = '' OR instr(lower(title), lower(?4)) > 0) AND (?5 = 0 OR id = ?5) AND (?6 = '' OR type = ?6)
		GROUP BY list, outcome, CASE key WHEN '' THEN type || ':' || year || ':' || title ELSE key END) `
	if err := s.db.QueryRow(found+"SELECT COUNT(*) FROM found", q.Run, q.List, q.Outcome, q.Text, q.ID, q.Type).Scan(&total); err != nil {
		return nil, 0, err
	}
	items, err = collect(s.db, func(scan func(...any) error) (i Item, err error) {
		var started, since int64
		var ratings []byte
		var genres string
		if err := scan(&i.ID, &i.Run, &started, &i.DryRun, &i.List, &i.Type, &i.Title, &i.Year, &i.Imdb, &i.Tmdb, &i.Tvdb, &i.Outcome, &i.Reason, &ratings,
			&i.Poster, &i.Overview, &genres, &i.Runtime, &i.Times, &since, &i.InLibrary); err != nil {
			return i, err
		}
		i.Started, i.Since, i.Genres = time.UnixMilli(started), time.UnixMilli(since), []string{}
		if genres != "" {
			i.Genres = strings.Split(genres, genreSeparator)
		}
		return i, json.Unmarshal(ratings, &i.Ratings)
	}, found+`SELECT items.id, run, runs.started, runs.dry_run, list, type, title, year, imdb, tmdb, tvdb, outcome, reason, ratings,
		COALESCE(poster, ''), COALESCE(overview, ''), COALESCE(genres, ''), COALESCE(runtime, 0), times, oldest.started,
		EXISTS (SELECT 1 FROM items other WHERE other.key = items.key AND other.key <> '' AND other.run >= items.run
			AND other.outcome IN ('added', 'existing'))
		FROM found JOIN items ON items.id = newest JOIN runs ON runs.id = items.run JOIN runs oldest ON oldest.id = first
		LEFT JOIN titles ON titles.key = items.key
		ORDER BY run DESC, items.id LIMIT ?7 OFFSET ?8`, q.Run, q.List, q.Outcome, q.Text, q.ID, q.Type, q.Limit, q.Offset)
	return items, total, err
}

// Clear removes every import. New ones still get higher IDs, and the saved answers and messages stay.
func (s *DB) Clear() error {
	return s.write(func(tx *sql.Tx) error {
		if _, err := tx.Exec("DELETE FROM runs"); err != nil { // with their lists and items
			return err
		}
		_, err := tx.Exec("DELETE FROM titles")
		return err
	})
}

// collect reads all rows.
func collect[T any](db *sql.DB, read func(scan func(...any) error) (T, error), query string, args ...any) (all []T, err error) {
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		one, err := read(rows.Scan)
		if err != nil {
			return nil, err
		}
		all = append(all, one)
	}
	return all, rows.Err()
}
