import { Sparkles } from "@lucide/solid"
import { createDeferred, createSignal, For, Show } from "solid-js"

import { api, type Item, type Run } from "~/api"
import { Links, Poster, Scores, TitleDialog } from "~/components/title"
import { Badge } from "~/components/ui/badge"
import { Button } from "~/components/ui/button"
import { ago, facts, picture } from "~/format"
import { t } from "~/i18n"

/** best is the title with the highest IMDb rating, and the newest one of those. */
const best = (items: Item[]) =>
  items.reduce<Item | undefined>(
    (top, item) =>
      top && (top.ratings.Imdb ?? 0) >= (item.ratings.Imdb ?? 0) ? top : item,
    undefined
  )

/** Latest shows what was added lately, and highlights the best one. */
export const Latest = (props: { runs: Run[] }) => {
  const [open, setOpen] = createSignal<Item>()
  const items = createDeferred(async () => {
    void props.runs // a new import can have new titles
    const found = await api.items({
      type: "",
      run: 0,
      list: "",
      outcome: "added",
      text: "",
      limit: 13,
      offset: 0
    })
    return found.items
  })
  const top = () => best(items())
  return (
    <Show when={top()}>
      {(item) => (
        <section
          class="grid gap-6 xl:grid-cols-2"
          aria-label={t("Latest added")}
        >
          <Highlight item={item()} onOpen={() => setOpen(item())} />
          <Show when={items().length > 1}>
            <div class="flex min-w-0 flex-col gap-3">
              <h2 class="text-base font-medium">{t("Latest added")}</h2>
              <ul class="flex snap-x gap-3 overflow-x-auto p-1 pb-3 sm:grid sm:grid-cols-[repeat(auto-fill,minmax(7rem,1fr))] sm:overflow-visible sm:pb-1">
                <For each={items().filter((other) => other !== item())}>
                  {(other) => (
                    <li class="w-28 shrink-0 snap-start sm:w-auto">
                      <button
                        type="button"
                        class="group flex w-full flex-col gap-1.5 rounded-md text-left text-sm outline-none focus-visible:ring-2 focus-visible:ring-ring"
                        aria-label={t("About {title}", { title: other.title })}
                        onClick={() => setOpen(other)}
                      >
                        <Poster
                          item={other}
                          size={342}
                          class="w-full ring-1 ring-foreground/10 transition group-hover:ring-2 group-hover:ring-primary"
                        />
                        <span class="w-full truncate font-medium">
                          {other.title}
                        </span>
                        <span class="text-xs text-muted-foreground">
                          {ago(other.started)}
                        </span>
                      </button>
                    </li>
                  )}
                </For>
              </ul>
            </div>
          </Show>
          <TitleDialog item={open()} onClose={() => setOpen(undefined)} />
        </section>
      )}
    </Show>
  )
}

const Highlight = (props: { item: Item; onOpen: () => void }) => (
  <article class="relative isolate flex gap-4 self-start overflow-hidden rounded-xl border bg-card p-4 text-sm sm:gap-6 sm:p-6">
    <Show when={picture(props.item.poster, 154)}>
      {(source) => (
        <img
          src={source()}
          alt=""
          class="absolute inset-0 -z-10 size-full scale-125 object-cover opacity-15 blur-2xl"
        />
      )}
    </Show>
    <Poster
      item={props.item}
      size={342}
      class="w-28 self-start shadow-lg sm:w-44"
    />
    <div class="flex min-w-0 flex-1 flex-col items-start gap-3">
      <Badge>
        <Sparkles />
        {t("Best of the latest")}
      </Badge>
      <div>
        <h2 class="text-xl leading-tight font-semibold sm:text-2xl">
          {props.item.title}{" "}
          <span class="font-normal text-muted-foreground">
            {props.item.year || ""}
          </span>
        </h2>
        <p class="mt-1 text-muted-foreground">{facts(props.item)}</p>
      </div>
      <Scores item={props.item} />
      <p class="line-clamp-4 leading-relaxed">{props.item.overview}</p>
      <Links item={props.item} />
      <Button variant="outline" onClick={() => props.onOpen()}>
        {t("Details")}
      </Button>
    </div>
  </article>
)
