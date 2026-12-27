package config

import (
	"os"
	"strings"
	"testing"
)

const old = `# My settings
cron: "0 1 * * *"

services:
  # slow internet
  Resty:
    debug: true
    timeout: 45s # long
    retry: 7

  guessIt: { type: command }

  mdblist: { apiKey: KEY }
  radarr: { url: "http://radarr", apiKey: KEY, quality: HD }

notifications:
  slack: { webhook: "https://hooks.example/x", events: [REVISION_MOVIE] }

importer:
  revision: true # nearly good
  filter:
    minImdb: 7
    revision: ['Year < 1950']
  lists:
    guessit: # only its name
      type: rss
      url: http://feed
      guessIt: true
      filter: { minImdb: 8, revision: [] }
`

const upgraded = `# My settings
cron: "0 1 * * *"

services:
  # slow internet
  http:
    timeout: 45s # long
    retry: 7


  mdblist: {apiKey: KEY}
  radarr: {url: "http://radarr", apiKey: KEY, quality: HD}

notifications:
  slack: {webhook: "https://hooks.example/x", events: [REVISION_MOVIE]}

importer:
  nearMisses: true # nearly good
  filter:
    minImdb: 7
  lists:
    guessit: # only its name
      type: rss
      url: http://feed
      filter: {minImdb: 8}
`

func upgradeText(t *testing.T, text string) (string, *Config) {
	t.Helper()
	c, err := Parse("seekerr.yaml", []byte(text))
	if err != nil {
		t.Fatal(err)
	}
	out, now, err := c.Upgrade([]byte(text))
	if err != nil {
		t.Fatal(err)
	}
	if c.Upgradable([]byte(text)) != (string(out) != text) {
		t.Error("Upgradable is wrong")
	}
	return string(out), now
}

func TestUpgradeKeepsTheValues(t *testing.T) {
	got, now := upgradeText(t, old)
	if got != upgraded {
		t.Errorf("got\n%s", got)
	}
	if http := now.Services.HTTP; http.Timeout.String() != "45s" || http.Retry != 7 || !now.Importer.NearMisses || len(now.Warnings) != 0 {
		t.Errorf("got %+v, %v, %v", http, now.Importer.NearMisses, now.Warnings)
	}
	if again, _ := upgradeText(t, got); again != got {
		t.Errorf("the second time changed it:\n%s", again)
	}
}

func TestUpgradeKeepsNewNames(t *testing.T) {
	text := strings.Replace(old, "  guessIt:", "  http: { retry: 3 }\n  guessIt:", 1)
	text = strings.Replace(text, "  revision: true", "  nearMisses: false\n  revision: true", 1)
	got, now := upgradeText(t, text)
	if now.Services.HTTP.Retry != 3 || now.Services.HTTP.Timeout.String() != "45s" || now.Importer.NearMisses || strings.Contains(strings.ToLower(got), "resty") {
		t.Errorf("got\n%s", got)
	}
}

func TestUpgradeVersion1File(t *testing.T) {
	file, err := os.ReadFile("testdata/v1.yaml")
	if err != nil {
		t.Fatal(err)
	}
	got, now := upgradeText(t, string(file))
	for _, warning := range now.Warnings {
		if strings.Contains(warning, "no longer needed") || strings.Contains(warning, "is now") || strings.Contains(warning, "was replaced") {
			t.Errorf("still warns: %s", warning)
		}
	}
	if !strings.Contains(got, "# Field name") && !strings.Contains(got, "Field name   |") {
		t.Errorf("lost comments:\n%s", got)
	}
}

// The section logger is not for the web page, and a wrong name can be a mistake of the user.
func TestUpgradeLeavesOtherWarnings(t *testing.T) {
	text := strings.Replace(upgraded, "cron:", "logger: { time_format: x }\ncrom: x\ncron:", 1)
	if got, now := upgradeText(t, text); got != text || len(now.Warnings) != 2 {
		t.Errorf("got %v\n%s", now.Warnings, got)
	}
}
