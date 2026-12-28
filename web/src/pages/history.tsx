import { Trash2 } from "@lucide/solid"
import { createDeferred, createSignal, For, Loading, Show } from "solid-js"

import { api, type Item, type Run } from "~/api"
import { Choice } from "~/components/choice"
import { Confirm } from "~/components/confirm"
import { Counts, Outcome } from "~/components/outcome"
import {
  AddButton,
  ListName,
  Poster,
  Scores,
  TitleDialog
} from "~/components/title"
import { Button } from "~/components/ui/button"
import { Input } from "~/components/ui/input"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow
} from "~/components/ui/table"
import { scores, counts, date, day, duration, genres, outcomes } from "~/format"
import { t } from "~/i18n"
import { server } from "~/server"

const pageSize = 50

export const HistoryPage = (props: {
  runs: Run[]
  lists: string[]
  /** The result is what went wrong, or empty. */
  onClear: () => Promise<string>
}) => {
  const [run, setRun] = createSignal(0)
  return (
    <Show
      when={props.runs.length}
      fallback={
        <p class="text-muted-foreground">
          {t("There are no imports yet. Start with a dry run.")}
        </p>
      }
    >
      <div class="flex flex-col gap-8">
        <Runs
          runs={props.runs}
          selected={run()}
          onSelect={setRun}
          onClear={props.onClear}
        />
        <Items
          runs={props.runs}
          lists={props.lists}
          run={run()}
          onRun={setRun}
        />
      </div>
    </Show>
  )
}

const Runs = (props: {
  runs: Run[]
  selected: number
  onSelect: (id: number) => void
  onClear: () => Promise<string>
}) => {
  const [all, setAll] = createSignal(false)
  return (
    <section class="flex flex-col gap-2">
      <div class="flex items-center justify-between gap-2">
        <h2 class="text-base font-medium">{t("Imports")}</h2>
        <Confirm
          trigger={(part) => (
            <Button {...part} variant="ghost" size="sm">
              <Trash2 />
              {t("Clear history")}
            </Button>
          )}
          title={t("Clear the history?")}
          action={t("Clear history")}
          onConfirm={props.onClear}
        >
          {t(
            "This removes all imports and their results from Seekerr. What was added stays in Radarr and Sonarr, and the next import starts a new history."
          )}
        </Confirm>
      </div>
      <Table class="stack [&_td]:px-4 [&_th]:px-4">
        <TableHeader>
          <TableRow>
            <TableHead>{t("Started")}</TableHead>
            <TableHead>{t("Took")}</TableHead>
            <TableHead>{t("Results")}</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <For each={all() ? props.runs : props.runs.slice(0, 5)}>
            {(run) => (
              <TableRow
                data-state={props.selected === run.id ? "selected" : undefined}
              >
                <TableCell>
                  <button
                    type="button"
                    class="underline-offset-4 hover:underline"
                    aria-pressed={props.selected === run.id ? "true" : "false"}
                    onClick={() =>
                      props.onSelect(props.selected === run.id ? 0 : run.id)
                    }
                  >
                    {date(run.started)}
                  </button>
                  {run.dryRun
                    ? ` (${t("dry run")})`
                    : run.single
                      ? ` (${t("one title")})`
                      : ""}
                </TableCell>
                <TableCell>{duration(run)}</TableCell>
                <TableCell class="whitespace-normal">
                  <Counts counts={counts(run)} />
                  <For each={run.problems ?? []}>
                    {(text) => <p class="text-destructive">{server(text)}</p>}
                  </For>
                </TableCell>
              </TableRow>
            )}
          </For>
        </TableBody>
      </Table>
      <Show when={props.runs.length > 5}>
        <Button
          variant="ghost"
          size="sm"
          class="self-start"
          onClick={() => setAll((shown) => !shown)}
        >
          {all()
            ? t("Show less")
            : t("Show all {count}", { count: props.runs.length })}
        </Button>
      </Show>
    </section>
  )
}

const Items = (props: {
  runs: Run[]
  lists: string[]
  run: number
  onRun: (id: number) => void
}) => {
  const [type, setType] = createSignal("")
  const [list, setList] = createSignal("")
  const [outcome, setOutcome] = createSignal("")
  const [text, setText] = createSignal("")
  const [open, setOpen] = createSignal<Item>()
  // Every other filter starts again on the first page.
  const [page, setPage] = createSignal(() => {
    void [props.run, type(), list(), outcome(), text()]
    return 0
  })
  const found = createDeferred(() => {
    void props.runs // a new import has new items
    return api.items({
      run: props.run,
      type: type(),
      list: list(),
      outcome: outcome(),
      text: text(),
      limit: pageSize,
      offset: page() * pageSize
    })
  })
  return (
    <section class="flex flex-col gap-2">
      <h2 class="text-base font-medium">{t("Movies and series")}</h2>
      <div class="flex flex-wrap gap-2">
        <Input
          type="search"
          class="w-full sm:w-56"
          placeholder={t("Title")}
          aria-label={t("Title")}
          value={text()}
          onValueChange={(value: string) => setText(value)}
        />
        <Choice
          label={t("Type")}
          every={t("Movies and series")}
          options={{ movie: t("Movies"), series: t("Series|many") }}
          value={type()}
          onChange={setType}
        />
        <Choice
          label={t("Result")}
          every={t("Every result")}
          options={outcomes}
          value={outcome()}
          onChange={setOutcome}
        />
        <Choice
          label={t("List")}
          every={t("Every list")}
          options={Object.fromEntries(props.lists.map((name) => [name, name]))}
          value={list()}
          onChange={setList}
        />
        <Show when={props.run}>
          <Button variant="outline" onClick={() => props.onRun(0)}>
            {t("Show every import")}
          </Button>
        </Show>
      </div>
      <Loading fallback={<p class="text-muted-foreground">{t("Loading…")}</p>}>
        <Table class="stack [&_td]:px-4 [&_th]:px-4">
          <TableHeader>
            <TableRow>
              <TableHead>{t("Title")}</TableHead>
              <TableHead>{t("Result")}</TableHead>
              <TableHead>{t("Reason")}</TableHead>
              <TableHead>{t("Genres")}</TableHead>
              <TableHead>{t("Ratings")}</TableHead>
              <TableHead>{t("List")}</TableHead>
              <TableHead>{t("Import")}</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <For
              each={found().items}
              fallback={
                <TableRow>
                  <TableCell colspan={7} class="text-muted-foreground">
                    {t("Nothing matches.")}
                  </TableCell>
                </TableRow>
              }
            >
              {(item) => <ItemRow item={item} onOpen={() => setOpen(item)} />}
            </For>
          </TableBody>
        </Table>
        <div class="flex items-center gap-2 text-sm text-muted-foreground">
          <Button
            variant="outline"
            size="sm"
            disabled={page() === 0}
            onClick={() => setPage((n) => n - 1)}
          >
            {t("Previous")}
          </Button>
          <Button
            variant="outline"
            size="sm"
            disabled={(page() + 1) * pageSize >= found().total}
            onClick={() => setPage((n) => n + 1)}
          >
            {t("Next")}
          </Button>
          <span>
            {t("Page {page} of {pages}, {total} in total", {
              page: page() + 1,
              pages: Math.max(1, Math.ceil(found().total / pageSize)),
              total: found().total
            })}
          </span>
        </div>
      </Loading>
      <TitleDialog item={open()} onClose={() => setOpen(undefined)} />
    </section>
  )
}

const ItemRow = (props: { item: Item; onOpen: () => void }) => (
  <TableRow>
    <TableCell class="whitespace-normal">
      <button
        type="button"
        class="group flex items-center gap-3 rounded-md text-left outline-none focus-visible:ring-2 focus-visible:ring-ring"
        aria-label={t("About {title}", { title: props.item.title })}
        onClick={() => props.onOpen()}
      >
        <Poster item={props.item} size={154} class="w-9 rounded-sm" />
        <span>
          <span class="font-medium underline-offset-4 group-hover:underline">
            {props.item.title}
          </span>
          <span class="text-muted-foreground">
            {props.item.year ? ` ${props.item.year}` : ""}
            {props.item.type === "series" ? " " + t("series") : ""}
          </span>
        </span>
      </button>
    </TableCell>
    <TableCell>
      <div class="flex flex-wrap items-center gap-2">
        <Outcome name={props.item.outcome} />
        <AddButton item={props.item} brief />
      </div>
    </TableCell>
    <TableCell class="whitespace-normal sm:min-w-44">
      {server(props.item.reason)}
    </TableCell>
    <TableCell class="min-w-32 whitespace-normal">
      {genres(props.item)}
    </TableCell>
    <TableCell class="min-w-52 whitespace-normal max-sm:basis-full">
      {scores(props.item).length > 0 && <Scores item={props.item} brief />}
    </TableCell>
    <TableCell>
      <ListName name={props.item.list} />
    </TableCell>
    <TableCell class="whitespace-normal sm:min-w-40">
      {date(props.item.started)}
      <Show when={props.item.times > 1}>
        <span
          class="block text-xs text-muted-foreground"
          title={t("Since {date}", { date: date(props.item.since) })}
        >
          {t("{count} times since {date}", {
            count: props.item.times,
            date: day(props.item.since)
          })}
        </span>
      </Show>
    </TableCell>
  </TableRow>
)
