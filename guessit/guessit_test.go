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
		{"The.Matrix.1999.1080p.BluRay.x264-GROUP", Guess{Type: Movie, Title: "The Matrix", Year: 1999, Season: 0, Episode: 0}},
		{"Blade.Runner.2049.2017.2160p.UHD.BluRay.x265-GRP", Guess{Type: Movie, Title: "Blade Runner 2049", Year: 2017, Season: 0, Episode: 0}},
		{"2001.A.Space.Odyssey.1968.1080p.BluRay-GRP", Guess{Type: Movie, Title: "2001 A Space Odyssey", Year: 1968, Season: 0, Episode: 0}},
		{"1917.2019.1080p.WEB-DL.DD5.1.x264-GRP", Guess{Type: Movie, Title: "1917", Year: 2019, Season: 0, Episode: 0}},
		{"2012.2009.720p.BluRay.x264", Guess{Type: Movie, Title: "2012", Year: 2009, Season: 0, Episode: 0}},
		{"S.W.A.T.2003.1080p.BluRay", Guess{Type: Movie, Title: "S.W.A.T.", Year: 2003, Season: 0, Episode: 0}},
		{"The Godfather Part II (1974)", Guess{Type: Movie, Title: "The Godfather Part II", Year: 1974, Season: 0, Episode: 0}},
		{"Dune", Guess{Type: Movie, Title: "Dune", Year: 0, Season: 0, Episode: 0}},
		{"www.site.org - Dune Part Two (2024) [1080p]", Guess{Type: Movie, Title: "Dune Part Two", Year: 2024, Season: 0, Episode: 0}},
		{"spider-man.2002.1080p.bluray.x264", Guess{Type: Movie, Title: "spider-man", Year: 2002, Season: 0, Episode: 0}},
		{"Apollo.13.1080p.BluRay.x264", Guess{Type: Movie, Title: "Apollo 13", Year: 0, Season: 0, Episode: 0}},
		{"Severance.S02E01.2160p.WEB-DL", Guess{Type: Episode, Title: "Severance", Year: 0, Season: 2, Episode: 1}},
		{"The.Last.of.Us.S01.COMPLETE.1080p", Guess{Type: Episode, Title: "The Last of Us", Year: 0, Season: 1, Episode: 0}},
		{"Battlestar.Galactica.2003.S01E02.720p", Guess{Type: Episode, Title: "Battlestar Galactica", Year: 2003, Season: 1, Episode: 2}},
		{"The.Daily.Show.2024.05.31.1080p.WEB", Guess{Type: Episode, Title: "The Daily Show", Year: 0, Season: 0, Episode: 0}},
		{"[SubsPlease] Sousou no Frieren - 28 (1080p) [ABCD1234].mkv", Guess{Type: Episode, Title: "Sousou no Frieren", Year: 0, Season: 0, Episode: 28}},
		{"The.Wire.Complete.Series.720p.BluRay", Guess{Type: Episode, Title: "The Wire", Year: 0, Season: 0, Episode: 0}},
	}
	for _, test := range tests {
		got := Parse(test.name)
		got.FullTitle, got.OtherTitle = "", "" // see TestMoreTitles
		if got != test.want {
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

func TestMoreTitles(t *testing.T) {
	for name, want := range map[string][3]string{
		"[Judas] Ao no Hako (Blue Box) - S02E11 [1080p][HEVC x265 10bit][Dual-Audio] (Weekly)": {"Ao no Hako", "Ao no Hako", "Blue Box"},
		"[Judas] Dragon Ball Super - Beerus - S01E11 [1080p][HEVC x265 10bit] (Weekly)":        {"Dragon Ball Super", "Dragon Ball Super Beerus", ""},
		"[Judas] Paripi Koumei (Ya Boy Kongming!) (Season 01) [BD 1080p] (Batch)":              {"Paripi Koumei", "Paripi Koumei", "Ya Boy Kongming!"},
		"[Judas] Ranma (2024) - S03E12 [1080p]":                                                {"Ranma", "Ranma", ""},
		"The.Office.(US).1x03.Health.Care.HDTV.XviD-LOL.avi":                                   {"The Office", "The Office", ""},
		"Matrix, The (1999)":        {"The Matrix", "The Matrix", ""},
		"Some.Show.S01E01.720p.WEB": {"Some Show", "Some Show", ""},
		"Some Movie (2020) (1080p)": {"Some Movie", "Some Movie", ""},
	} {
		guess := Parse(name)
		if got := [3]string{guess.Title, guess.FullTitle, guess.OtherTitle}; got != want {
			t.Errorf("%s\n got  %q\n want %q", name, got, want)
		}
	}
}
