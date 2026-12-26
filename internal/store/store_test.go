package store

import (
	"fmt"
	"os"
	"path/filepath"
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
		return Item{Type: media.Movie, Title: title, Year: 2020, Imdb: "tt1", Outcome: outcome, Reason: "why", Ratings: media.Ratings{Imdb: 7.5}}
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
		{Query{Limit: 10}, 10, 3 * maxRuns}, // the items of old imports are gone too
		{Query{Run: newest, Limit: 10}, 3, 3},
		{Query{Run: newest, Limit: 10, Offset: 2}, 1, 3},
		{Query{Run: newest, Outcome: "rejected", Limit: 1}, 1, 2},
		{Query{List: "b", Limit: 10}, 0, 0},
		{Query{Run: newest, Text: "0% o", Limit: 10}, 1, 1},
		{Query{Text: "%", List: "a", Limit: 1000}, maxRuns, maxRuns},
	} {
		items, total, err := db.Items(test.query)
		if err != nil || len(items) != test.items || total != test.total {
			t.Errorf("%+v: got %d of %d, %v", test.query, len(items), total, err)
		}
	}
	items, _, _ := db.Items(Query{Run: newest, Limit: 1})
	if i := items[0]; i.Title != "50% Off" || i.List != "a" || i.Ratings.Imdb != 7.5 || i.Imdb != "tt1" || i.Reason != "why" || i.Run != newest || i.Started.IsZero() {
		t.Errorf("got %+v", i)
	}
}

func TestPath(t *testing.T) {
	if got := Path("config/seekerr.bk.yaml"); got != "config/seekerr.bk.db" {
		t.Errorf("got %s", got)
	}
}
