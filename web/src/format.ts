import type { Item, Run } from "~/api"

const dates = new Intl.DateTimeFormat(undefined, {
  dateStyle: "medium",
  timeStyle: "short"
})
const relative = new Intl.RelativeTimeFormat(undefined, { numeric: "auto" })

export const date = (text: string) => dates.format(new Date(text))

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
  added: "Added",
  "would add": "Would add",
  failed: "Failed",
  "near miss": "Near miss",
  rejected: "Rejected",
  existing: "Already there",
  excluded: "Excluded"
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

export function link(item: Item) {
  if (/^tt\d+$/.test(item.imdb)) {
    return `https://www.imdb.com/title/${item.imdb}/`
  }
  if (item.type === "movie" && item.tmdb) {
    return `https://www.themoviedb.org/movie/${item.tmdb}`
  }
  return item.tvdb
    ? `https://www.thetvdb.com/?tab=series&id=${item.tvdb}`
    : undefined
}
