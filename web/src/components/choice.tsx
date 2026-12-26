import { For, Show } from "solid-js"

import {
  NativeSelect,
  NativeSelectOption
} from "~/components/ui/native-select"

export const Choice = (props: {
  id?: string
  label?: string
  every?: string // name of the empty choice
  options: Record<string, string>
  value: string
  disabled?: boolean
  onChange: (value: string) => void
}) => (
  <NativeSelect
    id={props.id}
    aria-label={props.label}
    disabled={props.disabled}
    onChange={(e: Event & { currentTarget: HTMLSelectElement }) =>
      props.onChange(e.currentTarget.value)
    }
  >
    <Show when={props.every !== undefined}>
      <NativeSelectOption value="" selected={props.value === ""}>
        {props.every}
      </NativeSelectOption>
    </Show>
    <For each={Object.entries(props.options)}>
      {([value, name]) => (
        <NativeSelectOption value={value} selected={props.value === value}>
          {name}
        </NativeSelectOption>
      )}
    </For>
  </NativeSelect>
)
