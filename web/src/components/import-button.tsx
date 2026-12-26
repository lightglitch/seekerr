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

/** ImportButtons start a dry run or, after a question, an import. */
export const ImportButtons = (props: {
  list?: string
  disabled: boolean
  onStart: (list: string, dryRun: boolean) => void
}) => {
  const what = () => (props.list ? `the list ${props.list}` : "all lists")
  return (
    <div class="flex shrink-0 gap-2">
      <Button
        variant="outline"
        size={props.list ? "sm" : "default"}
        disabled={props.disabled}
        aria-label={`Dry run of ${what()}`}
        onClick={() => props.onStart(props.list ?? "", true)}
      >
        Dry run
      </Button>
      <AlertDialog>
        <AlertDialogTrigger
          render={(part) => (
            <Button
              {...part}
              variant={props.list ? "outline" : "default"}
              size={props.list ? "sm" : "default"}
              disabled={props.disabled}
              aria-label={`Import ${what()} now`}
            >
              <Show
                when={props.list}
                fallback={
                  <>
                    <span class="sm:hidden">Import</span>
                    <span class="max-sm:hidden">Import now</span>
                  </>
                }
              >
                Import
              </Show>
            </Button>
          )}
        />
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Import {what()} now?</AlertDialogTitle>
            <AlertDialogDescription>
              What passes your filters is added to Radarr and Sonarr. A dry run
              shows it first, without changing anything.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancel</AlertDialogCancel>
            <AlertDialogAction
              onClick={() => props.onStart(props.list ?? "", false)}
            >
              Import
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
}
