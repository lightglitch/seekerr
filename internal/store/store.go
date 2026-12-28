// Package store keeps caches, sent messages and the history of imports in a SQLite database next to
// the configuration.
package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite" // the driver

	"github.com/lightglitch/seekerr/v2/internal/media"
)

// maxRuns is how many imports stay in the history.
const maxRuns = 100

const genreSeparator = ", "

// schema has one entry for each version of the database. Only add new ones.
var schema = []string{`
	CREATE TABLE state (name TEXT PRIMARY KEY, value TEXT NOT NULL);
	CREATE TABLE runs (
		id INTEGER PRIMARY KEY AUTOINCREMENT, started INTEGER NOT NULL, finished INTEGER NOT NULL,
		dry_run INTEGER NOT NULL, problems TEXT NOT NULL
	);
	CREATE TABLE lists (
		run INTEGER NOT NULL REFERENCES runs ON DELETE CASCADE, name TEXT NOT NULL, error TEXT NOT NULL,
		PRIMARY KEY (run, name)
	);
	CREATE TABLE items (
		id INTEGER PRIMARY KEY, run INTEGER NOT NULL REFERENCES runs ON DELETE CASCADE, list TEXT NOT NULL,
		type TEXT NOT NULL, title TEXT NOT NULL, year INTEGER NOT NULL,
		imdb TEXT NOT NULL, tmdb INTEGER NOT NULL, tvdb INTEGER NOT NULL,
		outcome TEXT NOT NULL, reason TEXT NOT NULL, ratings TEXT NOT NULL
	);
	CREATE INDEX items_run ON items (run, list);`, `
	ALTER TABLE items ADD COLUMN key TEXT GENERATED ALWAYS AS (CASE
		WHEN imdb <> '' THEN type || ':' || imdb
		WHEN tmdb <> 0 THEN type || ':tmdb:' || tmdb
		WHEN tvdb <> 0 THEN type || ':tvdb:' || tvdb
		ELSE '' END) VIRTUAL;
	CREATE TABLE titles (
		key TEXT PRIMARY KEY, poster TEXT NOT NULL, overview TEXT NOT NULL, genres TEXT NOT NULL, runtime INTEGER NOT NULL
	);`, `
	CREATE INDEX items_key ON items (key);
	ALTER TABLE runs ADD COLUMN single INTEGER NOT NULL DEFAULT 0;`,
}

// DB is the database. It can be used by many goroutines.
type DB struct{ db *sql.DB }

// Path returns the database of a configuration: "seekerr.yaml" has "seekerr.db".
func Path(config string) string {
	return strings.TrimSuffix(config, filepath.Ext(config)) + ".db"
}

// Open opens or creates a database.
func Open(path string) (*DB, error) {
	// SQLite would create a file that everybody can read.
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	_ = file.Close()
	// Another seekerr can use the same file, so wait for it.
	db, err := sql.Open("sqlite", "file:"+strings.ReplaceAll(filepath.ToSlash(path), "?", "%3f")+"?_pragma=busy_timeout(10000)&_pragma=foreign_keys(1)&_txlock=immediate")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	s := &DB{db}
	if err := s.write(migrate); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("opening %s: %w", path, err)
	}
	return s, nil
}

func migrate(tx *sql.Tx) error {
	var version int
	if err := tx.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	if version > len(schema) {
		return errors.New("it belongs to a newer version of seekerr")
	}
	for ; version < len(schema); version++ {
		if _, err := tx.Exec(schema[version] + fmt.Sprintf("; PRAGMA user_version = %d", version+1)); err != nil {
			return err
		}
	}
	return nil
}

// Close closes the database.
func (s *DB) Close() error { return s.db.Close() }

func (s *DB) write(change func(*sql.Tx) error) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	if err := change(tx); err != nil {
		return errors.Join(err, tx.Rollback())
	}
	return tx.Commit()
}

// Load fills parts, which are pointers, with the saved values. The ones that cannot be read stay
// as they are.
func (s *DB) Load(parts map[string]any) error {
	var problems []error
	for name, part := range parts {
		var value []byte
		err := s.db.QueryRow("SELECT value FROM state WHERE name = ?", name).Scan(&value)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err == nil {
			err = json.Unmarshal(value, part)
		}
		if err != nil {
			problems = append(problems, fmt.Errorf("ignoring the saved %s: %w", name, err))
		}
	}
	return errors.Join(problems...)
}

// Save writes parts, to load them after a restart.
func (s *DB) Save(parts map[string]any) error {
	return s.write(func(tx *sql.Tx) error {
		for name, part := range parts {
			value, err := json.Marshal(part)
			if err != nil {
				return err
			}
			if _, err := tx.Exec("INSERT INTO state VALUES (?, ?) ON CONFLICT DO UPDATE SET value = excluded.value", name, string(value)); err != nil {
				return err
			}
		}
		return nil
	})
}

// Run is an import.
type Run struct {
	ID       int64     `json:"id"`
	Started  time.Time `json:"started"`
	Finished time.Time `json:"finished"`
	DryRun   bool      `json:"dryRun"`
	Single   bool      `json:"single"`   // only one title, which the user chose
	Problems []string  `json:"problems"` // of libraries and lists
	Lists    []ListRun `json:"lists"`
}

// ListRun is what an import did with a list.
type ListRun struct {
	Name   string         `json:"name"`
	Error  string         `json:"error"`
	Counts map[string]int `json:"counts"` // items by outcome, only when reading
	Items  []Item         `json:"-"`      // only when writing
}

// Item is what an import did with an item.
type Item struct {
	ID      int64         `json:"id"`
	Run     int64         `json:"run"`
	Started time.Time     `json:"started"`
	DryRun  bool          `json:"dryRun"`
	List    string        `json:"list"`
	Type    media.Type    `json:"type"`
	Title   string        `json:"title"`
	Year    int           `json:"year"`
	Imdb    string        `json:"imdb"`
	Tmdb    int           `json:"tmdb"`
	Tvdb    int           `json:"tvdb"`
	Outcome string        `json:"outcome"`
	Reason  string        `json:"reason"`
	Ratings media.Ratings `json:"ratings"`
	// InLibrary tells if this or a later import added the title or found it in the library.
	InLibrary bool `json:"inLibrary"`
	// Times is how many imports had this result for the title, in the same list. Since is the first one.
	// The other fields are of the newest one.
	Times int       `json:"times"`
	Since time.Time `json:"since"`

	// These are saved once for each title, and can be unknown.
	Poster   string   `json:"poster"`
	Overview string   `json:"overview"`
	Genres   []string `json:"genres"`
	Runtime  int      `json:"runtime"` // in minutes
}

// AddRun adds an import to the history, and removes the oldest ones.
func (s *DB) AddRun(run Run) error {
	return s.write(func(tx *sql.Tx) error {
		problems, err := json.Marshal(run.Problems)
		if err != nil {
			return err
		}
		added, err := tx.Exec("INSERT INTO runs (started, finished, dry_run, problems, single) VALUES (?, ?, ?, ?, ?)",
			run.Started.UnixMilli(), run.Finished.UnixMilli(), run.DryRun, string(problems), run.Single)
		if err != nil {
			return err
		}
		id, err := added.LastInsertId()
		if err != nil {
			return err
		}
		insert, err := tx.Prepare(`INSERT INTO items (run, list, type, title, year, imdb, tmdb, tvdb, outcome, reason, ratings)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
		if err != nil {
			return err
		}
		defer func() { _ = insert.Close() }()
		describe, err := tx.Prepare(`INSERT INTO titles SELECT key, ?, ?, ?, ? FROM items WHERE id = ? AND key <> ''
			ON CONFLICT DO UPDATE SET
				poster = COALESCE(NULLIF(excluded.poster, ''), poster), overview = COALESCE(NULLIF(excluded.overview, ''), overview),
				genres = COALESCE(NULLIF(excluded.genres, ''), genres), runtime = COALESCE(NULLIF(excluded.runtime, 0), runtime)`)
		if err != nil {
			return err
		}
		defer func() { _ = describe.Close() }()
		for _, list := range run.Lists {
			if _, err := tx.Exec("INSERT INTO lists VALUES (?, ?, ?)", id, list.Name, list.Error); err != nil {
				return err
			}
			for _, i := range list.Items {
				ratings, err := json.Marshal(i.Ratings)
				if err != nil {
					return err
				}
				added, err := insert.Exec(id, list.Name, i.Type, i.Title, i.Year, i.Imdb, i.Tmdb, i.Tvdb, i.Outcome, i.Reason, string(ratings))
				if err != nil {
					return err
				}
				item, err := added.LastInsertId()
				if err != nil {
					return err
				}
				if _, err := describe.Exec(i.Poster, i.Overview, strings.Join(i.Genres, genreSeparator), i.Runtime, item); err != nil {
					return err
				}
			}
		}
		if _, err = tx.Exec("DELETE FROM runs WHERE id <= ?", id-maxRuns); err != nil {
			return err
		}
		_, err = tx.Exec("DELETE FROM titles WHERE key NOT IN (SELECT key FROM items)")
		return err
	})
}
