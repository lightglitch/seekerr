import { For } from "solid-js"

import { Badge } from "~/components/ui/badge"
import { manyOutcomes, outcomes } from "~/format"

const variants: Record<
  string,
  "success" | "info" | "destructive" | "warning" | "muted"
> = {
  added: "success",
  "would add": "info",
  failed: "destructive",
  "near miss": "warning",
  rejected: "muted"
}

export const Outcome = (props: { name: string; count?: number }) => (
  <Badge variant={variants[props.name] ?? "outline"}>
    {props.count}{" "}
    {((props.count ?? 1) === 1 ? outcomes : manyOutcomes)[props.name] ??
      props.name}
  </Badge>
)

export const Counts = (props: { counts: Record<string, number> }) => (
  <div class="flex flex-wrap gap-1">
    <For each={Object.keys(outcomes).filter((name) => props.counts[name])}>
      {(name) => <Outcome name={name} count={props.counts[name]} />}
    </For>
  </div>
)
