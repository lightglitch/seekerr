import { PlugZap } from "@lucide/solid"
import { createSignal, Show } from "solid-js"

import { api, message, type Connection } from "~/api"
import { Button } from "~/components/ui/button"
import { ready, type Draft } from "~/draft"
import { t } from "~/i18n"

type Result = {
  of: string
  address: string
  error: string
  connection?: Connection
}

/** createTest tests a service with what is in its form, also before it is saved. */
export function createTest(service: {
  draft: Draft
  name: string
  /** The part of the settings, such as "services.radarr". */
  path: string
}) {
  const [testing, setTesting] = createSignal(false)
  const [last, setLast] = createSignal<Result>()
  const now = () => JSON.stringify(service.draft.changesOf(service.path))
  return {
    testing,
    last,
    changed: () => now() !== "{}",
    /** result is only for the settings that were tested. */
    result: () => (last()?.of === now() ? last() : undefined),
    run: async () => {
      const address = String(service.draft.get(service.path + ".url") ?? "")
      const asked = { of: now(), address }
      setTesting(true)
      try {
        const changes = ready(service.draft.changesOf(service.path))
        const connection = await api.test(service.name, changes)
        setLast({ ...asked, error: "", connection })
      } catch (error) {
        setLast({ ...asked, error: message(error) })
      }
      setTesting(false)
    }
  }
}

/** TestButton starts a test, and tells how it went. */
export const TestButton = (props: {
  test: ReturnType<typeof createTest>
  label: string
  /** The service, for screen readers, when the page has several of these buttons. */
  of?: string
  disabled?: boolean
  error: string
  text: string
}) => (
  <div class="flex flex-wrap items-center gap-3">
    <Button
      variant="outline"
      aria-label={props.of && `${props.label}: ${props.of}`}
      disabled={props.disabled || props.test.testing()}
      onClick={() => void props.test.run()}
    >
      <PlugZap />
      {props.test.testing() ? t("Testing…") : props.label}
    </Button>
    <p
      role="status"
      class={[
        "min-w-40 flex-1 break-words",
        props.error ? "text-destructive" : "text-muted-foreground"
      ]}
    >
      <Show
        when={!props.test.testing()}
        fallback={t("This can take up to 10 seconds.")}
      >
        {props.error || props.text}
      </Show>
    </p>
  </div>
)
