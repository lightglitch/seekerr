import { render } from "@solidjs/web"

import { App } from "~/App"
import { startTheme } from "~/theme"
import "./app.css"

startTheme()
render(() => <App />, document.getElementById("root")!)
