package lists

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/lightglitch/seekerr/v2/internal/httpx"
	"github.com/lightglitch/seekerr/v2/internal/media"
)

// imdb reads the CSV files that IMDb exports. IMDb blocks programs from reading its pages.
type imdb struct{ http *httpx.Client }

func isWeb(address string) bool {
	return strings.HasPrefix(address, "http://") || strings.HasPrefix(address, "https://")
}

func (s *imdb) check(list List) error {
	if list.URL == "" {
		return errors.New("url must be a CSV file exported from IMDb, such as watchlist.csv")
	}
	if u, err := url.Parse(list.URL); err == nil && isWeb(list.URL) && strings.HasSuffix("."+u.Hostname(), ".imdb.com") {
		return errors.New("IMDb blocks programs from reading its pages. Export the list as CSV and set url to the file, or use a copy of the list on MDBList")
	}
	return nil
}

func (s *imdb) read(ctx context.Context, list List, add func(media.Item) bool) error {
	var data []byte
	var err error
	if isWeb(list.URL) {
		_, data, err = s.http.Do(ctx, httpx.Request{URL: list.URL, Secret: true})
	} else {
		path := list.URL
		if !filepath.IsAbs(path) {
			path = filepath.Join(list.Dir, path)
		}
		data, err = os.ReadFile(path)
	}
	if err != nil {
		return err
	}
	reader := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(data, []byte("\ufeff"))))
	reader.FieldsPerRecord = -1
	rows, err := reader.ReadAll()
	if err != nil {
		return fmt.Errorf("reading the CSV file: %w", err)
	}
	columns := map[string]int{}
	if len(rows) > 0 {
		for i, name := range rows[0] {
			columns[name] = i
		}
	}
	if _, ok := columns["Const"]; !ok {
		return errors.New("this file is not an IMDb export, it has no \"Const\" column")
	}
	for _, row := range rows[1:] {
		value := func(name string) string {
			if i, ok := columns[name]; ok && i < len(row) {
				return row[i]
			}
			return ""
		}
		item := media.Item{Title: value("Title"), Year: atoi(value("Year")), Imdb: value("Const")}
		// Newer files have "TV Mini Series" and older ones "tvMiniSeries".
		switch strings.ToLower(strings.ReplaceAll(value("Title Type"), " ", "")) {
		case "movie", "tvmovie":
			item.Type = media.Movie
		case "tvseries", "tvminiseries":
			item.Type = media.Series
		default:
			continue // episodes, games and others
		}
		if !add(item) {
			return nil
		}
	}
	return nil
}
