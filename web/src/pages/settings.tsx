import { Clock, Film, Tv } from "@lucide/solid"
import {
  createEffect,
  createSignal,
  Match,
  onSettled,
  Show,
  Switch
} from "solid-js"

import { api, type Connection, type List } from "~/api"
import { ChoiceField, SwitchField, TextField } from "~/components/fields"
import { DataServices } from "~/components/settings/data-services"
import { Filter } from "~/components/settings/filter"
import { Library } from "~/components/settings/library"
import { Lists, monitors } from "~/components/settings/lists"
import { Notifications } from "~/components/settings/notifications"
import { Schedule } from "~/components/settings/schedule"
import { Grid, Parts, Section } from "~/components/settings/section"
import { Alert, AlertDescription, AlertTitle } from "~/components/ui/alert"
import type { Draft } from "~/draft"
import { t } from "~/i18n"
import { server } from "~/server"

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
            <AlertTitle>{t("The configuration file has mistakes")}</AlertTitle>
            <AlertDescription class="whitespace-pre-wrap">
              {server(text())}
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
                label={t("Global filters")}
                now={filter()}
                parts={{
                  filters: t("Movies"),
                  "filters/series": t("Series|many")
                }}
              />
              <p class="text-sm text-muted-foreground">
                {t(
                  "For all lists. Without any value, the IMDb rating must be 7 with 1000 votes."
                )}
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
                description={t("Gets the movies that pass your filters.")}
                port={7878}
                connections={connections()}
              >
                <ChoiceField
                  draft={props.draft}
                  path="services.radarr.minimumAvailability"
                  label={t("Minimum availability")}
                  options={{
                    announced: t("Announced"),
                    inCinemas: t("In cinemas"),
                    released: t("Released")
                  }}
                />
                <div class="flex flex-col gap-4">
                  <SwitchField
                    draft={props.draft}
                    path="services.radarr.monitored"
                    label={t("Monitored")}
                    help={t(
                      "Radarr can download new releases of what is added."
                    )}
                  />
                  <SwitchField
                    draft={props.draft}
                    path="services.radarr.searchForMovie"
                    label={t("Search right away")}
                  />
                </div>
              </Library>
              <Library
                draft={props.draft}
                name="Sonarr"
                icon={<Tv />}
                description={t("Gets the series that pass your filters.")}
                port={8989}
                connections={connections()}
              >
                <ChoiceField
                  draft={props.draft}
                  path="services.sonarr.monitor"
                  label={t("Monitor")}
                  options={monitors}
                />
                <ChoiceField
                  draft={props.draft}
                  path="services.sonarr.seriesType"
                  label={t("Series type")}
                  options={{
                    standard: t("Standard"),
                    daily: t("Daily"),
                    anime: t("Anime")
                  }}
                />
                <SwitchField
                  draft={props.draft}
                  path="services.sonarr.seasonFolder"
                  label={t("Season folders")}
                />
                <SwitchField
                  draft={props.draft}
                  path="services.sonarr.searchForMissing"
                  label={t("Search right away")}
                />
              </Library>
            </div>
          </Match>
          <Match when={props.section === "services"}>
            <DataServices draft={props.draft} />
          </Match>
          <Match when={props.section === "notifications"}>
            <Notifications draft={props.draft} />
          </Match>
          <Match when={props.section === "general"}>
            <div class="grid gap-6 lg:grid-cols-2">
              <Section title={t("Imports")} icon={<Clock />}>
                <Schedule draft={props.draft} />
              </Section>
              <Section
                title={t("Network")}
                description={t("For the calls to all services and lists.")}
              >
                <Grid>
                  <TextField
                    draft={props.draft}
                    path="services.http.timeout"
                    label={t("Timeout of calls")}
                    help={t("Such as 20s.")}
                  />
                  <TextField
                    draft={props.draft}
                    path="services.http.retry"
                    label={t("Retries after a temporary failure")}
                  />
                </Grid>
              </Section>
            </div>
            <p class="text-sm text-muted-foreground">
              {t(
                "The settings of the log and of this page can only be changed in the configuration file."
              )}
            </p>
          </Match>
        </Switch>
      </Show>
    </div>
  )
}
