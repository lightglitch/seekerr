import {
  createDeferred,
  createMemo,
  createSignal,
  Errored,
  lazy,
  Loading,
  Match,
  onSettled,
  Show,
  Switch
} from "solid-js"

import { api, message, type Import, type Status } from "~/api"
import { ImportButtons } from "~/components/import-button"
import { Navigation, readAddress, titleOf } from "~/components/navigation"
import { SaveBar } from "~/components/save-bar"
import { Lists, Refresh } from "~/components/title"
import { Alert, AlertDescription } from "~/components/ui/alert"
import { Button } from "~/components/ui/button"
import { Progress } from "~/components/ui/progress"
import {
  SidebarInset,
  SidebarProvider,
  SidebarTrigger
} from "~/components/ui/sidebar"
import { createDraft } from "~/draft"
import { ago, date } from "~/format"
import { HistoryPage } from "~/pages/history"
import { sections, SettingsPage } from "~/pages/settings"
import { StatusPage } from "~/pages/status"
import { t } from "~/i18n"

/** reloadOnce loads the page again, unless it did that a moment ago. */
const reloadOnce = () => {
  try {
    const last = Number(sessionStorage.getItem("reloaded"))
    if (Date.now() - last < 60_000) return
    sessionStorage.setItem("reloaded", String(Date.now()))
  } catch {
    return // without a note it could reload forever
  }
  location.reload() // the browser asks first when there are changes that are not saved
}

const DocsPage = lazy(async () => {
  try {
    return await import("~/pages/docs")
  } catch {
    // The files have other names after an update of Seekerr, and this page still has the old ones.
    reloadOnce()
    throw new Error(
      t(
        "The documentation did not load. Seekerr was updated, or is not running."
      )
    )
  }
})

export const App = () => {
  const [status, setStatus] = createSignal<Status>()
  const [offline, setOffline] = createSignal("")
  const [problem, setProblem] = createSignal("")
  const [address, setAddress] = createSignal(readAddress())
  const page = () => address().page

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
    const follow = () => {
      setAddress(readAddress())
      scrollTo(0, 0) // the documentation then goes to its heading
    }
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

  const section = () => sections.find((name) => name === page())

  return (
    <Show
      when={status()}
      fallback={
        <p class="p-6 text-muted-foreground">{offline() || t("Loading…")}</p>
      }
    >
      {(now) => (
        <Lists value={() => now().lists}>
          <Refresh value={() => void poll()}>
            <SidebarProvider>
              <Navigation page={page()} status={now()} />
              <SidebarInset class="min-w-0">
                <header class="sticky top-0 z-10 flex items-center gap-x-3 border-b bg-card px-4 py-3 sm:px-6">
                  <SidebarTrigger class="-ml-2" />
                  <div class="min-w-0 flex-1">
                    <h1 class="text-lg leading-tight font-semibold">
                      {titleOf(page())}
                    </h1>
                    <Show
                      when={!now().setup}
                      fallback={
                        <p class="text-xs text-muted-foreground sm:text-sm">
                          {t("Not set up yet")}
                        </p>
                      }
                    >
                      <Activity import={now().import} />
                    </Show>
                  </div>
                  <Show
                    when={now().import.running}
                    fallback={
                      <Show when={!now().setup}>
                        <ImportButtons disabled={false} onStart={start} />
                      </Show>
                    }
                  >
                    <Button
                      variant="outline"
                      onClick={() => void act(api.stop())}
                    >
                      {t("Stop")}
                    </Button>
                  </Show>
                </header>
                <div class="flex w-full flex-1 flex-col gap-6 p-4 sm:p-6">
                  <Show when={offline() || problem()}>
                    <Alert variant="destructive">
                      <AlertDescription>
                        {offline() || problem()}
                      </AlertDescription>
                    </Alert>
                  </Show>
                  <Show when={!now().history}>
                    <Alert>
                      <AlertDescription>
                        {t(
                          "The history cannot be saved. The log of Seekerr says why."
                        )}
                      </AlertDescription>
                    </Alert>
                  </Show>
                  <Errored
                    fallback={(error) => (
                      <Alert variant="destructive">
                        <AlertDescription>
                          {message(error())}
                          <Button
                            variant="outline"
                            size="sm"
                            onClick={() => location.reload()}
                          >
                            {t("Reload the page")}
                          </Button>
                        </AlertDescription>
                      </Alert>
                    )}
                  >
                    <Loading fallback={<p>{t("Loading…")}</p>}>
                      <Switch>
                        <Match when={page() === "status"}>
                          <StatusPage
                            status={now()}
                            runs={runs()}
                            onStart={start}
                          />
                        </Match>
                        <Match when={page() === "history"}>
                          <HistoryPage
                            runs={runs()}
                            lists={now().lists.map((list) => list.name)}
                          />
                        </Match>
                        <Match when={page() === "docs"}>
                          <DocsPage address={address()} />
                        </Match>
                        <Match when={section()}>
                          {(name) => (
                            <SettingsPage
                              draft={draft}
                              section={name()}
                              part={address().part}
                              lists={now().lists}
                            />
                          )}
                        </Match>
                      </Switch>
                    </Loading>
                  </Errored>
                </div>
                <SaveBar draft={draft} />
              </SidebarInset>
            </SidebarProvider>
          </Refresh>
        </Lists>
      )}
    </Show>
  )
}

const Activity = (props: { import: Import }) => (
  <Show
    when={props.import.running}
    fallback={
      <p
        class="text-xs text-muted-foreground sm:text-sm"
        title={date(props.import.next)}
      >
        {t("Next import {when}", { when: ago(props.import.next) })}
      </p>
    }
  >
    <p class="text-xs text-muted-foreground sm:text-sm" aria-live="polite">
      {props.import.dryRun ? t("Dry run") : t("Importing")}:{" "}
      {props.import.list || t("connecting")}
      {props.import.total
        ? ", " +
          t("{done} of {total}", {
            done: props.import.done,
            total: props.import.total
          })
        : ""}
    </p>
    <Progress
      class="mt-2 max-w-md"
      aria-label={t("Progress of the list")}
      value={
        props.import.total
          ? (100 * props.import.done) / props.import.total
          : null
      }
    />
  </Show>
)
