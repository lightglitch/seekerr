import {
  createEffect,
  createSignal,
  createUniqueId,
  For,
  Match,
  Show,
  Switch
} from "solid-js"

import { api, message } from "~/api"
import { Choice } from "~/components/choice"
import { TextField } from "~/components/fields"
import { Grid } from "~/components/settings/section"
import { Button } from "~/components/ui/button"
import { Field, FieldDescription, FieldLabel } from "~/components/ui/field"
import { Input } from "~/components/ui/input"
import type { Draft } from "~/draft"
import { serverTime, sameZone } from "~/format"
import { t } from "~/i18n"

type Plan =
  | { kind: "hours"; every: string; minute: string }
  | { kind: "days"; time: string }
  | { kind: "week"; time: string; days: number[] }
  | { kind: "custom" }

const kinds = {
  hours: t("Every few hours"),
  days: t("Every day"),
  week: t("On some days"),
  custom: t("Custom")
}

const intervals = {
  "1": t("Every hour"),
  ...Object.fromEntries(
    [2, 3, 4, 6, 8, 12].map((n) => [String(n), t("Every {n} hours", { n })])
  )
}

/** The days of the week, with the numbers that cron uses. */
const week: [number: number, name: string][] = [
  [1, t("Monday")],
  [2, t("Tuesday")],
  [3, t("Wednesday")],
  [4, t("Thursday")],
  [5, t("Friday")],
  [6, t("Saturday")],
  [0, t("Sunday")]
]

/** readDays understands "1,3" and "1-5". */
function readDays(text: string) {
  const days = new Set<number>()
  for (const part of text.split(",")) {
    const found = /^([0-6])(?:-([0-6]))?$/.exec(part)
    if (!found) return
    for (let day = +found[1]!; day <= +(found[2] ?? found[1]!); day++) {
      days.add(day)
    }
  }
  return days.size ? [...days] : undefined
}

/** read turns a cron expression into what the form shows. The rest is custom. */
function read(cron: string): Plan {
  const parts = cron.trim().split(/\s+/)
  const [minute, hour, day, month, weekday] = parts as [
    string,
    string,
    string,
    string,
    string
  ]
  const custom: Plan = { kind: "custom" }
  if (parts.length !== 5 || day !== "*" || month !== "*") return custom
  if (!/^\d+$/.test(minute) || +minute > 59) return custom
  const every = hour === "*" ? "1" : /^\*\/(\d+)$/.exec(hour)?.[1]
  if (every) {
    return every in intervals && weekday === "*"
      ? { kind: "hours", every, minute }
      : custom
  }
  if (!/^\d+$/.test(hour) || +hour > 23) return custom
  const time = `${hour.padStart(2, "0")}:${minute.padStart(2, "0")}`
  if (weekday === "*") return { kind: "days", time }
  const days = readDays(weekday)
  return days ? { kind: "week", time, days } : custom
}

function write(plan: Exclude<Plan, { kind: "custom" }>) {
  if (plan.kind === "hours") {
    return `${plan.minute} ${plan.every === "1" ? "*" : "*/" + plan.every} * * *`
  }
  const [hour, minute] = plan.time.split(":").map(Number)
  const days =
    plan.kind === "week" ? plan.days.toSorted((a, b) => a - b).join(",") : "*"
  return `${minute} ${hour} * * ${days}`
}

export const Schedule = (props: { draft: Draft }) => {
  const id = createUniqueId()
  // The user can also want to see the text of a schedule that the form knows.
  const [custom, setCustom] = createSignal(false)
  const cron = () => String(props.draft.get("cron") ?? "")
  const plan = (): Plan => (custom() ? { kind: "custom" } : read(cron()))
  const locked = () => props.draft.settings()?.locked.cron
  const set = (plan: Exclude<Plan, { kind: "custom" }>) =>
    props.draft.set("cron", write(plan))
  const time = () => {
    const now = plan()
    return "time" in now ? now.time : "08:00"
  }
  const days = () => {
    const now = plan()
    return now.kind === "week" ? now.days : []
  }

  const choose = (kind: string) => {
    const at = time()
    setCustom(kind === "custom")
    // Not on the hour, when the search of Sonarr is often too busy.
    if (kind === "hours") set({ kind, every: "2", minute: "25" })
    if (kind === "days") set({ kind, time: at })
    if (kind === "week") set({ kind, time: at, days: [1, 2, 3, 4, 5] })
  }
  const toggle = (day: number) => {
    const next = days().includes(day)
      ? days().filter((other) => other !== day)
      : [...days(), day]
    // Without any day it would never import.
    if (next.length) set({ kind: "week", time: time(), days: next })
  }

  return (
    <div class="flex flex-col gap-4">
      <Grid>
        <Field>
          <FieldLabel for={id + "often"}>{t("How often")}</FieldLabel>
          <Choice
            id={id + "often"}
            options={kinds}
            value={plan().kind}
            disabled={!!locked()}
            onChange={choose}
          />
          <Show when={locked()}>
            <FieldDescription>
              {t("Set by {name}.", { name: locked()! })}
            </FieldDescription>
          </Show>
        </Field>
        <Switch>
          <Match when={plan().kind === "hours"}>
            <Field>
              <FieldLabel for={id + "every"}>
                {t("Hours between imports")}
              </FieldLabel>
              <Choice
                id={id + "every"}
                options={intervals}
                value={(plan() as { every: string }).every}
                disabled={!!locked()}
                onChange={(every) => {
                  const now = plan()
                  if (now.kind === "hours") set({ ...now, every })
                }}
              />
            </Field>
          </Match>
          <Match when={plan().kind === "custom"}>
            <TextField
              draft={props.draft}
              path="cron"
              label={t("Cron expression")}
              help={t(
                "Minute, hour, day of the month, month and day of the week."
              )}
            />
          </Match>
          <Match when={true}>
            <Field>
              <FieldLabel for={id + "time"}>{t("Time")}</FieldLabel>
              <Input
                id={id + "time"}
                type="time"
                value={time()}
                disabled={!!locked()}
                onValueChange={(at: string) => {
                  const now = plan()
                  if (at && "time" in now) set({ ...now, time: at })
                }}
              />
            </Field>
          </Match>
        </Switch>
      </Grid>
      <Show when={plan().kind === "week"}>
        <div class="flex flex-wrap gap-2" role="group" aria-label={t("Days")}>
          <For each={week}>
            {([day, name]) => (
              <Button
                size="sm"
                variant={days().includes(day) ? "default" : "outline"}
                aria-pressed={days().includes(day) ? "true" : "false"}
                aria-label={name}
                disabled={!!locked()}
                onClick={() => toggle(day)}
              >
                {name.slice(0, 3)}
              </Button>
            )}
          </For>
        </div>
      </Show>
      <Next cron={cron()} />
    </div>
  )
}

/** Next shows when a schedule would import, which also explains it. */
const Next = (props: { cron: string }) => {
  const [answer, setAnswer] = createSignal<{ next: string[]; error: string }>({
    next: [],
    error: ""
  })
  createEffect(
    () => props.cron.trim(),
    (cron) => {
      let old = false
      // Not for each key that the user types.
      const timer = setTimeout(() => {
        if (!cron) return setAnswer({ next: [], error: "" })
        void api.schedule(cron).then(
          (next) => old || setAnswer({ next, error: "" }),
          (error) => old || setAnswer({ next: [], error: message(error) })
        )
      }, 250)
      return () => {
        old = true
        clearTimeout(timer)
      }
    }
  )
  return (
    <div role="status" class="text-sm">
      <Show when={answer().error}>
        <p class="text-destructive">{answer().error}</p>
      </Show>
      <Show when={answer().next.length}>
        <p class="font-medium">{t("Next imports")}</p>
        <ul class="text-muted-foreground">
          <For each={answer().next}>{(at) => <li>{serverTime(at)}</li>}</For>
        </ul>
        <Show when={!answer().next.every(sameZone)}>
          <p class="mt-2 text-muted-foreground">
            {t(
              "These are times of the server, which has another time zone than your browser. In Docker, the TZ variable changes it."
            )}
          </p>
        </Show>
      </Show>
    </div>
  )
}
