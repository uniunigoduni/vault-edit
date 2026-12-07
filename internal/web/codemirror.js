import { defaultKeymap, history, historyKeymap, indentWithTab } from "@codemirror/commands";
import { markdown } from "@codemirror/lang-markdown";
import { HighlightStyle, syntaxHighlighting } from "@codemirror/language";
import { Compartment, EditorState } from "@codemirror/state";
import { drawSelection, dropCursor, EditorView, keymap, placeholder } from "@codemirror/view";
import { tags } from "@lezer/highlight";

const editorTheme = EditorView.theme({
  "&": {
    height: "100%",
    backgroundColor: "var(--surface)",
    color: "var(--text)",
    fontFamily: "var(--editor-font)",
    fontSize: "var(--editor-font-size)"
  },
  "&.cm-focused": {
    outline: "none"
  },
  ".cm-scroller": {
    fontFamily: "var(--editor-font)",
    lineHeight: "var(--editor-line-height)",
    overflow: "auto"
  },
  ".cm-content": {
    minHeight: "100%",
    padding: "16px 16px max(16px, 50%)",
    caretColor: "var(--text)"
  },
  ".cm-line": {
    padding: "0"
  },
  ".cm-cursor": {
    borderLeftColor: "var(--text)"
  },
  ".cm-placeholder": {
    color: "var(--placeholder)",
    fontStyle: "italic"
  },
  ".cm-selectionBackground, &.cm-focused .cm-selectionBackground, .cm-content ::selection": {
    backgroundColor: "var(--selection) !important"
  },
  ".cm-dropCursor": {
    borderLeftColor: "var(--accent-2)"
  }
});

const markdownHighlight = syntaxHighlighting(HighlightStyle.define([
  { tag: tags.heading, color: "var(--accent)", fontWeight: "700" },
  { tag: tags.heading1, color: "var(--accent)", fontWeight: "700" },
  { tag: tags.heading2, color: "var(--accent)", fontWeight: "700" },
  { tag: tags.strong, fontWeight: "700" },
  { tag: tags.emphasis, fontStyle: "italic" },
  { tag: tags.link, color: "var(--accent-2)" },
  { tag: tags.url, color: "var(--accent-2)" },
  { tag: tags.monospace, color: "var(--muted)" },
  { tag: tags.quote, color: "var(--muted)" }
]));

const staticExtensions = [
  drawSelection(),
  dropCursor(),
  EditorView.lineWrapping,
  markdown(),
  markdownHighlight,
  editorTheme,
  keymap.of([indentWithTab, ...defaultKeymap, ...historyKeymap])
];

export function createEditor({ parent, doc, onChange, placeholderText }) {
  const editable = new Compartment();
  let currentEditable = true;
  let currentPlaceholder = placeholderText || "";
  let suppressChange = false;

  const buildState = (text) => EditorState.create({
    doc: String(text ?? ""),
    extensions: [
      history(),
      ...staticExtensions,
      editable.of(EditorView.editable.of(currentEditable)),
      placeholder(currentPlaceholder),
      EditorView.updateListener.of(update => {
        if (!suppressChange && update.docChanged && typeof onChange === "function") {
          onChange();
        }
      })
    ]
  });

  const view = new EditorView({
    parent,
    state: buildState(doc)
  });

  return {
    focus() {
      view.focus();
    },
    getValue() {
      return view.state.doc.toString();
    },
    setEditable(enabled) {
      currentEditable = !!enabled;
      view.dispatch({ effects: editable.reconfigure(EditorView.editable.of(currentEditable)) });
    },
    setDoc(nextDoc, options = {}) {
      if (Object.prototype.hasOwnProperty.call(options, "placeholderText")) {
        currentPlaceholder = options.placeholderText || "";
      }
      if (typeof options.editable === "boolean") {
        currentEditable = options.editable;
      }
      suppressChange = true;
      try {
        view.setState(buildState(nextDoc));
      } finally {
        suppressChange = false;
      }
    },
    destroy() {
      view.destroy();
    }
  };
}
