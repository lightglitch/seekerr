# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [2.4.1] - 2026-12-29

### Changed

- The switch on the card of a list saves right away. Other changes that are not saved stay as they are.

## [2.4.0] - 2026-12-29

### Added

- Each list has a switch to disable it, or `enabled: false` in the configuration. Imports skip disabled lists, and their
  settings stay. Lists without this setting are enabled, so nothing changes for existing configurations.

## [2.3.0] - 2026-12-28

### Added

- A button to clear the history, which asks first.

### Changed

- The history shows a title once for each list and result, with the newest import and how many times it happened. Before,
  every import repeated it. Choose the date of an import to see all of its titles.

## [2.2.0] - 2026-12-28

### Added

- The history can show only movies or only series, and has a column with the genres.

### Changed

- Imports start at 25 minutes past the hour by default, because the search of Sonarr often fails exactly on the hour.
  A schedule in the configuration file stays the same.

## [2.1.0] - 2026-12-27

### Added

- A link to GitHub next to the version, in the menu at the bottom of the sidebar.
- The documentation starts with the goal of Seekerr and how it works.

## [2.0.0] - 2026-12-27

Seekerr now also adds series to Sonarr, reads more sites, and has a web interface to set it up and follow the imports.
Configuration files of version 1 still work, but some defaults changed: read [how to upgrade](docs/migrating-to-v2.md).

### Added

- Series, through Sonarr 4. Lists have a new `media` setting: `movie`, `series` or `both`.
- Settings `quality`, `rootFolder` and `monitor` for single lists.
- List types `anilist`, `mdblist`, `tmdb` and `letterboxd`, and Trakt shows and watchlists.
- Commands `init`, to create a configuration, and `check`, to test it.
- `import --dry-run`, which shows what would be added and why the rest is rejected.
- Simple filters such as `minImdb`, `minVotes`, `genres` and `excludeGenres`, and a separate `seriesFilter`.
- Ratings from MDBList, which also has Trakt and Letterboxd, with the filters `minTrakt` and `minLetterboxd`.
- Setting `anime` for feeds with Japanese titles, which are found in AniList.
- Scores of anime from AniList, with the filter `minAnilist`.
- Filter `minScores`, for the number of sites that need to have a score.
- Notifications through Discord and Telegram, and `check --notify` to test them.
- Events `ADDED_SERIES`, and `PROBLEMS` for lists and services that stop working.
- Setting `importer.nearMisses` and event `NEAR_MISSES`, for items with only one score that is a bit too low.
- Warnings about unknown settings, to find typing mistakes.
- A web interface for `seekerr cron`, off by default, with the progress, the history, the settings and
  buttons to start imports. It has six colour themes, light and dark, and works on phones.
  Titles have a poster, a synopsis, ratings (green or red, when the filter has a minimum) and links
  to other sites, and the status highlights the best new one.
- A button on the page adds a near miss to Radarr or Sonarr after all.
- The page has a form for the schedule, which shows the next imports.
- An editor for the rules, with colours, suggestions, examples and a check while typing.
- Buttons that test Radarr, Sonarr and the keys of the data services before they are saved.
- The page asks before it removes a list, key or webhook, and shows which pages have changes that are not saved.
- The first setup can be done in the web interface, when it is on and there is no configuration yet.
- A button on the page gives old settings in the configuration file their current names, and keeps the values.
- An Unraid template, and a new icon. `PUID`, `PGID` and `UMASK` set the owner of the files in Docker.
- The web interface and its documentation in English, French and European Portuguese. It follows the browser,
  and the menu at the bottom of the sidebar changes it.
- Documentation of every page and setting, in the `docs` folder and in the web interface.
- An example with a sign-in for the web interface, with Tinyauth and Caddy.
- A database next to the configuration, with the ratings of the last day, sent messages and the last 100 imports.
- Tests, and checks for every pull request.

### Changed

- Ratings come from MDBList when it has a key, and OMDb is the backup. One of the two keys is enough, and with only a key of
  OMDb everything stays the same. With MDBList, `Language` only has the original language.
- Movies need an IMDb rating of 7 and 1000 votes when there is no `filter`. Before, everything was added.
- A `rootFolder` that Radarr does not have is an error, because Radarr refuses every addition to it.
- The Docker tag `latest` is now the last release. Changes that are not released yet have the tag `edge`.
- Release names are read by a built-in Go adaptation of [GuessIt](https://github.com/guessit-io/guessit), under the
  LGPL v3 or later. The Docker image no longer has Python.
- `services.resty` is now `services.http`, with 2 retries by default.
- A list without a `limit` reads 100 items instead of 1000.
- The default of `monitored` is now `true`, and of `minimumAvailability` is `released`.
- Ratings are kept for a day, also after a restart, to stay under the limits of free keys. MDBList gives the ones of up to 50
  titles with one call.
- Notifications show all known ratings, genres and runtime, and no longer show unknown scores as 0.
- `FINISH_FEED` and `FINISH_ALL_FEEDS` list what was added, and are not sent when nothing happened.
- An item rejected by one list can still be added by another one with other filters.
- `import` ends with an error code when a list or service fails.
- The Go module is now `github.com/lightglitch/seekerr/v2`. All dependencies were updated.

### Removed

- Reading IMDb web pages, which IMDb blocks. Use a CSV export or a copy of the list on MDBList.
- The `revision` settings and events. Near misses replace them, without a second set of rules.
- The `services.guessIt` and `guessIt` settings, which are ignored.

### Fixed

- Only the first item of an RSS feed was processed, or none when Radarr had a movie without an IMDb ID.
- A mistake in a filter rule disabled it and the rules after it, so unwanted movies were added.
- The filter of one list could change the filter of other lists.
- Movies that Radarr refused could be reported as added.
- Crashes when Radarr had an error, or when the configuration was missing.
- A wrong Radarr API key or quality profile was accepted.
- Anime releases with a translated title in brackets, or with a dash in the title, are matched to the right series.
- Titles from feeds could be matched to the wrong movie, because OMDb was searched by title. Radarr and Sonarr now
  identify them.
- New movies were rejected when OMDb did not have their runtime. Radarr and Sonarr are now asked for it.
- Movies were judged without ratings when OMDb had an error.
- Environment variables were ignored for the settings of services.
- `logger.timeFormat` was ignored.

### Security

- API keys and webhooks no longer appear in the log when a call fails.
- OMDb is called over HTTPS.

[Unreleased]: https://github.com/lightglitch/seekerr/compare/v2.4.1...HEAD
[2.4.1]: https://github.com/lightglitch/seekerr/compare/v2.4.0...v2.4.1
[2.4.0]: https://github.com/lightglitch/seekerr/compare/v2.3.0...v2.4.0
[2.3.0]: https://github.com/lightglitch/seekerr/compare/v2.2.0...v2.3.0
[2.2.0]: https://github.com/lightglitch/seekerr/compare/v2.1.0...v2.2.0
[2.1.0]: https://github.com/lightglitch/seekerr/compare/v2.0.0...v2.1.0
[2.0.0]: https://github.com/lightglitch/seekerr/compare/v1.0.8...v2.0.0
