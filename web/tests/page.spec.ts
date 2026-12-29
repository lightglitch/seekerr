import { readdirSync, readFileSync } from "node:fs"
import { expect, test, type Page } from "@playwright/test"

import { fr } from "../src/locales/fr"
import { pt, type Text } from "../src/locales/pt"

const translations = { fr, pt }
const languages = ["en", "fr", "pt"] as const
type Language = (typeof languages)[number]

const translate = (language: Language, text: Text) =>
  language === "en" ? text.split("|")[0]! : translations[language][text]

/** speak chooses the language before the page opens. */
const speak = (page: Page, language: Language) =>
  page.addInitScript((name) => localStorage.setItem("language", name), language)

const idle = (page: Page) =>
  expect(
    page.getByRole("button", { name: "Import all lists now" })
  ).toBeEnabled({ timeout: 30_000 })

const row = (page: Page, list: string) =>
  page.getByRole("row", { name: new RegExp("^" + list) })

const open = (page: Page, name: string) =>
  page.getByRole("link", { name, exact: true }).click()

const save = (page: Page) =>
  page.getByRole("button", { name: "Save", exact: true })

/** confirm answers the question about removing or discarding. */
const confirm = (page: Page, action: string) =>
  page.getByRole("alertdialog").getByRole("button", { name: action }).click()

const discard = async (page: Page) => {
  await page.getByRole("button", { name: "Discard" }).click()
  await confirm(page, "Discard")
  await expect(page.getByRole("alertdialog")).toBeHidden()
}

const drawing = `<svg xmlns="http://www.w3.org/2000/svg" width="342" height="513"><rect width="342" height="513" fill="teal"/></svg>`

test.beforeEach(async ({ page }) => {
  await page.route(/image\.tmdb\.org|media-amazon\.com|thetvdb\.com/, (route) =>
    route.fulfill({ contentType: "image/svg+xml", body: drawing })
  )
  // Solid reports mistakes in the use of its API in the console.
  page.on("pageerror", (error) => expect(error).toBeUndefined())
})

test("imports and history", async ({ page }) => {
  await page.goto("/")
  await expect(page.getByText("Connected")).toHaveCount(2)
  await page.getByRole("button", { name: "Dry run of all lists" }).click()
  await expect(page.getByRole("button", { name: "Stop" })).toBeVisible()
  await idle(page)
  await expect(page.getByText("Problems of the last imports")).toBeVisible()
  await expect(row(page, "gone")).toContainText("502 Bad Gateway")

  await page.getByRole("button", { name: "Import the list feed now" }).click()
  await page
    .getByRole("alertdialog")
    .getByRole("button", { name: "Import" })
    .click()
  await expect(row(page, "feed")).toContainText("35 Added", { timeout: 30_000 })

  await open(page, "History")
  const total = page.getByText("in total")
  await expect(total).toHaveText("Page 1 of 3, 138 in total")
  await page.getByRole("button", { name: "Next" }).click()
  await expect(total).toHaveText("Page 2 of 3, 138 in total")
  await page
    .getByRole("searchbox", { name: "Title" })
    .pressSequentially("movie a")
  await expect(total).toHaveText("Page 1 of 1, 5 in total")
  await page.getByRole("combobox", { name: "Result" }).selectOption("added")
  await expect(total).toHaveText("Page 1 of 1, 1 in total")

  await page.reload()
  await expect(page.getByRole("link", { name: "History" })).toHaveAttribute(
    "aria-current",
    "page"
  )
})

test("titles have a poster, a synopsis and links", async ({ page }) => {
  await page.goto("/")
  await idle(page)
  await page.getByRole("button", { name: "Import the list feed now" }).click()
  await page
    .getByRole("alertdialog")
    .getByRole("button", { name: "Import" })
    .click()
  const latest = page.getByRole("region", { name: "Latest added" })
  await expect(latest.getByText("Best of the latest")).toBeVisible({
    timeout: 30_000
  })
  await expect(latest.getByText(/^The story of/)).toBeVisible()
  await expect(latest.getByRole("button", { name: /^About/ })).toHaveCount(12)

  // The content security policy lets the pictures load, and they are not the big ones.
  const poster = latest.getByRole("listitem").locator("img").last()
  // The page can draw the posters again at the end of the import.
  await expect(() => poster.scrollIntoViewIfNeeded()).toPass()
  await expect(poster).toHaveAttribute("src", /\/t\/p\/w342\//)
  await expect
    .poll(() => poster.evaluate((img: HTMLImageElement) => img.naturalWidth))
    .toBeGreaterThan(0)

  await open(page, "History")
  await page.getByRole("combobox", { name: "Result" }).selectOption("added")
  await expect(
    page.getByRole("columnheader", { name: "Ratings" })
  ).toBeVisible()
  await expect(row(page, "About Movie Z").first()).toContainText(
    "Rotten Tomatoes 90%"
  )
  // The list feed needs 7.0 of IMDb, and nothing of the others.
  await expect(row(page, "About Movie Z").first()).toContainText(
    "reaches the minimum of 7.0"
  )
  await expect(
    row(page, "About Movie Z").first().getByTitle("Metacritic, no minimum")
  ).toBeVisible()
  await page.getByRole("combobox", { name: "Result" }).selectOption("rejected")
  await expect(row(page, "About Movie A").first()).toContainText(
    "below the minimum of"
  )
  await page.getByRole("combobox", { name: "Result" }).selectOption("added")
  await page.getByRole("button", { name: "About Movie Z" }).first().click()
  const dialog = page.getByRole("dialog")
  await expect(dialog).toContainText("The story of Movie Z.")
  await expect(dialog).toContainText("Movie, 1 h 40 min, Drama, Crime")
  await expect(dialog).toContainText("Rotten Tomatoes 90%")
  await expect(dialog.getByRole("link", { name: "IMDb" })).toHaveAttribute(
    "href",
    "https://www.imdb.com/title/tt90/"
  )
  await expect(
    dialog.getByRole("link", { name: "Letterboxd" })
  ).toHaveAttribute("href", "https://letterboxd.com/tmdb/90")
  await page.keyboard.press("Escape")
  await expect(dialog).toBeHidden()
})

test("the names of lists open their settings", async ({ page }) => {
  await page.goto("/")
  await page.getByRole("link", { name: "popular", exact: true }).click()
  await expect(
    page.getByRole("heading", { name: "popular", exact: true })
  ).toBeVisible()
  await expect(page).toHaveURL(/#lists\/popular$/)

  await open(page, "Status")
  await page.getByRole("link", { name: "my séries" }).click()
  await expect(page.getByRole("heading", { name: "my séries" })).toBeVisible()

  await open(page, "History")
  await page.getByRole("combobox", { name: "List" }).selectOption("feed")
  await page
    .getByRole("button", { name: /^About/ })
    .first()
    .click()
  await page.getByRole("dialog").getByRole("link", { name: "feed" }).click()
  await expect(
    page.getByRole("heading", { name: "feed", exact: true })
  ).toBeVisible()
  await expect(page.getByRole("dialog")).toBeHidden()
})

test("the page tells when the sign-in of a proxy ended", async ({ page }) => {
  for (const answer of [
    { status: 302, headers: { location: "https://auth.example.com/login" } },
    { status: 401, json: { message: "Unauthorized" } }
  ]) {
    await page.route("**/api/status", (route) => route.fulfill(answer))
    await page.goto("/")
    await page.reload()
    await expect(page.getByText("Your sign-in ended")).toBeVisible()
    await page.unroute("**/api/status")
  }
})

test("settings", async ({ page }) => {
  await page.goto("/#lists")
  await page.getByRole("link", { name: /^popular/ }).click()
  await expect(page.getByRole("textbox", { name: "Address" })).toHaveAttribute(
    "placeholder",
    /^Saved, on http/
  )
  const rating = page.getByLabel("IMDb rating")
  await rating.fill("abc")
  await save(page).click()
  await expect(page.getByRole("alert")).toContainText("must be a number")
  await rating.fill("9.9")
  await page.getByLabel("Excluded genres").fill("Horror, Music")
  await page.getByRole("button", { name: "Use own rules" }).click()
  await page.getByLabel("Rule 1", { exact: true }).fill("Year < 1950")
  await page.getByRole("button", { name: "Add rule" }).click()
  await page.getByLabel("Rule 2", { exact: true }).fill("Year < 1960")
  await expect(page.getByText("3 changes")).toBeVisible()

  // Changes stay when looking at another page.
  await open(page, "Status")
  await open(page, "Lists")
  await expect(page.getByText("3 changes")).toBeVisible()
  await save(page).click()
  await expect(page.getByText("3 changes")).toBeHidden()
  const { values } = await (await page.request.get("/api/settings")).json()
  expect(values).toMatchObject({
    "importer.lists.popular.filter.minImdb": 9.9,
    "importer.lists.popular.filter.excludeGenres": ["Horror", "Music"],
    "importer.lists.popular.filter.exclude": ["Year < 1950", "Year < 1960"]
  })
})

test("rules have suggestions, examples and a check", async ({ page }) => {
  await page.goto("/#filters")
  const rule = (n: number) => page.getByLabel(`Rule ${n}`, { exact: true })
  const options = page.getByRole("option")

  // The Tab key goes through the page, and changes nothing.
  await page.getByLabel("Oldest year").focus()
  await page.keyboard.press("Tab")
  await expect(rule(1)).toBeFocused()
  await page.waitForTimeout(300)
  await page.keyboard.press("Tab")
  await expect(page.getByRole("button", { name: "Add rule" })).toBeFocused()
  await expect(save(page)).toBeHidden()

  await rule(1).click()
  await expect(options.first()).toContainText("Ratings.Imdb")
  // The keyboard is enough: a field, an operator, a value and one more condition.
  await page.keyboard.type("Runt")
  await expect(options).toHaveCount(1)
  await page.waitForTimeout(150)
  await page.keyboard.press("Enter")
  await expect(options.first()).toContainText("less than")
  await page.keyboard.type("< 40 ")
  await expect(options.first()).toContainText("&&")
  await page.keyboard.type("&& hor")
  await expect(options.first()).toContainText('"Horror"')
  await page.waitForTimeout(150)
  await page.keyboard.press("Enter")
  await expect(rule(1)).toHaveText('Runtime < 40 && "Horror" in Genre ')
  await page.keyboard.press("Escape")
  await page.keyboard.press("Enter")
  await expect(rule(1)).toHaveText('Runtime < 40 && "Horror" in Genre ')

  // Texts have the values that make sense.
  await page.getByRole("button", { name: "Add rule" }).click()
  await expect(rule(2)).toBeFocused()
  await page.keyboard.type('Status == "')
  await expect(options).toHaveText(['"continuing"', '"ended"', '"upcoming"'])
  await page.keyboard.type("en")
  await page.waitForTimeout(150)
  await page.keyboard.press("Enter")
  await expect(rule(2)).toHaveText('Status == "ended" ')
  await page.keyboard.press("Escape")

  // Seekerr finds mistakes.
  await rule(2).fill("Yeer < 1950")
  await expect(page.getByText("unknown name Yeer")).toBeVisible()
  await rule(2).fill("Year < 1950")
  await expect(page.getByText("unknown name Yeer")).toBeHidden()
  await rule(2).fill('Title == "Movie A\nMovie B"')
  await expect(rule(2)).toHaveText('Title == "Movie A Movie B"')
  await rule(2).fill("Year < 1950")

  await page.getByRole("button", { name: "Examples" }).click()
  await page.getByRole("menuitem", { name: /Not in English/ }).click()
  await expect(rule(3)).toHaveText('!("English" in Language)')
  await page.getByRole("button", { name: "Remove rule 1" }).click()
  await expect(page.getByRole("alertdialog")).toContainText('"Horror" in')
  await confirm(page, "Remove")
  await expect(rule(1)).toHaveText("Year < 1950")
  await expect(rule(3)).toHaveCount(0)
  await discard(page)
  await expect(rule(1)).toContainText("Horror") // only the example for an empty rule
  await expect(rule(2)).toHaveCount(0)
})

test("lists can be added and removed", async ({ page }) => {
  await page.goto("/#lists")
  await page.getByLabel("Name of the new list").fill("fresh")
  await page.getByRole("button", { name: "Add list" }).click()
  await page.getByLabel("Type").selectOption("anilist")
  await page.getByLabel("Address").fill("anilist://wrong")
  await save(page).click()
  await expect(page.getByRole("alert")).toContainText("list fresh")
  await page.getByLabel("Address").fill("anilist://trending")
  await save(page).click()
  await expect(save(page)).toBeHidden()

  await page.getByRole("link", { name: "All lists" }).click()
  await page.getByRole("link", { name: /^gone/ }).click()
  // Removing needs no other button, and leaves the other changes alone.
  await page.getByLabel("Address").fill("https://not.saved")
  await open(page, "Global filters")
  await expect(
    page.getByRole("heading", { level: 1, name: "Global filters" })
  ).toBeVisible()
  await page.getByLabel("IMDb votes").fill("321")
  await page.goBack()
  await expect(page.getByText("In Lists, Global filters")).toBeVisible()
  const remove = page.getByRole("button", { name: "Remove this list" })
  await remove.click()
  await confirm(page, "Cancel")
  await expect(remove).toBeVisible()
  await remove.click()
  await confirm(page, "Remove")
  await expect(page.getByText("Removed: gone")).toBeVisible()
  await expect(page.getByRole("link", { name: /^gone/ })).toBeHidden()
  await expect(page.getByText("1 change is not saved")).toBeVisible()
  await expect(page.getByText("In Global filters")).toBeVisible()
  await discard(page)
  await expect(save(page)).toBeHidden()
  await open(page, "Status")
  await expect(row(page, "fresh")).toBeVisible()
  await expect(row(page, "gone")).toBeHidden()
})

test("removing a key says when it is not possible", async ({ page }) => {
  await page.goto("/#services")
  await page.getByRole("button", { name: "Remove API key" }).click()
  const question = page.getByRole("alertdialog")
  await expect(question).toContainText("Remove API key of OMDb?")
  await confirm(page, "Remove")
  await expect(question.getByRole("alert")).toContainText("is missing")
  await confirm(page, "Cancel")
  await expect(question).toBeHidden()
  await expect(save(page)).toBeHidden()

  // Radarr makes no sense without its key.
  let sent: unknown
  await page.route("**/api/settings", (route) => {
    if (route.request().method() !== "PATCH") return route.continue()
    sent = route.request().postDataJSON().changes
    return route.fulfill({ status: 422, json: { error: "no" } })
  })
  await open(page, "Radarr and Sonarr")
  await page
    .getByRole("region", { name: "Radarr" })
    .getByRole("button", { name: "Remove API key" })
    .click()
  await expect(question).toContainText("address is removed too")
  await confirm(page, "Remove")
  await expect(question.getByRole("alert")).toHaveText("no")
  expect(sent).toEqual({
    "services.radarr.apiKey": null,
    "services.radarr.url": null
  })
})

test("what is typed while saving or loading stays", async ({ page }) => {
  await page.goto("/#general")
  const retries = page.getByLabel("Retries after a temporary failure")
  await expect(retries).toHaveValue("0")
  await page.route("**/api/settings", async (route) => {
    await new Promise((done) => setTimeout(done, 400))
    await route.continue()
  })
  await page.getByLabel("Timeout of calls").fill("25s")
  await discard(page)
  await retries.fill("1")
  await page.waitForTimeout(700)
  await expect(retries).toHaveValue("1")

  await save(page).click()
  await page.getByLabel("Timeout of calls").fill("30s")
  await page.waitForTimeout(700)
  await expect(page.getByText("1 change is not saved")).toBeVisible()
  await expect(page.getByLabel("Timeout of calls")).toHaveValue("30s")
})

test("the address of Radarr needs its key", async ({ page }) => {
  await page.goto("/#libraries")
  const address = page.getByLabel("Address").first()
  await address.fill("http://evil.example")
  await save(page).click()
  await expect(page.getByRole("alert")).toContainText("apiKey again")
  await discard(page)
  await expect(address).toHaveValue(/Radarr$/)
})

test("connections can be tested before saving", async ({ page }) => {
  await page.goto("/#libraries")
  const card = page.getByRole("region", { name: "Radarr" })
  const test = card.getByRole("button", { name: "Test connection" })
  const result = card.getByRole("status")
  await expect(card.getByText("Connected", { exact: true })).toBeVisible()
  await test.click()
  await expect(result).toContainText("It works: version")

  await card.getByLabel("API key", { exact: true }).fill("wrong")
  await expect(card.getByText("Not tested")).toBeVisible()
  await test.click()
  await expect(result).toContainText("Radarr rejected the API key")
  await card.getByLabel("API key", { exact: true }).fill("key")
  await test.click()
  await expect(result).toContainText("It works: version")

  await discard(page)
  await card.getByLabel("Address").fill("http://evil.example")
  await test.click()
  await expect(result).toContainText("apiKey again")
})

test("quality and folder have the choices of Radarr", async ({ page }) => {
  await page.goto("/#libraries")
  const card = page.getByRole("region", { name: "Radarr" })
  const quality = card.getByRole("combobox", { name: "Quality profile" })
  await expect(quality.locator("option")).toHaveText([
    "Choose one",
    "Any",
    "HD"
  ])
  // The file has "hd", which is the same profile.
  await expect(quality).toHaveValue("HD")
  await quality.selectOption("Any")
  await expect(page.getByText("1 change is not saved")).toBeVisible()
  await quality.selectOption("HD")
  await expect(save(page)).toBeHidden()
  await expect(card.getByRole("combobox", { name: "Root folder" })).toHaveValue(
    "/media"
  )

  // Radarr does not accept another case in a folder, so the page must show the mistake.
  await page.route("**/api/connections", async (route) => {
    const answer = await route.fetch()
    const text = (await answer.text()).replaceAll('"/media"', '"/Media"')
    await route.fulfill({ response: answer, body: text })
  })
  await page.reload()
  await expect(
    card
      .getByRole("combobox", { name: "Root folder" })
      .locator("option:checked")
  ).toHaveText("/media (not in Radarr)")

  // The choices of the old server are not for the new one.
  await card.getByLabel("Address").fill("http://other.example")
  await expect(card.getByRole("textbox", { name: "Quality" })).toHaveValue("hd")
})

test("data services show which keys are missing", async ({ page }) => {
  await page.goto("/#services")
  const card = (name: string) => page.getByRole("region", { name, exact: true })
  await expect(card("OMDb")).toContainText("Key set")
  await expect(card("MDBList")).toContainText("Not used")
  await expect(card("Trakt")).toContainText("Not used")
  await open(page, "Lists")
  await page.getByRole("link", { name: /^typo/ }).click()
  await page.getByLabel("Type").selectOption("trakt")
  await open(page, "Data services")
  await expect(card("Trakt")).toContainText("Key missing")
})

test("data services can be tested before saving", async ({ page }) => {
  await page.goto("/#services")
  const card = (name: string) => page.getByRole("region", { name, exact: true })
  const test = (name: string) =>
    page.getByRole("button", { name: "Test: " + name })
  await expect(test("MDBList")).toBeDisabled()
  await test("OMDb").click()
  await expect(card("OMDb")).toContainText("Works")
  await test("AniList").click()
  await expect(card("AniList")).toContainText("Works")

  await card("Trakt").getByLabel("Client ID").fill("wrong")
  await test("Trakt").click()
  await expect(card("Trakt")).toContainText("Trakt rejected the API key")
  await expect(card("Trakt")).toContainText("Not working")
  // The result is only for the key that was tested.
  await card("Trakt").getByLabel("Client ID").fill("key")
  await expect(card("Trakt")).not.toContainText("rejected")
  await test("Trakt").click()
  await expect(card("Trakt")).toContainText("Works")
})

test("each service has its own events", async ({ page }) => {
  await page.goto("/#notifications")
  const box = (name: string) => page.getByRole("checkbox", { name })
  await expect(box("Movie added to Slack")).toBeChecked()
  await expect(box("Problems to Slack")).not.toBeChecked()
  await expect(box("Problems to Discord")).toBeDisabled()

  // A service without a selection sends everything.
  await page
    .getByRole("region", { name: "Discord" })
    .getByLabel("Webhook")
    .fill("https://discord.com/api/webhooks/1/x")
  await expect(box("Problems to Discord")).toBeChecked()
  await box("List started to Discord").click()
  await expect(page.getByText("2 changes are not saved")).toBeVisible()
  await box("List started to Discord").click()
  await expect(page.getByText("1 change is not saved")).toBeVisible()

  // The last event cannot be removed, because that would send everything.
  await box("Near misses to Slack").click()
  await box("Series added to Slack").click()
  await expect(box("Movie added to Slack")).toBeDisabled()
  await discard(page)
  await expect(box("Series added to Slack")).toBeChecked()
})

test("near misses can be added", async ({ page }) => {
  await page.goto("/#history")
  await page.getByRole("combobox", { name: "Result" }).selectOption("Near miss")
  const add = page.getByRole("button", { name: /^Add .* to Radarr$/ })
  await expect(add.first()).toBeVisible()
  const name = (await add.first().getAttribute("aria-label"))!
  const title = name.replace(/^Add (.*) to Radarr$/, "$1")
  const row = page.getByRole("row").filter({
    has: page.getByRole("button", { name: `About ${title}`, exact: true })
  })

  // A refusal says why, and the button stays.
  await page.route("**/api/items/add", (route) =>
    route.fulfill({
      status: 409,
      json: { error: "an import is already running" }
    })
  )
  await add.first().click()
  await expect(row.first()).toContainText("an import is already running")
  await page.unroute("**/api/items/add")

  await page
    .getByRole("button", { name: `About ${title}`, exact: true })
    .first()
    .click()
  const dialog = page.getByRole("dialog")
  await dialog.getByRole("button", { name }).click()
  await expect(dialog).toContainText("Added to Radarr")
  await page.keyboard.press("Escape")
  await expect(row.first()).toContainText("In Radarr")

  // One title is not an import of its list.
  await expect(page.getByText("(one title)").first()).toBeVisible()
  await open(page, "Status")
  await expect(page.getByRole("row", { name: /^feed/ })).not.toContainText(
    /^feed.*\b1 Added/
  )
  await open(page, "History")

  await page.getByRole("combobox", { name: "Result" }).selectOption("rejected")
  await expect(page.getByText("Rejected").nth(1)).toBeVisible()
  await expect(add).toHaveCount(0)
})

test("the schedule needs no cron", async ({ page }) => {
  const asked: string[] = []
  page.on("request", (request) => {
    const url = new URL(request.url())
    if (url.pathname === "/api/schedule")
      asked.push(url.searchParams.get("cron")!)
  })
  await page.goto("/#general")
  const card = page.getByRole("region", { name: "Imports" })
  const often = card.getByLabel("How often")
  const next = card.getByRole("status")
  const wanted = async (cron: string) => {
    await expect.poll(() => asked.at(-1)).toBe(cron)
    await expect(next.getByRole("listitem")).toHaveCount(3)
  }

  await often.selectOption("Every few hours")
  await card.getByLabel("Hours between imports").selectOption("6")
  await wanted("25 */6 * * *")
  await often.selectOption("Every day")
  await card.getByLabel("Time").fill("06:30")
  await wanted("30 6 * * *")
  await expect(next).toContainText("6:30")

  await often.selectOption("On some days")
  for (const day of ["Tuesday", "Wednesday", "Thursday"]) {
    const button = card.getByRole("button", { name: day })
    if ((await button.getAttribute("aria-pressed")) === "true")
      await button.click()
  }
  await card.getByRole("button", { name: "Sunday" }).click()
  await wanted("30 6 * * 0,1,5")

  // What the page cannot show stays as it is.
  await often.selectOption("Custom")
  const text = card.getByLabel("Cron expression")
  await expect(text).toHaveValue("30 6 * * 0,1,5")
  await text.fill("0 0 31 2 *")
  await expect(next).toContainText("never happens")
  await text.fill("15 8-20/4 * * 1-5")
  await wanted("15 8-20/4 * * 1-5")

  await often.selectOption("On some days")
  await wanted("0 8 * * 1,2,3,4,5")
  await save(page).click()
  await expect(save(page)).toBeHidden()
  await page.reload()
  await expect(card.getByLabel("Time")).toHaveValue("08:00")
  await expect(card.getByRole("button", { name: "Monday" })).toHaveAttribute(
    "aria-pressed",
    "true"
  )
  await expect(card.getByRole("button", { name: "Sunday" })).toHaveAttribute(
    "aria-pressed",
    "false"
  )
})

test("the first start explains the setup", async ({ page }) => {
  await page.route("**/api/status", async (route) => {
    const answer = await route.fetch()
    const status = await answer.json()
    status.setup = "problems:\n  - services.mdblist.apiKey is missing"
    status.import.next = "0001-01-01T00:00:00Z"
    await route.fulfill({ response: answer, json: status })
  })
  await page.goto("/")
  const setup = page.getByRole("region", { name: "Finish the setup" })
  await setup.getByText("What is missing").click()
  await expect(setup).toContainText("services.mdblist.apiKey is missing")
  await expect(page.getByText("Not set up yet")).toBeVisible()
  await expect(
    page.getByRole("button", { name: "Import all lists now" })
  ).toBeHidden()
  await expect(
    page.getByRole("button", { name: "Dry run of the list feed" })
  ).toBeDisabled()
  await setup.getByRole("link", { name: "Data services" }).click()
  await expect(page.getByLabel("API key").first()).toBeVisible()
})

test("the documentation is part of the page", async ({ page }) => {
  // Pictures that come later must not move the text.
  await page.route("**/assets/*.png", async (route) => {
    await new Promise((done) => setTimeout(done, 300))
    await route.continue()
  })
  await page.goto("/")
  await open(page, "Documentation")
  const text = page.getByRole("article")
  const menu = page.getByRole("navigation", { name: "Documentation" })
  await text.getByRole("link", { name: "Add a sign-in" }).click()
  await expect(
    text.getByRole("heading", { name: "Add a sign-in to the web interface" })
  ).toBeVisible()

  // A link to a heading of another page goes there.
  await menu.getByRole("link", { name: "Notifications" }).click()
  await page.goto("/#docs/web-interface/theme-language-and-phones")
  await expect(
    text.getByRole("heading", { name: "Theme, language and phones" })
  ).toBeInViewport()
  await page.waitForTimeout(1000)
  await expect(
    text.getByRole("heading", { name: "Theme, language and phones" })
  ).toBeInViewport()
})

for (const language of languages) {
  test(`the links of the documentation work in ${language}`, async ({
    page
  }) => {
    test.setTimeout(120_000)
    await speak(page, language)
    await page.goto("/#docs")
    const text = page.getByRole("article")
    const menu = page.getByRole("navigation", {
      name: translate(language, "Documentation"),
      exact: true
    })
    // Every picture loads, and every link inside of the documentation has a target.
    const links = new Set<string>()
    await expect(menu).toBeVisible() // it loads on its own
    const names = await menu.getByRole("link").all()
    expect(names.length).toBeGreaterThan(7)
    for (const name of names) {
      await name.click()
      await expect(name).toHaveAttribute("aria-current", "page")
      for (const image of await text.locator("img").all()) {
        await image.scrollIntoViewIfNeeded()
        await expect
          .poll(() =>
            image.evaluate((img: HTMLImageElement) => img.naturalWidth)
          )
          .toBeGreaterThan(0)
      }
      for (const link of await text.locator('a[href^="#"]').all())
        links.add((await link.getAttribute("href"))!)
    }
    for (const link of links) {
      await page.goto("/" + link)
      const [, name, heading] = link.split("/")
      if (heading)
        await expect(
          page.locator(`[id="${decodeURIComponent(link.slice(1))}"]`)
        ).toBeInViewport()
      else if (name)
        await expect(menu.locator(`[href="${link}"]`)).toHaveAttribute(
          "aria-current",
          "page"
        )
    }
  })
}

test("the documentation has a table of contents", async ({ page }) => {
  await page.setViewportSize({ width: 1600, height: 900 })
  await page.goto("/#docs/web-interface")
  const contents = page.getByRole("navigation", { name: "On this page" })
  const link = (name: string) =>
    contents.getByRole("link", { name, exact: true })
  const heading = (name: string) =>
    page.getByRole("article").getByRole("heading", { name, exact: true })

  // The last one is too short to reach the top of the window.
  for (const name of ["Global filters", "Privacy and safety"]) {
    await link(name).click()
    await expect(heading(name)).toBeInViewport()
    await expect(link(name)).toHaveAttribute("aria-current", "location")
  }
  await heading("History").evaluate((h) => h.scrollIntoView())
  await expect(link("History")).toHaveAttribute("aria-current", "location")
  await expect(contents.locator("[aria-current]")).toHaveCount(1)

  // On a small screen it is folded.
  await page.setViewportSize({ width: 390, height: 844 })
  await expect(link("Global filters")).toBeHidden()
  await page.getByText("On this page").filter({ visible: true }).click()
  await link("Global filters").click()
  await expect(heading("Global filters")).toBeInViewport()
})

test("the examples of the documentation have colours", async ({ page }) => {
  await page.goto("/#docs/filters")
  const example = page.getByRole("article").locator("pre").first()
  await expect(example).toContainText("minImdb: 7\n")
  const color = (selector: string) =>
    example
      .locator(selector)
      .first()
      .evaluate((part) => getComputedStyle(part).color)
  const [name, value] = [await color(".hljs-attr"), await color(".hljs-number")]
  expect(name).not.toBe(value)
  await page.evaluate(() => {
    document.documentElement.dataset.color = "rose"
  })
  expect(await color(".hljs-attr")).not.toBe(name)

  const rules = page.getByRole("article").locator("pre").last()
  await expect(rules.locator(".hljs-string").first()).toHaveText('"Horror"')
  await expect(rules.locator(".hljs-property").first()).toHaveText("Year")
})

test("a picture that is older than Seekerr loads again", async ({ page }) => {
  let missing = 1
  await page.route("**/assets/status-*.png", (route) =>
    missing-- > 0 ? route.fulfill({ status: 404 }) : route.continue()
  )
  await page.goto("/#docs/web-interface")
  const picture = page.getByRole("article").locator("img").first()
  await expect
    .poll(() =>
      picture
        .evaluate((img: HTMLImageElement) => img.naturalWidth)
        .catch(() => 0)
    )
    .toBeGreaterThan(0)
  expect(missing).toBeLessThan(1)
  await expect(page).toHaveURL(/#docs\/web-interface$/)
})

test("a page that is older than Seekerr loads again", async ({ page }) => {
  let missing = 1
  let asked = 0
  await page.route("**/assets/docs-*.js", (route) => {
    asked++
    return missing-- > 0 ? route.fulfill({ status: 404 }) : route.continue()
  })
  await page.goto("/")
  await open(page, "Documentation")
  await expect(
    page.getByRole("navigation", { name: "Documentation" })
  ).toBeVisible()
  expect(asked).toBe(2)

  // It does not do that forever.
  missing = 100
  await page.reload()
  await expect(
    page.getByText("This part of the page did not load")
  ).toBeVisible()
  await page.waitForTimeout(1000)
  expect(asked).toBe(3)
  missing = 0
  await page.getByRole("button", { name: "Reload the page" }).click()
  await expect(
    page.getByRole("navigation", { name: "Documentation" })
  ).toBeVisible()
})

test("the theme is remembered", async ({ page }) => {
  await page.goto("/")
  await expect(page.locator("html")).toHaveAttribute("data-color", "blue")
  for (const name of ["Dark", "Violet"]) {
    const item = page.getByRole("menuitemradio", { name })
    if (!(await item.isVisible())) {
      await page
        .getByRole("button", { name: "Profile, theme and language" })
        .click()
    }
    await item.click()
  }
  const root = page.locator("html")
  await expect(root).toHaveClass(/dark/)
  await page.reload()
  await expect(root).toHaveClass(/dark/)
  await expect(root).toHaveAttribute("data-color", "violet")
})

test("the texts of all themes are easy to read", async ({ page }) => {
  await page.goto("/")
  await expect(page.getByText("Connected")).toHaveCount(2)
  const weak = await page.evaluate(() => {
    const context = document.createElement("canvas").getContext("2d", {
      willReadFrequently: true
    })!
    const root = document.documentElement
    const light = (names: string[]) => {
      context.clearRect(0, 0, 1, 1)
      for (const name of names) {
        const [color, alpha] = name.split("/")
        context.globalAlpha = Number(alpha ?? 1)
        context.fillStyle = getComputedStyle(root).getPropertyValue(
          "--" + color
        )
        context.fillRect(0, 0, 1, 1)
      }
      const [r, g, b] = [...context.getImageData(0, 0, 1, 1).data].map((v) =>
        v / 255 <= 0.04045
          ? v / 255 / 12.92
          : ((v / 255 + 0.055) / 1.055) ** 2.4
      )
      return 0.2126 * r! + 0.7152 * g! + 0.0722 * b!
    }
    // A text, and what is behind it from back to front.
    const pairs: [string, ...string[]][] = [
      ["foreground", "background"],
      ["muted-foreground", "background"],
      ["muted-foreground", "card"],
      ["muted-foreground", "muted"],
      ["primary-foreground", "primary"],
      ["primary", "muted"],
      ["success", "muted"],
      ["warning", "muted"],
      ["destructive", "card"],
      ["primary", "card", "primary/0.12"],
      ["success", "card", "success/0.12"],
      ["warning", "card", "warning/0.15"],
      ["sidebar-foreground", "sidebar"],
      ["sidebar-accent-foreground", "sidebar-accent"]
    ]
    const found: string[] = []
    for (const color of ["teal", "blue", "violet", "rose", "amber", "graphite"])
      for (const dark of [false, true]) {
        root.dataset.color = color
        root.classList.toggle("dark", dark)
        for (const [text, ...behind] of pairs) {
          const [a, b] = [light([text]), light(behind)].sort((x, y) => y - x)
          const contrast = (a! + 0.05) / (b! + 0.05)
          if (contrast < 4.5)
            found.push(`${color} ${dark} ${text}: ${contrast.toFixed(2)}`)
        }
      }
    return found
  })
  expect(weak).toEqual([])
})

const pages = [
  "status",
  "history",
  "lists",
  "lists/popular",
  "filters",
  "filters/series",
  "libraries",
  "services",
  "notifications",
  "general",
  "docs",
  "docs/web-interface",
  "docs/filters",
  "docs/lists",
  "docs/configuration"
]

for (const language of languages) {
  test(`no page is wider than a phone in ${language}`, async ({ page }) => {
    await speak(page, language)
    await page.setViewportSize({ width: 360, height: 740 })
    await page.goto("/#lists/typo")
    await page
      .getByLabel(translate(language, "Address"))
      .fill("https://mdblist.com/lists/somebody/a-list-with-a-very-long-name")
    for (const address of pages) {
      await page.goto("/#" + address)
      await expect(page.getByRole("heading", { level: 1 })).toBeVisible()
      await page.waitForTimeout(300)
      const wide = await page.evaluate(() =>
        [...document.querySelectorAll("main *")]
          .filter((e) => e.getBoundingClientRect().right > innerWidth + 1)
          // What a box cuts off or scrolls is fine.
          .filter(
            (e) =>
              !e.closest(
                ".sr-only, .truncate, .snap-x, .blur-2xl, .scroll, pre"
              )
          )
          .map((e) => e.outerHTML.slice(0, 120))
      )
      expect(wide, address).toEqual([])
    }
  })
}

test("a big screen is used completely", async ({ page }) => {
  await page.setViewportSize({ width: 2200, height: 1000 })
  await page.goto("/#filters")
  const card = page.getByRole("region", { name: "Minimum ratings" })
  const box = (await card.boundingBox())!
  expect(box.x + box.width).toBeGreaterThan(2150)
})

test("the menu opens on a phone", async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 800 })
  await page.goto("/")
  await expect(page.getByText("Connected")).toHaveCount(2)
  await page.getByRole("button", { name: "Toggle Sidebar" }).click()
  await open(page, "Global filters")
  await expect(
    page.getByRole("heading", { name: "Global filters" })
  ).toBeVisible()
  await expect(page.getByRole("link", { name: "Global filters" })).toBeHidden()
  const wide = await page.evaluate(
    () => document.documentElement.scrollWidth > innerWidth
  )
  expect(wide).toBe(false)
})

test("the language can be changed", async ({ page }) => {
  await page.goto("/#history")
  const root = page.locator("html")
  await expect(root).toHaveAttribute("lang", "en")
  await page
    .getByRole("button", { name: "Profile, theme and language" })
    .click()
  await page.getByRole("menuitemradio", { name: "Português" }).click()
  await expect(root).toHaveAttribute("lang", "pt-PT")
  await expect(
    page.getByRole("heading", { level: 1, name: "Histórico" })
  ).toBeVisible()
  await page.reload()
  await expect(root).toHaveAttribute("lang", "pt-PT")

  // The documentation stays on the same page.
  await page.goto("/#docs/filters")
  const title = page.getByRole("article").getByRole("heading").first()
  await expect(title).toHaveText("Filtros globais")
  await page
    .getByRole("button", { name: pt["Profile, theme and language"] })
    .click()
  await page.getByRole("menuitemradio", { name: "Français" }).click()
  await expect(title).toHaveText("Filtres globaux")
})

test("the messages of Seekerr are translated", async ({ page }) => {
  await speak(page, "pt")
  await page.goto("/")
  const start = page.getByRole("button", { name: pt["Dry run of all lists"] })
  await start.click()
  await expect(
    page.getByRole("button", { name: "Parar", exact: true })
  ).toBeVisible()
  await expect(start).toBeEnabled({ timeout: 30_000 })
  await open(page, "Histórico")
  await page
    .getByRole("combobox", { name: "Resultado", exact: true })
    .selectOption("rejected")
  const table = page.getByRole("table").last()
  await expect(table).toContainText(/IMDb: \d,\d, abaixo de \d,\d/)
  await expect(table).not.toContainText(/is below|genre|clear match|rule/)
})

for (const [locale, title] of [
  ["pt-BR", "Estado"],
  ["fr-CA", "État"],
  ["de-DE", "Status"]
] as const) {
  test.describe(() => {
    test.use({ locale })
    test(`a browser in ${locale} gets its language`, async ({ page }) => {
      await page.goto("/")
      await expect(
        page.getByRole("heading", { level: 1, name: title, exact: true })
      ).toBeVisible()
    })
  })
}

/** sources reads all files of a folder that have this ending. */
const sources = (folder: string, ending: RegExp) =>
  readdirSync(folder, { recursive: true, encoding: "utf8" })
    .filter((name) => ending.test(name) && !name.includes("locales"))
    .map((name) => readFileSync(`${folder}/${name}`, "utf8"))
    .join("\n")

test("the translations are complete", () => {
  // The compiler finds texts without a translation. This finds the opposite.
  const code = sources("src", /\.tsx?$/)
  const unused = Object.keys(pt).filter(
    (text) => !code.includes(`"${text}"`) && !code.includes(`'${text}'`)
  )
  expect(unused).toEqual([])

  const names = (text: string) => (text.match(/\{\w+\}/g) ?? []).sort()
  for (const texts of Object.values(translations))
    for (const [text, translation] of Object.entries(texts))
      expect(names(translation), text).toEqual(names(text))
})

test("the server still has the messages that are translated", () => {
  const list = /messages = \[([\s\S]+?)\n\] satisfies/.exec(
    readFileSync("src/server.ts", "utf8")
  )![1]!
  const messages = [...list.matchAll(/^ {2}(["'])(.+)\1,?$/gm)]
  expect(messages.length).toBeGreaterThan(50)
  const code = sources("../internal", /(?<!_test)\.go$/).replaceAll('\\"', '"')
  const missing = messages
    .flatMap(([, , text]) => text!.split(/\{\w+\}|[:,] /))
    .map((part) => part.replace(/^[\s.,:]+|[\s.,:]+$/g, ""))
    .filter((part) => part && !code.includes(part))
  expect(missing).toEqual([])
})

test("each list keeps its own problems until they are dismissed", async ({
  page
}) => {
  const list = (name: string, error = "") => ({ name, error, counts: {} })
  const run = (id: number, day: number, lists: object[], more = {}) => ({
    id,
    started: `2026-01-0${day}T10:00:00Z`,
    finished: `2026-01-0${day}T10:01:00Z`,
    dryRun: false,
    single: false,
    problems: null,
    lists,
    ...more
  })
  let runs = [
    run(3, 3, [list("feed")]),
    run(2, 2, [list("popular", "new one")], {
      dryRun: true,
      problems: ["list popular: new one"]
    }),
    run(1, 1, [list("feed", "solved"), list("gone", "x"), list("old", "x")], {
      problems: [
        "Radarr is gone",
        "list feed: solved",
        "list gone: x",
        "list old: x"
      ]
    })
  ]
  await page.route("/api/runs", (route) => route.fulfill({ json: runs }))
  // The list of runs is only read when there is one.
  await page.route("/api/status", async (route) => {
    const status = await (await route.fetch()).json()
    const lists = ["feed", "popular", "gone"].map((name) => ({
      ...status.lists[0],
      name
    }))
    await route.fulfill({ json: { ...status, lists, lastRun: runs[0]!.id } })
  })
  await page.goto("/")
  const alert = page.getByRole("alert").filter({ hasText: "last imports" })
  await expect(alert.getByRole("listitem")).toHaveText([
    "list popular: new one",
    "list gone: x"
  ])
  await expect(alert).toContainText("Dry run of the list popular, Jan 2, 2026")
  await expect(alert).toContainText("Import of 3 lists, Jan 1, 2026")

  await alert.getByRole("button", { name: "Dismiss" }).click()
  await expect(alert).toBeHidden()
  await expect(row(page, "gone")).toContainText("x")
  runs = [
    run(4, 4, [list("gone", "again")], {
      problems: ["Radarr is gone", "list gone: again"]
    }),
    ...runs
  ]
  await page.reload()
  await expect(alert.getByRole("listitem")).toHaveText([
    "Radarr is gone",
    "list gone: again"
  ])
})

test("old settings are updated with a button", async ({ page }) => {
  let done = false
  await page.route("/api/status", async (route) => {
    const status = await (await route.fetch()).json()
    const warnings = done ? [] : ['"services.resty" is now "services.http"']
    await route.fulfill({ json: { ...status, warnings, upgradable: !done } })
  })
  await page.route("/api/settings/upgrade", async (route) => {
    expect(route.request().method()).toBe("POST")
    done = true
    await route.fulfill({ json: null })
  })
  await page.goto("/")
  const alert = page.getByRole("alert").filter({ hasText: "Check the conf" })
  await expect(alert).toContainText('"services.resty" is now')
  await alert.getByRole("button", { name: "Update the file" }).click()
  await expect(alert).toBeHidden()
})

test("the logo and the icon are there", async ({ page, request }) => {
  await page.goto("/")
  for (const file of ["/logo.svg", "/icon.svg"]) {
    const answer = await request.get(file)
    expect(answer.headers()["content-type"]).toContain("image/svg+xml")
  }
  const mask = page.locator('[class*="mask:url(/logo.svg)"]')
  await expect(mask).toHaveCSS("mask-image", /logo\.svg/)
})

test("the version has a link to GitHub", async ({ page }) => {
  await page.goto("/")
  await page
    .getByRole("button", { name: "Profile, theme and language" })
    .click()
  const link = page.getByRole("menuitem", { name: /^Seekerr .+GitHub$/ })
  await expect(link).toHaveAttribute(
    "href",
    "https://github.com/lightglitch/seekerr"
  )
  const opened = page.waitForEvent("popup")
  await page.context().route("https://github.com/**", (route) => route.abort())
  await link.click()
  await opened
})

test("the documentation starts with the goal of Seekerr", async ({ page }) => {
  await page.goto("/#docs")
  const article = page.getByRole("article")
  await expect(article).toContainText("finds good movies and series for you")
  await expect(
    article.getByRole("heading", { name: "How it works" })
  ).toBeVisible()
  await expect(article.getByRole("link", { name: "Lists" })).toBeVisible()
})

test("the history has genres, and a filter for movies or series", async ({
  page
}) => {
  await page.goto("/#history")
  await expect(page.getByRole("columnheader", { name: "Genres" })).toBeVisible()
  await expect(row(page, "About Movie A").first()).toContainText("Drama, Crime")
  const type = page.getByRole("combobox", { name: "Type" })
  const total = page.getByText(/in total$/)
  const count = async () =>
    Number((await total.textContent())!.match(/(\d+) in/)![1])
  const every = await count()
  await type.selectOption("Series")
  await expect(page.getByRole("button", { name: "About Movie A" })).toHaveCount(
    0
  )
  await expect.poll(count).toBeLessThan(every)
  const series = await count()
  await type.selectOption("Movies")
  await expect(
    page.getByRole("button", { name: "About Movie A" }).first()
  ).toBeVisible()
  await expect.poll(async () => (await count()) + series).toBe(every)
})

test("the history does not repeat titles", async ({ page }) => {
  await page.goto("/#history")
  await page.getByRole("searchbox", { name: "Title" }).fill("Movie A")
  await page.getByRole("combobox", { name: "List" }).selectOption("feed")
  await page.getByRole("combobox", { name: "Result" }).selectOption("rejected")
  const rows = page.getByRole("row", { name: /^About Movie A / })
  await expect(rows).toHaveCount(1)
  await expect(rows).toContainText(/\d+ times since/)
  // One import has it once.
  await page.locator("button[aria-pressed]").first().click()
  await expect(rows).toHaveCount(1)
  await expect(rows).not.toContainText("times since")
})

test("lists can be disabled", async ({ page }) => {
  const enabled = async (list: string) => {
    const { values } = await (await page.request.get("/api/settings")).json()
    return values[`importer.lists.${list}.enabled`]
  }
  // This change is not saved, and stays that way.
  await page.goto("/#filters")
  await page.getByLabel("IMDb votes").fill("321")
  await open(page, "Lists")
  const toggle = (list: string) =>
    page.getByRole("switch", { name: `Import the list ${list}` })
  await expect(toggle("feed")).toBeChecked()
  // Quick clicks wait for each other.
  await toggle("feed").click()
  await toggle("popular").click()
  await expect(page).toHaveURL(/#lists$/)
  await expect(page.getByText("Saved. The next import uses it.")).toBeVisible()
  await expect.poll(() => enabled("popular")).toBe(false)
  expect(await enabled("feed")).toBe(false)
  await toggle("popular").click()
  await expect.poll(() => enabled("popular")).toBeUndefined()
  await expect(toggle("popular")).toBeChecked()
  await expect(toggle("feed")).not.toBeChecked()
  await expect(page.getByRole("alert")).toBeHidden()
  await expect(page.getByText("1 change is not saved")).toBeVisible()
  await discard(page)

  await open(page, "Status")
  await expect(row(page, "feed")).toContainText("Disabled")
  await expect(
    page.getByRole("button", { name: "Dry run of the list feed" })
  ).toBeDisabled()

  // The form has it too, with its other settings, which need to be saved.
  await page.goto("/#lists/feed")
  await page.getByRole("switch", { name: "Enabled" }).click()
  await expect(page.getByText("1 change is not saved")).toBeVisible()
  expect(await enabled("feed")).toBe(false)
  await save(page).click()
  await expect(save(page)).toBeHidden()
  expect(await enabled("feed")).toBeUndefined()
  await open(page, "Status")
  await expect(row(page, "feed")).not.toContainText("Disabled")
})

test("a list with a mistake cannot be enabled", async ({ page }) => {
  await page.goto("/#lists")
  const toggle = page.getByRole("switch", { name: "Import the list typo" })
  await toggle.click()
  await expect(toggle).not.toBeChecked()
  await expect(page.getByText("Saved. The next import uses it.")).toBeVisible()
  await toggle.click()
  await expect(page.getByRole("alert")).toContainText("list typo")
  await expect(toggle).not.toBeChecked()
  await expect(save(page)).toBeHidden()
})

// The last test, because the others need the history.
test("the history can be cleared", async ({ page }) => {
  await page.goto("/#history")
  const clear = page.getByRole("button", { name: "Clear history" })
  const question = page.getByRole("alertdialog")
  await clear.click()
  await expect(question).toContainText("What was added stays")
  await question.getByRole("button", { name: "Cancel" }).click()
  await expect(question).toBeHidden()
  await expect(page.getByText(/in total$/)).toBeVisible()

  await clear.click()
  await question.getByRole("button", { name: "Clear history" }).click()
  await expect(page.getByText("There are no imports yet.")).toBeVisible()
  await expect(question).toBeHidden()

  // The page still works, and the next import starts a new history.
  await open(page, "Status")
  await page.getByRole("button", { name: "Dry run of all lists" }).click()
  await open(page, "History")
  await expect(page.getByText(/in total$/)).toBeVisible({ timeout: 30_000 })
  await expect(page.getByText(/times since/)).toHaveCount(0)
})
