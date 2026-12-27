/** The pages of the docs folder in a language, see docs.ts. The first one has no name. */
declare module "virtual:docs/*" {
  const pages: {
    name: string
    title: string
    html: string
    /** The addresses and titles of the parts. The titles are HTML too. */
    headings: { id: string; title: string; sub: boolean }[]
  }[]
  export default pages
}
