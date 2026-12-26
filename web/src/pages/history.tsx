import { createDeferred, createSignal, For, Loading, Show } from "solid-js"

import { api, type Item, type Run } from "~/api"
import { Counts, Outcome } from "~/components/outcome"
import { Button } from "~/components/ui/button"
import { Input } from "~/components/ui/input"
import {
  NativeSelect,
  NativeSelectOption
} from "~/components/ui/native-select"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow
} from "~/components/ui/table"
import { counts, date, duration, link, outcomes } from "~/format"

const pageSize = 50

export const HistoryPage = (props: { runs: Run[]; lists: string[] }) => {
  const [run, setRun] = createSignal(0)
  return (
    <Show
      when={props.runs.length}
      fallback={
        <p class="text-muted-foreground">
          There are no imports yet. Start with a dry run.
        </p>
      }
    >
      <div class="flex flex-col gap-8">
        <Runs runs={props.runs} selected={run()} onSelect={setRun} />
        <Items runs={props.runs} lists={props.lists} run={run()} onRun={setRun} />
      </div>
    </Show>
  )
}

const Runs = (props: {
  runs: Run[]
  selected: number
  onSelect: (id: number) => void
}) => {
  const [all, setAll] = createSignal(false)
  return (
    <section class="flex flex-col gap-2">
      <h2 class="text-base font-medium">Imports</h2>
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>Started</TableHead>
            <TableHead>Took</TableHead>
            <TableHead>Results</TableHead>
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
                  {run.dryRun ? " (dry run)" : ""}
                </TableCell>
                <TableCell>{duration(run)}</TableCell>
                <TableCell class="whitespace-normal">
                  <Counts counts={counts(run)} />
                  <For each={run.problems ?? []}>
                    {(text) => <p class="text-destructive">{text}</p>}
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
          {all() ? "Show less" : `Show all ${props.runs.length}`}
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
  const [list, setList] = createSignal("")
  const [outcome, setOutcome] = createSignal("")
  const [text, setText] = createSignal("")
  // Every other filter starts again on the first page.
  const [page, setPage] = createSignal(() => {
    void [props.run, list(), outcome(), text()]
    return 0
  })
  const found = createDeferred(() => {
    void props.runs // a new import has new items
    return api.items({
      run: props.run,
      list: list(),
      outcome: outcome(),
      text: text(),
      limit: pageSize,
      offset: page() * pageSize
    })
  })
  return (
    <section class="flex flex-col gap-2">
      <h2 class="text-base font-medium">Movies and series</h2>
      <div class="flex flex-wrap gap-2">
        <Input
          type="search"
          class="w-56"
          placeholder="Title"
          aria-label="Title"
          value={text()}
          onValueChange={(value: string) => setText(value)}
        />
        <Choice
          label="Result"
          every="Every result"
          options={outcomes}
          value={outcome()}
          onChange={setOutcome}
        />
        <Choice
          label="List"
          every="Every list"
          options={Object.fromEntries(props.lists.map((name) => [name, name]))}
          value={list()}
          onChange={setList}
        />
        <Show when={props.run}>
          <Button variant="outline" onClick={() => props.onRun(0)}>
            Show every import
          </Button>
        </Show>
      </div>
      <Loading fallback={<p class="text-muted-foreground">Loading…</p>}>
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Title</TableHead>
              <TableHead>Result</TableHead>
              <TableHead>Reason</TableHead>
              <TableHead>List</TableHead>
              <TableHead>Import</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <For
              each={found().items}
              fallback={
                <TableRow>
                  <TableCell colspan={5} class="text-muted-foreground">
                    Nothing matches.
                  </TableCell>
                </TableRow>
              }
            >
              {(item) => <ItemRow item={item} />}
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
            Previous
          </Button>
          <Button
            variant="outline"
            size="sm"
            disabled={(page() + 1) * pageSize >= found().total}
            onClick={() => setPage((n) => n + 1)}
          >
            Next
          </Button>
          <span>
            Page {page() + 1} of{" "}
            {Math.max(1, Math.ceil(found().total / pageSize))},{" "}
            {found().total} in total
          </span>
        </div>
      </Loading>
    </section>
  )
}

const ItemRow = (props: { item: Item }) => (
  <TableRow>
    <TableCell class="whitespace-normal">
      <Show when={link(props.item)} fallback={props.item.title}>
        {(url) => (
          <a
            href={url()}
            target="_blank"
            rel="noreferrer"
            class="underline-offset-4 hover:underline"
          >
            {props.item.title}
          </a>
        )}
      </Show>
      <span class="text-muted-foreground">
        {props.item.year ? ` ${props.item.year}` : ""}
        {props.item.type === "series" ? " series" : ""}
      </span>
    </TableCell>
    <TableCell>
      <Outcome name={props.item.outcome} />
    </TableCell>
    <TableCell class="whitespace-normal">{props.item.reason}</TableCell>
    <TableCell>{props.item.list}</TableCell>
    <TableCell>{date(props.item.started)}</TableCell>
  </TableRow>
)

const Choice = (props: {
  label: string
  every: string
  options: Record<string, string>
  value: string
  onChange: (value: string) => void
}) => (
  <NativeSelect
    aria-label={props.label}
    onChange={(e: Event & { currentTarget: HTMLSelectElement }) =>
      props.onChange(e.currentTarget.value)
    }
  >
    <NativeSelectOption value="" selected={props.value === ""}>
      {props.every}
    </NativeSelectOption>
    <For each={Object.entries(props.options)}>
      {([value, name]) => (
        <NativeSelectOption value={value} selected={props.value === value}>
          {name}
        </NativeSelectOption>
      )}
    </For>
  </NativeSelect>
)
