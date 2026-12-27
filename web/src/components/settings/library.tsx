import type { JSX } from "@solidjs/web"
import { Show } from "solid-js"

import type { Connection } from "~/api"
import { PickField, SecretField, TextField } from "~/components/fields"
import { Grid, Group, Section } from "~/components/settings/section"
import { createTest, TestButton } from "~/components/settings/tester"
import { Badge } from "~/components/ui/badge"
import type { Draft } from "~/draft"
import { t } from "~/i18n"
import { server } from "~/server"

/** Library edits and tests Radarr or Sonarr. */
export const Library = (props: {
  draft: Draft
  name: "Radarr" | "Sonarr"
  icon: JSX.Element
  description: string
  port: number
  /** The state of the saved settings, when it is known. */
  connections?: Connection[]
  children: JSX.Element
}) => {
  const path = () => "services." + props.name.toLowerCase()
  const saved = () => props.connections?.find((c) => c.name === props.name)
  const test = createTest({
    draft: props.draft,
    name: props.name,
    path: path()
  })
  const result = test.result
  const state = () =>
    result()?.connection ?? (test.changed() ? undefined : saved())
  const error = () => result()?.error || server(state()?.error ?? "")
  const address = () => String(props.draft.get(path() + ".url") ?? "")
  /** The choices of this address, also when the other settings are not right. */
  const choices = () => {
    const last = test.last()
    if (last?.connection?.profiles.length && last.address === address())
      return last.connection
    const unchanged = address() === (props.draft.saved(path() + ".url") ?? "")
    return unchanged ? saved() : undefined
  }

  return (
    <Section
      title={props.name}
      icon={props.icon}
      description={props.description}
      side={
        <Show
          when={state() || error()}
          fallback={
            <Badge variant="muted">
              {test.changed()
                ? t("Not tested")
                : props.connections
                  ? t("Not set up")
                  : t("Checking…")}
            </Badge>
          }
        >
          <Badge variant={error() ? "destructive" : "success"}>
            {error() ? t("Not working") : t("Connected")}
          </Badge>
        </Show>
      }
    >
      <Group title={t("Connection")}>
        <Grid>
          <TextField
            draft={props.draft}
            path={path() + ".url"}
            label={t("Address")}
            placeholder={`http://192.168.1.100:${props.port}`}
            help={t("After changing it, enter the API key again.")}
          />
          <SecretField
            draft={props.draft}
            path={path() + ".apiKey"}
            label={t("API key")}
            service={props.name}
            also={[path() + ".url"]}
            help={t("In {service}, under Settings, General.", {
              service: props.name
            })}
          />
        </Grid>
        <div class="mt-5 flex flex-wrap items-center gap-3">
          <TestButton test={test} label={t("Test connection")} />
          <p
            role="status"
            class={[
              "min-w-40 flex-1 break-words",
              error() ? "text-destructive" : "text-muted-foreground"
            ]}
          >
            <Show
              when={!test.testing()}
              fallback={t("This can take up to 10 seconds.")}
            >
              {error() ||
                (result()?.connection
                  ? t(
                      "It works: version {version}, with {count} quality profiles.",
                      {
                        version: result()!.connection!.version,
                        count: result()!.connection!.profiles.length
                      }
                    )
                  : t("Tests what is in this card, also before saving."))}
            </Show>
          </p>
        </div>
      </Group>
      <Group
        title={props.name === "Radarr" ? t("New movies") : t("New series")}
      >
        <Grid>
          <PickField
            draft={props.draft}
            path={path() + ".quality"}
            label={t("Quality profile")}
            from={props.name}
            choices={choices()?.profiles}
            every={t("Choose one")}
          />
          <PickField
            draft={props.draft}
            path={path() + ".rootFolder"}
            label={t("Root folder")}
            folder
            from={props.name}
            choices={choices()?.rootFolders}
            every={
              choices()?.rootFolders.length === 1
                ? t("The only one: {name}", {
                    name: choices()!.rootFolders[0]!
                  })
                : t("Choose one")
            }
          />
          {props.children}
        </Grid>
      </Group>
    </Section>
  )
}
