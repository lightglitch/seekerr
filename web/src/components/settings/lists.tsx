import { ArrowLeft, FolderOutput, Link, Plus, Trash2 } from "@lucide/solid"
import { createSignal, For, Show } from "solid-js"

import type { Connection, List } from "~/api"
import { Confirm } from "~/components/confirm"
import {
  ChoiceField,
  PickField,
  QuickSwitch,
  SecretField,
  SwitchField,
  TextField
} from "~/components/fields"
import { Filter } from "~/components/settings/filter"
import { Grid, Section } from "~/components/settings/section"
import { Badge } from "~/components/ui/badge"
import { Button } from "~/components/ui/button"
import { Input } from "~/components/ui/input"
import type { Draft } from "~/draft"
import { rich, t } from "~/i18n"
import { server } from "~/server"

export const monitors = {
  all: t("All episodes"),
  future: t("Future episodes"),
  missing: t("Missing episodes"),
  existing: t("Existing episodes"),
  firstSeason: t("First season"),
  lastSeason: t("Last season"),
  pilot: t("Only the pilot"),
  recent: t("Recent episodes"),
  none: t("Nothing")
}

const types: Record<string, string> = {
  anilist: "AniList",
  imdb: t("IMDb file"),
  letterboxd: "Letterboxd",
  mdblist: "MDBList",
  rss: t("RSS feed"),
  tmdb: "TMDB",
  trakt: "Trakt"
}

const contents: Record<string, string> = {
  movie: t("Movies"),
  series: t("Series|many"),
  both: t("Movies and series")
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

/** useList has the settings that both the card and the form of a list need. */
const useList = (props: { draft: Draft; name: string }) => {
  const path = () => `importer.lists.${props.name}`
  const text = (name: string) =>
    String(props.draft.get(`${path()}.${name}`) ?? "")
  return {
    path,
    enabled: () => props.draft.get(path() + ".enabled") !== false,
    type: () => text("type").toLowerCase(),
    media: () => text("media").toLowerCase() || "movie"
  }
}

/** Lists shows a card for each list, or the form of one of them. */
export const Lists = (props: {
  draft: Draft
  /** The name of the list to edit. */
  open: string
  /** The lists that Seekerr uses now, with their mistakes. */
  used: List[]
  connections?: Connection[]
}) => (
  <Show
    when={props.draft.lists().includes(props.open)}
    fallback={
      <div class="grid grid-cols-1 gap-4 sm:grid-cols-[repeat(auto-fill,minmax(17rem,1fr))]">
        <For each={props.draft.lists()}>
          {(name) => (
            <ListCard
              draft={props.draft}
              name={name}
              error={props.used.find((list) => list.name === name)?.error}
            />
          )}
        </For>
        <NewList draft={props.draft} />
      </div>
    }
  >
    <ListForm
      draft={props.draft}
      name={props.open}
      connections={props.connections}
    />
  </Show>
)

const ListCard = (props: { draft: Draft; name: string; error?: string }) => {
  const list = useList(props)
  const [problem, setProblem] = createSignal("")
  // A new list is not in the file yet, so its switch is in its form.
  const inFile = () => props.draft.saved(list.path() + ".type") !== undefined
  const address = () => {
    const value = props.draft.get(list.path() + ".url")
    return typeof value === "object" && "hidden" in value
      ? value.hint
      : String(value ?? "")
  }
  return (
    // The link covers the card, below the switch.
    <div class="relative flex flex-col gap-3 rounded-xl border bg-card p-4 text-sm focus-within:border-primary hover:border-primary">
      <span class="flex items-start justify-between gap-2">
        <a
          href={"#lists/" + encodeURIComponent(props.name)}
          class="min-w-0 flex-1 text-base font-medium break-words outline-none after:absolute after:inset-0 after:rounded-xl focus-visible:after:ring-2 focus-visible:after:ring-ring"
        >
          {props.name}
        </a>
        <Show when={Object.keys(props.draft.changesOf(list.path())).length}>
          <Badge variant="warning">{t("Not saved")}</Badge>
        </Show>
        <Show when={inFile()}>
          <span class="relative z-10 flex h-6 items-center">
            <QuickSwitch
              draft={props.draft}
              path={list.path() + ".enabled"}
              label={t("Import the list {list}", { list: props.name })}
              onResult={setProblem}
            />
          </span>
        </Show>
      </span>
      <span class="truncate text-muted-foreground">
        {address() || t("No address")}
      </span>
      <span class="mt-auto flex flex-wrap gap-1.5">
        <Badge variant="info">{types[list.type()] ?? t("Unknown type")}</Badge>
        <Badge variant="muted">{contents[list.media()] ?? list.media()}</Badge>
        <Show when={props.draft.hasAny(list.path() + ".filter")}>
          <Badge variant="outline">{t("Own filter")}</Badge>
        </Show>
        <Show when={!list.enabled()}>
          <Badge variant="muted">{t("Disabled")}</Badge>
        </Show>
      </span>
      <Show when={problem() || props.error}>
        <span
          role={problem() ? "alert" : undefined}
          class="break-words text-destructive"
        >
          {problem() || server(props.error!)}
        </span>
      </Show>
    </div>
  )
}

const NewList = (props: { draft: Draft }) => {
  const [name, setName] = createSignal("")
  const valid = () =>
    /^[A-Za-z0-9_-]+$/.test(name()) &&
    !props.draft
      .lists()
      .some((list) => list.toLowerCase() === name().toLowerCase())
  const add = () => {
    const path = `importer.lists.${name()}`
    props.draft.set(path + ".type", "mdblist")
    props.draft.set(path + ".media", "movie")
    location.hash = "lists/" + encodeURIComponent(name())
  }
  return (
    <form
      class="flex flex-col gap-3 rounded-xl border border-dashed p-4 text-sm"
      onSubmit={(e) => {
        e.preventDefault()
        if (valid()) add()
      }}
    >
      <span class="text-base font-medium">{t("New list")}</span>
      <div class="flex gap-2">
        <Input
          aria-label={t("Name of the new list")}
          placeholder={t("Name, such as popular")}
          value={name()}
          onValueChange={(value: string) => setName(value)}
        />
        <Button type="submit" variant="outline" disabled={!valid()}>
          <Plus />
          {t("Add list")}
        </Button>
      </div>
      <span class="text-muted-foreground">
        {t("Letters, numbers, - and _")}
      </span>
    </form>
  )
}

const ListForm = (props: {
  draft: Draft
  name: string
  connections?: Connection[]
}) => {
  const list = useList(props)
  const path = list.path
  const library = () =>
    props.connections?.find(
      (c) => c.name === (list.media() === "series" ? "Sonarr" : "Radarr")
    )
  const hidden = () =>
    typeof props.draft.saved(path() + ".url") === "object" ||
    list.type() === "rss"
  return (
    <>
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div>
          <a
            href="#lists"
            class="inline-flex items-center gap-1.5 text-sm text-muted-foreground hover:text-foreground [&_svg]:size-4"
          >
            <ArrowLeft />
            {t("All lists")}
          </a>
          <h2 class="flex flex-wrap items-center gap-2.5 text-xl font-semibold break-words">
            {props.name}
            <Show when={Object.keys(props.draft.changesOf(path())).length}>
              <Badge variant="warning">{t("Not saved")}</Badge>
            </Show>
          </h2>
        </div>
        <Confirm
          trigger={(part) => (
            <Button {...part} variant="destructive">
              <Trash2 />
              {t("Remove this list")}
            </Button>
          )}
          title={t("Remove the list {list}?", { list: props.name })}
          action={t("Remove")}
          onConfirm={async () => {
            const problem = await props.draft.remove([path()], props.name)
            if (!problem) location.hash = "lists"
            return problem
          }}
        >
          {t(
            "Its settings and filter are deleted from the configuration file right away. What it added stays in Radarr and Sonarr."
          )}
        </Confirm>
      </div>
      <SwitchField
        draft={props.draft}
        path={path() + ".enabled"}
        label={t("Enabled")}
        help={t("Imports skip a disabled list. Its settings stay here.")}
        on
      />
      <div class="grid gap-6 xl:grid-cols-2">
        <Section
          title={t("Source")}
          icon={<Link />}
          description={t("Where the titles come from.")}
        >
          <Grid>
            <ChoiceField
              draft={props.draft}
              path={path() + ".type"}
              label={t("Type")}
              options={types}
            />
            <ChoiceField
              draft={props.draft}
              path={path() + ".media"}
              label={t("Content")}
              options={contents}
            />
          </Grid>
          <Show
            when={hidden()}
            fallback={
              <TextField
                draft={props.draft}
                path={path() + ".url"}
                label={list.type() === "imdb" ? t("File") : t("Address")}
                placeholder={examples[list.type()]}
                help={
                  list.type() === "imdb"
                    ? t("Exported from IMDb, next to the configuration file.")
                    : undefined
                }
              />
            }
          >
            <SecretField
              draft={props.draft}
              path={path() + ".url"}
              label={t("Address")}
              placeholder={examples[list.type()]}
              address
              help={t("Hidden, because addresses of feeds can have keys.")}
            />
          </Show>
          <Show when={list.type() === "rss"}>
            <SwitchField
              draft={props.draft}
              path={path() + ".anime"}
              label={t("Japanese titles")}
              help={t("Find them in AniList.")}
            />
          </Show>
        </Section>
        <Section
          title={t("Destination")}
          icon={<FolderOutput />}
          description={t(
            "How Radarr or Sonarr adds the titles of this list. What is empty comes from their settings."
          )}
        >
          <Grid>
            <Show
              when={list.media() !== "both"}
              fallback={
                <p class="text-muted-foreground">
                  {t(
                    "A list with movies and series uses the profile and folder of Radarr and Sonarr."
                  )}
                </p>
              }
            >
              <PickField
                draft={props.draft}
                path={path() + ".quality"}
                label={t("Quality profile")}
                from={list.media() === "series" ? "Sonarr" : "Radarr"}
                every={t("General")}
                choices={library()?.profiles}
              />
              <PickField
                draft={props.draft}
                path={path() + ".rootFolder"}
                label={t("Root folder")}
                folder
                from={list.media() === "series" ? "Sonarr" : "Radarr"}
                every={t("General")}
                choices={library()?.rootFolders}
              />
            </Show>
            <Show when={list.media() !== "movie"}>
              <ChoiceField
                draft={props.draft}
                path={path() + ".monitor"}
                label={t("Monitor")}
                every={t("General")}
                options={monitors}
              />
            </Show>
          </Grid>
        </Section>
      </div>
      <div class="mt-2">
        <h2 class="font-medium">{t("Filter of this list")}</h2>
        <p class="text-sm text-muted-foreground">
          {rich("Only fill in what should be different from the {filter}.", {
            filter: (
              <a
                class="text-primary underline underline-offset-4"
                href={
                  list.media() === "series" ? "#filters/series" : "#filters"
                }
              >
                {t("global filters")}
              </a>
            )
          })}
        </p>
      </div>
      <Filter
        draft={props.draft}
        path={path() + ".filter"}
        base={
          {
            series: "importer.seriesFilter",
            both: "both"
          }[list.media()] ?? "importer.filter"
        }
      />
    </>
  )
}
