/** The pages of the docs folder, see docs.ts. The first one has no name. */
declare module "virtual:docs" {
  const pages: { name: string; title: string; html: string }[]
  export default pages
}
