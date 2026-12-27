import {
  autocompletion,
  completionKeymap,
  startCompletion
} from "@codemirror/autocomplete"
import { history, historyKeymap, standardKeymap } from "@codemirror/commands"
import { syntaxHighlighting } from "@codemirror/language"
import { EditorState } from "@codemirror/state"
import { EditorView, keymap, placeholder } from "@codemirror/view"
import { ChevronDown, Plus, X } from "@lucide/solid"
import {
  createEffect,
  createSignal,
  createUniqueId,
  For,
  onSettled,
  Show
} from "solid-js"

import { api } from "~/api"
import { Confirm } from "~/components/confirm"
import { Button } from "~/components/ui/button"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger
} from "~/components/ui/dropdown-menu"
import type { Draft } from "~/draft"
import { t } from "~/i18n"
import { colours, examples, language, suggest } from "~/rules"

/** Rules edits the rules of a filter, one in each row. */
const Rules = (props: { draft: Draft; path: string }) => {
  let list!: HTMLDivElement
  const rules = () => {
    const value = props.draft.get(props.path)
    const rules = Array.isArray(value) ? value : []
    return rules.length ? rules.map((rule) => rule.replaceAll("\n", " ")) : [""]
  }
  const change = (rules: string[]) =>
    props.draft.set(
      props.path,
      rules.some(Boolean) || rules.length > 1 ? rules : []
    )

  /** add uses the first empty row, or makes a new one. */
  const add = (rule: string) => {
    const now = rules()
    const empty = now.findIndex((rule) => !rule.trim())
    const at = empty < 0 ? now.length : empty
    if (empty < 0 || rule) change(now.toSpliced(at, 1, rule))
    // The row is there after the page changed.
    setTimeout(() => {
      list
        .querySelectorAll<HTMLElement>("[contenteditable]")
        [at]?.focus({ preventScroll: true })
    }, 50)
  }

  // Seekerr knows best if a rule is right. It is asked when the user stops typing.
  const [mistakes, setMistakes] = createSignal<Record<string, string>>({})
  createEffect(
    () => rules().filter((rule) => rule.trim()),
    (rules) => {
      if (!rules.length) return
      const timer = setTimeout(() => {
        void api
          .checkRules(rules)
          .then((found) =>
            setMistakes(
              Object.fromEntries(rules.map((rule, i) => [rule, found[i] ?? ""]))
            )
          )
          .catch(() => {}) // saving also checks them
      }, 700)
      return () => clearTimeout(timer)
    }
  )

  return (
    <div class="flex flex-col gap-3">
      <p class="font-medium">{t("Reject when")}</p>
      <div ref={list} class="flex flex-col gap-3">
        <For each={rules()} keyed={false}>
          {(rule, i) => (
            <div class="flex flex-col gap-1">
              <Show when={i > 0}>
                <span class="text-xs text-muted-foreground">
                  {t("or when")}
                </span>
              </Show>
              <div class="flex items-start gap-2">
                <Rule
                  label={t("Rule {n}", { n: i + 1 })}
                  value={rule()}
                  mistake={mistakes()[rule()] ?? ""}
                  onChange={(value) => change(rules().with(i, value))}
                />
                <Show
                  when={rule().trim()}
                  fallback={
                    <Button
                      variant="ghost"
                      size="icon"
                      aria-label={t("Remove rule {n}", { n: i + 1 })}
                      disabled={rules().length === 1}
                      onClick={() => change(rules().toSpliced(i, 1))}
                    >
                      <X />
                    </Button>
                  }
                >
                  <Confirm
                    trigger={(part) => (
                      <Button
                        {...part}
                        variant="ghost"
                        size="icon"
                        aria-label={t("Remove rule {n}", { n: i + 1 })}
                      >
                        <X />
                      </Button>
                    )}
                    title={t("Remove rule {n}?", { n: i + 1 })}
                    action={t("Remove")}
                    onConfirm={() => {
                      change(rules().toSpliced(i, 1))
                      return ""
                    }}
                  >
                    <code class="mb-2 block font-mono break-words text-foreground">
                      {rule()}
                    </code>
                    {t("The file changes when you save.")}
                  </Confirm>
                </Show>
              </div>
            </div>
          )}
        </For>
      </div>
      <div class="flex flex-wrap gap-2">
        <Button variant="outline" size="sm" onClick={() => add("")}>
          <Plus />
          {t("Add rule")}
        </Button>
        <DropdownMenu>
          <DropdownMenuTrigger
            render={(part) => (
              <Button {...part} variant="ghost" size="sm">
                {t("Examples")}
                <ChevronDown />
              </Button>
            )}
          />
          <DropdownMenuContent align="start" class="w-auto max-w-[90vw]">
            <For each={examples}>
              {(example) => (
                <DropdownMenuItem
                  class="flex-col items-start gap-0"
                  onClick={() => add(example.rule)}
                >
                  <span>{example.name}</span>
                  <code class="font-mono text-xs text-muted-foreground">
                    {example.rule}
                  </code>
                </DropdownMenuItem>
              )}
            </For>
          </DropdownMenuContent>
        </DropdownMenu>
      </div>
    </div>
  )
}

export default Rules

const look = EditorView.theme({
  "&.cm-focused": { outline: "none" },
  ".cm-scroller": { fontFamily: "var(--font-mono)", lineHeight: "1.5" },
  ".cm-content": { padding: "0.45rem 0", caretColor: "var(--foreground)" },
  ".cm-line": { padding: "0 0.65rem" },
  ".cm-placeholder": { color: "var(--muted-foreground)" }
})

/** Rule is an editor for one rule, with colours and suggestions. */
const Rule = (props: {
  label: string
  value: string
  mistake: string
  onChange: (value: string) => void
}) => {
  const id = createUniqueId()
  let box!: HTMLDivElement
  let view: EditorView | undefined

  onSettled(() => {
    view = new EditorView({
      parent: box,
      doc: props.value,
      extensions: [
        history(),
        keymap.of([...completionKeymap, ...historyKeymap, ...standardKeymap]),
        autocompletion({
          override: [suggest],
          icons: false,
          activateOnCompletion: () => true
        }),
        language,
        syntaxHighlighting(colours),
        EditorView.lineWrapping,
        // A rule is one line, also when it is pasted.
        EditorState.transactionFilter.of((change) =>
          change.newDoc.lines > 1
            ? [
                {
                  changes: {
                    from: 0,
                    to: change.startState.doc.length,
                    insert: change.newDoc.toString().replace(/\s*\n\s*/g, " ")
                  },
                  selection: { anchor: 0 },
                  userEvent: "input.paste"
                }
              ]
            : change
        ),
        placeholder('"Horror" in Genre && Ratings.Imdb < 8'),
        EditorView.contentAttributes.of({
          "aria-label": props.label,
          "aria-describedby": id
        }),
        EditorView.domEventHandlers({
          // Not on focus: who goes through the page with the keyboard did not ask for it.
          click: (_, view) => {
            if (!view.state.doc.length) startCompletion(view)
          }
        }),
        EditorView.updateListener.of((update) => {
          const text = update.state.doc.toString()
          if (update.docChanged && text !== props.value) props.onChange(text)
        }),
        look
      ]
    })
    return () => view?.destroy()
  })

  // Another value, such as after discarding the changes.
  createEffect(
    () => props.value,
    (value) => {
      const now = view?.state.doc.toString()
      if (view && now !== value)
        view.dispatch({
          changes: { from: 0, to: view.state.doc.length, insert: value }
        })
    }
  )

  return (
    <div class="min-w-0 flex-1">
      <div
        ref={box}
        class={[
          "min-h-9 rounded-lg border bg-transparent text-base transition-colors focus-within:ring-3 md:text-sm dark:bg-input/30",
          props.mistake
            ? "border-destructive focus-within:ring-destructive/20"
            : "border-input focus-within:border-ring focus-within:ring-ring/50"
        ]}
      />
      <p id={id} role="status" class="break-words text-sm text-destructive">
        {props.mistake}
      </p>
    </div>
  )
}
