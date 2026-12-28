package store

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lightglitch/seekerr/v2/internal/media"
)

func open(t *testing.T, path string) *DB {
	t.Helper()
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestState(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a b.db")
	words, number := map[string]bool{"a": true}, 5
	if err := open(t, path).Save(map[string]any{"words": &words, "number": &number}); err != nil {
		t.Fatal(err)
	}
	db := open(t, path) // also while the first one is open
	words, number = nil, 0
	if err := db.Load(map[string]any{"words": &words, "number": &number, "new": new(int)}); err != nil || !words["a"] || number != 5 {
		t.Errorf("got %v %v %v", words, number, err)
	}
	// The good part is used.
	var wrong []int
	number = 0
	if err := db.Load(map[string]any{"words": &wrong, "number": &number}); err == nil || number != 5 {
		t.Errorf("got %v %v", number, err)
	}
}

func TestBadFiles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.db")
	if err := os.WriteFile(path, []byte(strings.Repeat("not a database ", 100)), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(path); err == nil {
		t.Error("opened a file that is not a database")
	}
	if _, err := Open(filepath.Join(t.TempDir(), "missing", "a.db")); err == nil {
		t.Error("opened a file in a folder that does not exist")
	}
	newer := filepath.Join(t.TempDir(), "newer.db")
	if _, err := open(t, newer).db.Exec("PRAGMA user_version = 99"); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(newer); err == nil || !strings.Contains(err.Error(), "newer version") {
		t.Errorf("got %v", err)
	}
}

// history has more imports than it keeps.
func history(t *testing.T, start time.Time) *DB {
	t.Helper()
	db := open(t, filepath.Join(t.TempDir(), "a.db"))
	item := func(title, outcome string) Item {
		return Item{Type: media.Movie, Title: title, Year: 2020, Imdb: "tt" + title[:1], Outcome: outcome, Reason: "why", Ratings: media.Ratings{Imdb: 7.5}}
	}
	for i := range maxRuns + 5 {
		err := db.AddRun(Run{Started: start.Add(time.Duration(i) * time.Hour), Finished: start, DryRun: i%2 == 1, Problems: []string{"list b: broken"}, Lists: []ListRun{
			{Name: "a", Items: []Item{item("50% Off", "added"), item("Other", "rejected"), item("Third", "rejected")}},
			{Name: "b", Error: "broken"},
		}})
		if err != nil {
			t.Fatal(err)
		}
	}
	return db
}

func TestRuns(t *testing.T) {
	start := time.UnixMilli(1_700_000_000_000)
	runs, err := history(t, start).Runs()
	if err != nil || len(runs) != maxRuns {
		t.Fatalf("got %d runs, %v", len(runs), err)
	}
	newest := runs[0]
	if got := fmt.Sprint(newest.Lists); newest.ID != maxRuns+5 || !newest.Started.Equal(start.Add((maxRuns+4)*time.Hour)) || newest.DryRun || newest.Problems[0] != "list b: broken" ||
		got != "[{a  map[added:1 rejected:2] []} {b broken map[] []}]" {
		t.Errorf("got %+v", newest)
	}
}

func TestItems(t *testing.T) {
	const newest = maxRuns + 5
	db := history(t, time.Now())
	for _, test := range []struct {
		query        Query
		items, total int
	}{
		{Query{Limit: 10}, 3, 3}, // every import has the same ones
		{Query{Run: newest, Limit: 10}, 3, 3},
		{Query{Run: newest, Limit: 10, Offset: 2}, 1, 3},
		{Query{Run: newest, Outcome: "rejected", Limit: 1}, 1, 2},
		{Query{List: "b", Limit: 10}, 0, 0},
		{Query{Run: newest, Type: media.Movie, Limit: 10}, 3, 3},
		{Query{Type: media.Series, Limit: 10}, 0, 0},
		{Query{Run: newest, Text: "0% o", Limit: 10}, 1, 1},
		{Query{Text: "%", List: "a", Limit: 1000}, 1, 1},
	} {
		items, total, err := db.Items(test.query)
		if err != nil || len(items) != test.items || total != test.total {
			t.Errorf("%+v: got %d of %d, %v", test.query, len(items), total, err)
		}
	}
	items, _, _ := db.Items(Query{Run: newest, Limit: 1})
	if i := items[0]; i.Title != "50% Off" || i.List != "a" || i.Ratings.Imdb != 7.5 || i.Imdb != "tt5" || i.Reason != "why" || i.Run != newest || i.Started.IsZero() {
		t.Errorf("got %+v", i)
	}
}

func TestItemsAreNotRepeated(t *testing.T) {
	start := time.UnixMilli(1_700_000_000_000)
	db := open(t, filepath.Join(t.TempDir(), "a.db"))
	at := func(hours int) time.Time { return start.Add(time.Duration(hours) * time.Hour) }
	near := Item{Type: media.Movie, Title: "x", Imdb: "tt1", Outcome: "near miss", Reason: "old"}
	unknown := Item{Type: media.Series, Title: "no ID", Outcome: "failed"}
	newer, added, other := near, near, unknown
	newer.Reason, added.Outcome, other.Title = "new", "added", "another"
	for i, lists := range [][]ListRun{
		{{Name: "a", Items: []Item{near, unknown}}},
		{{Name: "a", Items: []Item{near, unknown, other}}, {Name: "b", Items: []Item{near}}},
		{{Name: "a", Items: []Item{newer}}},
		{{Name: "a", Items: []Item{added}}},
	} {
		if err := db.AddRun(Run{Started: at(i), Lists: lists}); err != nil {
			t.Fatal(err)
		}
	}
	items, total, err := db.Items(Query{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, i := range items {
		got = append(got, fmt.Sprint(i.List, " ", i.Title, " ", i.Outcome, " ", i.Reason, " ", i.Times, " ", i.Since.Sub(start).Hours(), "-", i.Started.Sub(start).Hours()))
	}
	want := []string{"a x added old 1 3-3", "a x near miss new 3 0-2", "a no ID failed  2 0-1", "a another failed  1 1-1", "b x near miss old 1 1-1"}
	if total != len(want) || !slices.Equal(got, want) {
		t.Errorf("got %d: %q", total, got)
	}
	if one, _, err := db.Items(Query{Run: 1, Text: "x", Limit: 10}); err != nil || len(one) != 1 || one[0].Times != 1 || one[0].Reason != "old" {
		t.Errorf("one import: got %+v, %v", one, err)
	}
}

func TestClear(t *testing.T) {
	db := history(t, time.Now())
	if err := db.Save(map[string]any{"words": "kept"}); err != nil {
		t.Fatal(err)
	}
	if err := db.Clear(); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"runs", "lists", "items", "titles"} {
		var rows int
		if err := db.db.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&rows); err != nil || rows != 0 {
			t.Errorf("%s has %d rows, %v", table, rows, err)
		}
	}
	var words string
	if err := db.Load(map[string]any{"words": &words}); err != nil || words != "kept" {
		t.Errorf("got %q, %v", words, err)
	}
	if err := db.AddRun(Run{}); err != nil { // the page sees that it is a new one
		t.Fatal(err)
	}
	if last, err := db.LastRun(); err != nil || last != maxRuns+6 {
		t.Errorf("got the import %d, %v", last, err)
	}
}

func TestPath(t *testing.T) {
	if got := Path("config/seekerr.bk.yaml"); got != "config/seekerr.bk.db" {
		t.Errorf("got %s", got)
	}
}

func TestItemsOfOneType(t *testing.T) {
	db := open(t, filepath.Join(t.TempDir(), "x.db"))
	items := []Item{{Type: media.Movie, Title: "x"}, {Type: media.Series, Title: "y"}, {Type: media.Movie, Title: "z"}}
	if err := db.AddRun(Run{Lists: []ListRun{{Name: "a", Items: items}}}); err != nil {
		t.Fatal(err)
	}
	found, total, err := db.Items(Query{Type: media.Series, Limit: 10})
	if err != nil || total != 1 || len(found) != 1 || found[0].Title != "y" {
		t.Errorf("got %+v of %d, %v", found, total, err)
	}
}

func TestTitlesAreSavedOnce(t *testing.T) {
	db := open(t, filepath.Join(t.TempDir(), "a.db"))
	add := func(items ...Item) {
		t.Helper()
		if err := db.AddRun(Run{Lists: []ListRun{{Name: "a", Items: items}}}); err != nil {
			t.Fatal(err)
		}
	}
	movie := Item{Type: media.Movie, Title: "x", Tmdb: 5}
	series := Item{Type: media.Series, Title: "y", Tmdb: 5, Overview: "Other"} // TMDB numbers them separately
	full := movie
	full.Overview, full.Poster, full.Genres, full.Runtime = "Story", "https://p", []string{"Drama", "Crime"}, 90
	add(full, series, Item{Type: media.Movie, Title: "no ID", Overview: "lost"})
	add(movie) // without details, which must not remove the ones from before
	items, _, err := db.Items(Query{Limit: 10})
	if err != nil || len(items) != 3 {
		t.Fatalf("got %+v, %v", items, err)
	}
	for _, i := range items[:1] {
		if i.Overview != "Story" || i.Poster != "https://p" || fmt.Sprint(i.Genres) != "[Drama Crime]" || i.Runtime != 90 {
			t.Errorf("got %+v", i)
		}
	}
	if items[1].Overview != "Other" || items[2].Overview != "" || items[2].Genres == nil {
		t.Errorf("got %+v", items[1:])
	}
	for range maxRuns {
		add(series)
	}
	var titles int
	if err := db.db.QueryRow("SELECT COUNT(*) FROM titles").Scan(&titles); err != nil || titles != 1 {
		t.Errorf("%d titles are left, %v", titles, err)
	}
}

func TestItemsInTheLibrary(t *testing.T) {
	db := open(t, filepath.Join(t.TempDir(), "a.db"))
	near := Item{Type: media.Movie, Title: "x", Imdb: "tt1", Outcome: "near miss"}
	added, other, unknown := near, near, near
	added.Outcome, other.Imdb, unknown.Imdb = "added", "tt2", ""
	for _, items := range [][]Item{{near, other, unknown}, {added}, {near}} { // it was removed from Radarr before the last one
		if err := db.AddRun(Run{Lists: []ListRun{{Name: "a", Items: items}}}); err != nil {
			t.Fatal(err)
		}
	}
	var got []bool
	for run := 3; run > 0; run-- {
		items, _, err := db.Items(Query{Run: int64(run), Limit: 10})
		if err != nil {
			t.Fatal(err)
		}
		for _, i := range items {
			got = append(got, i.InLibrary)
		}
	}
	if fmt.Sprint(got) != "[false true true false false]" {
		t.Errorf("got %v", got)
	}
	if one, total, err := db.Items(Query{ID: 2, Limit: 10}); err != nil || total != 1 || one[0].Imdb != "tt2" {
		t.Errorf("got %+v, %v", one, err)
	}
}

func TestOldDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.db")
	all := schema
	schema = all[:1]
	db, err := Open(path)
	schema = all
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.db.Exec(`INSERT INTO runs VALUES (1, 0, 0, 0, '[]');
		INSERT INTO items (run, list, type, title, year, imdb, tmdb, tvdb, outcome, reason, ratings) VALUES (1, 'a', 'movie', 'Old', 2020, 'tt1', 0, 0, 'added', '', '{}')`); err != nil {
		t.Fatal(err)
	}
	_ = db.Close()
	items, _, err := open(t, path).Items(Query{Limit: 1})
	if err != nil || len(items) != 1 || items[0].Title != "Old" {
		t.Errorf("got %+v, %v", items, err)
	}
}
