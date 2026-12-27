import { createSignal } from "solid-js"
import { t } from "~/i18n"

export const modes = { system: t("System"), light: t("Light"), dark: t("Dark") }

/** The colours of app.css. */
export const colors = {
  blue: t("Blue"),
  teal: t("Teal"),
  violet: t("Violet"),
  rose: t("Rose"),
  amber: t("Amber"),
  graphite: t("Graphite")
}

export type Mode = keyof typeof modes
export type Color = keyof typeof colors

// The browser can refuse to save, and the page then starts with the usual theme.
const read = <T extends string>(key: string, known: object, usual: T) => {
  try {
    const value = localStorage.getItem(key)
    return value !== null && value in known ? (value as T) : usual
  } catch {
    return usual
  }
}
const write = (key: string, value: string) => {
  try {
    localStorage.setItem(key, value)
  } catch {
    // Only this visit has the theme.
  }
}

const system = matchMedia("(prefers-color-scheme: dark)")
const [mode, showMode] = createSignal<Mode>(read("mode", modes, "system"))
const [color, showColor] = createSignal<Color>(read("color", colors, "blue"))

const apply = (mode: Mode, color: Color) => {
  const root = document.documentElement
  root.classList.toggle(
    "dark",
    mode === "dark" || (mode === "system" && system.matches)
  )
  root.dataset.color = color
}

/** startTheme runs before the page is drawn. */
export function startTheme() {
  apply(mode(), color())
  system.addEventListener("change", () => apply(mode(), color()))
}

export { color, mode }

export function setMode(value: Mode) {
  showMode(value)
  write("mode", value)
  apply(value, color())
}

export function setColor(value: Color) {
  showColor(value)
  write("color", value)
  apply(mode(), value)
}
