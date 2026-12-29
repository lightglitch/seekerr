import { createSignal, flush } from "solid-js"

import { api, message, type Hidden, type Settings, type Value } from "~/api"
import { t } from "~/i18n"

type Changes = Record<string, Value | null>

const numeric = /(^|\.)(min[A-Z]\w*|limit|retry)$/

/** prepare turns what the user typed into the value of a setting. Null removes it. */
export function prepare(path: string, value: Value | null): Value | null {
  if (Array.isArray(value)) {
    const lines = value.map((line) => line.trim()).filter(Boolean)
    // A list without rules is different from one that uses the global rules.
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

/** pageOf finds the page with a setting. */
const pageOf = (path: string) => {
  const [first, second] = path.split(".")
  if (first === "notifications" || second === "nearMisses")
    return "notifications"
  if (first === "importer") return second === "lists" ? "lists" : "filters"
  if (first !== "services" || second === "http") return "general"
  return second === "radarr" || second === "sonarr" ? "libraries" : "services"
}

/** createDraft has the settings of the file and the changes that are not saved yet. */
export function createDraft(onSaved: () => void) {
  const [settings, setSettings] = createSignal<Settings>()
  const [changes, setChanges] = createSignal<Changes>({})
  const [problem, setProblem] = createSignal("")
  const [busy, setBusy] = createSignal(false)
  const [notice, setNotice] = createSignal("")

  let timer: ReturnType<typeof setTimeout> | undefined
  /** tell shows for a moment what was done. */
  const tell = (text: string) => {
    clearTimeout(timer)
    setNotice(text)
    timer = setTimeout(() => setNotice(""), 6000)
  }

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

  let last: Promise<unknown> = Promise.resolve()
  /** inTurn waits for the save before, because each one needs the revision of the file after it. */
  const inTurn = <T>(work: () => Promise<T>): Promise<T> => {
    const mine = last.then(() => {
      flush()
      return work()
    })
    last = mine.catch(() => undefined)
    return mine
  }

  /** saved is the value in the file. */
  const saved = (path: string): Value | Hidden | undefined =>
    settings()?.values[path]

  return {
    settings,
    problem,
    notice,
    busy,
    saved,
    load: () => run(api.settings),
    save: () =>
      inTurn(() => {
        const sent = changes()
        return run(
          async () => api.save(settings()!.revision, ready(sent)),
          sent,
          () => {
            tell(t("Saved. The next import uses it."))
            onSaved()
          }
        )
      }),
    /**
     * apply saves one setting right away. The other changes stay as they are. The result is what
     * went wrong, or empty.
     */
    apply: (path: string, value: Value | null) =>
      inTurn(async () => {
        setBusy(true)
        try {
          setSettings(await api.save(settings()!.revision, { [path]: value }))
          setChanges((now) =>
            Object.fromEntries(
              Object.entries(now).filter(([changed]) => changed !== path)
            )
          )
          tell(t("Saved. The next import uses it."))
          onSaved()
          return ""
        } catch (error) {
          return message(error)
        } finally {
          setBusy(false)
        }
      }),
    /**
     * remove deletes settings or a whole list from the file right away. The other changes stay as
     * they are. The result is what went wrong, or empty.
     */
    remove: async (paths: string[], name: string) => {
      const inside = (path: string) =>
        paths.some((gone) => path === gone || path.startsWith(gone + "."))
      setBusy(true)
      try {
        if (Object.keys(settings()!.values).some(inside)) {
          const gone = Object.fromEntries(paths.map((path) => [path, null]))
          setSettings(await api.save(settings()!.revision, gone))
          onSaved()
        }
        setChanges((now) =>
          Object.fromEntries(
            Object.entries(now).filter(([path]) => !inside(path))
          )
        )
        setProblem("")
        tell(t("Removed: {name}", { name }))
        return ""
      } catch (error) {
        return message(error)
      } finally {
        setBusy(false)
      }
    },
    discard: () => {
      setProblem("")
      setChanges({})
    },
    count: () => Object.keys(changes()).length,
    /** pages has the ones with changes. */
    pages: () => [...new Set(Object.keys(changes()).map(pageOf))],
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
      return [...names].sort((a, b) => a.localeCompare(b))
    }
  }
}

export type Draft = ReturnType<typeof createDraft>
