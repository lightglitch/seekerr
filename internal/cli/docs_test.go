package cli

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var (
	docsLink    = regexp.MustCompile(`\]\(([^)\s]+)\)|src="([^"]+)"`)
	docsHeading = regexp.MustCompile(`(?m)^#+ (.+)$`)
	docsAnchor  = regexp.MustCompile(`[^a-z0-9 _-]`)
)

// TestDocsLinks finds links to files and headings that do not exist.
func TestDocsLinks(t *testing.T) {
	files, _ := filepath.Glob("../../docs/*.md")
	examples, _ := filepath.Glob("../../examples/*/*.md")
	files = append(append(files, examples...), "../../README.md")
	if len(files) < 9 {
		t.Fatalf("found only %d files", len(files))
	}
	for _, file := range files {
		for _, link := range docsLink.FindAllStringSubmatch(readDocs(t, file), -1) {
			target := link[1] + link[2]
			if strings.Contains(target, "://") {
				continue
			}
			path, anchor, _ := strings.Cut(target, "#")
			full := file
			if path != "" {
				full = filepath.Join(filepath.Dir(file), path)
			}
			if _, err := os.Stat(full); err != nil {
				t.Errorf("%s: %s does not exist", file, target)
			} else if anchor != "" && !hasHeading(readDocs(t, full), anchor) {
				t.Errorf("%s: %s has no such heading", file, target)
			}
		}
	}
}

func readDocs(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path) //nolint:gosec // files of this repository
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(data), "\r\n", "\n")
}

func hasHeading(text, anchor string) bool {
	for _, heading := range docsHeading.FindAllStringSubmatch(text, -1) {
		if strings.ReplaceAll(docsAnchor.ReplaceAllString(strings.ToLower(heading[1]), ""), " ", "-") == anchor {
			return true
		}
	}
	return false
}
