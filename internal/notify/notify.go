// Package notify tells the user what an import did, through Gotify and Slack webhooks.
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
	RevisionMovie  = "REVISION_MOVIE"
	AddedSeries    = "ADDED_SERIES"
	RevisionSeries = "REVISION_SERIES"
)

var names = []string{StartFeed, FinishFeed, FinishAllFeeds, AddedMovie, RevisionMovie, AddedSeries, RevisionSeries}

// Event is something to tell the user. Item is only set for added and revision events.
type Event struct {
	Name                   string
	List                   string
	Movies, Series, Failed int
	Item                   *media.Candidate
}

var formats = map[string]func(Event) any{"gotify": gotify, "slack": slack}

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
			return nil, fmt.Errorf("notifications.%s is not supported, only gotify and slack", name)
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

// Send delivers an event to the services that want it.
func (n *Notifier) Send(ctx context.Context, event Event) error {
	var problems []error
	for _, s := range n.services {
		if len(s.events) > 0 && !slices.Contains(s.events, event.Name) {
			continue
		}
		_, _, err := n.http.Do(ctx, httpx.Request{Method: "POST", URL: s.url, Body: formats[s.name](event), Secret: true})
		if err != nil {
			problems = append(problems, fmt.Errorf("sending to %s: %w", s.name, err))
		}
	}
	return errors.Join(problems...)
}

// text describes an event in one line.
func (e Event) text() string {
	if e.Item != nil {
		if e.Name == AddedMovie || e.Name == AddedSeries {
			return "Added new " + string(e.Item.Type)
		}
		return "Found a " + string(e.Item.Type) + " for revision"
	}
	if e.Name == StartFeed {
		return "Start processing feed " + e.List
	}
	text := "Finish processing all feeds"
	if e.Name == FinishFeed {
		text = "Finish processing feed " + e.List
	}
	text += fmt.Sprintf(", added %d movies and %d series", e.Movies, e.Series)
	if e.Failed > 0 {
		text += fmt.Sprintf(" (%d failed, see the log)", e.Failed)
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

func gotify(e Event) any {
	title := "Seekerr"
	if e.List != "" {
		title += ": " + e.List
	}
	if e.Item == nil {
		return map[string]any{"title": title, "message": e.text()}
	}
	r := e.Item.Ratings
	message := fmt.Sprintf("%s [%s](%s), ratings: imdb %.1f/10, metacritic %d/100, rotten tomatoes %d%%",
		e.text(), e.Item, link(e.Item.Item), r.Imdb, r.Metacritic, r.RottenTomatoes)
	if e.Item.Poster != "" {
		message += fmt.Sprintf("\n\n![%s](%s)", e.Item.Title, e.Item.Poster)
	}
	return map[string]any{
		"title": title, "message": message,
		"extras": map[string]any{"client::display": map[string]string{"contentType": "text/markdown"}},
	}
}

func slack(e Event) any {
	escape := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace
	section := func(text string) map[string]any {
		return map[string]any{"type": "section", "text": map[string]string{"type": "mrkdwn", "text": text}}
	}
	text := escape(e.text())
	if e.Item == nil {
		return map[string]any{"text": text, "blocks": []any{section(text)}}
	}
	overview := []rune(e.Item.Overview)
	if len(overview) > 2000 { // Slack rejects long messages
		overview = append(overview[:2000], '…')
	}
	r, title := e.Item.Ratings, escape(e.Item.String())
	blocks := []any{
		section(fmt.Sprintf("%s found in feed *%s*.", text, escape(e.List))),
		section(fmt.Sprintf("<%s|%s>\n%s", link(e.Item.Item), title, escape(string(overview)))),
		section(fmt.Sprintf("IMDB: *%.1f*/10 | METACRITIC: *%d*/100 | ROTTEN TOMATOES: *%d%%*", r.Imdb, r.Metacritic, r.RottenTomatoes)),
	}
	if e.Item.Poster != "" {
		blocks = append(blocks, map[string]any{"type": "image", "image_url": e.Item.Poster, "alt_text": e.Item.Title})
	}
	return map[string]any{"text": text + ": " + title, "blocks": blocks}
}
