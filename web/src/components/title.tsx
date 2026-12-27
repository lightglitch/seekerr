import {
  ArrowDown,
  Check,
  Clapperboard,
  ExternalLink,
  Plus
} from "@lucide/solid"
import {
  createContext,
  createMemo,
  createSignal,
  For,
  Show,
  useContext
} from "solid-js"

import { api, message, type Item, type List } from "~/api"
import { Outcome } from "~/components/outcome"
import { Badge } from "~/components/ui/badge"
import { Button } from "~/components/ui/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle
} from "~/components/ui/dialog"
import { cn } from "~/lib/utils"
import { date, facts, links, picture, scores, type Score } from "~/format"
import { rich, t } from "~/i18n"
import { server } from "~/server"

/** Poster shows a picture, or a drawing when there is none or it does not load. */
export const Poster = (props: {
  item: Item
  /** The width in pixels that is good enough. */
  size: 154 | 342
  class?: string
}) => {
  const [broken, setBroken] = createSignal("")
  const source = () => picture(props.item.poster, props.size)
  return (
    <span
      class={cn(
        "flex aspect-2/3 shrink-0 items-center justify-center overflow-hidden rounded-md bg-muted text-muted-foreground",
        props.class
      )}
    >
      <Show
        when={source() && broken() !== source()}
        fallback={<Clapperboard class="size-1/3" aria-hidden="true" />}
      >
        <img
          src={source()}
          alt=""
          loading="lazy"
          class="size-full object-cover"
          onError={() => setBroken(source())}
        />
      </Show>
    </span>
  )
}

const short: Record<string, string> = {
  "Rotten Tomatoes": "RT",
  Metacritic: "MC",
  Letterboxd: "LB"
}

/** Lists has the configured lists, for the minimum scores of their filters. */
export const Lists = createContext<() => List[]>(() => [])

/**
 * Scores are green or red when the filter of the list has a minimum for them. They can be brief,
 * for tables. The full name is then in the tooltip.
 */
export const Scores = (props: { item: Item; brief?: boolean }) => {
  const lists = useContext(Lists)
  const minimums = () =>
    lists().find((list) => list.name === props.item.list)?.minimums[
      props.item.type
    ]
  const about = (score: Score) =>
    !score.minimum
      ? t("no minimum")
      : score.low
        ? t("below the minimum of {score}", { score: score.minimum })
        : t("reaches the minimum of {score}", { score: score.minimum })
  return (
    <ul class="flex flex-wrap gap-1.5" aria-label={t("Ratings")}>
      <For each={scores(props.item, minimums())}>
        {(score) => (
          <li>
            <Badge
              variant={
                !score.minimum ? "muted" : score.low ? "destructive" : "success"
              }
              title={`${score.site}, ${about(score)}`}
            >
              <Show
                when={props.brief && short[score.site]}
                fallback={score.site}
              >
                <span aria-hidden="true">{short[score.site]}</span>
                <span class="sr-only">{score.site}</span>
              </Show>{" "}
              <span class="font-semibold">{score.text}</span>
              <Show when={score.low}>
                <ArrowDown aria-hidden="true" />
              </Show>
              <Show when={score.minimum}>
                <span class="sr-only">, {about(score)}</span>
              </Show>
            </Badge>
          </li>
        )}
      </For>
    </ul>
  )
}

/** Refresh asks for the status again, after something changed. */
export const Refresh = createContext<() => void>(() => {})

/** AddButton adds a near miss after all. */
export const AddButton = (props: { item: Item; brief?: boolean }) => {
  const refresh = useContext(Refresh)
  const library = () => (props.item.type === "movie" ? "Radarr" : "Sonarr")
  const [busy, setBusy] = createSignal(false)
  // The dialog shows one title after another, so it matters which one this is about.
  const [answer, setAnswer] = createSignal({ id: 0, done: "", problem: "" })
  const now = () =>
    answer().id === props.item.id ? answer() : { done: "", problem: "" }
  const done = () =>
    now().done ||
    (props.item.inLibrary && t("In {service}", { service: library() }))

  const add = async () => {
    const { id } = props.item
    const name = library()
    setBusy(true)
    setAnswer({ id, done: "", problem: "" })
    try {
      const { outcome, reason } = await api.add(id)
      const problems: Record<string, string> = {
        excluded: t("It is in the exclusions of {service}.", {
          service: name
        })
      }
      if (outcome === "added") {
        setAnswer({
          id,
          done: t("Added to {service}", { service: name }),
          problem: ""
        })
      } else if (outcome === "existing") {
        setAnswer({
          id,
          done: t("Already in {service}", { service: name }),
          problem: ""
        })
      } else {
        const problem =
          problems[outcome] ?? (server(reason) || t("It was not added."))
        setAnswer({ id, done: "", problem })
      }
      refresh()
    } catch (error) {
      setAnswer({ id, done: "", problem: message(error) })
    }
    setBusy(false)
  }

  return (
    <Show when={props.item.outcome === "near miss"}>
      <span role="status" class="inline-flex flex-wrap items-center gap-2">
        <Show
          when={done()}
          fallback={
            <Button
              size="sm"
              variant={props.brief ? "outline" : "default"}
              disabled={busy()}
              aria-label={t("Add {title} to {service}", {
                title: props.item.title,
                service: library()
              })}
              onClick={() => void add()}
            >
              <Plus />
              {busy()
                ? t("Adding…")
                : props.brief
                  ? t("Add")
                  : t("Add to {service}", { service: library() })}
            </Button>
          }
        >
          {(text) => (
            <Badge variant="success">
              <Check aria-hidden="true" />
              {text()}
            </Badge>
          )}
        </Show>
        <Show when={now().problem}>
          <span class="whitespace-normal text-destructive">
            {now().problem}
          </span>
        </Show>
      </span>
    </Show>
  )
}

/** ListName links to the settings of a list, if it still exists. */
export const ListName = (props: { name: string }) => {
  const lists = useContext(Lists)
  return (
    <Show
      when={lists().some((list) => list.name === props.name)}
      fallback={props.name}
    >
      <a
        href={"#lists/" + encodeURIComponent(props.name)}
        class="text-primary underline-offset-4 hover:underline"
      >
        {props.name}
      </a>
    </Show>
  )
}

export const Links = (props: { item: Item }) => (
  <ul
    class="flex flex-wrap gap-x-4 gap-y-2"
    aria-label={t("More about this title")}
  >
    <For each={links(props.item)}>
      {([site, address]) => (
        <li>
          <a
            href={address}
            target="_blank"
            rel="noreferrer"
            class="inline-flex items-center gap-1 text-primary underline-offset-4 hover:underline pointer-coarse:py-2 [&_svg]:size-3.5"
          >
            {site}
            <ExternalLink aria-hidden="true" />
          </a>
        </li>
      )}
    </For>
  </ul>
)

/** TitleDialog has everything that is known about an item. */
export const TitleDialog = (props: { item?: Item; onClose: () => void }) => {
  // The last one stays while the dialog fades out.
  const shown = createMemo<Item | undefined>((last) => props.item ?? last)
  return (
    <Dialog
      open={!!props.item}
      onOpenChange={(open: boolean) => {
        if (!open) props.onClose()
      }}
    >
      <DialogContent class="max-h-[90svh] overflow-y-auto sm:max-w-2xl">
        <Show when={shown()}>
          {(item) => (
            <div class="flex gap-4 sm:gap-6">
              <Poster
                item={item()}
                size={342}
                class="w-24 self-start sm:w-48"
              />
              <div class="flex min-w-0 flex-1 flex-col gap-4">
                <DialogHeader class="pr-8">
                  <DialogTitle class="text-xl leading-tight">
                    {item().title}{" "}
                    <span class="font-normal text-muted-foreground">
                      {item().year || ""}
                    </span>
                  </DialogTitle>
                  <DialogDescription>{facts(item())}</DialogDescription>
                </DialogHeader>
                <Scores item={item()} />
                <p class="leading-relaxed">
                  {item().overview || t("There is no synopsis.")}
                </p>
                <Links item={item()} />
                <div class="flex flex-col gap-1.5 border-t pt-4 text-muted-foreground">
                  <span class="flex flex-wrap items-center gap-2">
                    <Outcome name={item().outcome} />
                    {server(item().reason)}
                  </span>
                  <AddButton item={item()} />
                  <span>
                    {rich("From {list}, {date}", {
                      list: <ListName name={item().list} />,
                      date: date(item().started)
                    })}
                    {item().dryRun ? ` (${t("dry run")})` : ""}
                  </span>
                </div>
              </div>
            </div>
          )}
        </Show>
      </DialogContent>
    </Dialog>
  )
}
