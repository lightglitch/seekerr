import type { JSX } from "@solidjs/web"
import { createUniqueId, For, Show } from "solid-js"

import {
  Card,
  CardAction,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle
} from "~/components/ui/card"

/** Section is a card with settings that belong together. */
export const Section = (props: {
  title: string
  icon?: JSX.Element
  description?: JSX.Element
  /** What is at the right of the title, such as the state. */
  side?: JSX.Element
  class?: string
  children?: JSX.Element
}) => {
  const id = createUniqueId()
  return (
    <Card class={props.class} role="region" aria-labelledby={id}>
      <CardHeader class={props.children ? "border-b" : undefined}>
        <CardTitle class="flex items-center gap-2 [&_svg]:size-4 [&_svg]:text-primary">
          {props.icon}
          <h2 id={id}>{props.title}</h2>
        </CardTitle>
        <Show when={props.description}>
          <CardDescription class="max-w-prose">
            {props.description}
          </CardDescription>
        </Show>
        <Show when={props.side}>
          <CardAction>{props.side}</CardAction>
        </Show>
      </CardHeader>
      <Show when={props.children}>
        <CardContent class="flex flex-col gap-6">{props.children}</CardContent>
      </Show>
    </Card>
  )
}

/** Group divides a section that has settings of different kinds. */
export const Group = (props: { title: string; children: JSX.Element }) => (
  <fieldset class="rounded-lg border bg-background/60 p-4">
    <legend class="-ml-1 px-1 text-sm font-medium text-primary">
      {props.title}
    </legend>
    {props.children}
  </fieldset>
)

export const Grid = (props: { children: JSX.Element }) => (
  <div class="grid gap-x-6 gap-y-5 md:grid-cols-2">{props.children}</div>
)

/** Numbers is a grid for short fields, with as many columns as fit. */
export const Numbers = (props: { children: JSX.Element }) => (
  <div class="grid grid-cols-2 gap-x-4 gap-y-5 md:grid-cols-[repeat(auto-fill,minmax(11rem,1fr))]">
    {props.children}
  </div>
)

/** Parts switches between parts of a page, which have their own addresses. */
export const Parts = (props: {
  label: string
  now: string
  parts: Record<string, string>
}) => (
  <nav
    aria-label={props.label}
    class="flex w-full gap-1 rounded-lg border bg-card p-1 sm:w-fit"
  >
    <For each={Object.entries(props.parts)}>
      {([address, name]) => (
        <a
          href={"#" + address}
          aria-current={props.now === address ? "page" : undefined}
          class="flex-1 rounded-md px-6 py-1.5 text-center text-sm font-medium text-muted-foreground outline-none hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring aria-[current=page]:bg-primary aria-[current=page]:text-primary-foreground"
        >
          {name}
        </a>
      )}
    </For>
  </nav>
)
