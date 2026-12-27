import { CircleCheck, TriangleAlert } from "@lucide/solid"
import { onSettled, Show } from "solid-js"

import { Confirm } from "~/components/confirm"
import { titleOf } from "~/components/navigation"
import { Alert, AlertDescription } from "~/components/ui/alert"
import { Button } from "~/components/ui/button"
import type { Draft } from "~/draft"
import { t } from "~/i18n"

/** SaveBar is on every page while there are changes that are not saved, and tells when they are. */
export const SaveBar = (props: { draft: Draft }) => {
  onSettled(() => {
    const warn = (e: BeforeUnloadEvent) => {
      if (props.draft.count()) e.preventDefault()
    }
    addEventListener("beforeunload", warn)
    return () => removeEventListener("beforeunload", warn)
  })
  const discard = () => {
    props.draft.discard()
    void props.draft.load()
    return ""
  }
  return (
    <div class="sticky bottom-0 z-10">
      <p role="status">
        <Show when={props.draft.notice()}>
          <span class="flex items-center gap-2 border-t-2 border-success bg-card px-4 py-3 text-sm shadow-lg sm:px-6 [&_svg]:size-4 [&_svg]:shrink-0 [&_svg]:text-success">
            <CircleCheck />
            {props.draft.notice()}
          </span>
        </Show>
      </p>
      <Show when={props.draft.count() || props.draft.problem()}>
        <section
          aria-label={t("Changes that are not saved")}
          class="flex flex-col gap-2 border-t-2 border-warning bg-[color-mix(in_oklab,var(--warning)_10%,var(--card))] px-4 py-3 shadow-lg sm:px-6"
        >
          <Show when={props.draft.problem()}>
            <Alert variant="destructive">
              <AlertDescription class="whitespace-pre-wrap">
                {props.draft.problem()}
              </AlertDescription>
            </Alert>
          </Show>
          <div class="flex flex-wrap items-center justify-between gap-x-4 gap-y-2">
            <p
              class="flex items-center gap-2.5 text-sm [&_svg]:size-5 [&_svg]:shrink-0 [&_svg]:text-warning"
              aria-live="polite"
            >
              <Show when={props.draft.count()}>
                <TriangleAlert />
                <span>
                  <strong class="font-medium">
                    {props.draft.count() === 1
                      ? t("1 change is not saved")
                      : t("{count} changes are not saved", {
                          count: props.draft.count()
                        })}
                  </strong>
                  <span class="block">
                    {t("In {pages}", {
                      pages: props.draft.pages().map(titleOf).join(", ")
                    })}
                  </span>
                </span>
              </Show>
            </p>
            <div class="flex gap-2">
              <Show
                when={props.draft.count()}
                fallback={
                  <Button
                    variant="outline"
                    disabled={props.draft.busy()}
                    onClick={discard}
                  >
                    {t("Discard")}
                  </Button>
                }
              >
                <Confirm
                  trigger={(part) => (
                    <Button
                      {...part}
                      variant="outline"
                      disabled={props.draft.busy()}
                    >
                      {t("Discard")}
                    </Button>
                  )}
                  title={t("Discard what is not saved?")}
                  action={t("Discard")}
                  onConfirm={discard}
                >
                  {t("The settings go back to the ones in the file.")}
                </Confirm>
              </Show>
              <Button
                disabled={props.draft.busy() || !props.draft.count()}
                onClick={() => void props.draft.save()}
              >
                {t("Save")}
              </Button>
            </div>
          </div>
        </section>
      </Show>
    </div>
  )
}
