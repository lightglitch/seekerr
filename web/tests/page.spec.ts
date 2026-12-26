import { expect, test, type Page } from "@playwright/test"

const idle = (page: Page) =>
  expect(
    page.getByRole("button", { name: "Import all lists now" })
  ).toBeEnabled({ timeout: 30_000 })

const row = (page: Page, list: string) =>
  page.getByRole("row", { name: new RegExp("^" + list) })

const save = (page: Page) =>
  page.getByRole("button", { name: "Save", exact: true })

test.beforeEach(({ page }) => {
  // Solid reports mistakes in the use of its API in the console.
  page.on("pageerror", (error) => expect(error).toBeUndefined())
})

test("imports and history", async ({ page }) => {
  await page.goto("/")
  await expect(page.getByText("Connected")).toHaveCount(2)
  await page.getByRole("button", { name: "Dry run of all lists" }).click()
  await expect(page.getByRole("button", { name: "Stop" })).toBeVisible()
  await idle(page)
  await expect(page.getByText("The last import had problems")).toBeVisible()
  await expect(row(page, "gone")).toContainText("502 Bad Gateway")

  await page.getByRole("button", { name: "Import the list feed now" }).click()
  await page
    .getByRole("alertdialog")
    .getByRole("button", { name: "Import" })
    .click()
  await expect(row(page, "feed")).toContainText("35 Added", { timeout: 30_000 })

  await page.getByRole("tab", { name: "History" }).click()
  const total = page.getByText("in total")
  await expect(total).toHaveText("Page 1 of 4, 156 in total")
  await page.getByRole("button", { name: "Next" }).click()
  await expect(total).toHaveText("Page 2 of 4, 156 in total")
  await page
    .getByRole("searchbox", { name: "Title" })
    .pressSequentially("movie a")
  await expect(total).toHaveText("Page 1 of 1, 6 in total")
  await page.getByRole("combobox", { name: "Result" }).selectOption("added")
  await expect(total).toHaveText("Page 1 of 1, 1 in total")

  await page.reload()
  await expect(page.getByRole("tab", { name: "History" })).toHaveAttribute(
    "aria-selected",
    "true"
  )
})

test("settings", async ({ page }) => {
  await page.goto("/#settings")
  await page.getByRole("button", { name: /^popular/ }).click()
  await expect(page.getByRole("textbox", { name: "Address" })).toHaveAttribute(
    "placeholder",
    /^Saved, on http/
  )
  const rating = page.getByLabel("Minimum IMDb rating")
  await rating.fill("abc")
  await save(page).click()
  await expect(page.getByRole("alert")).toContainText("must be a number")
  await rating.fill("9.9")
  await page.getByLabel("Excluded genres").fill("Horror, Music")
  await page.getByRole("button", { name: /^Use other rules/ }).click()
  await page.getByLabel("Rules").fill("Year < 1950\nYear < 1960")
  await expect(page.getByText("3 changes")).toBeVisible()

  // Changes stay when looking at another tab.
  await page.getByRole("tab", { name: "Status" }).click()
  await page.getByRole("tab", { name: "Settings" }).click()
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

test("lists can be added and removed", async ({ page }) => {
  await page.goto("/#settings")
  await page.getByLabel("Name of the new list").fill("fresh")
  await page.getByRole("button", { name: "Add list" }).click()
  await page.getByLabel("Type").selectOption("anilist")
  await page.getByLabel("Address").fill("anilist://wrong")
  await save(page).click()
  await expect(page.getByRole("alert")).toContainText("list fresh")
  await page.getByLabel("Address").fill("anilist://trending")
  await save(page).click()
  await expect(save(page)).toBeHidden()

  await page.getByRole("button", { name: /^gone/ }).click()
  await page.getByRole("button", { name: "Remove this list" }).last().click()
  await save(page).click()
  await expect(save(page)).toBeHidden()
  await page.getByRole("tab", { name: "Status" }).click()
  await expect(row(page, "fresh")).toBeVisible()
  await expect(row(page, "gone")).toBeHidden()
})

test("the address of Radarr needs its key", async ({ page }) => {
  await page.goto("/#settings")
  await page.getByRole("button", { name: "Radarr" }).click()
  await page.getByLabel("Address").fill("http://evil.example")
  await save(page).click()
  await expect(page.getByRole("alert")).toContainText("apiKey again")
  await page.getByRole("button", { name: "Discard" }).click()
  await expect(page.getByLabel("Address")).toHaveValue(/Radarr$/)
})
