import {
  createDeferred,
  createMemo,
  createSignal,
  Errored,
  Loading,
  onSettled,
  Show
} from "solid-js"

import { api, message, type Import, type Status } from "~/api"
import { ImportButtons } from "~/components/import-button"
import { Alert, AlertDescription } from "~/components/ui/alert"
import { Button } from "~/components/ui/button"
import { Progress } from "~/components/ui/progress"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "~/components/ui/tabs"
import { createDraft } from "~/draft"
import { ago, date } from "~/format"
import { HistoryPage } from "~/pages/history"
import { SettingsPage } from "~/pages/settings"
import { StatusPage } from "~/pages/status"

const tabs = ["status", "history", "settings"]
const tabOfAddress = () => {
  const tab = location.hash.slice(1)
  return tabs.includes(tab) ? tab : tabs[0]!
}

export const App = () => {
  const [status, setStatus] = createSignal<Status>()
  const [offline, setOffline] = createSignal("")
  const [problem, setProblem] = createSignal("")
  const [tab, setTab] = createSignal(tabOfAddress())

  const draft = createDraft(() => void poll())

  let timer: ReturnType<typeof setTimeout> | undefined
  const poll = async () => {
    clearTimeout(timer)
    let wait = 10_000
    try {
      const now = await api.status()
      if (now.import.running) wait = 1500
      setStatus(now)
      setOffline("")
    } catch (error) {
      setOffline(message(error))
    }
    clearTimeout(timer)
    timer = setTimeout(poll, wait)
  }
  onSettled(() => {
    void poll()
    const follow = () => setTab(tabOfAddress())
    addEventListener("hashchange", follow)
    return () => {
      clearTimeout(timer)
      removeEventListener("hashchange", follow)
    }
  })

  const lastRun = createMemo(() => status()?.lastRun)
  const runs = createDeferred(() => (lastRun() ? api.runs() : []))

  const act = async (action: Promise<unknown>) => {
    setProblem("")
    try {
      await action
    } catch (error) {
      setProblem(message(error))
    }
    void poll()
  }
  const start = (list: string, dryRun: boolean) =>
    void act(api.start(list, dryRun))

  return (
    <div class="mx-auto flex max-w-6xl flex-col gap-6 p-4 sm:p-6">
      <Show when={offline() || problem()}>
        <Alert variant="destructive">
          <AlertDescription>{offline() || problem()}</AlertDescription>
        </Alert>
      </Show>
      <Show
        when={status()}
        fallback={<h1 class="text-xl font-semibold">Seekerr</h1>}
      >
        {(now) => (
          <>
            <header class="flex flex-wrap items-center justify-between gap-4">
              <div class="min-w-0 flex-1">
                <h1 class="text-xl font-semibold">Seekerr</h1>
                <Activity import={now().import} />
              </div>
              <Show
                when={now().import.running}
                fallback={<ImportButtons disabled={false} onStart={start} />}
              >
                <Button variant="outline" onClick={() => void act(api.stop())}>
                  Stop
                </Button>
              </Show>
            </header>
            <Show when={!now().history}>
              <Alert>
                <AlertDescription>
                  The history cannot be saved. The log of Seekerr says why.
                </AlertDescription>
              </Alert>
            </Show>
            <Tabs
              value={tab()}
              onValueChange={(value: unknown) => {
                location.hash = String(value)
              }}
            >
              <TabsList variant="line">
                <TabsTrigger value="status">Status</TabsTrigger>
                <TabsTrigger value="history">History</TabsTrigger>
                <TabsTrigger value="settings">Settings</TabsTrigger>
              </TabsList>
              <Errored
                fallback={(error, reset) => (
                  <Alert variant="destructive">
                    <AlertDescription>
                      {message(error())}
                      <Button variant="outline" size="sm" onClick={reset}>
                        Try again
                      </Button>
                    </AlertDescription>
                  </Alert>
                )}
              >
                <Loading fallback={<p>Loading…</p>}>
                  <TabsContent value="status" class="pt-4">
                    <StatusPage status={now()} runs={runs()} onStart={start} />
                  </TabsContent>
                  <TabsContent value="history" class="pt-4">
                    <HistoryPage
                      runs={runs()}
                      lists={now().lists.map((list) => list.name)}
                    />
                  </TabsContent>
                  <TabsContent value="settings" class="pt-4">
                    <SettingsPage draft={draft} />
                  </TabsContent>
                </Loading>
              </Errored>
            </Tabs>
            <footer class="text-xs text-muted-foreground">
              Version {now().version}
            </footer>
          </>
        )}
      </Show>
    </div>
  )
}

const Activity = (props: { import: Import }) => (
  <Show
    when={props.import.running}
    fallback={
      <p class="text-sm text-muted-foreground" title={date(props.import.next)}>
        Next import {ago(props.import.next)}
      </p>
    }
  >
    <p class="text-sm text-muted-foreground" aria-live="polite">
      {props.import.dryRun ? "Dry run" : "Importing"}
      {props.import.list ? `: ${props.import.list}` : ": connecting"}
      {props.import.total
        ? `, ${props.import.done} of ${props.import.total}`
        : ""}
    </p>
    <Progress
      class="mt-2 max-w-md"
      aria-label="Progress of the list"
      value={
        props.import.total
          ? (100 * props.import.done) / props.import.total
          : null
      }
    />
  </Show>
)
