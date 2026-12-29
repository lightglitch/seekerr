import { createSignal, For, Show } from "solid-js"

import { api, type List, type Run } from "~/api"
import { Alert, AlertDescription, AlertTitle } from "~/components/ui/alert"
import { Button } from "~/components/ui/button"
import { ago, date, lastOf } from "~/format"
import { t } from "~/i18n"
import { server } from "~/server"

/** dismissed is the start of the newest import that the user does not want to hear about. */
const [dismissed, setDismissed] = createSignal(
  (() => {
    try {
      return Number(localStorage.getItem("dismissed")) || 0
    } catch {
      return 0
    }
  })()
)

const dismiss = (time: number) => {
  setDismissed(time)
  try {
    localStorage.setItem("dismissed", String(time))
  } catch {
    // Only this visit remembers it.
  }
}

const time = (run: Run) => new Date(run.started).getTime()

/**
 * current has the problems that are still there, by import. Each list has the ones of its own last
 * import, so an import of another list does not hide them.
 */
function current(runs: Run[], lists: List[]) {
  const found = new Map<Run, string[]>()
  const add = (run: Run, text: string) =>
    found.set(run, [...(found.get(run) ?? []), text])
  const about = (name: string, error: string) => `list ${name}: ${error}`

  // Such as Radarr, which belongs to no list.
  const newest = runs[0]
  const ofLists = newest?.lists?.map((list) => about(list.name, list.error))
  for (const text of newest?.problems ?? []) {
    if (!ofLists?.includes(text)) add(newest!, text)
  }
  for (const { name, enabled } of lists) {
    if (!enabled) continue // it has no next import that could solve them
    const last = lastOf(runs, name)
    const text = last && about(name, last.list.error)
    if (text && last.run.problems?.includes(text)) add(last.run, text)
  }
  return [...found]
    .map(([run, texts]) => ({ run, texts }))
    .sort((a, b) => time(b.run) - time(a.run))
}

const title = (run: Run) => {
  const lists = run.lists ?? []
  if (lists.length === 1) {
    const list = lists[0]!.name
    return run.dryRun
      ? t("Dry run of the list {list}", { list })
      : t("Import of the list {list}", { list })
  }
  const count = lists.length
  return run.dryRun
    ? t("Dry run of {count} lists", { count })
    : t("Import of {count} lists", { count })
}

/** Problems of the last imports. The runs are without the ones of a single title. */
export const Problems = (props: { runs: Run[]; lists: List[] }) => {
  const groups = () =>
    current(props.runs, props.lists).filter(
      ({ run }) => time(run) > dismissed()
    )
  return (
    <Show when={groups().length}>
      <Alert variant="destructive">
        <div class="flex items-start justify-between gap-3">
          <AlertTitle class="py-1">
            {t("Problems of the last imports")}
          </AlertTitle>
          <Button
            variant="outline"
            size="sm"
            class="text-foreground"
            onClick={() => dismiss(time(groups()[0]!.run))}
          >
            {t("Dismiss")}
          </Button>
        </div>
        <AlertDescription class="flex flex-col gap-3">
          <For each={groups()} keyed={(group) => group.run.id}>
            {(group) => (
              <div>
                <p class="mb-1! text-muted-foreground">
                  {title(group().run)},{" "}
                  <span title={ago(group().run.started)}>
                    {date(group().run.started)}
                  </span>
                </p>
                <ul class="list-disc pl-4">
                  <For each={group().texts}>
                    {(text) => <li class="break-words">{server(text)}</li>}
                  </For>
                </ul>
              </div>
            )}
          </For>
        </AlertDescription>
      </Alert>
    </Show>
  )
}

/** Warnings about the configuration file. Seekerr can solve some of them. */
export const Warnings = (props: {
  warnings: string[]
  upgradable: boolean
  onUpgrade: () => Promise<void>
}) => {
  const [busy, setBusy] = createSignal(false)
  const upgrade = async () => {
    setBusy(true)
    await props.onUpgrade()
    setBusy(false)
  }
  return (
    <Show when={props.warnings.length}>
      <Alert>
        <AlertTitle>{t("Check the configuration")}</AlertTitle>
        <AlertDescription>
          <ul class="list-disc pl-4">
            <For each={props.warnings}>{(text) => <li>{server(text)}</li>}</For>
          </ul>
          <Show when={props.upgradable}>
            <div class="mt-3 flex flex-wrap items-center gap-3">
              <Button
                variant="outline"
                size="sm"
                class="text-foreground"
                disabled={busy()}
                onClick={() => void upgrade()}
              >
                {t("Update the file")}
              </Button>
              <span class="min-w-48 flex-1">
                {t(
                  "Corrects the old settings and keeps your values. The file from before is saved next to it, with the ending .bak."
                )}
              </span>
            </div>
          </Show>
        </AlertDescription>
      </Alert>
    </Show>
  )
}
