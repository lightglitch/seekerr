package notify

import (
	"fmt"
	"slices"
	"strings"
)

// formats has the services. Each function turns a message into the JSON that the service expects.
var formats = map[string]func(message) any{
	"discord":  discord,
	"gotify":   gotify,
	"slack":    slack,
	"telegram": telegram,
}

// style is how a service writes text.
type style struct {
	escape func(string) string
	link   string // with the title and the address, in any order
	bold   string
	bullet string
}

var (
	markup   = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace
	markdown = style{
		strings.NewReplacer(`\`, `\\`, `*`, `\*`, `_`, `\_`, `[`, `\[`, `]`, `\]`, "`", "\\`", `<`, `\<`, `~`, `\~`, `|`, `\|`).Replace,
		"[%[1]s](%[2]s)", "**%s**", "- ",
	}
	mrkdwn = style{markup, "<%[2]s|%[1]s>", "*%s*", "• "}
	html   = style{markup, `<a href="%[2]s">%[1]s</a>`, "<b>%s</b>", "• "}
)

// list writes the lines of a message.
func (s style) list(m message) []string {
	var lines []string
	for _, l := range m.lines {
		text := s.escape(l.text)
		if l.title != "" {
			text = strings.TrimSuffix(fmt.Sprintf(s.link, s.escape(l.title), l.link)+": "+text, ": ")
		}
		lines = append(lines, s.bullet+text)
	}
	if m.more > 0 {
		lines = append(lines, fmt.Sprintf("%sand %d more", s.bullet, m.more))
	}
	return lines
}

// body writes everything after the heading, as paragraphs.
func (s style) body(m message) []string {
	var parts []string
	if m.title != "" {
		parts = append(parts, fmt.Sprintf(s.bold, fmt.Sprintf(s.link, s.escape(m.title), m.link)))
	}
	return append(parts, s.details(m)...)
}

func (s style) details(m message) []string {
	var parts []string
	for _, text := range []string{s.escape(strings.Join(m.facts, "\n")), s.escape(m.text), strings.Join(s.list(m), "\n")} {
		if text != "" {
			parts = append(parts, text)
		}
	}
	return parts
}

func gotify(m message) any {
	parts := markdown.body(m)
	if m.image != "" {
		parts = append(parts, fmt.Sprintf("![](%s)", m.image))
	}
	if len(parts) == 0 { // the message cannot be empty
		return map[string]any{"title": "Seekerr", "message": m.heading}
	}
	return map[string]any{
		"title": m.heading, "message": strings.Join(parts, "\n\n"),
		"extras": map[string]any{"client::display": map[string]string{"contentType": "text/markdown"}},
	}
}

func slack(m message) any {
	section := func(text string) map[string]any {
		return map[string]any{"type": "section", "text": map[string]string{"type": "mrkdwn", "text": text}}
	}
	heading := markup(m.heading)
	blocks := []any{section(heading)}
	lines := mrkdwn.list(m)
	m.lines, m.more = nil, 0
	if parts := mrkdwn.body(m); len(parts) > 0 {
		block := section(strings.Join(parts, "\n"))
		if m.image != "" {
			block["accessory"] = map[string]any{"type": "image", "image_url": m.image, "alt_text": m.title}
		}
		blocks = append(blocks, block)
	}
	for part := range slices.Chunk(lines, 8) { // Slack rejects long sections
		blocks = append(blocks, section(strings.Join(part, "\n")))
	}
	text := heading // of the pop-up
	if m.title != "" {
		text += ": " + markup(m.title)
	}
	return map[string]any{"text": text, "blocks": blocks}
}

func discord(m message) any {
	body := map[string]any{
		"content":          markdown.escape(m.heading),
		"allowed_mentions": map[string]any{"parse": []string{}}, // a title cannot call everyone
	}
	embed := map[string]any{}
	if m.title != "" {
		embed["title"], embed["url"] = m.title, m.link
	}
	if parts := markdown.details(m); len(parts) > 0 {
		embed["description"] = strings.Join(parts, "\n\n")
	}
	if m.image != "" {
		embed["thumbnail"] = map[string]string{"url": m.image}
	}
	if len(embed) > 0 {
		body["embeds"] = []any{embed}
	}
	return body
}

func telegram(m message) any {
	preview := map[string]any{"is_disabled": true}
	if m.image != "" {
		preview = map[string]any{"url": m.image, "prefer_small_media": true}
	}
	return map[string]any{
		"text":                 strings.Join(append([]string{markup(m.heading)}, html.body(m)...), "\n\n"),
		"parse_mode":           "HTML",
		"link_preview_options": preview,
	}
}
