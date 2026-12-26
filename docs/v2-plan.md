# Seekerr v2: review and plan

> **History.** This is the review of version 1 that led to version 2. The problems below are fixed, and the plan was
> extended with series, more list sites and a built-in GuessIt. See the [changelog](../CHANGELOG.md).

Review of v1.0.8 plus dependency bumps (`c783e97`), December 2026.
"Reproduced" means confirmed by running the real code against fake services. The rest comes from reading the code.

## Findings

### Critical

| # | Problem | Where | Evidence |
| --- | --- | --- | --- |
| C1 | Only the first RSS movie per run is processed. RSS items have no IMDb ID yet, so they all share the key `""` | `importer.go` `processProviderItem` | Reproduced: 3 items in, 1 processed |
| C2 | If any movie in Radarr has no IMDb ID, every RSS item is skipped as "already added" | same, `initCache` | Reproduced: 3 items in, 0 processed |
| C3 | A typo in a filter rule disables that rule and all rules after it, so unwanted movies are added | `processProviderList` ignores the `InitRules` error | Reproduced |
| C4 | One list's `filter` override leaks into other lists, depending on random map order | `getListsConfigurations` merges into shared config | Reproduced: 36 of 50 runs |
| C5 | A failed add can be reported as "[ADDED]" and notified, when Radarr or a proxy returns a non-JSON error | `radarr.go` `AddMovie` only checks for 400 | Reproduced with 401, 500, 503 |
| C6 | Crash when a Radarr lookup returns an error status | `LookupMovie*` returns `nil, nil` | Reproduced: nil pointer panic |

### Warnings

| # | Problem | Evidence |
| --- | --- | --- |
| W1 | A rejected Radarr API key is accepted at startup; an unknown quality profile becomes profile ID 0 | Reproduced |
| W2 | Missing config file gives a Go stack trace; a missing or rejected Radarr config crashes later | Reproduced |
| W3 | API keys are written to logs on network errors, since they are part of the URL. OMDb is also called over plain HTTP | Reproduced for OMDb; Gotify's token is exposed the same way |
| W4 | `SEEKERR_*` variables are ignored for all service settings, so Docker users cannot pass keys that way | Reproduced |
| W5 | A partial `services.resty` block resets the other values to zero, including no timeout at all | Reproduced |
| W6 | If OMDb fails or hits its daily quota, the movie is treated as unrated. The sample rules reject it; looser rules would add it | Read |
| W7 | If the Radarr library cannot be loaded, the import carries on with an empty cache | Read |
| W8 | Errors from list providers are discarded, so a dead source looks like an empty list | Read |
| W9 | `logger.timeFormat` does nothing: the code reads `logger.time_format` | Read |
| W10 | Cron runs can overlap, and cron log fields are garbled | Read |
| W11 | The Radarr URL breaks without a trailing slash | Read |
| W12 | The RSS limit is off by one; Trakt can return more than the limit | Read |
| W13 | `govulncheck` reports 16 reachable vulnerabilities, in `golang.org/x/net` and the Go 1.26.10 standard library | Ran |
| W14 | The release is broken: the workflow uses the unpinned `goreleaser-action@master`, and current GoReleaser rejects the old config format | Ran `goreleaser check` |
| W15 | No tests, `go vet` fails, and no CI job checks either. Go 1.18 and Alpine 3.16 images are end of life | Ran |

### List sources

| Source | What we saw | Confidence |
| --- | --- | --- |
| RARBG (sample) | Feed responds with 2 bytes and no items | High: remove it |
| IMDb (sample) | The list redirects to an Amazon shop page; other IMDb pages return an empty bot challenge | High that plain HTTP scraping is blocked |
| Radarr's public IMDb list service | 503 on both lists tried | May be temporary |
| Trakt | 403 without a key | Unknown: needs a test with a real key. A third-party changelog says new API apps are disabled |
| OMDb | Up, needs a key | Good |

So three of the four concepts in the sample config are dead or uncertain, and a new user may have no working list.

### What works well

- Clean split between providers, services, notifications and the importer; new sources are easy to add.
- `expr` filter rules are powerful and checked at compile time.
- Small footprint: one binary, one config file, no database.

## Plan

### Phase 0: check sources with real keys

- Trakt: official lists and a public user list with an existing key.
- TMDB as a new source (`popular`, `now_playing`, `trending`, public lists). Radarr already uses TMDB IDs.

### Phase 1: correctness

- Tests first, using fake HTTP services, including the sample filter rules.
- Dedupe by TMDB ID, then IMDb ID, then title and year; check again after OMDb fills in the ID (C1, C2).
- Refuse to run with invalid rules, and never share filter config between lists (C3, C4).
- Treat every non-2xx response as an error; never return `nil, nil` (C5, C6, W1, W8).
- Stop if the Radarr library cannot be loaded; skip and report movies whose ratings failed to load (W6, W7).
- Redact secrets from logs and use HTTPS for OMDb (W3).
- Fix W5 and W9 to W12.

### Phase 2: easy to use

- `seekerr import --dry-run`: show what would be added or rejected, and which rule rejected it.
- `seekerr check`: validate config, keys, quality profile, root folder, rules and lists, with clear messages.
- `seekerr init`: write a commented starter config, listing the real Radarr profiles and folders.
- Typed config with defaults, so the minimum is the Radarr URL and key, an OMDb key and one list.
- Environment variables for every service setting (W4).
- Simple filters such as `minImdb: 7` and `minVotes: 1000`, with `exclude` expressions kept for advanced use.
- A sample config where every list works, a `docker-compose.yml`, and a short quick start in the README.
- GuessIt optional, with a clear message when a list needs it.

### Phase 3: toolchain and release

- Current Go and supported base images, pinned; update dependencies (`antonmedv/expr` is now `expr-lang/expr`).
- CI for vet, tests, lint and `govulncheck` on every pull request.
- GoReleaser v2 config, pinned action, version injected at build time.
- `CHANGELOG.md` (Keep a Changelog) and a v1 to v2 migration guide.

### Later

- Sonarr and series support. It touches every layer, so it is better as 2.1 on a stable base.

## Decisions needed

| Decision | Recommendation |
| --- | --- |
| Config compatibility | Keep reading v1 files, with warnings for deprecated keys |
| IMDb lists | Drop web scraping; support IMDb's CSV export instead |
| TMDB source | Add it |
| Sonarr | Leave for 2.1 |
