import { Show } from "solid-js"

import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogTrigger
} from "~/components/ui/alert-dialog"
import { Button } from "~/components/ui/button"
import { t } from "~/i18n"

/** ImportButtons start a dry run or, after a question, an import. */
export const ImportButtons = (props: {
  list?: string
  disabled: boolean
  onStart: (list: string, dryRun: boolean) => void
}) => {
  const of = () => ({ list: props.list ?? "" })
  return (
    <div class="flex shrink-0 gap-2">
      <Button
        variant="outline"
        size={props.list ? "sm" : "default"}
        disabled={props.disabled}
        aria-label={
          props.list
            ? t("Dry run of the list {list}", of())
            : t("Dry run of all lists")
        }
        onClick={() => props.onStart(props.list ?? "", true)}
      >
        {t("Dry run")}
      </Button>
      <AlertDialog>
        <AlertDialogTrigger
          render={(part) => (
            <Button
              {...part}
              variant={props.list ? "outline" : "default"}
              size={props.list ? "sm" : "default"}
              disabled={props.disabled}
              aria-label={
                props.list
                  ? t("Import the list {list} now", of())
                  : t("Import all lists now")
              }
            >
              <Show
                when={props.list}
                fallback={
                  <>
                    <span class="sm:hidden">{t("Import|do it")}</span>
                    <span class="max-sm:hidden">{t("Import now")}</span>
                  </>
                }
              >
                {t("Import|do it")}
              </Show>
            </Button>
          )}
        />
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>
              {props.list
                ? t("Import the list {list} now?", of())
                : t("Import all lists now?")}
            </AlertDialogTitle>
            <AlertDialogDescription>
              {t(
                "What passes your filters is added to Radarr and Sonarr. A dry run shows it first, without changing anything."
              )}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>{t("Cancel")}</AlertDialogCancel>
            <AlertDialogAction
              onClick={() => props.onStart(props.list ?? "", false)}
            >
              {t("Import|do it")}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
}
