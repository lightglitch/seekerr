# guessit

Reads the title, year, season and episode from release names, in plain Go without dependencies.

```go
guessit.Parse("The.Matrix.1999.1080p.BluRay.x264-GROUP")
// {Type: movie, Title: "The Matrix", Year: 1999}
```

## Credits

This package is an adaptation of **[GuessIt](https://github.com/guessit-io/guessit)**, created by Nicolas Wack
and rewritten and maintained by Rémi Alvergnat and the
[GuessIt contributors](https://github.com/guessit-io/guessit/blob/develop/AUTHORS.md). The detection rules, tag
vocabularies and title clean-up follow the original, and `testdata/guessit.json` was derived from its test suite
(revision `f701600`). It is not affiliated with or endorsed by the GuessIt project.

Changes from the original (December 2026): rewritten in Go; only the type, title, year, season and episode are
read; folders in a path are not used.

`FullTitle` and `OtherTitle` are additions of this package.

## License

Copyright (c) 2011 - 2020, The GuessIt contributors.
Copyright (c) 2026, Mário Franco (Go adaptation).

GNU Lesser General Public License, version 3 or later, like GuessIt: see [LICENSE](LICENSE) and
[COPYING](COPYING). This applies to everything in this folder. The rest of Seekerr is MIT licensed.

## Differences on purpose

A wrong title makes Seekerr add the wrong movie, so when a name is ambiguous this package is more careful:

- "Part 3" stays in the title: "The Godfather Part 3" is not "The Godfather".
- `Name.COMPLETE.BLURAY` is a movie. GuessIt sees a series.
- A bare number is only an episode in anime and TV broadcast names: "Apollo 13" is a movie.
- A number or short word in front is kept: "2001 A Space Odyssey", "spider-man".
