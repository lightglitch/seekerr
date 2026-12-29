import { ExternalLink, ListVideo, Star } from "@lucide/solid"
import type { JSX } from "@solidjs/web"
import { createUniqueId, For, Show } from "solid-js"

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

const groups: {
  name: string
  icon: () => JSX.Element
  about: string
  services: Service[]
}[] = [
  {
    name: t("Ratings"),
    icon: () => <Star />,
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
        about: t("Scores and lists of anime.")
      }
    ]
  },
  {
    name: t("Lists"),
    icon: () => <ListVideo />,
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
      <Section title={group.name} icon={group.icon()} description={group.about}>
        <div class="-my-5 divide-y">
          <For each={group.services}>
            {(service) => <Row draft={props.draft} service={service} />}
          </For>
        </div>
      </Section>
    )}
  </For>
)

/** Row has the key of a service, and tests it. */
const Row = (props: { draft: Draft; service: Service }) => {
  const { name, about, path, key, link } = props.service
  const id = createUniqueId()
  const test = createTest({
    draft: props.draft,
    name,
    path: "services." + name.toLowerCase()
  })
  const error = () => {
    const result = test.result()
    return result?.error || server(result?.connection?.error ?? "")
  }
  const set = () => !path || !!props.draft.get(path)
  const button = () => (
    <TestButton test={test} label={t("Test")} of={name} disabled={!set()} />
  )
  return (
    <div
      role="region"
      aria-labelledby={id}
      class="grid gap-x-10 gap-y-3 py-5 lg:grid-cols-2"
    >
      <div class="flex flex-col gap-1">
        <div class="flex items-center gap-2.5">
          <h3 id={id} class="font-medium">
            {name}
          </h3>
          <span role="status">
            <State
              draft={props.draft}
              service={props.service}
              testing={test.testing()}
              tested={!!test.result()}
              failed={!!error()}
            />
          </span>
        </div>
        <p class="max-w-prose text-sm text-muted-foreground">{about}</p>
      </div>
      <div class="flex flex-col gap-2">
        <Show
          when={path}
          fallback={
            <div class="flex items-center justify-between gap-3">
              <span class="text-sm text-muted-foreground">
                {t("Needs no key")}
              </span>
              {button()}
            </div>
          }
        >
          <SecretField
            draft={props.draft}
            path={path!}
            label={key ?? t("API key")}
            service={name}
            side={
              <Show when={!set() || error()}>
                <a
                  href={link}
                  target="_blank"
                  rel="noreferrer"
                  class="inline-flex items-center gap-1.5 text-sm text-primary underline-offset-4 hover:underline [&_svg]:size-3.5"
                >
                  {key ? t("Get a free client ID") : t("Get a free key")}
                  <ExternalLink />
                </a>
              </Show>
            }
            action={button()}
          />
        </Show>
        <Show when={error()}>
          <p role="alert" class="break-words text-sm text-destructive">
            {error()}
          </p>
        </Show>
      </div>
    </div>
  )
}

/** State is the only place that tells how a service is. */
const State = (props: {
  draft: Draft
  service: Service
  testing: boolean
  tested: boolean
  failed: boolean
}) => {
  const set = () => !!props.draft.get(props.service.path ?? "")
  const needed = () =>
    (!!props.service.unless && !props.draft.get(props.service.unless)) ||
    (!!props.service.list &&
      props.draft
        .lists()
        .some(
          (name) =>
            props.draft.get(`importer.lists.${name}.enabled`) !== false &&
            String(
              props.draft.get(`importer.lists.${name}.type`)
            ).toLowerCase() === props.service.list
        ))
  const state = (): [
    variant: "success" | "destructive" | "warning" | "muted",
    text: string
  ] => {
    if (props.testing) return ["muted", t("Testing…")]
    if (props.failed) return ["destructive", t("Not working")]
    if (props.tested) return ["success", t("Works")]
    if (!props.service.path) return ["muted", t("Ready")]
    if (set()) return ["muted", t("Key set")]
    return needed() ? ["warning", t("Key missing")] : ["muted", t("Not used")]
  }
  return <Badge variant={state()[0]}>{state()[1]}</Badge>
}
