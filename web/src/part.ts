import type { Component } from "solid-js"
import { lazy } from "solid-js"

import { t } from "~/i18n"

/** reloadOnce loads the page again, unless it did that a moment ago. */
export const reloadOnce = () => {
  try {
    const last = Number(sessionStorage.getItem("reloaded"))
    if (Date.now() - last < 60_000) return
    sessionStorage.setItem("reloaded", String(Date.now()))
  } catch {
    return // without a note it could reload forever
  }
  location.reload() // the browser asks first when there are changes that are not saved
}

/** part is a component that is only loaded when it is needed. */
export const part = <T extends Component<any>>(
  load: () => Promise<{ default: T }>
) =>
  lazy(async () => {
    try {
      return await load()
    } catch {
      // The files have other names after an update of Seekerr, and this page still has the old ones.
      reloadOnce()
      throw new Error(
        t(
          "This part of the page did not load. Seekerr was updated, or is not running."
        )
      )
    }
  })
