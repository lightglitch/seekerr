package notify

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/lightglitch/seekerr/v2/internal/config"
	"github.com/lightglitch/seekerr/v2/internal/httpx"
	"github.com/lightglitch/seekerr/v2/internal/media"
)

var movie = &media.Candidate{
	Item: media.Item{
		Type: media.Movie, Title: "Tom & <Jerry> [REC]", Year: 2026, Imdb: "tt1", Genre: []string{"Drama"}, Runtime: 100,
		Ratings: media.Ratings{Imdb: 7.4, Trakt: 79, Letterboxd: 4.1, Anilist: 84},
		About:   media.About{Overview: "A story.", Poster: "https://image/a.jpg"},
	},
}

// send delivers an event through the real client and returns what each service received.
func send(t *testing.T, event Event, events ...string) map[string]string {
	t.Helper()
	got := map[string]string{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if !json.Valid(body) || r.URL.Query().Get("token") != "x" {
			t.Errorf("bad request: %s %s", r.URL, body)
		}
		got[strings.TrimPrefix(r.URL.Path, "/")] = string(body)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	webhooks := map[string]config.Webhook{"off": {}}
	for name := range formats {
		webhooks[name] = config.Webhook{Webhook: server.URL + "/" + name + "?token=x", Events: events}
	}
	n, err := New(webhooks, &httpx.Client{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := n.Send(t.Context(), event); err != nil {
		t.Fatal(err)
	}
	return got
}

// plain undoes the JSON escapes of <, > and &.
func plain(body string) string {
	return strings.NewReplacer(`\u003c`, "<", `\u003e`, ">", `\u0026`, "&", `\\`, `\`, `\"`, `"`).Replace(body)
}

func TestAdded(t *testing.T) {
	got := send(t, Event{Name: AddedMovie, List: "releases", Item: movie})
	for name, title := range map[string]string{
		"discord":  `"title":"Tom & <Jerry> [REC] (2026)"`,
		"gotify":   `**[Tom & \<Jerry> \[REC\] (2026)](https://www.imdb.com/title/tt1)**`,
		"slack":    `*<https://www.imdb.com/title/tt1|Tom &amp; &lt;Jerry&gt; [REC] (2026)>*`,
		"telegram": `<b><a href="https://www.imdb.com/title/tt1">Tom &amp; &lt;Jerry&gt; [REC] (2026)</a></b>`,
	} {
		body := plain(got[name])
		for _, want := range []string{title, "Added movie from releases", "IMDb 7.4 · Trakt 79% · Letterboxd 4.1 · AniList 84%", "Drama · 100 min", "A story.", "https://image/a.jpg"} {
			if !strings.Contains(body, want) {
				t.Errorf("%s: %s is missing from %s", name, want, body)
			}
		}
		if strings.Contains(body, "Metacritic") {
			t.Errorf("%s shows a score that is not known: %s", name, body)
		}
	}
}

func TestLines(t *testing.T) {
	got := send(t, Event{Name: NearMisses, Lines: []Line{{&movie.Item, "Trakt 67 is below 70"}}})
	for name, want := range map[string]string{
		"discord":  `- [Tom & \<Jerry> \[REC\] (2026)](https://www.imdb.com/title/tt1): Trakt 67 is below 70`,
		"gotify":   `- [Tom & \<Jerry> \[REC\] (2026)](https://www.imdb.com/title/tt1): Trakt 67 is below 70`,
		"slack":    `• <https://www.imdb.com/title/tt1|Tom &amp; &lt;Jerry&gt; [REC] (2026)>: Trakt 67 is below 70`,
		"telegram": `• <a href="https://www.imdb.com/title/tt1">Tom &amp; &lt;Jerry&gt; [REC] (2026)</a>: Trakt 67 is below 70`,
	} {
		if body := plain(got[name]); !strings.Contains(body, want) || !strings.Contains(body, "Not added, but close") {
			t.Errorf("%s: %s is missing from %s", name, want, body)
		}
	}
}

func TestHeadings(t *testing.T) {
	for want, event := range map[string]Event{
		"Importing releases":                                     {Name: StartFeed, List: "releases"},
		"Finished releases: added 1 movie and 0 series":          {Name: FinishFeed, List: "releases", Movies: 1},
		"Import finished: added 2 movies and 1 series, 3 failed": {Name: FinishAllFeeds, Movies: 2, Series: 1, Failed: 3},
		"Added series from shows":                                {Name: AddedSeries, List: "shows", Item: &media.Candidate{Item: media.Item{Type: media.Series, Title: "A", Tvdb: 5}}},
		"The import had problems":                                {Name: Problems, Lines: []Line{{Text: "list a: 403 Forbidden"}}},
		"The problems of the last import are solved":             {Name: Problems},
	} {
		for name, body := range send(t, event) {
			if !strings.Contains(body, want) {
				t.Errorf("%s: %q is missing from %s", name, want, body)
			}
			if len(event.Lines) > 0 && !strings.Contains(body, "403 Forbidden") {
				t.Errorf("%s does not have the problem: %s", name, body)
			}
		}
	}
}

// Services reject messages that are too long, and then nobody sees them.
func TestLongMessages(t *testing.T) {
	long := strings.Repeat("<long>", 1000)
	item := media.Item{Type: media.Movie, Title: long, Year: 2026, Imdb: "tt12345678"}
	event := Event{Name: NearMisses}
	for range MaxLines + 5 {
		event.Lines = append(event.Lines, Line{&item, strings.Repeat("reason ", 100)})
	}
	item.About.Overview = long
	added := Event{Name: AddedMovie, List: "a", Item: &media.Candidate{Item: item}}
	for _, e := range []Event{event, added} {
		m := e.message()
		if e.Name == NearMisses && (len(m.lines) != MaxLines || m.more != 5) {
			t.Errorf("got %d lines and %d more", len(m.lines), m.more)
		}
		var d struct {
			Embeds []struct{ Title, Description string }
		}
		decode(t, discord(m), &d)
		if len(d.Embeds[0].Description) > 4096*2 || len([]rune(d.Embeds[0].Title)) > 256 {
			t.Errorf("too long for Discord: %d", len(d.Embeds[0].Description))
		}
		var s struct {
			Blocks []struct{ Text struct{ Text string } }
		}
		decode(t, slack(m), &s)
		for _, block := range s.Blocks {
			if n := len([]rune(block.Text.Text)); n > 3000 {
				t.Errorf("%s has a section too long for Slack: %d", e.Name, n)
			}
		}
	}
}

func decode(t *testing.T, from, to any) {
	t.Helper()
	data, err := json.Marshal(from)
	if err == nil {
		err = json.Unmarshal(data, to)
	}
	if err != nil {
		t.Fatal(err)
	}
}

func TestOnlyWantedEvents(t *testing.T) {
	if got := send(t, Event{Name: StartFeed}, "added_movie", "PROBLEMS"); len(got) != 0 {
		t.Errorf("sent an event that is not wanted: %v", got)
	}
	if got := send(t, Event{Name: Problems}, "added_movie", " problems "); len(got) != len(formats) {
		t.Errorf("sent to %d services, want %d", len(got), len(formats))
	}
}

func TestMistakes(t *testing.T) {
	for name, webhook := range map[string]config.Webhook{"pager": {Webhook: "x"}, "slack": {Webhook: "x", Events: []string{"ADDED"}}} {
		if _, err := New(map[string]config.Webhook{name: webhook}, &httpx.Client{}); err == nil {
			t.Errorf("accepted %s %+v", name, webhook)
		}
	}
	// One service that fails does not stop the others, and its address stays secret.
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls++; strings.Contains(r.URL.Path, "SECRET") {
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer server.Close()
	n, err := New(map[string]config.Webhook{"discord": {Webhook: server.URL + "/SECRET"}, "slack": {Webhook: server.URL}}, &httpx.Client{})
	if err != nil {
		t.Fatal(err)
	}
	delivered, err := n.Send(t.Context(), Event{Name: StartFeed})
	if err == nil || calls != 2 || delivered != 1 || strings.Contains(err.Error(), "SECRET") {
		t.Errorf("got %d calls and %v", calls, err)
	}
	var reports []string
	n.Test(t.Context(), func(service string, err error) { reports = append(reports, fmt.Sprint(service, err == nil)) })
	if strings.Join(reports, " ") != "discordfalse slacktrue" {
		t.Errorf("got %v", reports)
	}
}
