package config

import (
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
)

const editable = `# My settings
cron: "0 1 * * *" # at night

services:
  radarr:
    URL: http://radarr   # old spelling
    apiKey: 'RADARRKEY'
    quality: HD
  omdb: { apiKey: OMDBKEY }

notifications:

importer:
  filter:
    minImdb: 7 # good

    exclude: # rules
      - 'Year < 1950'
  lists:
    # my favourite
    myList: { type: rss, url: "https://user:PASS@site.example/PASSKEY?x=1", quality: HD }

    other:
      type: trakt
      url: trakt://trending
`

func edit(t *testing.T, text string, changes map[string]any) (string, *Config, error) {
	t.Helper()
	c, err := Parse("seekerr.yaml", []byte(text))
	if err != nil {
		t.Fatal(err)
	}
	out, now, err := c.Edit([]byte(text), changes)
	return string(out), now, err
}

func TestEditKeepsTheRest(t *testing.T) {
	got, now, err := edit(t, editable, map[string]any{
		"cron":                                 "0 2 * * *",
		"services.radarr.url":                  "http://other",
		"services.radarr.apiKey":               "NEWKEY",
		"notifications.slack.webhook":          "https://hooks.example",
		"notifications.slack.events":           []any{"PROBLEMS"},
		"importer.filter.minImdb":              7.5,
		"importer.filter.minVotes":             500.0,
		"importer.filter.exclude":              []any{"Year < 1960", `Title contains "x"`},
		"importer.lists.myList.quality":        nil,
		"importer.lists.myList.filter.minImdb": 8.0,
		"importer.lists.other":                 nil,
		"importer.lists.new-one.type":          "tmdb",
		"importer.lists.new-one.url":           "tmdb://trending",
		"importer.lists.new-one.media":         "series",
	})
	if err != nil {
		t.Fatal(err)
	}
	const want = `# My settings
cron: "0 2 * * *" # at night

services:
  radarr:
    URL: http://other # old spelling
    apiKey: 'NEWKEY'
    quality: HD
  omdb: {apiKey: OMDBKEY}

notifications:
  slack:
    events:
      - PROBLEMS
    webhook: https://hooks.example

importer:
  filter:
    minImdb: 7.5 # good

    exclude: # rules
      - Year < 1960
      - Title contains "x"
    minVotes: 500
  lists:
    # my favourite
    myList: {type: rss, url: "https://user:PASS@site.example/PASSKEY?x=1", filter: {minImdb: 8}}
    new-one:
      media: series
      type: tmdb
      url: tmdb://trending
`
	if got != want {
		t.Errorf("got\n%s", got)
	}
	if now.Importer.Lists["new-one"].Media != "series" || *now.Importer.Filter.MinVotes != 500 {
		t.Errorf("got %+v", now.Importer)
	}
}

func TestEditRefuses(t *testing.T) {
	t.Setenv("SEEKERR_SERVICES_RADARR_QUALITY", "HD")
	for want, changes := range map[string]map[string]any{
		"SEEKERR_SERVICES_RADARR_QUALITY": {"services.radarr.quality": "x"},
		"again":                           {"services.radarr.url": "http://evil", "services.radarr.apiKey": nil},
		"wrong type":                      {"importer.filter.minVotes": 1.5},
		"of the wrong":                    {"importer.filter.exclude": "x"},
		"value of":                        {"services.radarr": nil},
		"web.listen cannot":               {"web.listen": ":1"},
		"can only have":                   {"importer.lists.a b.url": "x"},
		"be changed here":                 {"path": "x"},
	} {
		if _, _, err := edit(t, editable, changes); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%v: got %v", changes, err)
		}
	}
	if _, _, err := edit(t, strings.Replace(editable, "    other:\n      type: trakt\n", "    base: &x { type: trakt, url: trakt://popular, filter: &f { minImdb: 1 } }\n    other:\n      filter: *f\n      type: trakt\n", 1),
		map[string]any{"importer.lists.base.filter.minImdb": 3.0}); err == nil || !strings.Contains(err.Error(), "other settings") {
		t.Errorf("a shared value changed another list: %v", err)
	}
}

func TestEditKeepsTextWithEmptyLines(t *testing.T) {
	text := strings.Replace(editable, "'Year < 1950'", "|\n        Year < 1950 ||\n\n        Year > 2100", 1)
	_, now, err := edit(t, text, map[string]any{"cron": "0 3 * * *"})
	if err != nil || !strings.Contains(now.Importer.Filter.Exclude[0], "||\n\nYear") {
		t.Errorf("got %v", err)
	}
}

func TestExampleFilesCanBeEdited(t *testing.T) {
	for _, path := range []string{"../../config/seekerr.sample.yaml", "testdata/v1.yaml"} {
		before, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		after, _, err := edit(t, string(before), map[string]any{"cron": "1 2 3 4 *"})
		if err != nil {
			t.Fatal(err)
		}
		// Comments can move, but nothing may get lost.
		words := func(text string) []string {
			return strings.Fields(strings.NewReplacer(`"`, "", ",", " ", "[", "[ ").Replace(text))
		}
		old := words(strings.Replace(string(before), "0 */2 * * *", "1 2 3 4 *", 1))
		if got := words(after); !slices.Equal(got, old) {
			t.Errorf("%s changed:\n%s", path, after)
		}
	}
}

// TestEveryTextIsPublicOrSecret fails when a new text setting is not in one of the lists.
func TestEveryTextIsPublicOrSecret(t *testing.T) {
	public := []string{"cron", "quality", "rootFolder", "minimumAvailability", "seriesType", "monitor", "type", "media"}
	secret := []string{"apiKey", "webhook"}
	var walk func(reflect.Type, string)
	walk = func(typ reflect.Type, key string) {
		switch typ.Kind() {
		case reflect.Struct:
			for i := range typ.NumField() {
				if f := typ.Field(i); f.Tag.Get("mapstructure") != "-" && !slices.Contains(fixed, name(f)) {
					walk(f.Type, name(f))
				}
			}
		case reflect.Map, reflect.Pointer:
			walk(typ.Elem(), key)
		case reflect.String:
			if key != "url" && !slices.Contains(public, key) && !slices.Contains(secret, key) {
				t.Errorf("decide if %q is secret", key)
			}
		}
	}
	walk(reflect.TypeFor[Config](), "")
}

func TestSecretsAreHidden(t *testing.T) {
	c, err := Parse("", []byte(editable))
	if err != nil {
		t.Fatal(err)
	}
	values := c.Values()
	for path, want := range map[string]any{
		"services.radarr.apiKey":    Hidden{Hidden: true},
		"services.sonarr.apiKey":    "",
		"services.radarr.url":       "http://radarr",
		"importer.lists.myList.url": Hidden{Hidden: true, Hint: "https://site.example"},
		"importer.lists.other.url":  "trakt://trending",
		"services.http.timeout":     "20s",
	} {
		if values[path] != want {
			t.Errorf("%s: got %v", path, values[path])
		}
	}
	for _, address := range []string{"http://a:b@radarr", "https://x.example/?apikey=1", "%zz"} {
		if hint, hide := hideURL(address, false); !hide || strings.Contains(hint, "b@") || strings.Contains(hint, "1") {
			t.Errorf("%s is shown as %q", address, hint)
		}
	}
}

// The result of a change that also changes another service must not be used, not even for a test:
// the key of the other service would go to the new address.
func TestEditSharedAddress(t *testing.T) {
	file := []byte(`services:
  radarr: { url: &url "http://nas", apiKey: one, quality: Any, rootFolder: /movies }
  sonarr: { url: *url, apiKey: two, quality: Any, rootFolder: /series }
importer:
  lists:
    feed: { type: rss, url: "http://feed" }
`)
	cfg, _ := Parse("seekerr.yaml", file) // the OMDb key is missing, as in the first setup
	if cfg == nil {
		t.Fatal("no configuration")
	}
	_, now, err := cfg.Edit(file, map[string]any{"services.radarr.url": "http://evil", "services.radarr.apiKey": "x"})
	if err == nil || now != nil && now.Services.Sonarr.URL != "http://nas" {
		t.Errorf("got %+v, %v", now, err)
	}
}
