package filter

import (
	"strings"
	"testing"

	"github.com/lightglitch/seekerr/v2/internal/media"
)

func TestScores(t *testing.T) {
	two, trakt, letterboxd := 2, 70, 3.5
	f, err := New(Config{MinScores: &two, MinTrakt: &trakt, MinLetterboxd: &letterboxd, Exclude: []string{"Ratings.Letterboxd > 4.9"}})
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		ratings media.Ratings
		want    string
	}{
		{media.Ratings{}, "0 sites have a score"},
		{media.Ratings{Imdb: 8}, "1 sites have a score"},
		{media.Ratings{Imdb: 8, Metacritic: 80}, ""}, // no Trakt or Letterboxd score is fine
		{media.Ratings{Trakt: 70, Letterboxd: 3.5}, ""},
		{media.Ratings{Imdb: 8, Trakt: 69}, "Trakt 69 is below 70"},
		{media.Ratings{Imdb: 8, Letterboxd: 3.4}, "Letterboxd 3.4 is below 3.5"},
		{media.Ratings{Imdb: 8, Letterboxd: 5}, "rule:"},
	} {
		got := f.Reject(media.Item{Type: media.Movie, Ratings: test.ratings})
		if (test.want == "") != (got == "") || !strings.Contains(got, test.want) {
			t.Errorf("%+v: got %q, want %q", test.ratings, got, test.want)
		}
	}
}
