import type { Item, Run } from "~/api"
import { decimal, locale, t } from "~/i18n"

const dates = new Intl.DateTimeFormat(locale, {
  dateStyle: "medium",
  timeStyle: "short"
})
const relative = new Intl.RelativeTimeFormat(locale, { numeric: "auto" })

export const date = (text: string) => dates.format(new Date(text))

const days = new Intl.DateTimeFormat(locale, {
  month: "short",
  day: "numeric"
})

/** day has no year, for dates of the last weeks. */
export const day = (text: string) => days.format(new Date(text))

/** ago returns "5 minutes ago" or "in 2 hours". */
export function ago(text: string, now = Date.now()) {
  const seconds = (new Date(text).getTime() - now) / 1000
  for (const [unit, size] of [
    ["day", 86400],
    ["hour", 3600],
    ["minute", 60]
  ] as const) {
    if (Math.abs(seconds) >= size) {
      return relative.format(Math.round(seconds / size), unit)
    }
  }
  return relative.format(Math.round(seconds), "second")
}

export function duration(run: Pick<Run, "started" | "finished">) {
  const seconds = Math.round(
    (new Date(run.finished).getTime() - new Date(run.started).getTime()) / 1000
  )
  return seconds < 60
    ? `${seconds} s`
    : `${Math.floor(seconds / 60)} min ${seconds % 60} s`
}

/** The results in the order that matters to the user, with their names on the page. */
export const outcomes: Record<string, string> = {
  added: t("Added"),
  "would add": t("Would add"),
  failed: t("Failed"),
  "near miss": t("Near miss"),
  rejected: t("Rejected"),
  existing: t("Already there"),
  excluded: t("Excluded")
}

/** The same for more than one title. */
export const manyOutcomes: Record<string, string> = {
  added: t("Added|many"),
  "would add": t("Would add|many"),
  failed: t("Failed|many"),
  "near miss": t("Near miss|many"),
  rejected: t("Rejected|many"),
  existing: t("Already there|many"),
  excluded: t("Excluded|many")
}

/** counts adds up the results of all lists of an import. */
export function counts(run: Run) {
  const total: Record<string, number> = {}
  for (const list of run.lists ?? []) {
    for (const [outcome, count] of Object.entries(list.counts)) {
      total[outcome] = (total[outcome] ?? 0) + count
    }
  }
  return total
}

/** lastOf finds the last import of a list. */
export function lastOf(runs: Run[], name: string) {
  for (const run of runs) {
    const list = run.lists?.find((l) => l.name === name)
    if (list) return { run, list }
  }
}

/** links has the pages of a title on other sites. */
export function links(item: Item): [site: string, address: string][] {
  const movie = item.type === "movie"
  const imdb = /^tt\d+$/.test(item.imdb) && item.imdb
  const found: [string, string | false | 0][] = [
    ["IMDb", imdb && `https://www.imdb.com/title/${imdb}/`],
    [
      "TMDB",
      item.tmdb &&
        `https://www.themoviedb.org/${movie ? "movie" : "tv"}/${item.tmdb}`
    ],
    [
      "TheTVDB",
      item.tvdb && `https://www.thetvdb.com/?tab=series&id=${item.tvdb}`
    ],
    ["Trakt", imdb && `https://trakt.tv/search/imdb/${imdb}`],
    [
      "Letterboxd",
      movie && item.tmdb && `https://letterboxd.com/tmdb/${item.tmdb}`
    ],
    [
      "MDBList",
      imdb && `https://mdblist.com/${movie ? "movie" : "show"}/${imdb}`
    ]
  ]
  return found.filter((link): link is [string, string] => !!link[1])
}

export type Score = {
  site: string
  text: string
  minimum: string // empty when there is none
  low: boolean
}

/** scores has the known ratings, as their sites write them. */
export function scores(
  item: Item,
  minimums: Record<string, number> = {}
): Score[] {
  const write: [string, string, (score: number) => string][] = [
    ["Imdb", "IMDb", decimal],
    ["RottenTomatoes", "Rotten Tomatoes", (n) => `${n}%`],
    ["Metacritic", "Metacritic", String],
    ["Trakt", "Trakt", (n) => `${n}%`],
    ["Letterboxd", "Letterboxd", decimal],
    ["Anilist", "AniList", (n) => `${n}%`]
  ]
  return write.flatMap(([name, site, text]) => {
    const score = item.ratings[name]
    if (!score) return []
    const minimum = minimums[name] || 0
    return [
      {
        site,
        text: text(score),
        minimum: minimum ? text(minimum) : "",
        low: score < minimum
      }
    ]
  })
}

/** MDBList and OMDb have other names for these genres, and Seekerr keeps both for the rules. */
const sameGenre: Record<string, string[]> = {
  "Sci-Fi": ["Science Fiction"],
  "Film-Noir": ["Film Noir"],
  "Game-Show": ["Game Show"],
  "Reality-TV": ["Reality", "Reality TV"],
  "Talk-Show": ["Talk", "Talk Show"]
}

/** genres is a line such as "Crime, Drama, Music", with every genre once. */
export const genres = (item: Item) =>
  item.genres
    .filter((name) => !sameGenre[name]?.some((n) => item.genres.includes(n)))
    .join(", ")

/** facts is a line such as "Movie, 1 h 45 min, Drama, Crime". */
export function facts(item: Item) {
  const hours = Math.floor(item.runtime / 60)
  const length = `${hours ? `${hours} h ` : ""}${item.runtime % 60} min`
  return [
    item.type === "movie" ? t("Movie") : t("Series"),
    ...(item.runtime ? [length] : []),
    ...(item.genres.length ? [genres(item)] : [])
  ].join(", ")
}

/** picture asks TMDB for a small picture, because the original ones are very big. */
export const picture = (address: string, width: number) =>
  address.replace(
    /^(https:\/\/image\.tmdb\.org\/t\/p\/)original\//,
    `$1w${width}/`
  )

/** serverTime shows a time as a clock in the time zone of the server would. */
export const serverTime = (time: string) =>
  new Date(time.slice(0, 19) + "Z").toLocaleString(locale, {
    timeZone: "UTC",
    weekday: "long",
    day: "numeric",
    month: "long",
    hour: "numeric",
    minute: "2-digit"
  })

/** sameZone tells if the server and the browser have the same time then. */
export const sameZone = (time: string) =>
  new Date(time.slice(0, 19)).getTime() === new Date(time).getTime()
