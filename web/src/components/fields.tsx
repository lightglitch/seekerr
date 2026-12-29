import type { JSX } from "@solidjs/web"
import { createSignal, createUniqueId, Show } from "solid-js"

import type { Hidden } from "~/api"
import { Choice } from "~/components/choice"
import { Confirm } from "~/components/confirm"
import { Button } from "~/components/ui/button"
import {
  Field,
  FieldContent,
  FieldDescription,
  FieldLabel
} from "~/components/ui/field"
import { Input } from "~/components/ui/input"
import { Switch } from "~/components/ui/switch"
import type { Draft } from "~/draft"
import { t } from "~/i18n"

type Common = {
  draft: Draft
  path: string
  label: string
  help?: JSX.Element
}

const lock = (props: Common) => props.draft.settings()?.locked[props.path]

const isHidden = (value: unknown): value is Hidden =>
  typeof value === "object" && value !== null && "hidden" in value

const Help = (props: Common) => (
  <Show when={lock(props) || props.help}>
    <FieldDescription>
      {lock(props) ? t("Set by {name}.", { name: lock(props)! }) : props.help}
    </FieldDescription>
  </Show>
)

export const TextField = (props: Common & { placeholder?: string }) => {
  const id = createUniqueId()
  const text = () => {
    const value = props.draft.get(props.path)
    if (value === undefined || isHidden(value)) return ""
    return Array.isArray(value) ? value.join(", ") : String(value)
  }
  return (
    <Field>
      <FieldLabel for={id}>{props.label}</FieldLabel>
      <Input
        id={id}
        value={text()}
        placeholder={props.placeholder}
        disabled={!!lock(props)}
        autocomplete="off"
        onValueChange={(value: string) => props.draft.set(props.path, value)}
      />
      <Help {...props} />
    </Field>
  )
}

/** SecretField can replace a value that the page never gets. */
export const SecretField = (
  props: Common & {
    placeholder?: string
    address?: boolean
    /** What the secret belongs to. Without it, it can be replaced but not removed. */
    service?: string
    /** The settings that make no sense without it. */
    also?: string[]
    /** What is at the right of the label, and of the field. */
    side?: JSX.Element
    action?: JSX.Element
  }
) => {
  const id = createUniqueId()
  const saved = () => {
    const value = props.draft.get(props.path)
    return isHidden(value) ? value : undefined
  }
  const text = () => {
    const value = props.draft.get(props.path)
    return typeof value === "string" ? value : ""
  }
  return (
    <Field>
      <div class="flex items-center justify-between gap-3">
        <FieldLabel for={id}>{props.label}</FieldLabel>
        {props.side}
      </div>
      <div class="flex gap-2">
        <Input
          id={id}
          type={props.address ? "text" : "password"}
          value={text()}
          disabled={!!lock(props)}
          autocomplete={props.address ? "off" : "new-password"}
          placeholder={
            saved()
              ? saved()!.hint
                ? t("Saved, on {site}. Type to replace it", {
                    site: saved()!.hint
                  })
                : t("Saved. Type to replace it")
              : props.placeholder
          }
          onValueChange={(value: string) => {
            // An empty field means that the saved value stays.
            const before = props.draft.saved(props.path)
            props.draft.set(
              props.path,
              value === "" && isHidden(before)
                ? (before as unknown as string)
                : value
            )
          }}
        />
        <Show when={props.service && saved() && !lock(props)}>
          <Confirm
            trigger={(part) => (
              <Button
                {...part}
                variant="outline"
                aria-label={t("Remove {name}", { name: props.label })}
              >
                {t("Remove")}
              </Button>
            )}
            title={t("Remove {name} of {service}?", {
              name: props.label,
              service: props.service!
            })}
            action={t("Remove")}
            onConfirm={() =>
              props.draft.remove(
                [props.path, ...(props.also ?? [])],
                `${props.service}, ${props.label}`
              )
            }
          >
            {props.also &&
              t("Its address is removed too, so {service} is no longer used.", {
                service: props.service!
              }) + " "}
            {t("This changes the configuration file right away.")}
          </Confirm>
        </Show>
        {props.action}
      </div>
      <Help {...props} />
    </Field>
  )
}

export const ChoiceField = (
  props: Common & { options: string[] | Record<string, string>; every?: string }
) => {
  const id = createUniqueId()
  return (
    <Field>
      <FieldLabel for={id}>{props.label}</FieldLabel>
      <Choice
        id={id}
        every={props.every}
        disabled={!!lock(props)}
        options={
          Array.isArray(props.options)
            ? Object.fromEntries(props.options.map((name) => [name, name]))
            : props.options
        }
        value={String(props.draft.get(props.path) ?? "")}
        onChange={(value) => props.draft.set(props.path, value)}
      />
      <Help {...props} />
    </Field>
  )
}

/** same compares as internal/arr does: only Windows ignores the case of folders. */
const same = (a: string, b: string, folder = false) => {
  const [x, y] = folder ? [a, b].map((s) => s.replace(/[\\/]+$/, "")) : [a, b]
  if (folder && !x!.includes("\\")) return x === y
  return x!.toLowerCase() === y!.toLowerCase()
}

/** PickField has the choices of Radarr or Sonarr. Without them it is a text field. */
export const PickField = (
  props: Common & {
    from: string // Radarr or Sonarr
    folder?: boolean
    choices?: string[]
    every: string // name of the empty choice
  }
) => {
  const id = createUniqueId()
  const value = () => String(props.draft.get(props.path) ?? "")
  const known = () =>
    props.choices?.find((name) => same(name, value(), props.folder))
  const options = () => ({
    ...(value() && !known()
      ? {
          [value()]: t("{name} (not in {service})", {
            name: value(),
            service: props.from
          })
        }
      : {}),
    ...Object.fromEntries((props.choices ?? []).map((name) => [name, name]))
  })
  const choose = (name: string) => {
    // Going back to the saved choice must not leave a change.
    const saved = String(props.draft.saved(props.path) ?? "")
    props.draft.set(
      props.path,
      name && same(name, saved, props.folder) ? saved : name
    )
  }
  return (
    <Show
      when={props.choices?.length}
      fallback={
        <TextField
          draft={props.draft}
          path={props.path}
          label={props.label}
          placeholder={props.every}
          help={t("The choices appear when {service} is connected.", {
            service: props.from
          })}
        />
      }
    >
      <Field>
        <FieldLabel for={id}>{props.label}</FieldLabel>
        <Choice
          id={id}
          every={props.every}
          disabled={!!lock(props)}
          options={options()}
          value={known() ?? value()}
          onChange={choose}
        />
        <Help {...props} />
      </Field>
    </Show>
  )
}

/** switchedOn has the value of a switch. An unset one with "on" is on, as in Seekerr. */
const switchedOn = (props: { draft: Draft; path: string; on?: boolean }) =>
  (props.draft.get(props.path) ?? !!props.on) === true

/** valueFor is what to save for a switch. The file does not need the usual value. */
const valueFor = (
  props: { draft: Draft; path: string; on?: boolean },
  on: boolean
) => (on && props.on && props.draft.saved(props.path) !== true ? null : on)

/** QuickSwitch saves right away. It is on without a value, and its label is only for screen readers. */
export const QuickSwitch = (props: {
  draft: Draft
  path: string
  label: string
  /** Gets what went wrong, or empty. */
  onResult: (problem: string) => void
}) => {
  const of = () => ({ draft: props.draft, path: props.path, on: true })
  const [wanted, setWanted] = createSignal<boolean>()
  const change = async (on: boolean) => {
    setWanted(on)
    const problem = await props.draft.apply(props.path, valueFor(of(), on))
    setWanted(undefined)
    props.onResult(problem)
  }
  return (
    <Switch
      aria-label={props.label}
      checked={wanted() ?? switchedOn(of())}
      onCheckedChange={(on: boolean) => void change(on)}
    />
  )
}

/** The switch is on without a value when "on" is set. */
export const SwitchField = (props: Common & { on?: boolean }) => {
  const id = createUniqueId()
  return (
    <Field orientation="horizontal">
      <Switch
        id={id}
        checked={switchedOn(props)}
        disabled={!!lock(props)}
        onCheckedChange={(on: boolean) =>
          props.draft.set(props.path, valueFor(props, on))
        }
      />
      <FieldContent>
        <FieldLabel for={id}>{props.label}</FieldLabel>
        <Help {...props} />
      </FieldContent>
    </Field>
  )
}
