# Upgrading from version 1

Keep your configuration file. Run `seekerr check` with the new version, and it tells you what to change.
Then run `seekerr import --dry-run` before starting `seekerr cron` again.

You need to change:

- **IMDb lists.** IMDb blocks programs from reading its pages, so these lists show an error and are skipped. Export the
  list as CSV and set `url` to the file, or find a copy on [MDBList](https://mdblist.com).
- **RARBG.** The site is gone, so remove the list.
- **Filters**, if you had none: movies now need an IMDb rating of 7 and 1000 votes. Set `minImdb: 0` in `filter` to add everything.
- **`minimumAvailability` and `limit`**, if you did not set them: the defaults are now `released` and 100.

You can clean up, but do not need to. **Update the file** on the [status page](web-interface.md#status) does most of it:

- `services.guessIt` and `guessIt` in lists are ignored. Seekerr reads release names itself.
- `revision: true` now turns on `importer.nearMisses`, which needs no rules, and `REVISION_MOVIE` is now `NEAR_MISSES`. The
  `revision` rules are ignored. Near misses only work with filters such as `minImdb`, not with `exclude` rules.
- `services.resty` is now `services.http`.
- Rules such as `Ratings.Imdb != 0 && Ratings.Imdb < 7` still work. `minImdb: 7` is shorter, and also rejects movies
  without a rating.

To add series, set `services.sonarr` and add lists with `media: series`. They use `seriesFilter`, not `filter`.

Expect more movies from RSS lists than before: version 1 only processed the first item of each run.
