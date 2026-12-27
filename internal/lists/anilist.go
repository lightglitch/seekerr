package lists

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/lightglitch/seekerr/v2/internal/anilist"
	"github.com/lightglitch/seekerr/v2/internal/media"
)

// aniList reads charts and the lists of users from https://anilist.co.
type aniList struct{ client *anilist.Client }

var aniListURL = regexp.MustCompile(`^https?://anilist\.co/user/([^/?#]+)(?:/animelist(?:/([^/?#]+))?)?/?$`)

func (s *aniList) check(list List) error {
	if chart, ok := strings.CutPrefix(list.URL, "anilist://"); ok {
		if !slices.Contains(anilist.Charts, chart) {
			return fmt.Errorf("AniList has no chart %q, only: %s", chart, strings.Join(anilist.Charts, ", "))
		}
		return nil
	}
	m := aniListURL.FindStringSubmatch(list.URL)
	if m == nil {
		return errors.New("url must look like anilist://trending or https://anilist.co/user/name/animelist/Planning")
	}
	if m[2] != "" && anilist.Statuses[strings.ToLower(m[2])] == "" {
		return fmt.Errorf("%q is not a list that seekerr can read, use Planning, Watching, Completed, Rewatching, Paused or Dropped", m[2])
	}
	return nil
}

func (s *aniList) read(ctx context.Context, list List, add func(media.Item) bool) error {
	if m := aniListURL.FindStringSubmatch(list.URL); m != nil {
		status := anilist.Statuses[strings.ToLower(m[2])]
		if status == "" {
			status = "PLANNING"
		}
		return s.client.User(ctx, m[1], status, add)
	}
	for _, t := range list.Media {
		if err := s.client.Chart(ctx, strings.TrimPrefix(list.URL, "anilist://"), t, list.Limit, add); err != nil {
			return err
		}
	}
	return nil
}
