import { createEffect, For } from "solid-js"
import pages from "virtual:docs"

/** DocsPage shows the Markdown files of the docs folder, which are part of the build. */
const DocsPage = (props: { address: { part: string } }) => {
  const page = () =>
    pages.find((page) => page.name === props.address.part) ?? pages[0]!
  createEffect(
    () => props.address,
    () => {
      // The headings have their address as their ID.
      const id = decodeURIComponent(location.hash.slice(1))
      document.getElementById(id)?.scrollIntoView()
    }
  )
  return (
    <div class="grid grid-cols-1 items-start gap-6 lg:grid-cols-[13rem_minmax(0,1fr)]">
      <nav
        aria-label="Documentation"
        class="flex flex-wrap gap-1 text-sm lg:sticky lg:top-24 lg:flex-col"
      >
        <For each={pages}>
          {(entry) => (
            <a
              href={"#docs" + (entry.name && "/" + entry.name)}
              aria-current={entry === page() ? "page" : undefined}
              class="rounded-md px-3 py-1.5 text-muted-foreground outline-none hover:bg-accent hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring aria-[current=page]:bg-accent aria-[current=page]:font-medium aria-[current=page]:text-foreground pointer-coarse:py-2.5"
            >
              {entry.title}
            </a>
          )}
        </For>
      </nav>
      <article
        class="docs min-w-0 rounded-xl border bg-card p-4 sm:p-8"
        innerHTML={page().html}
      />
    </div>
  )
}

export default DocsPage
