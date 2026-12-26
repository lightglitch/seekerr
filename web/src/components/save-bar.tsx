import { onSettled, Show } from "solid-js"

import { Alert, AlertDescription } from "~/components/ui/alert"
import { Button } from "~/components/ui/button"
import type { Draft } from "~/draft"

/** SaveBar is on every page while there are changes that are not saved. */
export const SaveBar = (props: { draft: Draft }) => {
  onSettled(() => {
    const warn = (e: BeforeUnloadEvent) => {
      if (props.draft.count()) e.preventDefault()
    }
    addEventListener("beforeunload", warn)
    return () => removeEventListener("beforeunload", warn)
  })
  return (
    <Show when={props.draft.count() || props.draft.problem()}>
      <div class="sticky bottom-0 z-10 flex flex-col gap-2 border-t bg-card px-4 py-3 shadow-lg sm:px-6">
        <Show when={props.draft.problem()}>
          <Alert variant="destructive">
            <AlertDescription class="whitespace-pre-wrap">
              {props.draft.problem()}
            </AlertDescription>
          </Alert>
        </Show>
        <div class="flex items-center gap-2">
          <Button
            disabled={props.draft.busy() || !props.draft.count()}
            onClick={() => void props.draft.save()}
          >
            Save
          </Button>
          <Button
            variant="outline"
            disabled={props.draft.busy()}
            onClick={() => {
              props.draft.discard()
              void props.draft.load()
            }}
          >
            Discard
          </Button>
          <span class="text-sm text-muted-foreground" aria-live="polite">
            {props.draft.count() === 1
              ? "1 change"
              : `${props.draft.count()} changes`}
          </span>
        </div>
      </div>
    </Show>
  )
}
