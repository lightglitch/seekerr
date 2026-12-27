import { type ComponentProps } from "@solidjs/web"
import * as ProgressPrimitive from "@ui-sdk/solid/progress"
import { omit } from "solid-js"

import { cn } from "~/lib/utils"
type ProgressProps = Omit<
  ComponentProps<typeof ProgressPrimitive.Progress>,
  "class"
> & {
  class?: string
}
const Progress = (props: ProgressProps) => {
  const others = omit(props, "class", "children")
  return (
    <ProgressPrimitive.Progress class={cn("w-full", props.class)} {...others}>
      {props.children}
      <ProgressPrimitive.ProgressTrack
        class={cn("h-1 rounded-full bg-muted h-1 rounded-full bg-muted relative overflow-hidden")}
      >
        <ProgressPrimitive.ProgressIndicator
          class={cn(
            "bg-primary h-full w-(--progress-value) transition-all"
          )}
        />
      </ProgressPrimitive.ProgressTrack>
    </ProgressPrimitive.Progress>
  )
}
type ProgressLabelProps = Omit<
  ComponentProps<typeof ProgressPrimitive.ProgressLabel>,
  "class"
> & {
  class?: string
}
const ProgressLabel = (props: ProgressLabelProps) => (
  <ProgressPrimitive.ProgressLabel
    {...props}
    class={cn("text-sm font-medium", props.class)}
  />
)
type ProgressValueProps = Omit<
  ComponentProps<typeof ProgressPrimitive.ProgressValue>,
  "class"
> & {
  class?: string
}
const ProgressValue = (props: ProgressValueProps) => (
  <ProgressPrimitive.ProgressValue
    {...props}
    class={cn("ml-auto text-sm text-muted-foreground tabular-nums", props.class)}
  />
)
export {
  Progress,
  ProgressLabel,
  ProgressValue,
  type ProgressLabelProps,
  type ProgressProps,
  type ProgressValueProps
}
