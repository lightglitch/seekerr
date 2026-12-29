import { t } from "~/i18n"
import { server } from "~/server"

// The API of internal/web.

export type Import = {
  next: string
  running: boolean
  dryRun: boolean
  started: string
  list: string
  done: number
  total: number
}

export type List = {
  name: string
  type: string
  media: string
  error: string
  /** Imports skip the other ones. */
  enabled: boolean
  /** The lowest scores that pass the filters now. Zero is no minimum. */
  minimums: Partial<Record<Item["type"], Record<string, number>>>
}

export type Status = {
  version: string
  warnings: string[]
  /** Seekerr can solve some of the warnings. */
  upgradable: boolean
  /** What is missing before anything can be imported, or empty. */
  setup: string
  ratings: string[]
  lists: List[]
  import: Import
  history: boolean
  lastRun: number
  user: { name: string; email: string }
}

export type Connection = {
  name: string
  error: string
  version: string
  profiles: string[]
  rootFolders: string[]
}

export type ListRun = {
  name: string
  error: string
  counts: Record<string, number>
}

export type Run = {
  id: number
  started: string
  finished: string
  dryRun: boolean
  /** Only one title, which the user added. */
  single: boolean
  problems: string[] | null
  lists: ListRun[] | null
}

export type Item = {
  id: number
  run: number
  started: string
  dryRun: boolean
  list: string
  type: "movie" | "series"
  title: string
  year: number
  imdb: string
  tmdb: number
  tvdb: number
  outcome: string
  reason: string
  /** This or a later import added it, or found it in the library. */
  inLibrary: boolean
  /** How many imports had this result for the title in this list, and the first one. */
  times: number
  since: string
  ratings: Record<string, number>
  poster: string
  overview: string
  genres: string[]
  runtime: number
}

export type Query = {
  run: number
  type: string
  list: string
  outcome: string
  text: string
  limit: number
  offset: number
}

export type Hidden = { hidden: true; hint: string }

export type Value = string | number | boolean | string[]

export type Settings = {
  revision: string
  problem: string
  values: Record<string, Value | Hidden>
  locked: Record<string, string>
}

async function call<T>(method: string, path: string, body?: unknown) {
  let answer: Response
  try {
    answer = await fetch("/api/" + path, {
      method,
      redirect: "manual",
      body: body === undefined ? undefined : JSON.stringify(body)
    })
  } catch {
    throw new Error(t("Seekerr does not answer. Is it still running?"))
  }
  const data = await answer.json().catch(() => null)
  // Seekerr never answers these. A proxy sends them to ask for a sign-in.
  if (answer.type === "opaqueredirect" || answer.status === 401) {
    throw new Error(t("Your sign-in ended. Reload the page to sign in again."))
  }
  if (!answer.ok) {
    throw new Error(
      data?.error
        ? server(data.error)
        : t("Seekerr answered with {status}", { status: answer.status })
    )
  }
  return data as T
}

export const api = {
  status: () => call<Status>("GET", "status"),
  connections: () => call<Connection[]>("GET", "connections"),
  /** checkRules has the mistake of each rule, which is empty for the good ones. */
  checkRules: (rules: string[]) =>
    call<string[]>("POST", "rules/check", { rules }),
  /** test connects to Radarr, Sonarr or a data service with changes that are not saved. */
  test: (name: string, changes: Record<string, Value | null>) =>
    call<Connection>("POST", "connections/test", { name, changes }),
  runs: () => call<Run[]>("GET", "runs"),
  /** clear removes every import from the history. */
  clear: () => call<null>("DELETE", "runs"),
  items: (query: Query) =>
    call<{ total: number; items: Item[] }>(
      "GET",
      "items?" +
        new URLSearchParams(
          Object.entries(query).map(([key, value]) => [key, String(value)])
        )
    ),
  /** add adds a near miss to Radarr or Sonarr, and waits for the result. */
  add: (id: number) =>
    call<{ outcome: string; reason: string }>("POST", "items/add", { id }),
  start: (list: string, dryRun: boolean) =>
    call<null>("POST", "import", { list, dryRun }),
  /** schedule has the next imports of a schedule, in the time zone of the server. */
  schedule: (cron: string) =>
    call<string[]>("GET", "schedule?" + new URLSearchParams({ cron })),
  settings: () => call<Settings>("GET", "settings"),
  save: (revision: string, changes: Record<string, Value | null>) =>
    call<Settings>("PATCH", "settings", { revision, changes }),
  /** upgrade gives old settings in the file their current names. */
  upgrade: () => call<null>("POST", "settings/upgrade"),
  stop: () => call<null>("POST", "stop")
}

export const message = (error: unknown) =>
  error instanceof Error ? error.message : String(error)
