import { Schema, type Mark, type Node as EditorNode, type NodeSpec } from "prosemirror-model";
import { EditorState, type Command } from "prosemirror-state";
import { baseKeymap, toggleMark } from "prosemirror-commands";
import { keymap } from "prosemirror-keymap";
import { history, redo, undo } from "prosemirror-history";
import { validURL } from "@campusos/article-ui";
import type { Blocks } from "./manuscript";

function block(tag: string): NodeSpec {
  return { content: "text*", group: "block", toDOM: () => [tag, 0], parseDOM: [{ tag }] };
}

export const schema = new Schema({
  nodes: {
    doc: { content: "block+" },
    paragraph: block("p"),
    heading: block("h2"),
    quote: block("blockquote"),
    bullet: { ...block("div"), toDOM: () => ["div", { class: "bullet" }, 0] },
    code: { ...block("pre"), code: true, marks: "", defining: true },
    text: { group: "inline" },
  },
  marks: {
    bold: { toDOM: () => ["strong", 0], parseDOM: [{ tag: "strong" }] },
    italic: { toDOM: () => ["em", 0], parseDOM: [{ tag: "em" }] },
    inlineCode: { excludes: "_", toDOM: () => ["code", 0], parseDOM: [{ tag: "code" }] },
    link: {
      attrs: { href: {} }, inclusive: false,
      toDOM: mark => ["span", { class: "link", title: mark.attrs.href }, 0],
      parseDOM: [{ tag: "span.link", getAttrs: node => validURL(node.title) ? { href: node.title } : false }],
    },
  },
});

export function documentFor(blocks: Blocks) {
  return schema.node("doc", null, blocks.map(block => schema.node(block.kind, null, block.spans.map(span => {
    const marks: Mark[] = [];
    if (span.bold) marks.push(schema.mark("bold"));
    if (span.italic) marks.push(schema.mark("italic"));
    if (span.code) marks.push(schema.mark("inlineCode"));
    if (span.link && validURL(span.link)) marks.push(schema.mark("link", { href: span.link }));
    return schema.text(span.text, marks);
  }))));
}

export function serialize(doc: EditorNode): Blocks {
  const result: Blocks = [];
  doc.forEach(node => {
    const spans: Blocks[number]["spans"] = [];
    node.forEach(child => {
      const value: Blocks[number]["spans"][number] = { text: child.textContent };
      for (const mark of child.marks) {
        switch (mark.type.name) {
          case "link": value.link = mark.attrs.href; break;
          case "bold": value.bold = true; break;
          case "italic": value.italic = true; break;
          case "inlineCode": value.code = true; break;
        }
      }
      spans.push(value);
    });
    result.push({ kind: spans.length ? node.type.name : "paragraph", spans });
  });
  return result;
}

export const bold = toggleMark(schema.marks.bold);
export const italic = toggleMark(schema.marks.italic);
export const inlineCode = toggleMark(schema.marks.inlineCode);
export function hasMark(state: EditorState, type: keyof typeof schema.marks) {
  const { from, to, empty, $from } = state.selection;
  const mark = schema.marks[type];
  return empty ? !!mark.isInSet(state.storedMarks || $from.marks()) : state.doc.rangeHasMark(from, to, mark);
}
export function link(value: string): Command {
  return (state, dispatch) => {
    const { from, to, empty, $from, $to } = state.selection;
    if (empty || !$from.sameParent($to) || $from.parent.type === schema.nodes.code ||
        (value && !validURL(value)) || hasMark(state, "inlineCode")) return false;
    if (dispatch) {
      const tr = state.tr.removeMark(from, to, schema.marks.link);
      if (value) tr.addMark(from, to, schema.mark("link", { href: value }));
      dispatch(tr.scrollIntoView());
    }
    return true;
  };
}

export function initialState(blocks: Blocks) {
  return EditorState.create({
    schema, doc: documentFor(blocks),
    plugins: [
      history(),
      keymap({ "Mod-b": bold, "Mod-i": italic, "Mod-z": undo, "Shift-Mod-z": redo, "Mod-y": redo }),
      keymap(baseKeymap),
    ],
  });
}
