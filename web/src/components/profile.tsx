import { ChevronsUpDown, UserRound } from "@lucide/solid"
import { For, Show } from "solid-js"

import type { Status } from "~/api"
import { Avatar, AvatarFallback } from "~/components/ui/avatar"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuLabel,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger
} from "~/components/ui/dropdown-menu"
import { SidebarMenuButton } from "~/components/ui/sidebar"
import {
  color,
  colors,
  mode,
  modes,
  setColor,
  setMode,
  type Color,
  type Mode
} from "~/theme"

const initials = (name: string) =>
  name
    .split(/[\s._-]+/)
    .filter(Boolean)
    .slice(0, 2)
    .map((word) => word[0]!.toUpperCase())
    .join("")

/** Profile has the user of the proxy, when there is one, and the look of the page. */
export const Profile = (props: { user: Status["user"]; version: string }) => (
  <DropdownMenu>
    <DropdownMenuTrigger
      render={(part) => (
        <SidebarMenuButton {...part} size="lg" aria-label="Profile and theme">
          <Avatar>
            <AvatarFallback class="bg-primary text-primary-foreground">
              <Show
                when={props.user.name}
                fallback={<UserRound class="size-4" />}
              >
                {initials(props.user.name)}
              </Show>
            </AvatarFallback>
          </Avatar>
          <span class="grid flex-1 text-left leading-tight">
            <span class="truncate font-medium">
              {props.user.name || "No sign-in"}
            </span>
            <span class="truncate text-xs opacity-75">
              {props.user.email || "Theme and version"}
            </span>
          </span>
          <ChevronsUpDown class="ml-auto" />
        </SidebarMenuButton>
      )}
    />
    <DropdownMenuContent side="top" align="start" class="w-56">
      <DropdownMenuGroup>
        <DropdownMenuLabel>Mode</DropdownMenuLabel>
        <DropdownMenuRadioGroup
          value={mode()}
          onValueChange={(value: unknown) => setMode(value as Mode)}
        >
          <For each={Object.entries(modes)}>
            {([value, name]) => (
              <DropdownMenuRadioItem value={value}>
                {name}
              </DropdownMenuRadioItem>
            )}
          </For>
        </DropdownMenuRadioGroup>
      </DropdownMenuGroup>
      <DropdownMenuSeparator />
      <DropdownMenuGroup>
        <DropdownMenuLabel>Colour</DropdownMenuLabel>
        <DropdownMenuRadioGroup
          value={color()}
          onValueChange={(value: unknown) => setColor(value as Color)}
        >
          <For each={Object.entries(colors)}>
            {([value, name]) => (
              <DropdownMenuRadioItem value={value}>
                <span
                  data-color={value}
                  class="size-3 rounded-full bg-[oklch(0.62_calc(0.11*var(--strength))_var(--hue))]"
                />
                {name}
              </DropdownMenuRadioItem>
            )}
          </For>
        </DropdownMenuRadioGroup>
      </DropdownMenuGroup>
      <DropdownMenuSeparator />
      <DropdownMenuGroup>
        <DropdownMenuLabel>Seekerr {props.version}</DropdownMenuLabel>
      </DropdownMenuGroup>
    </DropdownMenuContent>
  </DropdownMenu>
)
