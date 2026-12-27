/// <reference types="node" />
import { existsSync, readdirSync, readFileSync } from "node:fs"
import { posix, resolve } from "node:path"
import highlighter from "highlight.js/lib/core"
import bash from "highlight.js/lib/languages/bash"
import yaml from "highlight.js/lib/languages/yaml"
import { Marked } from "marked"
import type { Plugin } from "vite"

const folder = resolve(import.meta.dirname, "../docs")
const repository = "https://github.com/lightglitch/seekerr/blob/master/"

highlighter.registerLanguage("sh", bash)
highlighter.registerLanguage("yaml", yaml)
// Rules, with the colours of the editor in src/rules.ts.
highlighter.registerLanguage("expr", () => ({
  name: "expr",
  contains: [
    { scope: "comment", begin: /\/\//, end: /$/ },
    { scope: "string", begin: /"/, end: /"/ },
    { scope: "number", begin: /\b\d+(\.\d+)?/ },
    {
      scope: "operator",
      begin:
        /\b(in|and|or|not|contains|startsWith|endsWith|matches)\b|[<>=!&|]+/
    },
    { scope: "property", begin: /[A-Za-z_][\w.]*/ }
  ]
}))

// The colours of the examples are in app.css.
const marked = new Marked({
  renderer: {
    code({ text, lang = "" }) {
      if (!highlighter.getLanguage(lang)) return false
      const { value } = highlighter.highlight(text, { language: lang })
      return `<pre><code>${value}\n</code></pre>\n`
    }
  }
})

/**
 * docs makes the modules "virtual:docs/en", "virtual:docs/fr" and so on, of the Markdown files in the
 * docs folder. Translations are in a folder with the name of the language. A page without one is in
 * English.
 */
export const docs = (): Plugin => ({
  name: "seekerr-docs",
  resolveId: (id) =>
    id.startsWith("virtual:docs/") ? id.replace("virtual:", "\0") : undefined,
  load(id) {
    if (!id.startsWith("\0docs/")) return
    const language = id.slice("\0docs/".length)
    const page = (name: string) => {
      const translated = `${language}/${name}`
      return existsSync(resolve(folder, translated + ".md")) ? translated : name
    }
    const files = readdirSync(folder, {
      recursive: true,
      encoding: "utf8"
    }).filter((name) => name.endsWith(".md"))
    for (const name of files) this.addWatchFile(resolve(folder, name))

    // The table of the README has the pages in their order.
    const pages = [{ name: "", title: "", ...content(page("README")) }]
    const links = read(page("README")).matchAll(/^\| \[(.+?)\]\((.+?)\.md\)/gm)
    for (const [, title, name] of links) {
      pages.push({ name: name!, title: title!, ...content(page(name!)) })
    }

    // Vite adds the pictures to the build, and gives them their final names.
    const pictures: string[] = []
    const code = JSON.stringify(pages).replace(
      /%PICTURE:(.+?)%/g,
      (_, file: string) => {
        if (!pictures.includes(file)) pictures.push(file)
        return `" + picture${pictures.indexOf(file)} + "`
      }
    )
    const imports = pictures.map(
      (file, i) =>
        `import picture${i} from ${JSON.stringify(resolve(folder, file).replaceAll("\\", "/"))}`
    )
    return `${imports.join("\n")}\nexport default ${code}`
  }
})

const read = (name: string) =>
  readFileSync(resolve(folder, name + ".md"), "utf8").replaceAll("\r\n", "\n")

/**
 * address of a part of the page, such as "docs/web-interface/lists". It has no language, so that it
 * stays when the user chooses another one.
 */
const address = (file: string, heading = "") =>
  [
    "docs",
    ...(posix.basename(file) === "README" ? [] : [posix.basename(file)]),
    ...(heading ? [heading] : [])
  ].join("/")

/** slug makes the same names for headings as GitHub. */
const slug = (heading: string) =>
  heading
    .replace(/<[^>]+>|&\w+;|&#\d+;/g, "")
    .toLowerCase()
    .replace(/[^\p{L}\p{N} _-]/gu, "")
    .replaceAll(" ", "-")

/** content has the page and its headings, for the table of contents. */
function content(name: string) {
  const page = html(name)
  const found = page.matchAll(/<h([34]) id="([^"]+)">(.*?)<\/h\d>/g)
  const headings = [...found].map(([, level, id, text]) => ({
    id: id!,
    title: text!.replace(/<[^>]+>/g, ""), // it is still HTML, with "&amp;"
    sub: level === "4"
  }))
  return { html: page, headings }
}

function html(name: string) {
  return (marked.parse(read(name), { async: false }) as string)
    .replace(
      /<h(\d)>(.*?)<\/h\d>/g,
      // The title of the page is the first level.
      (_, level: string, text: string) =>
        `<h${+level + 1} id="${address(name, slug(text))}">${text}</h${+level + 1}>`
    )
    .replace(/href="([^"]+)"/g, (_, target: string) => link(name, target))
    .replace(/<img ([^>]*?)\/?>/g, (_, attributes: string) => {
      const source = /src="([^"]+)"/.exec(attributes)![1]!
      const file = posix.join(posix.dirname(name), source)
      const data = readFileSync(resolve(folder, file))
      if (!file.endsWith(".png")) throw new Error(`${file} must be a PNG`)
      // With its size, the text does not move when the picture appears.
      const [wide, high] = [data.readUInt32BE(16), data.readUInt32BE(20)]
      const width = Number(/width="(\d+)"/.exec(attributes)?.[1] ?? wide)
      const alt = /alt="[^"]*"/.exec(attributes)?.[0] ?? 'alt=""'
      return `<img src="%PICTURE:${file}%" ${alt} loading="lazy" width="${width}" height="${Math.round((width * high) / wide)}">`
    })
    .replace(/<table>/g, '<div class="scroll"><table>')
    .replace(/<\/table>/g, "</table></div>")
}

function link(from: string, target: string) {
  const [path = "", heading] = target.split("#")
  if (path === "") return `href="#${address(from, heading)}"`
  if (/^[\w-]+\.md$/.test(path)) {
    return `href="#${address(path.slice(0, -3), heading)}"`
  }
  const url = /^\w+:/.test(target)
    ? target
    : repository + target.replace(/^(\.\.\/)+/, "")
  return `href="${url}" target="_blank" rel="noreferrer"`
}
