import type { JSX } from "@solidjs/web"
import { createUniqueId, For, Show } from "solid-js"

import type { Hidden } from "~/api"
import { Choice } from "~/components/choice"
import { Button } from "~/components/ui/button"
import { Checkbox } from "~/components/ui/checkbox"
import {
  Field,
  FieldContent,
  FieldDescription,
  FieldLabel
} from "~/components/ui/field"
import { Input } from "~/components/ui/input"
import { Switch } from "~/components/ui/switch"
import { Textarea } from "~/components/ui/textarea"
import type { Draft } from "~/draft"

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
      {lock(props) ? `Set by ${lock(props)}.` : props.help}
    </FieldDescription>
  </Show>
)

export const TextField = (
  props: Common & { placeholder?: string; choices?: string[] }
) => {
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
        list={props.choices?.length ? id + "-choices" : undefined}
        autocomplete="off"
        onValueChange={(value: string) => props.draft.set(props.path, value)}
      />
      <Show when={props.choices?.length}>
        <datalist id={id + "-choices"}>
          <For each={props.choices}>{(name) => <option value={name} />}</For>
        </datalist>
      </Show>
      <Help {...props} />
    </Field>
  )
}

/** SecretField can replace a value that the page never gets. */
export const SecretField = (
  props: Common & { placeholder?: string; address?: boolean }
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
      <FieldLabel for={id}>{props.label}</FieldLabel>
      <div class="flex gap-2">
        <Input
          id={id}
          type={props.address ? "text" : "password"}
          value={text()}
          disabled={!!lock(props)}
          autocomplete={props.address ? "off" : "new-password"}
          placeholder={
            saved()
              ? `Saved${saved()!.hint ? `, on ${saved()!.hint}` : ""}. Type to replace it`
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
        <Show when={saved() && !lock(props)}>
          <Button
            variant="outline"
            aria-label={`Remove ${props.label}`}
            onClick={() => props.draft.set(props.path, null)}
          >
            Remove
          </Button>
        </Show>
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

export const SwitchField = (props: Common) => {
  const id = createUniqueId()
  return (
    <Field orientation="horizontal">
      <Switch
        id={id}
        checked={props.draft.get(props.path) === true}
        disabled={!!lock(props)}
        onCheckedChange={(on: boolean) => props.draft.set(props.path, on)}
      />
      <FieldContent>
        <FieldLabel for={id}>{props.label}</FieldLabel>
        <Help {...props} />
      </FieldContent>
    </Field>
  )
}

/** LinesField has one value in each line. */
export const LinesField = (props: Common & { placeholder?: string }) => {
  const id = createUniqueId()
  const text = () => {
    const value = props.draft.get(props.path)
    return Array.isArray(value)
      ? value.map((line) => line.replaceAll("\n", " ")).join("\n")
      : ""
  }
  return (
    <Field>
      <FieldLabel for={id}>{props.label}</FieldLabel>
      <Textarea
        id={id}
        class="font-mono"
        spellcheck={false}
        value={text()}
        placeholder={props.placeholder}
        onInput={(e: InputEvent & { currentTarget: HTMLTextAreaElement }) => {
          const text = e.currentTarget.value
          props.draft.set(props.path, text === "" ? [] : text.split("\n"))
        }}
      />
      <Help {...props} />
    </Field>
  )
}

/** ChecksField is a selection of fixed values. */
export const ChecksField = (
  props: Common & { options: Record<string, string> }
) => {
  const id = createUniqueId()
  const chosen = () => {
    const value = props.draft.get(props.path)
    return Array.isArray(value) ? value : []
  }
  return (
    <Field role="group" aria-labelledby={id}>
      <div id={id} class="text-sm font-medium">
        {props.label}
      </div>
      <For each={Object.entries(props.options)}>
        {([value, name]) => (
          <div class="flex items-center gap-2">
            <Checkbox
              id={`${id}-${value}`}
              checked={chosen().includes(value)}
              onCheckedChange={(on: boolean | "indeterminate") =>
                props.draft.set(
                  props.path,
                  // Always in the same order, so that undoing a change is no change.
                  Object.keys(props.options).filter((option) =>
                    option === value ? on === true : chosen().includes(option)
                  )
                )
              }
            />
            <FieldLabel for={`${id}-${value}`} class="font-normal">
              {name}
            </FieldLabel>
          </div>
        )}
      </For>
      <Help {...props} />
    </Field>
  )
}
