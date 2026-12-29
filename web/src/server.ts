import { decimal, t } from "~/i18n"
import type { Text } from "~/locales/pt"

/**
 * The messages of Seekerr that people see most. The log and the notifications have them in English
 * too, so this page translates what it gets. The first one that matches counts, and the rest stays
 * in English. A test compares them with the Go code.
 */
export const messages = [
  // Why a title was not added.
  "IMDb votes {score} is below {minimum}",
  "IMDb rating {score} is below {minimum}",
  "Metacritic {score} is below {minimum}",
  "Rotten Tomatoes {score} is below {minimum}",
  "Trakt {score} is below {minimum}",
  "Letterboxd {score} is below {minimum}",
  "AniList {score} is below {minimum}",
  "user rating {score} is below {minimum}",
  "runtime {score} is below {minimum}",
  "year {score} is below {minimum}",
  "{count} sites have a score, less than {minimum}",
  "none of the wanted genres",
  "excluded genre {genre}",
  "rule: {rule}",
  "rule failed: {rule}",
  "no clear match in {service}",
  // Problems of an import.
  "list {list}: {message}",
  "some titles wait for the next import, because {message}",
  "{service} refused the request: {message}",
  "its daily limit is reached",
  "too many calls in a short time",
  "stopped before the end",
  "skipped, because its library is not available",
  "looking in {service}: {message}",
  "{service} rejected the API key",
  "{service} has no quality profile {name}, choose one of: {names}",
  "{service} does not have the root folder {name}, only: {names}",
  "set the rootFolder of {service} to one of: {names}",
  "calling {address}: {message}",
  "{address} returned a web page instead of data, check the URL",
  "{address} returned {status}",
  "invalid URL, it must look like http://host:port/",
  "the URL does not belong to {service}",
  // Answers to what the user does.
  "an import is already running",
  "finish the configuration first",
  "invalid schedule: {message}",
  "the schedule {cron} never happens",
  "nothing was added",
  "this title is no longer in the history",
  "only near misses can be added",
  "the list {list} no longer exists, so its settings are unknown",
  "there is no list with that name",
  "the list {list} is disabled",
  "all lists are disabled",
  "this host name is not allowed, add it to web.hosts in the configuration",
  "the configuration file changed in the meantime, reload the page",
  "enter the address and the API key first",
  "enter the key first",
  "enter {service}apiKey again to change the address",
  "{setting} is set by the environment variable {name}",
  "{setting} cannot be changed here",
  "this update would also change other settings, so make it in the file",
  "{setting} has a value of the wrong type",
  "the name {name} can only have letters, numbers, - and _",
  // Mistakes in the configuration.
  "problems in {file}:",
  "configure services.radarr, services.sonarr or both",
  "services.radarr needs both url and apiKey",
  "services.sonarr needs both url and apiKey",
  "services.mdblist.apiKey is missing, get a free key at https://mdblist.com/preferences/#api (or set services.omdb.apiKey)",
  "services.http.timeout must be more than zero, such as 20s",
  "importer.lists needs at least one list",
  "importer.lists.{list} has movies and series, so make a list for each to set quality or rootFolder",
  "importer.lists.{list} is only for series",
  "{setting} is {value}, but must be one of: {names}",
  "it has {type} items, but {service} is not configured",
  "importer.nearMisses does nothing without a notification service that has the NEAR_MISSES event",
  "minTrakt and minLetterboxd do nothing without services.mdblist.apiKey",
  "{setting} is no longer needed, seekerr reads release names itself",
  '{setting} was replaced by "importer.nearMisses", which needs no rules',
  "{setting} is not a known setting, check the spelling",
  "{setting} is now {name}"
] satisfies Text[]

const patterns = messages.map((text) => {
  const names = [...text.matchAll(/\{(\w+)\}/g)].map(([, name]) => name!)
  const literal = text
    .split(/\{\w+\}/)
    .map((part) => part.replace(/[.*+?^${}()|[\]\\]/g, "\\$&"))
  return { text, names, pattern: new RegExp(`^${literal.join("(.+?)")}$`) }
})

/** server translates a message of Seekerr, line by line. */
export const server = (message: string): string =>
  message.split("\n").map(line).join("\n")

function line(message: string): string {
  if (message.startsWith("  - ")) return "  - " + line(message.slice(4))
  for (const { text, names, pattern } of patterns) {
    const found = pattern.exec(message)
    if (!found) continue
    return t(
      text,
      Object.fromEntries(
        names.map((name, i) => [name, value(name, found[i + 1]!)])
      )
    )
  }
  return message
}

function value(name: string, text: string) {
  if (name === "message") return line(text)
  return /^\d+\.\d$/.test(text) ? decimal(Number(text)) : text
}
