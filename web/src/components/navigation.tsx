import {
  Bell,
  BookOpen,
  Clock,
  Database,
  Funnel,
  History,
  LayoutDashboard,
  Library,
  ListVideo
} from "@lucide/solid"
import { For, Show, type Component } from "solid-js"

import type { Status } from "~/api"
import { Profile } from "~/components/profile"
import {
  Sidebar,
  SidebarContent,
  SidebarFooter,
  SidebarGroup,
  SidebarGroupContent,
  SidebarGroupLabel,
  SidebarHeader,
  SidebarMenu,
  SidebarMenuBadge,
  SidebarMenuButton,
  SidebarMenuItem,
  SidebarRail,
  useSidebar
} from "~/components/ui/sidebar"
import { t } from "~/i18n"

type Entry = { page: string; name: string; icon: Component<{ class?: string }> }

const groups: { name: string; entries: Entry[] }[] = [
  {
    name: t("Imports"),
    entries: [
      { page: "status", name: t("Status"), icon: LayoutDashboard },
      { page: "history", name: t("History"), icon: History }
    ]
  },
  {
    name: t("What to import"),
    entries: [
      { page: "filters", name: t("Global filters"), icon: Funnel },
      { page: "lists", name: t("Lists"), icon: ListVideo }
    ]
  },
  {
    name: t("Settings"),
    entries: [
      { page: "libraries", name: t("Radarr and Sonarr"), icon: Library },
      { page: "services", name: t("Data services"), icon: Database },
      { page: "notifications", name: t("Notifications"), icon: Bell },
      { page: "general", name: t("Schedule"), icon: Clock }
    ]
  }
]

const help: Entry = { page: "docs", name: t("Documentation"), icon: BookOpen }

const entries = [...groups.flatMap((group) => group.entries), help]

export const titleOf = (page: string) =>
  entries.find((entry) => entry.page === page)!.name

/** readAddress returns the page and its part, such as the list in "/#lists/popular". */
export const readAddress = () => {
  const [page = "", part = ""] = location.hash.slice(1).split("/")
  if (!entries.some((entry) => entry.page === page))
    return { page: "status", part: "" }
  try {
    return { page, part: decodeURIComponent(part) }
  } catch {
    return { page, part: "" }
  }
}

export const Navigation = (props: {
  page: string
  status: Status
  /** The pages with changes that are not saved. */
  changed: string[]
}) => {
  const { setOpenMobile } = useSidebar()
  const broken = () => props.status.lists.filter((list) => list.error).length
  return (
    <Sidebar collapsible="icon">
      <SidebarHeader>
        <div class="flex h-12 items-center gap-2 overflow-hidden group-data-[collapsible=icon]:justify-center">
          <span class="flex size-8 shrink-0 items-center justify-center rounded-lg bg-primary">
            <span class="size-6 bg-primary-foreground [mask:url(/logo.svg)_center/contain_no-repeat]" />
          </span>
          <span class="text-lg font-semibold group-data-[collapsible=icon]:hidden">
            Seekerr
          </span>
        </div>
      </SidebarHeader>
      <SidebarContent>
        <nav aria-label={t("Main")}>
          <For each={groups}>
            {(group) => (
              <SidebarGroup>
                <SidebarGroupLabel>{group.name}</SidebarGroupLabel>
                <SidebarGroupContent>
                  <SidebarMenu>
                    <For each={group.entries}>
                      {(entry) => (
                        <SidebarMenuItem>
                          <SidebarMenuButton
                            as="a"
                            href={"#" + entry.page}
                            tooltip={entry.name}
                            isActive={props.page === entry.page}
                            aria-current={
                              props.page === entry.page ? "page" : undefined
                            }
                            onClick={() => setOpenMobile(false)}
                          >
                            <entry.icon class="text-sidebar-primary" />
                            <span>{entry.name}</span>
                            <Show when={props.changed.includes(entry.page)}>
                              <span
                                aria-hidden="true"
                                title={t("Not saved")}
                                class="size-2 shrink-0 rounded-full bg-warning"
                              />
                            </Show>
                          </SidebarMenuButton>
                          <Show when={entry.page === "lists" && broken()}>
                            <SidebarMenuBadge
                              class="text-destructive"
                              title={t("Lists with mistakes")}
                            >
                              {broken()}
                            </SidebarMenuBadge>
                          </Show>
                        </SidebarMenuItem>
                      )}
                    </For>
                  </SidebarMenu>
                </SidebarGroupContent>
              </SidebarGroup>
            )}
          </For>
        </nav>
      </SidebarContent>
      <SidebarFooter>
        <SidebarMenu>
          <SidebarMenuItem>
            <SidebarMenuButton
              as="a"
              href={"#" + help.page}
              tooltip={help.name}
              isActive={props.page === help.page}
              aria-current={props.page === help.page ? "page" : undefined}
              onClick={() => setOpenMobile(false)}
            >
              <help.icon class="text-sidebar-primary" />
              <span>{help.name}</span>
            </SidebarMenuButton>
          </SidebarMenuItem>
          <SidebarMenuItem>
            <Profile user={props.status.user} version={props.status.version} />
          </SidebarMenuItem>
        </SidebarMenu>
      </SidebarFooter>
      <SidebarRail />
    </Sidebar>
  )
}
