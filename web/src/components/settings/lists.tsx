import { ArrowLeft, FolderOutput, Link, Plus, Trash2 } from "@lucide/solid"
import { createSignal, For, Show } from "solid-js"

import type { Connection, List } from "~/api"
import {
  ChoiceField,
  PickField,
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

export const monitors = [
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

const contents: Record<string, string> = {
  movie: "Movies",
  series: "Series",
  both: "Movies and series"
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
  const address = () => {
    const value = props.draft.get(list.path() + ".url")
    return typeof value === "object" && "hidden" in value
      ? value.hint
      : String(value ?? "")
  }
  return (
    <a
      href={"#lists/" + encodeURIComponent(props.name)}
      class="flex flex-col gap-3 rounded-xl border bg-card p-4 text-sm outline-none hover:border-primary focus-visible:ring-2 focus-visible:ring-ring"
    >
      <span class="flex items-start justify-between gap-2">
        <span class="min-w-0 text-base font-medium break-words">
          {props.name}
        </span>
        <Show when={Object.keys(props.draft.changesOf(list.path())).length}>
          <Badge variant="warning">Not saved</Badge>
        </Show>
      </span>
      <span class="truncate text-muted-foreground">
        {address() || "No address"}
      </span>
      <span class="mt-auto flex flex-wrap gap-1.5">
        <Badge variant="info">{types[list.type()] ?? "Unknown type"}</Badge>
        <Badge variant="muted">{contents[list.media()] ?? list.media()}</Badge>
        <Show when={props.draft.hasAny(list.path() + ".filter")}>
          <Badge variant="outline">Own filter</Badge>
        </Show>
      </span>
      <Show when={props.error}>
        <span class="break-words text-destructive">{props.error}</span>
      </Show>
    </a>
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
      <span class="text-base font-medium">New list</span>
      <div class="flex gap-2">
        <Input
          aria-label="Name of the new list"
          placeholder="Name, such as popular"
          value={name()}
          onValueChange={(value: string) => setName(value)}
        />
        <Button type="submit" variant="outline" disabled={!valid()}>
          <Plus />
          Add list
        </Button>
      </div>
      <span class="text-muted-foreground">Letters, numbers, - and _</span>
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
            All lists
          </a>
          <h2 class="text-xl font-semibold break-words">{props.name}</h2>
        </div>
        <Button
          variant="destructive"
          onClick={() => {
            props.draft.removeList(props.name)
            location.hash = "lists"
          }}
        >
          <Trash2 />
          Remove this list
        </Button>
      </div>
      <div class="grid gap-6 xl:grid-cols-2">
        <Section
          title="Source"
          icon={<Link />}
          description="Where the titles come from."
        >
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
              options={contents}
            />
          </Grid>
          <Show
            when={hidden()}
            fallback={
              <TextField
                draft={props.draft}
                path={path() + ".url"}
                label={list.type() === "imdb" ? "File" : "Address"}
                placeholder={examples[list.type()]}
                help={
                  list.type() === "imdb"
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
              placeholder={examples[list.type()]}
              address
              help="Hidden, because addresses of feeds can have keys."
            />
          </Show>
          <Show when={list.type() === "rss"}>
            <SwitchField
              draft={props.draft}
              path={path() + ".anime"}
              label="Japanese titles"
              help="Find them in AniList."
            />
          </Show>
        </Section>
        <Section
          title="Destination"
          icon={<FolderOutput />}
          description="How Radarr or Sonarr adds the titles of this list. What is empty comes from their settings."
        >
          <Grid>
            <Show
              when={list.media() !== "both"}
              fallback={
                <p class="text-muted-foreground">
                  A list with movies and series uses the profile and folder of
                  Radarr and Sonarr.
                </p>
              }
            >
              <PickField
                draft={props.draft}
                path={path() + ".quality"}
                label="Quality profile"
                from={list.media() === "series" ? "Sonarr" : "Radarr"}
                every="General"
                choices={library()?.profiles}
              />
              <PickField
                draft={props.draft}
                path={path() + ".rootFolder"}
                label="Root folder"
                folder
                from={list.media() === "series" ? "Sonarr" : "Radarr"}
                every="General"
                choices={library()?.rootFolders}
              />
            </Show>
            <Show when={list.media() !== "movie"}>
              <ChoiceField
                draft={props.draft}
                path={path() + ".monitor"}
                label="Monitor"
                every="General"
                options={monitors}
              />
            </Show>
          </Grid>
        </Section>
      </div>
      <div class="mt-2">
        <h2 class="font-medium">Filter of this list</h2>
        <p class="text-sm text-muted-foreground">
          Only fill in what should be different from the{" "}
          <a
            class="text-primary underline underline-offset-4"
            href={list.media() === "series" ? "#filters/series" : "#filters"}
          >
            general filter
          </a>
          .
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
