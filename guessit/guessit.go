// SPDX-License-Identifier: LGPL-3.0-or-later
// Copyright (c) 2011 - 2020, The GuessIt contributors.
// Copyright (c) 2026, Mário Franco (Go adaptation).

// Package guessit reads the title, year and episode from release names such as
// "The.Matrix.1999.1080p.BluRay.x264-GROUP".
//
// It is a small Go adaptation of GuessIt (https://github.com/guessit-io/guessit) by Rémi Alvergnat,
// Nicolas Wack and the GuessIt contributors. The rules, vocabularies and test names come from that
// project, so this package has its license, the LGPL v3 or later. See README.md in this folder.
package guessit

import (
	"cmp"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Type is the kind of release.
type Type string

const (
	Movie   Type = "movie"
	Episode Type = "episode"
)

// Guess is what was found in a name. Numbers are zero when unknown.
type Guess struct {
	Type    Type
	Title   string
	Year    int
	Season  int
	Episode int

	// These are not in the original GuessIt in this form.
	FullTitle  string // with the parts after a dash: "Dragon Ball Super Beerus"
	OtherTitle string // in brackets after the title, often a translation
}

const (
	seps  = ` [](){}+*|=-_~#/\.,;:`
	left  = `(?i)(?:^|[ \[\](){}+*|=\-_~#/\\.,;:])`
	right = `(?:$|[ \[\](){}+*|=\-_~#/\\.,;:])`
	s     = `[ ._-]?`
)

// span is a piece of the name that is not part of the title.
type span struct{ start, end int }

func pattern(expression string) *regexp.Regexp {
	return regexp.MustCompile(left + `(` + expression + `)` + right)
}

var (
	extension = regexp.MustCompile(`(?i)\.(3g2|3gp|asf|avi|divx|flv|iso|m4v|mk2|mk3d|mka|mkv|mov|mp4|mpe?g|og[gmv]|ra?m|m?2?ts|vob|webm|wm[av]|srt|idx|sub|ssa|ass|vtt|nfo|strm|torrent|nzb|rar|zip|7z)$`)

	website = regexp.MustCompile(`(?i)^[\s\[({]*(?:www\.(?:[a-z0-9-]+\.)+[a-z]{2,10}[\s\])}]*[ _.-]+|[a-z0-9-]+\.(?:com|net|org)(?:[\])}]+[ _.-]*|\s*-\s+))`)
	bracket = regexp.MustCompile(`^\s*(?:\[[^\]]*\]|\{[^}]*\}|【[^】]*】)[ ._-]*`)

	groups   = regexp.MustCompile(`\[([^\]]*)\]`)
	checksum = regexp.MustCompile(`(?i)^[0-9a-f]{8}$`)
	// "ENG - Movie": a language in front of the title.
	language = regexp.MustCompile(`(?i)^(?:eng|ita|spa|esp|fre|fra|ger|deu|rus|por|jpn|kor)[ ._]-[ ._]`)

	// Episode markers, from the most to the least certain.
	episodes = []*regexp.Regexp{
		pattern(`s(?P<season>\d{1,4})` + s + `(?:e|ep|x|xe|ex|d)` + s + `(?P<episode>\d{1,4})(?:v\d+)?(?:` + s + `[ex+&-]p?` + s + `\d{1,4}(?:v\d)?|s\d{1,2}e\d{1,4}(?:v\d)?)*`),
		pattern(`(?P<season>\d{1,2}|(?:19|20)\d{2})(?:[x×]|[ ._][x×][ ._])(?P<episode>\d{1,3})(?:v\d)?(?:[x×+&-]` + s + `\d{1,3})*`),
		pattern(`t(?P<season>\d{1,2})` + s + `x?ep?(?P<episode>\d{1,4})`),
		pattern(`(?P<season>\d{1,2})(?:st|nd|rd|th)[ ._-]?season`),
		pattern(`s(?P<season>\d{1,2})(?:(?:` + s + `(?:s|to|[&+~-])` + s + `)+\d{1,2})*(?:` + s + `extras)?`),
		pattern(`(?P<season>\d{1,2})(?:ª|º|°|a|o|\.|-?(?:й|я))?[ ._-]?(?:temporada|сезон|sezon|staffel|évad)`),
		pattern(`(?:seasons?|saisons?|seizoen|temporadas?|temp|tem|stagione|staffel|s[äae]song|sesong|sæson|sezonul|сезон|sezon)[ ._-]{0,3}(?:(?P<season>\d{1,2})(?:` + s + `(?:of|[&+~-])` + s + `\d{1,2})*|[ivx]{1,5})(?:[ ._-]*(?:episodes?|épisodes?|ep|e|folge|capitulo|aflevering)[ ._-]*(?P<episode>\d{1,4}))?`),
		pattern(`(?:episodes?|épisodes?|episodios?|episodul|capitulos?|folge|aflevering|avsnitt|odcinek|eps?|e)[ ._-]{0,3}(?P<episode>\d{1,4})(?:v\d)?(?:` + s + `(?:[e&+~-]|of)` + s + `\d{1,4})*`),
		pattern(`(?P<episode>\d{1,4})[ ._-]?(?:серия|серии|эпизод|seria|bölüm|bolum|rész)`),
		pattern(`(?P<episode>\d{1,2})` + s + `of` + s + `\d{1,2}`),
		pattern(`(?:the[ ._])?complete[ ._-](?:(?:mini)?[ ._-]?series|seasons?)`),
		pattern(`(?:coffret[ ._-])?(?:l[' ._]?)?int[ée]grale`),
		// A bare number is an episode when the source is a TV broadcast.
		pattern(`(?P<episode>\d{2,4})(?:v\d)?[ ._]+(?:hd|pd|sd)tv`),
		pattern(`(?P<episode>0\d{1,3})(?:v\d)?`),
	}

	// Chinese and Japanese markers need no separators around them.
	cjkEpisode = regexp.MustCompile(`第[\d一二三四五六七八九十]+[季期話话集]|シーズン\d+|\d{1,2}期`)
	latin      = regexp.MustCompile(`^[A-Za-z]{2}`)
	cjkPrefix  = regexp.MustCompile(`^[\p{Han}\p{Hiragana}\p{Katakana}\p{Hangul}・ー]+[\d ._-]*[ ._-]`)
	packWords  = regexp.MustCompile(`(?i)[ ._-]+(?:(?:the[ ._-]+)?complete|(?:coffret[ ._-]+)?int[ée]grale)[ ._-]*$`)

	// "5.1.x264" looks like season 1, episode 264.
	codec = regexp.MustCompile(`(?i)[x×]` + s + `26[2-5]`)

	// Daily shows: 2024.05.31 and 31.05.2024.
	date = pattern(`(?:19|20)\d{2}[ ._/-](?:0?[1-9]|1[0-2])[ ._/-](?:0?[1-9]|[12]\d|3[01])|(?:0?[1-9]|[12]\d|3[01])[ ._/-](?:0?[1-9]|1[0-2])[ ._/-](?:19|20)\d{2}|(?:0?[1-9]|1[0-2])[ ._/-](?:0?[1-9]|[12]\d|3[01])[ ._/-](?:19|20)\d{2}`)

	year = regexp.MustCompile(`(?:19|20)\d{2}`)

	// A range such as "2005-2013" counts as its first year.
	years = regexp.MustCompile(left + `((?:19|20)\d{2})[ ._]?(?:-|–|~|to)[ ._]?(?:19|20)\d{2}` + right)

	// Fansub releases number episodes without a marker: "[Group] Title - 12 [1080p]".
	dashed = regexp.MustCompile(`(?i)^(.*?\S)[ _.]+-[ _.]+(\d{1,4})(?:v\d)?(?:[-+~]\d{1,4})?(?:[ _.]*(?:$|[\[(~])|[ _.]+)`)
	fansub = regexp.MustCompile(`(?i)^(.*?\S)[ _.]+[\[(]?(\d{2,4})(?:v\d)?(?:[-+~]\d{1,4})?[\])]?(?:[ _.]*$|[ _.]*[\[(]|[ _.]+(?:vostfr|hd|\d{3,4}p))`)
	// "[Group] 01 - Title" and "003. Title".
	numbered = regexp.MustCompile(`^(\d{2,3})(?:-\d{2,3})?(?:\.? - |\. |[ _.]+)(.*[A-Za-z].*)$`)

	// Tags that end the title wherever they are.
	tags = pattern(strings.Join([]string{
		`(?:360|368|480|540|576|720|900|1080|1440|2160|4320)[pi]?(?:hd|x)?(?:\d{2}(?:[.]\d+)?(?:fps)?)?`, `\d{3,4}x\d{3,4}p?`, `[48]k`, // screen_size
		`vhs` + s + `rip`, `(?:hd)?cam` + s + `rip`, `hd` + s + `cam`, `telesync`, `hd` + s + `ts`, `ts` + s + `rip`, `workprint`, `telecine`, `hd` + s + `tc`, `ppv` + s + `rip`, // source
		`(?:sd|pd|hd|ahd|uhd|ld)` + s + `tv(?:` + s + `rip)?`, `tv` + s + `(?:hd)?` + s + `rip`, `rip` + s + `(?:sd)?tv`, `dvb(?:` + s + `rip)?`, `dvd(?:` + s + `(?:rip|r|9|5|scr))?`, `r5`, `dvdivx`, `video` + s + `ts`,
		`vod` + s + `rip`, `web` + s + `(?:dl|rip|cap|u?hd|mux)(?:` + s + `rip)?`, `dl` + s + `(?:web|mux)`, `hd` + s + `dvd(?:` + s + `rip)?`,
		`blu` + s + `ray(?:` + s + `rip)?`, `(?:bd|br|dvd|web)` + s + `rip` + s + `mux`, `stv`, `doku`, `hfr`, `\d{2}(?:\.\d+)?` + s + `fps`, `bd(?:` + s + `rip|25|50|5|9|remux|mux)?`, `br` + s + `(?:rip|scr|mux)`, `dsr(?:` + s + `rip)?`, `dth(?:` + s + `rip)?`, `sat` + s + `rip`,
		`rv\d{2}`, `mpe?g` + s + `[24]`, `[hx]` + s + `26[2-5]`, `divx\d?`, `xvid(?:hd)?`, `vc` + s + `1`, `vp[789]`, `av1`, `(?:mpeg` + s + `4)?avc(?:hd)?`, `hevc(?:10)?`, `(?:8|10|12)` + s + `bits?`, `hi10p?`, // video_codec
		`mp3`, `ac` + s + `3d?`, `e` + s + `?ac` + s + `3`, `ddp?\+?\d?`, `dolby(?:` + s + `(?:digital|atmos|vision))?`, `(?:he` + s + `)?aac(?:` + s + `lc)?\d?`, `flac`, `dts(?:` + s + `(?:hd|x|es|ma))*`, `true` + s + `hd`, `atmos`, // audio_codec
		`hd` + s + `rip`, `uhd(?:` + s + `rip)?`, `fhd`, `full` + s + `hd`, `hdr(?:10)?\+?`, `sdr`, `dual` + s + `audio`, `re` + s + `pack\d?`, `rerip\d?`, `real` + s + `proper`, `dvdscr`, `screener`, `remux`, `ntsc`, `secam`, `mhd`, `hdlight`, `micro` + s + `hd`, `h` + s + `sbs`, `h` + s + `ou`, `2in1`, `fansub`, `fastsub`, `dirfix`, `nfo` + s + `fix`, `read` + s + `nfo`, `hsbs`, `xxx`, // other
		`multi` + s + `(?:subs?|\d)?`, `(?:vost|sub)(?:fr|ita|bed)s?`, `vostfr`, `truefrench`, `subforced`, `nl` + s + `subs?`, `(?:eng?|fr|ita|spa|esp|ger|cast|por|rus)` + s + `subs?`, `(?:hard|soft)subs?`, `dubbed`, `subbed`, `pldub`, `plsub`, // language
		`(?:amzn|dsnp|hmax|atvp|pcok|pmtp|hulu|nf|itunes|stan|cr)[ .]web.*`, // streaming_service
		`director'?s?` + s + `cut`, `(?:collector'?s?|special|criterion|deluxe|limited|ultimate|theatrical|imax|extended)` + s + `(?:edition|cut|version)`, `edition` + s + `(?:collector|special|criterion|deluxe)`, `fan` + s + `edit(?:ion)?`, `4k` + s + `remaster(?:ed)?`, `remastered`, `unrated`, `uncensored`, // edition
		`cd` + s + `\d{1,2}(?:` + s + `of` + s + `\d{1,2})?`, `\d` + s + `cds?`,
	}, `|`))

	// Tags that are also ordinary words. They only count when a certain tag comes right after them.
	weakTags = pattern(`proper|internal|limited|extended|uncut|theatrical|imax|festival|complete|classic|retail|dual|multi|dubbed|web|hd|3d|ts|tc|cam|dc|se|cc|real|hybrid|colorized|remaster|restored|criterion|deluxe|ws|pal|subbed|bonus|trailer|fix|fixed|` +
		`english|eng|en|french|fr|german|ger|deutsch|spanish|spa|esp|castellano|italian|ita|dutch|nl|flemish|danish|swedish|norwegian|finnish|nordic|polish|pl|russian|rus|ru|portuguese|por|pt|brazilian|hindi|tamil|telugu|korean|kor|japanese|jap|jpn|chinese|chi|hebrew|hungarian|hun|greek|turkish|vf[fq]?|vo|dl|sbs|uk|us`)

	// Editions between the title and the year are upper case: "Alien DC (1979)".
	edition = regexp.MustCompile(`[ ._(\[-]+(?:EXTENDED|UNRATED|UNCUT|REMASTERED|THEATRICAL|IMAX|PROPER|DC|SE|3D)[ ._)\]-]*$`)
	// It needs a letter, because a number is a year or an episode.
	inParentheses = regexp.MustCompile(`^\(([^()\[\]]*\p{L}[^()\[\]]*)\)`)

	comma   = regexp.MustCompile(`(?i)^(.+?),\s*(the)$`)
	dashes  = regexp.MustCompile(`[ ._]-+[ ._]|--+|[|/\\]|[ ._]\+[ ._]`)
	decimal = regexp.MustCompile(`\d+(?:\.\d+)+`)
	spaces  = regexp.MustCompile(` +`)
)

// Parse reads a release name. Folders are ignored.
func Parse(name string) Guess {
	r := reading{guess: Guess{Type: Movie}}
	r.name, r.guess.Episode = unwrap(extension.ReplaceAllString(strings.TrimSpace(name), ""))
	r.start = skipPrefix(r.name)
	r.readEpisode()
	r.readTags()
	if r.guess.Type == Movie {
		r.readBareEpisode()
	}
	if r.guess.Episode > 0 {
		r.guess.Type = Episode
	}
	text := r.name[r.start:r.titleEnd()]
	r.guess.Title = title(text)
	r.guess.FullTitle, r.guess.OtherTitle = moreTitles(text)
	if r.guess.Title == "" {
		r.guess.Title = clean(r.name)
	}
	return r.guess
}

// reading is the state while reading a name.
type reading struct {
	name  string
	guess Guess
	start int // of the title

	// marks are the parts that cannot be in the title. tag and year are also in there.
	marks     []span
	tag, year *span
}

// readEpisode finds seasons, episodes and the dates of daily shows.
func (r *reading) readEpisode() {
	if m := findEpisode(r.name, r.start, &r.guess); m != nil {
		r.marks = append(r.marks, *m)
		r.guess.Type = Episode
		if r.guess.Season >= 1900 { // "S2014E18" and "1940x01"
			r.guess.Year = r.guess.Season
		}
	}
	if at := find(date, r.name, r.start); at != nil {
		if len(r.marks) > 0 && r.marks[0].start >= at.start && r.marks[0].start < at.end {
			r.guess.Season, r.guess.Episode = 0, 0 // that was the month or day
		}
		r.guess.Type = Episode
		r.marks = append(r.marks, *at)
	}
}

// readTags finds the first tag, such as "1080p", and the year.
func (r *reading) readTags() {
	if r.tag = find(tags, r.name, r.start); r.tag != nil {
		r.marks = append(r.marks, *r.tag)
	}
	if r.year = findYear(r.name, r.start, r.marks); r.year != nil {
		r.guess.Year, _ = strconv.Atoi(r.name[r.year.start:r.year.end])
		r.marks = append(r.marks, *r.year)
	}
}

// readBareEpisode finds episodes that are only a number, as in fansub releases.
func (r *reading) readBareEpisode() {
	rest := r.name[r.start:]
	grouped := r.start > 0 && bracket.MatchString(r.name)
	m := dashed.FindStringSubmatchIndex(rest)
	if m == nil && grouped && r.year == nil {
		m = fansub.FindStringSubmatchIndex(rest)
	}
	if m != nil && (r.year == nil || r.year.start >= r.start+m[4]) {
		r.guess.Type = Episode
		r.guess.Episode, _ = strconv.Atoi(rest[m[4]:m[5]])
		r.marks = append(r.marks, span{r.start + m[3], r.start + m[5]})
		return
	}
	if m := numbered.FindStringSubmatchIndex(rest); m != nil && (grouped || rest[0] == '0') {
		r.guess.Type = Episode
		r.guess.Episode, _ = strconv.Atoi(rest[m[2]:m[3]])
		r.start += m[4]
	}
}

// titleEnd finds where the title ends.
func (r *reading) titleEnd() int {
	end := firstMark(r.name, r.start, r.marks)
	// Right before a year or an episode, "Us" or "Web" is part of the title: "The.Last.of.Us.S01".
	if r.tag != nil && end == r.tag.start {
		end = trimWeak(r.name, r.start, end)
	}
	text := r.name[r.start:end]
	if r.year != nil && end == r.year.start && strings.ToUpper(text) != text {
		if m := edition.FindStringIndex(text); m != nil && m[0] > 0 {
			end = r.start + m[0]
		}
	}
	if m := packWords.FindStringIndex(r.name[r.start:end]); m != nil && r.guess.Type == Episode {
		end = r.start + m[0]
	}
	return end
}

// firstMark returns the start of the first mark that has a title before it.
func firstMark(name string, start int, marks []span) int {
	first := len(name)
	for _, m := range marks {
		if m.start < first && clean(name[start:m.start]) != "" {
			first = m.start
		}
	}
	return first
}

// unwrap handles names that are only made of brackets: "[Group][Title (2010)][1080p]".
func unwrap(name string) (string, int) {
	if strings.Trim(groups.ReplaceAllString(name, ""), seps) != "" {
		return name, 0
	}
	var texts []string
	episode := 0
	for _, m := range groups.FindAllStringSubmatch(name, -1) {
		if n, err := strconv.Atoi(m[1]); err == nil && len(texts) > 0 && n < 1900 {
			episode = n
			break
		}
		if tags.MatchString(m[1]) || checksum.MatchString(m[1]) {
			break
		}
		texts = append(texts, m[1])
	}
	if len(texts) == 0 {
		return name, 0
	}
	if len(texts) > 1 {
		texts = texts[1:] // the first one is the release group
	}
	return strings.Join(texts, " - "), episode
}

// skipPrefix finds where the title starts, after website names and release groups in brackets.
func skipPrefix(name string) int {
	start := 0
	for {
		rest := name[start:]
		m := website.FindStringIndex(rest)
		if m == nil {
			m = bracket.FindStringIndex(rest)
		}
		if m == nil {
			m = language.FindStringIndex(rest)
		}
		if m == nil {
			// An original title in front of a translated one: "超能警探.Memorist".
			if m = cjkPrefix.FindStringIndex(rest); m != nil && !latin.MatchString(rest[m[1]:]) {
				m = nil
			}
		}
		if m == nil || clean(rest[m[1]:]) == "" {
			return start
		}
		start += m[1]
	}
}

// find returns the first match that is not at the start, where it would be the title itself.
func find(re *regexp.Regexp, name string, start int) *span {
	for from := start; from < len(name); {
		m := re.FindStringSubmatchIndex(name[from:])
		if m == nil {
			return nil
		}
		at := span{from + m[2], from + m[3]}
		if clean(name[start:at.start]) != "" {
			return &at
		}
		from = at.end
	}
	return nil
}

func findEpisode(name string, start int, guess *Guess) *span {
	if m := cjkEpisode.FindStringIndex(name[start:]); m != nil && m[0] > 0 {
		return &span{start + m[0], start + m[1]}
	}
	for _, re := range episodes {
		m := re.FindStringSubmatchIndex(name[start:])
		if m == nil || codec.MatchString(name[start+m[0]:start+m[1]]) || clean(name[start:start+m[2]]) == "" {
			continue
		}
		value := func(group string) int {
			index := re.SubexpIndex(group)
			if index < 0 || m[2*index] < 0 {
				return 0
			}
			n, _ := strconv.Atoi(name[start+m[2*index] : start+m[2*index+1]])
			return n
		}
		guess.Season, guess.Episode = value("season"), value("episode")
		return &span{start + m[2], start + m[3]}
	}
	return nil
}

// findYear prefers a year in brackets, then the last one before any other tag. A year that starts
// the name is the title, as in "2012" or "1917".
func findYear(name string, start int, marks []span) *span {
	limit := firstMark(name, start, marks)
	if m := years.FindStringSubmatchIndex(name[start:limit]); m != nil && clean(name[start:start+m[2]]) != "" {
		return &span{start + m[2], start + m[3]}
	}
	var inside, before, after *span
	for _, m := range year.FindAllStringIndex(name[start:], -1) {
		at := span{start + m[0], start + m[1]}
		switch {
		case !isYear(name, start, at) || covered(at, marks):
		case inside == nil && inBrackets(name, at):
			inside = &at
		case at.start < limit:
			before = &at
		case after == nil:
			after = &at
		}
	}
	return cmp.Or(inside, before, after)
}

// isYear tells if four digits are a possible year with a title before it.
func isYear(name string, start int, at span) bool {
	if !isolated(name, at) || clean(name[start:at.start]) == "" {
		return false
	}
	n, _ := strconv.Atoi(name[at.start:at.end])
	return n >= 1900 && n <= time.Now().Year()+5
}

func covered(at span, marks []span) bool {
	return slices.ContainsFunc(marks, func(m span) bool { return at.start >= m.start && at.end <= m.end })
}

func inBrackets(name string, at span) bool {
	return strings.IndexByte("([", name[at.start-1]) >= 0 && at.end < len(name) && strings.IndexByte(")]", name[at.end]) >= 0
}

func isolated(name string, at span) bool {
	return (at.start == 0 || strings.IndexByte(seps, name[at.start-1]) >= 0) &&
		(at.end == len(name) || strings.IndexByte(seps, name[at.end]) >= 0)
}

// trimWeak drops words such as "PROPER" or "FRENCH" from the end of the title.
func trimWeak(name string, start, end int) int {
	for {
		words := strings.TrimRight(name[start:end], seps)
		cut := strings.LastIndexAny(words, seps) + 1
		if cut == 0 || clean(words[:cut]) == "" {
			return end
		}
		m := weakTags.FindStringIndex(words[cut:])
		// Lower case words are more likely to be in the title: "Lost in Translation" has no tags.
		if m == nil || m[1]-m[0] != len(words)-cut {
			return end
		}
		end = start + cut
	}
}

// title takes the first part of the text before the tags.
func title(text string) string {
	if at := strings.IndexAny(text, "([{"); at > 0 && clean(text[:at]) != "" {
		text = text[:at]
	}
	if m := dashes.FindStringIndex(text); m != nil && clean(text[:m[0]]) != "" {
		text = text[:m[0]]
	}
	text = clean(text)
	return comma.ReplaceAllString(text, "$2 $1")
}

// moreTitles finds what title leaves out: the part after a dash, and another title in brackets, as in
// "Ao no Hako (Blue Box)".
func moreTitles(text string) (full, other string) {
	full = text
	if at := strings.IndexAny(text, "([{"); at > 0 && clean(text[:at]) != "" {
		full = text[:at]
		if m := inParentheses.FindStringSubmatch(text[at:]); m != nil && !tags.MatchString(m[1]) {
			// A single word is more often a country or an edition: "The Office (US)".
			if other = clean(m[1]); !strings.Contains(other, " ") {
				other = ""
			}
		}
	}
	full = clean(dashes.ReplaceAllString(full, " "))
	return comma.ReplaceAllString(full, "$2 $1"), other
}

// clean turns separators into spaces, but keeps the dots of "S.H.I.E.L.D." and of "2.0" in a name
// that uses spaces.
func clean(text string) string {
	out := []byte(text)
	keepDot := false
	for i := range out {
		if !isSep(text, i) || strings.IndexByte(",:;-/\\", text[i]) >= 0 {
			continue
		}
		if inInitials(text, i) {
			keepDot = keepDot || text[i] == '.'
			continue
		}
		out[i] = ' '
	}
	for _, m := range decimal.FindAllStringIndex(text, -1) {
		if (m[0] == 0 || text[m[0]-1] != '.') && (m[1] == len(text) || text[m[1]] != '.') {
			copy(out[m[0]:m[1]], text[m[0]:m[1]])
		}
	}
	trim := seps
	if keepDot {
		trim = strings.ReplaceAll(seps, ".", "")
	}
	return spaces.ReplaceAllString(strings.Trim(string(out), trim), " ")
}

// isSep tells if there is a separator, or nothing, at a position.
func isSep(text string, i int) bool {
	return i < 0 || i >= len(text) || strings.IndexByte(seps, text[i]) >= 0
}

// betweenSingles tells if a separator is between two single characters.
func betweenSingles(text string, i int) bool {
	return i > 0 && i < len(text) && isSep(text, i) && isSep(text, i-2) && !isSep(text, i-1) &&
		(i+2 >= len(text) || (isSep(text, i+2) && !isSep(text, i+1)))
}

// inInitials tells if a separator is part of something like "S.H.I.E.L.D.".
func inInitials(text string, i int) bool {
	if !betweenSingles(text, i) {
		return false
	}
	previous := betweenSingles(text, i-2) && text[i-2] == text[i]
	next := betweenSingles(text, i+2) && text[i+2] == text[i]
	if !previous && !next {
		return false
	}
	return text[i-1] < '0' || text[i-1] > '9' || strings.Trim(text[i+1:], seps) != ""
}
