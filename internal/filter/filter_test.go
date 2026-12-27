package filter

import (
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/lightglitch/seekerr/v2/internal/media"
)

func ptr[T any](v T) *T { return &v }

func reject(t *testing.T, cfg Config, item media.Item) string {
	t.Helper()
	f, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	reason, _ := f.Reject(item)
	return reason
}

// fieldNames lists the fields of a struct, with the ones inside embedded and nested structs.
func fieldNames(t reflect.Type, prefix string) []string {
	var names []string
	for i := range t.NumField() {
		field := t.Field(i)
		switch {
		case field.Tag.Get("expr") == "-": // not for rules
		case field.Anonymous:
			names = append(names, fieldNames(field.Type, prefix)...)
		case field.Type.Kind() == reflect.Struct:
			names = append(names, fieldNames(field.Type, field.Name+".")...)
		default:
			names = append(names, prefix+field.Name)
		}
	}
	return names
}

func TestSettings(t *testing.T) {
	type ratings = media.Ratings
	tests := []struct {
		setting   string
		cfg       Config
		good, bad media.Item
		reason    string
	}{
		{"MinImdb", Config{MinImdb: ptr(7.0)}, media.Item{Ratings: ratings{Imdb: 7}}, media.Item{Ratings: ratings{Imdb: 6.9}}, "IMDb rating 6.9 is below 7.0"},
		{"MinImdb", Config{MinImdb: ptr(7.0)}, media.Item{Ratings: ratings{Imdb: 9}}, media.Item{}, "IMDb rating 0.0"},
		{"MinVotes", Config{MinVotes: ptr(1000)}, media.Item{ImdbVotes: 1000}, media.Item{ImdbVotes: 999}, "IMDb votes 999 is below 1000"},
		{"MinMetacritic", Config{MinMetacritic: ptr(60)}, media.Item{Ratings: ratings{Metacritic: 60}}, media.Item{Ratings: ratings{Metacritic: 59}}, "Metacritic 59 is below 60"},
		{"MinRottenTomatoes", Config{MinRottenTomatoes: ptr(70)}, media.Item{Ratings: ratings{RottenTomatoes: 70}}, media.Item{Ratings: ratings{RottenTomatoes: 69}}, "Rotten Tomatoes 69 is below 70"},
		{"MinTrakt", Config{MinTrakt: ptr(70)}, media.Item{Ratings: ratings{Trakt: 70}}, media.Item{Ratings: ratings{Trakt: 69}}, "Trakt 69 is below 70"},
		{"MinLetterboxd", Config{MinLetterboxd: ptr(3.5)}, media.Item{Ratings: ratings{Letterboxd: 3.5}}, media.Item{Ratings: ratings{Letterboxd: 3.4}}, "Letterboxd 3.4 is below 3.5"},
		{"MinAnilist", Config{MinAnilist: ptr(75)}, media.Item{Ratings: ratings{Anilist: 75}}, media.Item{Ratings: ratings{Anilist: 74}}, "AniList 74 is below 75"},
		{"MinScores", Config{MinScores: ptr(2)}, media.Item{Ratings: ratings{Imdb: 8, Trakt: 80}}, media.Item{Ratings: ratings{Imdb: 8}}, "1 sites have a score, less than 2"},
		{"MinRuntime", Config{MinRuntime: ptr(60)}, media.Item{Runtime: 60}, media.Item{Runtime: 59}, "runtime 59 is below 60"},
		{"MinYear", Config{MinYear: ptr(2000)}, media.Item{Year: 2000}, media.Item{Year: 1999}, "year 1999 is below 2000"},
		{"MinUserRating", Config{MinUserRating: ptr(4.0)}, media.Item{UserRating: 4}, media.Item{UserRating: 3.5}, "user rating 3.5 is below 4.0"},
		{"Genres", Config{Genres: []string{"drama", "Comedy"}}, media.Item{Genre: []string{"Crime", "Drama"}}, media.Item{Genre: []string{"Horror"}}, "none of the wanted genres"},
		{"ExcludeGenres", Config{ExcludeGenres: []string{"horror"}}, media.Item{Genre: []string{"Drama"}}, media.Item{Genre: []string{"Drama", "Horror"}}, "excluded genre Horror"},
		{"Exclude", Config{Exclude: []string{"Year < 2000", "Runtime > 200"}}, media.Item{Year: 2001}, media.Item{Year: 2001, Runtime: 201}, "rule: Runtime > 200"},
	}
	tested := map[string]bool{"Limit": true} // it has its own test
	for _, test := range tests {
		tested[test.setting] = true
		if reflect.ValueOf(test.cfg).FieldByName(test.setting).IsNil() {
			t.Errorf("the test of %s does not set it", test.setting)
		}
		if got := reject(t, test.cfg, test.good); got != "" {
			t.Errorf("%s rejected a good item: %s", test.setting, got)
		}
		if got := reject(t, test.cfg, test.bad); !strings.Contains(got, test.reason) {
			t.Errorf("%s: got %q, want %q", test.setting, got, test.reason)
		}
	}
	for _, name := range fieldNames(reflect.TypeFor[Config](), "") {
		if !tested[name] {
			t.Errorf("the setting %s has no test", name)
		}
	}
}

func TestUnknownScoresAreNotTooLow(t *testing.T) {
	cfg := Config{MinMetacritic: ptr(60), MinRottenTomatoes: ptr(60), MinTrakt: ptr(60), MinLetterboxd: ptr(3.0)}
	if got := reject(t, cfg, media.Item{}); got != "" {
		t.Errorf("got %q", got)
	}
}

func TestRuleFields(t *testing.T) {
	item := media.Item{
		Type: media.Series, Title: "The Wire", OtherTitle: "Bajo escucha", Year: 2002, Imdb: "tt0306414", Tmdb: 1438, Tvdb: 79126,
		ImdbVotes: 400000, Genre: []string{"Crime", "Drama"}, Language: []string{"English"}, Runtime: 59,
		Ratings:      media.Ratings{Imdb: 9.3, RottenTomatoes: 95, Metacritic: 91, Trakt: 93, Letterboxd: 4.5, Anilist: 88},
		CountRatings: 3, UserRating: 5, Seasons: 5, Status: "ended", Network: "HBO",
	}
	// Each rule is true for this item.
	rules := map[string]string{
		"Type":                   `Type == "series"`,
		"Title":                  `Title contains "Wire"`,
		"OtherTitle":             `OtherTitle == "Bajo escucha"`,
		"Year":                   `Year < Now().Year()`,
		"Imdb":                   `Imdb == "tt0306414"`,
		"Tmdb":                   `Tmdb == 1438`,
		"Tvdb":                   `Tvdb in [1, 79126]`,
		"ImdbVotes":              `ImdbVotes > 1000`,
		"Genre":                  `"Crime" in Genre && !("Horror" in Genre)`,
		"Language":               `"English" in Language`,
		"Runtime":                `Runtime < 60`,
		"Ratings.Imdb":           `Ratings.Imdb > 9.2 && Ratings.Imdb < 9.4`,
		"Ratings.RottenTomatoes": `Ratings.RottenTomatoes == 95`,
		"Ratings.Metacritic":     `Ratings.Metacritic == 91`,
		"Ratings.Trakt":          `Ratings.Trakt == 93`,
		"Ratings.Anilist":        `Ratings.Anilist == 88`,
		"Ratings.Letterboxd":     `Ratings.Letterboxd >= 4.5`,
		"CountRatings":           `CountRatings == 3`,
		"UserRating":             `UserRating == 5`,
		"Seasons":                `Seasons > 4`,
		"Status":                 `Status == "ended"`,
		"Network":                `Network == "HBO"`,
		"Now":                    `Now().Year() >= 2026`,
		"Ratings.Sites()":        `Ratings.Sites() == 5`,
	}
	for name, source := range rules {
		if !strings.Contains(source, name) {
			t.Errorf("the rule of %s does not use it: %s", name, source)
		}
		if got := reject(t, Config{Exclude: []string{source}}, item); got != "rule: "+source {
			t.Errorf("%s: got %q", source, got)
		}
		if got := reject(t, Config{Exclude: []string{"!(" + source + ")"}}, item); got != "" {
			t.Errorf("the opposite of %s: got %q", source, got)
		}
	}
	for _, name := range fieldNames(reflect.TypeFor[Env](), "") {
		if rules[name] == "" {
			t.Errorf("the rule field %s has no test", name)
		}
	}
}

func TestSites(t *testing.T) {
	for want, ratings := range []media.Ratings{
		{},
		{Imdb: 1},
		{Imdb: 1, RottenTomatoes: 1},
		{Imdb: 1, RottenTomatoes: 1, Metacritic: 1},
		{Imdb: 1, RottenTomatoes: 1, Metacritic: 1, Trakt: 1},
		{Imdb: 1, RottenTomatoes: 1, Metacritic: 1, Trakt: 1, Letterboxd: 1},
	} {
		if got := ratings.Sites(); got != want {
			t.Errorf("%+v: got %d, want %d", ratings, got, want)
		}
	}
}

func TestCombinedRule(t *testing.T) {
	// Few votes are fine when Letterboxd and Trakt both like it.
	cfg := Config{Exclude: []string{"ImdbVotes < 2000 && !(Ratings.Letterboxd >= 3.8 && Ratings.Trakt >= 65)"}}
	for _, test := range []struct {
		votes, trakt int
		letterboxd   float64
		rejected     bool
	}{
		{5000, 0, 0, false},
		{100, 65, 3.8, false},
		{100, 64, 3.8, true},
		{100, 65, 3.7, true},
		{100, 0, 0, true},
	} {
		item := media.Item{ImdbVotes: test.votes, Ratings: media.Ratings{Trakt: test.trakt, Letterboxd: test.letterboxd}}
		if got := reject(t, cfg, item); (got != "") != test.rejected {
			t.Errorf("%+v: got %q", test, got)
		}
	}
}

func TestInvalidRules(t *testing.T) {
	for _, source := range []string{`About.Poster == ""`, "Yeer > 1", "Ratings.Unknown > 1", `Year > "x"`, "Year", "Year >", ""} {
		if _, err := New(Config{Exclude: []string{source}}); err == nil {
			t.Errorf("exclude accepted %q", source)
		}
		if got := Mistake(source); got == "" || strings.Contains(got, "\n") {
			t.Errorf("%q has the mistake %q", source, got)
		}
	}
	// This one only fails with an item that has no genres.
	if got := reject(t, Config{Exclude: []string{`Genre[0] == "Horror"`}}, media.Item{}); !strings.Contains(got, "rule failed") {
		t.Errorf("a rule that fails must reject, got %q", got)
	}
}

func TestNearMiss(t *testing.T) {
	f, err := New(Config{
		MinImdb: ptr(7.0), MinVotes: ptr(1000), MinMetacritic: ptr(60), MinRottenTomatoes: ptr(70), MinTrakt: ptr(70),
		MinLetterboxd: ptr(3.5), MinScores: ptr(3), MinRuntime: ptr(60), MinUserRating: ptr(4.0), Exclude: []string{"Year < 2000"},
	})
	if err != nil {
		t.Fatal(err)
	}
	for name, test := range map[string]struct {
		change func(*media.Item)
		want   bool
	}{
		"good":                 {func(*media.Item) {}, false},
		"IMDb":                 {func(i *media.Item) { i.Ratings.Imdb = 6.3 }, true},
		"IMDb too low":         {func(i *media.Item) { i.Ratings.Imdb = 6.2 }, false},
		"IMDb unknown":         {func(i *media.Item) { i.Ratings.Imdb = 0 }, false},
		"Metacritic":           {func(i *media.Item) { i.Ratings.Metacritic = 54 }, true},
		"Metacritic too low":   {func(i *media.Item) { i.Ratings.Metacritic = 53 }, false},
		"Rotten Tomatoes":      {func(i *media.Item) { i.Ratings.RottenTomatoes = 63 }, true},
		"Trakt":                {func(i *media.Item) { i.Ratings.Trakt = 67 }, true},
		"Letterboxd":           {func(i *media.Item) { i.Ratings.Letterboxd = 3.3 }, true},
		"user rating":          {func(i *media.Item) { i.UserRating = 3.7 }, true},
		"two scores":           {func(i *media.Item) { i.Ratings.Trakt, i.Ratings.Imdb = 69, 6.9 }, false},
		"a score and the rule": {func(i *media.Item) { i.Ratings.Trakt, i.Year = 69, 1999 }, false},
		"votes":                {func(i *media.Item) { i.ImdbVotes = 999 }, false},
		"runtime":              {func(i *media.Item) { i.Runtime = 59 }, false},
		"rule":                 {func(i *media.Item) { i.Year = 1999 }, false},
	} {
		item := media.Item{
			ImdbVotes: 5000, Runtime: 100, Year: 2020, UserRating: 5,
			Ratings: media.Ratings{Imdb: 8, Metacritic: 80, RottenTomatoes: 80, Trakt: 80, Letterboxd: 4},
		}
		test.change(&item)
		if reason, got := f.Reject(item); got != test.want {
			t.Errorf("%s: got %v (%s)", name, got, reason)
		}
	}
}

func TestLimit(t *testing.T) {
	for _, test := range []struct {
		limit *int
		want  int
	}{{nil, 100}, {ptr(5), 5}, {ptr(0), 1000}} {
		if f, _ := New(Config{Limit: test.limit}); f.Limit() != test.want {
			t.Errorf("got %d, want %d", f.Limit(), test.want)
		}
	}
}

func TestMerge(t *testing.T) {
	base := Config{MinTrakt: ptr(70), MinScores: ptr(3), Exclude: []string{"Year < 2000"}}
	merged := Merge(base, Config{MinTrakt: ptr(0), Exclude: []string{}})
	if *merged.MinTrakt != 0 || *merged.MinScores != 3 || len(merged.Exclude) != 0 {
		t.Errorf("got %+v", merged)
	}
	if *base.MinTrakt != 70 || len(base.Exclude) != 1 {
		t.Errorf("the base changed: %+v", base)
	}
}

// The editor of the web interface suggests the same names.
func TestEditorFields(t *testing.T) {
	code, err := os.ReadFile("../../web/src/rules.ts")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range append(fieldNames(reflect.TypeFor[media.Item](), ""), "Ratings.Sites()") {
		if !strings.Contains(string(code), `name: "`+name+`"`) {
			t.Errorf("the rule field %s is not in web/src/rules.ts", name)
		}
	}
	examples := regexp.MustCompile(`(?m)rule: ['"](.+)['"]`).FindAllStringSubmatch(string(code), -1)
	if len(examples) < 4 {
		t.Fatalf("found only %d examples", len(examples))
	}
	for _, example := range examples {
		if got := Mistake(example[1]); got != "" {
			t.Errorf("the example %s is wrong: %s", example[1], got)
		}
	}
}

func TestDocs(t *testing.T) {
	docs, err := os.ReadFile("../../docs/filters.md")
	if err != nil {
		t.Fatal(err)
	}
	rules := regexp.MustCompile(`(?m)^ +- '(.+)'\r?$`).FindAllStringSubmatch(string(docs), -1)
	if len(rules) < 2 {
		t.Fatalf("found only %d rules", len(rules))
	}
	for _, rule := range rules {
		if _, err := New(Config{Exclude: []string{rule[1]}}); err != nil {
			t.Error(err)
		}
	}
	for _, name := range append(fieldNames(reflect.TypeFor[media.Item](), ""), "Ratings.Sites()") {
		if !strings.Contains(string(docs), "`"+name+"`") {
			t.Errorf("the rule field %s is not in docs/filters.md", name)
		}
	}
	for _, name := range fieldNames(reflect.TypeFor[Config](), "") {
		if name = strings.ToLower(name[:1]) + name[1:]; !strings.Contains(string(docs), "`"+name+"`") {
			t.Errorf("the setting %s is not in docs/filters.md", name)
		}
	}
}

// The documentation has the examples of the editor, in the same order.
func TestDocsHaveTheExamples(t *testing.T) {
	code, err := os.ReadFile("../../web/src/rules.ts")
	if err != nil {
		t.Fatal(err)
	}
	var want []string
	for _, example := range regexp.MustCompile(`(?s)name: t\("([^"]+)"\),\s+rule:\s+(?:'([^']+)'|"([^"]+)")`).FindAllStringSubmatch(string(code), -1) {
		want = append(want, "// "+example[1], example[2]+example[3])
	}
	if len(want) < 10 {
		t.Fatalf("found only %d lines", len(want))
	}
	for _, folder := range []string{"", "pt/", "fr/"} {
		docs, err := os.ReadFile("../../docs/" + folder + "filters.md")
		if err != nil {
			t.Fatal(err)
		}
		_, block, _ := strings.Cut(strings.ReplaceAll(string(docs), "\r\n", "\n"), "```expr\n")
		block, _, _ = strings.Cut(block, "\n```")
		got := strings.Split(strings.ReplaceAll(block, "\n\n", "\n"), "\n")
		if len(got) != len(want) {
			t.Errorf("%q: got %d lines, want %d", folder, len(got), len(want))
			continue
		}
		for i := range want {
			if name := i%2 == 0; got[i] != want[i] && (!name || folder == "") { // names are translated
				t.Errorf("%q: got %s, want %s", folder, got[i], want[i])
			}
		}
	}
}
