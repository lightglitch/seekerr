import type { JSX } from "@solidjs/web"

import { fr } from "~/locales/fr"
import { pt, type Text } from "~/locales/pt"

/** The languages, with their own names. A new one needs a file in locales and a folder in docs. */
export const languages = { en: "English", fr: "Français", pt: "Português" }
export type Language = keyof typeof languages

const texts: Record<Language, Record<Text, string> | undefined> = {
  en: undefined, // the code has the English texts
  fr,
  pt
}

const saved = () => {
  try {
    return localStorage.getItem("language")
  } catch {
    return null
  }
}
const of = (locale: string) => locale.split("-")[0]!.toLowerCase()

/** language does not change while the page is open, see setLanguage. */
export const language =
  [saved() ?? "", ...navigator.languages]
    .map(of)
    .find((name): name is Language => name in languages) ?? "en"

/** locale is for dates and numbers. The browser can know the country, such as en-GB. */
export const locale =
  navigator.languages.find((name) => of(name) === language) ??
  (language === "pt" ? "pt-PT" : language)

document.documentElement.lang = language === "pt" ? "pt-PT" : language

/** setLanguage loads the page again, so that texts never have to change while it is open. */
export function setLanguage(value: Language) {
  try {
    localStorage.setItem("language", value)
  } catch {
    return // it would come back with the same language
  }
  location.reload() // the browser asks first when there are changes that are not saved
}

/** The English text. What follows a "|" only tells translators which meaning it has. */
const find = (text: Text) => texts[language]?.[text] ?? text.split("|")[0]!

/** t translates a text, and fills in values such as {name}. */
export const t = (text: Text, values: Record<string, string | number> = {}) =>
  find(text).replace(/\{(\w+)\}/g, (_, name: string) => String(values[name]))

/** rich is t for values that are elements, such as links. */
export const rich = (text: Text, values: Record<string, JSX.Element>) =>
  find(text)
    .split(/\{(\w+)\}/)
    .map((part, i) => (i % 2 ? values[part] : part)) as JSX.Element

/** decimal writes a score such as 7.5. */
export const decimal = (n: number) =>
  n.toLocaleString(locale, {
    minimumFractionDigits: 1,
    maximumFractionDigits: 1
  })
