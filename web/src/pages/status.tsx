import { createMemo, createSignal, For, Loading, Show } from "solid-js"

import { api, type List, type Run, type Status } from "~/api"
import { ImportButtons } from "~/components/import-button"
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
import { ago, date } from "~/format"

export const StatusPage = (props: {
  status: Status
  runs: Run[]
  onStart: (list: string, dryRun: boolean) => void
}) => (
  <div class="flex flex-col gap-6">
    <Problems warnings={props.status.warnings} last={props.runs[0]} />
    <Services ratings={props.status.ratings} />
    <section class="flex flex-col gap-2">
      <h2 class="text-base font-medium">Lists</h2>
      <Table>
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
                runs={props.runs}
                busy={props.status.import.running}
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

const Services = (props: { ratings: string[] }) => {
  const [asked, ask] = createSignal(0)
  const connections = createMemo(() => {
    asked()
    return api.connections()
  })
  return (
    <section class="flex flex-col gap-2">
      <div class="flex items-center justify-between">
        <h2 class="text-base font-medium">Services</h2>
        <Button variant="ghost" size="sm" onClick={() => ask((n) => n + 1)}>
          Check again
        </Button>
      </div>
      <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
        <Loading
          on={asked()}
          fallback={<p class="text-sm text-muted-foreground">Connecting…</p>}
        >
          <For each={connections()}>
            {(service) => (
              <Card size="sm">
                <CardHeader>
                  <CardTitle class="flex items-center gap-2">
                    {service.name}
                    <Badge variant={service.error ? "destructive" : "outline"}>
                      {service.error ? "Not working" : "Connected"}
                    </Badge>
                  </CardTitle>
                </CardHeader>
                <CardContent class="text-muted-foreground">
                  {service.error || `Version ${service.version}`}
                </CardContent>
              </Card>
            )}
          </For>
        </Loading>
        <Card size="sm">
          <CardHeader>
            <CardTitle>Ratings</CardTitle>
          </CardHeader>
          <CardContent class="text-muted-foreground">
            {props.ratings.join(", ")}
          </CardContent>
        </Card>
      </div>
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
        <div class="font-medium">{props.list.name}</div>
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
        <div class="flex justify-end">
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
