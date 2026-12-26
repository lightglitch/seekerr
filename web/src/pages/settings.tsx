import type { JSX } from "@solidjs/web"
import { createSignal, For, onSettled, Show } from "solid-js"

import { api, type Connection } from "~/api"
import {
  ChecksField,
  ChoiceField,
  LinesField,
  SecretField,
  SwitchField,
  TextField
} from "~/components/fields"
import {
  Accordion,
  AccordionContent,
  AccordionItem,
  AccordionTrigger
} from "~/components/ui/accordion"
import { Alert, AlertDescription, AlertTitle } from "~/components/ui/alert"
import { Badge } from "~/components/ui/badge"
import { Button } from "~/components/ui/button"
import { Input } from "~/components/ui/input"
import type { Draft } from "~/draft"

const monitors = [
  "all",
  "future",
  "missing",
  "existing",
  "firstSeason",
  "lastSeason",
  "pilot",
  "recent",
  "none"
]

const types: Record<string, string> = {
  anilist: "AniList",
  imdb: "IMDb file",
  letterboxd: "Letterboxd",
  mdblist: "MDBList",
  rss: "RSS feed",
  tmdb: "TMDB",
  trakt: "Trakt"
}

const examples: Record<string, string> = {
  anilist: "anilist://trending",
  imdb: "watchlist.csv",
  letterboxd: "https://letterboxd.com/user/",
  mdblist: "https://mdblist.com/lists/user/name",
  rss: "https://example.com/rss",
  tmdb: "tmdb://trending",
  trakt: "trakt://trending"
}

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

export const SettingsPage = (props: { draft: Draft }) => {
  const [connections, setConnections] = createSignal<Connection[]>([])
  const connect = () => void api.connections().then(setConnections, () => {})
  onSettled(() => {
    // The changes stay when the user looks at another tab.
    if (!props.draft.count()) void props.draft.load()
    connect()
    const warn = (e: BeforeUnloadEvent) => {
      if (props.draft.count()) e.preventDefault()
    }
    addEventListener("beforeunload", warn)
    return () => removeEventListener("beforeunload", warn)
  })
  const options = (name: string) =>
    connections().find((service) => service.name === name)

  return (
    <div class="flex flex-col gap-4">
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
        <Accordion multiple defaultValue={["lists"]}>
          <Section value="lists" title="Lists">
            <Lists draft={props.draft} options={options} />
          </Section>
          <Section value="movies" title="Filter for movies">
            <Filter draft={props.draft} path="importer.filter" />
          </Section>
          <Section value="series" title="Filter for series">
            <Filter draft={props.draft} path="importer.seriesFilter" />
          </Section>
          <Section value="radarr" title="Radarr">
            <Library
              draft={props.draft}
              path="services.radarr"
              port={7878}
              options={options("Radarr")}
            >
              <ChoiceField
                draft={props.draft}
                path="services.radarr.minimumAvailability"
                label="Minimum availability"
                options={["announced", "inCinemas", "released"]}
              />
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
            </Library>
          </Section>
          <Section value="sonarr" title="Sonarr">
            <Library
              draft={props.draft}
              path="services.sonarr"
              port={8989}
              options={options("Sonarr")}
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
          </Section>
          <Section value="keys" title="Keys for ratings and lists">
            <Grid>
              <SecretField
                draft={props.draft}
                path="services.omdb.apiKey"
                label="OMDb"
                help="Needed for the ratings."
              />
              <SecretField
                draft={props.draft}
                path="services.mdblist.apiKey"
                label="MDBList"
                help="Optional, for Trakt and Letterboxd ratings."
              />
              <SecretField
                draft={props.draft}
                path="services.tmdb.apiKey"
                label="TMDB"
                help="Only for TMDB lists."
              />
              <SecretField
                draft={props.draft}
                path="services.trakt.apiKey"
                label="Trakt"
                help="Only for Trakt lists. It is the client ID of an application."
              />
            </Grid>
          </Section>
          <Section value="notifications" title="Notifications">
            <Grid>
              <For each={Object.entries(webhooks)}>
                {([name, service]) => (
                  <div class="flex flex-col gap-4">
                    <SecretField
                      draft={props.draft}
                      path={`notifications.${name}.webhook`}
                      label={`${service.name} webhook`}
                      placeholder={service.example}
                      address
                    />
                    <Show
                      when={props.draft.get(`notifications.${name}.webhook`)}
                    >
                      <ChecksField
                        draft={props.draft}
                        path={`notifications.${name}.events`}
                        label={`Send to ${service.name}`}
                        options={events}
                        help="Without a selection, all of them are sent."
                      />
                    </Show>
                  </div>
                )}
              </For>
            </Grid>
          </Section>
          <Section value="general" title="Schedule and network">
            <Grid>
              <TextField
                draft={props.draft}
                path="cron"
                label="Schedule"
                help="Minute, hour, day of the month, month and day of the week, such as 0 */2 * * * for every two hours."
              />
              <SwitchField
                draft={props.draft}
                path="importer.nearMisses"
                label="Near misses"
                help="Notify about items with only one score that is a bit too low."
              />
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
        </Accordion>
        <p class="text-sm text-muted-foreground">
          The settings of the log and of this page can only be changed in the
          configuration file.
        </p>
      </Show>
      <SaveBar draft={props.draft} onSaved={connect} />
    </div>
  )
}

const SaveBar = (props: { draft: Draft; onSaved: () => void }) => (
  <Show when={props.draft.count() || props.draft.problem()}>
    <div class="sticky bottom-0 flex flex-col gap-2 border-t bg-background py-4">
      <Show when={props.draft.problem()}>
        <Alert variant="destructive">
          <AlertDescription class="whitespace-pre-wrap">
            {props.draft.problem()}
          </AlertDescription>
        </Alert>
      </Show>
      <div class="flex items-center gap-2">
        <Button
          disabled={props.draft.busy() || !props.draft.count()}
          onClick={() => void props.draft.save().then(props.onSaved)}
        >
          Save
        </Button>
        <Button
          variant="outline"
          disabled={props.draft.busy()}
          onClick={() => {
            props.draft.discard()
            void props.draft.load()
          }}
        >
          Discard
        </Button>
        <span class="text-sm text-muted-foreground" aria-live="polite">
          {props.draft.count() === 1
            ? "1 change"
            : `${props.draft.count()} changes`}
        </span>
      </div>
    </div>
  </Show>
)

const Section = (props: {
  value: string
  title: string
  children: JSX.Element
}) => (
  <AccordionItem value={props.value}>
    <AccordionTrigger>{props.title}</AccordionTrigger>
    <AccordionContent class="px-1">{props.children}</AccordionContent>
  </AccordionItem>
)

const Grid = (props: { children: JSX.Element }) => (
  <div class="grid gap-6 pt-2 sm:grid-cols-2">{props.children}</div>
)

const Library = (props: {
  draft: Draft
  path: string
  port: number
  options?: Connection
  children: JSX.Element
}) => (
  <Grid>
    <TextField
      draft={props.draft}
      path={props.path + ".url"}
      label="Address"
      placeholder={`http://192.168.1.100:${props.port}`}
      help="After changing it, enter the API key again."
    />
    <SecretField
      draft={props.draft}
      path={props.path + ".apiKey"}
      label="API key"
      help="From Settings, General."
    />
    <TextField
      draft={props.draft}
      path={props.path + ".quality"}
      label="Quality profile"
      choices={props.options?.profiles}
    />
    <TextField
      draft={props.draft}
      path={props.path + ".rootFolder"}
      label="Root folder"
      choices={props.options?.rootFolders}
      help="Not needed when there is only one."
    />
    {props.children}
  </Grid>
)

const minimums: [string, string, string?][] = [
  ["minImdb", "Minimum IMDb rating", "From 0 to 10."],
  ["minVotes", "Minimum IMDb votes"],
  [
    "minMetacritic",
    "Minimum Metacritic score",
    "From 0 to 100, when there is a score."
  ],
  [
    "minRottenTomatoes",
    "Minimum Rotten Tomatoes score",
    "From 0 to 100, when there is a score."
  ],
  [
    "minTrakt",
    "Minimum Trakt rating",
    "From 0 to 100, when there is a score. Needs MDBList."
  ],
  [
    "minLetterboxd",
    "Minimum Letterboxd rating",
    "From 0 to 5, when there is a score. Needs MDBList."
  ],
  ["minAnilist", "Minimum AniList score", "From 0 to 100, only for anime."],
  ["minScores", "Minimum number of sites with a score"],
  ["minRuntime", "Minimum length in minutes"],
  ["minYear", "Oldest year"],
  ["genres", "Genres", "At least one of these, such as Drama, Comedy."],
  ["excludeGenres", "Excluded genres", "Such as Horror, Music."]
]

/** Filter edits a filter. The one of a list shows the general values that it can replace. */
const Filter = (props: { draft: Draft; path: string; base?: string }) => {
  const general = (name: string) => {
    if (!props.base) return undefined
    const value = props.draft.get(`${props.base}.${name}`)
    if (value === undefined || value === "") return undefined
    return `${Array.isArray(value) ? value.join(", ") : String(value)} (general)`
  }
  const own = () => props.draft.get(props.path + ".exclude") !== undefined
  return (
    <div class="flex flex-col gap-6">
      <Show when={!props.base}>
        <p class="text-sm text-muted-foreground">
          Without any value, the IMDb rating must be 7 with 1000 votes.
        </p>
      </Show>
      <Grid>
        <For each={minimums}>
          {([name, label, help]) => (
            <TextField
              draft={props.draft}
              path={`${props.path}.${name}`}
              label={label}
              help={help}
              placeholder={general(name)}
            />
          )}
        </For>
        <Show when={props.base}>
          <TextField
            draft={props.draft}
            path={props.path + ".minUserRating"}
            label="Minimum rating of the user"
            help="For lists with ratings, such as Letterboxd."
          />
        </Show>
        <TextField
          draft={props.draft}
          path={props.path + ".limit"}
          label="Items to read from each list"
          placeholder={general("limit") ?? "100"}
        />
      </Grid>
      <Show when={props.base}>
        <RulesButton own={own()} draft={props.draft} path={props.path} />
      </Show>
      <Show when={!props.base || own()}>
        <LinesField
          draft={props.draft}
          path={props.path + ".exclude"}
          label="Rules"
          placeholder={'"Horror" in Genre'}
          help="One in each line. An item is rejected when one is true."
        />
      </Show>
    </div>
  )
}

const RulesButton = (props: { draft: Draft; path: string; own: boolean }) => (
  <Button
    variant="outline"
    size="sm"
    class="self-start"
    onClick={() =>
      props.draft.set(props.path + ".exclude", props.own ? null : [])
    }
  >
    {props.own
      ? "Use the general rules"
      : "Use other rules instead of the general ones"}
  </Button>
)

const Lists = (props: {
  draft: Draft
  options: (name: string) => Connection | undefined
}) => {
  const [name, setName] = createSignal("")
  const [open, setOpen] = createSignal<string[]>([])
  const valid = () =>
    /^[A-Za-z0-9_-]+$/.test(name()) &&
    !props.draft
      .lists()
      .some((list) => list.toLowerCase() === name().toLowerCase())
  const add = () => {
    const path = `importer.lists.${name()}`
    props.draft.set(path + ".type", "mdblist")
    props.draft.set(path + ".media", "movie")
    setOpen((now) => [...now, name()])
    setName("")
  }
  return (
    <div class="flex flex-col gap-4">
      <Accordion
        multiple
        value={open()}
        onValueChange={(value: unknown) => setOpen(value as string[])}
        class="rounded-lg border px-4"
      >
        <For each={props.draft.lists()}>
          {(list) => (
            <AccordionItem value={list}>
              <AccordionTrigger>
                <span class="flex items-center gap-2">
                  {list}
                  <Badge variant="outline">
                    {types[
                      String(
                        props.draft.get(`importer.lists.${list}.type`)
                      ).toLowerCase()
                    ] ?? "Unknown type"}
                  </Badge>
                </span>
              </AccordionTrigger>
              <AccordionContent class="px-1">
                <ListForm
                  draft={props.draft}
                  name={list}
                  options={props.options}
                />
              </AccordionContent>
            </AccordionItem>
          )}
        </For>
      </Accordion>
      <form
        class="flex gap-2"
        onSubmit={(e) => {
          e.preventDefault()
          if (valid()) add()
        }}
      >
        <Input
          class="w-56"
          aria-label="Name of the new list"
          placeholder="Name of the new list"
          value={name()}
          onValueChange={(value: string) => setName(value)}
        />
        <Button type="submit" variant="outline" disabled={!valid()}>
          Add list
        </Button>
      </form>
      <p class="text-sm text-muted-foreground">
        A name can have letters, numbers, - and _. After saving, try a new list
        with a dry run.
      </p>
    </div>
  )
}

const ListForm = (props: {
  draft: Draft
  name: string
  options: (name: string) => Connection | undefined
}) => {
  const path = () => `importer.lists.${props.name}`
  const type = () =>
    String(props.draft.get(path() + ".type") ?? "").toLowerCase()
  const media = () => String(props.draft.get(path() + ".media") ?? "movie")
  const library = () =>
    props.options(media() === "series" ? "Sonarr" : "Radarr")
  const hidden = () =>
    typeof props.draft.saved(path() + ".url") === "object" || type() === "rss"
  return (
    <div class="flex flex-col gap-6 pt-2">
      <Grid>
        <ChoiceField
          draft={props.draft}
          path={path() + ".type"}
          label="Type"
          options={types}
        />
        <ChoiceField
          draft={props.draft}
          path={path() + ".media"}
          label="Content"
          options={{
            movie: "Movies",
            series: "Series",
            both: "Movies and series"
          }}
        />
        <Show
          when={hidden()}
          fallback={
            <TextField
              draft={props.draft}
              path={path() + ".url"}
              label={type() === "imdb" ? "File" : "Address"}
              placeholder={examples[type()]}
              help={
                type() === "imdb"
                  ? "Exported from IMDb, next to the configuration file."
                  : undefined
              }
            />
          }
        >
          <SecretField
            draft={props.draft}
            path={path() + ".url"}
            label="Address"
            placeholder={examples[type()]}
            address
            help="Hidden, because addresses of feeds can have keys."
          />
        </Show>
        <Show when={type() === "rss"}>
          <SwitchField
            draft={props.draft}
            path={path() + ".anime"}
            label="Japanese titles"
            help="Find them in AniList."
          />
        </Show>
        <Show when={media() !== "both"}>
          <TextField
            draft={props.draft}
            path={path() + ".quality"}
            label="Quality profile"
            placeholder="General"
            choices={library()?.profiles}
          />
          <TextField
            draft={props.draft}
            path={path() + ".rootFolder"}
            label="Root folder"
            placeholder="General"
            choices={library()?.rootFolders}
          />
        </Show>
        <Show when={media() !== "movie"}>
          <ChoiceField
            draft={props.draft}
            path={path() + ".monitor"}
            label="Monitor"
            every="General"
            options={monitors}
          />
        </Show>
      </Grid>
      <h3 class="text-sm font-medium">
        Filter. What is empty comes from the general filter
      </h3>
      <Filter
        draft={props.draft}
        path={path() + ".filter"}
        base={
          media() === "series" ? "importer.seriesFilter" : "importer.filter"
        }
      />
      <Button
        variant="destructive"
        class="self-start"
        onClick={() => props.draft.removeList(props.name)}
      >
        Remove this list
      </Button>
    </div>
  )
}
