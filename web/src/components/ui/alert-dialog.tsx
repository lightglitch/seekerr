import { type ComponentProps } from "@solidjs/web"
import * as AlertDialogPrimitive from "@ui-sdk/solid/alert-dialog"
import { omit, type Component } from "solid-js"

import { cn } from "~/lib/utils"
import { Button, type ButtonProps } from "~/components/ui/button"
type AlertDialogProps = ComponentProps<typeof AlertDialogPrimitive.AlertDialog>
const AlertDialog: Component<AlertDialogProps> = (props) => (
  <AlertDialogPrimitive.AlertDialog {...props} />
)
type AlertDialogTriggerProps = Omit<
  ComponentProps<typeof AlertDialogPrimitive.AlertDialogTrigger>,
  "class"
> & {
  class?: string
}
const AlertDialogTrigger = (props: AlertDialogTriggerProps) => (
  <AlertDialogPrimitive.AlertDialogTrigger {...props} />
)
type AlertDialogOverlayProps = Omit<
  ComponentProps<typeof AlertDialogPrimitive.AlertDialogBackdrop>,
  "class"
> & {
  class?: string
}
const AlertDialogOverlay = (props: AlertDialogOverlayProps) => (
  <AlertDialogPrimitive.AlertDialogBackdrop
    {...props}
    class={cn(
      "bg-black/10 duration-100 data-ending-style:animate-out data-ending-style:fade-out-0 data-ending-style:fill-mode-forwards supports-backdrop-filter:backdrop-blur-xs data-open:animate-in data-open:fade-in-0 fixed inset-0 isolate z-50",
      props.class
    )}
  />
)
type AlertDialogContentProps = (Omit<
  ComponentProps<typeof AlertDialogPrimitive.AlertDialogContent>,
  "class"
> & {
  class?: string
}) & {
  size?: "default" | "sm"
}
const AlertDialogContent = (props: AlertDialogContentProps) => {
  const others = omit(props, "size")
  return (
    <>
      <AlertDialogOverlay />
      <AlertDialogPrimitive.AlertDialogContent
        data-size={props.size ?? "default"}
        {...others}
        class={cn(
          "group/alert-dialog-content gap-4 rounded-xl bg-popover p-4 text-popover-foreground ring-1 ring-foreground/10 duration-100 data-ending-style:animate-out data-ending-style:fade-out-0 data-ending-style:fill-mode-forwards data-ending-style:zoom-out-95 data-[size=default]:max-w-xs data-[size=sm]:max-w-xs data-[size=default]:sm:max-w-sm data-open:animate-in data-open:fade-in-0 data-open:zoom-in-95 fixed top-1/2 left-1/2 z-50 grid w-full -translate-x-1/2 -translate-y-1/2 outline-none",
          props.class
        )}
      />
    </>
  )
}
type AlertDialogHeaderProps = ComponentProps<"div">
const AlertDialogHeader = (props: AlertDialogHeaderProps) => (
  <div
    data-slot="alert-dialog-header"
    {...props}
    class={cn("grid grid-rows-[auto_1fr] place-items-center gap-1.5 text-center has-data-[slot=alert-dialog-media]:grid-rows-[auto_auto_1fr] has-data-[slot=alert-dialog-media]:gap-x-4 sm:group-data-[size=default]/alert-dialog-content:place-items-start sm:group-data-[size=default]/alert-dialog-content:text-left sm:group-data-[size=default]/alert-dialog-content:has-data-[slot=alert-dialog-media]:grid-rows-[auto_1fr]", props.class)}
  />
)
type AlertDialogFooterProps = ComponentProps<"div">
const AlertDialogFooter = (props: AlertDialogFooterProps) => (
  <div
    data-slot="alert-dialog-footer"
    {...props}
    class={cn(
      "-mx-4 -mb-4 rounded-b-xl border-t bg-muted/50 p-4 flex flex-col-reverse gap-2 group-data-[size=sm]/alert-dialog-content:grid group-data-[size=sm]/alert-dialog-content:grid-cols-2 sm:flex-row sm:justify-end",
      props.class
    )}
  />
)
type AlertDialogMediaProps = ComponentProps<"div">
const AlertDialogMedia = (props: AlertDialogMediaProps) => (
  <div
    data-slot="alert-dialog-media"
    {...props}
    class={cn("mb-2 inline-flex size-10 items-center justify-center rounded-md bg-muted sm:group-data-[size=default]/alert-dialog-content:row-span-2 *:[svg:not([class*='size-'])]:size-6", props.class)}
  />
)
type AlertDialogTitleProps = Omit<
  ComponentProps<typeof AlertDialogPrimitive.AlertDialogTitle>,
  "class"
> & {
  class?: string
}
const AlertDialogTitle = (props: AlertDialogTitleProps) => (
  <AlertDialogPrimitive.AlertDialogTitle
    {...props}
    class={cn("text-base font-medium sm:group-data-[size=default]/alert-dialog-content:group-has-data-[slot=alert-dialog-media]/alert-dialog-content:col-start-2", props.class)}
  />
)
type AlertDialogDescriptionProps = Omit<
  ComponentProps<typeof AlertDialogPrimitive.AlertDialogDescription>,
  "class"
> & {
  class?: string
}
const AlertDialogDescription = (props: AlertDialogDescriptionProps) => (
  <AlertDialogPrimitive.AlertDialogDescription
    {...props}
    class={cn("text-sm text-balance text-muted-foreground md:text-pretty *:[a]:underline *:[a]:underline-offset-3 *:[a]:hover:text-foreground", props.class)}
  />
)
type AlertDialogActionProps = (Omit<
  ComponentProps<typeof AlertDialogPrimitive.AlertDialogClose>,
  "class"
> & {
  class?: string
}) &
  Pick<ButtonProps, "variant" | "size" | "class">
const AlertDialogAction = (props: AlertDialogActionProps) => {
  const others = omit(props, "variant", "size")
  return (
    <AlertDialogPrimitive.AlertDialogClose
      render={(partProps) => (
        <Button
          {...partProps}
          variant={props.variant ?? "default"}
          size={props.size ?? "default"}
        />
      )}

      value="confirm"
      {...others}
      class={cn("", props.class)}
    />
  )
}
type AlertDialogCancelProps = (Omit<
  ComponentProps<typeof AlertDialogPrimitive.AlertDialogClose>,
  "class"
> & {
  class?: string
}) &
  Pick<ButtonProps, "variant" | "size" | "class">
const AlertDialogCancel = (props: AlertDialogCancelProps) => {
  const others = omit(props, "variant", "size")
  return (
    <AlertDialogPrimitive.AlertDialogClose
      render={(partProps) => (
        <Button
          {...partProps}
          variant={
            props.variant === undefined
              ? "outline"
              : (props.variant ?? "default")
          }
          size={props.size ?? "default"}
        />
      )}

      value="cancel"
      {...others}
      class={cn("", props.class)}
    />
  )
}
export {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogMedia,
  AlertDialogOverlay,
  AlertDialogTitle,
  AlertDialogTrigger
}
