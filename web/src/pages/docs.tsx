import { createEffect, createSignal, For, onSettled, Show } from "solid-js"

import { t } from "~/i18n"
import { pages } from "~/pages/docs-pages"
import { reloadOnce } from "~/part"

type Page = (typeof pages)[number]

/** Contents has links to the headings of a page. */
const Contents = (props: { page: Page; current: string }) => (
  <ul class="border-l text-sm">
    <For each={props.page.headings}>
      {(heading) => (
        <li>
          <a
            href={"#" + heading.id}
            aria-current={heading.id === props.current ? "location" : undefined}
            class={[
              "-ml-px block border-l-2 border-transparent py-1 pr-2 text-muted-foreground outline-none hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring aria-[current=location]:border-primary aria-[current=location]:font-medium aria-[current=location]:text-primary pointer-coarse:py-2.5",
              heading.sub ? "pl-6" : "pl-3"
            ]}
            innerHTML={heading.title}
          />
        </li>
      )}
    </For>
  </ul>
)

/** reading finds the heading of the part that is at the top of the window. */
function reading(page: Page) {
  const known = page.headings.map(({ id }) => id)
  const top = (id: string) =>
    document.getElementById(id)?.getBoundingClientRect().top ?? Infinity
  const end = innerHeight + scrollY >= document.body.scrollHeight - 2
  if (end && scrollY > 0) {
    // The last parts can be too short to reach the top.
    const wanted = decodeURIComponent(location.hash.slice(1))
    if (known.includes(wanted) && top(wanted) >= 0) return wanted
    return known.at(-1) ?? ""
  }
  return known.findLast((id) => top(id) < 110) ?? ""
}

/** Pictures have other names after an update of Seekerr, and this page still has the old ones. */
const missing = async (event: Event) => {
  const picture = event.target
  if (!(picture instanceof HTMLImageElement) || !picture.closest(".docs"))
    return
  // Without an answer, there would be nothing to load.
  const answer = await fetch("/", { method: "HEAD" }).catch(() => null)
  if (answer?.ok) reloadOnce()
}

/** DocsPage shows the Markdown files of the docs folder, which are part of the build. */
const DocsPage = (props: { address: { part: string } }) => {
  const page = () =>
    pages.find((page) => page.name === props.address.part) ?? pages[0]!
  const [current, setCurrent] = createSignal("")
  const follow = () => setCurrent(reading(page()))
  createEffect(
    () => props.address,
    () => {
      // The headings have their address as their ID.
      const id = decodeURIComponent(location.hash.slice(1))
      document.getElementById(id)?.scrollIntoView()
      follow()
    }
  )
  onSettled(() => {
    addEventListener("scroll", follow, { passive: true })
    addEventListener("error", missing, true) // it does not bubble
    return () => {
      removeEventListener("scroll", follow)
      removeEventListener("error", missing, true)
    }
  })
  return (
    <div class="grid grid-cols-1 items-start gap-6 lg:grid-cols-[13rem_minmax(0,1fr)] min-[88rem]:grid-cols-[13rem_minmax(0,1fr)_13rem]">
      <nav
        aria-label={t("Documentation")}
        class="flex flex-wrap gap-1 text-sm lg:sticky lg:top-24 lg:flex-col"
      >
        <For each={pages}>
          {(entry) => (
            <a
              href={"#docs" + (entry.name && "/" + entry.name)}
              aria-current={entry === page() ? "page" : undefined}
              class="rounded-md px-3 py-1.5 text-muted-foreground outline-none hover:bg-accent hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring aria-[current=page]:bg-accent aria-[current=page]:font-medium aria-[current=page]:text-foreground pointer-coarse:py-2.5"
            >
              {entry.name ? entry.title : t("Overview")}
            </a>
          )}
        </For>
      </nav>
      <div class="flex min-w-0 flex-col gap-4">
        <Show when={page().headings.length > 1}>
          <details class="rounded-xl border bg-card px-4 py-3 min-[88rem]:hidden">
            <summary class="cursor-pointer text-sm font-medium">
              {t("On this page")}
            </summary>
            <nav aria-label={t("On this page")} class="mt-3">
              <Contents page={page()} current={current()} />
            </nav>
          </details>
        </Show>
        <article
          class="docs min-w-0 rounded-xl border bg-card p-4 sm:p-8"
          innerHTML={page().html}
        />
      </div>
      <Show when={page().headings.length > 1}>
        <nav
          aria-label={t("On this page")}
          class="sticky top-24 hidden max-h-[calc(100vh-8rem)] overflow-y-auto min-[88rem]:block"
        >
          <p class="mb-2 text-sm font-medium">{t("On this page")}</p>
          <Contents page={page()} current={current()} />
        </nav>
      </Show>
    </div>
  )
}

export default DocsPage
