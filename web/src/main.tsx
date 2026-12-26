import { render } from "@solidjs/web"

import { App } from "~/App"
import "./app.css"

const dark = matchMedia("(prefers-color-scheme: dark)")
const follow = () => document.documentElement.classList.toggle("dark", dark.matches)
follow()
dark.addEventListener("change", follow)

render(() => <App />, document.getElementById("root")!)
