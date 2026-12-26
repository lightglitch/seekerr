import { PlugZap } from "@lucide/solid"
import type { JSX } from "@solidjs/web"
import { createSignal, Show } from "solid-js"

import { api, message, type Connection } from "~/api"
import { SecretField, TextField } from "~/components/fields"
import { Grid, Group, Section } from "~/components/settings/section"
import { Badge } from "~/components/ui/badge"
import { Button } from "~/components/ui/button"
import { ready, type Draft } from "~/draft"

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
  const [testing, setTesting] = createSignal(false)
  const [test, setTest] = createSignal<{
    of: string
    error: string
    connection?: Connection
  }>()

  // A result is only for the settings that were tested.
  const now = () => JSON.stringify(props.draft.changesOf(path()))
  const result = () => (test()?.of === now() ? test() : undefined)
  const state = () =>
    result()?.connection ?? (now() === "{}" ? saved() : undefined)
  const error = () => result()?.error || state()?.error
  /** The choices of the last answer, also when its settings were not right. */
  const choices = () =>
    test()?.connection?.profiles.length ? test()!.connection : saved()

  const run = async () => {
    const of = now()
    setTesting(true)
    try {
      const changes = ready(props.draft.changesOf(path()))
      const connection = await api.test(props.name, changes)
      setTest({ of, error: "", connection })
    } catch (error) {
      setTest({ of, error: message(error) })
    }
    setTesting(false)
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
              {now() !== "{}"
                ? "Not tested"
                : props.connections
                  ? "Not set up"
                  : "Checking…"}
            </Badge>
          }
        >
          <Badge variant={error() ? "destructive" : "success"}>
            {error() ? "Not working" : "Connected"}
          </Badge>
        </Show>
      }
    >
      <Group title="Connection">
        <Grid>
          <TextField
            draft={props.draft}
            path={path() + ".url"}
            label="Address"
            placeholder={`http://192.168.1.100:${props.port}`}
            help="After changing it, enter the API key again."
          />
          <SecretField
            draft={props.draft}
            path={path() + ".apiKey"}
            label="API key"
            help={`In ${props.name}, under Settings, General.`}
          />
        </Grid>
        <div class="mt-5 flex flex-wrap items-center gap-3">
          <Button
            variant="outline"
            disabled={testing()}
            onClick={() => void run()}
          >
            <PlugZap />
            {testing() ? "Testing…" : "Test connection"}
          </Button>
          <p
            role="status"
            class={[
              "min-w-0 flex-1 break-words",
              error() ? "text-destructive" : "text-muted-foreground"
            ]}
          >
            <Show when={!testing()} fallback="This can take up to 10 seconds.">
              {error() ||
                (result()?.connection
                  ? `It works: version ${result()!.connection!.version}, with ${result()!.connection!.profiles.length} quality profiles.`
                  : "Tests what is in this card, also before saving.")}
            </Show>
          </p>
        </div>
      </Group>
      <Group title={props.name === "Radarr" ? "New movies" : "New series"}>
        <Grid>
          <TextField
            draft={props.draft}
            path={path() + ".quality"}
            label="Quality profile"
            choices={choices()?.profiles}
          />
          <TextField
            draft={props.draft}
            path={path() + ".rootFolder"}
            label="Root folder"
            choices={choices()?.rootFolders}
            help="Not needed when there is only one."
          />
          {props.children}
        </Grid>
      </Group>
    </Section>
  )
}
