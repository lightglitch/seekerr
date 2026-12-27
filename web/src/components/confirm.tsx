import type { JSX } from "@solidjs/web"
import { createSignal, Show } from "solid-js"

import {
  AlertDialog,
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

/** Confirm asks before something gets lost. It stays open when that did not work. */
export const Confirm = (props: {
  /** The button that opens the question. */
  trigger: (part: any) => JSX.Element
  title: string
  /** What happens, and when. */
  children: JSX.Element
  action: string
  /** The result is what went wrong, or empty. */
  onConfirm: () => string | Promise<string>
}) => {
  const [open, setOpen] = createSignal(false)
  const [busy, setBusy] = createSignal(false)
  const [problem, setProblem] = createSignal("")
  const confirm = async () => {
    setBusy(true)
    setProblem("")
    const found = await props.onConfirm()
    setProblem(found)
    setBusy(false)
    if (!found) setOpen(false)
  }
  return (
    <AlertDialog
      open={open()}
      onOpenChange={(now: boolean) => {
        setProblem("")
        setOpen(now)
      }}
    >
      <AlertDialogTrigger render={props.trigger} />
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>{props.title}</AlertDialogTitle>
          <AlertDialogDescription>{props.children}</AlertDialogDescription>
          <Show when={problem()}>
            <p
              role="alert"
              class="text-sm break-words whitespace-pre-wrap text-destructive"
            >
              {problem()}
            </p>
          </Show>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel>{t("Cancel")}</AlertDialogCancel>
          <Button
            variant="destructive"
            disabled={busy()}
            onClick={() => void confirm()}
          >
            {props.action}
          </Button>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  )
}
