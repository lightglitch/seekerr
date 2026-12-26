import { For } from "solid-js"

import { Badge } from "~/components/ui/badge"
import { outcomes } from "~/format"

const variants: Record<string, "default" | "destructive" | "outline"> = {
  added: "default",
  "would add": "default",
  failed: "destructive"
}

export const Outcome = (props: { name: string; count?: number }) => (
  <Badge variant={variants[props.name] ?? "outline"}>
    {props.count} {outcomes[props.name] ?? props.name}
  </Badge>
)

export const Counts = (props: { counts: Record<string, number> }) => (
  <div class="flex flex-wrap gap-1">
    <For each={Object.keys(outcomes).filter((name) => props.counts[name])}>
      {(name) => <Outcome name={name} count={props.counts[name]} />}
    </For>
  </div>
)
