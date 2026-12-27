import { language } from "~/i18n"

const load = {
  en: () => import("virtual:docs/en"),
  fr: () => import("virtual:docs/fr"),
  pt: () => import("virtual:docs/pt")
}

/** pages has the documentation in the language of the user. The others are not loaded. */
export const pages = (await load[language]()).default
