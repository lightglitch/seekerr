import { createSignal } from "solid-js"

import { api, message, type Hidden, type Settings, type Value } from "~/api"
import { t } from "~/i18n"

type Changes = Record<string, Value | null>

const numeric = /(^|\.)(min[A-Z]\w*|limit|retry)$/

/** prepare turns what the user typed into the value of a setting. Null removes it. */
export function prepare(path: string, value: Value | null): Value | null {
  if (Array.isArray(value)) {
    const lines = value.map((line) => line.trim()).filter(Boolean)
    // A list without rules is different from one that uses the general rules.
    const keep = path.startsWith("importer.lists.") && path.endsWith(".exclude")
    return lines.length || keep ? lines : null
  }
  if (typeof value !== "string") return value
  const text = value.trim()
  if (text === "") return null
  if (/enres$/.test(path)) {
    return text
      .split(",")
      .map((genre) => genre.trim())
      .filter(Boolean)
  }
  if (!numeric.test(path)) return text
  const number = Number(text.replace(",", "."))
  if (Number.isNaN(number)) {
    throw new Error(
      t('{path} must be a number, but is "{text}"', { path, text })
    )
  }
  return number
}

/** ready prepares changes for the API. */
export const ready = (changes: Changes): Changes =>
  Object.fromEntries(
    Object.entries(changes).map(([path, value]) => [path, prepare(path, value)])
  )

/** createDraft has the settings of the file and the changes that are not saved yet. */
export function createDraft(onSaved: () => void) {
  const [settings, setSettings] = createSignal<Settings>()
  const [changes, setChanges] = createSignal<Changes>({})
  const [problem, setProblem] = createSignal("")
  const [busy, setBusy] = createSignal(false)

  /** run gets new settings. What the user typed in the meantime stays. */
  const run = async (
    action: () => Promise<Settings>,
    sent: Changes = {},
    done?: () => void
  ) => {
    setBusy(true)
    setProblem("")
    try {
      setSettings(await action())
      setChanges((now) =>
        Object.fromEntries(
          Object.entries(now).filter(
            ([path, value]) => !(path in sent && sent[path] === value)
          )
        )
      )
      done?.()
    } catch (error) {
      setProblem(message(error))
    }
    setBusy(false)
  }

  /** saved is the value in the file. */
  const saved = (path: string): Value | Hidden | undefined =>
    settings()?.values[path]

  return {
    settings,
    problem,
    busy,
    saved,
    load: () => run(api.settings),
    save: () => {
      const sent = changes()
      return run(
        async () => api.save(settings()!.revision, ready(sent)),
        sent,
        onSaved
      )
    },
    discard: () => {
      setProblem("")
      setChanges({})
    },
    count: () => Object.keys(changes()).length,
    /** changesOf has the changes of a part, such as "services.radarr". */
    changesOf: (part: string): Changes =>
      Object.fromEntries(
        Object.entries(changes()).filter(([path]) =>
          path.startsWith(part + ".")
        )
      ),
    /** hasAny tells if any setting of a part is set. */
    hasAny: (part: string) =>
      Object.keys({ ...settings()?.values, ...changes() }).some(
        (path) =>
          path.startsWith(part + ".") &&
          (path in changes() ? changes()[path] : saved(path)) != null &&
          changes()[path] !== ""
      ),
    /** get is the value to show: undefined when it is not set, or was removed. */
    get: (path: string) =>
      path in changes() ? (changes()[path] ?? undefined) : saved(path),
    set: (path: string, value: Value | null) =>
      setChanges((now) => {
        const next = { ...now }
        const before = saved(path)
        if (
          JSON.stringify(value) === JSON.stringify(before ?? null) ||
          (value === "" && before === undefined) ||
          (typeof before === "number" && value === String(before)) ||
          (Array.isArray(before) && value === before.join(", "))
        ) {
          delete next[path]
        } else {
          next[path] = value
        }
        return next
      }),
    /** lists has the names of the lists, with new ones and without removed ones. */
    lists: () => {
      const names = new Set<string>()
      for (const path of [
        ...Object.keys(settings()?.values ?? {}),
        ...Object.keys(changes())
      ]) {
        const [importer, lists, name, setting] = path.split(".")
        if (importer === "importer" && lists === "lists" && name && setting) {
          names.add(name)
        }
      }
      for (const name of names) {
        if (changes()[`importer.lists.${name}`] === null) names.delete(name)
      }
      return [...names].sort((a, b) => a.localeCompare(b))
    },
    /** removeList forgets the changes of a list, and removes it when it is in the file. */
    removeList: (name: string) =>
      setChanges((now) => {
        const list = `importer.lists.${name}`
        const next = Object.fromEntries(
          Object.entries(now).filter(([path]) => !path.startsWith(list + "."))
        )
        if (saved(list + ".type") !== undefined) next[list] = null
        return next
      })
  }
}

export type Draft = ReturnType<typeof createDraft>
