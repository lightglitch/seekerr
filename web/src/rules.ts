import type {
  Completion,
  CompletionContext,
  CompletionResult
} from "@codemirror/autocomplete"
import { HighlightStyle, StreamLanguage } from "@codemirror/language"
import { tags } from "@lezer/highlight"

import { t } from "~/i18n"

type Kind = "number" | "text" | "list"
type Field = { name: string; kind: Kind; about: string; values?: string[] }

const genres = [
  "Action",
  "Adventure",
  "Animation",
  "Biography",
  "Comedy",
  "Crime",
  "Documentary",
  "Drama",
  "Family",
  "Fantasy",
  "History",
  "Horror",
  "Music",
  "Musical",
  "Mystery",
  "Reality-TV",
  "Romance",
  "Sci-Fi",
  "Sport",
  "Thriller",
  "War",
  "Western"
]

const spoken = [
  "Chinese",
  "English",
  "French",
  "German",
  "Hindi",
  "Italian",
  "Japanese",
  "Korean",
  "Portuguese",
  "Spanish"
]

/** What rules can use, in the order of the suggestions. A Go test finds missing ones. */
const fields: Field[] = [
  { name: "Ratings.Imdb", kind: "number", about: t("0 to 10") },
  { name: "ImdbVotes", kind: "number", about: t("IMDb votes") },
  {
    name: "Genre",
    kind: "list",
    about: t("Genres, in English"),
    values: genres
  },
  { name: "Year", kind: "number", about: t("Of the release") },
  { name: "Runtime", kind: "number", about: t("In minutes") },
  {
    name: "Language",
    kind: "list",
    about: t("Languages, in English"),
    values: spoken
  },
  {
    name: "Type",
    kind: "text",
    about: t("Movie or series"),
    values: ["movie", "series"]
  },
  { name: "Title", kind: "text", about: t("Title") },
  { name: "Ratings.RottenTomatoes", kind: "number", about: t("0 to 100") },
  { name: "Ratings.Metacritic", kind: "number", about: t("0 to 100") },
  {
    name: "Ratings.Trakt",
    kind: "number",
    about: t("0 to 100, with MDBList")
  },
  {
    name: "Ratings.Letterboxd",
    kind: "number",
    about: t("0 to 5, with MDBList")
  },
  {
    name: "Ratings.Anilist",
    kind: "number",
    about: t("0 to 100, for anime")
  },
  {
    name: "Ratings.Sites()",
    kind: "number",
    about: t("Sites with a score")
  },
  { name: "Seasons", kind: "number", about: t("Only for series") },
  {
    name: "Status",
    kind: "text",
    about: t("Only for series"),
    values: ["continuing", "ended", "upcoming"]
  },
  { name: "Network", kind: "text", about: t("Only for series") },
  { name: "UserRating", kind: "number", about: t("Of a Letterboxd user") },
  {
    name: "CountRatings",
    kind: "number",
    about: t("Scores of IMDb, Rotten Tomatoes and Metacritic")
  },
  { name: "OtherTitle", kind: "text", about: t("A translation") },
  { name: "Imdb", kind: "text", about: t("ID, such as tt0111161") },
  { name: "Tmdb", kind: "number", about: "ID" },
  { name: "Tvdb", kind: "number", about: "ID" }
]

/** Rules to start with. A Go test checks them. */
export const examples = [
  { name: t("Not released yet"), rule: "Year > Now().Year()" },
  {
    name: t("Horror with a low rating"),
    rule: '"Horror" in Genre && Ratings.Imdb < 8'
  },
  {
    name: t("Without scores of critics"),
    rule: "Ratings.Metacritic == 0 && Ratings.RottenTomatoes == 0"
  },
  {
    name: t("Few votes, unless other sites like it"),
    rule: "ImdbVotes < 2000 && !(Ratings.Letterboxd >= 3.8 && Ratings.Trakt >= 65)"
  },
  {
    name: t("Movies longer than 3 hours"),
    rule: 'Type == "movie" && Runtime > 180'
  },
  { name: t("Not in English"), rule: '!("English" in Language)' },
  {
    name: t("Old series with many seasons"),
    rule: 'Type == "series" && Status == "ended" && Seasons > 10'
  }
]

const compare: [text: string, about: string][] = [
  ["<", t("less than")],
  ["<=", t("at most")],
  [">", t("more than")],
  [">=", t("at least")],
  ["==", t("is")],
  ["!=", t("is not")]
]

const operators: Record<Kind, [text: string, about: string][]> = {
  number: compare,
  text: [
    ["==", t("is")],
    ["!=", t("is not")],
    ["contains", t("has this text")],
    ["startsWith", t("starts with this text")]
  ],
  list: []
}

const joins: [text: string, about: string][] = [
  ["&&", t("and")],
  ["||", t("or")]
]

const options = (texts: [text: string, about: string][]): Completion[] =>
  texts.map(([label, detail], i) => ({
    label,
    detail,
    apply: label + " ",
    type: "keyword",
    boost: -i
  }))

/** membership is a condition such as "Horror" in Genre, as a suggestion for its value. */
const membership = (field: Field): Completion[] =>
  field.values!.map((value) => ({
    label: `"${value}"`,
    detail: field.name === "Genre" ? t("genre") : t("language"),
    apply: `"${value}" in ${field.name} `,
    type: "string",
    boost: -50
  }))

const lists = fields.filter((field) => field.kind === "list")

const starts: Completion[] = [
  ...fields
    .filter((field) => field.kind !== "list")
    .map((field, i) => ({
      label: field.name,
      detail: field.about,
      apply: field.name + " ",
      type: "property",
      boost: 50 - i
    })),
  ...lists.flatMap(membership)
]

const quoted = (field: Field): Completion[] =>
  (field.values ?? []).map((value) => ({
    label: `"${value}"`,
    apply: `"${value}" `,
    type: "string"
  }))

/** Names can come before others, such as Title and OtherTitle, so this looks at whole words. */
const last = (text: string) => {
  const name = /[\w.]+(\(\))?$/.exec(text)?.[0]
  return fields.find((field) => field.name === name)
}

/** suggest finds what can come next in a rule. */
export function suggest(context: CompletionContext): CompletionResult | null {
  const line = context.state.doc.toString()
  const all = line.slice(0, context.pos)
  // The word that the user is typing. It can be a text that is still open, or an operator.
  const open = (all.match(/"/g) ?? []).length % 2 === 1
  const word = open
    ? all.slice(all.lastIndexOf('"'))
    : /([\w.]+|[<>=!&|]+)?$/.exec(all)![0]
  const from = context.pos - word.length
  const before = all.slice(0, from).trimEnd()
  const spaced = from === 0 || /[\s(!]/.test(all[from - 1]!)

  const result = (found: Completion[]): CompletionResult | null => {
    if (!found.length || (!word && !spaced && !context.explicit)) return null
    // The quote that closes a text can be there already.
    const to = open && line[context.pos] === '"' ? context.pos + 1 : context.pos
    return { from, to, options: found }
  }

  const compared = /([\w.()]+)\s*(==|!=)$/.exec(before)
  if (compared) {
    const field = last(compared[1]!)
    if (field?.name === "Year" && !open)
      return result([
        { label: "Now().Year()", detail: t("this year"), type: "property" }
      ])
    return result(field ? quoted(field) : [])
  }
  if (
    /(\bcontains|\bstartsWith|\bendsWith|\bmatches|[+\-*/%,[]|\d)$/.test(
      before
    ) &&
    open
  )
    return null
  if (/(<=?|>=?)$/.test(before)) {
    const field = last(before.replace(/\s*[<>]=?$/, ""))
    return field?.name === "Year"
      ? result([
          { label: "Now().Year()", detail: t("this year"), type: "property" }
        ])
      : null
  }
  if (before === "" || /(&&|\|\||\(|!|\band|\bor|\bnot)$/.test(before))
    return result(open ? starts.filter((o) => o.type === "string") : starts)
  if (open) return null
  if (/\bin$/.test(before))
    return result(
      lists.map((field) => ({
        label: field.name,
        detail: field.about,
        apply: field.name + " ",
        type: "property"
      }))
    )
  const field = last(before)
  if (field && !new RegExp(`\\bin\\s+${field.name}$`).test(before))
    return result(options(operators[field.kind]))
  if (
    /"$/.test(before) &&
    !/(==|!=|contains|startsWith|endsWith|matches)\s*"[^"]*"$/.test(before)
  )
    return result(options([["in", t("is one of")]]))
  if (/["\w)\]]$/.test(before)) return result(options(joins))
  return null
}

const words = /^(in|and|or|not|contains|startsWith|endsWith|matches)\b/

/** language colours rules. */
export const language = StreamLanguage.define<null>({
  startState: () => null,
  token(stream) {
    if (stream.eatSpace()) return null
    if (stream.match(/^"(?:[^"\\]|\\.)*"?|^'(?:[^'\\]|\\.)*'?/)) return "string"
    if (
      stream.match(/^\d[\d_]*(\.\d+)?/) ||
      stream.match(/^(true|false|nil)\b/)
    )
      return "number"
    if (stream.match(words) || stream.match(/^[<>=!&|]+/)) return "keyword"
    if (stream.match(/^[A-Za-z_][\w.]*/)) return "propertyName"
    stream.next()
    return null
  }
})

export const colours = HighlightStyle.define([
  { tag: tags.string, color: "var(--success)" },
  { tag: tags.number, color: "var(--warning)" },
  { tag: tags.keyword, color: "var(--muted-foreground)" },
  { tag: tags.propertyName, color: "var(--primary)" }
])
