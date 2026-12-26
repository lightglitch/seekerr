// SPDX-License-Identifier: LGPL-3.0-or-later

package guessit

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// normalize ignores case and separators, like GuessIt's own test runner.
func normalize(s string) string { return strings.ToLower(clean(s)) }

// TestReference runs the names from GuessIt's own test suite. Some differences are on purpose, see
// README.md, so it checks a minimum. Run with -v to list every difference.
func TestReference(t *testing.T) {
	data, err := os.ReadFile("testdata/guessit.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name, Type, Title     string
		Year, Season, Episode int
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	total, passed := map[string]int{}, map[string]int{}
	for _, c := range cases {
		g := Parse(c.Name)
		total[c.Type]++
		if normalize(g.Title) == normalize(c.Title) && (c.Type == "" || string(g.Type) == c.Type) && (c.Year == 0 || g.Year == c.Year) {
			passed[c.Type]++
		} else {
			t.Logf("%s\n   want %s %q %d\n   got  %s %q %d", c.Name, c.Type, c.Title, c.Year, g.Type, g.Title, g.Year)
		}
	}
	t.Logf("passed %v of %v", passed, total)
	for _, kind := range []Type{Movie, Episode} {
		if share := 100 * passed[string(kind)] / total[string(kind)]; share < 88 {
			t.Errorf("only %d%% of the %s names match GuessIt, run with -v to see why", share, kind)
		}
	}
}

func TestParse(t *testing.T) {
	tests := []struct {
		name string
		want Guess
	}{
		{"The.Matrix.1999.1080p.BluRay.x264-GROUP", Guess{Movie, "The Matrix", 1999, 0, 0}},
		{"Blade.Runner.2049.2017.2160p.UHD.BluRay.x265-GRP", Guess{Movie, "Blade Runner 2049", 2017, 0, 0}},
		{"2001.A.Space.Odyssey.1968.1080p.BluRay-GRP", Guess{Movie, "2001 A Space Odyssey", 1968, 0, 0}},
		{"1917.2019.1080p.WEB-DL.DD5.1.x264-GRP", Guess{Movie, "1917", 2019, 0, 0}},
		{"2012.2009.720p.BluRay.x264", Guess{Movie, "2012", 2009, 0, 0}},
		{"S.W.A.T.2003.1080p.BluRay", Guess{Movie, "S.W.A.T.", 2003, 0, 0}},
		{"The Godfather Part II (1974)", Guess{Movie, "The Godfather Part II", 1974, 0, 0}},
		{"Dune", Guess{Movie, "Dune", 0, 0, 0}},
		{"www.site.org - Dune Part Two (2024) [1080p]", Guess{Movie, "Dune Part Two", 2024, 0, 0}},
		{"spider-man.2002.1080p.bluray.x264", Guess{Movie, "spider-man", 2002, 0, 0}},
		{"Apollo.13.1080p.BluRay.x264", Guess{Movie, "Apollo 13", 0, 0, 0}},
		{"Severance.S02E01.2160p.WEB-DL", Guess{Episode, "Severance", 0, 2, 1}},
		{"The.Last.of.Us.S01.COMPLETE.1080p", Guess{Episode, "The Last of Us", 0, 1, 0}},
		{"Battlestar.Galactica.2003.S01E02.720p", Guess{Episode, "Battlestar Galactica", 2003, 1, 2}},
		{"The.Daily.Show.2024.05.31.1080p.WEB", Guess{Episode, "The Daily Show", 0, 0, 0}},
		{"[SubsPlease] Sousou no Frieren - 28 (1080p) [ABCD1234].mkv", Guess{Episode, "Sousou no Frieren", 0, 0, 28}},
		{"The.Wire.Complete.Series.720p.BluRay", Guess{Episode, "The Wire", 0, 0, 0}},
	}
	for _, test := range tests {
		if got := Parse(test.name); got != test.want {
			t.Errorf("%s\n got  %+v\n want %+v", test.name, got, test.want)
		}
	}
}

func FuzzParse(f *testing.F) {
	for _, name := range []string{"", ".", "[]", "[1][2]", "S01E01", "1999", "a.(2000", "【】", "第1季", "\xff.2000"} {
		f.Add(name)
	}
	f.Fuzz(func(t *testing.T, name string) { Parse(name) })
}
