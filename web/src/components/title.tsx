import { Clapperboard, ExternalLink } from "@lucide/solid"
import { createMemo, createSignal, For, Show } from "solid-js"

import type { Item } from "~/api"
import { Outcome } from "~/components/outcome"
import { Badge } from "~/components/ui/badge"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle
} from "~/components/ui/dialog"
import { cn } from "~/lib/utils"
import { date, facts, links, picture, scores } from "~/format"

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

/** Scores can be brief, for tables. The full name is then in the tooltip. */
export const Scores = (props: { item: Item; brief?: boolean }) => (
  <ul class="flex flex-wrap gap-1.5" aria-label="Ratings">
    <For each={scores(props.item)}>
      {([site, score]) => (
        <li>
          <Badge variant="info" title={props.brief ? site : undefined}>
            <Show when={props.brief && short[site]} fallback={site}>
              <span aria-hidden="true">{short[site]}</span>
              <span class="sr-only">{site}</span>
            </Show>{" "}
            <span class="font-semibold">{score}</span>
          </Badge>
        </li>
      )}
    </For>
  </ul>
)

export const Links = (props: { item: Item }) => (
  <ul class="flex flex-wrap gap-x-4 gap-y-2" aria-label="More about this title">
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
                  {item().overview || "There is no synopsis."}
                </p>
                <Links item={item()} />
                <div class="flex flex-col gap-1.5 border-t pt-4 text-muted-foreground">
                  <span class="flex flex-wrap items-center gap-2">
                    <Outcome name={item().outcome} />
                    {item().reason}
                  </span>
                  <span>
                    From {item().list}, {date(item().started)}
                    {item().dryRun ? " (dry run)" : ""}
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
