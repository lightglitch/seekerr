import { ExternalLink } from "@lucide/solid"
import { For, Show } from "solid-js"

import { SecretField } from "~/components/fields"
import { Section } from "~/components/settings/section"
import { createTest, TestButton } from "~/components/settings/tester"
import { Badge } from "~/components/ui/badge"
import type { Draft } from "~/draft"
import { t } from "~/i18n"
import { server } from "~/server"

type Service = {
  name: string
  about: string
  /** Services without a path need no key. */
  path?: string
  key?: string
  link?: string
  /** The type of the lists that need this service. */
  list?: string
  /** The key that makes this one optional. */
  unless?: string
}

const groups: { name: string; about: string; services: Service[] }[] = [
  {
    name: t("Ratings"),
    about: t("Where the scores for your filters come from."),
    services: [
      {
        name: "MDBList",
        about: t(
          "The main one: IMDb, Rotten Tomatoes, Metacritic, Trakt and Letterboxd."
        ),
        path: "services.mdblist.apiKey",
        link: "https://mdblist.com/preferences/#api",
        unless: "services.omdb.apiKey"
      },
      {
        name: "OMDb",
        about: t(
          "The backup, for titles that MDBList does not know or when its daily limit is reached. It has no Trakt and Letterboxd."
        ),
        path: "services.omdb.apiKey",
        link: "https://www.omdbapi.com/apikey.aspx"
      },
      {
        name: "AniList",
        about: t("Scores and lists of anime. It works without a key.")
      }
    ]
  },
  {
    name: t("Lists"),
    about: t("Only needed for lists from these sites."),
    services: [
      {
        name: "TMDB",
        about: t("Charts and lists of The Movie Database."),
        path: "services.tmdb.apiKey",
        link: "https://www.themoviedb.org/settings/api",
        list: "tmdb"
      },
      {
        name: "Trakt",
        about: t("Charts, watchlists and lists of users."),
        path: "services.trakt.apiKey",
        key: t("Client ID"),
        link: "https://trakt.tv/oauth/applications",
        list: "trakt"
      }
    ]
  }
]

export const DataServices = (props: { draft: Draft }) => (
  <For each={groups}>
    {(group) => (
      <section class="flex flex-col gap-3" aria-label={group.name}>
        <div>
          <h2 class="font-medium">{group.name}</h2>
          <p class="text-sm text-muted-foreground">{group.about}</p>
        </div>
        <div class="grid gap-4 md:grid-cols-2 2xl:grid-cols-3">
          <For each={group.services}>
            {(service) => <Card draft={props.draft} service={service} />}
          </For>
        </div>
      </section>
    )}
  </For>
)

/** Card has the key of a service, and tests it. */
const Card = (props: { draft: Draft; service: Service }) => {
  const { name, path, key, link } = props.service
  const test = createTest({
    draft: props.draft,
    name,
    path: "services." + name.toLowerCase()
  })
  const done = () => test.result()
  const error = () => done()?.error || server(done()?.connection?.error ?? "")
  const set = () => !path || !!props.draft.get(path)
  return (
    <Section
      title={name}
      description={props.service.about}
      side={
        <Show
          when={done()}
          fallback={<State draft={props.draft} service={props.service} />}
        >
          <Badge variant={error() ? "destructive" : "success"}>
            {error() ? t("Not working") : t("Works")}
          </Badge>
        </Show>
      }
    >
      {path && (
        <>
          <SecretField
            draft={props.draft}
            path={path}
            label={key ?? t("API key")}
          />
          <a
            href={link}
            target="_blank"
            rel="noreferrer"
            class="inline-flex w-fit items-center gap-1.5 text-primary underline-offset-4 hover:underline [&_svg]:size-3.5"
          >
            {key ? t("Get a free client ID") : t("Get a free key")}
            <ExternalLink />
          </a>
        </>
      )}
      <TestButton
        test={test}
        label={t("Test")}
        of={name}
        disabled={!set()}
        error={error()}
        text={
          done()
            ? path
              ? t("It works, and accepts the key.")
              : t("It works.")
            : set()
              ? t("Makes one call, also before saving.")
              : t("Enter the key first.")
        }
      />
    </Section>
  )
}

const State = (props: { draft: Draft; service: Service }) => {
  const set = () => !!props.draft.get(props.service.path ?? "")
  const needed = () =>
    (!!props.service.unless && !props.draft.get(props.service.unless)) ||
    (!!props.service.list &&
      props.draft
        .lists()
        .some(
          (name) =>
            String(
              props.draft.get(`importer.lists.${name}.type`)
            ).toLowerCase() === props.service.list
        ))
  return (
    <Show
      when={props.service.path}
      fallback={<Badge variant="success">{t("Ready")}</Badge>}
    >
      <Badge variant={set() ? "success" : needed() ? "warning" : "muted"}>
        {set() ? t("Key set") : needed() ? t("Key missing") : t("Not used")}
      </Badge>
    </Show>
  )
}
