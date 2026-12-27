import { Bell, Hash, MessagesSquare, Send, Smartphone } from "@lucide/solid"
import { For, Show, type Component } from "solid-js"

import { SecretField, SwitchField } from "~/components/fields"
import { Section } from "~/components/settings/section"
import { Badge } from "~/components/ui/badge"
import { Checkbox } from "~/components/ui/checkbox"
import type { Draft } from "~/draft"
import { t } from "~/i18n"

type Service = {
  id: string
  name: string
  icon: Component
  about: string
  example: string
}

const services: Service[] = [
  {
    id: "discord",
    name: "Discord",
    icon: MessagesSquare,
    about: t("In the settings of a channel, under Integrations."),
    example: "https://discord.com/api/webhooks/..."
  },
  {
    id: "gotify",
    name: "Gotify",
    icon: Smartphone,
    about: t("Your server, with the token of an application."),
    example: "http://192.168.1.100:8070/message?token=..."
  },
  {
    id: "slack",
    name: "Slack",
    icon: Hash,
    about: t("An incoming webhook of a Slack app."),
    example: "https://hooks.slack.com/services/..."
  },
  {
    id: "telegram",
    name: "Telegram",
    icon: Send,
    about: t("The address of your bot, with the ID of the chat."),
    example: "https://api.telegram.org/bot<token>/sendMessage?chat_id=<id>"
  }
]

const events: Record<string, [name: string, about: string]> = {
  ADDED_MOVIE: [t("Movie added"), t("One message for each, with its poster")],
  ADDED_SERIES: [t("Series added"), t("One message for each, with its poster")],
  NEAR_MISSES: [t("Near misses"), t("Titles that were almost added")],
  PROBLEMS: [t("Problems"), t("A list or service stopped or works again")],
  FINISH_ALL_FEEDS: [t("Import finished"), t("Everything that it added")],
  START_FEED: [t("List started"), t("For each list, in every import")],
  FINISH_FEED: [t("List finished"), t("What was added from this list")]
}

const all = Object.keys(events)

export const Notifications = (props: { draft: Draft }) => {
  const on = (service: string) =>
    !!props.draft.get(`notifications.${service}.webhook`)
  /** An empty selection in the file means every event. */
  const chosen = (service: string) => {
    const value = props.draft.get(`notifications.${service}.events`)
    return Array.isArray(value) && value.length ? value : all
  }
  const choose = (service: string, event: string, wanted: boolean) => {
    const now = all.filter((name) =>
      name === event ? wanted : chosen(service).includes(name)
    )
    const path = `notifications.${service}.events`
    const before = props.draft.saved(path)
    const everything = now.length === all.length
    // Undoing a change must not leave a change.
    const usual = !Array.isArray(before) || before.length === 0
    props.draft.set(
      path,
      everything && usual ? ((before as string[] | undefined) ?? null) : now
    )
  }
  return (
    <>
      <div class="grid gap-4 sm:grid-cols-2 2xl:grid-cols-4">
        <For each={services}>
          {(service) => (
            <Section
              title={service.name}
              icon={<service.icon />}
              description={service.about}
              side={
                <Badge variant={on(service.id) ? "success" : "muted"}>
                  {on(service.id) ? t("On") : t("Off")}
                </Badge>
              }
            >
              <SecretField
                draft={props.draft}
                path={`notifications.${service.id}.webhook`}
                label="Webhook"
                service={service.name}
                placeholder={service.example}
                address
              />
            </Section>
          )}
        </For>
      </div>
      <Section
        title={t("What to send")}
        icon={<Bell />}
        description={t(
          "Each service has its own selection. Enter a webhook to turn a service on."
        )}
      >
        <table class="w-full table-fixed">
          <thead>
            <tr class="border-b">
              <th class="pb-3 text-left font-medium">{t("Event")}</th>
              <For each={services}>
                {(service) => (
                  <th
                    class={[
                      "w-14 pb-3 text-center text-xs font-medium sm:w-28 sm:text-sm lg:w-[16%]",
                      on(service.id) ? "" : "text-muted-foreground"
                    ]}
                  >
                    {service.name}
                  </th>
                )}
              </For>
            </tr>
          </thead>
          <tbody>
            <For each={Object.entries(events)}>
              {([event, [name, about]]) => (
                <tr class="border-b last:border-0 hover:bg-muted/50">
                  <th scope="row" class="py-3 pr-3 text-left font-normal">
                    <span class="font-medium">{name}</span>
                    <span class="block text-muted-foreground max-sm:text-xs">
                      {about}
                    </span>
                  </th>
                  <For each={services}>
                    {(service) => {
                      const checked = () => chosen(service.id).includes(event)
                      return (
                        <td>
                          <label class="flex justify-center py-4">
                            <Checkbox
                              aria-label={t("{event} to {service}", {
                                event: name,
                                service: service.name
                              })}
                              checked={on(service.id) && checked()}
                              disabled={
                                !on(service.id) ||
                                // Without any event, Seekerr would send all of them.
                                (checked() && chosen(service.id).length === 1)
                              }
                              onCheckedChange={(
                                now: boolean | "indeterminate"
                              ) => choose(service.id, event, now === true)}
                            />
                          </label>
                        </td>
                      )
                    }}
                  </For>
                </tr>
              )}
            </For>
          </tbody>
        </table>
        <div class="border-t pt-5">
          <SwitchField
            draft={props.draft}
            path="importer.nearMisses"
            label={t("Look for near misses")}
            help={t(
              "Titles with only one score that is a bit too low. When this is off, there are no messages about them."
            )}
          />
        </div>
      </Section>
      <Show when={!services.some((service) => on(service.id))}>
        <p class="text-sm text-muted-foreground">
          {t("No service is on, so Seekerr sends nothing.")}
        </p>
      </Show>
    </>
  )
}
