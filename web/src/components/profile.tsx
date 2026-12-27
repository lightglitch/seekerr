import { ChevronsUpDown, ExternalLink, UserRound } from "@lucide/solid"
import { For, Show } from "solid-js"

import type { Status } from "~/api"
import { Avatar, AvatarFallback } from "~/components/ui/avatar"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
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
import { language, languages, setLanguage, t, type Language } from "~/i18n"

const initials = (name: string) =>
  name
    .split(/[\s._-]+/)
    .filter(Boolean)
    .slice(0, 2)
    .map((word) => word[0]!.toUpperCase())
    .join("")

/** short cuts the version of the edge image, which is the 40 characters of a commit. */
const short = (version: string) =>
  /^[0-9a-f]{40}$/.test(version) ? version.slice(0, 7) : version

/** Profile has the user of the proxy, when there is one, and the look of the page. */
export const Profile = (props: { user: Status["user"]; version: string }) => (
  <DropdownMenu>
    <DropdownMenuTrigger
      render={(part) => (
        <SidebarMenuButton
          {...part}
          size="lg"
          aria-label={t("Profile, theme and language")}
        >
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
              {props.user.name || t("No sign-in")}
            </span>
            <span class="truncate text-xs opacity-75">
              {props.user.email || t("Theme, language and version")}
            </span>
          </span>
          <ChevronsUpDown class="ml-auto" />
        </SidebarMenuButton>
      )}
    />
    <DropdownMenuContent side="top" align="start" class="w-56">
      <DropdownMenuGroup>
        <DropdownMenuLabel>{t("Mode")}</DropdownMenuLabel>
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
        <DropdownMenuLabel>{t("Colour")}</DropdownMenuLabel>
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
        <DropdownMenuLabel>{t("Language")}</DropdownMenuLabel>
        <DropdownMenuRadioGroup
          value={language}
          onValueChange={(value: unknown) => setLanguage(value as Language)}
        >
          <For each={Object.entries(languages)}>
            {([value, name]) => (
              <DropdownMenuRadioItem value={value} lang={value}>
                {name}
              </DropdownMenuRadioItem>
            )}
          </For>
        </DropdownMenuRadioGroup>
      </DropdownMenuGroup>
      <DropdownMenuSeparator />
      <DropdownMenuGroup>
        <DropdownMenuItem
          render={(part) => (
            <a
              {...part}
              href="https://github.com/lightglitch/seekerr"
              target="_blank"
              rel="noreferrer"
            >
              <span class="min-w-0 flex-1 truncate">
                Seekerr {short(props.version)}
              </span>
              GitHub
              <ExternalLink />
            </a>
          )}
        />
      </DropdownMenuGroup>
    </DropdownMenuContent>
  </DropdownMenu>
)
