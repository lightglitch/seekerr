// Package notify tells the user what an import did.
package notify

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/lightglitch/seekerr/v2/internal/config"
	"github.com/lightglitch/seekerr/v2/internal/httpx"
	"github.com/lightglitch/seekerr/v2/internal/media"
)

// Event names, as used in the "events" setting.
const (
	StartFeed      = "START_FEED"
	FinishFeed     = "FINISH_FEED"
	FinishAllFeeds = "FINISH_ALL_FEEDS"
	AddedMovie     = "ADDED_MOVIE"
	AddedSeries    = "ADDED_SERIES"
	NearMisses     = "NEAR_MISSES"
	Problems       = "PROBLEMS"
)

var names = []string{StartFeed, FinishFeed, FinishAllFeeds, AddedMovie, AddedSeries, NearMisses, Problems}

// MaxLines is the most lines in one message, because services reject long messages.
const MaxLines = 15

// Event is something to tell the user.
type Event struct {
	Name string
	List string
	// Item is what was added, for added events.
	Item *media.Candidate
	// Movies, Series and Failed count items, for finish events.
	Movies, Series, Failed int
	// Lines has the added items, near misses or problems.
	Lines []Line
}

// Line is an item or a text in a message.
type Line struct {
	Item *media.Item
	Text string
}

type service struct {
	name, url string
	events    []string
}

// Notifier sends events to the configured services.
type Notifier struct {
	http     *httpx.Client
	services []service
}

// New creates a notifier. Services without a webhook are off.
func New(webhooks map[string]config.Webhook, client *httpx.Client) (*Notifier, error) {
	n := &Notifier{http: client}
	for _, name := range slices.Sorted(maps.Keys(webhooks)) {
		if webhooks[name].Webhook == "" {
			continue
		}
		if formats[name] == nil {
			return nil, fmt.Errorf("notifications.%s is not supported, only: %s", name, strings.Join(slices.Sorted(maps.Keys(formats)), ", "))
		}
		s := service{name: name, url: webhooks[name].Webhook}
		for _, event := range webhooks[name].Events {
			event = strings.ToUpper(strings.TrimSpace(event))
			if !slices.Contains(names, event) {
				return nil, fmt.Errorf("notifications.%s.events has %q, but must only have: %s", name, event, strings.Join(names, ", "))
			}
			s.events = append(s.events, event)
		}
		n.services = append(n.services, s)
	}
	return n, nil
}

// Send delivers an event to the services that want it, and returns how many got it.
func (n *Notifier) Send(ctx context.Context, event Event) (delivered int, err error) {
	var problems []error
	for _, s := range n.services {
		if len(s.events) > 0 && !slices.Contains(s.events, event.Name) {
			continue
		}
		if err := n.deliver(ctx, s, event.message()); err != nil {
			problems = append(problems, err)
			continue
		}
		delivered++
	}
	return delivered, errors.Join(problems...)
}

// Test sends a message to every service, whatever its events, and reports the result of each.
func (n *Notifier) Test(ctx context.Context, report func(service string, err error)) {
	for _, s := range n.services {
		report(s.name, n.deliver(ctx, s, message{heading: "Seekerr can send notifications here"}))
	}
}

func (n *Notifier) deliver(ctx context.Context, s service, m message) error {
	_, _, err := n.http.Do(ctx, httpx.Request{Method: "POST", URL: s.url, Body: formats[s.name](m), Secret: true})
	if err != nil {
		return fmt.Errorf("sending to %s: %w", s.name, err)
	}
	return nil
}

// message is an event in words. Only the heading is always there.
type message struct {
	heading            string
	title, link, image string // of an item
	facts              []string
	text               string
	lines              []line
	more               int // lines that did not fit
}

type line struct{ title, link, text string }

func (e Event) message() message {
	m := message{heading: e.heading()}
	if e.Item != nil {
		m.title, m.link, m.image = shorten(e.Item.String(), 200), link(e.Item.Item), e.Item.About.Poster
		m.facts = facts(e.Item.Item)
		m.text = shorten(e.Item.About.Overview, 1000)
	}
	for _, l := range e.Lines[:min(len(e.Lines), MaxLines)] {
		if l.Item == nil {
			m.lines = append(m.lines, line{text: shorten(l.Text, 200)})
			continue
		}
		m.lines = append(m.lines, line{shorten(l.Item.String(), 80), link(*l.Item), shorten(l.Text, 80)})
	}
	m.more = len(e.Lines) - len(m.lines)
	return m
}

func (e Event) heading() string {
	switch e.Name {
	case AddedMovie, AddedSeries:
		return "Added " + e.Item.Type + " from " + e.List
	case StartFeed:
		return "Importing " + e.List
	case NearMisses:
		return "Not added, but close"
	case Problems:
		if len(e.Lines) == 0 {
			return "The problems of the last import are solved"
		}
		return "The import had problems"
	}
	text := "Import finished: "
	if e.Name == FinishFeed {
		text = "Finished " + e.List + ": "
	}
	// "series" is the same for one and many.
	movies := "movies"
	if e.Movies == 1 {
		movies = "movie"
	}
	text += fmt.Sprintf("added %d %s and %d series", e.Movies, movies, e.Series)
	if e.Failed > 0 {
		text += fmt.Sprintf(", %d failed", e.Failed)
	}
	return text
}

// facts describes an item, without the scores that are not known.
func facts(item media.Item) []string {
	var scores, details []string
	add := func(known bool, format string, value any) {
		if known {
			scores = append(scores, fmt.Sprintf(format, value))
		}
	}
	r := item.Ratings
	add(r.Imdb > 0, "IMDb %.1f", r.Imdb)
	add(r.RottenTomatoes > 0, "Rotten Tomatoes %d%%", r.RottenTomatoes)
	add(r.Metacritic > 0, "Metacritic %d", r.Metacritic)
	add(r.Trakt > 0, "Trakt %d%%", r.Trakt)
	add(r.Letterboxd > 0, "Letterboxd %.1f", r.Letterboxd)
	add(r.Anilist > 0, "AniList %d%%", r.Anilist)
	if len(item.Genre) > 0 {
		details = append(details, strings.Join(item.Genre, ", "))
	}
	if item.Runtime > 0 {
		details = append(details, fmt.Sprintf("%d min", item.Runtime))
	}
	if item.Network != "" {
		details = append(details, item.Network)
	}
	var facts []string
	for _, group := range [][]string{scores, details} {
		if len(group) > 0 {
			facts = append(facts, strings.Join(group, " · "))
		}
	}
	return facts
}

func shorten(text string, limit int) string {
	if runes := []rune(text); len(runes) > limit {
		return string(runes[:limit]) + "…"
	}
	return text
}

func link(item media.Item) string {
	switch {
	case item.Imdb != "":
		return "https://www.imdb.com/title/" + item.Imdb
	case item.Type == media.Movie:
		return fmt.Sprint("https://www.themoviedb.org/movie/", item.Tmdb)
	}
	return fmt.Sprint("https://www.thetvdb.com/?tab=series&id=", item.Tvdb)
}
