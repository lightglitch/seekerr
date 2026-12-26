import { Ban, Clapperboard, ListEnd, Star } from "@lucide/solid"
import { For, Show } from "solid-js"

import { LinesField, TextField } from "~/components/fields"
import { Grid, Numbers, Section } from "~/components/settings/section"
import { Badge } from "~/components/ui/badge"
import { Button } from "~/components/ui/button"
import type { Draft } from "~/draft"

type Setting = [name: string, label: string, help?: string]

const always: Setting[] = [
  ["minImdb", "IMDb rating", "0 to 10"],
  ["minVotes", "IMDb votes"]
]

const critics: Setting[] = [
  ["minMetacritic", "Metacritic", "0 to 100"],
  ["minRottenTomatoes", "Rotten Tomatoes", "0 to 100"],
  ["minTrakt", "Trakt", "0 to 100, with MDBList"],
  ["minLetterboxd", "Letterboxd", "0 to 5, with MDBList"],
  ["minAnilist", "AniList", "0 to 100, for anime"]
]

/**
 * Filter has the cards of a filter. The filter of a list has a base, and shows the general values
 * that it can replace.
 */
export const Filter = (props: {
  draft: Draft
  path: string
  /** The general filter, or "both" for a list with movies and series. */
  base?: string
}) => {
  const general = (name: string) => {
    if (!props.base) return undefined
    if (props.base === "both") return "General"
    const value = props.draft.get(`${props.base}.${name}`)
    if (value === undefined || value === "") return undefined
    return `${Array.isArray(value) ? value.join(", ") : String(value)} (general)`
  }
  const field = ([name, label, help]: Setting) => (
    <TextField
      draft={props.draft}
      path={`${props.path}.${name}`}
      label={label}
      help={help}
      placeholder={general(name)}
    />
  )
  const rules = () => props.path + ".exclude"
  const own = () => props.draft.get(rules()) !== undefined
  /** changed counts the values that a list has instead of the general ones. */
  const changed = (...names: string[]) => (
    <Show when={props.base}>
      <Own
        count={
          names.filter(
            (name) => props.draft.get(`${props.path}.${name}`) !== undefined
          ).length
        }
      />
    </Show>
  )
  return (
    <div class="grid gap-6 xl:grid-cols-2">
      <Section
        class="xl:col-span-2"
        title="Minimum ratings"
        icon={<Star />}
        description="What a title needs. Every title must reach the first group. The others only count when a title has that score."
        side={changed(
          ...[...always, ...critics].map(([name]) => name),
          "minScores",
          "minUserRating"
        )}
      >
        <Numbers>
          <For each={always}>{field}</For>
          {field(["minScores", "Sites with a score", "How many, 0 to 5"])}
          <Show when={props.base}>
            {field(["minUserRating", "Rating of the user", "For Letterboxd"])}
          </Show>
        </Numbers>
        <div class="border-t pt-5">
          <Numbers>
            <For each={critics}>{field}</For>
          </Numbers>
        </div>
      </Section>
      <Section
        title="Genres, length and year"
        icon={<Clapperboard />}
        side={changed("genres", "excludeGenres", "minRuntime", "minYear")}
      >
        <Grid>
          {field(["genres", "Genres", "Needs one of these: Drama, Comedy"])}
          {field([
            "excludeGenres",
            "Excluded genres",
            "Has none of these: Horror, Music"
          ])}
          {field(["minRuntime", "Minimum length", "In minutes"])}
          {field(["minYear", "Oldest year"])}
        </Grid>
      </Section>
      <div class="flex flex-col gap-6">
        <Section
          title="Rules"
          icon={<Ban />}
          description="For everything else, such as Ratings.Imdb < 8 for one genre. An item is rejected when one of the rules is true."
          side={
            <Show when={props.base}>
              <Button
                variant="outline"
                size="sm"
                onClick={() => props.draft.set(rules(), own() ? null : [])}
              >
                {own() ? "Use the general rules" : "Use own rules"}
              </Button>
            </Show>
          }
        >
          <Show
            when={!props.base || own()}
            fallback={
              <p class="text-muted-foreground">
                This list uses the general rules.
              </p>
            }
          >
            <LinesField
              draft={props.draft}
              path={rules()}
              label="Reject when"
              placeholder={'"Horror" in Genre && Ratings.Imdb < 8'}
              help="One in each line."
            />
          </Show>
        </Section>
        <Section
          title="Size"
          icon={<ListEnd />}
          description="How many items to read from the start of a list. 100 when empty, and 0 for up to 1000."
          side={changed("limit")}
        >
          <Numbers>
            <TextField
              draft={props.draft}
              path={props.path + ".limit"}
              label="Items"
              placeholder={general("limit") ?? "100"}
            />
          </Numbers>
        </Section>
      </div>
    </div>
  )
}

const Own = (props: { count: number }) => (
  <Badge variant={props.count ? "info" : "muted"}>
    {props.count ? `${props.count} own` : "General"}
  </Badge>
)
