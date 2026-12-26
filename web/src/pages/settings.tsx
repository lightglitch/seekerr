import { Bell, Clock, Film, Tv } from "@lucide/solid"
import {
  createEffect,
  createSignal,
  For,
  Match,
  onSettled,
  Show,
  Switch
} from "solid-js"

import { api, type Connection, type List } from "~/api"
import {
  ChecksField,
  ChoiceField,
  SecretField,
  SwitchField,
  TextField
} from "~/components/fields"
import { DataServices } from "~/components/settings/data-services"
import { Filter } from "~/components/settings/filter"
import { Library } from "~/components/settings/library"
import { Lists, monitors } from "~/components/settings/lists"
import { Grid, Parts, Section } from "~/components/settings/section"
import { Alert, AlertDescription, AlertTitle } from "~/components/ui/alert"
import { Badge } from "~/components/ui/badge"
import type { Draft } from "~/draft"

const events: Record<string, string> = {
  ADDED_MOVIE: "A movie was added",
  ADDED_SERIES: "A series was added",
  NEAR_MISSES: "Near misses",
  PROBLEMS: "Something stopped working",
  FINISH_ALL_FEEDS: "Summary of an import",
  START_FEED: "A list starts",
  FINISH_FEED: "Summary of a list"
}

const webhooks: Record<string, { name: string; example: string }> = {
  discord: {
    name: "Discord",
    example: "https://discord.com/api/webhooks/..."
  },
  gotify: {
    name: "Gotify",
    example: "http://192.168.1.100:8070/message?token=..."
  },
  slack: { name: "Slack", example: "https://hooks.slack.com/services/..." },
  telegram: {
    name: "Telegram",
    example: "https://api.telegram.org/bot<token>/sendMessage?chat_id=<id>"
  }
}

/** The sections of the settings, by their address. */
export const sections = [
  "lists",
  "filters",
  "libraries",
  "services",
  "notifications",
  "general"
] as const
export type SectionName = (typeof sections)[number]

export const SettingsPage = (props: {
  draft: Draft
  section: SectionName
  /** What follows the section in the address, such as the name of a list. */
  part: string
  lists: List[]
}) => {
  const [connections, setConnections] = createSignal<Connection[]>()
  onSettled(() => {
    // The changes stay when the user looks at another page.
    if (!props.draft.count()) void props.draft.load()
  })
  createEffect(
    () => props.draft.settings()?.revision,
    (revision) => {
      if (revision) void api.connections().then(setConnections, () => {})
    }
  )
  const filter = () => (props.part === "series" ? "filters/series" : "filters")

  return (
    <div class="flex flex-col gap-6">
      <Show when={props.draft.settings()?.problem}>
        {(text) => (
          <Alert variant="destructive">
            <AlertTitle>The configuration file has mistakes</AlertTitle>
            <AlertDescription class="whitespace-pre-wrap">
              {text()}
            </AlertDescription>
          </Alert>
        )}
      </Show>
      <Show when={props.draft.settings()}>
        <Switch>
          <Match when={props.section === "lists"}>
            <Lists
              draft={props.draft}
              open={props.part}
              used={props.lists}
              connections={connections()}
            />
          </Match>
          <Match when={props.section === "filters"}>
            <div class="flex flex-wrap items-center gap-x-4 gap-y-2">
              <Parts
                label="Filters"
                now={filter()}
                parts={{ filters: "Movies", "filters/series": "Series" }}
              />
              <p class="text-sm text-muted-foreground">
                For all lists. Without any value, the IMDb rating must be 7 with
                1000 votes.
              </p>
            </div>
            <Filter
              draft={props.draft}
              path={
                filter() === "filters"
                  ? "importer.filter"
                  : "importer.seriesFilter"
              }
            />
          </Match>
          <Match when={props.section === "libraries"}>
            <div class="grid items-start gap-6 2xl:grid-cols-2">
              <Library
                draft={props.draft}
                name="Radarr"
                icon={<Film />}
                description="Gets the movies that pass your filters."
                port={7878}
                connections={connections()}
              >
                <ChoiceField
                  draft={props.draft}
                  path="services.radarr.minimumAvailability"
                  label="Minimum availability"
                  options={["announced", "inCinemas", "released"]}
                />
                <div class="flex flex-col gap-4">
                  <SwitchField
                    draft={props.draft}
                    path="services.radarr.monitored"
                    label="Monitored"
                    help="Radarr can download new releases of what is added."
                  />
                  <SwitchField
                    draft={props.draft}
                    path="services.radarr.searchForMovie"
                    label="Search right away"
                  />
                </div>
              </Library>
              <Library
                draft={props.draft}
                name="Sonarr"
                icon={<Tv />}
                description="Gets the series that pass your filters."
                port={8989}
                connections={connections()}
              >
                <ChoiceField
                  draft={props.draft}
                  path="services.sonarr.monitor"
                  label="Monitor"
                  options={monitors}
                />
                <ChoiceField
                  draft={props.draft}
                  path="services.sonarr.seriesType"
                  label="Series type"
                  options={["standard", "daily", "anime"]}
                />
                <SwitchField
                  draft={props.draft}
                  path="services.sonarr.seasonFolder"
                  label="Season folders"
                />
                <SwitchField
                  draft={props.draft}
                  path="services.sonarr.searchForMissing"
                  label="Search right away"
                />
              </Library>
            </div>
          </Match>
          <Match when={props.section === "services"}>
            <DataServices draft={props.draft} />
          </Match>
          <Match when={props.section === "notifications"}>
            <div class="grid items-start gap-4 lg:grid-cols-2 2xl:grid-cols-4">
              <For each={Object.entries(webhooks)}>
                {([name, service]) => {
                  const path = `notifications.${name}`
                  const on = () => !!props.draft.get(path + ".webhook")
                  return (
                    <Section
                      title={service.name}
                      side={
                        <Badge variant={on() ? "success" : "muted"}>
                          {on() ? "On" : "Off"}
                        </Badge>
                      }
                    >
                      <SecretField
                        draft={props.draft}
                        path={path + ".webhook"}
                        label="Webhook"
                        placeholder={service.example}
                        address
                      />
                      <Show when={on()}>
                        <ChecksField
                          draft={props.draft}
                          path={path + ".events"}
                          label="Events"
                          options={events}
                          help="Without a selection, all of them are sent."
                        />
                      </Show>
                    </Section>
                  )
                }}
              </For>
            </div>
          </Match>
          <Match when={props.section === "general"}>
            <div class="grid gap-6 lg:grid-cols-2 2xl:grid-cols-3">
              <Section title="Imports" icon={<Clock />}>
                <Grid>
                  <TextField
                    draft={props.draft}
                    path="cron"
                    label="Schedule"
                    help="Minute, hour, day of the month, month and day of the week, such as 0 */2 * * * for every two hours."
                  />
                </Grid>
              </Section>
              <Section title="Near misses" icon={<Bell />}>
                <SwitchField
                  draft={props.draft}
                  path="importer.nearMisses"
                  label="Notify about near misses"
                  help="Items with only one score that is a bit too low."
                />
              </Section>
              <Section
                title="Network"
                description="For the calls to all services and lists."
              >
                <Grid>
                  <TextField
                    draft={props.draft}
                    path="services.http.timeout"
                    label="Timeout of calls"
                    help="Such as 20s."
                  />
                  <TextField
                    draft={props.draft}
                    path="services.http.retry"
                    label="Retries after a temporary failure"
                  />
                </Grid>
              </Section>
            </div>
            <p class="text-sm text-muted-foreground">
              The settings of the log and of this page can only be changed in
              the configuration file.
            </p>
          </Match>
        </Switch>
      </Show>
    </div>
  )
}
