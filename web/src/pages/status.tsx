import { Film, Plug, Plus, RefreshCw, Star, Tv } from "@lucide/solid"
import type { JSX } from "@solidjs/web"
import { createMemo, createSignal, For, Loading, Show } from "solid-js"

import { api, type List, type Run, type Status } from "~/api"
import { ImportButtons } from "~/components/import-button"
import { Latest } from "~/components/latest"
import { ListName } from "~/components/title"
import { Counts } from "~/components/outcome"
import { Alert, AlertDescription, AlertTitle } from "~/components/ui/alert"
import { Badge } from "~/components/ui/badge"
import { Button } from "~/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "~/components/ui/card"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow
} from "~/components/ui/table"
import { ago, counts, date } from "~/format"

const steps: [address: string, name: string, about: string][] = [
  [
    "libraries",
    "Radarr and Sonarr",
    "Enter the address and API key of one or both. Test the connection, then choose the quality profile."
  ],
  [
    "services",
    "Data services",
    "Enter your MDBList key, which is free. The other keys are optional."
  ],
  ["lists", "Lists", "There is one list of movies to start with."],
  ["filters", "Filters", "Choose how good a title must be."]
]

/** Setup is for the first start, or when the configuration file has mistakes. */
const Setup = (props: { problem: string }) => (
  <section
    class="flex flex-col gap-4 rounded-xl border bg-card p-4 text-sm sm:p-6"
    aria-label="Finish the setup"
  >
    <div>
      <h2 class="text-lg font-semibold">Finish the setup</h2>
      <p class="text-muted-foreground">
        Nothing is imported until then. Your changes stay while you go from page
        to page, so save them at the end.
      </p>
    </div>
    <ol class="grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
      <For each={steps}>
        {([address, name, about], i) => (
          <li>
            <a
              href={"#" + address}
              class="flex h-full flex-col gap-1 rounded-lg border p-4 outline-none hover:border-primary focus-visible:ring-2 focus-visible:ring-ring"
            >
              <span class="font-medium">
                {i() + 1}. {name}
              </span>
              <span class="text-muted-foreground">{about}</span>
            </a>
          </li>
        )}
      </For>
    </ol>
    <details>
      <summary class="cursor-pointer text-muted-foreground">
        What is missing
      </summary>
      <p class="mt-2 whitespace-pre-wrap">{props.problem}</p>
    </details>
  </section>
)

export const StatusPage = (props: {
  status: Status
  runs: Run[]
  onStart: (list: string, dryRun: boolean) => void
}) => (
  <div class="flex flex-col gap-6">
    <Show when={props.status.setup}>
      <Setup problem={props.status.setup} />
    </Show>
    <Problems
      warnings={props.status.warnings}
      last={props.runs.find((run) => !run.single)}
    />
    <Tiles ratings={props.status.ratings} runs={props.runs} />
    <Show when={props.runs.length}>
      <Loading>
        <Latest runs={props.runs} />
      </Loading>
    </Show>
    <section class="flex flex-col gap-2">
      <h2 class="text-base font-medium">Lists</h2>
      <Table class="stack [&_td]:px-4 [&_th]:px-4">
        <TableHeader>
          <TableRow>
            <TableHead>Name</TableHead>
            <TableHead>Last import</TableHead>
            <TableHead>Results</TableHead>
            <TableHead>
              <span class="sr-only">Actions</span>
            </TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <For each={props.status.lists} keyed={(list) => list.name}>
            {(list) => (
              <ListRow
                list={list()}
                runs={props.runs.filter((run) => !run.single)}
                busy={props.status.import.running || props.status.setup !== ""}
                onStart={props.onStart}
              />
            )}
          </For>
        </TableBody>
      </Table>
    </section>
  </div>
)

const Problems = (props: { warnings: string[]; last?: Run }) => (
  <>
    <Show when={props.last?.problems?.length}>
      <Alert variant="destructive">
        <AlertTitle>The last import had problems</AlertTitle>
        <AlertDescription>
          <ul class="list-disc pl-4">
            <For each={props.last?.problems}>{(text) => <li>{text}</li>}</For>
          </ul>
        </AlertDescription>
      </Alert>
    </Show>
    <Show when={props.warnings.length}>
      <Alert>
        <AlertTitle>Check the configuration</AlertTitle>
        <AlertDescription>
          <ul class="list-disc pl-4">
            <For each={props.warnings}>{(text) => <li>{text}</li>}</For>
          </ul>
        </AlertDescription>
      </Alert>
    </Show>
  </>
)

const week = 7 * 24 * 60 * 60 * 1000

const Tile = (props: {
  title: string
  icon: JSX.Element
  children: JSX.Element
}) => (
  <Card size="sm">
    <CardHeader>
      <CardTitle class="flex items-center gap-2 text-muted-foreground [&_svg]:size-4 [&_svg]:text-primary">
        {props.icon}
        {props.title}
      </CardTitle>
    </CardHeader>
    <CardContent>{props.children}</CardContent>
  </Card>
)

const Tiles = (props: { ratings: string[]; runs: Run[] }) => {
  const [asked, ask] = createSignal(0)
  const connections = createMemo(() => {
    asked()
    return api.connections()
  })
  const added = () => {
    let count = 0
    for (const run of props.runs) {
      if (Date.now() - new Date(run.started).getTime() < week) {
        count += counts(run).added ?? 0
      }
    }
    return count
  }
  // Seekerr keeps a limited number of imports, which can be less than a week.
  const period = () => {
    const oldest = props.runs.at(-1)
    return oldest && Date.now() - new Date(oldest.started).getTime() < week
      ? `Since ${date(oldest.started)}`
      : "In the last 7 days"
  }
  return (
    <section
      aria-label="Services"
      class="grid grid-cols-2 gap-3 sm:gap-4 xl:grid-cols-4"
    >
      <Tile title="Added" icon={<Plus />}>
        <p class="text-3xl font-semibold tabular-nums">{added()}</p>
        <p class="mt-1 text-muted-foreground">{period()}</p>
      </Tile>
      <Loading
        on={asked()}
        fallback={
          <Tile title="Services" icon={<Plug />}>
            Connecting…
          </Tile>
        }
      >
        <For each={connections()}>
          {(service) => (
            <Tile
              title={service.name}
              icon={service.name === "Radarr" ? <Film /> : <Tv />}
            >
              <div class="flex items-center justify-between gap-2">
                <Badge variant={service.error ? "destructive" : "success"}>
                  {service.error ? "Not working" : "Connected"}
                </Badge>
                <Button
                  variant="ghost"
                  size="icon-sm"
                  aria-label={`Check ${service.name} again`}
                  onClick={() => ask((n) => n + 1)}
                >
                  <RefreshCw />
                </Button>
              </div>
              <p class="mt-2 text-muted-foreground">
                {service.error || `Version ${service.version}`}
              </p>
            </Tile>
          )}
        </For>
      </Loading>
      <Tile title="Ratings" icon={<Star />}>
        {props.ratings.join(", ")}
      </Tile>
    </section>
  )
}

const ListRow = (props: {
  list: List
  runs: Run[]
  busy: boolean
  onStart: (list: string, dryRun: boolean) => void
}) => {
  const last = createMemo(() => {
    for (const run of props.runs) {
      const list = run.lists?.find((l) => l.name === props.list.name)
      if (list) return { run, list }
    }
  })
  const error = () => props.list.error || last()?.list.error
  return (
    <TableRow>
      <TableCell>
        <div class="font-medium">
          <ListName name={props.list.name} />
        </div>
        <div class="text-xs text-muted-foreground">
          {props.list.type},{" "}
          {props.list.media === "both" ? "movies and series" : props.list.media}
        </div>
      </TableCell>
      <TableCell>
        <Show
          when={last()}
          fallback={<span class="text-muted-foreground">Never</span>}
        >
          {(found) => (
            <span title={date(found().run.started)}>
              {ago(found().run.started)}
              {found().run.dryRun ? " (dry run)" : ""}
            </span>
          )}
        </Show>
      </TableCell>
      <TableCell class="whitespace-normal">
        <Counts counts={last()?.list.counts ?? {}} />
        <Show when={error()}>
          <p class="text-destructive">{error()}</p>
        </Show>
      </TableCell>
      <TableCell>
        <div class="flex md:justify-end">
          <ImportButtons
            list={props.list.name}
            disabled={props.busy || props.list.error !== ""}
            onStart={props.onStart}
          />
        </div>
      </TableCell>
    </TableRow>
  )
}
