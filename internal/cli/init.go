package cli

import (
	"bufio"
	"cmp"
	"context"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"
	"time"

	"github.com/spf13/cobra"

	"github.com/lightglitch/seekerr/v2/internal/arr"
	"github.com/lightglitch/seekerr/v2/internal/config"
	"github.com/lightglitch/seekerr/v2/internal/httpx"
)

//go:embed seekerr.yaml.tmpl
var starter string

type starterApp struct {
	URL, Key, Quality, RootFolder string
	Options                       *arr.Options
}

type starterData struct {
	Radarr, Sonarr starterApp
	Mdblist, Omdb  string
}

func initCommand(path *string) *cobra.Command {
	var data starterData
	var force bool
	cmd := &cobra.Command{
		Use:   "init",
		Short: "Create a configuration file.",
		Long: `Create a configuration file.

It asks for the addresses and keys that are not given as flags, and reads the quality
profiles and root folders from Radarr and Sonarr.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			target := cmp.Or(*path, config.DefaultPath())
			if _, err := os.Stat(target); err == nil && !force {
				return fmt.Errorf("%s already exists, use --force to replace it", target)
			}
			out := cmd.OutOrStdout()

			input := bufio.NewScanner(cmd.InOrStdin())
			info, err := os.Stdin.Stat()
			interactive := err == nil && info.Mode()&os.ModeCharDevice != 0
			ask := func(question string, value *string) {
				if *value != "" || !interactive {
					return
				}
				_, _ = fmt.Fprint(out, question+": ")
				if input.Scan() {
					*value = strings.TrimSpace(input.Text())
				}
			}
			ask("Radarr URL, such as http://192.168.1.100:7878 (empty to skip)", &data.Radarr.URL)
			if data.Radarr.URL != "" {
				ask("Radarr API key (Settings > General)", &data.Radarr.Key)
			}
			ask("Sonarr URL, such as http://192.168.1.100:8989 (empty to skip)", &data.Sonarr.URL)
			if data.Sonarr.URL != "" {
				ask("Sonarr API key (Settings > General)", &data.Sonarr.Key)
			}
			ask("MDBList API key, for the ratings (free at https://mdblist.com/preferences/#api)", &data.Mdblist)
			ask("OMDb API key, the backup for the ratings (free at https://www.omdbapi.com/apikey.aspx, empty to skip)", &data.Omdb)

			client := httpx.New(20*time.Second, 0, 0, 0, "seekerr")
			data.Radarr.choose(cmd, "Radarr", arr.NewRadarr(config.Radarr{URL: data.Radarr.URL, APIKey: data.Radarr.Key}, client).Options)
			data.Sonarr.choose(cmd, "Sonarr", arr.NewSonarr(config.Sonarr{URL: data.Sonarr.URL, APIKey: data.Sonarr.Key}, client).Options)

			if err := createConfig(target, data); err != nil {
				return err
			}
			say(out, "Created %s. Review it, then run \"seekerr check\" and \"seekerr import --dry-run\".", target)
			return nil
		},
	}
	flags := cmd.Flags()
	flags.StringVar(&data.Radarr.URL, "radarr-url", "", "address of Radarr")
	flags.StringVar(&data.Radarr.Key, "radarr-key", "", "API key of Radarr")
	flags.StringVar(&data.Sonarr.URL, "sonarr-url", "", "address of Sonarr")
	flags.StringVar(&data.Sonarr.Key, "sonarr-key", "", "API key of Sonarr")
	flags.StringVar(&data.Mdblist, "mdblist-key", "", "API key of MDBList")
	flags.StringVar(&data.Omdb, "omdb-key", "", "API key of OMDb")
	flags.BoolVar(&force, "force", false, "replace an existing file")
	return cmd
}

// choose fills in the first quality profile and root folder of the application.
func (a *starterApp) choose(cmd *cobra.Command, name string, read func(context.Context) (*arr.Options, error)) {
	if a.URL == "" || a.Key == "" {
		return
	}
	options, err := read(cmd.Context())
	if err != nil {
		say(cmd.OutOrStdout(), "Could not read the options of %s, so set them in the file: %v", name, err)
		return
	}
	a.Options = options
	if len(options.Profiles) > 0 {
		a.Quality = options.Profiles[0]
	}
	if len(options.RootFolders) > 0 {
		a.RootFolder = options.RootFolders[0]
	}
}

func createConfig(path string, data starterData) error {
	text, err := render(data)
	if err != nil {
		return err
	}
	// The file has API keys, so only the user can read it.
	return errors.Join(os.MkdirAll(filepath.Dir(path), 0o755), os.WriteFile(path, []byte(text), 0o600))
}

func render(data starterData) (string, error) {
	t, err := template.New("").Funcs(template.FuncMap{
		"join":  func(s []string) string { return strings.Join(s, ", ") },
		"quote": func(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" },
	}).Parse(starter)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	err = t.Execute(&b, data)
	return b.String(), err
}
